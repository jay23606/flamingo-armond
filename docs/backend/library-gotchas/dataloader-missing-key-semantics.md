# DataLoader missing-key semantics: `nil data` vs `ErrNotFound` is per-aggregate

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

Two `dataloader/v7` batch functions in this codebase encode opposite postures for "no row matched this key", and the difference is deliberate:

| Loader | Missing-key result | Rationale |
|---|---|---|
| `cardgroupBatchFunc` | Wrapped `loader.ErrNotFound` with the missing key | A cardgroup ID that resolves to nothing is a fetch failure for that aggregate — the caller asked for a specific row and the row does not exist. The resolver branches on `errors.Is` with `loader.ErrNotFound` to translate to a nullable response. |
| `userPreferenceBatchFunc` | Nil data (no error) | A user with no preference row is a legitimate domain state — "the user has not set any preferences yet". An error here would pollute the resolver with a per-request false-positive on every anonymous-leaning workload. |

Both shapes are correct **for their aggregate**. The wrong move is to force the two loaders into a uniform posture for the sake of consistency — that flattens away the domain-level distinction. Pick the posture that matches the aggregate's lifecycle:

- **"absence = error"** when the caller supplies a primary-key identifier they previously read from elsewhere (cardgroup ID embedded in a connection edge, an authenticated user ID, a referenced FK column). The reasonable client expectation is that the row exists; a miss is a stale-reference bug.
- **"absence = data state"** when the aggregate is conditionally created (lazy-upsert preference rows, per-user audit bookmarks). The reasonable client expectation is that the row may or may not exist; the resolver must branch on `nil`.

## Comment the choice at the batch function

Drop a one-line rationale next to the divergent branch so future maintainers do not flatten the two postures. In `userPreferenceBatchFunc`, a missing map entry yields nil data without an error. Explain that this means the user has no preferences yet and callers should check for nil.

## Resolver-side branching is asymmetric

In the [DataLoader two-step chain](dataloader-two-step-chain.md), return an empty result when the preference or its last-viewed cardgroup ID is absent. If the referenced group disappears before the foreign key clears, handle the missing group as another empty result. Propagate cancellation and internal failures at both steps.

The cardgroup step **must** check `errors.Is` with `loader.ErrNotFound` explicitly; the user-preference step **must not** — there is no such error there. A resolver that copies the cardgroup branch over to the preference step adds dead code; a resolver that copies the preference branch over to the cardgroup step silently turns a stale FK reference into a `nil` response with no log entry.

## Reference

`cardgroupBatchFunc` in `backend/internal/loader/cardgroup.go` delegates missing-key handling to `newMapKeyedBatch` in `backend/internal/loader/loader.go`. Compare `userPreferenceBatchFunc` in `backend/internal/loader/user_preference.go` and the consumer `userResolver.LastViewedCardgroup` in `backend/graph/resolver/last_viewed_cardgroup.resolvers.go`.
