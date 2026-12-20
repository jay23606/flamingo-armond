package usecase

import (
	"context"

	"github.com/rotisserie/eris"
	"golang.org/x/sync/errgroup"
)

// runConcurrently runs independent reads at once. The first failure cancels the rest and is
// returned. A panic in fn becomes an error: no recover middleware covers a new goroutine.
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
