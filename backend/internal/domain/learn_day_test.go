package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// windowMembership evaluates lastReview against the review window's two last_review
// guards and against the practice pool's inclusive lower bound.
func windowMembership(w LearnWindow, lastReview time.Time) (reviewEligible, practice bool) {
	reviewEligible = lastReview.Before(w.ReviewedBefore) && lastReview.Before(w.CreditReviewedBefore)
	practice = !lastReview.Before(w.PracticeReviewedAfter())
	return reviewEligible, practice
}

func TestLearnDay_BoundaryExamples(t *testing.T) {
	t.Parallel()

	// Use an independent JST offset so these examples pin the product boundary.
	jst := time.FixedZone("JST", 9*60*60)
	midnight := time.Date(2026, 6, 5, 0, 0, 0, 0, jst)
	utcMidnight := time.Date(2026, 6, 5, 0, 0, 0, 0, time.UTC)
	lastReview := midnight.Add(-30 * time.Minute)
	morning := midnight.Add(8 * time.Hour)
	nextMidnight := midnight.Add(24 * time.Hour)
	card := UserCardFSRS{State: FSRSState{LastReview: lastReview, Due: morning}}

	cases := []struct {
		name      string
		got, want any
	}{
		{"JST 23:59:59.999999999 is the previous learn day",
			LearnDayKey(midnight.Add(-time.Nanosecond)), "2026-06-04"},
		{"JST 00:00 starts the next learn day",
			LearnDayKey(midnight), "2026-06-05"},
		{"just before UTC midnight earns no scheduling credit",
			EarnsSchedulingCredit(lastReview, utcMidnight.Add(-time.Nanosecond)), false},
		{"UTC midnight (09:00 JST) earns scheduling credit",
			EarnsSchedulingCredit(lastReview, utcMidnight), true},
		{"reviewed at 23:30 JST and repeated at 08:00 JST on the same UTC date",
			card.AdmitReview(morning), ReviewIgnoredRepeat},
		{"due at the last nanosecond of the learn day is due today",
			DueBeforeEndOfLearnDay(nextMidnight.Add(-time.Nanosecond), morning), true},
		{"due at the next JST midnight belongs to tomorrow",
			DueBeforeEndOfLearnDay(nextMidnight, morning), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.got)
		})
	}
}
