# `newV7` indirection seam for rare-failure crypto helpers

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

Helpers wrapping `uuid.NewV7`, `crypto/rand.Read`, `os.UserHomeDir`, and
similar standard-library functions fail only in degraded-environment conditions
(no `crypto/rand` source, missing user-home, etc.) that cannot be triggered
from a normal test. When acceptance criteria require proving the `eris.Wrap`
prefix is present in the error chain on the failure path, an injection seam is
the only mechanism that makes the assertion possible. Without one, a future
refactor that drops the `eris.Wrap` silently degrades the chain shape with no
test regression.

## The pattern

In `backend/internal/domain/ids.go`, `NewID` calls the private `newV7`
variable, which defaults to `uuid.NewV7`. On failure it returns an empty ID
and wraps the error with the operation name.

In `backend/internal/domain/ids_test.go`, `TestNewID` saves the original
function, substitutes a stub that simulates unavailable randomness and registers
`t.Cleanup` to restore it. Assert both failure and the expected wrap prefix.

## Constraints

**No `t.Parallel()` on the swap sub-test.** The sub-test mutates a package-level
variable; running it concurrently with any other test that calls `NewID` produces
a data race.

**Keep the seam unexported.** `newV7`, `newRand`, `newHomeDir` — the lowercase
form ensures the seam never leaks as public API. An exported hook
(`SetNewV7Func(...)`) converts a test aid into a supported public surface.

**One seam per fault domain.** Do not share a single seam across helpers that
fail for independent reasons. Coupling unrelated helpers behind one var creates
surprising test interactions when the stub is active.

## Reference

`backend/internal/domain/ids.go` — `var newV7` seam and `NewID` helper;
`backend/internal/domain/ids_test.go` — swap pattern and chain-shape assertion.

The originating spec (issue #199, Item 4) required asserting `"domain: new uuid v7"`
in the error chain. The seam made the assertion mechanically sound rather than
contingent on an unreproducible environment failure.
