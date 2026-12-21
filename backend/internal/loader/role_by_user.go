package loader

import (
	"context"
	"errors"

	"github.com/graph-gophers/dataloader/v7"
	"github.com/rotisserie/eris"

	"backend/internal/domain"
	"backend/internal/repository"
)

type RoleByUserIDLoader = dataloader.Loader[string, []*domain.Role]

func roleByUserIDBatchFunc(repo repository.UserRoleRepository) dataloader.BatchFunc[string, []*domain.Role] {
	return func(ctx context.Context, keys []string) []*dataloader.Result[[]*domain.Role] {
		out := make([]*dataloader.Result[[]*domain.Role], len(keys))

		// GORM can turn an empty IN clause into a full-table scan.
		if len(keys) == 0 {
			return out
		}

		byUser, err := repo.ListByUserIDs(ctx, keys)
		if err != nil {
			batchErr := err
			if !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
				batchErr = eris.Wrap(err, "loader: list roles by user IDs")
			}
			for i := range keys {
				out[i] = &dataloader.Result[[]*domain.Role]{Error: batchErr}
			}
			return out
		}

		for i, k := range keys {
			roles, ok := byUser[k]
			if !ok {
				roles = []*domain.Role{}
			}
			out[i] = &dataloader.Result[[]*domain.Role]{Data: roles}
		}
		return out
	}
}
