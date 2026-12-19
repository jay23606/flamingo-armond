# `useEffectEvent` replaces ref mirrors for Effect-owned callbacks

> Part of [`docs/frontend/typescript-conventions.md`](../typescript-conventions.md). See the index for related rules.

React 19.2 `useEffectEvent` is the preferred replacement for the old `useRef` mirror pattern when a callback is owned by an Effect or by a callback registered from an Effect.

Use it when you need a subscription callback to read the latest committed values without forcing the subscription effect to re-register on every state change. In `useConnectionPagination` in `frontend/src/lib/pagination/use-connection-pagination.ts`, the Effect watches page availability and fetch errors, observes the sentinel and disconnects on cleanup. Intersection triggers `requestNextPageFromObserver`, which reads the current cursor, search term and page availability.

`useEffectEvent` reads the latest committed state and props, but it is not a stable callback identity. That is acceptable here because the callback is created and consumed inside the Effect-owned subscription path. Do not pass an Effect Event to UI handlers, memoized children, or other places that need stable identity.

For pagination, keep the real request logic in a normal parameterized helper. Skip busy or exhausted connections, take the lock before calling `fetchMore`, clear or record the error on settlement and release the lock in `finally`.

Use that helper directly from Retry buttons and other UI event handlers. UI handlers must not call the Effect Event.

Keep `fetchingRef` as an explicit same-tick mutex for the in-flight window. `useEffectEvent` solves stale reads, not same-tick serialization. Synchronous repeated observer fires can still enqueue overlapping `fetchMore` calls before React commits pending state, and `useTransition` does not close that gap. Scope note: `useEffectEvent` replaces ref-mirror **stale-value capture** patterns. It does NOT replace `fetchingRef`-style same-tick mutex guards — those remain necessary because `useEffectEvent` does not serialize overlapping calls.

This pattern replaces the old cursor/search/hasNextPage ref triplet for IntersectionObserver pagination. The ref-mirror pattern is still a valid fallback for non-Effect callbacks that cannot be called from an Effect-owned subscription, but it is no longer the recommended shape for pagination.
