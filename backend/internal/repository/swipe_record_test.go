package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"backend/internal/domain"
	"backend/internal/repository"
)

func insertSwipeRecord(ctx context.Context, tx *gorm.DB, sr *domain.SwipeRecord) error {
	return tx.WithContext(ctx).Exec(`
 INSERT INTO swipe_records (id,user_id,card_id,cardgroup_id,rating,reviewed_at,difficulty,phase_before,stability_before,due_before)
 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, sr.ID, sr.UserID, sr.CardID, sr.CardgroupID, sr.Rating, sr.ReviewedAt, sr.DifficultyAfter, sr.PhaseBefore, sr.StabilityBefore, sr.DueBefore).Error
}

func swipeReviewFixture(t *testing.T, ctx context.Context) domain.CardReview {
	t.Helper()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	card := newCard(cg.ID, "front", "back")
	require.NoError(t, repository.NewCardRepository(testDB.GORM).Create(ctx, card))
	now := time.Now().UTC().Truncate(time.Microsecond)
	schedule := domain.NewUserCardFSRSForNewCard(domain.UserID(ownerID), card.ID, now)
	before := schedule.State
	before.Phase = domain.FSRSPhaseReview
	before.Stability = 6.6
	before.Due = now.Add(3 * 24 * time.Hour)
	sr, err := domain.NewSwipeRecord(schedule.UserID, card.ID, cg.ID, domain.RatingEasy, now, before, schedule.State.Difficulty)
	require.NoError(t, err)
	return domain.CardReview{Admission: domain.ReviewAccepted, Schedule: schedule, Record: sr}
}

func TestSwipeRecordRepository_SaveReviewTx_WritesBoth(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	review := swipeReviewFixture(t, ctx)
	repo := repository.NewSwipeRecordRepository(testDB.GORM)
	fsrs := repository.NewUserCardFSRSRepository(testDB.GORM)
	sr := review.Record
	created := review.Schedule.CreatedAt
	saveAndCheck := func(count int64) {
		t.Helper()
		require.NoError(t, repo.SaveReviewTx(ctx, repository.NewTxForTest(testDB.GORM), review))
		got, err := fsrs.FindByUserAndCardIDs(ctx, string(sr.UserID), []string{sr.CardID})
		require.NoError(t, err)
		actual := got[sr.CardID]
		require.NotNil(t, actual)
		require.True(t, created.Equal(actual.CreatedAt))
		want := review.Schedule.State
		actual.State.Due = actual.State.Due.UTC()
		actual.State.LastReview = actual.State.LastReview.UTC()
		require.Equal(t, want, actual.State)
		var n int64
		require.NoError(t, testDB.GORM.Table("swipe_records").Where("user_id = ? AND card_id = ?", sr.UserID, sr.CardID).Count(&n).Error)
		require.Equal(t, count, n)
	}
	saveAndCheck(1)
	next := created.Add(24 * time.Hour)
	record, err := domain.NewSwipeRecord(sr.UserID, sr.CardID, sr.CardgroupID, domain.RatingGood, next, review.Schedule.State, 4)
	require.NoError(t, err)
	review.Record = record
	review.Schedule.CreatedAt = next
	review.Schedule.State = domain.FSRSState{Phase: domain.FSRSPhaseReview, Due: next.Add(48 * time.Hour), Stability: 3, Difficulty: 4, Reps: 2, Lapses: 1, LastReview: next, ScheduledDays: 2}
	saveAndCheck(2)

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
	require.Equal(t, string(sr.CardgroupID), rows[0].CardgroupID)
	require.Equal(t, int(domain.RatingEasy), rows[0].Rating)
	require.Equal(t, int16(domain.FSRSPhaseReview), rows[0].PhaseBefore)
	require.InDelta(t, 6.6, rows[0].StabilityBefore, 0.000000001)
	require.True(t, sr.DueBefore.Equal(rows[0].DueBefore))

	require.Equal(t, sr.DifficultyAfter, rows[0].Difficulty)
	require.True(t, sr.ReviewedAt.Equal(rows[0].ReviewedAt))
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

	card := newCard(cgCurrent.ID, "fk cascade front", "back")
	require.NoError(t, cardRepo.Create(ctx, card))
	reviewedAt := time.Now().UTC().Truncate(time.Microsecond)
	state := domain.NewFSRSStateForNewCard(reviewedAt)
	sr, err := domain.NewSwipeRecord(domain.UserID(ownerID), card.ID, cgAtSwipe.ID, domain.RatingGood, reviewedAt, state, state.Difficulty)
	require.NoError(t, err)
	require.NoError(t, testDB.GORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return insertSwipeRecord(ctx, tx, sr)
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

func TestSwipeRecordRepository_SaveReviewTx_FailureWritesNothing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	review := swipeReviewFixture(t, ctx)
	review.Record.CardgroupID = "00000000-0000-0000-0000-000000000000"
	// Use autocommit so an outer rollback cannot mask a partial write.
	err := repository.NewSwipeRecordRepository(testDB.GORM).SaveReviewTx(ctx, repository.NewTxForTest(testDB.GORM), review)
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	require.Equal(t, "23503", pgErr.Code)
	for _, table := range []string{"user_card_fsrs", "swipe_records"} {
		var n int64
		require.NoError(t, testDB.GORM.Table(table).Where("card_id = ?", review.Record.CardID).Count(&n).Error)
		require.Zero(t, n)
	}
}

func TestSwipeRecordRepository_SaveReviewTx_RejectsUnacceptedReview(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	review := swipeReviewFixture(t, ctx)
	repo := repository.NewSwipeRecordRepository(testDB.GORM)
	require.Error(t, repo.SaveReviewTx(ctx, repository.NewTxForTest(testDB.GORM), domain.CardReview{Record: review.Record}))
	require.Error(t, repo.SaveReviewTx(ctx, repository.NewTxForTest(testDB.GORM), domain.CardReview{Schedule: review.Schedule}))
	for _, table := range []string{"user_card_fsrs", "swipe_records"} {
		var n int64
		require.NoError(t, testDB.GORM.Table(table).Where("card_id = ?", review.Record.CardID).Count(&n).Error)
		require.Zero(t, n)
	}
}
