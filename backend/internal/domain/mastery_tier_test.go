package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestMasteryStabilityDays_DefaultBoundaries confirms the shipped thresholds.
func TestMasteryStabilityDays_DefaultBoundaries(t *testing.T) {
	t.Parallel()
	require.Equal(t, 7.0, LearnedStabilityDays)
	require.Equal(t, 21.0, MatureStabilityDays)

	require.Equal(t, [...]float64{7, 21}, MasteryTierBounds)
	require.Less(t, MasteryTierBounds[0], MasteryTierBounds[1])
}
