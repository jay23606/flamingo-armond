# `t.Setenv` vs `os.Setenv` in tests

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

`t.Setenv` sets an environment variable for the duration of the test
and automatically restores the original value (or unsets it if it did not exist)
when the test ends. This makes it safe for table-driven tests — each subtest gets
its own scoped mutation — without manual `os.Unsetenv` cleanup.

`os.Setenv` does **not** restore the original value. Using it in a test leaks the
mutation to every subsequent test in the same process, producing order-dependent
failures and intermittent CI flakiness.

Set `SHUTDOWN_TIMEOUT` separately in each subtest to cover the empty default and a positive duration. Manually unsetting it can erase a pre-existing value and race with parallel subtests.

**Note:** `t.Setenv` calls `t.Helper()` internally and calls `t.Fatal` if the test
(or any parent) is marked parallel with `t.Parallel()`, because env-var mutations
are not safe to run concurrently. If a test needs both parallelism and env-var
isolation, consider using a fake environment (e.g. pass a string map
through a dependency-injected lookup function) rather than the process-level env.

**Reference:** `backend/cmd/server/main_test.go` — `TestServerConfigFromEnv`
uses `t.Setenv` for every env-var case in the table.
