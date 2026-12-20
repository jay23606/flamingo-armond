package usecase

import (
	"context"

	"backend/internal/repository"
)

// runInTx executes fn inside run's transaction. When tests pass a nil runner,
// runInTx invokes fn with a nil handle. Production always wires a real runner.
// Methods that require a transaction for correctness use runInTx so tests
// without a database do not need to fabricate a runner.
func runInTx(ctx context.Context, run repository.TxRunner, fn func(tx repository.Tx) error) error {
	if run == nil {
		return fn(nil)
	}
	return run(ctx, fn)
}
