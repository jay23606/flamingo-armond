package service

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"backend/internal/domain"
)

// dueCard builds a DueCard fixture with a Card carrying the given ID.
// The Card's Position defaults to 0.
func dueCard(id string, state domain.FSRSPhase, due time.Time) domain.DueCard {
	return domain.DueCard{
		Card:     &domain.Card{ID: id},
		Schedule: &domain.UserCardFSRS{State: domain.FSRSState{Phase: state, Due: due}},
	}
}

func cardIDs(cards []domain.DueCard) []string {
	out := make([]string, len(cards))
	for i, card := range cards {
		out[i] = card.Card.ID
	}
	return out
}

func TestOrderingPolicy_Apply_Empty(t *testing.T) {
	t.Parallel()

	got := NewOrderingPolicy().Apply(nil, domain.DefaultNewCardRatio)
	require.Empty(t, got)

	got = NewOrderingPolicy().Apply([]domain.DueCard{}, domain.DefaultNewCardRatio)
	require.Empty(t, got)
}

func TestOrderingPolicy_Apply_MixedCompositionSlots(t *testing.T) {
	t.Parallel()

	// 20 review + 5 new. Largest-remainder distribution at 1/5 puts new cards
	// in one-based slots 3, 8, 13, 18, and 23.
	base := time.Date(2026, 5, 20, 9, 0, 0, 0, time.UTC)
	in := make([]domain.DueCard, 0, 25)
	for i := 0; i < 20; i++ {
		id := fmt.Sprintf("rev-%d", i)
		in = append(in, dueCard(id, domain.FSRSPhaseLearning, base.Add(time.Duration(i)*time.Minute)))
	}
	newSet := make(map[string]bool, 5)
	for i := 0; i < 5; i++ {
		newSet[fmt.Sprintf("new-%d", i)] = true
		in = append(in, dueCard(fmt.Sprintf("new-%d", i), domain.FSRSPhaseNew, base.Add(time.Duration(100+i)*time.Minute)))
	}

	got := NewOrderingPolicy().Apply(in, domain.DefaultNewCardRatio)
	require.Len(t, got, 25)

	for i, c := range got {
		if i%5 == 2 {
			require.True(t, newSet[c.Card.ID], "slot %d must be a new card, got %q", i, c.Card.ID)
		} else {
			require.False(t, newSet[c.Card.ID], "slot %d must be a review card, got %q", i, c.Card.ID)
		}
	}
}

func TestOrderingPolicy_Apply_PanicsOnNilCard(t *testing.T) {
	t.Parallel()

	due := []domain.DueCard{
		{Card: nil},
	}
	require.PanicsWithValue(t,
		"domain/service: OrderingPolicy.Apply: DueCard.Card must not be nil",
		func() {
			_ = NewOrderingPolicy().Apply(due, domain.DefaultNewCardRatio)
		},
	)
}

func TestInterleave_PanicsOnNonPositiveRatios(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, 5, 20, 9, 0, 0, 0, time.UTC)
	newC := []domain.DueCard{dueCard("new-0", domain.FSRSPhaseNew, base)}
	reviewC := []domain.DueCard{dueCard("rev-0", domain.FSRSPhaseReview, base)}

	require.Panics(t, func() { interleave(newC, reviewC, 0, 1) },
		"zero nRatio must panic")
	require.Panics(t, func() { interleave(newC, reviewC, 4, 0) },
		"zero rRatio must panic")
}
