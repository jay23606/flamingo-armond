package usecase

import (
	"bytes"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"backend/internal/domain"
	"backend/internal/domain/service"
)

// newSwipeLearnDayFixture builds a swipe usecase whose card and cardgroup
// repositories resolve "card-1" in "cg-1" owned by "user-1". existing is the
// FSRS row FindByUserAndCardIDsTx returns; pass nil for the brand-new-card path
// where no row exists yet. The concrete usecase receives the fixed clock after
// construction so the public constructor signatures remain unchanged.
func newSwipeLearnDayFixture(existing *domain.UserCardFSRS, now time.Time, logger *slog.Logger) (SwipeUsecase, *mockSwipeRecordRepoForSwipe) {
	byCardID := map[string]*domain.UserCardFSRS{}
	if existing != nil {
		byCardID[existing.CardID] = existing
	}
	if logger == nil {
		logger = newTestLogger()
	}
	userFSRSRepo := &mockUserCardFSRSRepository{byCardID: byCardID}
	swipeRepo := &mockSwipeRecordRepoForSwipe{}
	tx := fakeTxRunner()
	uc := NewSwipeUsecaseWithTx(
		&mockCardRepository{
			findResult: &domain.Card{
				ID:          "card-1",
				CardgroupID: domain.CardgroupID("cg-1"),
			},
		},
		&mockCardgroupRepoForCard{
			findResult: &domain.Cardgroup{ID: domain.CardgroupID("cg-1"), OwnerID: "user-1"},
		},
		swipeRepo,
		service.NewFSRSScheduler(),
		tx,
		userFSRSRepo,
		logger,
	)
	uc.(*swipeUsecase).clock = fixedClock{now: now}
	return uc, swipeRepo
}

// reviewedCardFSRS returns an already-reviewed FSRS row for "card-1" whose
// LastReview is lastReview and whose Due is one day later, with non-zero counters.
// A same-learn-day fixture is therefore also not due before the learn-day end, so
// the same-learn-day repeat test checks the log to pin that the replay guard
// runs first.
func reviewedCardFSRS(lastReview time.Time) *domain.UserCardFSRS {
	return &domain.UserCardFSRS{
		UserID: domain.UserID("user-1"),
		CardID: "card-1",
		State: domain.FSRSState{
			Due:           lastReview.Add(24 * time.Hour),
			Stability:     12.5,
			Difficulty:    5.5,
			ScheduledDays: 1,
			Reps:          3,
			Lapses:        1,
			Phase:         domain.FSRSPhaseReview,
			LastReview:    lastReview,
		},
	}
}

func swipeCard1WithRating(uc SwipeUsecase, rating domain.Rating) (HandleSwipeOutcome, error) {
	return uc.HandleSwipe(authedCtx("user-1"), HandleSwipeInput{
		CardID:      "card-1",
		CardgroupID: "cg-1",
		Rating:      int(rating),
	})
}

// TestSwipeUsecase_HandleSwipe_SameLearnDayRepeat_IsSuccessShapedNoOp pins the
// write-side complement of the learn-queue invariant: a second review of the
// same card within the same JST learn day neither advances the schedule nor
// writes a second swipe record, yet still returns the success outcome so a
// replayed request needs no special client handling.
func TestSwipeUsecase_HandleSwipe_SameLearnDayRepeat_IsSuccessShapedNoOp(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 6, 5, 3, 0, 0, 0, time.UTC)
	lastReview := domain.StartOfLearnDay(now).Add(time.Minute)
	existing := reviewedCardFSRS(lastReview)
	before := existing.State
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	uc, swipeRepo := newSwipeLearnDayFixture(existing, now, logger)

	// The schedule map is keyed by the stored spelling of the locked ID.
	outcome, err := uc.HandleSwipe(authedCtx("user-1"), HandleSwipeInput{CardID: "CARD-1", CardgroupID: "cg-1", Rating: int(domain.RatingEasy)})

	require.NoError(t, err)
	require.Contains(t, buf.String(), `"msg":"swipe: repeat review ignored"`)
	require.NotContains(t, buf.String(), `"msg":"swipe: not-due review ignored"`)
	require.NotNil(t, outcome.Swipe, "an ignored repeat must still return the success variant")
	require.Equal(t, "card-1", outcome.Swipe.CardID, "an ignored repeat still echoes the card id")
	require.Nil(t, outcome.Validation, "an ignored repeat is not a user-input error")
	require.Nil(t, swipeRepo.schedule, "the FSRS row must not be re-upserted")
	require.Nil(t, swipeRepo.created, "no second swipe record may be written")
	require.Equal(t, before, existing.State, "the scheduling state must be left byte-identical")
	require.Equal(t, 3, existing.State.Reps)
	require.Equal(t, 1, existing.State.Lapses)
	require.InDelta(t, 12.5, existing.State.Stability, 0)
}

// TestSwipeUsecase_HandleSwipe_StaleTabNextMorning_NotDueIgnored replays the
// stale-tab counterexample: a Hard at 21:00 JST schedules the card two days out,
// and a second rating from the same tab at 09:00 JST the next morning passes
// both replay rules yet targets a card the learn queue does not serve. It must
// be ignored without rescheduling the card.
func TestSwipeUsecase_HandleSwipe_StaleTabNextMorning_NotDueIgnored(t *testing.T) {
	t.Parallel()

	day0 := time.Date(2026, 9, 28, 12, 0, 0, 0, time.UTC) // 21:00 JST
	uc0, repo0 := newSwipeLearnDayFixture(nil, day0, nil)
	_, err := swipeCard1WithRating(uc0, domain.RatingHard)
	require.NoError(t, err)
	existing := repo0.schedule
	require.NotNil(t, existing)
	require.True(t, existing.State.Due.Equal(time.Date(2026, 9, 30, 12, 0, 0, 0, time.UTC)),
		"a first Hard at 21:00 JST must schedule the card two days out, got %s", existing.State.Due)
	before := existing.State

	day1 := time.Date(2026, 9, 29, 0, 0, 0, 0, time.UTC) // 09:00 JST
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	uc1, swipe1 := newSwipeLearnDayFixture(existing, day1, logger)

	outcome, err := swipeCard1WithRating(uc1, domain.RatingHard)

	require.NoError(t, err)
	require.NotNil(t, outcome.Swipe, "an ignored not-due rating must still return the success variant")
	require.Nil(t, outcome.Validation, "an ignored not-due rating is not a user-input error")
	require.Nil(t, swipe1.schedule, "a not-due rating must not upsert the FSRS row")
	require.Nil(t, swipe1.created, "a not-due rating must not write a swipe record")
	require.Equal(t, before, existing.State, "the scheduling state must be left byte-identical")
	require.Contains(t, buf.String(), `"msg":"swipe: not-due review ignored"`)
	require.Contains(t, buf.String(), `"card_id":"card-1"`)
	require.Contains(t, buf.String(), `"due":"2026-09-30T12:00:00Z"`)
	require.Contains(t, buf.String(), `"learn_day_end":"2026-09-30T00:00:00+09:00"`)
	require.NotContains(t, buf.String(), `"msg":"swipe: repeat review ignored"`)
}
