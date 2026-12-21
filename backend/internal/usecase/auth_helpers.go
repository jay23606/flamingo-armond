package usecase

import (
	"backend/internal/auth"
	"backend/internal/usecase/ucerr"
)

// Tests compare the sentinel by identity.
func requireCallerSub(caller *auth.AuthUser) error {
	if caller == nil || caller.Sub == "" {
		return ucerr.ErrUnauthenticated
	}
	return nil
}
