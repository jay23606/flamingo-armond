package usecase

import "context"

type Connection[T any] struct {
	Items      []T
	CountTotal func(ctx context.Context) (int64, error)
	HasNext    bool
	HasPrev    bool
	StartCur   string
	EndCur     string
	Ordering   PageOrdering
	OrderKeys  map[string]string
}

type connectionSpec[T any] struct {
	ordering PageOrdering
	id       func(T) string
	orderKey func(T) (id, key string, ok bool)
}

func buildConnection[T any](
	first int, hasAfter bool, spec connectionSpec[T],
	fetch func(want int) ([]T, error),
	count func(context.Context) (int64, error),
) (*Connection[T], error) {
	items, hasNext, hasPrev, err := assemblePage(first, hasAfter, fetch)
	if err != nil {
		return nil, err
	}
	keys := map[string]string{}
	if spec.orderKey != nil {
		keys = orderKeysOf(items, spec.orderKey)
	}
	start, end := firstLastCursor(items, spec.id)
	return &Connection[T]{
		Items:      items,
		CountTotal: count,
		HasNext:    hasNext,
		HasPrev:    hasPrev,
		StartCur:   start,
		EndCur:     end,
		Ordering:   spec.ordering,
		OrderKeys:  keys,
	}, nil
}
