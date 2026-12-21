package usecase

import (
	"context"
	"errors"

	"github.com/rotisserie/eris"
)

func isContextDone(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// Wrapping cancellation or deadline errors would break identity checks.
func wrapInfraErr(err error, prefix string) error {
	if isContextDone(err) {
		return err
	}
	return eris.Wrap(err, prefix)
}
