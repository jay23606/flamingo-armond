# Table-parameterized bulk repository helper

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

When two aggregates share identical bulk SQL semantics — an ON CONFLICT upsert,
a list-fronts query, and a delete-by-fronts — extract package-private helpers
parameterized by `(tableName, fkColumn string)`. Each aggregate's repository
passes its own table name and FK column; neither imports the other's domain type.
`cards` and `master_cards` share the upsert helper; the list-fronts and
delete-by-fronts helpers currently have a single caller (`masterCardRepo`) and
stay parameterized so another aggregate can reuse them.

## Why

`cards` and `master_cards` share the same `(group_id, front)` upsert shape:

| Table | FK column | Unique conflict key |
|---|---|---|
| `cards` | `cardgroup_id` | `(cardgroup_id, front)` |
| `master_cards` | `master_cardgroup_id` | `(master_cardgroup_id, front)` |

Without shared helpers, each repo duplicates ~270 lines of SQL construction,
`xmax = 0` insert-vs-update counting, and the fragile GORM empty-slice guard.
Duplicated helpers drift independently — a bug fix or a column addition applied
to one copy silently misses the other.

## The shared normalized row struct

`upsertCardRow` in `backend/internal/repository/bulk_card_tx.go` carries the ID, group ID, front, back, position and creation time.

`updated_at` is absent by design: the `BEFORE INSERT OR UPDATE` trigger on both
tables owns that column, so neither the INSERT column list nor the
`ON CONFLICT DO UPDATE SET` clause mentions it.

The struct has no domain imports. `GroupID` maps to `fkColumn` at SQL-build
time; each aggregate's repo fills it from its own domain field.

## The three table-parameterized helpers

All three live in `backend/internal/repository/bulk_card_tx.go` (package-private, not
exported). `cards` currently calls only `upsertManyTx`; `listFrontsByGroupTx` and
`deleteByGroupAndFrontsTx` have a single caller (`masterCardRepo`) and stay
table-parameterized so a second aggregate can reuse them.

### `upsertManyTx`

Builds one multi-row upsert keyed by the group and front
per `bulkStatementChunkRows` (5,000) rows on the same `tx` and sums the per-chunk tallies;
pgx rejects a statement with more than 65,535 bind parameters (6 per row).
The per-row insert-vs-update split uses PostgreSQL's `RETURNING (xmax = 0) AS inserted`
system-column trick — no second query needed. Empty input returns a zero-valued result
with no error. Pre-fills blank IDs via `uuid.NewV7()` (no v4 fallback — see
[`go-library-gotchas.md` § "`uuid.NewV7` failure must propagate"](../../../.claude/rules/go-library-gotchas.md)).

### `listFrontsByGroupTx`

Returns sorted `front` values for the group in ascending order.

### `deleteByGroupAndFrontsTx`

Hard-deletes rows by the scoped `(fkColumn, front)` natural key, one `DELETE` per
`bulkStatementChunkRows` (5,000) fronts on the same `tx`, summing `RowsAffected`; each
statement binds the fronts plus the group id, so one unchunked `IN` list stops at 65,534
fronts under pgx's 65,535-parameter cap. The Notion-sync prune reaches that size when a
master deck it targets has accumulated more stale cards than that through repeated admin
imports. **Empty `fronts`
short-circuits to `(0, nil)` before touching the DB.** Without this guard, GORM
silently drops `WHERE front IN (?)` for an empty slice and deletes every row in
the group — the same trap described in
[`go-library-gotchas.md` § "GORM `WHERE id IN ?` with an empty slice returns all rows"](../../../.claude/rules/go-library-gotchas.md#gorm-where-id-in--with-an-empty-slice-returns-all-rows).
Every caller inherits the guard for free.

## How each aggregate wires the helpers

Each repository maps its domain cards into the shared row type and supplies the table and foreign key.

### `cardRepo` (table `"cards"`, FK `"cardgroup_id"`)

`cardRepo.UpsertManyTx` in `backend/internal/repository/bulk_card_tx.go` maps `CardgroupID` to `GroupID` and converts both text fields to strings before calling `upsertManyTx`.

### `masterCardRepo` (table `"master_cards"`, FK `"master_cardgroup_id"`)

`masterCardRepo.UpsertManyTx` in `backend/internal/repository/master_card.go` uses `MasterCardgroupID` for the group and performs the same text conversions.

The domain-to-row mapping is the only aggregate-specific code. The helper body
is shared.

## Caller owns the eris layer prefix

The shared helper bodies carry **no fixed `layer:` prefix** in their `eris.Wrap`
calls (`"upsert many"`, `"list fronts by cardgroup"`, `"delete by cardgroup and fronts"`).
Each wrapper supplies its own aggregate-scoped prefix (`"repository: card: ..."` vs.
`"repository: master card: ..."`) so the logged `error_chain` attribute is attributed
to the right aggregate. Embedding a fixed prefix in the helper body would displace the
caller-specific module attribution.

This is the same discipline described in
[`.claude/rules/error-wrapping.md` § "Shared helpers must not embed a layer prefix wrap"](../../../.claude/rules/error-wrapping.md)
and demonstrated in `dueRowsOn` (see
[`repo-tx-and-nontx-share-private-helper.md`](repo-tx-and-nontx-share-private-helper.md)).

## Extending to a third aggregate

To reuse the helpers for a new table:

1. Convert the aggregate's cards to `upsertCardRow` values, filling `GroupID` from the aggregate's foreign key.
2. Call the three helpers with the new `tableName` and `fkColumn` strings.
3. Wrap each helper's error with the new aggregate's prefix.

No changes to the shared helpers or to `card.go` / `master_card.go`.

## Reference

- `backend/internal/repository/bulk_card_tx.go` — `upsertCardRow`, `upsertManyTx`,
  `listFrontsByGroupTx`, `deleteByGroupAndFrontsTx`.
- `backend/internal/repository/master_card.go` — `masterCardRepo.UpsertManyTx`,
  `ListFrontsByMasterCardgroupTx`, `DeleteByMasterCardgroupAndFrontsTx`.
- [`repo-tx-and-nontx-share-private-helper.md`](repo-tx-and-nontx-share-private-helper.md)
  — the sibling Tx/non-Tx drift-avoidance pattern and the `wrapMsg` parameter convention.
