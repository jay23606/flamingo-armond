# Partial-response errors in `gqlFetch`: auth codes re-throw, others return data + warn

> Part of the [`frontend RSC error handling`](../../../.claude/rules/frontend-rsc-error-handling.md) rules.

`gqlFetch` (`frontend/src/lib/apollo/server.ts`) handles a GraphQL response that carries both `data` and `errors` in two branches:

1. **Non-auth errors** — return `json.data` and emit a `console.warn` for debuggability. This follows GraphQL over HTTP §5.2: partial responses are valid, and callers should not silently lose data when some fields fail.

2. **Auth codes** (`UNAUTHENTICATED` or `FORBIDDEN`) — re-throw an error using the no-data format, the `GraphQL errors: ` prefix followed by the serialized errors array. This preserves the auth-redirect contract every RSC depends on — callers using `isUnauthenticatedGraphQLError` / `isForbiddenGraphQLError` continue to route through `redirect("/login")` or other auth gates correctly.

Without the re-throw, a partial response carrying `UNAUTHENTICATED` would silently bypass auth redirects. Consider a query where `publicConfig` succeeds but `me` fails authentication.

If `gqlFetch` returned `json.data` here, the caller would receive the `publicConfig` field and never see the `UNAUTHENTICATED` signal on `me`. The re-throw ensures the caller's error boundary activates and can redirect to login.

Note: when `data` is absent (null or undefined), the data guard is false, so execution falls through directly to the unconditional throw at the bottom of the errors block. `hasAuthError` is never reached in the no-data case — the auth-code check is only relevant when `data != null`.

The internal `hasAuthError` check in `gqlFetch` scans the errors array for either auth code in the extensions of any entry. Missing codes and non-array values do not match.

This check is intentionally not exported. The public surface for inspecting thrown errors is `isUnauthenticatedGraphQLError` and `isForbiddenGraphQLError` in `graphql-errors.ts` — these are transport-agnostic parsers that callers invoke after catching an error, whereas `hasAuthError` is a transport-layer decision inside `gqlFetch`.

The error message format **must match exactly** across both branches (no-data and partial-response-with-auth) so that `isUnauthenticatedGraphQLError` and `isForbiddenGraphQLError` consume both shapes identically. The literal prefix `"GraphQL errors: "` followed by `JSON.stringify(json.errors)` is the contract; any new code path that throws a GraphQL-errors error must use the same format.

When adding a new auth-related extension code, update both:
- The `hasAuthError` check in `server.ts`.
- The structural parsers in `graphql-errors.ts` (add a new exported helper like `isNewCodeGraphQLError`).

Substring matching the error message is fragile and forbidden — see [`language-policy.md` § "Verify cross-doc symbols against the source of truth"](../../../.claude/rules/language-policy.md#verify-cross-doc-symbols-against-the-source-of-truth-never-against-a-sibling-doc).
