package usecase

import "time"

// Only usecases may read the current time, and only through Clock.
type Clock interface {
	Now() time.Time
}

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }
