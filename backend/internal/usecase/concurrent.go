package usecase

import (
	"context"

	"github.com/rotisserie/eris"
	"golang.org/x/sync/errgroup"
)

// Recovery middleware cannot catch panics in a new goroutine.
func runConcurrently(ctx context.Context, fns ...func(context.Context) error) error {
	group, ctx := errgroup.WithContext(ctx)
	for _, fn := range fns {
		group.Go(func() (err error) {
			defer func() {
				if recovered := recover(); recovered != nil {
					err = eris.Errorf("usecase: concurrent: panic: %v", recovered)
				}
			}()
			return fn(ctx)
		})
	}
	return group.Wait()
}
