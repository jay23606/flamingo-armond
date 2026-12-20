package usecase

import "time"

// Clock provides the current time to usecases. Only usecases read the current
// time, and they must do so through Clock. Repositories and domain code receive
// time as an argument.
type Clock interface {
	Now() time.Time
}

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }
