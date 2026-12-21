package usecase

import (
	"context"

	"backend/internal/repository"
)

// A nil runner spares database-free tests from creating a fake. Production requires a real runner.
func runInTx(ctx context.Context, run repository.TxRunner, fn func(tx repository.Tx) error) error {
	if run == nil {
		return fn(nil)
	}
	return run(ctx, fn)
}
