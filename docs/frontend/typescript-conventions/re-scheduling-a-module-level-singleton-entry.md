# Re-scheduling a module-level singleton entry: commit prior immediately; warn-only on prior failure

> Part of [`docs/frontend/typescript-conventions.md`](../typescript-conventions.md). See the index for related rules.

When the same entity id is re-scheduled on a module-level pending registry (e.g. a fast double-swipe-to-delete on the same row triggers `scheduleDelete` twice for the same card id), naively calling `cancelPending(id)` discards the prior entry without invoking its `commitDelete`. The optimistic cache removal is now permanent — but the server never received the DELETE. Equally bad: routing the prior commit's rejection to `onCommitFailed` shows a user-facing "Could not delete. Please try again." banner for an item already gone from view. The user has no actionable retry path; the banner is misleading.

Remove the prior entry before starting its commit. Preserve the optimistic removal because the new schedule expresses the latest intent.

Per § "`expect.objectContaining({ message })` is not enough — add a discriminating key": include `id` and `err` in the structured warn payload so any test matcher discriminates against a bare `Error` regression.

**Why:** the trade-off is intentional. A server-DELETE failure on the prior entry leaves the client cache and server briefly out of sync — surfaced via a developer-tools warn. The user does NOT see a retry-prompted banner because there is no valid retry path for an entity the user has already re-deleted.

**How to apply:** any module-level pending registry that accepts a re-schedule for an already-pending id must (a) dismiss the prior UI affordance (toast, banner), (b) clear the prior timer, (c) fire the prior `commitDelete` immediately, and (d) route the prior commit's rejection to `console.warn` with a structured `{ id, err }` payload — NOT to the user-facing error callback. Reference: `frontend/src/lib/undo-delete.tsx` `scheduleDelete` re-schedule branch.

## Timer lifecycle checklist

Every timer that drives a deferred commit must be cancelled at three distinct points. Missing any one of them causes the timer to fire redundantly, double-commit, or update stale state after unmount.

1. **Cancel before rescheduling.** When `scheduleX(id)` is called while a prior timer for the same id is already pending, `clearTimeout` the prior handle before setting a new one. (This is the re-schedule branch described above.)

2. **Cancel on unmount.** A `useEffect` that creates a timer must return a cleanup function that calls `clearTimeout`. Use `[]` deps (or the correct deps array) so the cleanup runs exactly once, when the component unmounts. Forgetting this causes the `setTimeout` body to run against an unmounted component, which may call `setState` on an already-unmounted tree or dispatch a mutation after the owning route has been torn down.

3. **Cancel when a parallel synchronous path commits the same work.** When a gesture handler (e.g. a swipe-confirm callback) performs the same commit synchronously, it must also `clearTimeout` the programmatic timer that would have committed later. Without this, the programmatic timer fires after the gesture has already committed, producing a double-commit or a redundant network call.

## Defense-in-depth: id-guard inside the setTimeout body

Even when the gesture path cancels the programmatic timer via `clearTimeout`, a race exists: the JavaScript event loop can have already queued the `setTimeout` callback at the instant `clearTimeout` is called. The callback then runs after the gesture commit, and if it blindly re-commits it creates a duplicate mutation.

Capture the pending entry when scheduling the timer. Before committing, compare it with the current entry for that id. Return if the gesture already removed it or a new schedule replaced it. Checking only the id would allow a stale timer to commit a replacement early.

Both paths remove the entry before committing. The synchronous path also cancels the timer. See `scheduleDelete` in `UndoDeleteProvider` in `frontend/src/lib/undo-delete.tsx`, where the registry is scoped to the provider.
