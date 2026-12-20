package repository

import (
	"context"
	"time"

	"github.com/rotisserie/eris"
	"gorm.io/gorm"
)

// gormMasterCatalogRow is the flat scan target used by findCatalogPage (and
// therefore by both FindPublishedPage and FindPageAnyStatus). It holds
// every master_cardgroups column as a flat field plus the derived card_count
// produced by the correlated COUNT. Embedding gormMasterCardgroup is
// intentionally avoided: gormMasterCardgroup carries a TableName() method that
// confuses GORM's embedded-struct schema parser when the outer scan target is a
// different type, silently leaving every embedded column at its Go zero value.
type gormMasterCatalogRow struct {
	ID               string    `gorm:"column:id"`
	Name             string    `gorm:"column:name"`
	Description      *string   `gorm:"column:description"`
	Version          int       `gorm:"column:version"`
	Status           string    `gorm:"column:status"`
	IsDefaultStarter bool      `gorm:"column:is_default_starter"`
	SortOrder        int       `gorm:"column:sort_order"`
	CreatedAt        time.Time `gorm:"column:created_at"`
	UpdatedAt        time.Time `gorm:"column:updated_at"`
	CardCount        int64     `gorm:"column:card_count"`
}

// toGorm rebuilds the gormMasterCardgroup view of the row so the shared
// masterCardgroupToDomain conversion remains the single domain boundary.
func (r gormMasterCatalogRow) toGorm() gormMasterCardgroup {
	return gormMasterCardgroup{
		ID:               r.ID,
		Name:             r.Name,
		Description:      r.Description,
		Version:          r.Version,
		Status:           r.Status,
		IsDefaultStarter: r.IsDefaultStarter,
		SortOrder:        r.SortOrder,
		CreatedAt:        r.CreatedAt,
		UpdatedAt:        r.UpdatedAt,
	}
}

// CountCards returns the number of master cards belonging to the given master
// cardgroup.
func (r *masterCardgroupRepo) CountCards(ctx context.Context, masterCardgroupID string) (int64, error) {
	return countMasterCards(r.db.WithContext(ctx), masterCardgroupID)
}

// CountCardsTx counts the deck's cards using the caller's transaction.
func (r *masterCardgroupRepo) CountCardsTx(ctx context.Context, tx Tx, masterCardgroupID string) (int64, error) {
	return countMasterCards(tx.conn().WithContext(ctx), masterCardgroupID)
}

func countMasterCards(db *gorm.DB, masterCardgroupID string) (int64, error) {
	var total int64
	if err := db.Table("master_cards").
		Where("master_cardgroup_id = ?", masterCardgroupID).
		Count(&total).Error; err != nil {
		return 0, eris.Wrap(err, "repository: master cardgroup: count cards")
	}
	return total, nil
}

// masterCatalogCursorSpec describes the catalog aggregate's cursor geometry.
// The catalog orders by `sort_order`, so isIDOrder is always false and both the
// primary sort column and the `mcg.id` tie-break are always emitted. The columns
// are prefixed with the `mcg` alias used by findCatalogPage.
func masterCatalogCursorSpec(c *MasterCatalogCursor) cursorSpec {
	return cursorSpec{
		alias:      "mcg",
		orderCol:   "mcg." + MasterCatalogPageOrder.Key.column(),
		isIDOrder:  MasterCatalogPageOrder.Key == SortByID,
		fieldValue: func() (any, error) { return masterCatalogCursorFieldValue(c) },
	}
}

// masterCatalogCursorFieldValue returns the cursor's sort_order value. The
// usecase layer hydrates it before calling FindPublishedPage or
// FindPageAnyStatus, so a nil is a caller bug.
func masterCatalogCursorFieldValue(c *MasterCatalogCursor) (any, error) {
	if c.SortOrder != nil {
		return *c.SortOrder, nil
	}
	return nil, eris.New("repository: master cardgroup: cursor missing sort_order column")
}

// catalogMatching keeps totalCount aligned with walkable rows across both table aliases.
func catalogMatching(db *gorm.DB, alias string, publishedOnly bool, search *string) *gorm.DB {
	if publishedOnly {
		db = whereCatalogVisible(db, alias)
	}
	if pattern, ok := searchLikePattern(search); ok {
		db = db.Where(alias+".name ILIKE ?", pattern)
	}
	return db
}

func (r *masterCardgroupRepo) CountPublished(ctx context.Context, search *string) (int64, error) {
	return r.countCatalog(ctx, true, search)
}

func (r *masterCardgroupRepo) CountAnyStatus(ctx context.Context, search *string) (int64, error) {
	return r.countCatalog(ctx, false, search)
}

func (r *masterCardgroupRepo) countCatalog(ctx context.Context, publishedOnly bool, search *string) (int64, error) {
	db := r.db.WithContext(ctx).Model(&gormMasterCardgroup{})
	page := pageQuery[gormMasterCatalogRow, *MasterCatalogItem]{
		count: catalogMatching(db, "master_cardgroups", publishedOnly, search),
		wrap:  pageQueryWrap{count: "repository: master cardgroup: count catalog page"},
	}
	return page.total()
}

// findCatalogPage paginates the public and admin catalog lists. When
// publishedOnly is set, its read filters mirror
// domain.MasterCardgroup.IsCatalogVisible.
func (r *masterCardgroupRepo) findCatalogPage(
	ctx context.Context,
	after *MasterCatalogCursor,
	first int,
	search *string,
	publishedOnly bool,
) ([]*MasterCatalogItem, error) {
	q := r.db.WithContext(ctx).
		Table("master_cardgroups AS mcg").
		Select("mcg.*, (SELECT COUNT(*) FROM master_cards mc WHERE mc.master_cardgroup_id = mcg.id) AS card_count")
	q = catalogMatching(q, "mcg", publishedOnly, search)

	var afterID *string
	if after != nil {
		afterID = &after.ID
	}
	page := pageQuery[gormMasterCatalogRow, *MasterCatalogItem]{
		rows:    q,
		order:   MasterCatalogPageOrder,
		spec:    masterCatalogCursorSpec(after),
		afterID: afterID,
		toDomain: func(row gormMasterCatalogRow) (*MasterCatalogItem, error) {
			cg, err := masterCardgroupToDomain(row.toGorm())
			if err != nil {
				return nil, err
			}
			return &MasterCatalogItem{Cardgroup: cg, CardCount: row.CardCount}, nil
		},
		wrap: pageQueryWrap{
			cursor: "repository: master cardgroup: build catalog cursor where",
			find:   "repository: master cardgroup: find catalog page",
		},
	}
	return page.window(first)
}

// FindPublishedPage returns the cursor-paginated published catalog list (drafts
// and published-but-empty decks excluded). Order is (sort_order ASC, id ASC) so
// cursors stay deterministic even when two decks share a sort_order.
func (r *masterCardgroupRepo) FindPublishedPage(
	ctx context.Context,
	after *MasterCatalogCursor,
	first int,
	search *string,
) ([]*MasterCatalogItem, error) {
	return r.findCatalogPage(ctx, after, first, search, true)
}

// FindPageAnyStatus returns the cursor-paginated admin catalog list (drafts and
// published-but-empty decks included). Identical to FindPublishedPage but
// without the catalog-visibility filter, so an admin can still find and fix a
// published deck that has lost all of its cards.
func (r *masterCardgroupRepo) FindPageAnyStatus(
	ctx context.Context,
	after *MasterCatalogCursor,
	first int,
	search *string,
) ([]*MasterCatalogItem, error) {
	return r.findCatalogPage(ctx, after, first, search, false)
}
