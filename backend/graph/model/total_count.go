package model

import "context"

// TotalCountFunc counts the matching rows when GraphQL resolves totalCount.
type TotalCountFunc func(ctx context.Context) (int64, error)
