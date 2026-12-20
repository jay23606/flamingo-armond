package resolver

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/graph/model"
	"backend/internal/cursor"
	"backend/internal/domain"
	"backend/internal/usecase"
)

// stubMasterCardUC records inputs and returns canned results for mapping tests.
type stubMasterCardUC struct {
	gotListInput usecase.MasterCardConnectionInput
	listOut      *usecase.Connection[*domain.MasterCard]

	gotPublicListInput usecase.MasterCardConnectionInput
	publicListOut      *usecase.Connection[*domain.MasterCard]

	gotCreateInput usecase.CreateMasterCardInput
	createOut      usecase.CreateMasterCardOutcome

	gotUpdateID    string
	gotUpdateInput usecase.UpdateMasterCardInput
	updateOut      usecase.UpdateMasterCardOutcome

	gotDeleteID string

	gotBulkIDs []string
	bulkCount  int64

	gotImportInput usecase.ImportMasterCardsInput
	importOut      usecase.ImportMasterCardsOutput
}

func (s *stubMasterCardUC) ListMasterCards(_ context.Context, in usecase.MasterCardConnectionInput) (*usecase.Connection[*domain.MasterCard], error) {
	s.gotListInput = in
	return s.listOut, nil
}

func (s *stubMasterCardUC) ListPublicMasterCards(_ context.Context, in usecase.MasterCardConnectionInput) (*usecase.Connection[*domain.MasterCard], error) {
	s.gotPublicListInput = in
	return s.publicListOut, nil
}

func (s *stubMasterCardUC) CreateMasterCard(_ context.Context, in usecase.CreateMasterCardInput) (usecase.CreateMasterCardOutcome, error) {
	s.gotCreateInput = in
	return s.createOut, nil
}

func (s *stubMasterCardUC) UpdateMasterCard(_ context.Context, id string, in usecase.UpdateMasterCardInput) (usecase.UpdateMasterCardOutcome, error) {
	s.gotUpdateID = id
	s.gotUpdateInput = in
	return s.updateOut, nil
}

func (s *stubMasterCardUC) DeleteMasterCard(_ context.Context, id string) error {
	s.gotDeleteID = id
	return nil
}

func (s *stubMasterCardUC) DeleteMasterCards(_ context.Context, ids []string) (int64, error) {
	s.gotBulkIDs = ids
	return s.bulkCount, nil
}

func (s *stubMasterCardUC) ImportMasterCards(_ context.Context, in usecase.ImportMasterCardsInput) (usecase.ImportMasterCardsOutput, error) {
	s.gotImportInput = in
	return s.importOut, nil
}

// TestAdminMaster_Success verifies the resolver maps the MasterWithCount carrier
// to *model.MasterCardgroup including the cardCount field.
func TestAdminMaster_Success(t *testing.T) {
	t.Parallel()
	stub := &stubMasterCatalogUC{adminMaster: &usecase.MasterWithCount{
		Master: &domain.MasterCardgroup{
			ID:      "m1",
			Name:    domain.CardgroupName("Deck"),
			Status:  domain.MasterStatusDraft,
			Version: 1,
		},
		CardCount: 5,
	}}
	qr := &queryResolver{&Resolver{MasterCatalogUC: stub}}

	got, err := qr.AdminMaster(context.Background(), "m1")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "m1", got.ID)
	assert.Equal(t, model.MasterCardgroupStatusDraft, got.Status)
	assert.Equal(t, 5, got.CardCount)
}

// TestAdminMasterCardsConnection_Success verifies the resolver maps the model
// enums to usecase enums on the way in and the usecase output to the wire
// connection on the way out (edges, totalCount, node fields, cursor encoding).
func TestAdminMasterCardsConnection_Success(t *testing.T) {
	t.Parallel()
	stub := &stubMasterCardUC{listOut: &usecase.Connection[*domain.MasterCard]{
		Items: []*domain.MasterCard{
			{ID: "c1", MasterCardgroupID: "m1", CardFace: domain.CardFace{Front: domain.CardText("front"), Back: domain.CardText("back")}, Position: 1},
			{ID: "c2", MasterCardgroupID: "m1", CardFace: domain.CardFace{Front: domain.CardText("f2"), Back: domain.CardText("b2")}, Position: 2},
		},
		CountTotal: fixedTotal(2),
		HasNext:    true,
		HasPrev:    false,
		StartCur:   "c1",
		EndCur:     "c2",
	}}
	qr := &queryResolver{&Resolver{MasterCardUC: stub}}

	conn, err := qr.AdminMasterCardsConnection(context.Background(), "m1", nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, conn)

	// Input mapping: the deck id passes through.
	assert.Equal(t, "m1", stub.gotListInput.MasterCardgroupID)

	// Output mapping: edges, node fields, totalCount, pageInfo.
	require.Len(t, conn.Edges, 2)
	assert.Equal(t, 2, mustResolveTotal(t, conn.CountTotal))
	assert.Equal(t, "c1", conn.Edges[0].Node.ID)
	assert.Equal(t, "front", conn.Edges[0].Node.Front)
	assert.Equal(t, "back", conn.Edges[0].Node.Back)
	assert.Equal(t, 1, conn.Edges[0].Node.Position)
	assert.Equal(t, "m1", conn.Edges[0].Node.MasterCardgroupID)
	require.NotNil(t, conn.PageInfo)
	assert.True(t, conn.PageInfo.HasNextPage)
	assert.False(t, conn.PageInfo.HasPreviousPage)
}

// TestAdminMasterCardsConnection_TranslatesNonNilInputs verifies that non-nil
// arguments reach the usecase input unchanged. This is the resolver's sole
// mapping responsibility and is not covered by the usecase-layer tests.
func TestAdminMasterCardsConnection_TranslatesNonNilInputs(t *testing.T) {
	t.Parallel()

	first := 5
	afterCur := cursor.Encode("after-id")
	search := "foo"

	stub := &stubMasterCardUC{listOut: &usecase.Connection[*domain.MasterCard]{}}
	qr := &queryResolver{&Resolver{MasterCardUC: stub}}

	_, err := qr.AdminMasterCardsConnection(
		context.Background(),
		"m1",
		&first,
		&afterCur,
		&search,
	)
	require.NoError(t, err)

	in := stub.gotListInput
	assert.Equal(t, "m1", in.MasterCardgroupID, "MasterCardgroupID must pass through")

	require.NotNil(t, in.Search, "Search must be non-nil when provided")
	assert.Equal(t, "foo", *in.Search, "Search must pass through unchanged")

	require.NotNil(t, in.First, "First must be non-nil when provided")
	assert.Equal(t, 5, *in.First, "First must pass through as-is")

	require.NotNil(t, in.After, "After must be non-nil when provided")
	assert.Equal(t, afterCur, *in.After, "After must pass through unchanged")
}

// ---------------------------------------------------------------------------
// PageInfo cursor single-encode regression (test item 4 / C1 fix guard)
// ---------------------------------------------------------------------------

// TestAdminMasterCardsConnection_CursorRoundTrip asserts that the resolver
// applies the connection's encoder exactly once to the raw IDs returned by the
// usecase (the C1 fix: prevent double-encoding). StartCursor, EndCursor, and
// each edge.Cursor must all decode back to the original raw ID, and every one of
// them must carry the v2 envelope with the ordering plus the per-row
// ordering-key value the usecase captured — the master-card listing defaults to
// the admin-mutable POSITION column, so an id-only v1 cursor would move whenever
// a batch import repositions the row it points at.
func TestAdminMasterCardsConnection_CursorRoundTrip(t *testing.T) {
	t.Parallel()

	stub := &stubMasterCardUC{listOut: &usecase.Connection[*domain.MasterCard]{
		Items: []*domain.MasterCard{
			{ID: "first-id", MasterCardgroupID: "m1", CardFace: domain.CardFace{Front: domain.CardText("F"), Back: domain.CardText("B")}, Position: 1},
			{ID: "last-id", MasterCardgroupID: "m1", CardFace: domain.CardFace{Front: domain.CardText("F2"), Back: domain.CardText("B2")}, Position: 2},
		},
		CountTotal: fixedTotal(2),
		HasNext:    false,
		HasPrev:    false,
		StartCur:   "first-id",
		EndCur:     "last-id",
		Ordering:   usecase.PageOrdering{OrderBy: "position", Direction: "ASC"},
		OrderKeys:  map[string]string{"first-id": "1", "last-id": "2"},
	}}
	qr := &queryResolver{&Resolver{MasterCardUC: stub}}

	conn, err := qr.AdminMasterCardsConnection(context.Background(), "m1", nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, conn)
	require.Len(t, conn.Edges, 2)

	// StartCursor must decode to "first-id" (singly encoded).
	require.NotNil(t, conn.PageInfo.StartCursor)
	startDecoded, decErr := cursor.Decode(*conn.PageInfo.StartCursor)
	require.NoError(t, decErr, "StartCursor must be a valid cursor envelope")
	assert.Equal(t, "first-id", startDecoded.ID, "StartCursor must decode to raw ID — double-encode would produce a wrong value")

	// EndCursor must decode to "last-id".
	require.NotNil(t, conn.PageInfo.EndCursor)
	endDecoded, decErr := cursor.Decode(*conn.PageInfo.EndCursor)
	require.NoError(t, decErr, "EndCursor must be a valid cursor envelope")
	assert.Equal(t, "last-id", endDecoded.ID, "EndCursor must decode to raw ID")

	// PageInfo shares the edges' encoder, so the boundary cursors are
	// byte-identical to the first/last edge cursor.
	assert.Equal(t, conn.Edges[0].Cursor, *conn.PageInfo.StartCursor)
	assert.Equal(t, conn.Edges[1].Cursor, *conn.PageInfo.EndCursor)

	// Each edge cursor must decode to its node's ID and carry the captured
	// ordering key.
	wantKeys := []string{"1", "2"}
	for i, edge := range conn.Edges {
		assert.True(t, strings.HasPrefix(edge.Cursor, "v2:"),
			"edges[%d].Cursor should start with \"v2:\", got %q", i, edge.Cursor)
		decoded, decErr := cursor.Decode(edge.Cursor)
		require.NoError(t, decErr, "edge.Cursor for node %s must be a valid cursor envelope", edge.Node.ID)
		assert.Equal(t, cursor.Payload{
			ID:          edge.Node.ID,
			HasOrdering: true,
			OrderBy:     "position",
			Direction:   "ASC",
			OrderKey:    wantKeys[i],
		}, decoded, "edges[%d].Cursor must carry the captured ordering key", i)
	}
}

// ---------------------------------------------------------------------------
// MasterCardsConnection (public, catalog-visible)
// ---------------------------------------------------------------------------

// TestMasterCardsConnection_Success verifies the public resolver routes through
// ListPublicMasterCards (NOT the admin ListMasterCards), forwards its inputs, and
// maps the usecase output to the wire connection.
func TestMasterCardsConnection_Success(t *testing.T) {
	t.Parallel()
	stub := &stubMasterCardUC{publicListOut: &usecase.Connection[*domain.MasterCard]{
		Items: []*domain.MasterCard{
			{ID: "c1", MasterCardgroupID: "m1", CardFace: domain.CardFace{Front: domain.CardText("front"), Back: domain.CardText("back")}, Position: 1},
		},
		CountTotal: fixedTotal(1),
		StartCur:   "c1",
		EndCur:     "c1",
	}}
	qr := &queryResolver{&Resolver{MasterCardUC: stub}}

	conn, err := qr.MasterCardsConnection(context.Background(), "m1", nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, conn)

	// The public resolver must route through ListPublicMasterCards: the admin
	// list input must stay zero, and the public input must carry the arguments.
	assert.Equal(t, "", stub.gotListInput.MasterCardgroupID, "admin ListMasterCards must not be called")
	assert.Equal(t, "m1", stub.gotPublicListInput.MasterCardgroupID)

	require.Len(t, conn.Edges, 1)
	assert.Equal(t, 1, mustResolveTotal(t, conn.CountTotal))
	assert.Equal(t, "c1", conn.Edges[0].Node.ID)
	assert.Equal(t, "front", conn.Edges[0].Node.Front)
	assert.Equal(t, "m1", conn.Edges[0].Node.MasterCardgroupID)
}
