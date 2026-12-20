# Log output assertions: always read the buffer or the assertion is dead code

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

Tests of functions that call `slog.Default()` (or accept a `*slog.Logger`)
commonly redirect log output to a `bytes.Buffer` to avoid polluting test output
and to assert on what was logged. A buffer that is wired up but never read gives
false confidence: the test passes whether the function logs the expected line or
nothing at all.

For invalid shutdown configuration, check the captured output for the `invalid SHUTDOWN_TIMEOUT` warning. Include the captured text in the failure report.

The symmetric assertion also matters: when a test expects **no** log output,
assert `buf.Len() == 0`. A missing negative assertion allows future log
additions to silently appear in test output without failing CI.

**Reference:** `backend/cmd/server/main_test.go` — `TestServerConfigFromEnv`
checks both directions: `strings.Contains(buf.String(), tc.wantLog)` for the
warning cases and `buf.Len() > 0` for the silent cases.

**Sister rule:** [`t.Parallel()` + `slog.SetDefault()` mutation is a data race](tparallel-slog-setdefault-race.md)
