# RLS `INSERT-own` assertion on a PK-keyed table needs a fixture row that does not exist yet

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

A row-level-security regression test for a `FOR INSERT WITH CHECK (user_id = auth.uid())` policy looks like it asserts "user A can insert a row for themselves". That assertion silently degrades when the test fixture already inserted a row for user A and the `INSERT` statement uses `ON CONFLICT (user_id) DO NOTHING`. The conflict returns zero affected rows even when the policy permits the insert. An expected count of one then looks like a denial, while an expected count of zero can pass without proving denial.

## The fix: reserve a fresh user for INSERT-own assertions

Add a dedicated user (e.g. `userC`) to the RLS fixture that the setup steps **never** insert a preference row for. In `backend/internal/database/rls_test.go`, the fixture leaves `userC` without preferences while A and B have rows. Run `insertUserPreferencesSQL` as C and require one affected row for C's own ID. Separately require an explicit denial when C supplies A's ID.

## Why this is per-aggregate, not a universal RLS pattern

The conflict happens because `user_preferences.user_id` is a `PRIMARY KEY` (1:1 with `users`). On a multi-row-per-user table (e.g. `cards`, `swipes`, `audit_log`), the same fixture user can host both setup rows and an INSERT-own assertion row without an `ON CONFLICT` interaction — the second `INSERT` simply adds a new row. The conflict-only-hides-RLS hazard is specific to **1:1 PK-keyed sibling aggregates** (preferences, settings, per-user singletons) and any other table whose key matches the per-user fixture insertion.

Audit every RLS test that asserts an `INSERT-own` outcome on such a table: if the fixture setup already populated a row for the target user, the test is testing the conflict branch, not the policy.

## Reference

`backend/internal/database/rls_test.go` reserves `userC` for `user_preferences` INSERT-own assertions and uses `userA` / `userB` for SELECT, UPDATE, DELETE policy tests (where the pre-existing rows are required). The matching policy declarations live in `backend/internal/database/migrations/20260430080000_initial_schema.up.sql` — four policies (`user_preferences_select_own_or_admin`, `user_preferences_insert_own_or_admin`, `user_preferences_update_own_or_admin`, `user_preferences_delete_own_or_admin`). The write assertions run on the policy-probe pool, which re-grants the API write privileges inside a rolled-back transaction because migration `20260927000001_revoke_client_writes` withholds them from `authenticated`.
