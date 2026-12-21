package loader

import (
	"context"

	"github.com/graph-gophers/dataloader/v7"
	"github.com/rotisserie/eris"

	"backend/internal/domain"
	"backend/internal/repository"
)

type UserPreferenceLoader = dataloader.Loader[string, *domain.UserPreference]

type userPreferenceReader interface {
	FindByUserIDs(ctx context.Context, userIDs []string) ([]*domain.UserPreference, error)
}

func NewUserPreferenceLoader(repo userPreferenceReader) *UserPreferenceLoader {
	return newBatchedLoader(userPreferenceBatchFunc(repo))
}

func userPreferenceBatchFunc(repo userPreferenceReader) dataloader.BatchFunc[string, *domain.UserPreference] {
	return func(ctx context.Context, keys []string) []*dataloader.Result[*domain.UserPreference] {
		out := make([]*dataloader.Result[*domain.UserPreference], len(keys))
		// GORM can omit an empty IN clause, causing a full-table scan.
		if len(keys) == 0 {
			return out
		}

		prefs, err := repo.FindByUserIDs(ctx, keys)
		if err != nil {
			for i := range keys {
				out[i] = &dataloader.Result[*domain.UserPreference]{Error: err}
			}
			return out
		}

		byUserID := make(map[string]*domain.UserPreference, len(prefs))
		for _, p := range prefs {
			byUserID[string(p.UserID)] = p
		}

		for i, k := range keys {
			out[i] = &dataloader.Result[*domain.UserPreference]{Data: byUserID[k]}
		}
		return out
	}
}

var _ userPreferenceReader = (repository.UserPreferenceRepository)(nil)

type UserPreferenceSource struct{}

func (UserPreferenceSource) Load(ctx context.Context, userID string) (*domain.UserPreference, error) {
	l := For(ctx)
	if l == nil || l.UserPreference == nil {
		return nil, eris.New("loader: user preference: missing request loader")
	}
	return l.UserPreference.Load(ctx, userID)()
}
