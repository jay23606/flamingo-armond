# Named return `(retErr error)` for deferred `tx.Rollback` — local `err` can be shadowed

> Part of the [Go library gotchas](./../../../.claude/rules/go-library-gotchas.md) rules.

## Pattern

Functions that defer `tx.Rollback()` must use a named return value `(retErr error)`, not a local variable `err`. Register the defer after the transaction begins successfully. Roll back on any returned error, including a failed commit.

## Why local `err` is fragile

A `defer` closure captures variables by reference. When the deferred function checks `err != nil`, it reads the variable from the enclosing scope at the moment the defer runs — after the result is assigned and before control returns to the caller.

The fragile pattern breaks when a `:=` inside a nested block introduces a new `err` variable that shadows the outer one.

The outer error remains nil when the nested query fails, so the defer skips rollback and leaves the transaction open until the connection is recycled.

An explicit return of the nested error assigns to the named return value (`retErr`), which the deferred closure reads correctly.

## Log rollback errors, do not swallow them

A failed rollback during a network partition leaves the database in an ambiguous state. Log the rollback error as a side channel so the operator knows both the original failure and the rollback failure. Preserve the original error as the return value.

Ignoring the rollback result silently discards this diagnostic information.
