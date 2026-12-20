package repository_test

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"backend/internal/database"
	"backend/internal/domain"
	"backend/internal/repository"
)

// cardReadbackRow is the subset of a cards row the repository tests read back
// after a write through listCardsByCardgroup.
type cardReadbackRow struct {
	ID          string
	CardgroupID domain.CardgroupID
	Front       domain.CardText
	Back        domain.CardText
	Position    int
}

// listCardsByCardgroup reads every card of a cardgroup straight from the
// table, ordered by (created_at, id), as a test-local read-back.
func listCardsByCardgroup(t *testing.T, ctx context.Context, cardgroupID string) []*cardReadbackRow {
	t.Helper()
	var rows []*cardReadbackRow
	require.NoError(t, testDB.GORM.WithContext(ctx).Table("cards").
		Where("cardgroup_id = ?", cardgroupID).
		Order("created_at ASC, id ASC").Find(&rows).Error)
	return rows
}

func newCard(cardgroupID domain.CardgroupID, front, back string) *domain.Card {
	now := time.Now().UTC().Truncate(time.Microsecond)
	return &domain.Card{
		ID:          uuid.NewString(),
		CardgroupID: cardgroupID,
		CardFace: domain.CardFace{
			Front: domain.CardText(front),
			Back:  domain.CardText(back),
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func insertCardgroup(t *testing.T, ctx context.Context, ownerID string) *domain.Cardgroup {
	t.Helper()
	cg := newCardgroup(ownerID, "Cards Repo Group")
	seedCardgroup(t, ctx, cg)
	return cg
}

func TestCardRepository_CRUD(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)

	card := newCard(cg.ID, "front", "back")
	card.UpdatedAt = time.Unix(1, 0).UTC()
	require.NoError(t, repo.Create(ctx, card))

	got, err := repo.FindByID(ctx, card.ID)
	require.NoError(t, err)
	require.Equal(t, card.ID, got.ID)
	require.Equal(t, cg.ID, got.CardgroupID)
	require.Equal(t, domain.CardText("front"), got.Front)
	require.Equal(t, domain.CardText("back"), got.Back)
	require.Equal(t, card.UpdatedAt, got.UpdatedAt,
		"Create must copy the database-assigned updated_at back into the aggregate")
	require.NotEqual(t, time.Unix(1, 0).UTC(), card.UpdatedAt)

	time.Sleep(5 * time.Millisecond)
	front := "updated front"
	updated, err := repo.Update(ctx, card.ID, repository.CardUpdate{Front: &front})
	require.NoError(t, err)
	require.Equal(t, domain.CardText(front), updated.Front)
	require.Equal(t, domain.CardText("back"), updated.Back)
	require.True(t, updated.UpdatedAt.After(got.UpdatedAt))

	require.NoError(t, repo.Delete(ctx, card.ID))
	_, err = repo.FindByID(ctx, card.ID)
	require.True(t, errors.Is(err, repository.ErrNotFound), "got %v", err)
}

func TestCardRepository_FindByIDs(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)

	card1 := newCard(cg.ID, "front 1", "back 1")
	card2 := newCard(cg.ID, "front 2", "back 2")
	require.NoError(t, repo.Create(ctx, card1))
	require.NoError(t, repo.Create(ctx, card2))

	missing := uuid.NewString()
	got, err := repo.FindByIDs(ctx, []string{card1.ID, missing, card2.ID})
	require.NoError(t, err)
	require.Len(t, got, 2)
	require.NotNil(t, got[card1.ID])
	require.Nil(t, got[missing])
	require.NotNil(t, got[card2.ID])

	empty, err := repo.FindByIDs(ctx, nil)
	require.NoError(t, err)
	require.Empty(t, empty)
}

func TestCardRepository_FindDueCards_UsesPerUserFSRSRows(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	now := time.Now().UTC().Truncate(time.Microsecond)

	dueCard := newCard(cg.ID, "due", "back")
	futureCard := newCard(cg.ID, "future", "back")
	require.NoError(t, repo.Create(ctx, dueCard))
	require.NoError(t, repo.Create(ctx, futureCard))

	// futureCard has THIS user's FSRS row scheduled tomorrow → not due.
	// dueCard has no row → surfaces through the new-card window.
	require.NoError(t, testDB.GORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		state := domain.NewUserCardFSRSForNewCard(domain.UserID(ownerID), futureCard.ID, now)
		state.State.Due = now.Add(24 * time.Hour)
		state.State.Reps = 1
		return upsertUserCardFSRSTx(ctx, tx, state)
	}))

	due, err := repo.FindDueCardsForUser(ctx, domain.UserID(ownerID), cg.ID, domain.LearnWindow{
		Now:                  now,
		ReviewedBefore:       now,
		DueBefore:            domain.EndOfLearnDay(now),
		CreditReviewedBefore: domain.CreditReviewedBefore(now),
	}, 10)
	require.NoError(t, err)
	require.Equal(t, []string{dueCard.ID}, repoCardIDs(due))
}

// TestCardRepository_FindDueCards_IgnoresOtherUsersFSRSRows verifies that the
// LEFT JOIN is scoped to the calling user via ucs.user_id = ?. A second user's
// future-due FSRS row for the same card must not exclude that card from the
// calling user's new-card window (their own JOIN slot produces NULL, so the
// card falls through to the new window as expected).
func TestCardRepository_FindDueCards_IgnoresOtherUsersFSRSRows(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	otherUserID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	now := time.Now().UTC().Truncate(time.Microsecond)

	card := newCard(cg.ID, "shared-card", "back")
	require.NoError(t, repo.Create(ctx, card))

	// Insert otherUser's FSRS row for card with due = tomorrow. If the JOIN
	// leaked other users' rows, this would push the card into the review
	// window (future due → not due for any user) or worse exclude it entirely.
	require.NoError(t, testDB.GORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		state := domain.NewUserCardFSRSForNewCard(domain.UserID(otherUserID), card.ID, now)
		state.State.Due = now.Add(24 * time.Hour)
		state.State.Reps = 1
		return upsertUserCardFSRSTx(ctx, tx, state)
	}))

	// ownerID has no FSRS row for card → the JOIN for ownerID returns NULL →
	// card surfaces through the new-card window.
	got, err := repo.FindDueCardsForUser(ctx, domain.UserID(ownerID), cg.ID, domain.LearnWindow{
		Now:                  now,
		ReviewedBefore:       now,
		DueBefore:            domain.EndOfLearnDay(now),
		CreditReviewedBefore: domain.CreditReviewedBefore(now),
	}, 10)
	require.NoError(t, err)
	require.Equal(t, []string{card.ID}, repoCardIDs(got),
		"otherUser's future-due row must not hide the card from the calling user's new-card window")
}

func TestCardRepository_LockSwipeTargetTx_LocksCardOnly(t *testing.T) {
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	card := newCard(cg.ID, "front", "back")
	require.NoError(t, repo.Create(ctx, card))

	tx1 := testDB.GORM.WithContext(ctx).Begin()
	require.NoError(t, tx1.Error)
	defer tx1.Rollback()
	target, err := repo.LockSwipeTargetTx(ctx, repository.NewTxForTest(tx1), strings.ToUpper(card.ID), cg.ID, domain.UserID(ownerID))
	require.NoError(t, err)

	tx2 := testDB.GORM.WithContext(ctx).Begin()
	require.NoError(t, tx2.Error)
	defer tx2.Rollback()
	require.Equal(t, repository.SwipeTarget{CardID: card.ID, CardgroupID: cg.ID}, target)
	var id string
	require.NoError(t, tx2.Raw("SELECT id FROM cardgroups WHERE id = ? FOR UPDATE NOWAIT", cg.ID).Row().Scan(&id))
	err = tx2.Raw("SELECT id FROM cards WHERE id = ? FOR UPDATE NOWAIT", card.ID).Row().Scan(&id)
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	require.Equal(t, "55P03", pgErr.Code)
}

func TestCardRepository_LockSwipeTargetTx_RejectsMismatch(t *testing.T) {
	ctx := context.Background()
	owner := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, owner)
	repo := repository.NewCardRepository(testDB.GORM)
	card := newCard(cg.ID, "front", "back")
	require.NoError(t, repo.Create(ctx, card))
	for _, tc := range []struct {
		name, id string
		group    domain.CardgroupID
		user     string
	}{
		{"other group", card.ID, insertCardgroup(t, ctx, owner).ID, owner},
		{"other owner", card.ID, cg.ID, insertAuthUser(t, ctx)},
		{"missing", uuid.NewString(), cg.ID, owner},
		{"invalid card", "invalid", cg.ID, owner},
		{"invalid group", card.ID, "invalid", owner},
		{"invalid owner", card.ID, cg.ID, "invalid"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tx := testDB.GORM.Begin()
			require.NoError(t, tx.Error)
			defer tx.Rollback()
			_, err := repo.LockSwipeTargetTx(ctx, repository.NewTxForTest(tx), tc.id, tc.group, domain.UserID(tc.user))
			require.ErrorIs(t, err, repository.ErrNotFound)
			var id string
			require.NoError(t, testDB.GORM.Raw("SELECT id FROM cards WHERE id = ? FOR UPDATE NOWAIT", card.ID).Row().Scan(&id))
		})
	}
}

func TestCardRepository_FindDueCards_ScopedAndLimited(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg1 := insertCardgroup(t, ctx, ownerID)
	cg2 := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	now := time.Now().UTC().Truncate(time.Microsecond)
	// Fixtures are stamped with a LastReview well beyond the review window's
	// UTC-date credit bound, so the assertions below exercise the due/limit
	// predicates rather than the bound. A cutoff strictly after now
	// keeps every due review inside the reviewedBefore window. The due bound
	// is day-granular (EndOfLearnDay), so "future" must sit past the JST day
	// end rather than merely past now to stay outside the review window.
	reviewedBefore := now.Add(time.Second)
	lastReview := now.Add(-25 * time.Hour)

	dueNow := newCard(cg1.ID, "due-now", "back")
	laterDue := newCard(cg1.ID, "later-due", "back")
	earlierDue := newCard(cg1.ID, "earlier-due", "back")
	future := newCard(cg1.ID, "future", "back")
	otherGroup := newCard(cg2.ID, "other-group", "back")
	for _, card := range []*domain.Card{dueNow, laterDue, earlierDue, future, otherGroup} {
		require.NoError(t, repo.Create(ctx, card))
	}
	require.NoError(t, testDB.GORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for card, due := range map[*domain.Card]time.Time{
			dueNow:     now,
			laterDue:   now.Add(-time.Hour),
			earlierDue: now.Add(-2 * time.Hour),
			future:     domain.EndOfLearnDay(now).Add(time.Hour),
			otherGroup: now.Add(-3 * time.Hour),
		} {
			state := domain.NewUserCardFSRSForNewCard(domain.UserID(ownerID), card.ID, now)
			state.State.Due = due
			state.State.LastReview = lastReview
			if err := upsertUserCardFSRSTx(ctx, tx, state); err != nil {
				return err
			}
		}
		return nil
	}))

	window := domain.LearnWindow{
		Now:                  now,
		ReviewedBefore:       reviewedBefore,
		DueBefore:            domain.EndOfLearnDay(now),
		CreditReviewedBefore: domain.CreditReviewedBefore(now),
	}

	// Review rows are ordered by the t/S key; the three due cards share the
	// same last_review and stability, so the ucs.due ASC tiebreak makes a
	// small limit take the two earliest-due cards (never future / other-group).
	got, err := repo.FindDueCardsForUser(ctx, domain.UserID(ownerID), cg1.ID, window, 2)
	require.NoError(t, err)
	require.Equal(t, []string{earlierDue.ID, laterDue.ID}, repoCardIDs(got),
		"limit=2 must take the two earliest-due review cards")

	got, err = repo.FindDueCardsForUser(ctx, domain.UserID(ownerID), cg1.ID, window, 10)
	require.NoError(t, err)
	require.ElementsMatch(t, []string{earlierDue.ID, laterDue.ID, dueNow.ID}, repoCardIDs(got))
	require.NotContains(t, repoCardIDs(got), otherGroup.ID, "FindDueCards must not leak cards from another cardgroup")

	empty, err := repo.FindDueCardsForUser(ctx, domain.UserID(ownerID), cg1.ID, window, 0)
	require.NoError(t, err)
	require.Empty(t, empty)
}

func TestCardRepository_FindDueCards_NoFSRSRow(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	now := time.Now().UTC().Add(time.Hour) // far future so the card is "due"

	card := newCard(cg.ID, "no-fsrs", "back")
	require.NoError(t, repo.Create(ctx, card))

	got, err := repo.FindDueCardsForUser(ctx, domain.UserID(ownerID), cg.ID, domain.LearnWindow{
		Now:                  now,
		ReviewedBefore:       now,
		DueBefore:            domain.EndOfLearnDay(now),
		CreditReviewedBefore: domain.CreditReviewedBefore(now),
	}, 10)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, card.ID, got[0].Card.ID)
	require.Nil(t, got[0].Schedule)
}

func TestCardRepository_FindDueCards_ScheduleMatchesFSRSRepository(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	card := newCard(cg.ID, "scheduled", "back")
	require.NoError(t, repo.Create(ctx, card))
	now := time.Now().UTC()
	ucs := domain.NewUserCardFSRSForNewCard(domain.UserID(ownerID), card.ID, now.Add(-72*time.Hour))
	ucs.State = domain.FSRSState{
		Phase: domain.FSRSPhaseReview, Due: now.Add(-time.Hour), LastReview: now.Add(-49 * time.Hour),
		Stability: 3.5, Difficulty: 6.25, Reps: 7, Lapses: 1, ScheduledDays: 2,
	}
	require.NoError(t, testDB.GORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return upsertUserCardFSRSTx(ctx, tx, ucs)
	}))
	want, err := repository.NewUserCardFSRSRepository(testDB.GORM).FindByUserAndCardIDs(ctx, ownerID, []string{card.ID})
	require.NoError(t, err)
	require.NotNil(t, want[card.ID])
	got, err := repo.FindDueCardsForUser(ctx, domain.UserID(ownerID), cg.ID, domain.NewLearnWindow(now), 10)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, want[card.ID], got[0].Schedule)
}

// TestCardRepository_FindDueCards_FSRSStateMapping verifies that existing
// FSRS rows with Learning, Review, and Relearning states are mapped correctly
// to the corresponding domain.FSRSPhase values.
func TestCardRepository_FindDueCards_FSRSStateMapping(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	now := time.Now().UTC().Truncate(time.Microsecond)

	cases := []struct {
		front string
		state domain.FSRSPhase
	}{
		{"learning-card", domain.FSRSPhaseLearning},
		{"review-card", domain.FSRSPhaseReview},
		{"relearning-card", domain.FSRSPhaseRelearning},
	}

	cards := make([]*domain.Card, len(cases))
	for i, tc := range cases {
		c := newCard(cg.ID, tc.front, "back")
		require.NoError(t, repo.Create(ctx, c))
		cards[i] = c
	}

	require.NoError(t, testDB.GORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i, tc := range cases {
			ucs := domain.NewUserCardFSRSForNewCard(domain.UserID(ownerID), cards[i].ID, now)
			ucs.State.Phase = tc.state
			ucs.State.Due = now.Add(-time.Minute) // ensure it is due
			// Every review row must clear the UTC-date credit bound, so the
			// last review is stamped on an earlier UTC calendar date.
			ucs.State.LastReview = now.Add(-25 * time.Hour)
			if err := upsertUserCardFSRSTx(ctx, tx, ucs); err != nil {
				return err
			}
		}
		return nil
	}))

	got, err := repo.FindDueCardsForUser(ctx, domain.UserID(ownerID), cg.ID, domain.LearnWindow{
		Now:                  now,
		ReviewedBefore:       now.Add(time.Second),
		DueBefore:            domain.EndOfLearnDay(now),
		CreditReviewedBefore: domain.CreditReviewedBefore(now),
	}, 10)
	require.NoError(t, err)
	require.Len(t, got, len(cases))

	byID := make(map[string]domain.DueCard, len(got))
	for _, dc := range got {
		byID[dc.Card.ID] = dc
	}
	for i, tc := range cases {
		dc, ok := byID[cards[i].ID]
		require.True(t, ok, "missing card for case %q", tc.front)
		require.NotNil(t, dc.Schedule)
		require.Equal(t, tc.state, dc.Schedule.State.Phase, "state mismatch for case %q", tc.front)
	}
}

// TestCardRepository_FindDueCards_InvalidState verifies that an out-of-range
// state value stored in user_card_fsrs causes FindDueCardsForUser to return an
// error rather than silently producing a zero-value FSRSPhase.
func TestCardRepository_FindDueCards_InvalidState(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	now := time.Now().UTC().Truncate(time.Microsecond)

	card := newCard(cg.ID, "invalid-state", "back")
	require.NoError(t, repo.Create(ctx, card))

	// Insert a user_card_fsrs row directly with an invalid state value (99) so
	// that the IsValid gate in findDueCardsOn is exercised. Every review row
	// must clear the UTC-date credit bound, so last_review is stamped on an
	// earlier UTC calendar date to keep the row inside the review window.
	sqlDB, err := testDB.GORM.DB()
	require.NoError(t, err)
	_, err = sqlDB.ExecContext(ctx,
		`INSERT INTO user_card_fsrs
			 (user_id, card_id, state, due, stability, difficulty, reps, lapses, last_review, scheduled_days, created_at, updated_at)
			 VALUES ($1, $2, $3, $4, 0, 5.0, 0, 0, $5, 0, now(), now())`,
		ownerID, card.ID, 99, now.Add(-time.Minute), now.Add(-25*time.Hour),
	)
	require.NoError(t, err)

	_, err = repo.FindDueCardsForUser(ctx, domain.UserID(ownerID), cg.ID, domain.LearnWindow{
		Now:                  now,
		ReviewedBefore:       now.Add(time.Second),
		DueBefore:            domain.EndOfLearnDay(now),
		CreditReviewedBefore: domain.CreditReviewedBefore(now),
	}, 10)
	require.ErrorContains(t, err, "invalid FSRSPhase value 99")
}

func TestCardRepo_Create_DuplicateFront(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)

	first := newCard(cg.ID, "same-front", "back-one")
	if err := repo.Create(ctx, first); err != nil {
		t.Fatalf("Create (first): %v", err)
	}

	second := newCard(cg.ID, "same-front", "back-two")
	err := repo.Create(ctx, second)
	if !errors.Is(err, repository.ErrCardDuplicateFront) {
		t.Fatalf("Create (duplicate): want ErrCardDuplicateFront, got %v", err)
	}
	// ErrCardDuplicateFront is a standalone "found" sentinel; must NOT match ErrNotFound.
	if errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("ErrCardDuplicateFront must not match ErrNotFound, got %v", err)
	}
}

// TestCardRepo_Update_DuplicateFront asserts that renaming a card's front onto
// a front already used in the same cardgroup returns the ErrCardDuplicateFront
// sentinel, exactly like the Create path — not a generic wrapped error.
func TestCardRepo_Update_DuplicateFront(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)

	first := newCard(cg.ID, "taken-front", "back-one")
	require.NoError(t, repo.Create(ctx, first))
	second := newCard(cg.ID, "other-front", "back-two")
	require.NoError(t, repo.Create(ctx, second))

	taken := "taken-front"
	_, err := repo.Update(ctx, second.ID, repository.CardUpdate{Front: &taken})
	require.ErrorIs(t, err, repository.ErrCardDuplicateFront,
		"Update onto an existing (cardgroup_id, front) must return ErrCardDuplicateFront")
	// Standalone "found" sentinel; must not collapse into the not-found channel.
	require.False(t, errors.Is(err, repository.ErrNotFound),
		"ErrCardDuplicateFront must not match ErrNotFound, got %v", err)
}

func repoCardIDs(cards []domain.DueCard) []string {
	out := make([]string, len(cards))
	for i, dc := range cards {
		out[i] = dc.Card.ID
	}
	return out
}

func upsertDueCardState(
	t *testing.T,
	ctx context.Context,
	ownerID string,
	card *domain.Card,
	now, due, lastReview time.Time,
	stability float64,
) {
	t.Helper()
	require.NoError(t, testDB.GORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		state := domain.NewUserCardFSRSForNewCard(domain.UserID(ownerID), card.ID, now)
		state.State.Phase = domain.FSRSPhaseReview
		state.State.Due = due
		state.State.LastReview = lastReview
		state.State.Stability = stability
		state.State.Reps = 1
		return upsertUserCardFSRSTx(ctx, tx, state)
	}))
}

func TestCardRepo_FindByCardgroupAndFront(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)

	card := newCard(cg.ID, "find-front", "find-back")
	if err := repo.Create(ctx, card); err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Hit: existing (cardgroup_id, front) pair returns the card.
	got, err := repo.FindByCardgroupAndFront(ctx, string(cg.ID), "find-front")
	if err != nil {
		t.Fatalf("FindByCardgroupAndFront (hit): %v", err)
	}
	if got.ID != card.ID {
		t.Errorf("FindByCardgroupAndFront (hit): ID = %q, want %q", got.ID, card.ID)
	}
	if got.Back != "find-back" {
		t.Errorf("FindByCardgroupAndFront (hit): Back = %q, want %q", string(got.Back), "find-back")
	}

	// Miss: unknown front value must return ErrNotFound.
	_, err = repo.FindByCardgroupAndFront(ctx, string(cg.ID), "no-such-front")
	if !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("FindByCardgroupAndFront (miss): want ErrNotFound, got %v", err)
	}
}

func TestCardRepository_OnCardgroupDeleteCascade(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	cardRepo := repository.NewCardRepository(testDB.GORM)
	cgRepo := repository.NewCardgroupRepository(testDB.GORM)

	card := newCard(cg.ID, "front", "back")
	require.NoError(t, cardRepo.Create(ctx, card))
	require.NoError(t, cgRepo.Delete(ctx, string(cg.ID)))

	_, err := cardRepo.FindByID(ctx, card.ID)
	require.True(t, errors.Is(err, repository.ErrNotFound), "got %v", err)
}

// TestCardRepo_FindByCardgroupAndFront_CardgroupScoped guards the
// cardgroup_id predicate in FindByCardgroupAndFront: a card with the same
// front value in a different cardgroup must not bleed through.
func TestCardRepo_FindByCardgroupAndFront_CardgroupScoped(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	repo := repository.NewCardRepository(testDB.GORM)

	cgA := insertCardgroup(t, ctx, ownerID)
	cgB := insertCardgroup(t, ctx, ownerID)

	cardA := newCard(cgA.ID, "apple", "back-A")
	cardB := newCard(cgB.ID, "apple", "back-B")
	require.NoError(t, repo.Create(ctx, cardA))
	require.NoError(t, repo.Create(ctx, cardB))

	got, err := repo.FindByCardgroupAndFront(ctx, string(cgB.ID), "apple")
	require.NoError(t, err)
	require.Equal(t, cardB.ID, got.ID, "must return cardgroup B's card, not cardgroup A's")
}

// TestCardRepo_FindByCardgroupAndFront_TrimSensitive guards the exact-match
// contract: callers are responsible for trimming; the repo must not do TRIM /
// LOWER / LIKE matching. A front with surrounding whitespace must not match a
// stored value without it.
func TestCardRepo_FindByCardgroupAndFront_TrimSensitive(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)

	card := newCard(cg.ID, "apple", "back")
	require.NoError(t, repo.Create(ctx, card))

	_, err := repo.FindByCardgroupAndFront(ctx, string(cg.ID), " apple ")
	require.True(t, errors.Is(err, repository.ErrNotFound),
		"padded front must not match exact-stored value; got %v", err)
}

// TestCardRepo_Create_OtherUniqueViolationNotMisclassified guards the
// ConstraintName check in Create: a 23505 violation on a constraint other than
// uq_cards_cardgroup_front (here: cards_pkey) must NOT be returned as
// ErrCardDuplicateFront. It must still surface as a non-nil error.
func TestCardRepo_Create_OtherUniqueViolationNotMisclassified(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cgA := insertCardgroup(t, ctx, ownerID)
	cgB := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)

	fixedID := uuid.NewString()
	first := newCard(cgA.ID, "front-pkey-1", "back-1")
	first.ID = fixedID
	require.NoError(t, repo.Create(ctx, first))

	// Reuse the same id with a different cardgroup and front to hit cards_pkey,
	// not uq_cards_cardgroup_front.
	second := newCard(cgB.ID, "front-pkey-2", "back-2")
	second.ID = fixedID
	err := repo.Create(ctx, second)

	require.Error(t, err, "duplicate primary key must return an error")
	require.False(t, errors.Is(err, repository.ErrCardDuplicateFront),
		"cards_pkey violation must not be classified as ErrCardDuplicateFront; got %v", err)

	// Confirm the underlying Postgres error code is 23505 so the test
	// exercises the intended code path.
	var pgErr *pgconn.PgError
	require.True(t, errors.As(err, &pgErr), "underlying error must be a pgconn.PgError; got %T %v", err, err)
	require.Equal(t, "23505", pgErr.Code)
}

func strPtr(s string) *string { return &s }

// TestCardRepo_FindPageByCardgroup_Search verifies the search filter:
//   - hits on front substring
//   - hits on back substring
//   - miss when neither front nor back matches
//   - nil search behaves the same as no filter (all cards returned)
//   - empty string search skips the filter (all cards returned)
//   - LIKE metacharacters (%, _, \) in the search query are treated literally
//   - search is case-insensitive (ILIKE)
func TestCardRepo_FindPageByCardgroup_Search(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)

	// Insert cards with known front/back values for deterministic search results.
	cardApple := newCard(cg.ID, "apple pie", "a sweet dessert")
	cardBanana := newCard(cg.ID, "banana split", "COLD dessert with fruit")
	cardCherry := newCard(cg.ID, "100% cherry", "tart fruit")
	cardUnderscore := newCard(cg.ID, "a_b_c pattern", "matches underscore")
	cardBackslash := newCard(cg.ID, `back\slash`, "literal backslash front")
	require.NoError(t, repo.Create(ctx, cardApple))
	require.NoError(t, repo.Create(ctx, cardBanana))
	require.NoError(t, repo.Create(ctx, cardCherry))
	require.NoError(t, repo.Create(ctx, cardUnderscore))
	require.NoError(t, repo.Create(ctx, cardBackslash))

	ids := func(cards []*domain.Card) []string {
		out := make([]string, len(cards))
		for i, c := range cards {
			out[i] = c.ID
		}
		return out
	}
	contains := func(cards []*domain.Card, id string) bool {
		for _, c := range cards {
			if c.ID == id {
				return true
			}
		}
		return false
	}

	t.Run("hit on front substring", func(t *testing.T) {
		t.Parallel()
		got, err := repo.FindPageByCardgroup(
			ctx, string(cg.ID), nil, 10, strPtr("apple"),
		)
		require.NoError(t, err)
		total, err := repo.CountByCardgroup(ctx, string(cg.ID), strPtr("apple"))
		require.NoError(t, err)
		require.Equal(t, int64(1), total, "totalCount must reflect search filter")
		require.Len(t, got, 1)
		require.Equal(t, cardApple.ID, got[0].ID)
		_ = ids(got)
	})

	t.Run("hit on back substring", func(t *testing.T) {
		t.Parallel()
		// "dessert" appears in both apple and banana backs.
		got, err := repo.FindPageByCardgroup(
			ctx, string(cg.ID), nil, 10, strPtr("dessert"),
		)
		require.NoError(t, err)
		total, err := repo.CountByCardgroup(ctx, string(cg.ID), strPtr("dessert"))
		require.NoError(t, err)
		require.Equal(t, int64(2), total)
		require.Len(t, got, 2)
		require.True(t, contains(got, cardApple.ID))
		require.True(t, contains(got, cardBanana.ID))
	})

	t.Run("miss: no match", func(t *testing.T) {
		t.Parallel()
		got, err := repo.FindPageByCardgroup(
			ctx, string(cg.ID), nil, 10, strPtr("zzznomatch"),
		)
		require.NoError(t, err)
		total, err := repo.CountByCardgroup(ctx, string(cg.ID), strPtr("zzznomatch"))
		require.NoError(t, err)
		require.Equal(t, int64(0), total)
		require.Empty(t, got)
	})

	t.Run("nil search returns all cards", func(t *testing.T) {
		t.Parallel()
		got, err := repo.FindPageByCardgroup(
			ctx, string(cg.ID), nil, 10, nil,
		)
		require.NoError(t, err)
		total, err := repo.CountByCardgroup(ctx, string(cg.ID), nil)
		require.NoError(t, err)
		require.Equal(t, int64(5), total)
		require.Len(t, got, 5)
	})

	// Defensive: the usecase normalizes empty/whitespace-only strings to nil
	// before reaching the repository, so this path is not a real-world caller.
	// The test is kept to verify the repository itself remains correct if ever
	// called directly (e.g. from tests or future non-GraphQL callers).
	t.Run("empty string search returns all cards (defensive)", func(t *testing.T) {
		t.Parallel()
		got, err := repo.FindPageByCardgroup(
			ctx, string(cg.ID), nil, 10, strPtr(""),
		)
		require.NoError(t, err)
		total, err := repo.CountByCardgroup(ctx, string(cg.ID), strPtr(""))
		require.NoError(t, err)
		require.Equal(t, int64(5), total)
		require.Len(t, got, 5)
	})

	t.Run("percent metachar treated literally", func(t *testing.T) {
		t.Parallel()
		// "100%" must only match cardCherry whose front contains that literal string.
		got, err := repo.FindPageByCardgroup(
			ctx, string(cg.ID), nil, 10, strPtr("100%"),
		)
		require.NoError(t, err)
		total, err := repo.CountByCardgroup(ctx, string(cg.ID), strPtr("100%"))
		require.NoError(t, err)
		require.Equal(t, int64(1), total)
		require.Len(t, got, 1)
		require.Equal(t, cardCherry.ID, got[0].ID)
	})

	t.Run("underscore metachar treated literally", func(t *testing.T) {
		t.Parallel()
		// "a_b" must only match cardUnderscore, not every two-char prefix (LIKE _ = any single char).
		got, err := repo.FindPageByCardgroup(
			ctx, string(cg.ID), nil, 10, strPtr("a_b"),
		)
		require.NoError(t, err)
		total, err := repo.CountByCardgroup(ctx, string(cg.ID), strPtr("a_b"))
		require.NoError(t, err)
		require.Equal(t, int64(1), total)
		require.Len(t, got, 1)
		require.Equal(t, cardUnderscore.ID, got[0].ID)
	})

	t.Run("backslash metachar treated literally", func(t *testing.T) {
		t.Parallel()
		got, err := repo.FindPageByCardgroup(
			ctx, string(cg.ID), nil, 10, strPtr(`back\slash`),
		)
		require.NoError(t, err)
		total, err := repo.CountByCardgroup(ctx, string(cg.ID), strPtr(`back\slash`))
		require.NoError(t, err)
		require.Equal(t, int64(1), total)
		require.Len(t, got, 1)
		require.Equal(t, cardBackslash.ID, got[0].ID)
	})

	t.Run("case insensitive", func(t *testing.T) {
		t.Parallel()
		// "COLD" appears uppercase in banana's back; search with lowercase must still match.
		got, err := repo.FindPageByCardgroup(
			ctx, string(cg.ID), nil, 10, strPtr("cold"),
		)
		require.NoError(t, err)
		total, err := repo.CountByCardgroup(ctx, string(cg.ID), strPtr("cold"))
		require.NoError(t, err)
		require.Equal(t, int64(1), total)
		require.Len(t, got, 1)
		require.Equal(t, cardBanana.ID, got[0].ID)
	})
}

// TestCardRepository_FindDueCards_ReviewRowsPrecedeNewRows proves the
// window-concat contract: rows from the review window always precede rows
// from the new-card window in the raw result, regardless of cards.position
// (position orders rows only inside the new window, never across windows).
// The usecase OrderingPolicy applies the final interleave; the repository
// guarantees review-then-new window order.
func TestCardRepository_FindDueCards_ReviewRowsPrecedeNewRows(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	now := time.Now().UTC().Truncate(time.Microsecond)

	// reviewEarly: has an FSRS row with due = now-2h (earlier than now).
	// Position is set HIGH (100); position never moves a row across windows.
	reviewEarly := newCard(cg.ID, "review-early", "back")
	reviewEarly.Position = 100
	require.NoError(t, repo.Create(ctx, reviewEarly))

	// newLowPos: no FSRS row, so it surfaces through the new-card window.
	// Position is LOW (0); it must still come AFTER the review row.
	newLowPos := newCard(cg.ID, "new-low-pos", "back")
	newLowPos.CreatedAt = now
	newLowPos.Position = 0
	require.NoError(t, repo.Create(ctx, newLowPos))

	// Upsert the FSRS row for reviewEarly so its effective due is now-2h. Every
	// review row must clear the UTC-date credit bound, so LastReview is stamped
	// 25h back; a cutoff strictly after now keeps the review row inside the
	// reviewedBefore window.
	require.NoError(t, testDB.GORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		state := domain.NewUserCardFSRSForNewCard(domain.UserID(ownerID), reviewEarly.ID, now)
		state.State.Due = now.Add(-2 * time.Hour)
		state.State.LastReview = now.Add(-25 * time.Hour)
		state.State.Reps = 1
		return upsertUserCardFSRSTx(ctx, tx, state)
	}))

	got, err := repo.FindDueCardsForUser(ctx, domain.UserID(ownerID), cg.ID, domain.LearnWindow{
		Now:                  now,
		ReviewedBefore:       now.Add(time.Second),
		DueBefore:            domain.EndOfLearnDay(now),
		CreditReviewedBefore: domain.CreditReviewedBefore(now),
	}, 10)
	require.NoError(t, err)
	require.Equal(t,
		[]string{reviewEarly.ID, newLowPos.ID},
		repoCardIDs(got),
		"review-window rows always precede new-window rows in the raw result; position never crosses a window boundary",
	)
}

// TestCardRepo_FindPageByCardgroup_Search_CrossTenantNonLeak verifies that a
// search applied to one cardgroup does not surface rows from another cardgroup
// even when both contain cards with the same front/back text.
func TestCardRepo_FindPageByCardgroup_Search_CrossTenantNonLeak(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	repo := repository.NewCardRepository(testDB.GORM)

	cgA := insertCardgroup(t, ctx, ownerID)
	cgB := insertCardgroup(t, ctx, ownerID)

	// Both cardgroups have a card with the exact same front text.
	cardA := newCard(cgA.ID, "shared front", "back-A")
	cardB := newCard(cgB.ID, "shared front", "back-B")
	require.NoError(t, repo.Create(ctx, cardA))
	require.NoError(t, repo.Create(ctx, cardB))

	// Query cgB with a search that matches the shared front.
	got, err := repo.FindPageByCardgroup(
		ctx, string(cgB.ID), nil, 10, strPtr("shared"),
	)
	require.NoError(t, err)
	total, err := repo.CountByCardgroup(ctx, string(cgB.ID), strPtr("shared"))
	require.NoError(t, err)
	require.Equal(t, int64(1), total, "only cardgroup B's card should match")
	require.Len(t, got, 1)
	require.Equal(t, cardB.ID, got[0].ID, "must return cardgroup B's card, not cardgroup A's")
}

// TestCardRepository_FindDueCards_ReviewsNotStarvedByNewBacklog proves that a
// large backlog of new (never-reviewed) cards does not evict now-due FSRS review
// cards from the LIMIT window. Before the split-window fetch the combined query
// ordered by COALESCE(ucs.due, cards.created_at) ASC, so new cards (old
// created_at) always sorted ahead of review cards (newer due) and filled the
// limit, starving reviews on large cardgroups.
func TestCardRepository_FindDueCards_ReviewsNotStarvedByNewBacklog(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	now := time.Now().UTC().Truncate(time.Microsecond)

	// Five new cards with an OLD created_at and no user_card_fsrs row. Under the
	// old combined ordering their created_at key sorts ahead of the reviews' due
	// key, so a small limit would return only these.
	oldCreated := now.Add(-240 * time.Hour)
	for i := 0; i < 5; i++ {
		c := newCard(cg.ID, "new-"+string(rune('0'+i)), "back")
		c.CreatedAt = oldCreated
		c.Position = i
		require.NoError(t, repo.Create(ctx, c))
	}

	// Two review cards: each has a user_card_fsrs row that is now due
	// (due <= now), with due timestamps NEWER than the new cards' created_at.
	reviewEarlier := newCard(cg.ID, "review-earlier", "back")
	reviewLater := newCard(cg.ID, "review-later", "back")
	require.NoError(t, repo.Create(ctx, reviewEarlier))
	require.NoError(t, repo.Create(ctx, reviewLater))
	require.NoError(t, testDB.GORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for card, due := range map[*domain.Card]time.Time{
			reviewEarlier: now.Add(-2 * time.Hour),
			reviewLater:   now.Add(-1 * time.Hour),
		} {
			state := domain.NewUserCardFSRSForNewCard(domain.UserID(ownerID), card.ID, now)
			state.State.Due = due
			state.State.LastReview = now.Add(-25 * time.Hour)
			if err := upsertUserCardFSRSTx(ctx, tx, state); err != nil {
				return err
			}
		}
		return nil
	}))

	// limit=2 is smaller than the new-card backlog. Reviews and new cards use
	// separate LIMIT windows, so both due reviews still surface. Every review
	// row must clear the UTC-date credit bound, so their LastReview is stamped
	// 25h back; a cutoff strictly after now keeps them inside the
	// reviewedBefore window.
	got, err := repo.FindDueCardsForUser(ctx, domain.UserID(ownerID), cg.ID, domain.LearnWindow{
		Now:                  now,
		ReviewedBefore:       now.Add(time.Second),
		DueBefore:            domain.EndOfLearnDay(now),
		CreditReviewedBefore: domain.CreditReviewedBefore(now),
	}, 2)
	require.NoError(t, err)
	ids := repoCardIDs(got)

	require.Contains(t, ids, reviewEarlier.ID,
		"due review card must not be starved by the new-card backlog")
	require.Contains(t, ids, reviewLater.ID,
		"due review card must not be starved by the new-card backlog")
	// Reviews are returned ahead of new cards, ordered by the t/S key; both
	// share last_review and stability, so the ucs.due ASC tiebreak decides.
	require.GreaterOrEqual(t, len(ids), 2)
	require.Equal(t, []string{reviewEarlier.ID, reviewLater.ID}, ids[:2],
		"due reviews come first, ordered by the retrievability key then due ASC")
}

// TestCardRepository_FindDueCards_ExcludesCardsReviewedToday verifies the
// reviewedBefore cutoff: a due card whose last_review is at or after the
// boundary (i.e. swiped today) is excluded from the review window. The
// predicate is strict < so equality with the boundary also excludes the card.
func TestCardRepository_FindDueCards_ExcludesCardsReviewedToday(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	now := time.Now().UTC().Truncate(time.Microsecond)
	startOfToday := now.Add(-6 * time.Hour) // arbitrary boundary for the test

	reviewedYesterday := newCard(cg.ID, "reviewed-yesterday", "back")
	reviewedToday := newCard(cg.ID, "reviewed-today", "back")
	reviewedAtBoundary := newCard(cg.ID, "reviewed-at-boundary", "back")
	require.NoError(t, repo.Create(ctx, reviewedYesterday))
	require.NoError(t, repo.Create(ctx, reviewedToday))
	require.NoError(t, repo.Create(ctx, reviewedAtBoundary))

	require.NoError(t, testDB.GORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		old := domain.NewUserCardFSRSForNewCard(domain.UserID(ownerID), reviewedYesterday.ID, now)
		old.State.Phase = domain.FSRSPhaseLearning
		old.State.Due = now.Add(-time.Hour)
		old.State.LastReview = startOfToday.Add(-time.Hour) // before boundary → included
		if err := upsertUserCardFSRSTx(ctx, tx, old); err != nil {
			return err
		}
		fresh := domain.NewUserCardFSRSForNewCard(domain.UserID(ownerID), reviewedToday.ID, now)
		fresh.State.Phase = domain.FSRSPhaseLearning
		fresh.State.Due = now.Add(-time.Hour)
		fresh.State.LastReview = startOfToday.Add(time.Hour) // after boundary → excluded
		if err := upsertUserCardFSRSTx(ctx, tx, fresh); err != nil {
			return err
		}
		// Exact-boundary case: last_review == startOfToday; predicate is strict <
		// so equality is false and the card must be excluded.
		boundary := domain.NewUserCardFSRSForNewCard(domain.UserID(ownerID), reviewedAtBoundary.ID, now)
		boundary.State.Phase = domain.FSRSPhaseLearning
		boundary.State.Due = now.Add(-time.Hour)
		boundary.State.LastReview = startOfToday // exactly at boundary → excluded
		return upsertUserCardFSRSTx(ctx, tx, boundary)
	}))

	// This test isolates the reviewedBefore cutoff, so the review window's
	// UTC-date credit bound is passed wide open and every fixture clears it.
	// In production that bound can be tighter or looser than the JST
	// start-of-day depending on the session's JST hour, so leaving it at its real
	// value could mask a mutation of the strict `<` here; it is pinned on its own
	// by TestCardRepository_FindDueCards_ReviewWindowUsesUTCCreditBound.
	openCreditBound := now.Add(time.Second)
	got, err := repo.FindDueCardsForUser(ctx, domain.UserID(ownerID), cg.ID, domain.LearnWindow{
		Now:                  now,
		ReviewedBefore:       startOfToday,
		DueBefore:            domain.EndOfLearnDay(now),
		CreditReviewedBefore: openCreditBound,
	}, 10)
	require.NoError(t, err)
	require.Equal(t, []string{reviewedYesterday.ID}, repoCardIDs(got),
		"only cards reviewed strictly before the boundary enter the review window")
}

func TestCardRepository_FindDueCards_ReviewWindowUsesJSTDayEnd(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	// 2026-07-19 08:00 JST.
	now := time.Date(2026, 7, 18, 23, 0, 0, 0, time.UTC)
	start := domain.StartOfLearnDay(now)
	end := domain.EndOfLearnDay(now)
	dueAt23JST := time.Date(2026, 7, 19, 14, 0, 0, 0, time.UTC)

	dueLaterToday := newCard(cg.ID, "review-due-23-jst", "back")
	atBoundary := newCard(cg.ID, "review-due-at-day-end", "back")
	afterBoundary := newCard(cg.ID, "review-due-after-day-end", "back")
	for _, card := range []*domain.Card{dueLaterToday, atBoundary, afterBoundary} {
		require.NoError(t, repo.Create(ctx, card))
	}
	// An earlier UTC calendar date than now, so the review rows clear the credit
	// bound and the due cutoff alone decides inclusion.
	lastReview := now.Add(-25 * time.Hour)
	upsertDueCardState(t, ctx, ownerID, dueLaterToday, now, dueAt23JST, lastReview, 20)
	upsertDueCardState(t, ctx, ownerID, atBoundary, now, end, lastReview, 20)
	upsertDueCardState(t, ctx, ownerID, afterBoundary, now, end.Add(time.Second), lastReview, 20)

	got, err := repo.FindDueCardsForUser(ctx, domain.UserID(ownerID), cg.ID, domain.LearnWindow{
		Now:                  now,
		ReviewedBefore:       start,
		DueBefore:            end,
		CreditReviewedBefore: domain.CreditReviewedBefore(now),
	}, 10)
	require.NoError(t, err)
	require.Equal(t, []string{dueLaterToday.ID}, repoCardIDs(got),
		"reviews due later today are included; reviews due exactly at day end are excluded")
}

// TestCardRepository_FindDueCards_ReviewWindowUsesUTCCreditBound pins the strict UTC
// boundary. Changing `<` to `<=` admits atBound; dropping the bound admits
// sameUTCDate, so either mutation fails loudly.
func TestCardRepository_FindDueCards_ReviewWindowUsesUTCCreditBound(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	now := time.Date(2026, 7, 18, 23, 0, 0, 0, time.UTC) // 08:00 JST on 2026-07-19
	start := domain.StartOfLearnDay(now)
	end := domain.EndOfLearnDay(now)
	bound := domain.CreditReviewedBefore(now)
	require.True(t, bound.Before(start),
		"before 09:00 JST the UTC-date credit bound is the tighter of the two last_review bounds")
	due := now.Add(-time.Hour)

	sameUTCDate := newCard(cg.ID, "same-utc-date-18-jst", "back")
	atBound := newCard(cg.ID, "at-credit-bound", "back")
	oneSecondBefore := newCard(cg.ID, "one-second-before-bound", "back")
	fullDayElapsed := newCard(cg.ID, "reviewed-25h-ago", "back")
	for _, card := range []*domain.Card{sameUTCDate, atBound, oneSecondBefore, fullDayElapsed} {
		require.NoError(t, repo.Create(ctx, card))
	}
	oneSecondBeforeLastReview := bound.Add(-time.Second)
	upsertDueCardState(t, ctx, ownerID, sameUTCDate, now, due,
		time.Date(2026, 7, 18, 9, 0, 0, 0, time.UTC), 20)
	upsertDueCardState(t, ctx, ownerID, atBound, now, due, bound, 20)
	upsertDueCardState(t, ctx, ownerID, oneSecondBefore, now, due,
		oneSecondBeforeLastReview, 20)
	upsertDueCardState(t, ctx, ownerID, fullDayElapsed, now, due, now.Add(-25*time.Hour), 20)

	got, err := repo.FindDueCardsForUser(ctx, domain.UserID(ownerID), cg.ID, domain.LearnWindow{
		Now:                  now,
		ReviewedBefore:       start,
		DueBefore:            end,
		CreditReviewedBefore: bound,
	}, 10)
	require.NoError(t, err)
	require.ElementsMatch(t,
		[]string{oneSecondBefore.ID, fullDayElapsed.ID}, repoCardIDs(got),
		"a review card is served early exactly when its last review fell on an earlier UTC calendar date")
	require.NotContains(t, repoCardIDs(got), sameUTCDate.ID,
		"a repeat on the same UTC date earns zero stability growth and must not take a review slot")
	require.NotContains(t, repoCardIDs(got), atBound.ID,
		"the credit bound is exclusive")
	require.Less(t, now.Sub(oneSecondBeforeLastReview), 24*time.Hour)

	seen := map[string]bool{}
	for _, dueCard := range got {
		require.False(t, seen[dueCard.Card.ID], "the two windows must not return a card twice")
		seen[dueCard.Card.ID] = true
	}
}

// TestCardRepository_FindDueCards_ReviewWindowAdmitsOvernightReviewButNotSameLearnDay
// pins both halves of the rule: UTC credit admits the overnight review, while
// the JST cutoff still prevents a second serve within one learn day.
func TestCardRepository_FindDueCards_ReviewWindowAdmitsOvernightReviewButNotSameLearnDay(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	now := time.Date(2026, 7, 19, 0, 0, 0, 0, time.UTC) // 09:00 JST on 2026-07-19
	start := domain.StartOfLearnDay(now)
	end := domain.EndOfLearnDay(now)
	bound := domain.CreditReviewedBefore(now)
	require.True(t, start.Before(bound),
		"at or after 09:00 JST the JST day cutoff is the tighter of the two last_review bounds")
	due := now.Add(-time.Hour)

	overnight := newCard(cg.ID, "reviewed-at-23-jst-last-night", "back")
	sameLearnDay := newCard(cg.ID, "reviewed-at-00-30-jst-today", "back")
	for _, card := range []*domain.Card{overnight, sameLearnDay} {
		require.NoError(t, repo.Create(ctx, card))
	}
	overnightLastReview := time.Date(2026, 7, 18, 14, 0, 0, 0, time.UTC)
	upsertDueCardState(t, ctx, ownerID, overnight, now, due,
		overnightLastReview, 20)
	upsertDueCardState(t, ctx, ownerID, sameLearnDay, now, due,
		time.Date(2026, 7, 18, 15, 30, 0, 0, time.UTC), 20)

	got, err := repo.FindDueCardsForUser(ctx, domain.UserID(ownerID), cg.ID, domain.LearnWindow{
		Now:                  now,
		ReviewedBefore:       start,
		DueBefore:            end,
		CreditReviewedBefore: bound,
	}, 10)
	require.NoError(t, err)
	require.Equal(t, []string{overnight.ID}, repoCardIDs(got),
		"a review that crossed UTC midnight is served the next morning even under 24 hours elapsed")
	require.Less(t, now.Sub(overnightLastReview), 24*time.Hour,
		"the old 24-hour rolling floor withheld exactly this row")
}

func TestCardRepository_FindDueCards_NewWindowServesNewestAddedFirst(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	now := time.Now().UTC().Truncate(time.Microsecond)

	// Position is anti-correlated with created_at so a position-first ORDER BY
	// would return the oldest cards and fail; only created_at-first passes.
	cards := make([]*domain.Card, 5)
	for i := 0; i < 5; i++ {
		c := newCard(cg.ID, "new-"+string(rune('0'+i)), "back")
		c.CreatedAt = now.Add(time.Duration(i-5) * time.Hour)
		c.Position = 5 - i
		require.NoError(t, repo.Create(ctx, c))
		cards[i] = c
	}

	got, err := repo.FindDueCardsForUser(ctx, domain.UserID(ownerID), cg.ID, domain.LearnWindow{
		Now:                  now,
		ReviewedBefore:       now,
		DueBefore:            domain.EndOfLearnDay(now),
		CreditReviewedBefore: domain.CreditReviewedBefore(now),
	}, 3)
	require.NoError(t, err)
	require.Equal(t, []string{cards[4].ID, cards[3].ID, cards[2].ID}, repoCardIDs(got))
}

func TestCardRepository_FindDueCards_NewWindowBreaksTiesByPositionDesc(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	now := time.Now().UTC().Truncate(time.Microsecond)

	// Ids are pre-sorted ascending and positions run the opposite way, so the
	// trailing id DESC tie-break alone can never reproduce the expected order.
	ids := []string{uuid.NewString(), uuid.NewString(), uuid.NewString()}
	sort.Strings(ids)
	cards := make([]*domain.Card, 3)
	for i := 0; i < 3; i++ {
		c := newCard(cg.ID, "tied-"+string(rune('0'+i)), "back")
		c.ID = ids[i]
		c.CreatedAt = now.Add(-time.Hour)
		c.Position = 3 - i
		require.NoError(t, repo.Create(ctx, c))
		cards[i] = c
	}

	got, err := repo.FindDueCardsForUser(ctx, domain.UserID(ownerID), cg.ID, domain.LearnWindow{
		Now:                  now,
		ReviewedBefore:       now,
		DueBefore:            domain.EndOfLearnDay(now),
		CreditReviewedBefore: domain.CreditReviewedBefore(now),
	}, 3)
	require.NoError(t, err)
	require.Equal(t, []string{cards[0].ID, cards[1].ID, cards[2].ID}, repoCardIDs(got),
		"same-created_at rows order by position DESC (3, 2, 1), not by id DESC")
}

// TestCardRepository_FindPracticeCards_BoundaryComplementarity is the critical
// pin for the practice window. It shares ONE boundary value between the learn
// window (FindDueCardsForUser) and the practice window (FindPracticeCardsForUser)
// and proves the two are complementary: a card reviewed before the boundary
// belongs to the learn queue, a card reviewed at-or-after the boundary belongs
// to the practice pool, and never-reviewed cards belong to neither side's
// last_review predicate (they surface only via the learn new-card window).
//
// Mutation-proof: flip the practice comparator `>=` to `>` in card.go and
// reviewedAtBoundary vanishes from the practice result, failing this test.
func TestCardRepository_FindPracticeCards_BoundaryComplementarity(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	now := time.Now().UTC().Truncate(time.Microsecond)
	boundary := now.Add(-6 * time.Hour) // arbitrary start-of-day cutoff for the test

	reviewedYesterday := newCard(cg.ID, "reviewed-yesterday", "back")
	reviewedAtBoundary := newCard(cg.ID, "reviewed-at-boundary", "back")
	reviewedToday := newCard(cg.ID, "reviewed-today", "back")
	neverReviewed := newCard(cg.ID, "never-reviewed", "back")
	require.NoError(t, repo.Create(ctx, reviewedYesterday))
	require.NoError(t, repo.Create(ctx, reviewedAtBoundary))
	require.NoError(t, repo.Create(ctx, reviewedToday))
	require.NoError(t, repo.Create(ctx, neverReviewed))

	require.NoError(t, testDB.GORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		yesterday := domain.NewUserCardFSRSForNewCard(domain.UserID(ownerID), reviewedYesterday.ID, now)
		yesterday.State.Phase = domain.FSRSPhaseLearning
		yesterday.State.Due = now.Add(-time.Hour)                  // due has arrived
		yesterday.State.LastReview = boundary.Add(-24 * time.Hour) // before boundary → learn window
		if err := upsertUserCardFSRSTx(ctx, tx, yesterday); err != nil {
			return err
		}
		// Exact-boundary case: last_review == boundary. The practice predicate is
		// `>=` so equality is TRUE and the card is part of the practice pool. This
		// pins the inclusive comparator — flipping `>=` to `>` drops this card.
		atBoundary := domain.NewUserCardFSRSForNewCard(domain.UserID(ownerID), reviewedAtBoundary.ID, now)
		atBoundary.State.Phase = domain.FSRSPhaseLearning
		atBoundary.State.Due = now.Add(-time.Hour)
		atBoundary.State.LastReview = boundary // exactly at boundary → practice pool (>=)
		if err := upsertUserCardFSRSTx(ctx, tx, atBoundary); err != nil {
			return err
		}
		today := domain.NewUserCardFSRSForNewCard(domain.UserID(ownerID), reviewedToday.ID, now)
		today.State.Phase = domain.FSRSPhaseLearning
		today.State.Due = now.Add(-time.Hour)
		today.State.LastReview = boundary.Add(time.Hour) // after boundary → practice pool
		return upsertUserCardFSRSTx(ctx, tx, today)
	}))

	// This test isolates the shared boundary, so the review window's UTC-date
	// credit bound is passed wide open and every fixture clears it. At its real
	// value the bound could keep reviewedAtBoundary out of the learn window even
	// under a mutation of the strict `<`, silently killing the documented
	// mutation proof; the bound is pinned on its own by
	// TestCardRepository_FindDueCards_ReviewWindowUsesUTCCreditBound.
	openCreditBound := now.Add(time.Second)

	// Learn window: cards reviewed strictly before the boundary, plus the
	// never-reviewed card via the new-card window. reviewedAtBoundary and
	// reviewedToday are excluded (learn predicate is last_review < boundary).
	learn, err := repo.FindDueCardsForUser(ctx, domain.UserID(ownerID), cg.ID, domain.LearnWindow{
		Now:                  now,
		ReviewedBefore:       boundary,
		DueBefore:            domain.EndOfLearnDay(now),
		CreditReviewedBefore: openCreditBound,
	}, 10)
	require.NoError(t, err)
	require.ElementsMatch(t, []string{reviewedYesterday.ID, neverReviewed.ID}, repoCardIDs(learn),
		"learn window holds cards reviewed before the boundary plus never-reviewed new cards")

	// Practice window: exactly the cards reviewed at-or-after the boundary.
	// reviewedYesterday (before boundary) and neverReviewed (NULL last_review)
	// are excluded. Result order is randomized, so compare order-insensitive.
	practice, err := repo.FindPracticeCardsForUser(ctx, domain.UserID(ownerID), cg.ID, boundary, 10)
	require.NoError(t, err)
	require.ElementsMatch(t, []string{reviewedAtBoundary.ID, reviewedToday.ID}, repoCardIDs(practice),
		"practice pool holds exactly the cards reviewed at-or-after the boundary (inclusive >=)")
}

// TestCardRepository_FindPracticeCards_CoversUTCCreditBandBeforeNineJST pins that,
// before 09:00 JST, a card reviewed the previous JST evening lands in practice
// rather than in neither window: the review window withholds it by the UTC credit
// bound, and PracticeReviewedAfter admits it.
func TestCardRepository_FindPracticeCards_CoversUTCCreditBandBeforeNineJST(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	now := time.Date(2026, 7, 18, 23, 0, 0, 0, time.UTC) // 08:00 JST on 2026-07-19
	w := domain.NewLearnWindow(now)
	due := now.Add(-time.Hour)

	eveningBefore := newCard(cg.ID, "reviewed-20-jst-day-before", "back")
	atCreditBound := newCard(cg.ID, "reviewed-at-credit-bound", "back")
	beforeCreditBound := newCard(cg.ID, "reviewed-before-credit-bound", "back")
	for _, card := range []*domain.Card{eveningBefore, atCreditBound, beforeCreditBound} {
		require.NoError(t, repo.Create(ctx, card))
	}
	upsertDueCardState(t, ctx, ownerID, eveningBefore, now, due,
		time.Date(2026, 7, 18, 11, 0, 0, 0, time.UTC), 20)
	upsertDueCardState(t, ctx, ownerID, atCreditBound, now, due,
		w.CreditReviewedBefore, 20)
	upsertDueCardState(t, ctx, ownerID, beforeCreditBound, now, due,
		time.Date(2026, 7, 17, 23, 0, 0, 0, time.UTC), 20)

	learn, err := repo.FindDueCardsForUser(ctx, domain.UserID(ownerID), cg.ID, w, 10)
	require.NoError(t, err)
	require.Equal(t, []string{beforeCreditBound.ID}, repoCardIDs(learn),
		"only the card reviewed before the UTC date start is review-eligible")

	practice, err := repo.FindPracticeCardsForUser(ctx, domain.UserID(ownerID), cg.ID, w.PracticeReviewedAfter(), 10)
	require.NoError(t, err)
	require.ElementsMatch(t, []string{eveningBefore.ID, atCreditBound.ID}, repoCardIDs(practice),
		"practice holds every reviewed card the review window withholds by last_review")

	union := map[string]bool{}
	for _, id := range repoCardIDs(learn) {
		union[id] = true
	}
	for _, id := range repoCardIDs(practice) {
		require.False(t, union[id], "a card must not appear in both windows")
		union[id] = true
	}
	require.Len(t, union, 3, "together the two windows cover every due reviewed card")
}

// TestCardRepository_FindPracticeCards_IgnoresOtherUsersFSRSRows verifies the
// LEFT JOIN is scoped to the calling user via ucs.user_id = ?. Another user
// reviewing the shared card today must not surface it in the querying user's
// practice pool — the querying user has no FSRS row, so their JOIN slot is NULL
// and the last_review >= predicate never matches. Mirrors
// TestCardRepository_FindDueCards_IgnoresOtherUsersFSRSRows.
func TestCardRepository_FindPracticeCards_IgnoresOtherUsersFSRSRows(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	otherUserID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	now := time.Now().UTC().Truncate(time.Microsecond)
	boundary := now.Add(-6 * time.Hour)

	card := newCard(cg.ID, "shared-card", "back")
	require.NoError(t, repo.Create(ctx, card))

	// otherUser reviewed the card after the boundary (today). ownerID has no
	// FSRS row for the card.
	require.NoError(t, testDB.GORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		state := domain.NewUserCardFSRSForNewCard(domain.UserID(otherUserID), card.ID, now)
		state.State.LastReview = boundary.Add(time.Hour)
		state.State.Reps = 1
		return upsertUserCardFSRSTx(ctx, tx, state)
	}))

	got, err := repo.FindPracticeCardsForUser(ctx, domain.UserID(ownerID), cg.ID, boundary, 10)
	require.NoError(t, err)
	require.Empty(t, got,
		"otherUser's today-review must not surface in the calling user's practice pool")
}

// TestCardRepository_FindPracticeCards_CardgroupScoped verifies the
// cards.cardgroup_id predicate: a card reviewed today in a DIFFERENT cardgroup
// of the same user must not leak into the queried cardgroup's practice pool.
func TestCardRepository_FindPracticeCards_CardgroupScoped(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg1 := insertCardgroup(t, ctx, ownerID)
	cg2 := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	now := time.Now().UTC().Truncate(time.Microsecond)
	boundary := now.Add(-6 * time.Hour)

	inGroup := newCard(cg1.ID, "in-group", "back")
	otherGroup := newCard(cg2.ID, "other-group", "back")
	require.NoError(t, repo.Create(ctx, inGroup))
	require.NoError(t, repo.Create(ctx, otherGroup))

	require.NoError(t, testDB.GORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, c := range []*domain.Card{inGroup, otherGroup} {
			state := domain.NewUserCardFSRSForNewCard(domain.UserID(ownerID), c.ID, now)
			state.State.LastReview = boundary.Add(time.Hour) // reviewed today
			state.State.Reps = 1
			if err := upsertUserCardFSRSTx(ctx, tx, state); err != nil {
				return err
			}
		}
		return nil
	}))

	got, err := repo.FindPracticeCardsForUser(ctx, domain.UserID(ownerID), cg1.ID, boundary, 10)
	require.NoError(t, err)
	require.Equal(t, []string{inGroup.ID}, repoCardIDs(got),
		"practice pool must not leak a today-reviewed card from another cardgroup")
}

// TestCardRepository_FindPracticeCards_Limited verifies the LIMIT clause and the
// limit<=0 short-circuit: with three reviewed-today cards a limit of 2 returns
// exactly two of the pool, and limit 0 returns an empty (non-nil) slice without
// executing SQL.
func TestCardRepository_FindPracticeCards_Limited(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	now := time.Now().UTC().Truncate(time.Microsecond)
	boundary := now.Add(-6 * time.Hour)

	pool := make(map[string]bool, 3)
	cards := make([]*domain.Card, 3)
	for i := 0; i < 3; i++ {
		c := newCard(cg.ID, "reviewed-"+string(rune('0'+i)), "back")
		require.NoError(t, repo.Create(ctx, c))
		cards[i] = c
		pool[c.ID] = true
	}
	require.NoError(t, testDB.GORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, c := range cards {
			state := domain.NewUserCardFSRSForNewCard(domain.UserID(ownerID), c.ID, now)
			state.State.LastReview = boundary.Add(time.Hour) // reviewed today
			state.State.Reps = 1
			if err := upsertUserCardFSRSTx(ctx, tx, state); err != nil {
				return err
			}
		}
		return nil
	}))

	got, err := repo.FindPracticeCardsForUser(ctx, domain.UserID(ownerID), cg.ID, boundary, 2)
	require.NoError(t, err)
	require.Len(t, got, 2)
	for _, id := range repoCardIDs(got) {
		require.True(t, pool[id], "limit=2 must select from the reviewed-today pool, got %q", id)
	}

	empty, err := repo.FindPracticeCardsForUser(ctx, domain.UserID(ownerID), cg.ID, boundary, 0)
	require.NoError(t, err)
	require.Empty(t, empty)
	require.NotNil(t, empty, "limit 0 returns an empty non-nil slice")
}

func TestCardRepo_CountMatchingFrontsFold_DistinctCaseVariants(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)

	// Seed three destination cards, including two case variants of one folded key.
	apple := newCard(cg.ID, "Apple", "a")
	appleLower := newCard(cg.ID, "apple", "a2")
	banana := newCard(cg.ID, "banana", "b")
	require.NoError(t, repo.Create(ctx, apple))
	require.NoError(t, repo.Create(ctx, appleLower))
	require.NoError(t, repo.Create(ctx, banana))

	n, err := repo.CountMatchingFrontsFold(ctx, string(cg.ID), []string{"apple", "banana", "cherry"})
	require.NoError(t, err)
	require.Equal(t, int64(2), n, "Apple/apple count once and banana counts once")

	// Empty input is a no-op count of 0 (never a full scan).
	n0, err := repo.CountMatchingFrontsFold(ctx, string(cg.ID), []string{})
	require.NoError(t, err)
	require.Equal(t, int64(0), n0)
}

func TestCardRepo_CountMatchingFrontsFold_SpansChunks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)

	// 55,000 unmatched fronts (11 full chunks), then 15,001 matches so the last match sits
	// alone in the final chunk, then a repeat of the first match: 70,002 fronts would bind
	// 70,003 parameters as one statement, above pgx's 65,535 cap, and an undeduplicated
	// repeat in another chunk would be counted twice.
	const count = 15001
	const pad = 55000
	cards := make([]*domain.Card, count)
	fronts := make([]string, 0, pad+count+1)
	for i := range pad {
		fronts = append(fronts, fmt.Sprintf("absent-%05d", i))
	}
	for i := range cards {
		cards[i] = newCard(cg.ID, fmt.Sprintf("Front-%05d", i), "back")
		fronts = append(fronts, fmt.Sprintf("front-%05d", i))
	}
	fronts = append(fronts, "front-00000")
	require.NoError(t, testDB.GORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		_, txErr := repo.UpsertManyTx(ctx, repository.NewTxForTest(tx), cards)
		return txErr
	}))

	n, err := repo.CountMatchingFrontsFold(ctx, string(cg.ID), fronts)
	require.NoError(t, err)
	require.Equal(t, int64(count), n)
}

func TestCardRepository_FindDueCards_ReviewRowsOrderedByRetrievabilityDesc(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	now := time.Date(2026, 9, 13, 3, 0, 0, 0, time.UTC)
	// Keys (elapsed/stability): A 0.5, B 1.0, C 0.3, D 3.0, so the expected
	// order [C, A, B, D] differs from stability DESC [C, D, A, B],
	// last_review ASC [D, C, A, B] and due ASC [D, A, C, B]; dropping either
	// factor of the key reorders the result.
	var ids []string
	for _, fixture := range []struct {
		name                        string
		elapsed, stability, overdue float64
	}{
		{"A", 10, 20, 3}, {"B", 2, 2, 1}, {"C", 30, 100, 2}, {"D", 90, 30, 4},
	} {
		card := newCard(cg.ID, fixture.name, "back")
		require.NoError(t, repo.Create(ctx, card))
		upsertDueCardState(t, ctx, ownerID, card, now,
			now.Add(-time.Duration(fixture.overdue)*24*time.Hour),
			now.Add(-time.Duration(fixture.elapsed)*24*time.Hour), fixture.stability)
		ids = append(ids, card.ID)
	}
	got, err := repo.FindDueCardsForUser(ctx, domain.UserID(ownerID), cg.ID, domain.NewLearnWindow(now), 20)
	require.NoError(t, err)
	require.Equal(t, []string{ids[2], ids[0], ids[1], ids[3]}, repoCardIDs(got))
}

func TestCardRepository_FindDueCards_ReviewKeyFloorsElapsedDays(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	now := time.Date(2026, 9, 13, 3, 0, 0, 0, time.UTC)
	due := now.Add(-time.Hour)
	// Sub-day offsets separate the floored key from the raw one: A is 47h/S=2
	// (floored 1/2 = 0.5, raw 0.979) and B is 25h/S=1.2 (floored 1/1.2 = 0.833,
	// raw 0.868), so only floor(elapsed days) as in go-fsrs dateDiffRaw yields
	// [A, B]; the unfloored key would yield [B, A].
	a := newCard(cg.ID, "A", "back")
	require.NoError(t, repo.Create(ctx, a))
	upsertDueCardState(t, ctx, ownerID, a, now, due, now.Add(-47*time.Hour), 2)
	b := newCard(cg.ID, "B", "back")
	require.NoError(t, repo.Create(ctx, b))
	upsertDueCardState(t, ctx, ownerID, b, now, due, now.Add(-25*time.Hour), 1.2)
	got, err := repo.FindDueCardsForUser(ctx, domain.UserID(ownerID), cg.ID, domain.NewLearnWindow(now), 10)
	require.NoError(t, err)
	require.Equal(t, []string{a.ID, b.ID}, repoCardIDs(got))
}

func TestCardRepository_FindDueCards_HighStabilityReviewIsServed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ownerID := insertAuthUser(t, ctx)
	cg := insertCardgroup(t, ctx, ownerID)
	repo := repository.NewCardRepository(testDB.GORM)
	now := time.Date(2026, 9, 13, 3, 0, 0, 0, time.UTC)
	card := newCard(cg.ID, "high-stability", "back")
	require.NoError(t, repo.Create(ctx, card))
	upsertDueCardState(t, ctx, ownerID, card, now, now.Add(-24*time.Hour), now.Add(-2*24*time.Hour), 20)
	for i := 0; i < 25; i++ {
		low := newCard(cg.ID, fmt.Sprintf("low-stability-%d", i), "back")
		require.NoError(t, repo.Create(ctx, low))
		upsertDueCardState(t, ctx, ownerID, low, now, now.Add(-24*time.Hour), now.Add(-10*24*time.Hour), 2)
	}
	got, err := repo.FindDueCardsForUser(ctx, domain.UserID(ownerID), cg.ID, domain.NewLearnWindow(now), 20)
	require.NoError(t, err)
	require.Len(t, got, 20)
	require.Equal(t, card.ID, got[0].Card.ID)
}

func TestCardRepository_FindDueCards_Property_MatchesTwoWindows(t *testing.T) {
	t.Parallel()
	seed := rand.Uint64()
	t.Logf("seed = %d", seed)
	rng := rand.New(rand.NewPCG(seed, 1))
	ctx := t.Context()
	db := testDB.GORM.WithContext(ctx)
	repo := repository.NewCardRepository(testDB.GORM)
	phases := []domain.FSRSPhase{domain.FSRSPhaseLearning, domain.FSRSPhaseReview, domain.FSRSPhaseRelearning}
	now := time.Date(2026, 5, 13, 9, 0, 0, 0, time.UTC)
	w := domain.NewLearnWindow(now)
	for trial := range 12 {
		owner := insertAuthUser(t, ctx)
		limit := 1 + rng.IntN(6)
		group := insertCardgroup(t, ctx, owner)
		// Even trials guarantee a new-card backlog and at least one due review.
		unseen := rng.IntN(5)
		if trial%2 == 0 {
			unseen += limit + 1
		}
		count := unseen + 1 + rng.IntN(14)
		for i := range count {
			card := newCard(group.ID, fmt.Sprintf("front-%d", i), "back")
			card.CreatedAt = now.Add(-time.Duration(rng.IntN(5)) * time.Hour)
			card.Position = rng.IntN(10)
			require.NoError(t, repo.Create(ctx, card))
			if i < unseen {
				continue
			}
			due := now.Add(time.Duration(rng.IntN(97)-48) * time.Hour)
			last := now.Add(-time.Duration(rng.IntN(120)+1) * time.Hour)
			if trial%2 == 0 && i == unseen {
				due, last = now, now.Add(-72*time.Hour)
			}
			state := domain.NewUserCardFSRSForNewCard(domain.UserID(owner), card.ID, now)
			state.State.Phase = phases[rng.IntN(len(phases))]
			state.State.Due = due
			state.State.LastReview = last
			state.State.Stability = float64(1 + rng.IntN(8))
			state.State.Reps = 1
			require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
				return upsertUserCardFSRSTx(ctx, tx, state)
			}))
		}

		reviews, fresh := []string{}, []string{}
		require.NoError(t, db.Raw(`SELECT c.id FROM cards c
   JOIN user_card_fsrs f ON f.card_id = c.id AND f.user_id = ?
   WHERE c.cardgroup_id = ? AND f.due < ? AND f.last_review < ? AND f.last_review < ?
   ORDER BY floor(extract(epoch FROM (?::timestamptz - f.last_review)) / 86400)
            / greatest(f.stability, 0.001), f.due, c.id LIMIT ?`,
			owner, group.ID, w.DueBefore, w.ReviewedBefore, w.CreditReviewedBefore, now, limit).Scan(&reviews).Error)
		require.NoError(t, db.Raw(`SELECT c.id FROM cards c
   LEFT JOIN user_card_fsrs f ON f.card_id = c.id AND f.user_id = ?
   WHERE c.cardgroup_id = ? AND f.due IS NULL
   ORDER BY c.created_at DESC, c.position DESC, c.id DESC LIMIT ?`,
			owner, group.ID, limit).Scan(&fresh).Error)

		got, err := repo.FindDueCardsForUser(ctx, domain.UserID(owner), group.ID, w, limit)
		require.NoError(t, err)
		require.Equal(t, append(reviews, fresh...), repoCardIDs(got), "trial %d, limit %d", trial, limit)
	}
}

func TestCardRepository_FindDueCards_RunsOneStatement(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	owner := insertAuthUser(t, ctx)
	group := insertCardgroup(t, ctx, owner)
	db, err := database.Open(ctx, database.Config{URL: testDSN, MaxConns: 1})
	require.NoError(t, err)
	t.Cleanup(db.Close)
	selects := 0
	count := func(tx *gorm.DB) {
		if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(tx.Statement.SQL.String())), "SELECT") {
			selects++
		}
	}
	require.NoError(t, db.GORM.Callback().Query().After("gorm:query").Register("test:due_query", count))
	require.NoError(t, db.GORM.Callback().Row().After("gorm:row").Register("test:due_row", count))
	repo := repository.NewCardRepository(db.GORM)
	_, err = repo.FindDueCardsForUser(ctx, domain.UserID(owner), group.ID, domain.NewLearnWindow(time.Now().UTC()), 5)
	require.NoError(t, err)
	require.Equal(t, 1, selects)
}
