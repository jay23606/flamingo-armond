package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"backend/internal/domain"
	"backend/internal/repository"
)

// mockOwnershipFinder is a minimal stub for CardgroupOwnershipFinder used by
// the ownership helper tests. It returns the configured result/error pair
// unconditionally so callers can pin a single scenario per test.
type mockOwnershipFinder struct {
	result *domain.Cardgroup
	err    error
}

func (m *mockOwnershipFinder) FindByID(_ context.Context, _ string) (*domain.Cardgroup, error) {
	return m.result, m.err
}

func TestAuthorizeCardgroup_ErrorContract(t *testing.T) {
	t.Parallel()

	assertSuccess := func(t *testing.T, err error) {
		t.Helper()
		require.NoError(t, err)
	}
	assertNotFound := func(t *testing.T, err error) {
		t.Helper()
		assertValidationError(t, err, "cardgroupId", "cardgroup not found")
	}
	assertInfraError := func(t *testing.T, err error) {
		t.Helper()
		assertInternalChain(t, err, "usecase: authorize cardgroup: find by id")
		require.EqualError(t, err, "usecase: authorize cardgroup: find by id: db down")
	}
	// Cancellation and deadline errors must preserve identity at the usecase boundary.
	assertContextError := func(want error) func(*testing.T, error) {
		return func(t *testing.T, err error) {
			t.Helper()
			assertCancelled(t, err)
			require.Equal(t, want, err)
		}
	}

	cases := []struct {
		name                string
		repo                mockOwnershipFinder
		wantBadInput        func(*testing.T, error)
		wantUnauthenticated func(*testing.T, error)
	}{
		{"owner", mockOwnershipFinder{result: &domain.Cardgroup{ID: "cg-1", OwnerID: "u-1"}}, assertSuccess, assertSuccess},
		{"non-owner", mockOwnershipFinder{result: &domain.Cardgroup{ID: "cg-1", OwnerID: "other-user"}}, assertUnauthenticated, assertUnauthenticated},
		{"not found", mockOwnershipFinder{err: repository.ErrNotFound}, assertNotFound, assertUnauthenticated},
		{"database failure", mockOwnershipFinder{err: errors.New("db down")}, assertInfraError, assertInfraError},
		{"canceled", mockOwnershipFinder{err: context.Canceled}, assertContextError(context.Canceled), assertContextError(context.Canceled)},
		{"deadline exceeded", mockOwnershipFinder{err: context.DeadlineExceeded}, assertContextError(context.DeadlineExceeded), assertContextError(context.DeadlineExceeded)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			t.Run("bad input", func(t *testing.T) {
				err := authorizeCardgroupOrBadInput(context.Background(), &tc.repo, "cg-1", "u-1")
				tc.wantBadInput(t, err)
			})
			t.Run("unauthenticated", func(t *testing.T) {
				err := authorizeCardgroupOrUnauthenticated(context.Background(), &tc.repo, "cg-1", "u-1")
				tc.wantUnauthenticated(t, err)
			})
		})
	}
}
