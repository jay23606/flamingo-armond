package repository_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"backend/internal/domain"
	"backend/internal/repository"
)

func TestCardRepository_ControlCharacter_RoundTrips(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)

	const raw = "a\x01b"
	front, err := domain.ParseCardFront(raw)
	require.NoError(t, err)
	card := newCard(cg.ID, front.String(), "back")
	require.NoError(t, repo.Create(ctx, card))
	got, err := repo.FindByID(ctx, card.ID)
	require.NoError(t, err)
	require.Equal(t, raw, got.Front.String())
}
