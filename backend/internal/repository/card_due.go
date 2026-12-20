package repository

import (
	"context"
	"time"

	"github.com/rotisserie/eris"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"backend/internal/domain"
)

func (r *cardRepo) FindDueCardsForUser(ctx context.Context, userID domain.UserID, cardgroupID domain.CardgroupID, window domain.LearnWindow, limit int) ([]domain.DueCard, error) {
	return findDueCardsOn(r.db.WithContext(ctx), string(userID), string(cardgroupID), window, limit)
}

func (r *cardRepo) FindPracticeCardsForUser(ctx context.Context, userID domain.UserID, cardgroupID domain.CardgroupID, reviewedAfter time.Time, limit int) ([]domain.DueCard, error) {
	return findPracticeCardsOn(r.db.WithContext(ctx), string(userID), string(cardgroupID), reviewedAfter, limit)
}

// dueCardRow is the raw scan target for findDueCardsOn. It holds all cards.*
// columns as flat fields plus nullable FSRS columns from the LEFT JOIN.
// Embedding gormCard is intentionally avoided: gormCard carries a TableName()
// method that confuses GORM's embedded-struct schema parser when the outer
// scan target is a different type.
type dueCardRow struct {
	ID               string     `gorm:"column:id"`
	CardgroupID      string     `gorm:"column:cardgroup_id"`
	Front            string     `gorm:"column:front"`
	Back             string     `gorm:"column:back"`
	CreatedAt        time.Time  `gorm:"column:created_at"`
	UpdatedAt        time.Time  `gorm:"column:updated_at"`
	Position         int        `gorm:"column:position"`
	UCSUserID        *string    `gorm:"column:ucs_user_id"`
	UCSCardID        *string    `gorm:"column:ucs_card_id"`
	UCSState         *int       `gorm:"column:ucs_state"`
	UCSDue           *time.Time `gorm:"column:ucs_due"`
	UCSStability     *float64   `gorm:"column:ucs_stability"`
	UCSDifficulty    *float64   `gorm:"column:ucs_difficulty"`
	UCSReps          *int       `gorm:"column:ucs_reps"`
	UCSLapses        *int       `gorm:"column:ucs_lapses"`
	UCSLastReview    *time.Time `gorm:"column:ucs_last_review"`
	UCSScheduledDays *int       `gorm:"column:ucs_scheduled_days"`
	UCSCreatedAt     *time.Time `gorm:"column:ucs_created_at"`
}

// findDueCardsOn fetches review (due IS NOT NULL, due < DueBefore, last_review < ReviewedBefore and < CreditReviewedBefore) and unseen windows.
// The guards enforce JST learn-day exclusion and UTC-date scheduling credit; due uses the exclusive JST day end.
// Reviews sort by floor(elapsed days)/stability ASC: parameters.go:ForgettingCurve and arithmetic.go:decayAndFactor
// make R decrease with t/S; steps.go:dateDiffRaw floors elapsed days, and arithmetic.go:constrainStability clamps stability.
// Up to 2*limit rows return, reviews first then newest-added cards; OrderingPolicy interleaves without reordering either kind.
func findDueCardsOn(db *gorm.DB, userID, cardgroupID string, window domain.LearnWindow, limit int) ([]domain.DueCard, error) {
	userID = coalesceUserIDForJoin(userID)
	if limit <= 0 {
		return []domain.DueCard{}, nil
	}

	reviewRows, err := dueRowsOn(db, userID,
		"cards.cardgroup_id = ? AND ucs.due IS NOT NULL AND ucs.due < ? AND ucs.last_review < ? AND ucs.last_review < ?",
		[]any{cardgroupID, window.DueBefore, window.ReviewedBefore, window.CreditReviewedBefore},
		clause.Expr{
			SQL:  "floor(extract(epoch FROM (?::timestamptz - ucs.last_review)) / 86400) / greatest(ucs.stability, 0.001) ASC, ucs.due ASC, cards.id ASC",
			Vars: []any{window.Now},
		},
		limit,
		"repository: card: find due cards")
	if err != nil {
		return nil, err
	}

	newRows, err := dueRowsOn(db, userID,
		"cards.cardgroup_id = ? AND ucs.due IS NULL",
		[]any{cardgroupID},
		clause.Expr{SQL: "cards.created_at DESC, cards.position DESC, cards.id DESC"},
		limit,
		"repository: card: find due cards")
	if err != nil {
		return nil, err
	}

	return append(reviewRows, newRows...), nil
}

// findPracticeCardsOn fetches the FSRS-safe practice pool: cards whose last_review is
// at or after reviewedAfter. Callers pass LearnWindow.PracticeReviewedAfter(), the
// earlier of the two review-window last_review bounds, so practice is the exact
// complement of findDueCardsOn's last_review guards (due is not consulted).
// random() gives a fresh arrangement per practice round.
//
// NULL last_review (never-reviewed cards) can never satisfy `>=`, so no
// `IS NOT NULL` guard is needed.
func findPracticeCardsOn(db *gorm.DB, userID, cardgroupID string, reviewedAfter time.Time, limit int) ([]domain.DueCard, error) {
	userID = coalesceUserIDForJoin(userID)
	if limit <= 0 {
		return []domain.DueCard{}, nil
	}

	return dueRowsOn(db, userID,
		"cards.cardgroup_id = ? AND ucs.last_review >= ?",
		[]any{cardgroupID, reviewedAfter},
		clause.Expr{SQL: "random()"},
		limit,
		"repository: card: find practice cards")
}

// dueRowsOn runs the cards-with-FSRS LEFT JOIN scoped to userID with the given
// WHERE predicate, ORDER BY clause, and LIMIT. Shared by both fetches in
// findDueCardsOn and the practice fetch in findPracticeCardsOn so the
// SELECT/JOIN never drift between them. wrapMsg is supplied by the caller because
// a shared helper must not embed a caller-specific layer prefix.
func dueRowsOn(db *gorm.DB, userID, where string, whereArgs []any, order clause.Expression, limit int, wrapMsg string) ([]domain.DueCard, error) {
	var rows []dueCardRow
	if err := db.
		Table("cards").
		Select(`cards.id, cards.cardgroup_id, cards.front, cards.back, cards.created_at, cards.updated_at, cards.position,
            ucs.user_id AS ucs_user_id, ucs.card_id AS ucs_card_id, ucs.state AS ucs_state,
            ucs.due AS ucs_due, ucs.stability AS ucs_stability, ucs.difficulty AS ucs_difficulty,
            ucs.reps AS ucs_reps, ucs.lapses AS ucs_lapses, ucs.last_review AS ucs_last_review,
            ucs.scheduled_days AS ucs_scheduled_days, ucs.created_at AS ucs_created_at`).
		Joins("LEFT JOIN user_card_fsrs ucs ON ucs.user_id = ? AND ucs.card_id = cards.id", userID).
		Where(where, whereArgs...).
		Order(clause.OrderBy{Expression: order}).
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, eris.Wrap(err, wrapMsg)
	}
	return dueCardsFromRows(rows, wrapMsg)
}

// A missing LEFT JOIN row leaves Schedule nil. All schedule columns are
// non-null when ucs_card_id is present.
func dueCardsFromRows(rows []dueCardRow, wrapMsg string) ([]domain.DueCard, error) {
	out := make([]domain.DueCard, len(rows))
	for i, r := range rows {
		c := &domain.Card{
			ID:          r.ID,
			CardgroupID: domain.CardgroupID(r.CardgroupID),
			CardFace: domain.CardFace{
				Front: domain.CardText(r.Front),
				Back:  domain.CardText(r.Back),
			},
			CreatedAt: r.CreatedAt,
			UpdatedAt: r.UpdatedAt,
			Position:  r.Position,
		}
		out[i].Card = c
		if r.UCSCardID != nil {
			schedule, err := userCardFSRSToDomain(gormUserCardFSRS{
				UserID:        *r.UCSUserID,
				CardID:        *r.UCSCardID,
				State:         *r.UCSState,
				Due:           *r.UCSDue,
				Stability:     *r.UCSStability,
				Difficulty:    *r.UCSDifficulty,
				Reps:          *r.UCSReps,
				Lapses:        *r.UCSLapses,
				LastReview:    *r.UCSLastReview,
				ScheduledDays: *r.UCSScheduledDays,
				CreatedAt:     *r.UCSCreatedAt,
			})
			if err != nil {
				return nil, eris.Wrap(err, wrapMsg)
			}
			out[i].Schedule = schedule
		}
	}
	return out, nil
}
