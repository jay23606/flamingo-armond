package domain

import (
	"time"
)

// Mirror go-fsrs card states to keep the domain independent of the library.
type FSRSPhase int

// Learning and Relearning are retained for compatibility with persisted rows.
const (
	FSRSPhaseNew FSRSPhase = iota
	FSRSPhaseLearning
	FSRSPhaseReview
	FSRSPhaseRelearning
)

func (p FSRSPhase) IsValid() bool {
	return p >= FSRSPhaseNew && p <= FSRSPhaseRelearning
}

// go-fsrs clamps every computed difficulty to this range.
const (
	MinDifficulty = 1.0
	MaxDifficulty = 10.0
)

// go-fsrs' constrainStability clamps scheduler output to this range.
// Stability below the minimum for a non-New card makes go-fsrs reject the card and FSRSScheduler.Apply panic.
const (
	MinStability = 0.001
	MaxStability = 36500.0
)

func IsValidStability(s float64) bool {
	return s >= MinStability && s <= MaxStability
}

func IsValidDifficulty(d float64) bool {
	return d >= MinDifficulty && d <= MaxDifficulty
}

type FSRSState struct {
	Due           time.Time
	Stability     float64
	Difficulty    float64
	ScheduledDays int
	Reps          int
	Lapses        int
	Phase         FSRSPhase
	LastReview    time.Time
}

// These placeholders keep new cards displayable and in range, and ensure a non-zero StabilityBefore snapshot for the statistics known-review gate.
const (
	NewCardStability  = 2.5
	NewCardDifficulty = 5.0
)

func NewFSRSStateForNewCard(now time.Time) FSRSState {
	return FSRSState{
		Due:        now,
		Stability:  NewCardStability,
		Difficulty: NewCardDifficulty,
		Phase:      FSRSPhaseNew,
		LastReview: now,
	}
}
