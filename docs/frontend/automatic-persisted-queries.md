# Automatic Persisted Queries

> Part of [`frontend/CLAUDE.md`](../../frontend/CLAUDE.md). See the index for related chapters.

Wire format, POST-only rationale, and the `useGETForHashedQueries: false` token-leak decision live in [`docs/observability.md` § "Automatic Persisted Queries"](../observability.md#automatic-persisted-queries). Frontend-only implementation notes follow.

In `frontend/src/lib/apollo/client.ts`, `makeClient` puts `requestIdLink` and `makeRetryLink` before the authentication, persisted-query and HTTP links. The last three must stay in this order.

- `authLink` runs before hashing so hash-only POST bodies still carry the Supabase `Authorization: Bearer` header.
- The link from `makeApqLink` runs next so it can rewrite the outbound body to use `extensions.persistedQuery.sha256Hash`.
- `httpLink` is terminal.

### sha256 via native WebCrypto

`frontend/src/lib/apollo/sha256.ts` wraps `crypto.subtle.digest('SHA-256', ...)` and is shared with the APQ link. We intentionally do **not** add the `crypto-hash` npm dependency — native WebCrypto is available in every modern browser and in Node 19+ (which covers Next.js RSC).

### Apollo link chain test gotchas

**`@apollo/client-integration-nextjs` prepends two internal streaming links.** It prepends `ReadFromReadableStreamLink` and `TeeToReadableStreamLink` (which support RSC streaming) to the user-supplied chain before any user links execute. Counting every segment includes those internal links. Assert the relative order of the application links, especially that authentication precedes persisted queries and HTTP comes last.

**`ApolloLink.from` builds a binary tree, not a flat list.** `ApolloLink.from([a, b, c])` produces a binary tree of `ApolloLink` "concat" glue nodes; `a`, `b`, `c` are the leaves. When traversing `link.left` / `link.right` to inspect the chain in tests, stop recursing when you reach a named subclass (`HttpLink`, `PersistedQueryLink`, `SetContextLink`). Descending into `HttpLink` reveals its own internal `ClientAwarenessLink` + `BaseHttpLink` pair and pollutes the segment list with internal implementation details.
