package usecase

import (
	"backend/internal/auth"
	"backend/internal/usecase/ucerr"
)

// requireCallerSub returns ucerr.ErrUnauthenticated bare when caller is nil or
// has an empty Sub claim. Callers return the sentinel unchanged so that tests
// can compare it by identity. Classification does not depend on this:
// gqlerr.FromUsecaseError uses errors.Is, which also matches through an eris wrap.
func requireCallerSub(caller *auth.AuthUser) error {
	if caller == nil || caller.Sub == "" {
		return ucerr.ErrUnauthenticated
	}
	return nil
}
