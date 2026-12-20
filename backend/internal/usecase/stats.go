package usecase

import (
	"context"

	"github.com/rotisserie/eris"

	"backend/internal/auth"
	"backend/internal/domain"
	"backend/internal/domain/service"
)

const (
	// strugglingCardsLimit caps the struggling-card list returned to the client.
	strugglingCardsLimit = 10
	// statsWindowDays is the trailing calendar window (in days) over which the
	// diagnostic performance snapshot is computed, so studyStreak reflects real
	// calendar days rather than a swipe-count window. Window cutoffs are computed
	// on the UTC clock — mirroring the learn and swipe paths — so the AddDate
	// arithmetic matches the UTC-recorded reviewed_at values regardless of the
	// server's zone setting.
	statsWindowDays = 365
)

// StatsUsecase exposes the authenticated caller's aggregate learning
// statistics.
type StatsUsecase interface {
	MyLearningStats(ctx context.Context) (*LearningStatsResult, error)
}

// statsFSRSRepo is the narrow, consumer-defined slice of the FSRS repository the
// stats aggregate needs. Declaring it here keeps the dependency arrow correct
// and lets a fake satisfy it in tests.
type statsFSRSRepo interface {
	TallyMasteryByUser(ctx context.Context, userID string) ([]domain.MasteryTally, error)
	ListStrugglingCards(ctx context.Context, userID string, limit int) ([]domain.StrugglingCard, error)
	CountCardsByCardgroupForUser(ctx context.Context, userID string) (map[domain.CardgroupID]int, error)
}

// statsSwipeRepo is the narrow slice of the swipe-record repository the stats
// aggregate needs to compute the diagnostic performance snapshots.
type statsSwipeRepo interface {
	TallyReviewsByUser(ctx context.Context, userID string, window domain.ReviewTallyWindow) ([]domain.ReviewTally, error)
}

type statsUsecase struct {
	fsrsRepo  statsFSRSRepo
	swipeRepo statsSwipeRepo
	clock     Clock
}

// NewStats uses the system clock when clock is nil.
func NewStats(fsrsRepo statsFSRSRepo, swipeRepo statsSwipeRepo, clock Clock) StatsUsecase {
	if clock == nil {
		clock = systemClock{}
	}
	return &statsUsecase{fsrsRepo: fsrsRepo, swipeRepo: swipeRepo, clock: clock}
}

// LearningStatsResult combines mastery and review summaries with cards ranked
// by the repository. The resolver hydrates deck and card IDs via DataLoader.
type LearningStatsResult struct {
	Mastery service.MasteryBreakdown
	Decks   []service.DeckMastery
	// OwnsAnyDeck is true iff the caller owns at least one cardgroup, regardless
	// of card count. It lets the client tell a brand-new user (owns nothing) apart
	// from a user who created a deck but has not added cards yet — Decks omits
	// empty decks, so Decks alone cannot make that distinction.
	OwnsAnyDeck     bool
	Windows         service.WindowedMetrics
	StrugglingCards []domain.StrugglingCard
}

func (u *statsUsecase) MyLearningStats(ctx context.Context) (*LearningStatsResult, error) {
	caller := auth.UserFrom(ctx)
	if err := requireCallerSub(caller); err != nil {
		return nil, err // ucerr.ErrUnauthenticated — must stay unwrapped.
	}

	now := u.clock.Now().UTC()
	// One read covers the last statsWindowDays calendar days for all diagnostic
	// snapshots, so studyStreak counts consecutive days regardless of swipe volume.
	window := service.NewReviewTallyWindow(now, statsWindowDays)
	var masteryTallies []domain.MasteryTally
	var struggling []domain.StrugglingCard
	var totals map[domain.CardgroupID]int
	var tallies []domain.ReviewTally
	// Each read writes only its own variable. We use the results after all reads finish.
	err := runConcurrently(ctx,
		func(ctx context.Context) error {
			var err error
			masteryTallies, err = u.fsrsRepo.TallyMasteryByUser(ctx, caller.Sub)
			return wrapInfraErr(err, "usecase: stats: tally mastery")
		},
		func(ctx context.Context) error {
			var err error
			struggling, err = u.fsrsRepo.ListStrugglingCards(ctx, caller.Sub, strugglingCardsLimit)
			return wrapInfraErr(err, "usecase: stats: list struggling cards")
		},
		func(ctx context.Context) error {
			var err error
			totals, err = u.fsrsRepo.CountCardsByCardgroupForUser(ctx, caller.Sub)
			return wrapInfraErr(err, "usecase: stats: count cards by cardgroup")
		},
		func(ctx context.Context) error {
			var err error
			tallies, err = u.swipeRepo.TallyReviewsByUser(ctx, caller.Sub, window)
			return wrapInfraErr(err, "usecase: stats: tally reviews")
		},
	)
	if err != nil {
		return nil, err
	}

	mastery, decks, err := service.AggregateMastery(masteryTallies, totals)
	if err != nil {
		return nil, eris.Wrap(err, "usecase: stats: aggregate mastery")
	}

	windows := service.ComputeWindowedMetrics(tallies, now)
	windows.Days365 = capStreak(windows.Days365)
	windows.Days30 = capStreak(windows.Days30)
	windows.Days7 = capStreak(windows.Days7)

	if struggling == nil {
		struggling = []domain.StrugglingCard{}
	}
	return &LearningStatsResult{
		Mastery:         mastery,
		Decks:           decks,
		OwnsAnyDeck:     len(totals) > 0,
		Windows:         windows,
		StrugglingCards: struggling,
	}, nil
}

// capStreak clamps a computed streak to the fetch window's day count: the
// inclusive [now-365d, now] read intersects 366 JST learn-days, one more than
// the documented 365-day cap the schema and the client copy promise. Without the
// clamp the reported streak also oscillates between 366 and 365 across a single
// day, reading as a lost day to a learner who never missed one.
func capStreak(m service.PerformanceMetrics) service.PerformanceMetrics {
	if m.StudyStreak > statsWindowDays {
		m.StudyStreak = statsWindowDays
	}
	return m
}
