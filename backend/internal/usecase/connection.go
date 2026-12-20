package usecase

// Connection is one served page of a Relay listing. StartCur and EndCur are raw ids.
// A zero Ordering means the connection's order key is immutable and its cursors stay on v1.
type Connection[T any] struct {
	Items      []T
	TotalCount int64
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
	orderKey func(T) (id, key string, ok bool) // nil when the cursor needs no key
}

func buildConnection[T any](
	first int, hasAfter bool, spec connectionSpec[T],
	fetch func(want int) ([]T, int64, error),
) (*Connection[T], error) {
	var total int64
	items, hasNext, hasPrev, err := assemblePage(first, hasAfter, func(want int) ([]T, error) {
		rows, count, err := fetch(want)
		total = count
		return rows, err
	})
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
		TotalCount: total,
		HasNext:    hasNext,
		HasPrev:    hasPrev,
		StartCur:   start,
		EndCur:     end,
		Ordering:   spec.ordering,
		OrderKeys:  keys,
	}, nil
}
