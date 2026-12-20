# Consolidate env-var reads into a typed config struct

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

Scattered `os.Getenv()` calls inline in `run()` make it hard to see which
environment variables the server reads, hard to test each parsing branch in
isolation, and easy to introduce duplicate fallback logic. Consolidate all
environment parsing in a factory that returns a typed configuration struct.

In `backend/cmd/server/main.go`, `serverConfigFromEnv` uses the 25-second
`defaultShutdownTimeout` when `SHUTDOWN_TIMEOUT` is empty. It accepts
positive durations parsed by `time.ParseDuration`. Invalid or non-positive
values trigger a warning with the supplied value and fallback duration.
Include the parse error when parsing fails.

**Benefits of this pattern:**

- **Visibility.** All configuration surface area is visible at a glance by
  reading one struct definition.
- **Testability.** Each parsing branch is a simple table-driven test that calls
  `serverConfigFromEnv` with a `t.Setenv`-controlled env var and asserts on the
  returned struct. No full server required.
- **Consistent fallback.** The fallback value and its warning message live in
  one place; inline `os.Getenv()` calls scatter both across `run()`.

**When to apply:** anytime `run()` has two or more env-var reads that participate
in the same logical configuration domain (e.g. timeouts, feature flags, external
endpoints). A single required-or-fatal env var (`PING_TOKEN`) that triggers a
hard error does not need its own struct field — keep that inline.

**Reference:** `backend/cmd/server/main.go` `serverConfig` + `serverConfigFromEnv`;
tested by `TestServerConfigFromEnv` in `backend/cmd/server/main_test.go`.

**Sister rules:**
- [Testable startup helpers — anti-pattern of inline test copies and the extract-helper fix](testable-startup-helpers.md)
- [`t.Setenv` vs `os.Setenv` in tests](tsetenv-vs-os-setenv.md)
