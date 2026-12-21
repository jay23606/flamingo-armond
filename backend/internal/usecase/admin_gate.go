package usecase

import (
	"context"
	"errors"

	"backend/internal/auth"
	"backend/internal/domain"
	"backend/internal/repository"
	"backend/internal/usecase/ucerr"

	"github.com/rotisserie/eris"
)

type AdminChecker interface {
	IsAdmin(ctx context.Context, userID string) (bool, error)
}

type AdminGate struct {
	checker AdminChecker
}

func NewAdminGate(checker AdminChecker) *AdminGate {
	if checker == nil {
		panic("usecase: admin gate: checker must not be nil")
	}
	return &AdminGate{checker: checker}
}

// An empty callerPrefix produces a malformed error_chain entry.
func (g *AdminGate) Require(ctx context.Context, callerPrefix string) (callerID string, err error) {
	caller := auth.UserFrom(ctx)
	if err := requireCallerSub(caller); err != nil {
		return "", err
	}
	isAdmin, err := g.checker.IsAdmin(ctx, caller.Sub)
	if err != nil {
		if isContextDone(err) || errors.Is(err, ucerr.ErrUnauthenticated) {
			return "", err
		}
		if _, ok := errors.AsType[*ucerr.ForbiddenError](err); ok {
			return "", err
		}
		return "", eris.Wrap(err, callerPrefix)
	}
	if !isAdmin {
		return "", ucerr.NewForbiddenError("admin only")
	}
	return caller.Sub, nil
}

type adminCallerTxRepo interface {
	AcquireAdminRoleLockTx(ctx context.Context, tx repository.Tx) error
	HasRoleTx(ctx context.Context, tx repository.Tx, userID string, roleName domain.RoleName) (bool, error)
}

// A concurrent demotion can invalidate the initial admin check.
func requireAdminCallerTx(ctx context.Context, tx repository.Tx, repo adminCallerTxRepo, callerID, wrapPrefix string) error {
	if err := repo.AcquireAdminRoleLockTx(ctx, tx); err != nil {
		return wrapInfraErr(err, wrapPrefix+": lock admin role")
	}
	isAdmin, err := repo.HasRoleTx(ctx, tx, callerID, domain.AdminRoleName)
	if err != nil {
		return wrapInfraErr(err, wrapPrefix+": check caller admin role")
	}
	if !isAdmin {
		return ucerr.NewForbiddenError("admin only")
	}
	return nil
}
