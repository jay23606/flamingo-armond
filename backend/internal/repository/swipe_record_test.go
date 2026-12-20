package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"backend/internal/domain"
	"backend/internal/repository"
)

func TestSwipeRecordRepository_CreateTxAndFind(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	cardRepo := repository.NewCardRepository(testDB.GORM)
	swipeRepo := repository.NewSwipeRecordRepository(testDB.GORM)

	card := newCard(cg.ID, "front", "back")
	require.NoError(t, cardRepo.Create(ctx, card))
	reviewedAt := time.Now().UTC().Truncate(time.Microsecond)
	stateBefore := domain.NewFSRSStateForNewCard(reviewedAt)
	stateBefore.Phase = domain.FSRSPhaseReview
	stateBefore.ScheduledDays = 3
	stateBefore.Stability = 6.6
	stateBefore.Due = reviewedAt.Add(3 * 24 * time.Hour)
	state := domain.NewFSRSStateForNewCard(reviewedAt)
	sr, err := domain.NewSwipeRecord(domain.UserID(ownerID), card.ID, cg.ID, domain.RatingEasy, reviewedAt, stateBefore, state.Difficulty)
	require.NoError(t, err)

	require.NoError(t, testDB.GORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return swipeRepo.CreateTx(ctx, tx, sr)
	}))

	var rows []struct {
		Difficulty      float64
		ReviewedAt      time.Time
		ID              string
		CardgroupID     string
		Rating          int
		PhaseBefore     int16
		StabilityBefore float64
		DueBefore       time.Time
	}
	require.NoError(t, testDB.GORM.WithContext(ctx).Table("swipe_records").
		Where("id = ?", sr.ID).Find(&rows).Error)
	require.Len(t, rows, 1)
	require.Equal(t, sr.ID, rows[0].ID)
	require.Equal(t, string(cg.ID), rows[0].CardgroupID)
	require.Equal(t, int(domain.RatingEasy), rows[0].Rating)
	require.Equal(t, int16(domain.FSRSPhaseReview), rows[0].PhaseBefore)
	require.InDelta(t, 6.6, rows[0].StabilityBefore, 0.000000001)
	require.True(t, stateBefore.Due.Equal(rows[0].DueBefore))

	require.Equal(t, state.Difficulty, rows[0].Difficulty)
	require.True(t, reviewedAt.Equal(rows[0].ReviewedAt))
}

// TestSwipeRecordRepository_OnDeleteCardgroup_CascadesSwipeRecords proves the
// swipe_records.cardgroup_id foreign key carries ON DELETE CASCADE.
//
// The fixture deliberately records the swipe against a DIFFERENT deck than the
// one holding the card: deleting a deck that owns the card would remove the swipe
// through the cards -> card_id cascade even with no cardgroup_id foreign key at
// all, so a same-deck fixture cannot tell the two constraints apart. Here the
// card survives in cgCurrent and only the cardgroup_id reference reaches the
// deleted deck, so the assertion isolates the new constraint.
//
// The alternatives this rules out:
//   - NO ACTION / RESTRICT would make the cardgroup DELETE fail outright,
//     breaking deck deletion for every user with review history.
//   - SET NULL would violate the column's NOT NULL and abort the DELETE.
func TestSwipeRecordRepository_OnDeleteCardgroup_CascadesSwipeRecords(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cgAtSwipe := insertCardgroup(t, ctx, ownerID)
	cgCurrent := insertCardgroup(t, ctx, ownerID)
	cardRepo := repository.NewCardRepository(testDB.GORM)
	swipeRepo := repository.NewSwipeRecordRepository(testDB.GORM)

	card := newCard(cgCurrent.ID, "fk cascade front", "back")
	require.NoError(t, cardRepo.Create(ctx, card))
	reviewedAt := time.Now().UTC().Truncate(time.Microsecond)
	state := domain.NewFSRSStateForNewCard(reviewedAt)
	sr, err := domain.NewSwipeRecord(domain.UserID(ownerID), card.ID, cgAtSwipe.ID, domain.RatingGood, reviewedAt, state, state.Difficulty)
	require.NoError(t, err)
	require.NoError(t, testDB.GORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return swipeRepo.CreateTx(ctx, tx, sr)
	}))

	sqlDB := sqlDBHandle(t)
	var count int
	require.NoError(t, sqlDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM public.swipe_records WHERE id = $1`, sr.ID).Scan(&count))
	require.Equal(t, 1, count, "swipe record must exist before the cardgroup delete")

	_, err = sqlDB.ExecContext(ctx, `DELETE FROM public.cardgroups WHERE id = $1`, string(cgAtSwipe.ID))
	require.NoError(t, err, "deleting the cardgroup must not be blocked by the foreign key")

	require.NoError(t, sqlDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM public.swipe_records WHERE id = $1`, sr.ID).Scan(&count))
	require.Zero(t, count, "swipe record survived the cardgroup delete: the FK is not ON DELETE CASCADE")

	// The card itself lives in a different deck and must be untouched, proving the
	// cascade travelled through cardgroup_id rather than through cards.card_id.
	survivor, err := cardRepo.FindByID(ctx, string(card.ID))
	require.NoError(t, err)
	require.Equal(t, card.ID, survivor.ID)
}
