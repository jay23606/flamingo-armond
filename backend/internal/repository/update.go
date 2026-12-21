package repository

import "github.com/rotisserie/eris"

// Refetch to pick up trigger changes such as updated_at.
func refetchAfterUpdate[T any](rowsAffected int64, notFoundErr error, refetch func() (*T, error), refetchErrPrefix string) (*T, error) {
	if rowsAffected == 0 {
		return nil, notFoundErr
	}
	row, err := refetch()
	if err != nil {
		if refetchErrPrefix != "" {
			return nil, eris.Wrap(err, refetchErrPrefix)
		}
		return nil, err
	}
	return row, nil
}
