package resolver

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/graph/model"
	"backend/internal/cursor"
	"backend/internal/usecase"
)

type buildEdgesItem struct {
	id   string
	node *buildEdgesNode
}

type buildEdgesNode struct {
	id string
}

type buildEdgesEdge struct {
	cursor string
	node   *buildEdgesNode
}

func TestBuildEdges_EncodesCursorOncePerEdge(t *testing.T) {
	t.Parallel()

	items := []buildEdgesItem{
		{id: "a", node: &buildEdgesNode{id: "a"}},
		{id: "b", node: &buildEdgesNode{id: "b"}},
	}

	edges := buildEdges(context.Background(), items, "test", cursor.Encode,
		func(it buildEdgesItem) *buildEdgesNode { return it.node },
		func(it buildEdgesItem) string { return it.id },
		func(cur string, n *buildEdgesNode) *buildEdgesEdge { return &buildEdgesEdge{cursor: cur, node: n} },
	)

	require.Len(t, edges, 2)
	for i, want := range []string{"a", "b"} {
		assert.Equal(t, cursor.Encode(want), edges[i].cursor,
			"edges[%d].cursor must be enc(getID(item)) exactly once", i)
		assert.True(t, strings.HasPrefix(edges[i].cursor, "v1:"),
			"edges[%d].cursor should carry the v1 envelope, got %q", i, edges[i].cursor)
		require.NotNil(t, edges[i].node)
		assert.Equal(t, want, edges[i].node.id, "edge node must be the mapped node")
	}
}

func TestBuildEdges_UsesSuppliedEncoder(t *testing.T) {
	t.Parallel()

	items := []buildEdgesItem{{id: "a", node: &buildEdgesNode{id: "a"}}}
	calls := 0
	enc := func(id string) string {
		calls++
		return "encoded:" + id
	}

	edges := buildEdges(context.Background(), items, "test", enc,
		func(it buildEdgesItem) *buildEdgesNode { return it.node },
		func(it buildEdgesItem) string { return it.id },
		func(cur string, n *buildEdgesNode) *buildEdgesEdge { return &buildEdgesEdge{cursor: cur, node: n} },
	)

	require.Len(t, edges, 1)
	assert.Equal(t, "encoded:a", edges[0].cursor)
	assert.Equal(t, 1, calls, "the encoder must be applied exactly once per edge")
}

func TestOrderedCursorEncoder_EmitsV2WithCapturedKey(t *testing.T) {
	t.Parallel()

	enc := orderedCursorEncoder(
		usecase.PageOrdering{OrderBy: "updated_at", Direction: "DESC"},
		map[string]string{"cg-1": "2026-07-20T04:05:06.789012Z"},
	)

	got, err := cursor.Decode(enc("cg-1"))
	require.NoError(t, err)
	assert.Equal(t, cursor.Payload{
		ID:          "cg-1",
		HasOrdering: true,
		OrderBy:     "updated_at",
		Direction:   "DESC",
		OrderKey:    "2026-07-20T04:05:06.789012Z",
	}, got)

	missing, err := cursor.Decode(enc("cg-unknown"))
	require.NoError(t, err)
	assert.Equal(t, "cg-unknown", missing.ID)
	assert.Empty(t, missing.OrderKey)
}

func TestEncodeBoundaryCursor_EmptyIDIsNil(t *testing.T) {
	t.Parallel()

	assert.Nil(t, encodeBoundaryCursor(cursor.Encode, ""))
	require.NotNil(t, encodeBoundaryCursor(cursor.Encode, "a"))
	assert.Equal(t, cursor.Encode("a"), *encodeBoundaryCursor(cursor.Encode, "a"))
}

// The schema requires a non-null edge.node.
func TestBuildEdges_SkipsNilNodesWithLabel(t *testing.T) {
	// Keep this test serial because it changes the global slog default.
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn})))
	t.Cleanup(func() { slog.SetDefault(prev) })

	items := []buildEdgesItem{
		{id: "x", node: nil},
		{id: "y", node: &buildEdgesNode{id: "y"}},
		{id: "z", node: nil},
	}

	edges := buildEdges(context.Background(), items, "toExampleConnectionModel", cursor.Encode,
		func(it buildEdgesItem) *buildEdgesNode { return it.node },
		func(it buildEdgesItem) string { return it.id },
		func(cur string, n *buildEdgesNode) *buildEdgesEdge { return &buildEdgesEdge{cursor: cur, node: n} },
	)

	require.Len(t, edges, 1, "nil-node items must be skipped")
	assert.Equal(t, "y", edges[0].node.id)

	logged := buf.String()
	assert.Equal(t, 2, strings.Count(logged, "toExampleConnectionModel: skipping nil entry"),
		"expected one warning per skipped nil node carrying the caller label, got: %s", logged)
}

func TestBuildEdges_EmptyInput(t *testing.T) {
	t.Parallel()

	edges := buildEdges(context.Background(), []buildEdgesItem{}, "test", cursor.Encode,
		func(it buildEdgesItem) *buildEdgesNode { return it.node },
		func(it buildEdgesItem) string { return it.id },
		func(cur string, n *buildEdgesNode) *buildEdgesEdge { return &buildEdgesEdge{cursor: cur, node: n} },
	)

	require.NotNil(t, edges, "buildEdges must return a non-nil empty slice")
	assert.Empty(t, edges)
}

func TestCursorEncoderFor_ZeroOrderingEmitsV1(t *testing.T) {
	t.Parallel()
	enc := cursorEncoderFor(&usecase.Connection[string]{})
	assert.Equal(t, cursor.Encode("a"), enc("a"))
}

func TestCursorEncoderFor_OrderingEmitsV2(t *testing.T) {
	t.Parallel()
	enc := cursorEncoderFor(&usecase.Connection[string]{
		Ordering:  usecase.PageOrdering{OrderBy: "position", Direction: "ASC"},
		OrderKeys: map[string]string{"a": "7"},
	})
	assert.Equal(t, cursor.EncodeV2(cursor.Payload{ID: "a", OrderBy: "position", Direction: "ASC", OrderKey: "7"}), enc("a"))
}

func TestToConnectionParts_NilConnectionIsEmptyPage(t *testing.T) {
	t.Parallel()
	parts := toConnectionParts[buildEdgesItem, buildEdgesNode, buildEdgesEdge](t.Context(), "test", nil, nil, nil, nil)
	assert.Equal(t, []*buildEdgesEdge{}, parts.Edges)
	assert.Equal(t, &model.PageInfo{}, parts.PageInfo)
	assert.Zero(t, mustResolveTotal(t, parts.CountTotal))
}
