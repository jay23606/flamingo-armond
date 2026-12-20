package resolver

import (
	"context"
	"errors"
	"log/slog"

	"backend/graph/model"
	"backend/internal/cursor"
	"backend/internal/domain"
	"backend/internal/gqlerr"
	"backend/internal/usecase"
)

// cursorEncoderFor picks v1 for a zero Ordering and v2 otherwise.
func cursorEncoderFor[T any](conn *usecase.Connection[T]) func(string) string {
	if conn.Ordering == (usecase.PageOrdering{}) {
		return cursor.Encode
	}
	return orderedCursorEncoder(conn.Ordering, conn.OrderKeys)
}

// encodeBoundaryCursor applies enc to a raw boundary id, or returns nil for the
// empty id that means "this page has no boundary row". Splitting it out lets
// PageInfo share the exact encoder the edges use, so startCursor/endCursor and
// the first/last edge cursor are always byte-identical.
func encodeBoundaryCursor(enc func(string) string, id string) *string {
	if id == "" {
		return nil
	}
	s := enc(id)
	return &s
}

// orderedCursorEncoder returns the per-id encoder for a connection with
// explicit ordering. It emits v2 cursors carrying the ordering the page
// was served under plus the ordering-key value the row held at serve time, so
// the next page fetch compares against that captured value instead of
// re-reading a row the client may have edited in the meantime. keys is the
// usecase output's node-id → serialized-ordering-key map; a node missing from
// it yields an empty key, which is also the correct value when the ordering
// key IS the id.
func orderedCursorEncoder(ord usecase.PageOrdering, keys map[string]string) func(string) string {
	return func(id string) string {
		return cursor.EncodeV2(cursor.Payload{
			ID:        id,
			OrderBy:   ord.OrderBy,
			Direction: ord.Direction,
			OrderKey:  keys[id],
		})
	}
}

// buildPageInfo combines page flags with boundaries encoded by encodeBoundaryCursor.
func buildPageInfo(hasNext, hasPrev bool, start, end *string) *model.PageInfo {
	return &model.PageInfo{
		HasNextPage:     hasNext,
		HasPreviousPage: hasPrev,
		StartCursor:     start,
		EndCursor:       end,
	}
}

// buildEdges skips nil nodes and encodes each edge once with the same encoder as PageInfo.
func buildEdges[Item any, Node any, Edge any](
	ctx context.Context,
	items []Item,
	label string,
	enc func(string) string,
	toNode func(Item) *Node,
	getID func(Item) string,
	mkEdge func(cur string, n *Node) *Edge,
) []*Edge {
	edges := make([]*Edge, 0, len(items))
	for _, item := range items {
		n := toNode(item)
		if n == nil {
			slog.WarnContext(ctx, label+": skipping nil entry")
			continue
		}
		edges = append(edges, mkEdge(enc(getID(item)), n))
	}
	return edges
}

type connectionParts[E any] struct {
	Edges      []*E
	PageInfo   *model.PageInfo
	CountTotal model.TotalCountFunc
}

func toConnectionParts[T, N, E any](
	ctx context.Context, label string, conn *usecase.Connection[T],
	toNode func(T) *N, getID func(T) string, mkEdge func(cur string, n *N) *E,
) connectionParts[E] {
	if conn == nil {
		return connectionParts[E]{
			Edges:      []*E{},
			PageInfo:   &model.PageInfo{},
			CountTotal: func(context.Context) (int64, error) { return 0, nil },
		}
	}
	enc := cursorEncoderFor(conn)
	return connectionParts[E]{
		Edges: buildEdges(ctx, conn.Items, label, enc, toNode, getID, mkEdge),
		PageInfo: buildPageInfo(conn.HasNext, conn.HasPrev,
			encodeBoundaryCursor(enc, conn.StartCur), encodeBoundaryCursor(enc, conn.EndCur)),
		CountTotal: conn.CountTotal,
	}
}

func toCardConnectionModel(ctx context.Context, out *usecase.Connection[*domain.Card]) *model.CardConnection {
	parts := toConnectionParts(ctx, "toCardConnectionModel", out,
		toCardModel,
		func(c *domain.Card) string { return c.ID },
		func(cur string, n *model.Card) *model.CardEdge { return &model.CardEdge{Cursor: cur, Node: n} },
	)
	return &model.CardConnection{Edges: parts.Edges, PageInfo: parts.PageInfo, CountTotal: parts.CountTotal}
}

func toCardgroupConnectionModel(ctx context.Context, out *usecase.Connection[*domain.Cardgroup]) *model.CardgroupConnection {
	parts := toConnectionParts(ctx, "toCardgroupConnectionModel", out,
		toCardgroupModel,
		func(cg *domain.Cardgroup) string { return string(cg.ID) },
		func(cur string, n *model.Cardgroup) *model.CardgroupEdge {
			return &model.CardgroupEdge{Cursor: cur, Node: n}
		},
	)
	return &model.CardgroupConnection{Edges: parts.Edges, PageInfo: parts.PageInfo, CountTotal: parts.CountTotal}
}

func toMasterCatalogConnectionModel(ctx context.Context, out *usecase.Connection[*usecase.MasterCatalogItem]) *model.MasterCatalogConnection {
	parts := toConnectionParts(ctx, "toMasterCatalogConnectionModel", out,
		toMasterCardgroupModel,
		func(item *usecase.MasterCatalogItem) string { return item.Cardgroup.ID },
		func(cur string, n *model.MasterCardgroup) *model.MasterCatalogEdge {
			return &model.MasterCatalogEdge{Cursor: cur, Node: n}
		},
	)
	return &model.MasterCatalogConnection{Edges: parts.Edges, PageInfo: parts.PageInfo, CountTotal: parts.CountTotal}
}

func toMasterCardConnectionModel(ctx context.Context, out *usecase.Connection[*domain.MasterCard]) *model.MasterCardConnection {
	parts := toConnectionParts(ctx, "toMasterCardConnectionModel", out,
		toMasterCardModel,
		func(c *domain.MasterCard) string { return c.ID },
		func(cur string, n *model.MasterCard) *model.MasterCardEdge {
			return &model.MasterCardEdge{Cursor: cur, Node: n}
		},
	)
	return &model.MasterCardConnection{Edges: parts.Edges, PageInfo: parts.PageInfo, CountTotal: parts.CountTotal}
}

func toUserConnectionModel(ctx context.Context, out *usecase.Connection[*domain.User]) *model.UserConnection {
	parts := toConnectionParts(ctx, "toUserConnectionModel", out,
		toUserModel,
		func(u *domain.User) string { return string(u.ID) },
		func(cur string, n *model.User) *model.UserEdge { return &model.UserEdge{Cursor: cur, Node: n} },
	)
	return &model.UserConnection{Edges: parts.Edges, PageInfo: parts.PageInfo, CountTotal: parts.CountTotal}
}

func resolveTotalCount(ctx context.Context, count model.TotalCountFunc) (int, error) {
	if count == nil {
		return 0, gqlerr.Internal(ctx, errors.New("connection: missing total count function"))
	}
	total, err := count(ctx)
	if err != nil {
		return 0, gqlerr.FromUsecaseError(ctx, err)
	}
	return int(total), nil
}
