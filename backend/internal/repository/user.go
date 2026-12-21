package repository

import (
	"context"
	"errors"
	"time"

	"github.com/rotisserie/eris"
	"gorm.io/gorm"

	"backend/internal/domain"
)

// Keeping the row private prevents callers from bypassing domain conversion.
type gormUser struct {
	ID          string    `gorm:"column:id;primaryKey;type:uuid"`
	DisplayName *string   `gorm:"column:display_name"`
	Bio         *string   `gorm:"column:bio"`
	AvatarURL   *string   `gorm:"column:avatar_url"`
	Version     int64     `gorm:"column:version"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at;->"`
}

func (gormUser) TableName() string { return "users" }

type authUserLastSignIn struct {
	ID           string     `gorm:"column:id"`
	LastSignInAt *time.Time `gorm:"column:last_sign_in_at"`
}

var ErrNotFound = errors.New("repository: not found")

var ErrConcurrentUpdate = errors.New("repository: concurrent update")

// A plain sentinel lets errors.Is skip the eris chain walk.
var ErrCursorNotFound = errors.New("user pagination: cursor user not found")

type UserUpdate struct {
	DisplayName *string
	Bio         *string
	AvatarURL   *string
}

type UserRepository interface {
	FindByID(ctx context.Context, id string) (*domain.User, error)
	// The version bump prevents stale admin edits from overwriting this change.
	Update(ctx context.Context, id string, patch UserUpdate) (*domain.User, error)
	UpdateTxVersioned(ctx context.Context, tx Tx, id string, patch UserUpdate, expectedVersion int64) error
	// The page cap leaves room for one extra row even at the maximum page size.
	ListPage(
		ctx context.Context,
		after *string,
		first int,
		search *string,
	) ([]*domain.User, error)
	CountMatching(ctx context.Context, search *string) (int64, error)

	// ON DELETE CASCADE makes separate deletes for dependent rows unnecessary.
	// The admin-role lock must cover both the last-admin count and deletion to prevent a race.
	// The connection role needs DELETE on auth.users.
	DeleteAuthUserTx(ctx context.Context, tx Tx, id string) error

	// A missing public.users row can mean account deletion or a pending handle_new_user trigger.
	// The connection role needs SELECT on auth.users.
	AuthUserExists(ctx context.Context, id string) (bool, error)

	// The connection role needs SELECT on auth.users.
	LastSignInByUserIDs(ctx context.Context, ids []string) (map[string]*time.Time, error)
}

type userRepo struct{ db *gorm.DB }

func NewUserRepository(db *gorm.DB) UserRepository { return &userRepo{db: db} }

func (r *userRepo) FindByID(ctx context.Context, id string) (*domain.User, error) {
	var row gormUser
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&row).Error
	if err != nil {
		// SQLSTATE 22P02 identifies an invalid ID only if no other client input can trigger it.
		if errors.Is(err, gorm.ErrRecordNotFound) || pgInvalidTextRepresentation(err) {
			return nil, ErrNotFound
		}
		return nil, eris.Wrap(err, "repository: user: find by id")
	}
	return userToDomain(row), nil
}

func (r *userRepo) Update(ctx context.Context, id string, patch UserUpdate) (*domain.User, error) {
	updates := userUpdates(patch)
	if len(updates) == 0 {
		return r.FindByID(ctx, id)
	}
	updates["version"] = gorm.Expr("version + 1")

	res := r.db.WithContext(ctx).Model(&gormUser{}).Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		return nil, eris.Wrap(res.Error, "repository: user: update")
	}
	// The database trigger refreshes updated_at.
	return refetchAfterUpdate(res.RowsAffected, ErrNotFound,
		func() (*domain.User, error) { return r.FindByID(ctx, id) }, "")
}

func (r *userRepo) UpdateTxVersioned(ctx context.Context, tx Tx, id string, patch UserUpdate, expectedVersion int64) error {
	updates := userUpdates(patch)
	updates["version"] = gorm.Expr("version + 1")

	res := tx.conn().WithContext(ctx).
		Model(&gormUser{}).
		Where("id = ? AND version = ?", id, expectedVersion).
		Updates(updates)
	if res.Error != nil {
		// SQLSTATE 22P02 identifies an invalid ID only if no other client input can trigger it.
		if pgInvalidTextRepresentation(res.Error) {
			return ErrNotFound
		}
		return eris.Wrap(res.Error, "repository: user: update tx versioned")
	}
	if res.RowsAffected > 0 {
		return nil
	}

	var row gormUser
	err := tx.conn().WithContext(ctx).Select("id").Where("id = ?", id).Take(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return eris.Wrap(err, "repository: user: update tx versioned: probe user")
	}
	return ErrConcurrentUpdate
}

func (r *userRepo) DeleteAuthUserTx(ctx context.Context, tx Tx, id string) error {
	if tx == nil {
		return eris.New("repository: user: delete auth user tx is nil")
	}
	res := tx.conn().WithContext(ctx).Exec("DELETE FROM auth.users WHERE id = ?", id)
	if res.Error != nil {
		// SQLSTATE 22P02 identifies an invalid ID only if no other client input can trigger it.
		if pgInvalidTextRepresentation(res.Error) {
			return ErrNotFound
		}
		return eris.Wrap(res.Error, "repository: user: delete auth user")
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *userRepo) AuthUserExists(ctx context.Context, id string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Table("auth.users").
		Where("id = ?", id).
		Limit(1).
		Count(&count).Error; err != nil {
		return false, eris.Wrap(err, "repository: user: auth user exists")
	}
	return count > 0, nil
}

func (r *userRepo) LastSignInByUserIDs(ctx context.Context, ids []string) (map[string]*time.Time, error) {
	// An empty IN list can cause GORM to scan the entire table.
	if len(ids) == 0 {
		return map[string]*time.Time{}, nil
	}
	var rows []authUserLastSignIn
	if err := r.db.WithContext(ctx).
		Table("auth.users").
		Select("id", "last_sign_in_at").
		Where("id IN ?", ids).
		Find(&rows).Error; err != nil {
		return nil, eris.Wrap(err, "repository: user: last sign-in by ids")
	}
	out := make(map[string]*time.Time, len(rows))
	for i := range rows {
		out[rows[i].ID] = rows[i].LastSignInAt
	}
	return out, nil
}

func userUpdates(patch UserUpdate) map[string]any {
	updates := map[string]any{}
	if patch.DisplayName != nil {
		updates["display_name"] = *patch.DisplayName
	}
	if patch.Bio != nil {
		updates["bio"] = *patch.Bio
	}
	if patch.AvatarURL != nil {
		updates["avatar_url"] = *patch.AvatarURL
	}
	return updates
}

func usersMatching(db *gorm.DB, search *string) *gorm.DB {
	q := db.Model(&gormUser{})
	if pattern, ok := searchLikePattern(search); ok {
		q = q.Where("display_name ILIKE ?", pattern)
	}
	return q
}

func (r *userRepo) CountMatching(ctx context.Context, search *string) (int64, error) {
	var total int64
	if err := usersMatching(r.db.WithContext(ctx), search).Count(&total).Error; err != nil {
		return 0, eris.Wrap(err, "repository: user: count")
	}
	return total, nil
}

// The ID breaks timestamp ties so pagination stays deterministic.
func (r *userRepo) ListPage(
	ctx context.Context,
	after *string,
	first int,
	search *string,
) ([]*domain.User, error) {
	if first < 0 {
		return nil, eris.New("user repo: first must be >= 0")
	}
	first = ClampPageSize(first)

	if first == 0 {
		return []*domain.User{}, nil
	}
	q := usersMatching(r.db.WithContext(ctx), search)
	var cursorRow gormUser
	if after != nil {
		err := r.db.WithContext(ctx).Select("id", "created_at").
			Where("id = ?", *after).Take(&cursorRow).Error
		if err != nil {
			// SQLSTATE 22P02 identifies an invalid ID only if no other client input can trigger it.
			if errors.Is(err, gorm.ErrRecordNotFound) || pgInvalidTextRepresentation(err) {
				return nil, ErrCursorNotFound
			}
			return nil, eris.Wrap(err, "repository: user: hydrate cursor")
		}
	}

	spec := userCursorSpec(cursorRow)
	if after != nil {
		clauseSQL, args, err := buildCursorWhere(spec, SortDesc, cursorRow.ID)
		if err != nil {
			return nil, eris.Wrap(err, "repository: user: build cursor where")
		}
		q = q.Where(clauseSQL, args...)
	}

	q = q.Order(buildOrderClause(spec, SortDesc)).Limit(first)

	var rows []gormUser
	if err := q.Find(&rows).Error; err != nil {
		return nil, eris.Wrap(err, "repository: user: list page")
	}

	out := make([]*domain.User, len(rows))
	for i := range rows {
		out[i] = userToDomain(rows[i])
	}
	return out, nil
}

func userCursorSpec(cursor gormUser) cursorSpec {
	return cursorSpec{
		orderCol: "created_at",
		idDir:    SortAsc,
		fieldValue: func() (any, error) {
			return cursor.CreatedAt, nil
		},
	}
}

func userToDomain(g gormUser) *domain.User {
	return &domain.User{
		ID:          domain.UserID(g.ID),
		DisplayName: (*domain.DisplayName)(g.DisplayName),
		Bio:         domain.BioFromPtr(g.Bio),
		AvatarURL:   g.AvatarURL,
		Version:     g.Version,
	}
}
