# GORM rejects unconditional `Delete` — use `Where("1 = 1")` to opt out

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

GORM v2+ refuses a `Delete` call that has no `WHERE` clause as a safety net against accidental full-table deletes. It returns an `ErrMissingWhereClause` error.

For a deliberate full-table delete, supply an explicit `Where` condition that is always true and check the result for errors.

This makes the intent explicit and satisfies GORM's guard without suppressing the error check.
