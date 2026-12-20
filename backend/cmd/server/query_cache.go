package main

import (
	"context"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/vektah/gqlparser/v2/ast"
)

const (
	// 200 entries fit all roughly 60 frontend operations with room for two
	// versions to coexist during a deployment.
	queryCacheEntries = 200
	// A parsed AST is many times larger than its query text, so this cap bounds
	// cache memory when anonymous clients fill every entry with dense documents.
	// 4 KiB still fits the longest frontend operation (about 1.2 KiB with
	// __typename added) and the introspection query (about 2 KiB).
	maxCachedQueryTextLen = 4 * 1024
)

// boundedQueryCache skips documents whose query text exceeds maxCachedQueryTextLen.
type boundedQueryCache struct {
	lru graphql.Cache[*ast.QueryDocument]
}

// newQueryCache stores parsed and validated documents by query text.
// AutomaticPersistedQuery only stores query strings by hash.
func newQueryCache() graphql.Cache[*ast.QueryDocument] {
	return &boundedQueryCache{lru: lru.New[*ast.QueryDocument](queryCacheEntries)}
}

func (c *boundedQueryCache) Get(ctx context.Context, key string) (*ast.QueryDocument, bool) {
	return c.lru.Get(ctx, key)
}

func (c *boundedQueryCache) Add(ctx context.Context, key string, doc *ast.QueryDocument) {
	if len(key) > maxCachedQueryTextLen {
		return
	}
	c.lru.Add(ctx, key, doc)
}
