package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDueCard_IsNew(t *testing.T) {
	t.Parallel()
	require.True(t, DueCard{}.IsNew())
	for _, tc := range []struct {
		phase FSRSPhase
		want  bool
	}{
		{FSRSPhaseNew, true},
		{FSRSPhaseLearning, false},
		{FSRSPhaseReview, false},
		{FSRSPhaseRelearning, false},
	} {
		d := DueCard{Schedule: &UserCardFSRS{State: FSRSState{Phase: tc.phase}}}
		require.Equal(t, tc.want, d.IsNew(), "phase %d", tc.phase)
	}
}
