# GORM embedded struct with `TableName()` silently breaks the outer scan

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

A scan target that embeds another row struct inherits the embedded type's
`TableName()` method via Go's method promotion. GORM's schema parser then
resolves the embedded type's schema (its columns, its `TableName`) instead of
the outer struct's, and column-to-field mapping silently breaks. The outer
struct's own non-overlapping fields (extra columns from a JOIN, for example)
either never populate or scan into the embedded fields by accident.

The failure mode is silent: no scan error, no log line. Affected fields land
with the Go zero value. For string primary keys this means `id == ""` for
every row — easy to miss in tests that only inspect the joined columns.

**Flatten the scan target** and specify the table and projection explicitly. In `backend/internal/repository/card_due.go`, `findDueCardsOn` delegates the scan to `dueRowsOn`. The flat `dueCardRow` holds card columns alongside nullable state and due values from the per-user left join. Document why the row must stay flat so future changes do not reintroduce a promoted `TableName`.

**Why not `db.Model(&gormCard{}).Select(...).Find(&rows)`:** `Model` sets the
table but leaves the embedded-schema confusion intact when `rows` itself
embeds a typed row. The flat scan target + explicit `Table` is the smallest
fix that survives future column additions.

The gotcha is not limited to LEFT JOIN columns. It bites **any** scan target
that embeds a `TableName()`-carrying row struct to ride an extra projected
column alongside it — including a **correlated-subquery aggregate**. The
catalog page query `FindPublishedPage` (`master_cardgroup.go`) projects
`mcg.*, (SELECT COUNT(*) …) AS card_count` and originally scanned into a
`gormMasterCatalogRow` that embedded `gormMasterCardgroup`. The `card_count`
field mapped, but every embedded column (`id`, `name`, `status`, …) scanned to
its zero value, so the query "returned rows" whose IDs were all `""`. The fix
is the same flatten: a flat struct listing each `master_cardgroups` column plus
`card_count`, with a `toGorm()` method that rebuilds `gormMasterCardgroup` so
the domain conversion stays in one place. An explicit table alias sets the
FROM clause, but column binding still uses the embedded type’s schema.

This failure is invisible to usecase unit tests that mock the repository — only
an integration test against a real Postgres exercises the GORM scan path and
catches the blanked columns. Pair any new embedded-extra-column scan target with
a repository integration test that asserts a populated primary key, not just the
extra column.

**Reference:** `backend/internal/repository/card.go` — `dueCardRow` (flat,
LEFT JOIN variant) and `findDueCardsOn`; `backend/internal/repository/master_cardgroup.go`
— `gormMasterCatalogRow` (flat, correlated-COUNT variant) and `FindPublishedPage`.
