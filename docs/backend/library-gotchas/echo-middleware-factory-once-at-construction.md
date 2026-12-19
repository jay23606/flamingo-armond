# Echo middleware factory: build the no-op decision once, not per-request

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

When a middleware has a feature-flag branch ("do something when configured, otherwise pass through"), evaluate the flag once at construction time and return a different function from the factory. An empty-allowlist check inside the per-request closure runs on every request even when the feature is off. When disabled, return the next handler unchanged so the inliner can eliminate the extra call.

Read the source-of-truth field directly rather than caching the decision in a derived `bool` on the struct — see [Derived flags drift; read the source of truth instead](derived-flags-drift.md).
