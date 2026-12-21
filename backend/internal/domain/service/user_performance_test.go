package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"backend/internal/domain"
)

func TestComputeMetrics(t *testing.T) {
	t.Parallel()

	// JST noon keeps the relative-day fixtures on consecutive JST learn-days.
	now := time.Date(2026, 4, 30, 3, 0, 0, 0, time.UTC)

	cases := []struct {
		name   string
		swipes []domain.SwipeRecord
		want   PerformanceMetrics
	}{
		{
			name: "stability at the learned boundary counts the review",
			swipes: []domain.SwipeRecord{
				swipeStability(domain.RatingGood, now, state(5, 9, domain.FSRSPhaseReview).Difficulty, domain.FSRSPhaseReview, 7.0, now),
			},
			want: PerformanceMetrics{
				SuccessRate:   1,
				AvgDifficulty: 0.5,
				RetentionRate: 1,
				StudyStreak:   1,
				LapseRate:     0,
				ReviewCount:   1,
			},
		},
		{
			name: "review at the end of the due's JST day is on time even across a UTC date change",
			swipes: []domain.SwipeRecord{
				swipeBefore(
					domain.RatingGood,
					time.Date(2026, 4, 30, 14, 59, 0, 0, time.UTC),
					state(5, 9, domain.FSRSPhaseReview).Difficulty,
					domain.FSRSPhaseReview,
					time.Date(2026, 4, 29, 15, 30, 0, 0, time.UTC),
				),
			},
			want: PerformanceMetrics{
				SuccessRate:   1,
				AvgDifficulty: 0.5,
				RetentionRate: 1,
				StudyStreak:   1,
				LapseRate:     0,
				ReviewCount:   1,
			},
		},
		{
			name: "review exactly at the JST midnight ending the due's day is late",
			swipes: []domain.SwipeRecord{
				swipeBefore(
					domain.RatingGood,
					time.Date(2026, 4, 29, 15, 0, 0, 0, time.UTC),
					state(5, 9, domain.FSRSPhaseReview).Difficulty,
					domain.FSRSPhaseReview,
					time.Date(2026, 4, 29, 11, 0, 0, 0, time.UTC),
				),
			},
			want: PerformanceMetrics{
				SuccessRate:   1,
				AvgDifficulty: 0.5,
				RetentionRate: 0,
				StudyStreak:   1,
				LapseRate:     0,
				ReviewCount:   1,
			},
		},
		{
			// One microsecond matches the stored timestamptz precision.
			name: "review one microsecond before the JST midnight ending the due's day is on time",
			swipes: []domain.SwipeRecord{
				swipeBefore(
					domain.RatingGood,
					time.Date(2026, 4, 29, 14, 59, 59, 999999000, time.UTC),
					state(5, 9, domain.FSRSPhaseReview).Difficulty,
					domain.FSRSPhaseReview,
					time.Date(2026, 4, 29, 11, 0, 0, 0, time.UTC),
				),
			},
			want: PerformanceMetrics{
				SuccessRate:   1,
				AvgDifficulty: 0.5,
				RetentionRate: 1,
				StudyStreak:   0,
				LapseRate:     0,
				ReviewCount:   1,
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := metricsForSwipes(tc.swipes, now)

			require.InDelta(t, tc.want.SuccessRate, got.SuccessRate, 0.000000001)
			require.InDelta(t, tc.want.AvgDifficulty, got.AvgDifficulty, 0.000000001)
			require.InDelta(t, tc.want.RetentionRate, got.RetentionRate, 0.000000001)
			require.Equal(t, tc.want.StudyStreak, got.StudyStreak)
			require.InDelta(t, tc.want.LapseRate, got.LapseRate, 0.000000001)
			require.Equal(t, tc.want.ReviewCount, got.ReviewCount)
		})
	}
}

func TestComputeMetrics_KnownReviewCount(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 4, 30, 3, 0, 0, 0, time.UTC)

	t.Run("an empty window carries the placeholder on every rate", func(t *testing.T) {
		t.Parallel()

		got := metricsForSwipes(nil, now)

		require.InDelta(t, 0.5, got.SuccessRate, 0.000000001)
		require.InDelta(t, 0.5, got.AvgDifficulty, 0.000000001)
		require.InDelta(t, 0.5, got.RetentionRate, 0.000000001)
		require.InDelta(t, 0.5, got.LapseRate, 0.000000001)
		require.Equal(t, 0, got.ReviewCount)
		require.Equal(t, 0, got.KnownReviewCount)
	})

	t.Run("swipes without gated reviews leave the known-review count at zero", func(t *testing.T) {
		t.Parallel()

		got := metricsForSwipes([]domain.SwipeRecord{
			swipeBefore(domain.RatingAgain, now, state(5, 0, domain.FSRSPhaseLearning).Difficulty, domain.FSRSPhaseNew, now),
			swipeBefore(domain.RatingEasy, now, state(5, 1, domain.FSRSPhaseReview).Difficulty, domain.FSRSPhaseLearning, now),
		}, now)

		require.Equal(t, 2, got.ReviewCount)
		require.Equal(t, 0, got.KnownReviewCount)
		require.Zero(t, got.RetentionRate)
		require.Zero(t, got.LapseRate)
	})
}

func TestComputeWindowedMetrics(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 7, 18, 3, 0, 0, 0, time.UTC)
	reviewState := state(5, 1, domain.FSRSPhaseReview)

	t.Run("includes exact cutoff boundaries", func(t *testing.T) {
		t.Parallel()

		swipes := []domain.SwipeRecord{
			swipe(domain.RatingGood, now, reviewState.Difficulty),
			swipe(domain.RatingGood, now.AddDate(0, 0, -7), reviewState.Difficulty),
			swipe(domain.RatingGood, now.AddDate(0, 0, -7).Add(-time.Nanosecond), reviewState.Difficulty),
			swipe(domain.RatingGood, now.AddDate(0, 0, -30), reviewState.Difficulty),
			swipe(domain.RatingGood, now.AddDate(0, 0, -30).Add(-time.Nanosecond), reviewState.Difficulty),
		}

		got := ComputeWindowedMetrics(tallySwipes(swipes, now), now)

		require.Equal(t, 5, got.Days365.ReviewCount)
		require.Equal(t, 4, got.Days30.ReviewCount)
		require.Equal(t, 2, got.Days7.ReviewCount)
	})
}

func TestComputeMetrics_JSTLearnDayBoundary(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 5, 2, 1, 0, 0, 0, time.UTC)

	swipes := []domain.SwipeRecord{
		swipe(domain.RatingEasy, time.Date(2026, 5, 1, 15, 30, 0, 0, time.UTC), state(5, 1, domain.FSRSPhaseReview).Difficulty),
		swipe(domain.RatingEasy, time.Date(2026, 4, 30, 15, 30, 0, 0, time.UTC), state(5, 1, domain.FSRSPhaseReview).Difficulty),
	}

	got := metricsForSwipes(swipes, now)

	require.Equal(t, 2, got.StudyStreak)
}

// An inclusive 365-day fetch window can intersect 366 learn-days.
func TestStudyStreak_ReturnsUnclampedRunLength(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 7, 18, 3, 0, 0, 0, time.UTC)
	daysSeen := make(map[string]struct{}, 366)
	for day := domain.StartOfLearnDay(now); len(daysSeen) < 366; day = day.AddDate(0, 0, -1) {
		daysSeen[domain.LearnDayKey(day)] = struct{}{}
	}

	require.Equal(t, 366, studyStreak(daysSeen, now))
}

func swipe(rating domain.Rating, reviewedAt time.Time, difficultyAfter float64) domain.SwipeRecord {
	return domain.SwipeRecord{
		Rating:          rating,
		ReviewedAt:      reviewedAt,
		DifficultyAfter: difficultyAfter,
		PhaseBefore:     domain.FSRSPhaseReview,
		StabilityBefore: domain.LearnedStabilityDays,
		DueBefore:       reviewedAt,
	}
}

func swipeStability(
	rating domain.Rating,
	reviewedAt time.Time,
	difficultyAfter float64,
	phaseBefore domain.FSRSPhase,
	stabilityBefore float64,
	dueBefore time.Time,
) domain.SwipeRecord {
	sr := swipeBefore(rating, reviewedAt, difficultyAfter, phaseBefore, dueBefore)
	sr.StabilityBefore = stabilityBefore
	return sr
}

func swipeBefore(
	rating domain.Rating,
	reviewedAt time.Time,
	difficultyAfter float64,
	phaseBefore domain.FSRSPhase,
	dueBefore time.Time,
) domain.SwipeRecord {
	return domain.SwipeRecord{
		Rating:          rating,
		ReviewedAt:      reviewedAt,
		DifficultyAfter: difficultyAfter,
		PhaseBefore:     phaseBefore,
		StabilityBefore: domain.LearnedStabilityDays,
		DueBefore:       dueBefore,
	}
}

func state(difficulty float64, scheduledDays int, cardState domain.FSRSPhase) domain.FSRSState {
	return domain.FSRSState{
		Difficulty:    difficulty,
		ScheduledDays: scheduledDays,
		Phase:         cardState,
	}
}
