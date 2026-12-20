package loader

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/graph-gophers/dataloader/v7"

	"backend/internal/domain"
	"backend/internal/repository"
)

type batchRepo struct {
	calls int
	err   error
}

func (r *batchRepo) FindByIDs(context.Context, []string) (map[string]*domain.Card, error) {
	r.calls++
	return nil, r.err
}

func (r *batchRepo) LastSignInByUserIDs(context.Context, []string) (map[string]*time.Time, error) {
	r.calls++
	return nil, r.err
}

func (r *batchRepo) FindByUserAndCardIDs(context.Context, string, []string) (map[string]*domain.UserCardFSRS, error) {
	r.calls++
	return nil, r.err
}

func (r *batchRepo) FindByUserIDs(context.Context, []string) ([]*domain.UserPreference, error) {
	r.calls++
	return nil, r.err
}

type batchCardgroupRepo struct {
	repository.CardgroupRepository
	repo *batchRepo
}

func (r batchCardgroupRepo) FindByIDs(context.Context, []string) (map[string]*domain.Cardgroup, error) {
	r.repo.calls++
	return nil, r.repo.err
}

type batchRoleRepo struct {
	repository.UserRoleRepository
	repo *batchRepo
}

func (r batchRoleRepo) ListByUserIDs(context.Context, []string) (map[string][]*domain.Role, error) {
	r.repo.calls++
	return nil, r.repo.err
}

func batchErrors[V any](batch dataloader.BatchFunc[string, V]) func([]string) []error {
	return func(keys []string) []error {
		results := batch(context.Background(), keys)
		errs := make([]error, len(results))
		for i, result := range results {
			errs[i] = result.Error
		}
		return errs
	}
}

type batchCase struct {
	name  string
	run   func([]string) []error
	stage string
}

func batchCases(repo *batchRepo) []batchCase {
	return []batchCase{
		{"card", batchErrors(cardBatchFunc(repo)), ""},
		{"cardgroup", batchErrors(cardgroupBatchFunc(batchCardgroupRepo{repo: repo})), ""},
		{"lastSignInByUserID", batchErrors(lastSignInByUserIDBatchFunc(repo)), "loader: last sign-in by user IDs"},
		{"roleByUserID", batchErrors(roleByUserIDBatchFunc(batchRoleRepo{repo: repo})), "loader: list roles by user IDs"},
		{"userCardFSRS", batchErrors(userCardFSRSBatchFunc(repo, "viewer")), ""},
		{"userPreference", batchErrors(userPreferenceBatchFunc(repo)), ""},
	}
}

func TestBatchFuncs_EmptyKeysSkipRepository(t *testing.T) {
	t.Parallel()

	repo := &batchRepo{}
	for _, tc := range batchCases(repo) {
		t.Run(tc.name, func(t *testing.T) {
			repo.calls = 0
			if got := len(tc.run([]string{})); got != 0 {
				t.Errorf("results = %d, want 0", got)
			}
			if repo.calls != 0 {
				t.Errorf("repository calls = %d, want 0", repo.calls)
			}
		})
	}
}

func TestBatchFuncs_RepositoryError(t *testing.T) {
	t.Parallel()

	keys := []string{"first", "second"}
	for _, cause := range []error{errors.New("repository failure"), context.Canceled} {
		for _, tc := range batchCases(&batchRepo{err: cause}) {
			t.Run(tc.name+"/"+cause.Error(), func(t *testing.T) {
				errs := tc.run(keys)
				if len(errs) != len(keys) {
					t.Fatalf("results = %d, want %d", len(errs), len(keys))
				}
				for i, err := range errs {
					if !errors.Is(err, cause) {
						t.Errorf("key %q: error = %v, want cause %v", keys[i], err, cause)
						continue
					}
					if tc.stage == "" {
						continue
					}
					if cause == context.Canceled {
						if err != cause {
							t.Errorf("key %q: cancellation wrapped: %v", keys[i], err)
						}
					} else if want := tc.stage + ": " + cause.Error(); err.Error() != want {
						t.Errorf("key %q: error = %q, want %q", keys[i], err, want)
					}
				}
			})
		}
	}
}
