package main

import (
	"context"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/vektah/gqlparser/v2/ast"
)

const (
	// Two versions of roughly 60 frontend operations may coexist during deployment.
	queryCacheEntries = 200
	// Anonymous clients can fill the cache with ASTs many times larger than the query text.
	// The limit accommodates the longest frontend operation and the introspection query.
	maxCachedQueryTextLen = 4 * 1024
)

type boundedQueryCache struct {
	lru graphql.Cache[*ast.QueryDocument]
}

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
