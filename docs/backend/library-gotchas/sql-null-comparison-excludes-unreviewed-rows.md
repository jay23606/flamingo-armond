# SQL comparison on a nullable LEFT JOIN column silently excludes NULL rows

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

A comparison predicate (`>=`, `<`, `<=`, `>`, `=`) against a nullable column
evaluates to `UNKNOWN`, not `TRUE`, when the column is NULL — SQL three-valued
logic. The `WHERE` clause keeps only rows where the predicate is `TRUE`, so
every NULL-column row is silently dropped without a `IS NOT NULL` filter ever
being written. On a LEFT JOIN this is the usual case: rows with no matching
right-side row carry NULL in every projected right-side column.

The trap is that the exclusion is *invisible* in the SQL text. A reviewer
scanning a lower bound on `ucs.last_review` may mistakenly include NULL rows explicitly or
may not realize the NULL rows are gone and reason about them as if they were
included.

## Worked example

`findPracticeCardsOn` (`backend/internal/repository/card_due.go`) selects the
FSRS-safe practice pool — cards whose `last_review` is at or after `reviewedAfter`
(callers pass `LearnWindow.PracticeReviewedAfter()`, the earlier of the JST
learn-day start and the UTC date start). It randomly selects up to the requested limit within the user’s card group.

`ucs` is the `user_card_fsrs` row joined via `LEFT JOIN`. A never-reviewed card
has no FSRS row, so `ucs.last_review` is NULL and the comparison is `UNKNOWN` — the
row is excluded. That is exactly the intended behavior: a card that has never
been reviewed cannot have a `last_review` inside the practice window, so it must
not enter the practice pool. The exclusion is deliberate, **not** a missing
`IS NOT NULL` guard.

## Document the deliberate exclusion in code

Because the guard is implicit, an in-code comment must state that the NULL
exclusion is intended, so a future reader does not add a defensive
`IS NOT NULL` or treat the drop as a bug. See the comment in `findPracticeCardsOn`.

The complementary learn window (`findDueCardsOn`) makes its NULL handling
explicit. Its separate new-card path selects cards with a NULL due date, newest first, breaking ties by descending position and then descending ID.

See the boundary-pin test in
[`strict-cutoff-boundary-fixture-and-mutation-proof.md`](strict-cutoff-boundary-fixture-and-mutation-proof.md).
The shared SELECT/JOIN that makes both windows use the identical projection is
`dueRowsOn`; see [`repo-tx-and-nontx-share-private-helper.md`](repo-tx-and-nontx-share-private-helper.md).
