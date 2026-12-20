# Postgres FK violation classification (`23503`)

> Part of the [error wrapping convention](../../../.claude/rules/error-wrapping.md) rules.

A "validate parent rows exist, then insert" pattern carries a TOCTOU race: between the SELECT and the INSERT, another transaction can delete the parent row, and the INSERT then fails with a Postgres foreign-key violation. Without classification, the usecase maps the raw GORM error to `gqlerr.Internal` and the operator gets a 5xx alarm for what is actually client-supplied stale input.

Use `errors.As` to find the underlying `*pgconn.PgError`. For SQLSTATE `23503`, inspect `ConstraintName` to identify the missing parent. In `backend/internal/repository/role.go`, `classifyFKError` maps user and role constraints to `ErrUserNotFound` and `ErrRoleNotFound` respectively. Both also match `ErrNotFound`. Leave unrelated constraints unclassified.

The usecase then translates the specific sentinel to `gqlerr.BadUserInput` on the offending field. A race-deleted parent is a client-fixable input, not a server bug — keep it out of the ERROR log.
