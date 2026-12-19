# Tx and non-Tx repository methods share a private helper to avoid drift

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

When a repository needs to expose both a standalone version and a transactional
version of the same query, do not copy the body. Extract a private helper that
accepts `*gorm.DB` directly and call it from both public methods. Pass the repository handle for standalone reads and the caller's transaction for locked reads. `findCardByID` converts the row to a domain card, maps missing rows and malformed IDs to `ErrNotFound`, and wraps other database failures.

**Why this matters:** a copy-pasted body will eventually drift. The standalone
version might receive an index hint or a filter clause that the Tx version misses,
or the Tx version picks up a bug fix that the standalone version never gets. The
shared helper is the single source of truth — fix it once, both callers benefit.

**Naming convention:** the private helper is named after the operation,
accepting `*gorm.DB` as one of its leading arguments. Two naming forms coexist
in the repository package. Use the aggregate name in `findCardByID` or
an `On`-suffix form (`findDueCardsOn`) used when the operation name alone would
be ambiguous — the `On` suffix reads as "run this query *on* the supplied
handle".

**Lock placement is the caller's job.** `FindByIDForUpdateTx` adds
`clause.Locking{Strength: "UPDATE"}` before delegating; the private helper never
applies a lock of its own. Keeping the lock at the public Tx method lets the
standalone `FindByID` stay lock-free while the transactional path acquires the
row lock the caller needs for a read-modify-write. Note also that
[GORM scan targets with embedded TableName methods](gorm-embedded-tablename-scan-confusion.md)
can silently break LEFT JOIN projection, so a helper that scans a joined query
should use a flat scan target rather than embedding `gormCard`.

## The same helper pattern extends to sibling window queries

The drift-avoidance argument is not limited to a Tx / non-Tx pair. It applies to
any set of queries that must share a SELECT/JOIN so their projection can never
diverge. `findDueCardsOn` (the learn window) and `findPracticeCardsOn` (the
inverse practice window) both call the same `dueRowsOn` helper, which owns the
card columns, FSRS state and due date, and the left join to `user_card_fsrs`. Each window passes its own WHERE predicate, ORDER
BY, and LIMIT; the columns and join can never drift between them because there
is one source. If the practice window inlined its own copy of the SELECT, a
later column addition to the learn window would silently skip practice.

**A shared helper serving callers with different wrap prefixes takes the
message as a parameter.** `dueRowsOn` serves three window queries (review, new, practice) across two
operations whose `eris.Wrap` layer prefixes differ (`repository: card: find due cards` vs.
`repository: card: find practice cards`). A shared helper must not hardcode a
fixed prefix — that would displace the caller-specific module attribution from
the error chain. The prefix travels as a `wrapMsg` argument the caller supplies. The helper wraps query errors with that message and returns the rows on success.

See [`error-classifier-helper-pass-through-with-caller-prefix.md`](../error-wrapping/error-classifier-helper-pass-through-with-caller-prefix.md)
for the full caller-supplied-prefix pattern and its double-wrap failure mode.

**Reference:** `backend/internal/repository/card.go` — `FindByID`,
`FindByIDForUpdateTx`, and `findCardByID`. The window helpers live in `backend/internal/repository/card_due.go`.
These include
`findDueCardsOn` (the shared body behind `FindDueCardsForUser`) and
`findPracticeCardsOn` (behind `FindPracticeCardsForUser`); both delegate to the
shared `dueRowsOn`.
