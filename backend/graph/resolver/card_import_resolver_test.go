package resolver_test

import (
	"context"
	"encoding/base64"
	"testing"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"

	"backend/graph/generated"
	"backend/graph/resolver"
	"backend/internal/domain"
	"backend/internal/repository"
	"backend/internal/usecase"
)

type cardImportResolverCardgroupRepo struct{}

func (cardImportResolverCardgroupRepo) FindByID(_ context.Context, _ string) (*domain.Cardgroup, error) {
	return nil, nil
}

type mockUserRoleRepository struct {
	isAdmin bool
	err     error
}

func (m *mockUserRoleRepository) HasRole(_ context.Context, _ string, _ domain.RoleName) (bool, error) {
	return m.isAdmin, m.err
}

func (m *mockUserRoleRepository) HasRoleTx(_ context.Context, _ repository.Tx, _ string, _ domain.RoleName) (bool, error) {
	return m.isAdmin, m.err
}

func newCardImportOnlySrv() *handler.Server {
	cardImportUC := usecase.NewCardImportUsecase(cardImportResolverCardgroupRepo{}, nil, nil)
	r := resolver.NewResolver(nil, nil, nil, nil, cardImportUC, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	srv := handler.New(generated.NewExecutableSchema(generated.Config{Resolvers: r}))
	srv.AddTransport(transport.POST{})
	return srv
}

func validateCardImportQuery(payload string) string {
	return `{"query":"{ validateCardImport(input: { payload: \"` + payload + `\" }) { valid parsedCards { front back line } errors { line message kind } } }"}`
}

func TestValidateCardImport_AuthenticatedHappyPath(t *testing.T) {
	t.Parallel()

	srv := newCardImportOnlySrv()
	// Use UTF-8 byte literals to keep the source ASCII-only.
	raw := "apple\xe3\x80\x80\xe3\x82\x8a\xe3\x82\x93\xe3\x81\x94"
	payload := base64.StdEncoding.EncodeToString([]byte(raw))
	resp := gqlRequest(t, srv, authedCtx("u1"), validateCardImportQuery(payload))

	if _, hasErrs := resp["errors"]; hasErrs {
		t.Fatalf("unexpected errors: %v", resp["errors"])
	}
	data, _ := resp["data"].(map[string]any)
	result, _ := data["validateCardImport"].(map[string]any)
	if result == nil {
		t.Fatalf("expected data.validateCardImport, got nil; response: %v", resp)
	}
	if result["valid"] != true {
		t.Fatalf("expected valid=true, got %v", result["valid"])
	}
	words, _ := result["parsedCards"].([]any)
	if len(words) != 1 {
		t.Fatalf("expected 1 parsedCard, got %d", len(words))
	}
	errs, _ := result["errors"].([]any)
	if len(errs) != 0 {
		t.Fatalf("expected 0 errors, got %d: %v", len(errs), errs)
	}
}

type mockCardImportUsecase struct {
	returnOut   usecase.ImportCardsOutput
	validateOut usecase.ValidateCardImportOutcome
	validateErr error
}

func (m *mockCardImportUsecase) Import(_ context.Context, _ usecase.ImportCardsInput) (usecase.ImportCardsOutput, error) {
	return m.returnOut, nil
}

func (m *mockCardImportUsecase) Validate(_ context.Context, _ string) (usecase.ValidateCardImportOutcome, error) {
	if m.validateErr != nil {
		return usecase.ValidateCardImportOutcome{}, m.validateErr
	}
	return m.validateOut, nil
}

func newImportCardsSrv(cardImportUC usecase.CardImportUsecase) *handler.Server {
	r := resolver.NewResolver(nil, nil, nil, nil, cardImportUC, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	srv := handler.New(generated.NewExecutableSchema(generated.Config{Resolvers: r}))
	srv.AddTransport(transport.POST{})
	return srv
}

func importCardsMutation(cardgroupID, payload string) string {
	return `{"query":"mutation { importCards(input: { cardgroupId: \"` + cardgroupID + `\", payload: \"` + payload + `\" }) { inserted updated errors { line message kind } } }"}`
}

func TestImportCards_ResolverHappyPath(t *testing.T) {
	t.Parallel()

	mock := &mockCardImportUsecase{
		returnOut: usecase.ImportCardsOutput{
			Inserted: 7,
			Updated:  3,
			Errors: []usecase.CardImportError{
				{Line: 5, Message: "duplicate", Kind: usecase.CardImportErrKindHard},
			},
		},
	}
	srv := newImportCardsSrv(mock)
	payload := base64.StdEncoding.EncodeToString([]byte("apple fruit"))
	resp := gqlRequest(t, srv, authedCtx("u1"), importCardsMutation("cg-1", payload))

	if _, hasErrs := resp["errors"]; hasErrs {
		t.Fatalf("unexpected top-level errors: %v", resp["errors"])
	}
	data, _ := resp["data"].(map[string]any)
	result, _ := data["importCards"].(map[string]any)
	if result == nil {
		t.Fatalf("expected data.importCards, got nil; response: %v", resp)
	}

	if got, _ := result["inserted"].(float64); int(got) != 7 {
		t.Fatalf("expected inserted=7, got %v", result["inserted"])
	}
	if got, _ := result["updated"].(float64); int(got) != 3 {
		t.Fatalf("expected updated=3, got %v", result["updated"])
	}

	errs, _ := result["errors"].([]any)
	if len(errs) != 1 {
		t.Fatalf("expected 1 error entry, got %d: %v", len(errs), errs)
	}
	firstErr, _ := errs[0].(map[string]any)
	if line, _ := firstErr["line"].(float64); int(line) != 5 {
		t.Fatalf("expected errors[0].line=5, got %v", firstErr["line"])
	}
	if msg, _ := firstErr["message"].(string); msg != "duplicate" {
		t.Fatalf("expected errors[0].message=%q, got %q", "duplicate", msg)
	}
}

func TestImportCards_ResolverMapsValidationErrorLine(t *testing.T) {
	t.Parallel()

	mock := &mockCardImportUsecase{
		returnOut: usecase.ImportCardsOutput{
			Inserted: 0,
			Updated:  1,
			Errors: []usecase.CardImportError{
				{
					Line:    3,
					Message: "duplicated front (apple) was overridden with the new back (fruit)",
					Kind:    usecase.CardImportErrKindDuplicate,
					Front:   "apple",
					Back:    "fruit",
				},
			},
		},
	}
	srv := newImportCardsSrv(mock)
	payload := base64.StdEncoding.EncodeToString([]byte("apple fruit"))
	resp := gqlRequest(t, srv, authedCtx("u1"), importCardsMutation("cg-1", payload))

	if _, hasErrs := resp["errors"]; hasErrs {
		t.Fatalf("unexpected top-level errors: %v", resp["errors"])
	}
	data, _ := resp["data"].(map[string]any)
	result, _ := data["importCards"].(map[string]any)
	if result == nil {
		t.Fatalf("expected data.importCards, got nil; response: %v", resp)
	}

	errs, _ := result["errors"].([]any)
	if len(errs) != 1 {
		t.Fatalf("expected 1 error entry, got %d: %v", len(errs), errs)
	}
	entry, _ := errs[0].(map[string]any)
	if line, _ := entry["line"].(float64); int(line) != 3 {
		t.Fatalf("expected errors[0].line=3, got %v", entry["line"])
	}
}

func TestValidateCardImport_ResolverKind(t *testing.T) {
	t.Parallel()

	srv := newCardImportOnlySrv()

	raw := "orphan"
	payload := base64.StdEncoding.EncodeToString([]byte(raw))
	resp := gqlRequest(t, srv, authedCtx("u1"), validateCardImportQuery(payload))

	if _, hasErrs := resp["errors"]; hasErrs {
		t.Fatalf("unexpected top-level errors: %v", resp["errors"])
	}
	data, _ := resp["data"].(map[string]any)
	result, _ := data["validateCardImport"].(map[string]any)
	if result == nil {
		t.Fatalf("expected data.validateCardImport, got nil; response: %v", resp)
	}
	errs, _ := result["errors"].([]any)
	if len(errs) != 1 {
		t.Fatalf("expected 1 validation error, got %d: %v", len(errs), errs)
	}
	entry, _ := errs[0].(map[string]any)

	if kind, _ := entry["kind"].(string); kind != "FRONT_ONLY" {
		t.Fatalf("errors[0].kind = %q, want %q", kind, "FRONT_ONLY")
	}
}

// Inject HARD directly because whole-payload rejections bypass the resolver mapper.
func TestImportCards_ResolverKindHard(t *testing.T) {
	t.Parallel()

	mock := &mockCardImportUsecase{
		returnOut: usecase.ImportCardsOutput{
			Inserted: 0,
			Updated:  0,
			Errors: []usecase.CardImportError{
				{
					Line:    0,
					Message: "unrecoverable parse failure",
					Kind:    usecase.CardImportErrKindHard,
				},
			},
		},
	}
	srv := newImportCardsSrv(mock)
	payload := base64.StdEncoding.EncodeToString([]byte("apple fruit"))
	resp := gqlRequest(t, srv, authedCtx("u1"), importCardsMutation("cg-1", payload))

	if _, hasErrs := resp["errors"]; hasErrs {
		t.Fatalf("unexpected top-level errors: %v", resp["errors"])
	}
	data, _ := resp["data"].(map[string]any)
	result, _ := data["importCards"].(map[string]any)
	if result == nil {
		t.Fatalf("expected data.importCards, got nil; response: %v", resp)
	}
	errs, _ := result["errors"].([]any)
	if len(errs) != 1 {
		t.Fatalf("expected 1 error entry, got %d: %v", len(errs), errs)
	}
	entry, _ := errs[0].(map[string]any)

	if kind, _ := entry["kind"].(string); kind != "HARD" {
		t.Fatalf("errors[0].kind = %q, want %q", kind, "HARD")
	}
}

func TestImportCards_ResolverKindDuplicate(t *testing.T) {
	t.Parallel()

	mock := &mockCardImportUsecase{
		returnOut: usecase.ImportCardsOutput{
			Inserted: 1,
			Updated:  0,
			Errors: []usecase.CardImportError{
				{
					Line:    1,
					Message: "duplicated front (apple) was overridden with the new back (fruit)",
					Kind:    usecase.CardImportErrKindDuplicate,
					Front:   "apple",
					Back:    "fruit",
				},
			},
		},
	}
	srv := newImportCardsSrv(mock)
	payload := base64.StdEncoding.EncodeToString([]byte("apple fruit"))
	resp := gqlRequest(t, srv, authedCtx("u1"), importCardsMutation("cg-1", payload))

	if _, hasErrs := resp["errors"]; hasErrs {
		t.Fatalf("unexpected top-level errors: %v", resp["errors"])
	}
	data, _ := resp["data"].(map[string]any)
	result, _ := data["importCards"].(map[string]any)
	if result == nil {
		t.Fatalf("expected data.importCards, got nil; response: %v", resp)
	}
	errs, _ := result["errors"].([]any)
	if len(errs) != 1 {
		t.Fatalf("expected 1 error entry, got %d: %v", len(errs), errs)
	}
	entry, _ := errs[0].(map[string]any)

	if kind, _ := entry["kind"].(string); kind != "DUPLICATE" {
		t.Fatalf("errors[0].kind = %q, want %q", kind, "DUPLICATE")
	}
}
