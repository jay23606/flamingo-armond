package usecase

import (
	"context"
	"errors"
	"testing"

	"backend/internal/domain"
	"backend/internal/repository"
	"backend/internal/usecase/ucerr"

	"github.com/rotisserie/eris"
	"github.com/stretchr/testify/require"
)

// The map-based adminAuthChecker cannot inject arbitrary errors.
type stubAdminGateChecker struct {
	fn func(ctx context.Context, userID string) (bool, error)
}

func (s *stubAdminGateChecker) IsAdmin(ctx context.Context, userID string) (bool, error) {
	if s.fn == nil {
		panic("stubAdminGateChecker.IsAdmin called without fn set")
	}
	return s.fn(ctx, userID)
}

func TestNewAdminGate_PanicsOnNilChecker(t *testing.T) {
	require.PanicsWithValue(t, "usecase: admin gate: checker must not be nil", func() {
		_ = NewAdminGate(nil)
	})
}

func TestAdminGateRequire(t *testing.T) {
	t.Parallel()

	type wantErr int
	const (
		wantNil wantErr = iota
		wantUnauthenticated
		wantForbidden
		wantContextCanceled
		wantContextDeadline
		wantWrapped
	)

	const callerPfx = "usecase: test gate: require"

	downstreamForbidden := ucerr.NewForbiddenError("downstream")

	cases := []struct {
		name         string
		ctx          func(t *testing.T) context.Context
		stubFn       func(ctx context.Context, userID string) (bool, error)
		callerPrefix string
		wantErrKind  wantErr
		wantCallerID string
	}{
		{
			name:         "nil_caller",
			ctx:          func(t *testing.T) context.Context { t.Helper(); return anonCtx() },
			stubFn:       nil,
			callerPrefix: callerPfx,
			wantErrKind:  wantUnauthenticated,
		},
		{
			name: "empty_sub",
			ctx: func(t *testing.T) context.Context {
				t.Helper()
				return authedCtx("")
			},
			stubFn:       nil,
			callerPrefix: callerPfx,
			wantErrKind:  wantUnauthenticated,
		},
		{
			name:         "not_admin",
			ctx:          func(t *testing.T) context.Context { t.Helper(); return authedCtx("user-1") },
			stubFn:       func(_ context.Context, _ string) (bool, error) { return false, nil },
			callerPrefix: callerPfx,
			wantErrKind:  wantForbidden,
		},
		{
			name:         "success",
			ctx:          func(t *testing.T) context.Context { t.Helper(); return authedCtx("user-1") },
			stubFn:       func(_ context.Context, _ string) (bool, error) { return true, nil },
			callerPrefix: callerPfx,
			wantErrKind:  wantNil,
			wantCallerID: "user-1",
		},
		{
			name:         "context_canceled",
			ctx:          func(t *testing.T) context.Context { t.Helper(); return authedCtx("user-1") },
			stubFn:       func(_ context.Context, _ string) (bool, error) { return false, context.Canceled },
			callerPrefix: callerPfx,
			wantErrKind:  wantContextCanceled,
		},
		{
			name:         "context_deadline",
			ctx:          func(t *testing.T) context.Context { t.Helper(); return authedCtx("user-1") },
			stubFn:       func(_ context.Context, _ string) (bool, error) { return false, context.DeadlineExceeded },
			callerPrefix: callerPfx,
			wantErrKind:  wantContextDeadline,
		},
		{
			name:         "isadmin_returns_unauthenticated",
			ctx:          func(t *testing.T) context.Context { t.Helper(); return authedCtx("user-1") },
			stubFn:       func(_ context.Context, _ string) (bool, error) { return false, ucerr.ErrUnauthenticated },
			callerPrefix: callerPfx,
			wantErrKind:  wantUnauthenticated,
		},
		{
			name:         "isadmin_returns_forbidden",
			ctx:          func(t *testing.T) context.Context { t.Helper(); return authedCtx("user-1") },
			stubFn:       func(_ context.Context, _ string) (bool, error) { return false, downstreamForbidden },
			callerPrefix: callerPfx,
			wantErrKind:  wantForbidden,
		},
		{
			name:         "isadmin_returns_infra_error",
			ctx:          func(t *testing.T) context.Context { t.Helper(); return authedCtx("user-1") },
			stubFn:       func(_ context.Context, _ string) (bool, error) { return false, errors.New("db: timeout") },
			callerPrefix: callerPfx,
			wantErrKind:  wantWrapped,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			stub := &stubAdminGateChecker{fn: tc.stubFn}
			gate := NewAdminGate(stub)

			callerID, err := gate.Require(tc.ctx(t), tc.callerPrefix)

			switch tc.wantErrKind {
			case wantNil:
				require.NoError(t, err)
				require.Equal(t, tc.wantCallerID, callerID)

			case wantUnauthenticated:
				assertUnauthenticated(t, err)
				require.Empty(t, callerID)

			case wantForbidden:
				assertForbidden(t, err, "")
				require.Empty(t, callerID)

			case wantContextCanceled:
				require.True(t, errors.Is(err, context.Canceled),
					"expected errors.Is(err, context.Canceled)=true, got %v", err)
				require.Empty(t, callerID)

			case wantContextDeadline:
				require.True(t, errors.Is(err, context.DeadlineExceeded),
					"expected errors.Is(err, context.DeadlineExceeded)=true, got %v", err)
				require.Empty(t, callerID)

			case wantWrapped:
				assertInternalChain(t, err, tc.callerPrefix)
				unpacked := eris.Unpack(err)
				require.NotNil(t, unpacked.ErrExternal, "expected an external (non-eris) root in chain")
				require.Empty(t, callerID)
			}
		})
	}

	t.Run("isadmin_returns_forbidden_same_instance", func(t *testing.T) {
		t.Parallel()
		stub := &stubAdminGateChecker{
			fn: func(_ context.Context, _ string) (bool, error) { return false, downstreamForbidden },
		}
		gate := NewAdminGate(stub)
		_, err := gate.Require(authedCtx("user-1"), callerPfx)
		require.ErrorIs(t, err, downstreamForbidden,
			"pass-through ForbiddenError must be the same instance — no additional wrap")
	})
}

type callerTxStub struct {
	t                *testing.T
	tx               repository.Tx
	lockErr, readErr error
	admin            bool
	calls            []string
}

func (s *callerTxStub) AcquireAdminRoleLockTx(_ context.Context, tx repository.Tx) error {
	require.Same(s.t, s.tx, tx)
	s.calls = append(s.calls, "lock")
	return s.lockErr
}

func (s *callerTxStub) HasRoleTx(_ context.Context, tx repository.Tx, id string, role domain.RoleName) (bool, error) {
	require.Same(s.t, s.tx, tx)
	require.Equal(s.t, "caller", id)
	require.Equal(s.t, domain.AdminRoleName, role)
	s.calls = append(s.calls, "read")
	return s.admin, s.readErr
}

func TestRequireAdminCallerTx(t *testing.T) {
	t.Parallel()
	boom := errors.New("boom")
	for _, tc := range []struct {
		name             string
		admin            bool
		lockErr, readErr error
		prefix           string
	}{
		{name: "admin", admin: true},
		{name: "demoted"},
		{name: "lock failure", lockErr: boom, prefix: "edit: lock admin role"},
		{name: "read failure", readErr: boom, prefix: "edit: check caller admin role"},
		{name: "lock canceled", lockErr: context.Canceled},
		{name: "read timeout", readErr: context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := &callerTxStub{t: t, tx: &fakeTx{}, admin: tc.admin, lockErr: tc.lockErr, readErr: tc.readErr}
			err := requireAdminCallerTx(t.Context(), repo.tx, repo, "caller", "edit")
			wantCalls := []string{"lock"}
			if tc.lockErr == nil {
				wantCalls = append(wantCalls, "read")
			}
			require.Equal(t, wantCalls, repo.calls)
			switch {
			case tc.prefix != "":
				require.ErrorIs(t, err, boom)
				require.ErrorContains(t, err, tc.prefix)
			case tc.lockErr != nil:
				require.Same(t, tc.lockErr, err)
			case tc.readErr != nil:
				require.True(t, err == tc.readErr, "expected unwrapped timeout, got %v", err)
			case tc.admin:
				require.NoError(t, err)
			default:
				assertForbidden(t, err, "admin only")
			}
		})
	}
}
