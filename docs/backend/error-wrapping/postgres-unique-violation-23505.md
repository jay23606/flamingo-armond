# Postgres unique-violation classification (`23505`)

> Part of the [error wrapping convention](../../../.claude/rules/error-wrapping.md) rules.

The same shape applies when the DB rejects an `INSERT` or `UPDATE` for colliding with an existing row. Inspect `*pgconn.PgError` with `Code == "23505"` and read `ConstraintName`, then return a dedicated sentinel. In `backend/internal/usecase/admin_role.go`, `mapAdminRoleError` translates `ErrRoleDuplicate` into a validation failure on the name field. Without classification, the duplicate surfaces as `gqlerr.Internal` and the operator gets a 5xx alarm for a routine "name already taken" case.

**Anchor `ConstraintName` matches on the narrowest unambiguous fragment.** Matching the fragment `roles` would also match `user_roles_pkey` and route a join-table primary-key collision into `ErrRoleDuplicate`, which is wrong. The roles table emits its unique constraint on the `name` column, so `classifyRoleNameDuplicate` in `backend/internal/repository/role.go` checks for `name`. The same rule extends to any future unique sentinel: pick the column or constraint suffix that no other constraint in the schema can collide with.

**Add a negative integration test for any 23505 classification branch.** A positive test confirms that the target constraint maps to the sentinel; a negative test confirms that a *different* 23505 violation (e.g. a primary-key collision via `cards_pkey`) does **not** mis-route into the same sentinel. Without the negative test, widening the `strings.Contains` fragment in a future refactor silently routes unrelated unique violations through the wrong sentinel — the positive test stays green and the mis-classification ships undetected.

In `backend/internal/repository/card_test.go`, `TestCardRepo_Create_OtherUniqueViolationNotMisclassified` reuses a card ID with a different cardgroup and front to trigger `cards_pkey`. Require a failure, rule out `ErrCardDuplicateFront`, then unwrap the Postgres error and confirm SQLSTATE `23505`. An unrelated failure must not satisfy the test.
