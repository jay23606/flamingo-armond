package service

import (
	"slices"
	"sort"
	"time"

	"github.com/rotisserie/eris"

	"backend/internal/domain"
)

// MasteryBreakdown is the disjoint three-tier count across all studied cards.
// InProgress + Learned + Mature == TotalStudied by construction.
type MasteryBreakdown struct{ InProgress, Learned, Mature, TotalStudied int }

// DeckMastery is a per-deck acquisition summary. LearnedCards and MatureCards
// are disjoint; acquired == LearnedCards + MatureCards. Because the stats
// usecase reads FSRS states and deck totals in two separate, non-transactional
// queries, a concurrent card deletion can transiently make acquired exceed
// TotalCards; consumers must clamp acquired to TotalCards at display time.
type DeckMastery struct {
	CardgroupID  domain.CardgroupID
	TotalCards   int
	LearnedCards int // disjoint: learned threshold <= stability < mature threshold
	MatureCards  int // disjoint: stability >= mature threshold
}

// StrugglingCard identifies a card the learner struggles with (high lapses /
// low stability). CardID is hydrated to a Card by the resolver.
type StrugglingCard struct {
	CardID    string
	Lapses    int
	Stability float64
}

// AggregateMastery buckets studied FSRS stats into the global three-tier
// MasteryBreakdown and a per-deck DeckMastery split. This is the definition of
// "mastered" — a card's tier is decided by domain.ClassifyMastery, so the three
// tiers are disjoint and cover every studied card (InProgress + Learned + Mature
// == len(stats) == TotalStudied).
//
// deckCardTotals is the total card count per owned deck (only decks with at
// least one card). One DeckMastery is emitted for every entry, sorted by
// CardgroupID for a deterministic order, so a deck with zero studied cards still
// appears with LearnedCards == MatureCards == 0. Studied cards whose deck is
// absent from deckCardTotals still contribute to the global breakdown but have
// no DeckMastery denominator.
//
// The default arm is defensive: domain.ClassifyMastery only ever returns the
// three known tiers, so an unhandled tier signals a domain invariant break.
func AggregateMastery(stats []domain.FSRSStat, deckCardTotals map[domain.CardgroupID]int) (MasteryBreakdown, []DeckMastery, error) {
	// perDeck accumulates the disjoint learned/mature split per cardgroup while
	// the global breakdown accrues across every studied card.
	type deckAcc struct{ learned, mature int }
	perDeck := make(map[domain.CardgroupID]*deckAcc, len(deckCardTotals))
	mastery := MasteryBreakdown{TotalStudied: len(stats)}
	for _, s := range stats {
		tier := domain.ClassifyMastery(
			domain.FSRSState{Stability: s.Stability},
			domain.LearnedStabilityDays,
			domain.MatureStabilityDays,
		)
		acc := perDeck[s.CardgroupID]
		if acc == nil {
			acc = &deckAcc{}
			perDeck[s.CardgroupID] = acc
		}
		switch tier {
		case domain.TierInProgress:
			mastery.InProgress++
		case domain.TierLearned:
			mastery.Learned++
			acc.learned++
		case domain.TierMature:
			mastery.Mature++
			acc.mature++
		default:
			return MasteryBreakdown{}, nil, eris.Errorf("service: aggregate mastery: unhandled MasteryTier %d", tier)
		}
	}

	// Emit one DeckMastery for every owned deck (from deckCardTotals), so a deck
	// with zero studied cards still appears with learned=mature=0. Sort by
	// CardgroupID for a deterministic wire order.
	deckIDs := make([]domain.CardgroupID, 0, len(deckCardTotals))
	for id := range deckCardTotals {
		deckIDs = append(deckIDs, id)
	}
	slices.Sort(deckIDs)

	decks := make([]DeckMastery, 0, len(deckIDs))
	for _, id := range deckIDs {
		acc := perDeck[id]
		var learned, mature int
		if acc != nil {
			learned, mature = acc.learned, acc.mature
		}
		decks = append(decks, DeckMastery{
			CardgroupID:  id,
			TotalCards:   deckCardTotals[id],
			LearnedCards: learned,
			MatureCards:  mature,
		})
	}
	return mastery, decks, nil
}

// TopStruggling ranks studied FSRS stats by struggle: filter to cards with at
// least one lapse, sort by (Lapses desc, Stability asc), and cap at limit. This
// is the definition of "struggling" — a card with no lapse is never struggling,
// and among lapsed cards more lapses (then lower stability) rank higher. The
// result is always non-nil (an empty, non-nil slice when no card has lapsed).
func TopStruggling(stats []domain.FSRSStat, limit int) []StrugglingCard {
	out := make([]StrugglingCard, 0, len(stats))
	for _, s := range stats {
		if s.Lapses >= 1 {
			out = append(out, StrugglingCard{CardID: s.CardID, Lapses: s.Lapses, Stability: s.Stability})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Lapses != out[j].Lapses {
			return out[i].Lapses > out[j].Lapses // more lapses first
		}
		return out[i].Stability < out[j].Stability // ties: lower stability first
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

type PerformanceMetrics struct {
	SuccessRate   float64
	AvgDifficulty float64
	RetentionRate float64
	StudyStreak   int
	LapseRate     float64
	ReviewCount   int
	// KnownReviewCount is the denominator behind RetentionRate and LapseRate: the
	// swipes in the window that passed the known-card gate. Swipes present but
	// none gated leaves both rates at a real 0; a window with no swipes at all
	// gives both the neutral 0.5 placeholder. Either way, a 0 count means "no
	// eligible reviews", never a measured rate.
	KnownReviewCount int
}

const (
	performanceWindowDays30 = 30
	performanceWindowDays7  = 7
)

// WindowedMetrics contains diagnostic snapshots for the trailing 365, 30, and
// 7-day windows. The caller supplies the already-loaded 365-day tallies.
type WindowedMetrics struct {
	Days365 PerformanceMetrics
	Days30  PerformanceMetrics
	Days7   PerformanceMetrics
}

// NewReviewTallyWindow derives all inclusive cutoffs from the same clock reading.
func NewReviewTallyWindow(now time.Time, days int) domain.ReviewTallyWindow {
	return domain.ReviewTallyWindow{
		Since:   now.AddDate(0, 0, -days),
		Since30: now.AddDate(0, 0, -performanceWindowDays30),
		Since7:  now.AddDate(0, 0, -performanceWindowDays7),
	}
}

// ComputeWindowedMetrics computes all three windows from a single 365-day tally read.
// InLast30 and InLast7 use inclusive ReviewTallyWindow bounds, so reviews exactly
// at either cutoff count toward that window. StudyStreak tracks calendar days
// across windows, so the 30- and 7-day snapshots reuse the full set's streak.
func ComputeWindowedMetrics(tallies []domain.ReviewTally, now time.Time) WindowedMetrics {
	var full, month, week reviewTotals
	daysSeen := make(map[string]struct{})
	for _, t := range tallies {
		daysSeen[t.LearnDay] = struct{}{}
		full.add(t)
		if t.InLast30 {
			month.add(t)
		}
		if t.InLast7 {
			week.add(t)
		}
	}
	streak := studyStreak(daysSeen, now)
	return WindowedMetrics{Days365: full.metrics(streak), Days30: month.metrics(streak), Days7: week.metrics(streak)}
}

type reviewTotals struct {
	reviews, successes, known, retained, lapses int
	difficultySum                               float64
}

func (r *reviewTotals) add(t domain.ReviewTally) {
	r.reviews += t.Count
	r.difficultySum += t.DifficultySum
	if t.Rating.IsSuccess() {
		r.successes += t.Count
	}
	// LapseRate and RetentionRate cover only reviews in the pre-swipe learned band (Known).
	if t.Known {
		r.known += t.Count
		if t.Rating == domain.RatingAgain {
			r.lapses += t.Count
		}
	}
	if countsAsRetained(t) {
		r.retained += t.Count
	}
}

// countsAsRetained is the single definition of the retention numerator.
func countsAsRetained(t domain.ReviewTally) bool { return t.OnTime && t.Rating != domain.RatingAgain }

func (r reviewTotals) metrics(streak int) PerformanceMetrics {
	if r.reviews == 0 {
		return PerformanceMetrics{SuccessRate: 0.5, AvgDifficulty: 0.5, RetentionRate: 0.5, LapseRate: 0.5, StudyStreak: streak}
	}
	return PerformanceMetrics{
		SuccessRate:      ratio(r.successes, r.reviews),
		AvgDifficulty:    r.difficultySum / float64(r.reviews),
		RetentionRate:    ratio(r.retained, r.known),
		StudyStreak:      streak,
		LapseRate:        ratio(r.lapses, r.known),
		ReviewCount:      r.reviews,
		KnownReviewCount: r.known,
	}
}

// studyStreak counts consecutive JST learn-days ending at the current learn-day,
// breaking on the first day with no swipe. If the current learn-day has no
// swipe, the streak is 0. The walk is bounded only by the learn-days present in
// daysSeen, and an inclusive N-day fetch window can contribute N+1 distinct
// learn-day keys — so the raw count can exceed the caller's window length by one.
// Clamping to a reported cap is the caller's job; the stats usecase does it.
func studyStreak(daysSeen map[string]struct{}, now time.Time) int {
	streak := 0
	for day := domain.StartOfLearnDay(now); ; day = day.AddDate(0, 0, -1) {
		if _, ok := daysSeen[domain.LearnDayKey(day)]; !ok {
			return streak
		}
		streak++
	}
}

func ratio(numerator, denominator int) float64 {
	if denominator == 0 {
		return 0
	}
	return float64(numerator) / float64(denominator)
}
