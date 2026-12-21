package loader

import (
	"context"
	"errors"
	"time"

	"github.com/graph-gophers/dataloader/v7"
	"github.com/labstack/echo/v5"
	"github.com/rotisserie/eris"

	"backend/internal/auth"
	"backend/internal/domain"
	"backend/internal/repository"
)

const batchWait = 2 * time.Millisecond

func newBatchedLoader[V any](fn dataloader.BatchFunc[string, V]) *dataloader.Loader[string, V] {
	return dataloader.NewBatchedLoader(fn, dataloader.WithWait[string, V](batchWait))
}

// A loader-specific sentinel lets resolvers detect missing keys without importing repository.
var ErrNotFound = errors.New("loader: not found")

// Error context stays caller-owned (see .claude/rules/error-wrapping.md).
// Use lazy repository closures because binding a method on a nil repository interface panics during eager construction in tests.
func newMapKeyedBatch[V any](load func(context.Context, []string) (map[string]*V, error), label string) dataloader.BatchFunc[string, *V] {
	return func(ctx context.Context, keys []string) []*dataloader.Result[*V] {
		out := make([]*dataloader.Result[*V], len(keys))

		// Avoid GORM's full-table scan on empty IN queries.
		if len(keys) == 0 {
			return out
		}

		byID, err := load(ctx, keys)
		if err != nil {
			for i := range keys {
				out[i] = &dataloader.Result[*V]{Error: err}
			}
			return out
		}

		for i, k := range keys {
			if v, ok := byID[k]; ok {
				out[i] = &dataloader.Result[*V]{Data: v}
				continue
			}
			out[i] = &dataloader.Result[*V]{
				Error: eris.Wrapf(ErrNotFound, "%s %s", label, k),
			}
		}
		return out
	}
}

type userCardFSRSReader interface {
	FindByUserAndCardIDs(ctx context.Context, userID string, cardIDs []string) (map[string]*domain.UserCardFSRS, error)
}

type contextKey struct{}

type Loaders struct {
	RoleByUserID       *RoleByUserIDLoader
	LastSignInByUserID *LastSignInByUserIDLoader
	Cardgroup          *dataloader.Loader[string, *domain.Cardgroup]
	Card               *dataloader.Loader[string, *domain.Card]
	UserCardFSRS       *dataloader.Loader[string, *domain.UserCardFSRS]
	UserPreference     *UserPreferenceLoader
}

func New(userRepo repository.UserRepository, userRoleRepo repository.UserRoleRepository, cardgroupRepo repository.CardgroupRepository, cardRepo repository.CardReadRepository, userPreferenceRepo repository.UserPreferenceRepository) *Loaders {
	return &Loaders{
		RoleByUserID:       newBatchedLoader(roleByUserIDBatchFunc(userRoleRepo)),
		LastSignInByUserID: newBatchedLoader(lastSignInByUserIDBatchFunc(userRepo)),
		Cardgroup:          newBatchedLoader(cardgroupBatchFunc(cardgroupRepo)),
		Card:               newBatchedLoader(cardBatchFunc(cardRepo)),
		UserPreference:     NewUserPreferenceLoader(userPreferenceRepo),
	}
}

func NewWithUserCardFSRS(
	userRepo repository.UserRepository,
	userRoleRepo repository.UserRoleRepository,
	cardgroupRepo repository.CardgroupRepository,
	cardRepo repository.CardReadRepository,
	userPreferenceRepo repository.UserPreferenceRepository,
	userCardFSRSRepo userCardFSRSReader,
	viewer string,
) *Loaders {
	loaders := New(userRepo, userRoleRepo, cardgroupRepo, cardRepo, userPreferenceRepo)
	if userCardFSRSRepo != nil && viewer != "" {
		loaders.UserCardFSRS = newBatchedLoader(userCardFSRSBatchFunc(userCardFSRSRepo, viewer))
	}
	return loaders
}

// Isolate batching and caching per request, and run after auth middleware to obtain the viewer.
func Middleware(
	userRepo repository.UserRepository,
	userRoleRepo repository.UserRoleRepository,
	cardgroupRepo repository.CardgroupRepository,
	cardRepo repository.CardReadRepository,
	userPreferenceRepo repository.UserPreferenceRepository,
	userCardFSRSRepo userCardFSRSReader,
) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			viewer := ""
			if user := auth.UserFrom(c.Request().Context()); user != nil {
				viewer = user.Sub
			}
			ctx := context.WithValue(c.Request().Context(), contextKey{}, NewWithUserCardFSRS(
				userRepo, userRoleRepo, cardgroupRepo, cardRepo, userPreferenceRepo, userCardFSRSRepo, viewer,
			))
			c.SetRequest(c.Request().WithContext(ctx))
			return next(c)
		}
	}
}

func For(ctx context.Context) *Loaders {
	l, _ := ctx.Value(contextKey{}).(*Loaders)
	return l
}

func WithContext(ctx context.Context, l *Loaders) context.Context {
	return context.WithValue(ctx, contextKey{}, l)
}
