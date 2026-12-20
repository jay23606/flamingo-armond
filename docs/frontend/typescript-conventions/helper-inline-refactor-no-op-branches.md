# Audit collapsed helpers for branches that lose all side effects

> Part of [`docs/frontend/typescript-conventions.md`](../typescript-conventions.md). See the index for related rules.

When a refactor inlines a multi-purpose helper into a single call site and drops one of the helper's responsibilities at the same time, the surviving guard can leave a branch with no observable effect at all. Consider a helper that updates both the queue and performance mode when a mutation returns a payload. Removing the performance UI and inlining only the queue update leaves a reachable branch with no log, rollback or UI signal.

When data arrives, reconcile the queue. When the mutation rejects, the rejection handler rolls back and returns `null`. Avoid a second warning in that case. If the mutation resolves but the payload is missing, the optimistic queue remains authoritative. Warn with the item and collection IDs so an operator can investigate.

**How to apply:** when refactoring a helper that combines multiple side effects into a single inline call site, audit the resulting guard branches for any case that now has zero observable effect. If a branch can legitimately be reached at runtime but does nothing, replace it with an explicit `console.warn` for operator triage (or a state-rollback, depending on what "no observable effect" hides).
