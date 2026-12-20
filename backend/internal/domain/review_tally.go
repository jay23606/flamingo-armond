package domain

import "time"

// ReviewTally counts reviews on one learn day that share every fact the metrics read.
// TallyReviewsByUser classifies reviews in SQL. The domain service computes the rates.
type ReviewTally struct {
	LearnDay string // LearnDayKey of the reviews
	InLast30 bool
	InLast7  bool
	Rating   Rating
	// Known requires pre-swipe stability at or above LearnedStabilityDays, the
	// same inclusive boundary as the learned tier. Requiring the Review phase
	// excludes first reviews, which start in New with placeholder stability.
	Known bool
	// OnTime means a known card was reviewed before the next JST midnight
	// after its pre-swipe due time. This matches the queue's learn-day boundary.
	// Counting elapsed UTC dates could mark a review on its due day late.
	OnTime bool
	Count  int
	// DifficultySum adds each difficulty divided by 10 and clamped to [0,1].
	// Even the easiest value, 1.0, becomes 0.1 so it cannot appear hardest.
	DifficultySum float64
}

// ReviewTallyWindow holds the inclusive lower bounds of the three windows.
type ReviewTallyWindow struct{ Since, Since30, Since7 time.Time }
