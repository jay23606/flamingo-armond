package loader

import (
	"context"
	"errors"
	"time"

	"github.com/graph-gophers/dataloader/v7"
	"github.com/rotisserie/eris"
)

type LastSignInByUserIDLoader = dataloader.Loader[string, *time.Time]

type lastSignInReader interface {
	LastSignInByUserIDs(ctx context.Context, ids []string) (map[string]*time.Time, error)
}

func lastSignInByUserIDBatchFunc(repo lastSignInReader) dataloader.BatchFunc[string, *time.Time] {
	return func(ctx context.Context, keys []string) []*dataloader.Result[*time.Time] {
		out := make([]*dataloader.Result[*time.Time], len(keys))

		// Avoid GORM's full-table scan on empty IN queries.
		if len(keys) == 0 {
			return out
		}

		byUser, err := repo.LastSignInByUserIDs(ctx, keys)
		if err != nil {
			batchErr := err
			if !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
				batchErr = eris.Wrap(err, "loader: last sign-in by user IDs")
			}
			for i := range keys {
				out[i] = &dataloader.Result[*time.Time]{Error: batchErr}
			}
			return out
		}

		for i, k := range keys {
			out[i] = &dataloader.Result[*time.Time]{Data: byUser[k]}
		}
		return out
	}
}
