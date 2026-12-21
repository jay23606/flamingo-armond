package domain

import "time"

const LearnDayUTCOffset = 9 * time.Hour

// The product assumes a Japan-resident learner, and JST has no DST, so a fixed offset avoids a tzdata dependency.
var learnDayZone = time.FixedZone("JST", int(LearnDayUTCOffset/time.Second))

func StartOfLearnDay(now time.Time) time.Time {
	local := now.In(learnDayZone)
	y, m, d := local.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, learnDayZone)
}

// JST has no DST, so Add(24h) is exact.
func EndOfLearnDay(now time.Time) time.Time {
	return StartOfLearnDay(now).Add(24 * time.Hour)
}

// go-fsrs measures elapsed days by UTC calendar-date difference; on the same date retrievability is 1
// and the recall stability growth factor exp((1-r)*W10)-1 is exactly 0.
// The zero LastReview and backward-clock guards mirror the library's New-card and hours<0 clamps.
func EarnsSchedulingCredit(lastReview, now time.Time) bool {
	if lastReview.IsZero() || now.Before(lastReview) {
		return false
	}
	return !utcCalendarDay(lastReview).Equal(utcCalendarDay(now))
}

// Explicit date construction mirrors go-fsrs. Truncate(24*time.Hour) agrees only because Go's zero time is UTC midnight.
func utcCalendarDay(t time.Time) time.Time {
	u := t.UTC()
	y, m, d := u.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func CreditReviewedBefore(now time.Time) time.Time {
	return utcCalendarDay(now)
}

func LearnDayKey(t time.Time) string { return StartOfLearnDay(t).Format(time.DateOnly) }

type LearnWindow struct {
	Now                  time.Time
	ReviewedBefore       time.Time
	DueBefore            time.Time
	CreditReviewedBefore time.Time
}

func NewLearnWindow(now time.Time) LearnWindow {
	return LearnWindow{
		Now:                  now,
		ReviewedBefore:       StartOfLearnDay(now),
		DueBefore:            EndOfLearnDay(now),
		CreditReviewedBefore: CreditReviewedBefore(now),
	}
}

func (w LearnWindow) PracticeReviewedAfter() time.Time {
	if w.CreditReviewedBefore.Before(w.ReviewedBefore) {
		return w.CreditReviewedBefore
	}
	return w.ReviewedBefore
}

func ReviewedWithinLearnDay(lastReview, now time.Time) bool {
	return !lastReview.Before(StartOfLearnDay(now))
}

func DueBeforeEndOfLearnDay(due, now time.Time) bool {
	return due.Before(EndOfLearnDay(now))
}
