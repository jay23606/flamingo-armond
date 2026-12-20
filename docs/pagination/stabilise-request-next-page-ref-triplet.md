# Stabilise `requestNextPage` with `useEffectEvent` and a same-tick mutex

> Part of the [pagination](../../.claude/rules/pagination.md) rules. Cross-referenced by `docs/backend.md` and `frontend/CLAUDE.md`.

This is the compatibility page for the old ref-triplet wording. The recommended React 19.2 shape for IntersectionObserver pagination is `useEffectEvent`.

The production pattern keeps the request logic in a normal helper and moves the observer-only latest-value read into an Effect Event. See `useConnectionPagination` in `frontend/src/lib/pagination/use-connection-pagination.ts`.

Observe the sentinel only when it exists, another page is available and no fetch error is pending. Request a page on intersection and disconnect on cleanup. `fetchNextPage` skips exhausted or busy connections, takes the lock before calling `fetchMore` with the default variables, cursor and search term, and releases it in `finally`. Clear the error on success. On failure, log a structured warning and show a banner.

`useEffectEvent` reads the latest committed `hasNextPage`, `endCursor`, and `searchQuery`, but it is not a stable callback identity. That is fine here because the observer callback is created inside the `useEffect` that owns the subscription. The Effect Event must only be called from Effects or callbacks registered by Effects; do not call it from UI event handlers like Retry buttons.

Keep `fetchingRef` as the explicit same-tick in-flight mutex. `useEffectEvent` does not serialize overlapping `fetchMore` calls, and `useTransition` would not guard synchronous repeated observer fires before pending state commits. `fetchingRef` is retained because it addresses the same-tick serialization problem (preventing duplicate in-flight `fetchMore` calls within a single render tick), which `useEffectEvent` does not solve. The trio (`endCursorRef`, `hasNextPageRef`, `searchQueryRef`) addressed only the stale-closure problem.

Retry calls the request helper directly with the current page availability, cursor and search term. Include the helper and these values in the callback dependencies. If the cursor row was deleted, refetch from the first page instead.

The observer effect keeps structural deps such as `hasNextPage` / `pageInfo.hasNextPage` and `fetchMoreError`. It should not depend on the Effect Event's latest-value reads.

**How to apply:** any paginated hook or client component that subscribes to an IntersectionObserver and advances via `fetchMore` should use this pattern. The shared hook owns the subscription. New paginated hooks should keep the helper parameterized and keep the observer path Effect-owned; do not reintroduce the cursor/search/hasNextPage ref triplet unless you are in a non-Effect callback that cannot call an Effect Event.
