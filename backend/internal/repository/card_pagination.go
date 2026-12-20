package repository

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"backend/internal/domain"
)

// SortOrder is the sort direction buildOrderClause and buildCursorWhere render.
type SortOrder string

const (
	SortAsc  SortOrder = "ASC"
	SortDesc SortOrder = "DESC"
)

// CardCursor is an ID boundary for paginated card queries.
type CardCursor struct {
	ID string
}

func (r *cardRepo) FindPageByCardgroup(
	ctx context.Context,
	cardgroupID string,
	after *CardCursor,
	first int,
	search *string,
) ([]*domain.Card, int64, error) {
	// Base query scoped to the cardgroup.
	base := r.db.WithContext(ctx).Model(&gormCard{}).Where("cards.cardgroup_id = ?", cardgroupID)

	// searchLikePattern trims, escapes LIKE metacharacters, and drops the
	// predicate when search is nil or blank, keeping blank-search handling
	// consistent across every paginated repository.
	if pattern, ok := searchLikePattern(search); ok {
		base = base.Where("(cards.front ILIKE ? OR cards.back ILIKE ?)", pattern, pattern)
	}

	var afterID *string
	if after != nil {
		afterID = &after.ID
	}
	page := pageQuery[gormCard, *domain.Card]{
		count:   base.Session(&gorm.Session{}),
		rows:    base.Session(&gorm.Session{}),
		order:   CardPageOrder,
		spec:    cardCursorSpec(),
		afterID: afterID,
		toDomain: func(row gormCard) (*domain.Card, error) {
			return cardToDomain(row), nil
		},
		wrap: pageQueryWrap{
			count:  "repository: count cards by cardgroup",
			cursor: "repository: build cursor where",
			find:   "repository: find page by cardgroup",
		},
	}
	return page.run(first)
}

func cardCursorSpec() cursorSpec {
	return cursorSpec{alias: "cards", orderCol: "cards." + CardPageOrder.Key.column(), isIDOrder: CardPageOrder.Key == SortByID}
}

func coalesceUserIDForJoin(userID string) string {
	if strings.TrimSpace(userID) == "" {
		return "00000000-0000-0000-0000-000000000000"
	}
	return userID
}
