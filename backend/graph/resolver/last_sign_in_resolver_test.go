package resolver_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/graph-gophers/dataloader/v7"

	"backend/graph/model"
	"backend/graph/resolver"
	"backend/internal/domain"
	"backend/internal/gqlerr"
	"backend/internal/gqlerr/gqlerrtest"
	"backend/internal/loader"
	"backend/internal/usecase"
)

type lastSignInBatchCounter struct {
	mu       sync.Mutex
	calls    int
	lastKeys []string
	byUserID map[string]*time.Time
}

func (c *lastSignInBatchCounter) batch(_ context.Context, keys []string) []*dataloader.Result[*time.Time] {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.calls++
	c.lastKeys = append([]string(nil), keys...)
	out := make([]*dataloader.Result[*time.Time], len(keys))
	for i, k := range keys {
		out[i] = &dataloader.Result[*time.Time]{Data: c.byUserID[k]}
	}
	return out
}

func ctxWithLastSignIn(base context.Context, m map[string]*time.Time, rolesByUser map[string][]*domain.Role) context.Context {
	return ctxWithLastSignInCounter(base, &lastSignInBatchCounter{byUserID: m}, &mockRoleByUserIDRepo{byUserID: rolesByUser})
}

func ctxWithLastSignInCounter(base context.Context, counter *lastSignInBatchCounter, roleRepo *mockRoleByUserIDRepo) context.Context {
	loaders := &loader.Loaders{
		LastSignInByUserID: dataloader.NewBatchedLoader(counter.batch),
		RoleByUserID: dataloader.NewBatchedLoader(
			func(ctx context.Context, keys []string) []*dataloader.Result[[]*domain.Role] {
				out := make([]*dataloader.Result[[]*domain.Role], len(keys))
				result, err := roleRepo.ListByUserIDs(ctx, keys)
				if err != nil {
					for i := range keys {
						out[i] = &dataloader.Result[[]*domain.Role]{Error: err}
					}
					return out
				}
				for i, k := range keys {
					roles := result[k]
					if roles == nil {
						roles = []*domain.Role{}
					}
					out[i] = &dataloader.Result[[]*domain.Role]{Data: roles}
				}
				return out
			},
		),
	}
	return loader.WithContext(base, loaders)
}

func TestUserResolver_LastSignInAt_NonAdminNonSelf_Forbidden(t *testing.T) {
	t.Parallel()

	ts := time.Date(2026, 6, 15, 10, 30, 0, 0, time.UTC)
	ctx := ctxWithLastSignIn(
		authedCtx("u-caller"),
		map[string]*time.Time{"u-target": &ts},
		map[string][]*domain.Role{"u-caller": {{ID: "r-general", Name: domain.GeneralRoleName}}},
	)

	got, err := (&resolver.Resolver{}).User().LastSignInAt(ctx, &model.User{ID: "u-target"})
	if !gqlerrtest.IsCode(err, gqlerr.CodeForbidden) {
		t.Fatalf("want FORBIDDEN, got %v", err)
	}
	if got != nil {
		t.Fatalf("want no value on FORBIDDEN, got %v", got)
	}

	rolesCtx := ctxWithLastSignIn(
		authedCtx("u-caller"),
		nil,
		map[string][]*domain.Role{"u-caller": {{ID: "r-general", Name: domain.GeneralRoleName}}},
	)
	_, rolesErr := (&resolver.Resolver{}).User().Roles(rolesCtx, &model.User{ID: "u-target"})
	if err.Error() != rolesErr.Error() {
		t.Fatalf("want the User.roles rejection %q, got %q", rolesErr.Error(), err.Error())
	}
}

func TestUserResolver_LastSignInAt_Self_Allowed(t *testing.T) {
	t.Parallel()

	ts := time.Date(2026, 6, 15, 10, 30, 0, 0, time.UTC)
	roleRepo := &mockRoleByUserIDRepo{}
	ctx := ctxWithLastSignInCounter(
		authedCtx("u-self"),
		&lastSignInBatchCounter{byUserID: map[string]*time.Time{"u-self": &ts}},
		roleRepo,
	)

	got, err := (&resolver.Resolver{}).User().LastSignInAt(ctx, &model.User{ID: "u-self"})
	if err != nil {
		t.Fatalf("LastSignInAt: %v", err)
	}
	if got == nil || !got.Equal(ts) {
		t.Fatalf("got %v, want %v", got, ts)
	}
	if roleRepo.listCallCount != 0 {
		t.Fatalf("self path must skip the admin check, got %d roles queries", roleRepo.listCallCount)
	}
}

func TestUserResolver_LastSignInAt_SelfNeverSignedIn_Allowed(t *testing.T) {
	t.Parallel()

	ctx := ctxWithLastSignIn(authedCtx("u-self"), map[string]*time.Time{}, nil)

	got, err := (&resolver.Resolver{}).User().LastSignInAt(ctx, &model.User{ID: "u-self"})
	if err != nil {
		t.Fatalf("LastSignInAt: %v", err)
	}
	if got != nil {
		t.Fatalf("got %v, want nil (never signed in)", got)
	}
}

func TestUserResolver_LastSignInAt_Admin_Allowed(t *testing.T) {
	t.Parallel()

	ts := time.Date(2026, 6, 15, 10, 30, 0, 0, time.UTC)
	rolesByUser := map[string][]*domain.Role{
		"admin": {{ID: "r-admin", Name: domain.AdminRoleName}},
	}

	ctx := ctxWithLastSignIn(authedCtx("admin"), map[string]*time.Time{"u-target": &ts}, rolesByUser)
	got, err := (&resolver.Resolver{}).User().LastSignInAt(ctx, &model.User{ID: "u-target"})
	if err != nil {
		t.Fatalf("LastSignInAt: %v", err)
	}
	if got == nil || !got.Equal(ts) {
		t.Fatalf("got %v, want %v", got, ts)
	}

	nilCtx := ctxWithLastSignIn(authedCtx("admin"), map[string]*time.Time{}, rolesByUser)
	gotNil, err := (&resolver.Resolver{}).User().LastSignInAt(nilCtx, &model.User{ID: "u-never"})
	if err != nil {
		t.Fatalf("LastSignInAt (never signed in): %v", err)
	}
	if gotNil != nil {
		t.Fatalf("got %v, want nil (never signed in)", gotNil)
	}
}

const usersWithLastSignInQuery = `{"query":"{ users(first: 3) { edges { node { id lastSignInAt } } } }"}`

func TestAdminUserResolver_LastSignInAt_OneAuthUsersReadPerPage(t *testing.T) {
	t.Parallel()

	ts := time.Date(2026, 6, 15, 10, 30, 0, 0, time.UTC)
	mock := &mockAdminUserUsecase{
		listResult: &usecase.Connection[*domain.User]{
			Items: []*domain.User{
				{ID: "u1"},
				{ID: "u2"},
				{ID: "u3"},
			},
			CountTotal: func(context.Context) (int64, error) { return 3, nil },
		},
	}
	counter := &lastSignInBatchCounter{byUserID: map[string]*time.Time{"u1": &ts, "u3": &ts}}
	roleRepo := &mockRoleByUserIDRepo{byUserID: map[string][]*domain.Role{
		"admin": {{ID: "r-admin", Name: domain.AdminRoleName}},
	}}
	srv := newAdminUserSrv(mock)
	ctx := ctxWithLastSignInCounter(authedCtx("admin"), counter, roleRepo)

	resp := gqlRequest(t, srv, ctx, usersWithLastSignInQuery)
	if errs, hasErrs := resp["errors"]; hasErrs {
		t.Fatalf("unexpected errors: %v", errs)
	}

	if counter.calls != 1 {
		t.Fatalf("expected exactly 1 batched auth.users read per page, got %d (keys: %v)", counter.calls, counter.lastKeys)
	}
	if len(counter.lastKeys) != 3 {
		t.Fatalf("expected the single batch to carry all 3 rows, got keys: %v", counter.lastKeys)
	}
}
