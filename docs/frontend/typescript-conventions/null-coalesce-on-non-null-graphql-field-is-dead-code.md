# `?? []` on a non-nullable GraphQL list field is dead code

> Part of [`docs/frontend/typescript-conventions.md`](../typescript-conventions.md). See the index for related rules.

For a non-null list of non-null items, codegen emits a required array. Once the query returns data, read the field directly. An empty-array fallback can never run because nullish coalescing only handles null or undefined. It also wrongly suggests the field can be absent.

See `learnNextDueCards` in `schema/card.graphql` and its direct use in `frontend/src/app/learn/[cardgroupId]/page.tsx`.

### What actually surfaces field-level errors

A runtime failure on a required list field does not produce `null` for that field in the client. The outcome depends on the response shape:

- **No `data`** — `gqlFetch` throws a GraphQL error, surfacing through the RSC `try/catch`. The empty-array fallback inside the `try` block is never reached.
- **Partial response** (non-null data alongside `errors`) — `gqlFetch` returns `json.data` for non-auth errors, emitting a `console.warn`. If the error carries `UNAUTHENTICATED` or `FORBIDDEN`, `gqlFetch` re-throws rather than returning partial data.

Neither path produces a `null` value for the field after the `await` resolves without throwing. The empty-array fallback does not protect against either failure mode.

See [`docs/frontend/rsc-error-handling/partial-response-gqlfetch.md`](../rsc-error-handling/partial-response-gqlfetch.md) for the `gqlFetch` contract and [`docs/frontend/codegen.md`](../codegen.md) for how codegen types are generated and consumed.
