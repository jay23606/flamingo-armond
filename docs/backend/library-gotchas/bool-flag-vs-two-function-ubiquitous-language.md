# Bool flag vs two-function split: ubiquitous language signals

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

A bool parameter that selects between two distinct error outcomes is a code smell:
the function name no longer expresses which operation the caller is performing.
DDD's ubiquitous language principle says different operations deserve different names.

## The antipattern

A boolean on a cardgroup authorization call hides whether a missing row means invalid user input or an unauthenticated request. Both calls look alike, and reversing the flag changes the error the client sees.

## The fix: two functions with expressive names

In `backend/internal/usecase/ownership.go`, `authorizeCardgroupOrBadInput`
reports a missing user-supplied ID as a correctable validation error on
`cardgroupId`. Use `authorizeCardgroupOrUnauthenticated` for a trusted
foreign key whose missing target suggests stale state or deletion.
Both delegate to `findOwnedCardgroup`, which rejects a foreign owner as
unauthenticated and succeeds for the owner.

## Context pass-through is mandatory between sentinel and infra-wrap arms

Each function in an `Or<X>` / `Or<Y>` pair follows the same classification ladder:
sentinel check → context-done check → `eris.Wrap` fallback. The `isContextDone`
guard **must appear between** the sentinel arm and the `eris.Wrap` fallback. Without
it, a canceled request returns `eris.Wrap(context.Canceled, "...")` — `errors.Is`
still detects the wrapped sentinel, but the returned error is no longer the bare
sentinel, violating the identity-pin rule in
[`pin-unwrapped-context-error-with-identity-check.md`](../../backend/error-wrapping/pin-unwrapped-context-error-with-identity-check.md).

Cover both entry points with cancellation tests. When the implementations
are separate, each needs its own guard. Here the shared lookup calls
`wrapInfraErr` in `backend/internal/usecase/context.go` after the missing-row
check, so both paths preserve error identity.

## When the split is warranted

A bool flag is a signal for splitting when:

1. The two branches represent **semantically different operations** — here, "this is
   user-supplied input" vs. "this came from a trusted FK". The type system cannot
   enforce which path a caller is on, but the function name can.
2. The **error type emitted differs** between branches. A caller reading only the
   function name at a glance should be able to predict the error kind without
   inspecting the body.
3. There is no shared state setup that justifies a single entry point. If both
   branches share 30 lines of setup and differ in only 2, an internal helper with
   a small enum is acceptable; but for a 10-line function that branches entirely
   on the flag, the split costs nothing.

## Bool is not always wrong

A bool flag is fine when it controls a non-semantic detail — for example,
`verbose bool` on a debug formatter, or `includeDeleted bool` on a read-only
query whose error path is identical in both cases. The smell is specifically
"different observable outcomes that callers must reason about differently".

## Analogous pattern in this codebase

`clampLimit` and `clampPracticeLimit` (`backend/internal/usecase/learn.go`)
clamp two different request limits whose **default differs because the semantic
unit differs**. `clampLimit` serves the learn queue, where the unit is a *page*
of due cards: a missing limit falls back to `defaultLimit` (20). `clampPracticeLimit`
serves the practice pool, where the unit is the *whole* pool (every card
`NextDueCards` withholds by `last_review`): a missing limit falls back to the
cap (`maxLimit`, 100), because "the pool is the unit" — paging a replay set
makes no sense. An `isPractice bool` on
a single `clamp(limit, isPractice)` would hide the default-20-vs-default-cap
asymmetry behind the flag, forcing callers to remember which side gets which
default. Two named methods keep the asymmetry visible at every call site
(`NextDueCards` calls `clampLimit`; `PracticeTodaysCards` calls
`clampPracticeLimit`).

## References

- [`.claude/rules/error-wrapping.md`](../../../.claude/rules/error-wrapping.md) — typed errors (`ucerr.*`) returned by usecase code.
- [`consumer-defined-narrow-repo-interface.md`](consumer-defined-narrow-repo-interface.md) — the `CardgroupOwnershipFinder` interface used by the shared lookup.
