package service

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"backend/internal/domain"
)

func genMasteryTally() *rapid.Generator[domain.MasteryTally] {
	return rapid.Custom(func(t *rapid.T) domain.MasteryTally {
		return domain.MasteryTally{
			CardgroupID: rapid.SampledFrom([]domain.CardgroupID{"cg0", "cg1", "cg2", "cg3"}).Draw(t, "cg"),
			Tier:        rapid.SampledFrom([]domain.MasteryTier{domain.TierInProgress, domain.TierLearned, domain.TierMature}).Draw(t, "tier"),
			Count:       rapid.IntRange(1, 50).Draw(t, "count"),
		}
	})
}

// TestAggregateMastery_Property_PartitionsStats checks that each MasteryTally
// contributes its count to exactly one global tier and that each non-empty deck
// has one DeckMastery with its learned and mature counts, sorted by deck ID.
func TestAggregateMastery_Property_PartitionsStats(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		tallies := rapid.SliceOfN(genMasteryTally(), 0, 30).Draw(t, "tallies")
		totals := rapid.MapOf(rapid.SampledFrom([]domain.CardgroupID{"cg0", "cg1", "cg2", "cg9"}), rapid.IntRange(0, 50)).Draw(t, "totals")

		var want MasteryBreakdown
		perDeck := map[domain.CardgroupID][2]int{}
		for _, s := range tallies {
			want.TotalStudied += s.Count
			acc := perDeck[s.CardgroupID]
			switch s.Tier {
			case domain.TierInProgress:
				want.InProgress += s.Count
			case domain.TierLearned:
				want.Learned += s.Count
				acc[0] += s.Count
			case domain.TierMature:
				want.Mature += s.Count
				acc[1] += s.Count
			}
			perDeck[s.CardgroupID] = acc
		}
		ids := make([]domain.CardgroupID, 0, len(totals))
		for id, count := range totals {
			if count > 0 {
				ids = append(ids, id)
			}
		}
		slices.Sort(ids)
		wantDecks := make([]DeckMastery, 0, len(ids))
		for _, id := range ids {
			wantDecks = append(wantDecks, DeckMastery{CardgroupID: id, TotalCards: totals[id], LearnedCards: perDeck[id][0], MatureCards: perDeck[id][1]})
		}

		got, decks, err := AggregateMastery(tallies, totals)
		require.NoError(t, err)
		require.Equal(t, want, got)
		require.Equal(t, wantDecks, decks)
	})
}
