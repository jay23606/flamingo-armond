package model

import "context"

type TotalCountFunc func(ctx context.Context) (int64, error)
