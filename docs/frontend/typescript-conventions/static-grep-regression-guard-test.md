# Static-grep regression-rule tests

> Part of [`docs/frontend/typescript-conventions.md`](../typescript-conventions.md). See the index for related rules.

## Why

A grep-based test enforces a **settled architectural decision** — a deprecated pattern stays deleted, or a required pattern stays present. Naming the file `*-contract.test.ts` is misleading: "contract" implies an API surface that can be renegotiated by updating both sides. A regression guard has no renegotiable surface; the rule is closed. Naming the file `*-rule.test.ts` or `*-regression-guard.test.ts` signals enforcement, not specification, and helps reviewers distinguish it from behavioral tests at a glance.

## What

A regression-rule test file contains:

- A **top-of-file comment block** stating: (a) what tokens are forbidden and why, (b) what tokens are required and why, (c) what the file deliberately does NOT test (behavioral invariants), and (d) pointers to companion behavioral test files.
- A `productionSites` array enumerating the source files that must satisfy the rule.
- An `it.each(productionSites)` driver that reads each file with `readFileSync` and applies the rule assertions.
- `expect(source).toContain(<required token>)` for patterns that must be present.
- `expect(source).not.toMatch(<forbidden pattern>)` for deprecated identifiers that must stay absent.

The assertions are intentionally structural, not behavioral. Behavioral invariants (correct cursor values, deduplication, error-halt gates) live in per-file companion test files, not here.

## Worked example

In `frontend/src/app/pagination-ref-triplet-removal-rule.test.ts`, `ioOwningSites` requires the shared observer hook to use `useEffectEvent` for fresh cursor and page state. The guard rejects the old `endCursorRef`, `hasNextPageRef` and `searchQueryRef` mirrors. It checks delegation separately for `migratedSites` and `searchableConnectionSites`. The shared hook keeps `fetchingRef` as a same-tick lock outside the guard’s scope.

## Naming convention

- `*-rule.test.ts` (preferred): signals a regression guard enforcing a settled rule.
- `*-regression-guard.test.ts`: equivalent, slightly more verbose.
- AVOID `*-contract.test.ts`: misleading — "contract" implies a renegotiable API surface.

## Gotchas

- `readFileSync` throws a raw `ENOENT` if a production file is renamed or moved. The failing `it.each` entry name carries the site name; optionally wrap in `try/catch` to re-throw with an explicit "was this file renamed?" message.
- This test does NOT verify behavior. Pair it with companion `.test.tsx` / `.test.ts` files that exercise actual runtime invariants. The rule test is the rot-loud signal; the behavioral tests are the substantive check.
- Scope `productionSites` to genuine call sites of the pattern. Including unrelated files adds noise when they legitimately lack the required token.

## See also

- `frontend/src/app/pagination-ref-triplet-removal-rule.test.ts` — canonical example.
- [`.claude/rules/pagination.md`](../../../.claude/rules/pagination.md) — the rule this guard enforces (no ref-triplet identifiers; `fetchingRef` intentionally retained).
- [`useEffectEvent` replaces ref mirrors for Effect-owned callbacks](useeffectevent-replaces-ref-mirror.md) — the migration this guard locks in.

## Second worked example: mutation option enforcement via `readFileSync`

The `"does not carry optimisticResponse in the handleSwipe mutation"` test in
`frontend/src/app/learn/[cardgroupId]/learn-client.test.tsx` reads the queue
hook source and scopes the assertion to the mutation call. The property
pattern allows comments that explain the
[optimistic response rule](../../../.claude/rules/pagination.md#frontend-cache-patterns).

Check that both the mutation call and its rejection handler exist before inspecting the text between them. Require the variables option and forbid `optimisticResponse` there, since the mutation can return a typed error.

The source check enforces the mutation option rule. The integration tests
exercise queue behavior through `LearnClient`, and
`use-mark-last-viewed-cardgroup.test.tsx` applies the same source check to
the last-viewed mutation.

## Third worked example: forbidden-capability set via `readFileSync` (module read-only by construction)

When the invariant is not "this one token stays absent" but "this module must **never acquire a whole capability**", grep the module source for the full set of tokens that capability would introduce. The capability is proven absent by construction: the import-statement absence is the compile-level half (the module cannot call what it never imports), and the source grep is the regression half (a future edit cannot smuggle the capability back in without tripping the test).

Worked example: `frontend/src/app/learn/[cardgroupId]/practice-client.test.tsx` — the `"PracticeClient FSRS-safe source guards"` block. Practice mode must be FSRS-safe: it re-arranges a purely-local queue and must NEVER write through the swipe mutation, because a write would corrupt the card's review schedule. The guard reads the module source and asserts that `HandleSwipeMutation`, `useMutation` and `optimisticResponse` are absent.

**Why `readFileSync`, not `Component.toString()`, for a forbidden-capability set.** The capability arrives through `import` statements (`import { useMutation } from "@apollo/client/react"`, the swipe-mutation document import). Imports are module-scoped — they live outside the component function body — so `Component.toString()` cannot see them and a `.toString()`-based grep would pass even if the module imported `useMutation`. Reading the source file is the only form that catches an import-level reintroduction. The three tokens (`HandleSwipeMutation`, `useMutation`, `optimisticResponse`) together cover the document, the hook, and the optimistic-write option; expand the set to any new token that would represent a path back to the forbidden capability.
