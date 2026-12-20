package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"
)

func drawReviewInput(t *rapid.T) ReviewInput {
	return ReviewInput{
		UserID: "u1", CardID: "c1", CardgroupID: "cg1",
		Rating: rapid.SampledFrom([]Rating{RatingAgain, RatingHard, RatingEasy}).Draw(t, "rating"),
		Now:    genInstant().Draw(t, "now"),
	}
}

func drawReview(t *rapid.T) (*UserCardFSRS, ReviewInput) {
	in := drawReviewInput(t)
	existing := NewUserCardFSRSForNewCard(in.UserID, in.CardID, in.Now.Add(-48*time.Hour))
	existing.State.Phase = rapid.SampledFrom([]FSRSPhase{FSRSPhaseLearning, FSRSPhaseReview, FSRSPhaseRelearning}).Draw(t, "phase")
	existing.State.Stability = rapid.Float64Range(MinStability, MaxStability).Draw(t, "stability")
	existing.State.Due = in.Now.Add(-time.Duration(rapid.Int64Range(0, int64(24*time.Hour)).Draw(t, "overdue")))
	return existing, in
}

func TestReviewCard_Property_RecordSnapshotsPriorState(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		existing, in := drawReview(t)
		before := existing.State
		scheduler := &stubScheduler{out: FSRSState{
			Phase: FSRSPhaseReview, Stability: 7, Due: in.Now.Add(24 * time.Hour),
			Difficulty: rapid.Float64Range(MinDifficulty, MaxDifficulty).Draw(t, "difficulty"),
		}}
		review, err := ReviewCard(scheduler, existing, in)
		require.NoError(t, err)
		require.Equal(t, ReviewAccepted, review.Admission)
		require.NotNil(t, review.Schedule)
		require.NotNil(t, review.Record)
		require.Equal(t, scheduler.out, review.Schedule.State)
		require.Equal(t, before.Phase, review.Record.PhaseBefore)
		require.Equal(t, before.Stability, review.Record.StabilityBefore)
		require.Equal(t, before.Due, review.Record.DueBefore)
		require.Equal(t, review.Schedule.State.Difficulty, review.Record.DifficultyAfter)
	})
}

func TestReviewCard_Property_IgnoredReturnsNoWrites(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		existing, in := drawReview(t)
		if rapid.Bool().Draw(t, "repeat") {
			existing.State.LastReview = in.Now
		} else {
			existing.State.Due = EndOfLearnDay(in.Now)
		}
		admission := existing.AdmitReview(in.Now)
		require.NotEqual(t, ReviewAccepted, admission)
		review, err := ReviewCard(nil, existing, in)
		require.NoError(t, err)
		require.Equal(t, admission, review.Admission)
		require.Nil(t, review.Schedule)
		require.Nil(t, review.Record)
	})
}

func TestReviewCard_Property_DoesNotMutateExisting(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		existing, in := drawReview(t)
		if rapid.Bool().Draw(t, "repeat") {
			existing.State.LastReview = in.Now
		}
		if rapid.Bool().Draw(t, "notDue") {
			existing.State.Due = EndOfLearnDay(in.Now)
		}
		before := *existing
		review, err := ReviewCard(&stubScheduler{out: NewFSRSStateForNewCard(in.Now)}, existing, in)
		require.NoError(t, err)
		require.Equal(t, before, *existing)
		require.NotSame(t, existing, review.Schedule)
	})
}

func TestReviewCard_NeverSeenCardIsAccepted(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		in := drawReviewInput(t)
		review, err := ReviewCard(&stubScheduler{}, nil, in)
		require.NoError(t, err)
		require.Equal(t, ReviewAccepted, review.Admission)
		require.NotNil(t, review.Schedule)
		require.NotNil(t, review.Record)
		require.Equal(t, FSRSPhaseNew, review.Record.PhaseBefore)
	})
}

func TestReviewCard_EmptyCardgroupID_ReturnsError(t *testing.T) {
	t.Parallel()
	_, err := ReviewCard(&stubScheduler{}, nil, ReviewInput{
		UserID: "u1", CardID: "c1", Rating: RatingEasy, Now: time.Unix(0, 0),
	})
	require.ErrorContains(t, err, "swipe record: cardgroupID is required")
}
