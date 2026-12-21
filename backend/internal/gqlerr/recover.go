package gqlerr

import (
	"context"
	"runtime/debug"

	"github.com/rotisserie/eris"
)

func RecoverFunc(ctx context.Context, err any) error {
	stack := debug.Stack()
	return Internal(ctx,
		eris.Errorf("graphql: panic recovered (%T %v)\n%s", err, err, stack),
	)
}
