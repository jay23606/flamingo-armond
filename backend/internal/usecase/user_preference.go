package usecase

import (
	"context"
	"errors"

	"github.com/rotisserie/eris"

	"backend/internal/auth"
	"backend/internal/domain"
	"backend/internal/repository"
)

type userFinder interface {
	FindByID(ctx context.Context, id string) (*domain.User, error)
}

// Refetch because a trigger refreshes updated_at.
// Preserve ErrNotFound for errors.Is and eris error-chain logs.
func refetchUser(ctx context.Context, users userFinder, id, wrap string) (*domain.User, error) {
	user, err := users.FindByID(ctx, id)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return nil, eris.Wrapf(err, "%s: user disappeared", wrap)
		case isContextDone(err):
			return nil, err
		default:
			return nil, eris.Wrap(err, wrap)
		}
	}
	return user, nil
}

// A closure lets each mutation keep its own narrow preferences interface.
func setUserPreference(
	ctx context.Context,
	upsert func(ctx context.Context, sub string) error,
	users userFinder,
	wrapPrefix string,
) (*domain.User, error) {
	caller := auth.UserFrom(ctx)
	if err := requireCallerSub(caller); err != nil {
		return nil, err
	}

	if err := upsert(ctx, caller.Sub); err != nil {
		return nil, wrapInfraErr(err, wrapPrefix)
	}

	return refetchUser(ctx, users, caller.Sub, wrapPrefix+": refetch own user row")
}
