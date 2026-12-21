package repository

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"backend/internal/domain"
)

type SortOrder string

const (
	SortAsc  SortOrder = "ASC"
	SortDesc SortOrder = "DESC"
)

type CardCursor struct {
	ID string
}

func cardsInGroup(db *gorm.DB, cardgroupID string, search *string) *gorm.DB {
	base := db.Model(&gormCard{}).Where("cards.cardgroup_id = ?", cardgroupID)

	if pattern, ok := searchLikePattern(search); ok {
		base = base.Where("(cards.front ILIKE ? OR cards.back ILIKE ?)", pattern, pattern)
	}
	return base
}

func (r *cardRepo) CountByCardgroup(ctx context.Context, cardgroupID string, search *string) (int64, error) {
	page := pageQuery[gormCard, *domain.Card]{
		count: cardsInGroup(r.db.WithContext(ctx), cardgroupID, search),
		wrap:  pageQueryWrap{count: "repository: count cards by cardgroup"},
	}
	return page.total()
}

func (r *cardRepo) FindPageByCardgroup(
	ctx context.Context,
	cardgroupID string,
	after *CardCursor,
	first int,
	search *string,
) ([]*domain.Card, error) {
	var afterID *string
	if after != nil {
		afterID = &after.ID
	}
	page := pageQuery[gormCard, *domain.Card]{
		rows:    cardsInGroup(r.db.WithContext(ctx), cardgroupID, search),
		order:   CardPageOrder,
		spec:    cardCursorSpec(),
		afterID: afterID,
		toDomain: func(row gormCard) (*domain.Card, error) {
			return cardToDomain(row), nil
		},
		wrap: pageQueryWrap{
			cursor: "repository: build cursor where",
			find:   "repository: find page by cardgroup",
		},
	}
	return page.window(first)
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
