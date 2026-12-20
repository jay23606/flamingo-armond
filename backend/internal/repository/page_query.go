package repository

import (
	"github.com/rotisserie/eris"
	"gorm.io/gorm"
)

// pageQuery is one connection listing: a filtered count and an ordered window over the same rows.
type pageQuery[R, T any] struct {
	count    *gorm.DB // filtered, unordered
	rows     *gorm.DB // same filter, with the select and alias the window needs
	order    PageOrder
	spec     cursorSpec
	afterID  *string // nil on the first page
	toDomain func(R) (T, error)
	wrap     pageQueryWrap
}

type pageQueryWrap struct{ count, cursor, find string }

func (q pageQuery[R, T]) total() (int64, error) {
	var total int64
	if err := q.count.Count(&total).Error; err != nil {
		return 0, eris.Wrap(err, q.wrap.count)
	}
	return total, nil
}

func (q pageQuery[R, T]) window(first int) ([]T, error) {
	rowsQuery := q.rows.Order(buildOrderClause(q.spec, q.order.Direction))
	if q.afterID != nil {
		predicate, args, err := buildCursorWhere(q.spec, q.order.Direction, *q.afterID)
		if err != nil {
			return nil, eris.Wrap(err, q.wrap.cursor)
		}
		rowsQuery = rowsQuery.Where(predicate, args...)
	}
	var rows []R
	if err := rowsQuery.Limit(first).Find(&rows).Error; err != nil {
		return nil, eris.Wrap(err, q.wrap.find)
	}
	out := make([]T, len(rows))
	for i := range rows {
		item, err := q.toDomain(rows[i])
		if err != nil {
			return nil, err
		}
		out[i] = item
	}
	return out, nil
}

// run counts before skipping the window so callers passing first=0 still receive the real count.
func (q pageQuery[R, T]) run(first int) ([]T, int64, error) {
	first = ClampPageSize(first)
	total, err := q.total()
	if err != nil {
		return nil, 0, err
	}
	if first == 0 {
		return []T{}, total, nil
	}
	items, err := q.window(first)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}
