package resolver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/stretchr/testify/require"

	"backend/graph/generated"
	"backend/graph/model"
	"backend/internal/domain"
	"backend/internal/usecase"
)

func fixedTotal(n int64) func(context.Context) (int64, error) {
	return func(context.Context) (int64, error) { return n, nil }
}

func mustResolveTotal(t *testing.T, count model.TotalCountFunc) int {
	t.Helper()
	n, err := resolveTotalCount(t.Context(), count)
	require.NoError(t, err)
	return n
}

type countRoot struct {
	*Resolver
	query countQuery
}

func (r countRoot) Query() generated.QueryResolver { return r.query }

type countQuery struct {
	generated.QueryResolver
	count model.TotalCountFunc
}

func (q countQuery) CardsByCardgroupConnection(ctx context.Context, _ string, _ *int, _, _ *string) (*model.CardConnection, error) {
	return toCardConnectionModel(ctx, &usecase.Connection[*domain.Card]{CountTotal: q.count}), nil
}
func (q countQuery) MyCardgroupsConnection(ctx context.Context, _ *int, _, _ *string) (*model.CardgroupConnection, error) {
	return toCardgroupConnectionModel(ctx, &usecase.Connection[*domain.Cardgroup]{CountTotal: q.count}), nil
}
func (q countQuery) MasterCardsConnection(ctx context.Context, _ string, _ *int, _, _ *string) (*model.MasterCardConnection, error) {
	return toMasterCardConnectionModel(ctx, &usecase.Connection[*domain.MasterCard]{CountTotal: q.count}), nil
}
func (q countQuery) MasterCatalog(ctx context.Context, _ *int, _, _ *string) (*model.MasterCatalogConnection, error) {
	return toMasterCatalogConnectionModel(ctx, &usecase.Connection[*usecase.MasterCatalogItem]{CountTotal: q.count}), nil
}
func (q countQuery) Users(ctx context.Context, _ *int, _, _ *string) (*model.UserConnection, error) {
	return toUserConnectionModel(ctx, &usecase.Connection[*domain.User]{CountTotal: q.count}), nil
}

var countFields = []string{`cardsByCardgroupConnection(cardgroupId:"deck")`, "myCardgroupsConnection", `masterCardsConnection(masterCardgroupId:"master")`, "masterCatalog", "users"}

type countResponse struct {
	Data   map[string]map[string]any
	Errors []struct{ Extensions map[string]any }
}

func runCountQuery(t *testing.T, field, selection string, count model.TotalCountFunc) countResponse {
	t.Helper()
	root := countRoot{Resolver: &Resolver{}, query: countQuery{count: count}}
	srv := handler.New(generated.NewExecutableSchema(generated.Config{Resolvers: root}))
	srv.AddTransport(transport.POST{})
	body, err := json.Marshal(map[string]string{"query": "{ listing: " + field + " { " + selection + " } }"})
	require.NoError(t, err)
	req := httptest.NewRequest("POST", "/query", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	var resp countResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp), rec.Body.String())
	return resp
}

func TestTotalCount_NotSelected_DoesNotCount(t *testing.T) {
	for _, field := range countFields {
		t.Run(field, func(t *testing.T) {
			var calls atomic.Int32
			resp := runCountQuery(t, field, "pageInfo { hasNextPage }", func(context.Context) (int64, error) { calls.Add(1); return 12, nil })
			require.Empty(t, resp.Errors)
			require.Contains(t, resp.Data["listing"], "pageInfo")
			require.Zero(t, calls.Load())
		})
	}
}

func TestTotalCount_Selected_CountsOnce(t *testing.T) {
	for _, field := range countFields {
		t.Run(field, func(t *testing.T) {
			var calls atomic.Int32
			resp := runCountQuery(t, field, "totalCount", func(context.Context) (int64, error) { calls.Add(1); return 12, nil })
			require.Empty(t, resp.Errors)
			require.Equal(t, float64(12), resp.Data["listing"]["totalCount"])
			require.Equal(t, int32(1), calls.Load())
		})
	}
}

func TestTotalCount_CountError_IsInternal(t *testing.T) {
	resp := runCountQuery(t, "users", "totalCount", func(context.Context) (int64, error) { return 0, errors.New("count failed") })
	require.Len(t, resp.Errors, 1)
	require.Equal(t, "INTERNAL", resp.Errors[0].Extensions["code"])
	require.Nil(t, resp.Data)
}

func TestTotalCount_NilCounter_IsInternal(t *testing.T) {
	resp := runCountQuery(t, "users", "totalCount", nil)
	require.Len(t, resp.Errors, 1)
	require.Equal(t, "INTERNAL", resp.Errors[0].Extensions["code"])
	require.Nil(t, resp.Data)
}
