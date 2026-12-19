# Interleave trailing-append paths need a non-divisible fixture per direction

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

A ratio-based interleave like `OrderingPolicy.Apply` (4 new per 1 review,
largest remainder) has two trailing-append paths that the main
`for i < len(newC) && j < len(reviewC)` loop never executes — one for each
bucket that runs empty first. In `backend/internal/domain/service/due_card_ordering.go`, `interleave`
takes one card per slot from the bucket furthest behind its share, subject
to the new-card cap. When one bucket empties, the other drains in repository order.

Even a balanced 16-new, 4-review fixture at 4:1 exhausts reviews on slot 16,
leaving four new cards. It cannot verify the trailing-review path. Use a
multi-card surplus in each direction to test that both tails preserve order.

### Two fixtures per interleave

To cover both trailing paths, two distinct fixtures are required:

| Fixture | Cards | Path exercised |
|---|---|---|
| `1 new + 7 review` | new bucket empties on slot 2, review bucket has trailing surplus | trailing-review append |
| `10 new + 2 review` | review bucket empties on slot 6, then new bucket has trailing surplus | trailing-new append |

The 80% cap reserves slot 1 for review. With one new card, slot 2 consumes it and the tail emits reviews 1 through 6. With two reviews, slots 1 and 6 consume them and the tail emits new cards 4 through 9. Both ranges use zero-based card indices.

### Phase zero-value collapses the partition

A separate but related pitfall: `domain.DueCard{Card: c}` leaves
`Phase` at its zero value (`FSRSPhaseNew`). A test built only from
zero-value fixtures exercises ONLY the new-bucket branch of `partition` —
the review-bucket branch is never entered, and no interleave path runs at
all because the review bucket is empty. Any fixture intended to exercise
the review-bucket path or the interleave loop MUST set
`Phase: FSRSPhaseReview` (or `Learning` / `Relearning`) explicitly.

**Reference:** `backend/internal/domain/service/due_card_ordering_test.go` —
`TestInterleave_TrailingReviewAppend` (1N+7R fixture) and
`TestInterleave_TrailingNewAppend` (10N+2R fixture) cover the two
trailing paths. `backend/internal/usecase/swipe_performance_test.go` carries
the inline comment `Phase: FSRSPhaseReview exercises the review-bucket path`
at every `findDueRows` fixture that needs the review bucket populated.
