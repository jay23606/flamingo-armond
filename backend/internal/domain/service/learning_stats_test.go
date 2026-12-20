package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	"backend/internal/domain"
)

// TestAggregateMastery illustrates the partition law checked by
// TestAggregateMastery_Property_PartitionsStats with MasteryTally inputs for
// three disjoint tiers across two decks. A third, unstudied deck still appears
// with zero learned and mature cards.
func TestAggregateMastery(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		tallies     []domain.MasteryTally
		totals      map[domain.CardgroupID]int
		wantMastery MasteryBreakdown
		wantDecks   []DeckMastery
	}{
		{
			name: "three disjoint tiers across two decks, deterministic sort, unstudied deck emitted",
			tallies: []domain.MasteryTally{
				{CardgroupID: "cg1", Tier: domain.TierMature, Count: 1},
				{CardgroupID: "cg1", Tier: domain.TierLearned, Count: 1},
				{CardgroupID: "cg1", Tier: domain.TierInProgress, Count: 1},
				{CardgroupID: "cg2", Tier: domain.TierMature, Count: 1},
				{CardgroupID: "cg2", Tier: domain.TierInProgress, Count: 1},
			},
			totals:      map[domain.CardgroupID]int{"cg1": 5, "cg2": 3, "cg3": 2},
			wantMastery: MasteryBreakdown{InProgress: 2, Learned: 1, Mature: 2, TotalStudied: 5},
			wantDecks: []DeckMastery{
				{CardgroupID: "cg1", TotalCards: 5, LearnedCards: 1, MatureCards: 1},
				{CardgroupID: "cg2", TotalCards: 3, LearnedCards: 0, MatureCards: 1},
				{CardgroupID: "cg3", TotalCards: 2, LearnedCards: 0, MatureCards: 0},
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mastery, decks, err := AggregateMastery(tc.tallies, tc.totals)
			require.NoError(t, err)
			require.Equal(t, tc.wantMastery, mastery)
			require.Equal(t, tc.wantDecks, decks)

			// The core accumulation invariant: the three tiers are disjoint and
			// cover every studied card.
			require.Equal(t, mastery.TotalStudied,
				mastery.InProgress+mastery.Learned+mastery.Mature,
				"tiers must sum to TotalStudied")
			for _, d := range decks {
				require.LessOrEqual(t, d.LearnedCards+d.MatureCards, d.TotalCards,
					"acquired never exceeds the denominator for deck %s", d.CardgroupID)
			}
		})
	}
}

func TestAggregateMastery_OmitsEmptyDecks(t *testing.T) {
	t.Parallel()
	_, decks, err := AggregateMastery(nil, map[domain.CardgroupID]int{"empty": 0, "unstudied": 2})
	require.NoError(t, err)
	require.Equal(t, []DeckMastery{{CardgroupID: "unstudied", TotalCards: 2}}, decks)
}

func TestAggregateMastery_UnknownTier(t *testing.T) {
	t.Parallel()
	_, _, err := AggregateMastery([]domain.MasteryTally{{Tier: 99, Count: 1}}, nil)
	require.ErrorContains(t, err, "unhandled MasteryTier 99")
}
