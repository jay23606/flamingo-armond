package resolver

import (
	"context"
	"errors"

	"github.com/rotisserie/eris"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"backend/internal/auth"
	"backend/internal/domain"
	"backend/internal/gqlerr"
	"backend/internal/loader"
)

func loadersOrInternal(ctx context.Context) (*loader.Loaders, *gqlerror.Error) {
	loaders := loader.For(ctx)
	if loaders == nil {
		return nil, gqlerr.Internal(ctx, eris.New("loader: middleware not installed for /query"))
	}
	return loaders, nil
}

func requireSelfOrAdmin(ctx context.Context, loaders *loader.Loaders, targetID string, label string) *gqlerror.Error {
	caller := auth.UserFrom(ctx)
	if caller == nil || caller.Sub == "" {
		return gqlerr.Unauthenticated()
	}
	callerID, targetUserID := domain.UserID(caller.Sub), domain.UserID(targetID)
	if domain.CanViewPrivilegedUserField(callerID, targetUserID, nil) {
		return nil
	}

	callerRoles, err := loaders.RoleByUserID.Load(ctx, caller.Sub)()
	if err != nil {
		return classifyLoaderErr(ctx, err, label)
	}
	if !domain.CanViewPrivilegedUserField(callerID, targetUserID, domain.NewRoleSet(callerRoles...)) {
		return gqlerr.NewForbidden("admin only")
	}
	return nil
}

func classifyLoaderErr(ctx context.Context, err error, label string) *gqlerror.Error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return gqlerr.Cancelled(ctx, err)
	}
	return gqlerr.Internal(ctx, eris.Wrap(err, label))
}

func newNoVariantSetError(ctx context.Context, name string) *gqlerror.Error {
	return gqlerr.Internal(ctx, eris.New("resolver: "+name+" has no variant set"))
}
