package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"backend/internal/domain"
	"backend/internal/repository"
)

func TestUserCardFSRSRepository_FindByUserAndCardIDs(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	cardRepo := repository.NewCardRepository(testDB.GORM)
	ucsRepo := repository.NewUserCardFSRSRepository(testDB.GORM)

	card := newCard(cg.ID, "front", "back")
	require.NoError(t, cardRepo.Create(ctx, card))

	now := time.Now().UTC().Truncate(time.Microsecond)
	first := domain.NewUserCardFSRSForNewCard(domain.UserID(ownerID), card.ID, now)
	first.State.Reps = 1
	first.State.Due = now.Add(time.Hour)

	require.NoError(t, testDB.GORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return upsertUserCardFSRSTx(ctx, tx, first)
	}))

	got, err := ucsRepo.FindByUserAndCardIDs(ctx, ownerID, []string{card.ID})
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, 1, got[card.ID].State.Reps)
	require.True(t, got[card.ID].State.Due.Equal(first.State.Due))

	second := domain.NewUserCardFSRSForNewCard(domain.UserID(ownerID), card.ID, now.Add(time.Minute))
	second.State.Reps = 2
	second.State.Lapses = 1
	second.State.Due = now.Add(24 * time.Hour)
	require.NoError(t, testDB.GORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return upsertUserCardFSRSTx(ctx, tx, second)
	}))

	got, err = ucsRepo.FindByUserAndCardIDs(ctx, ownerID, []string{card.ID})
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, 2, got[card.ID].State.Reps)
	require.Equal(t, 1, got[card.ID].State.Lapses)
	require.True(t, got[card.ID].State.Due.Equal(second.State.Due))
}

// TestUserCardFSRSRepository_FindByUserAndCardIDs_InvalidStabilityOrDifficulty
// proves the reconstitution guard rejects a persisted stability the scheduler
// can never produce (non-finite or non-positive) and a difficulty outside the
// [MinDifficulty, MaxDifficulty] FSRS scale. Neither column carries a CHECK
// constraint and no application write path yields such a value, so raw SQL is
// the only way to seed one — the guard is defence in depth against a row edited
// outside the application. Without it a NaN stability or below-floor difficulty
// on a non-New card reaches go-fsrs, making FSRSScheduler.Apply panic.
// TallyMasteryByUser validates stability separately in SQL.
func TestUserCardFSRSRepository_FindByUserAndCardIDs_InvalidStabilityOrDifficulty(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	cardRepo := repository.NewCardRepository(testDB.GORM)
	ucsRepo := repository.NewUserCardFSRSRepository(testDB.GORM)

	cases := []struct {
		name string
		// stability and difficulty are SQL literals so the non-finite values can
		// be seeded exactly as Postgres stores them in a double precision column.
		stability  string
		difficulty string
		wantErr    string
	}{
		{name: "stability_nan", stability: "'NaN'", difficulty: "5.0", wantErr: "repository: invalid stability value"},
		{name: "stability_positive_infinity", stability: "'Infinity'", difficulty: "5.0", wantErr: "repository: invalid stability value"},
		{name: "stability_negative_infinity", stability: "'-Infinity'", difficulty: "5.0", wantErr: "repository: invalid stability value"},
		{name: "stability_zero", stability: "0", difficulty: "5.0", wantErr: "repository: invalid stability value"},
		{name: "stability_negative", stability: "-1.5", difficulty: "5.0", wantErr: "repository: invalid stability value"},
		{name: "difficulty_below_scale", stability: "6.9", difficulty: "0.5", wantErr: "repository: invalid difficulty value"},
		{name: "difficulty_above_scale", stability: "6.9", difficulty: "10.5", wantErr: "repository: invalid difficulty value"},
		{name: "difficulty_nan", stability: "6.9", difficulty: "'NaN'", wantErr: "repository: invalid difficulty value"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			card := newCard(cg.ID, "fsrs-range-"+tc.name, "back")
			require.NoError(t, cardRepo.Create(ctx, card))

			now := time.Now().UTC().Truncate(time.Microsecond)
			_, err := sqlDBHandle(t).ExecContext(ctx,
				`INSERT INTO public.user_card_fsrs
						(user_id, card_id, state, due, stability, difficulty, reps, lapses, last_review, scheduled_days)
					 VALUES ($1, $2, $3, $4, `+tc.stability+`::double precision, `+tc.difficulty+`::double precision, 1, 0, $4, 1)`,
				ownerID, card.ID, int(domain.FSRSPhaseReview), now)
			require.NoError(t, err, "seed an out-of-range scheduling row via raw SQL")

			_, err = ucsRepo.FindByUserAndCardIDs(ctx, ownerID, []string{card.ID})
			require.ErrorContains(t, err, tc.wantErr)
			require.ErrorContains(t, err, card.ID, "the rejection must name the offending card")
		})
	}
}

// TestUserCardFSRSRepository_OnCardDelete_CascadesFSRSRow proves the
// user_card_fsrs.card_id -> cards(id) FK is ON DELETE CASCADE: deleting a card
// removes every user's FSRS row for it. This is the runtime behaviour that
// idx_user_card_fsrs_card_id backs — the composite PK (user_id, card_id) cannot
// serve a card_id-only lookup, so without the index this cascade sequential-scans
// the whole table.
//   - SET NULL would violate the NOT NULL on user_card_fsrs.card_id.
//   - RESTRICT would block the card DELETE, breaking the cardgroup- and
//     user-deletion cascades that pass through cards.
func TestUserCardFSRSRepository_OnCardDelete_CascadesFSRSRow(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	cardRepo := repository.NewCardRepository(testDB.GORM)
	ucsRepo := repository.NewUserCardFSRSRepository(testDB.GORM)

	card := newCard(cg.ID, "front", "back")
	require.NoError(t, cardRepo.Create(ctx, card))

	now := time.Now().UTC().Truncate(time.Microsecond)
	state := domain.NewUserCardFSRSForNewCard(domain.UserID(ownerID), card.ID, now)
	require.NoError(t, testDB.GORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return upsertUserCardFSRSTx(ctx, tx, state)
	}))

	// Precondition: the FSRS row exists before the card is deleted.
	got, err := ucsRepo.FindByUserAndCardIDs(ctx, ownerID, []string{card.ID})
	require.NoError(t, err)
	require.Len(t, got, 1, "expected the FSRS row to exist before card deletion")

	// Delete the card; the ON DELETE CASCADE FK on user_card_fsrs.card_id must
	// remove the dependent FSRS row.
	require.NoError(t, cardRepo.Delete(ctx, card.ID))

	got, err = ucsRepo.FindByUserAndCardIDs(ctx, ownerID, []string{card.ID})
	require.NoError(t, err)
	require.Len(t, got, 0, "FSRS row still exists after card deletion: FK is not ON DELETE CASCADE")
}

func TestUserCardFSRSRepository_FindByUserAndCardIDs_ScopesByViewer(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	otherUserID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	cardRepo := repository.NewCardRepository(testDB.GORM)
	ucsRepo := repository.NewUserCardFSRSRepository(testDB.GORM)

	card := newCard(cg.ID, "shared", "back")
	require.NoError(t, cardRepo.Create(ctx, card))

	now := time.Now().UTC().Truncate(time.Microsecond)
	ownerState := domain.NewUserCardFSRSForNewCard(domain.UserID(ownerID), card.ID, now)
	ownerState.State.Reps = 1
	otherState := domain.NewUserCardFSRSForNewCard(domain.UserID(otherUserID), card.ID, now)
	otherState.State.Reps = 7

	require.NoError(t, testDB.GORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := upsertUserCardFSRSTx(ctx, tx, ownerState); err != nil {
			return err
		}
		return upsertUserCardFSRSTx(ctx, tx, otherState)
	}))

	got, err := ucsRepo.FindByUserAndCardIDs(ctx, ownerID, []string{card.ID})
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, 1, got[card.ID].State.Reps)
}

func TestUserCardFSRSRepository_FindByUserAndCardIDs_EmptySlice(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ucsRepo := repository.NewUserCardFSRSRepository(testDB.GORM)

	got, err := ucsRepo.FindByUserAndCardIDs(ctx, "00000000-0000-0000-0000-000000000001", nil)
	require.NoError(t, err)
	require.NotNil(t, got)
	require.Empty(t, got)
}

func TestUserCardFSRSRepository_FindByUserAndCardIDsTx_EmptySlice(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ucsRepo := repository.NewUserCardFSRSRepository(testDB.GORM)

	var got map[string]*domain.UserCardFSRS
	err := testDB.GORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var inner error
		got, inner = ucsRepo.FindByUserAndCardIDsTx(ctx, repository.NewTxForTest(tx), "00000000-0000-0000-0000-000000000001", nil)
		return inner
	})
	require.NoError(t, err)
	require.NotNil(t, got)
	require.Empty(t, got)
}

// Counts include empty and unstudied decks and exclude other owners' decks.
func TestUserCardFSRSRepository_CountCardsByCardgroupForUser_ScopesByOwner(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	otherUserID := insertAuthUser(t, ctx)
	cgA := insertCardgroupForUser(t, ctx, ownerID, "Count Deck A")
	cgB := insertCardgroupForUser(t, ctx, ownerID, "Count Deck B")
	cgEmpty := insertCardgroupForUser(t, ctx, ownerID, "Count Deck Empty")
	cgOther := insertCardgroupForUser(t, ctx, otherUserID, "Other Count Deck")
	cardRepo := repository.NewCardRepository(testDB.GORM)
	ucsRepo := repository.NewUserCardFSRSRepository(testDB.GORM)

	// Deck A: two cards. Deck B: one card. Deck Empty: no cards. Other deck: one card.
	require.NoError(t, cardRepo.Create(ctx, newCard(domain.CardgroupID(cgA), "a1", "back")))
	require.NoError(t, cardRepo.Create(ctx, newCard(domain.CardgroupID(cgA), "a2", "back")))
	require.NoError(t, cardRepo.Create(ctx, newCard(domain.CardgroupID(cgB), "b1", "back")))
	require.NoError(t, cardRepo.Create(ctx, newCard(domain.CardgroupID(cgOther), "o1", "back")))

	totals, err := ucsRepo.CountCardsByCardgroupForUser(ctx, ownerID)
	require.NoError(t, err)
	require.Len(t, totals, 3)
	require.Equal(t, 2, totals[domain.CardgroupID(cgA)])
	require.Equal(t, 1, totals[domain.CardgroupID(cgB)], "a deck with zero studied cards still reports its total")
	require.NotContains(t, totals, domain.CardgroupID(cgOther), "another user's deck must never leak")
	require.Contains(t, totals, domain.CardgroupID(cgEmpty))
	require.Equal(t, 0, totals[domain.CardgroupID(cgEmpty)])
}

func upsertUserCardFSRSTx(ctx context.Context, tx *gorm.DB, ucs *domain.UserCardFSRS) error {
	f := ucs.State
	return tx.WithContext(ctx).Exec(`
 INSERT INTO user_card_fsrs (user_id,card_id,state,due,stability,difficulty,reps,lapses,last_review,scheduled_days,created_at)
 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
 ON CONFLICT (user_id,card_id) DO UPDATE SET
 state=EXCLUDED.state, due=EXCLUDED.due, stability=EXCLUDED.stability, difficulty=EXCLUDED.difficulty,
 reps=EXCLUDED.reps, lapses=EXCLUDED.lapses, last_review=EXCLUDED.last_review, scheduled_days=EXCLUDED.scheduled_days`,
		ucs.UserID, ucs.CardID, f.Phase, f.Due, f.Stability, f.Difficulty, f.Reps, f.Lapses, f.LastReview, f.ScheduledDays, ucs.CreatedAt).Error
}
