# Variadic optional dep injection is an antipattern in constructors

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

A resolver or usecase constructor that accepts a dependency as a variadic argument
(`dep ...*usecase.SomeDep`) looks convenient — callers that do not need the
dependency can simply omit it. But this silently leaves the field as `nil` in any
caller that forgets (or chooses not) to pass it, and the nil dereference is deferred
to the first request that exercises the code path rather than surfacing at boot.

Omitting the learn dependency leaves the resolver without a usecase when the first next-due request arrives.

The fix is to make the dependency a required positional parameter. Tests that do not
exercise `learnNextDueCards` pass `nil` explicitly, making the intent visible at the
call site rather than hiding it behind variadic omission. See `NewResolver` in `backend/graph/resolver/resolver.go`.

The resolver then performs a nil guard before use, or the production wiring
guarantees a non-nil value — either way the failure is explicit. Production wiring in `backend/cmd/server/main.go` supplies the learn usecase.

**The same rule applies to wiring functions, not just constructors.** A function
like `newRouter` that accepts dependencies to pass into middleware or handlers must
declare every required dep as a named positional parameter. Using a variadic last
argument for the final repo (e.g. `swipeRecordRepo ...repository.SwipeRecordRepository`)
produces the same nil-deref hazard at the first request that touches that path
rather than surfacing at the call site.

**Reference:** `backend/graph/resolver/resolver.go` — `NewResolver` accepts
`learnUC usecase.LearnUsecase` as a required positional parameter; the comment
"Tests may pass nil for unused dependencies; do not pass nil from production
wiring" documents the nil-explicit contract. `backend/cmd/server/main.go` —
`newRouter` receives the loader repositories as `ld loaderDeps`, a struct whose
fields are all named, so no repository rides in a variadic tail.
`backend/internal/loader/loader.go` — `Middleware` and `NewWithUserCardFSRS` accept
`userCardFSRSRepo userCardFSRSReader` as a required positional parameter.
`NewWithUserCardFSRS` nil-guards it before building the `UserCardFSRS` loader;
tests that do not exercise that loader pass `nil` explicitly.

**Sister rule:** [`constructor-panics-for-non-empty-config.md`](constructor-panics-for-non-empty-config.md) — when a dependency is always required (no OFF branch), panic at construction rather than deferring the nil deref to runtime.
