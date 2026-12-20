package resolver_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"

	"backend/graph/generated"
	"backend/graph/resolver"
	"backend/internal/domain"
	"backend/internal/repository"
	"backend/internal/usecase"
)

// ---------------------------------------------------------------------------
// Mock repositories for SwipeUsecase
// ---------------------------------------------------------------------------

// swipeCardRepo satisfies usecase.CardRepoForSwipe.
type swipeCardRepo struct {
	lockSwipeTargetTxResult repository.SwipeTarget
	lockSwipeTargetTxErr    error
}

func (m *swipeCardRepo) LockSwipeTargetTx(_ context.Context, _ repository.Tx, _ string, _ domain.CardgroupID, _ domain.UserID) (repository.SwipeTarget, error) {
	return m.lockSwipeTargetTxResult, m.lockSwipeTargetTxErr
}

// swipeCGRepo satisfies usecase.CardgroupRepoForSwipe.
type swipeCGRepo struct {
	findByIDResult *domain.Cardgroup
	findByIDErr    error
}

func (m *swipeCGRepo) FindByID(_ context.Context, _ string) (*domain.Cardgroup, error) {
	return m.findByIDResult, m.findByIDErr
}

// swipeRecordRepo satisfies usecase.SwipeRecordRepoForSwipe.
type swipeRecordRepo struct {
	saveReviewErr error
}

func (m *swipeRecordRepo) SaveReviewTx(_ context.Context, _ repository.Tx, _ domain.CardReview) error {
	return m.saveReviewErr
}

// userCardFSRSRepo satisfies usecase.UserCardFSRSRepoForSwipe.
type userCardFSRSRepo struct {
	findByIDsTxResult map[string]*domain.UserCardFSRS
	findByIDsTxErr    error
}

func (m *userCardFSRSRepo) FindByUserAndCardIDsTx(_ context.Context, _ repository.Tx, _ string, _ []string) (map[string]*domain.UserCardFSRS, error) {
	return m.findByIDsTxResult, m.findByIDsTxErr
}

// ---------------------------------------------------------------------------
// Server construction helpers
// ---------------------------------------------------------------------------

// swipeFakeTx returns a repository.TxRunner stub that executes fn with a nil repository.Tx.
// The swipe mock repos ignore the tx argument.
func swipeFakeTx() func(context.Context, func(repository.Tx) error) error {
	return func(_ context.Context, fn func(repository.Tx) error) error {
		return fn(nil)
	}
}

// newSwipeSrv builds a gqlgen Server backed by a SwipeUsecase wired with the
// supplied mock repositories and an in-process tx runner.
func newSwipeSrv(
	cardRepo usecase.CardRepoForSwipe,
	cgRepo usecase.CardgroupRepoForSwipe,
	swipeRepo usecase.SwipeRecordRepoForSwipe,
	userFSRSRepo usecase.UserCardFSRSRepoForSwipe,
) *handler.Server {
	swipeUC := usecase.NewSwipeUsecase(
		swipeFakeTx(),
		cardRepo,
		cgRepo,
		swipeRepo,
		nil, // scheduler — nil uses default FSRSScheduler
		userFSRSRepo,
		newDiscardLogger(),
	)
	r := resolver.NewResolver(nil, nil, nil, swipeUC, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	srv := handler.New(generated.NewExecutableSchema(generated.Config{Resolvers: r}))
	srv.AddTransport(transport.POST{})
	return srv
}

// handleSwipeMutation returns a JSON-encoded GraphQL mutation body for
// handleSwipe, selecting across both union variants.
func handleSwipeMutation(cardID, cardgroupID string, rating int) string {
	b, _ := json.Marshal(map[string]any{
		"query": `mutation($input: HandleSwipeInput!) {
			handleSwipe(input: $input) {
				__typename
				... on HandleSwipeSuccess { cardId }
				... on InputValidationError { field message }
			}
		}`,
		"variables": map[string]any{
			"input": map[string]any{
				"cardId":      cardID,
				"cardgroupId": cardgroupID,
				"rating":      rating,
			},
		},
	})
	return string(b)
}

// ---------------------------------------------------------------------------
// HandleSwipe union mutation tests
// ---------------------------------------------------------------------------

// TestResolver_HandleSwipe_HappyPath verifies that a successful swipe returns
// the HandleSwipeSuccess union variant echoing the swiped card id.
func TestResolver_HandleSwipe_HappyPath(t *testing.T) {
	t.Parallel()

	card := repository.SwipeTarget{CardID: "c-1", CardgroupID: "cg-1"}

	cardRepo := &swipeCardRepo{
		lockSwipeTargetTxResult: card,
	}
	cgRepo := &swipeCGRepo{
		findByIDResult: &domain.Cardgroup{ID: "cg-1", OwnerID: "u-1"},
	}
	swipeRepo := &swipeRecordRepo{}
	fsrsRepo := &userCardFSRSRepo{
		findByIDsTxResult: map[string]*domain.UserCardFSRS{}, // no prior state → new card
	}

	srv := newSwipeSrv(cardRepo, cgRepo, swipeRepo, fsrsRepo)

	// Rating 1 = Again — a valid swipe rating.
	resp := gqlRequest(t, srv, authedCtx("u-1"), handleSwipeMutation("c-1", "cg-1", 1))

	if _, hasErrs := resp["errors"]; hasErrs {
		t.Fatalf("unexpected errors: %v", resp["errors"])
	}
	data, _ := resp["data"].(map[string]any)
	payload, _ := data["handleSwipe"].(map[string]any)
	if payload == nil {
		t.Fatalf("expected data.handleSwipe, got nil; response: %v", resp)
	}
	if payload["__typename"] != "HandleSwipeSuccess" {
		t.Fatalf("expected __typename=HandleSwipeSuccess, got %v; response: %v", payload["__typename"], resp)
	}
	if payload["cardId"] != "c-1" {
		t.Fatalf("expected cardId=c-1, got %v; response: %v", payload["cardId"], resp)
	}
}

// TestResolver_HandleSwipe_InputValidation verifies that an invalid swipe rating
// is surfaced as the InputValidationError union variant (errors as data), not
// as a GraphQL protocol error. The rating validation fires before any repo calls.
func TestResolver_HandleSwipe_InputValidation(t *testing.T) {
	t.Parallel()

	// Repos can be minimal stubs — rating validation fires before any repo access.
	cardRepo := &swipeCardRepo{}
	cgRepo := &swipeCGRepo{
		findByIDResult: &domain.Cardgroup{ID: "cg-1", OwnerID: "u-1"},
	}
	swipeRepo := &swipeRecordRepo{}
	fsrsRepo := &userCardFSRSRepo{}

	srv := newSwipeSrv(cardRepo, cgRepo, swipeRepo, fsrsRepo)

	// Rating 999 is not a valid swipe rating → InputValidationError{field:"rating"}.
	resp := gqlRequest(t, srv, authedCtx("u-1"), handleSwipeMutation("c-1", "cg-1", 999))

	if _, hasErrs := resp["errors"]; hasErrs {
		t.Fatalf("unexpected errors (validation should come as data): %v", resp["errors"])
	}
	data, _ := resp["data"].(map[string]any)
	payload, _ := data["handleSwipe"].(map[string]any)
	if payload == nil {
		t.Fatalf("expected data.handleSwipe, got nil; response: %v", resp)
	}
	if payload["__typename"] != "InputValidationError" {
		t.Fatalf("expected __typename=InputValidationError, got %v; response: %v", payload["__typename"], resp)
	}
	if payload["field"] != "rating" {
		t.Fatalf("expected field=rating, got %v", payload["field"])
	}
	if payload["message"] == nil || payload["message"] == "" {
		t.Fatalf("expected non-empty message in InputValidationError, got %v", payload["message"])
	}
}

// TestResolver_HandleSwipe_CardNotFound_InputValidation verifies that when the
// card repo returns ErrNotFound inside the transaction, the resolver surfaces
// the InputValidationError union variant with field "cardId" (errors as data),
// not a GraphQL protocol error.
func TestResolver_HandleSwipe_CardNotFound_InputValidation(t *testing.T) {
	t.Parallel()

	cardRepo := &swipeCardRepo{
		lockSwipeTargetTxErr: repository.ErrNotFound,
	}
	cgRepo := &swipeCGRepo{
		findByIDResult: &domain.Cardgroup{ID: "cg-1", OwnerID: "u-1"},
	}
	swipeRepo := &swipeRecordRepo{}
	fsrsRepo := &userCardFSRSRepo{}

	srv := newSwipeSrv(cardRepo, cgRepo, swipeRepo, fsrsRepo)

	// Rating 1 = Again — passes rating validation, reaches the card lookup.
	resp := gqlRequest(t, srv, authedCtx("u-1"), handleSwipeMutation("c-missing", "cg-1", 1))

	if _, hasErrs := resp["errors"]; hasErrs {
		t.Fatalf("unexpected errors (validation should come as data): %v", resp["errors"])
	}
	data, _ := resp["data"].(map[string]any)
	payload, _ := data["handleSwipe"].(map[string]any)
	if payload == nil {
		t.Fatalf("expected data.handleSwipe, got nil; response: %v", resp)
	}
	if payload["__typename"] != "InputValidationError" {
		t.Fatalf("expected __typename=InputValidationError, got %v; response: %v", payload["__typename"], resp)
	}
	if payload["field"] != "cardId" {
		t.Fatalf("expected field=cardId, got %v", payload["field"])
	}
	if payload["message"] != "card not found" {
		t.Fatalf("expected message=%q, got %v", "card not found", payload["message"])
	}
}
