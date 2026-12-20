# GORM `Updates(map)` + `RowsAffected == 0` + `FindByID` for race-free single-field updates

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

`Take + Save` overwrites every column on the in-memory struct, so a concurrent
write to a different column on the same row is silently lost. In
`backend/internal/repository/role.go`, `roleRepo.Update` writes the name alone,
checks the database error and delegates the row count and readback to
`refetchAfterUpdate`. Map SQLSTATE `22P02` to `ErrRoleNotFound` only when
the ID is the sole client-controlled bind that could cause that error.

## Why this shape

1. **Map-based `Updates`** writes only named columns. Saving the entire
   earlier snapshot would revert concurrent changes to unrelated columns.

2. **Zero affected rows** is the canonical "no row matched the WHERE clause"
   signal. It is checked *after* `res.Error` so a DB-level error is never
   misclassified as a missing row. The same idiom appears in
   `cardRepo.Update` (`backend/internal/repository/card.go`) and
   `cardgroupRepo.Update` (`backend/internal/repository/cardgroup.go`).

3. **`classifyRoleNameDuplicate`** handles Postgres error 23505 (unique-constraint
   violation) identically whether the error originates from `Save` or `Updates`
   — no change to caller error-handling is required when switching idioms.

4. **`FindByID` after `Updates`** returns the row as it exists in the database
   after the write, including any trigger-refreshed columns (`updated_at`,
   computed columns). Wrapping the `FindByID` error with a distinct readback label
   keeps logs distinguishable:
   a write-succeeded-but-readback-failed failure surfaces with its own wrap
   prefix rather than looking identical to a write failure.

## Race window the pattern does NOT eliminate

The `Updates → FindByID` sequence introduces a small inner read-after-write
window: if a concurrent delete arrives between the successful `Updates` and the
`FindByID`, the latter returns `ErrRoleNotFound`. The usecase layer must
enumerate both this repo-internal window and any outer usecase-level window in
its TOCTOU comment. See `backend/internal/usecase/admin_role.go`
where `Update` maps a concurrent deletion before the write or during readback to `BAD_USER_INPUT` on the ID field instead of an internal error.

## What this replaces

The legacy `Take` + mutate-in-place + `Save` pattern has a true lost-update
race: between `Take` and `Save`, any concurrent write that touches a different
column on the same row is silently overwritten by `Save`. `Updates(map)` writes
only the named columns, so the race window is closed at the SQL level.

## Reference

- `backend/internal/repository/role.go` — `roleRepo.Update` (canonical form)
- `backend/internal/repository/card.go` — `cardRepo.Update`
- `backend/internal/repository/cardgroup.go` — `cardgroupRepo.Update`
- `backend/internal/repository/role_crud_test.go` — `TestRoleRepository_Update_Success`, `TestRoleRepository_Update_NotFound`, and `TestRoleRepository_Update_Duplicate`
- `backend/internal/usecase/admin_role.go` — TOCTOU comment enumerating both race windows
