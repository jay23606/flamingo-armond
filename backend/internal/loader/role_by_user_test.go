package loader_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"backend/internal/domain"
	"backend/internal/loader"
	"backend/internal/repository"
)

// roleBatchRepoStub satisfies repository.UserRoleRepository. Methods unrelated
// to the RoleByUserID loader panic so an unexpected call fails loudly.
type roleBatchRepoStub struct {
	listByUserIDs func(ctx context.Context, userIDs []string) (map[string][]*domain.Role, error)
}

func (s *roleBatchRepoStub) HasRole(_ context.Context, _ string, _ domain.RoleName) (bool, error) {
	panic("roleBatchRepoStub.HasRole not configured")
}

func (s *roleBatchRepoStub) HasRoleTx(_ context.Context, _ repository.Tx, _ string, _ domain.RoleName) (bool, error) {
	panic("roleBatchRepoStub.HasRoleTx not configured")
}

func (s *roleBatchRepoStub) SetUserRolesTx(_ context.Context, _ repository.Tx, _ string, _ []string) error {
	panic("roleBatchRepoStub.SetUserRolesTx not configured")
}

func (s *roleBatchRepoStub) ListByUserIDs(ctx context.Context, userIDs []string) (map[string][]*domain.Role, error) {
	if s.listByUserIDs == nil {
		panic("roleBatchRepoStub.ListByUserIDs not configured")
	}
	return s.listByUserIDs(ctx, userIDs)
}

func (s *roleBatchRepoStub) CountAdmins(_ context.Context) (int64, error) {
	panic("roleBatchRepoStub.CountAdmins not configured")
}

func (s *roleBatchRepoStub) CountAdminsTx(_ context.Context, _ repository.Tx) (int64, error) {
	panic("roleBatchRepoStub.CountAdminsTx not configured")
}

func (s *roleBatchRepoStub) AcquireAdminRoleLockTx(_ context.Context, _ repository.Tx) error {
	panic("roleBatchRepoStub.AcquireAdminRoleLockTx not configured")
}

// Compile-time assertion that the stub satisfies the unified interface.
var _ repository.UserRoleRepository = (*roleBatchRepoStub)(nil)

func newLoadersForRoleByUser(userRoleRepo repository.UserRoleRepository) *loader.Loaders {
	return loader.New(
		&countingRepo{},
		userRoleRepo,
		emptyCardgroupRepo(),
		emptyCardRepo(),
		emptyUserPreferenceRepo(),
	)
}

func TestRoleByUserIDLoader_BatchesNCallsIntoOne(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		var batchCalls atomic.Int32
		var seenKeys [][]string
		var mu sync.Mutex

		repo := &roleBatchRepoStub{
			listByUserIDs: func(_ context.Context, userIDs []string) (map[string][]*domain.Role, error) {
				batchCalls.Add(1)
				mu.Lock()
				cp := append([]string(nil), userIDs...)
				seenKeys = append(seenKeys, cp)
				mu.Unlock()
				out := make(map[string][]*domain.Role, len(userIDs))
				for _, id := range userIDs {
					out[id] = []*domain.Role{{ID: "role-for-" + id, Name: domain.RoleName("n-" + id)}}
				}
				return out, nil
			},
		}

		l := newLoadersForRoleByUser(repo)
		if l.RoleByUserID == nil {
			t.Fatal("RoleByUserID loader was not wired")
		}

		ids := []string{"u1", "u2", "u3"}
		results := make([][]*domain.Role, len(ids))
		errs := make([]error, len(ids))

		var wg sync.WaitGroup
		for i, id := range ids {
			wg.Add(1)
			go func(i int, id string) {
				defer wg.Done()
				results[i], errs[i] = l.RoleByUserID.Load(context.Background(), id)()
			}(i, id)
		}
		wg.Wait()

		for i, err := range errs {
			if err != nil {
				t.Fatalf("load %d: %v", i, err)
			}
			if len(results[i]) != 1 || results[i][0].ID != "role-for-"+ids[i] {
				t.Fatalf("load %d: unexpected roles %+v", i, results[i])
			}
		}
		if got := batchCalls.Load(); got != 1 {
			t.Fatalf("BatchFunc should run exactly once, ran %d times (keys seen: %v)", got, seenKeys)
		}
	})
}

func TestRoleByUserIDLoader_UserWithNoRolesReturnsEmptySlice(t *testing.T) {
	t.Parallel()

	repo := &roleBatchRepoStub{
		listByUserIDs: func(_ context.Context, _ []string) (map[string][]*domain.Role, error) {
			// Repository returns no entry for users with zero roles.
			return map[string][]*domain.Role{}, nil
		},
	}

	l := newLoadersForRoleByUser(repo)
	got, err := l.RoleByUserID.Load(context.Background(), "user-without-roles")()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got == nil {
		t.Fatal("got nil slice; want empty (non-nil) slice so resolvers can range without nil checks")
	}
	if len(got) != 0 {
		t.Fatalf("len(roles) = %d, want 0", len(got))
	}
}

func TestRoleByUserIDLoader_MixOfKnownAndUnknownUsers(t *testing.T) {
	t.Parallel()

	repo := &roleBatchRepoStub{
		listByUserIDs: func(_ context.Context, userIDs []string) (map[string][]*domain.Role, error) {
			out := map[string][]*domain.Role{}
			for _, id := range userIDs {
				if id == "ghost" {
					continue
				}
				out[id] = []*domain.Role{{ID: "r-" + id, Name: domain.RoleName("name-" + id)}}
			}
			return out, nil
		},
	}

	l := newLoadersForRoleByUser(repo)

	ids := []string{"present", "ghost"}
	results := make([][]*domain.Role, len(ids))
	errs := make([]error, len(ids))

	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Add(1)
		go func(i int, id string) {
			defer wg.Done()
			results[i], errs[i] = l.RoleByUserID.Load(context.Background(), id)()
		}(i, id)
	}
	wg.Wait()

	if errs[0] != nil {
		t.Fatalf("present: unexpected error: %v", errs[0])
	}
	if len(results[0]) != 1 || results[0][0].ID != "r-present" {
		t.Fatalf("present: unexpected roles %+v", results[0])
	}
	if errs[1] != nil {
		t.Fatalf("ghost: want nil error (unknown user is not an error at the loader layer), got %v", errs[1])
	}
	if results[1] == nil {
		t.Fatal("ghost: want empty slice, got nil")
	}
	if len(results[1]) != 0 {
		t.Fatalf("ghost: want empty slice, got %+v", results[1])
	}
}

func TestRoleByUserIDLoader_BatchFuncErrorWraps(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("db blew up")
	repo := &roleBatchRepoStub{
		listByUserIDs: func(_ context.Context, _ []string) (map[string][]*domain.Role, error) {
			return nil, wantErr
		},
	}

	l := newLoadersForRoleByUser(repo)
	_, err := l.RoleByUserID.Load(context.Background(), "u1")()
	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !errors.Is(err, wantErr) {
		t.Fatalf("want errors.Is(err, wantErr) == true; got chain: %v", err)
	}
}
