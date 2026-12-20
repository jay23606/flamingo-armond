package domain

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"
)

// TestFSRSPhaseIsValid pins the recognised-phase predicate. Every consumer of a
// persisted phase gates on it: the repository read guard rejects the row, and
// FSRSScheduler.Apply panics rather than feeding an unrecognised value to a
// library dispatch that has no default arm. Widening the range would let a
// corrupt column reach both.
func TestFSRSPhaseIsValid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input FSRSPhase
		want  bool
	}{
		{"new", FSRSPhaseNew, true},
		{"learning", FSRSPhaseLearning, true},
		{"review", FSRSPhaseReview, true},
		{"relearning", FSRSPhaseRelearning, true},
		{"below the lowest constant", -1, false},
		{"one past the highest constant", 4, false},
		{"far out of range", 99, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, tc.input.IsValid())
		})
	}
}

// The scheduler can emit both endpoints of each closed range.
func TestFSRSRanges_Property(t *testing.T) {
	t.Parallel()

	ranges := []struct {
		name     string
		min, max float64
		valid    func(float64) bool
	}{
		{"stability", MinStability, MaxStability, IsValidStability},
		{"difficulty", MinDifficulty, MaxDifficulty, IsValidDifficulty},
	}
	for _, r := range ranges {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			edges := []float64{
				r.min, r.max,
				math.Nextafter(r.min, math.Inf(-1)),
				math.Nextafter(r.min, math.Inf(1)),
				math.Nextafter(r.max, math.Inf(-1)),
				math.Nextafter(r.max, math.Inf(1)),
				math.NaN(), math.Inf(-1), math.Inf(1),
			}
			rapid.Check(t, func(t *rapid.T) {
				inside := rapid.Float64Range(r.min, r.max).Draw(t, "inside")
				arbitrary := math.Float64frombits(rapid.Uint64().Draw(t, "bits"))
				for _, value := range append([]float64{inside, arbitrary}, edges...) {
					want := value >= r.min && value <= r.max
					require.Equal(t, want, r.valid(value), "%s=%v", r.name, value)
				}
			})
		})
	}
}
