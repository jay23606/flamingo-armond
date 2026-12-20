package resolver_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"

	"backend/graph/generated"
	"backend/graph/resolver"
	"backend/internal/cursor"
	"backend/internal/domain"
	"backend/internal/repository"
	"backend/internal/usecase"
)

// ---------------------------------------------------------------------------
// mockCardgroupRepoForResolver — test double for usecase.CardgroupRepository
// used by the MyCardgroupsConnection resolver tests. Mirrors the test double
// living in internal/usecase/cardgroup_test.go but kept local because the
// usecase package's mock is not exported.
// ---------------------------------------------------------------------------

type mockCardgroupRepoForResolver struct {
	// FindByID is exercised by cardgroup reads and updates.
	findByIDResult *domain.Cardgroup
	findByIDErr    error

	// CountByOwnerMatching supplies the listing total. CountByOwnerTx checks the quota.
	findPageResult []*domain.Cardgroup
	findPageTotal  int64
	countResult    int64
	countErr       error

	// updateResult / updateErr control the return value of Update.
	// Used by the TestResolver_UpdateCardgroup_* tests.
	updateResult *domain.Cardgroup
	updateErr    error
}

func (m *mockCardgroupRepoForResolver) FindByID(_ context.Context, _ string) (*domain.Cardgroup, error) {
	return m.findByIDResult, m.findByIDErr
}

func (m *mockCardgroupRepoForResolver) FindPageByOwner(
	_ context.Context,
	_ string,
	_ *repository.CardgroupCursor,
	_ int,
	_ *string,
) ([]*domain.Cardgroup, error) {
	return m.findPageResult, nil
}

func (m *mockCardgroupRepoForResolver) CountByOwnerMatching(ctx context.Context, ownerID string, search *string) (int64, error) {
	return m.findPageTotal, nil
}

func (m *mockCardgroupRepoForResolver) CountByOwnerTx(_ context.Context, _ repository.Tx, _ string) (int64, error) {
	return m.countResult, m.countErr
}

func (m *mockCardgroupRepoForResolver) CreateTx(_ context.Context, _ repository.Tx, _ *domain.Cardgroup) error {
	return nil
}

func (m *mockCardgroupRepoForResolver) AcquireUserCardgroupLockTx(_ context.Context, _ repository.Tx, _ string) error {
	return nil
}

func (m *mockCardgroupRepoForResolver) Update(_ context.Context, _ string, _ repository.CardgroupUpdate) (*domain.Cardgroup, error) {
	return m.updateResult, m.updateErr
}

func (m *mockCardgroupRepoForResolver) Delete(_ context.Context, _ string) error {
	return nil
}

// stubAdminRoleTxReaderForResolver supplies role membership for resolver tests.
type stubAdminRoleTxReaderForResolver struct {
	isAdmin bool
}

func (s stubAdminRoleTxReaderForResolver) HasRoleTx(_ context.Context, _ repository.Tx, _ string, _ domain.RoleName) (bool, error) {
	return s.isAdmin, nil
}

// newCardgroupSrv builds a gqlgen handler.Server backed by a real
// CardgroupUsecase wired to the supplied mock repository. The admin stub
// returns isAdmin: true so the cardgroup-limit guard is bypassed for all
// tests that do not specifically exercise the limit path.
func newCardgroupSrv(repo usecase.CardgroupRepository) *handler.Server {
	return newCardgroupSrvWithAdmin(repo, stubAdminRoleTxReaderForResolver{isAdmin: true})
}

// newCardgroupSrvWithAdmin builds a gqlgen handler.Server with the supplied
// role reader so tests can exercise the quota for a non-admin caller.
func newCardgroupSrvWithAdmin(repo usecase.CardgroupRepository, roles usecase.AdminRoleTxReader) *handler.Server {
	cgUC := usecase.NewCardgroupUsecase(nil, repo, roles)
	r := resolver.NewResolver(nil, cgUC, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	srv := handler.New(generated.NewExecutableSchema(generated.Config{Resolvers: r}))
	srv.AddTransport(transport.POST{})
	return srv
}

// ---------------------------------------------------------------------------
// MyCardgroupsConnection resolver tests
// ---------------------------------------------------------------------------

const myCardgroupsConnectionQuery = `{"query":"{ myCardgroupsConnection(first: 2) { totalCount edges { cursor node { id name } } pageInfo { hasNextPage hasPreviousPage startCursor endCursor } } }"}`

// TestResolver_MyCardgroupsConnection_Authenticated_DelegatesToUsecase
// verifies the resolver returns the usecase output as a model.CardgroupConnection.
func TestResolver_MyCardgroupsConnection_Authenticated_DelegatesToUsecase(t *testing.T) {
	t.Parallel()

	cgs := []*domain.Cardgroup{
		{ID: domain.CardgroupID("cg1"), OwnerID: "u1", Name: "Alpha"},
		{ID: domain.CardgroupID("cg2"), OwnerID: "u1", Name: "Beta"},
		// The third row is the "+1" fetch the usecase requests so it can
		// detect hasNextPage; the resolver response should NOT include it.
		{ID: domain.CardgroupID("cg3"), OwnerID: "u1", Name: "Gamma"},
	}
	repo := &mockCardgroupRepoForResolver{
		findPageResult: cgs,
		findPageTotal:  3,
	}
	srv := newCardgroupSrv(repo)
	resp := gqlRequest(t, srv, authedCtx("u1"), myCardgroupsConnectionQuery)

	if errs, hasErrs := resp["errors"]; hasErrs {
		t.Fatalf("unexpected errors: %v", errs)
	}
	data, _ := resp["data"].(map[string]any)
	conn, _ := data["myCardgroupsConnection"].(map[string]any)
	if conn == nil {
		t.Fatalf("expected data.myCardgroupsConnection, got nil; response: %v", resp)
	}

	totalCount, _ := conn["totalCount"].(float64)
	if int(totalCount) != 3 {
		t.Fatalf("expected totalCount=3, got %v", totalCount)
	}
	edges, _ := conn["edges"].([]any)
	if len(edges) != 2 {
		t.Fatalf("expected 2 edges (third row trimmed), got %d", len(edges))
	}
	// The cardgroup connection orders by the mutable updated_at column, so it
	// emits v2 cursors: the ordering the page was served under plus the row's
	// ordering-key value captured at serve time.
	assertCardgroupCursor := func(label, got, wantID string) {
		t.Helper()
		p, decErr := cursor.Decode(got)
		if decErr != nil {
			t.Fatalf("%s = %q is not a decodable cursor: %v", label, got, decErr)
		}
		want := cursor.Payload{
			ID:          wantID,
			HasOrdering: true,
			OrderBy:     "updated_at",
			Direction:   string(repository.SortDesc),
			OrderKey:    time.Time{}.UTC().Format(time.RFC3339Nano),
		}
		if p != want {
			t.Fatalf("%s decoded to %+v, want %+v", label, p, want)
		}
	}

	first, _ := edges[0].(map[string]any)
	gotFirstCursor, _ := first["cursor"].(string)
	assertCardgroupCursor("edges[0].cursor", gotFirstCursor, "cg1")
	node, _ := first["node"].(map[string]any)
	if node["name"] != "Alpha" {
		t.Fatalf("expected first node.name=Alpha, got %v", node["name"])
	}

	pageInfo, _ := conn["pageInfo"].(map[string]any)
	if pageInfo["hasNextPage"] != true {
		t.Fatalf("expected hasNextPage=true (overflow row), got %v", pageInfo["hasNextPage"])
	}
	if pageInfo["hasPreviousPage"] != false {
		t.Fatalf("expected hasPreviousPage=false on page 1, got %v", pageInfo["hasPreviousPage"])
	}
	gotStart, _ := pageInfo["startCursor"].(string)
	assertCardgroupCursor("pageInfo.startCursor", gotStart, "cg1")
	gotEnd, _ := pageInfo["endCursor"].(string)
	assertCardgroupCursor("pageInfo.endCursor", gotEnd, "cg2")
	if gotStart != gotFirstCursor {
		t.Fatalf("pageInfo.startCursor %q must be byte-identical to edges[0].cursor %q", gotStart, gotFirstCursor)
	}
}

// ---------------------------------------------------------------------------
// cardgroup(id:) non-disclosure — a foreign-owned read is byte-indistinguishable
// from a non-existent id for an authenticated caller (existence is not leaked).
// ---------------------------------------------------------------------------

const cardgroupByIDQuery = `{"query":"{ cardgroup(id: \"cg1\") { id name } }"}`

// TestResolver_Cardgroup_ForeignOwned_IdenticalToNotFound proves the existence
// oracle is closed: querying a real cardgroup owned by another user and querying
// a non-existent id both resolve to data.cardgroup = null with no top-level
// error, and the two wire responses are byte-identical.
func TestResolver_Cardgroup_ForeignOwned_IdenticalToNotFound(t *testing.T) {
	t.Parallel()

	// Foreign-owned: FindByID returns a real row owned by someone other than
	// the caller (u1).
	foreignRepo := &mockCardgroupRepoForResolver{
		findByIDResult: &domain.Cardgroup{ID: domain.CardgroupID("cg1"), OwnerID: "u-other", Name: "Not yours"},
	}
	foreignResp := gqlRequest(t, newCardgroupSrv(foreignRepo), authedCtx("u1"), cardgroupByIDQuery)

	// Non-existent: FindByID reports ErrNotFound.
	missingRepo := &mockCardgroupRepoForResolver{findByIDErr: repository.ErrNotFound}
	missingResp := gqlRequest(t, newCardgroupSrv(missingRepo), authedCtx("u1"), cardgroupByIDQuery)

	for name, resp := range map[string]map[string]any{"foreign-owned": foreignResp, "non-existent": missingResp} {
		if errs, hasErrs := resp["errors"]; hasErrs {
			t.Fatalf("%s: expected no top-level error, got: %v", name, errs)
		}
		data, _ := resp["data"].(map[string]any)
		cgVal, exists := data["cardgroup"]
		if !exists {
			t.Fatalf("%s: expected data.cardgroup key present (as null), resp=%v", name, resp)
		}
		if cgVal != nil {
			t.Fatalf("%s: expected data.cardgroup == null, got %v", name, cgVal)
		}
	}

	// json.Marshal sorts map keys, so equal marshaled bytes prove the two wire
	// responses are byte-indistinguishable.
	foreignJSON, _ := json.Marshal(foreignResp)
	missingJSON, _ := json.Marshal(missingResp)
	if string(foreignJSON) != string(missingJSON) {
		t.Fatalf("existence oracle: foreign-owned %s differs from non-existent %s", foreignJSON, missingJSON)
	}
}

// ---------------------------------------------------------------------------
// connection.go — toCardgroupConnectionModel
// ---------------------------------------------------------------------------
//
// This helper lives in package resolver but is package-private. The tests
// below exercise it indirectly via the MyCardgroupsConnection resolver:
//
// - toCardgroupConnectionModel non-empty path: covered by
//   TestResolver_MyCardgroupsConnection_Authenticated_DelegatesToUsecase.
// - the empty connection branch: exercised by the empty-result test below.

// TestResolver_MyCardgroupsConnection_Empty_ReturnsEmptyEdges verifies that an
// empty page result returns edges: [] with no startCursor/endCursor. This
// exercises the toCardgroupConnectionModel branch where len(out.Items)==0
// so StartCur/EndCur stay empty and encodeBoundaryCursor maps them to JSON null.
func TestResolver_MyCardgroupsConnection_Empty_ReturnsEmptyEdges(t *testing.T) {
	t.Parallel()

	repo := &mockCardgroupRepoForResolver{
		findPageResult: []*domain.Cardgroup{},
		findPageTotal:  0,
	}
	srv := newCardgroupSrv(repo)
	resp := gqlRequest(t, srv, authedCtx("u1"), myCardgroupsConnectionQuery)

	if errs, hasErrs := resp["errors"]; hasErrs {
		t.Fatalf("unexpected errors: %v", errs)
	}
	data, _ := resp["data"].(map[string]any)
	conn, _ := data["myCardgroupsConnection"].(map[string]any)
	if conn == nil {
		t.Fatalf("expected data.myCardgroupsConnection, got nil")
	}
	totalCount, _ := conn["totalCount"].(float64)
	if int(totalCount) != 0 {
		t.Fatalf("expected totalCount=0, got %v", totalCount)
	}
	edges, _ := conn["edges"].([]any)
	if len(edges) != 0 {
		t.Fatalf("expected 0 edges, got %d", len(edges))
	}
	pageInfo, _ := conn["pageInfo"].(map[string]any)
	if pageInfo["startCursor"] != nil {
		t.Fatalf("expected startCursor=nil for empty connection, got %v", pageInfo["startCursor"])
	}
	if pageInfo["endCursor"] != nil {
		t.Fatalf("expected endCursor=nil for empty connection, got %v", pageInfo["endCursor"])
	}
}

// ---------------------------------------------------------------------------
// CreateCardgroup resolver tests
// ---------------------------------------------------------------------------
// Error translation and the nil-variant guard are covered by
// TestRootFields_TranslateUsecaseErrors.

// createCardgroupBody returns a JSON-encoded mutation body that selects both
// union variants of CreateCardgroupResult. It is the CreateCardgroup analogue
// of setLastViewedMutation: each call site embeds its own name value but
// shares the fragment shape so variant coverage is consistent across tests.
// name must not contain double-quote characters.
func createCardgroupBody(name string) string {
	return `{"query":"mutation { createCardgroup(input: {name: \"` + name + `\"}) { __typename ... on CreateCardgroupSuccess { cardgroup { id name } } ... on InputValidationError { field message } } }"}`
}

// TestResolver_CreateCardgroup_HappyPath verifies that a successful create
// returns the CreateCardgroupSuccess union variant with a non-nil Cardgroup.
// This confirms the resolver reaches the success branch, not the nil guard.
func TestResolver_CreateCardgroup_HappyPath(t *testing.T) {
	t.Parallel()

	repo := &mockCardgroupRepoForResolver{}
	srv := newCardgroupSrv(repo)
	resp := gqlRequest(t, srv, authedCtx("u1"), createCardgroupBody("Test Group"))

	if _, hasErrs := resp["errors"]; hasErrs {
		t.Fatalf("unexpected errors: %v", resp["errors"])
	}
	data, _ := resp["data"].(map[string]any)
	payload, _ := data["createCardgroup"].(map[string]any)
	if payload == nil {
		t.Fatalf("expected data.createCardgroup, got nil; response: %v", resp)
	}
	if payload["__typename"] != "CreateCardgroupSuccess" {
		t.Fatalf("expected CreateCardgroupSuccess, got %v; response: %v", payload["__typename"], resp)
	}
	cg, _ := payload["cardgroup"].(map[string]any)
	if cg == nil {
		t.Fatalf("expected cardgroup in success payload, got nil; response: %v", resp)
	}
	if cg["name"] != "Test Group" {
		t.Fatalf("expected cardgroup.name=Test Group, got %v", cg["name"])
	}
}

// TestResolver_CreateCardgroup_ValidationError_EmptyName verifies that an
// empty name is surfaced as the InputValidationError union variant (errors as
// data), not as a GraphQL protocol error.
func TestResolver_CreateCardgroup_ValidationError_EmptyName(t *testing.T) {
	t.Parallel()

	repo := &mockCardgroupRepoForResolver{}
	srv := newCardgroupSrv(repo)
	resp := gqlRequest(t, srv, authedCtx("u1"), createCardgroupBody(""))

	if _, hasErrs := resp["errors"]; hasErrs {
		t.Fatalf("unexpected errors (validation should come as data): %v", resp["errors"])
	}
	data, _ := resp["data"].(map[string]any)
	payload, _ := data["createCardgroup"].(map[string]any)
	if payload == nil {
		t.Fatalf("expected data.createCardgroup, got nil; response: %v", resp)
	}
	if payload["__typename"] != "InputValidationError" {
		t.Fatalf("expected InputValidationError, got %v; response: %v", payload["__typename"], resp)
	}
	if payload["field"] != "name" {
		t.Fatalf("expected field=name, got %v; response: %v", payload["field"], resp)
	}
}

// createCardgroupBodyWithLimit returns a mutation body that selects all three
// union variants of CreateCardgroupResult, including CardgroupLimitReachedError.
func createCardgroupBodyWithLimit(name string) string {
	return `{"query":"mutation { createCardgroup(input: {name: \"` + name + `\"}) { __typename ... on CreateCardgroupSuccess { cardgroup { id name } } ... on InputValidationError { field message } ... on CardgroupLimitReachedError { message limit current } } }"}`
}

// TestResolver_CreateCardgroup_LimitReached verifies that a non-admin caller
// who already owns domain.GeneralUserCardgroupLimit (5) cardgroups receives the
// CardgroupLimitReachedError union variant with the correct Limit and Current
// fields rather than a GraphQL protocol error.
func TestResolver_CreateCardgroup_LimitReached(t *testing.T) {
	t.Parallel()

	// CountByOwnerTx returns 5 — the non-admin caller is at the limit.
	repo := &mockCardgroupRepoForResolver{countResult: 5}
	// isAdmin: false so the limit check is not bypassed.
	srv := newCardgroupSrvWithAdmin(repo, stubAdminRoleTxReaderForResolver{isAdmin: false})
	resp := gqlRequest(t, srv, authedCtx("u1"), createCardgroupBodyWithLimit("Over Limit"))

	if _, hasErrs := resp["errors"]; hasErrs {
		t.Fatalf("unexpected protocol errors (limit should come as data): %v", resp["errors"])
	}
	data, _ := resp["data"].(map[string]any)
	payload, _ := data["createCardgroup"].(map[string]any)
	if payload == nil {
		t.Fatalf("expected data.createCardgroup, got nil; response: %v", resp)
	}
	if payload["__typename"] != "CardgroupLimitReachedError" {
		t.Fatalf("expected CardgroupLimitReachedError, got %v; response: %v", payload["__typename"], resp)
	}
	limit, _ := payload["limit"].(float64)
	if int(limit) != 5 {
		t.Fatalf("expected limit=5, got %v; response: %v", limit, resp)
	}
	current, _ := payload["current"].(float64)
	if int(current) != 5 {
		t.Fatalf("expected current=5, got %v; response: %v", current, resp)
	}
}

// ---------------------------------------------------------------------------
// UpdateCardgroup union mutation tests
// ---------------------------------------------------------------------------

// updateCardgroupMutation returns a JSON-encoded GraphQL mutation body for
// updateCardgroup, selecting across both union variants.
func updateCardgroupMutation(id, name string) string {
	b, _ := json.Marshal(map[string]any{
		"query": `mutation($id: ID!, $input: UpdateCardgroupInput!) {
			updateCardgroup(id: $id, input: $input) {
				__typename
				... on UpdateCardgroupSuccess { cardgroup { id name } }
				... on InputValidationError { field message }
			}
		}`,
		"variables": map[string]any{
			"id": id,
			"input": map[string]any{
				"name": name,
			},
		},
	})
	return string(b)
}

// TestResolver_UpdateCardgroup_HappyPath verifies that a successful update
// returns the UpdateCardgroupSuccess union variant with the updated cardgroup.
func TestResolver_UpdateCardgroup_HappyPath(t *testing.T) {
	t.Parallel()

	updatedCG := &domain.Cardgroup{ID: domain.CardgroupID("cg-1"), OwnerID: "u-1", Name: "NewName"}
	repo := &mockCardgroupRepoForResolver{
		findByIDResult: &domain.Cardgroup{ID: domain.CardgroupID("cg-1"), OwnerID: "u-1", Name: "OldName"},
		updateResult:   updatedCG,
	}
	srv := newCardgroupSrv(repo)

	resp := gqlRequest(t, srv, authedCtx("u-1"), updateCardgroupMutation("cg-1", "NewName"))

	if _, hasErrs := resp["errors"]; hasErrs {
		t.Fatalf("unexpected errors: %v", resp["errors"])
	}
	data, _ := resp["data"].(map[string]any)
	payload, _ := data["updateCardgroup"].(map[string]any)
	if payload == nil {
		t.Fatalf("expected data.updateCardgroup, got nil; response: %v", resp)
	}
	if payload["__typename"] != "UpdateCardgroupSuccess" {
		t.Fatalf("expected __typename=UpdateCardgroupSuccess, got %v; response: %v", payload["__typename"], resp)
	}
	cg, _ := payload["cardgroup"].(map[string]any)
	if cg == nil {
		t.Fatalf("expected cardgroup in success payload, got nil; response: %v", resp)
	}
	if cg["id"] != "cg-1" {
		t.Fatalf("expected cardgroup.id=cg-1, got %v", cg["id"])
	}
	if cg["name"] != "NewName" {
		t.Fatalf("expected cardgroup.name=NewName, got %v", cg["name"])
	}
}

// TestResolver_UpdateCardgroup_InputValidation verifies that an empty name is
// surfaced as the InputValidationError union variant (errors as data), not as
// a GraphQL protocol error.
func TestResolver_UpdateCardgroup_InputValidation(t *testing.T) {
	t.Parallel()

	repo := &mockCardgroupRepoForResolver{
		findByIDResult: &domain.Cardgroup{ID: domain.CardgroupID("cg-1"), OwnerID: "u-1", Name: "OldName"},
	}
	srv := newCardgroupSrv(repo)

	// An empty name triggers domain.ErrCardgroupNameRequired → InputValidationError.
	resp := gqlRequest(t, srv, authedCtx("u-1"), updateCardgroupMutation("cg-1", ""))

	if _, hasErrs := resp["errors"]; hasErrs {
		t.Fatalf("unexpected errors (validation should come as data): %v", resp["errors"])
	}
	data, _ := resp["data"].(map[string]any)
	payload, _ := data["updateCardgroup"].(map[string]any)
	if payload == nil {
		t.Fatalf("expected data.updateCardgroup, got nil; response: %v", resp)
	}
	if payload["__typename"] != "InputValidationError" {
		t.Fatalf("expected __typename=InputValidationError, got %v; response: %v", payload["__typename"], resp)
	}
	if payload["field"] == nil || payload["field"] == "" {
		t.Fatalf("expected non-empty field in InputValidationError, got %v", payload["field"])
	}
}
