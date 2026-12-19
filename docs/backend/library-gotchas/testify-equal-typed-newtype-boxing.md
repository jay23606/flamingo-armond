# testify `require.Equal` silently fails on typed string newtypes

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

## The trap

When a struct field is a typed string newtype — `domain.UserID`, `domain.CardgroupID`,
`domain.CardText`, `domain.CardgroupName` — comparing it against a plain `string`
with `require.Equal` (or `assert.Equal`) **compiles without error but fails at
runtime**. testify boxes both arguments to `interface{}` and calls `ObjectsAreEqual`,
which compares dynamic types first. A typed ID and a plain string have different dynamic types, so
the assertion reports a mismatch even though the underlying character sequence
is identical.

`go build` and `go vet` do NOT catch this. Both arguments satisfy `interface{}`, so
the call is type-correct. Only running the tests surfaces the failure.

## Two flavors — and why a literal-only grep misses the second

**Flavor 1 — string literal on the expected side.** A quoted expectation is easy to grep. Boxing gives the literal type `string`.

**Flavor 2 — string variable on the expected side.** A captured fixture string causes the same mismatch.

A literal-grep misses Flavor 2 entirely. It only surfaces when the test suite is run.
This is the form that bit `backend/internal/repository/cardgroup_test.go` during
the issue #438 newtype migration: `ownerID` was a captured `string` variable from
the test fixture, and the assertion silently failed after `Cardgroup.OwnerID` was
changed from `string` to `domain.UserID`.

## The fixes

**Option A — wrap the expected side in the newtype.** Domain tests can use `UserID` or `CardgroupID` without a package qualifier.

**Option B — cast the actual side to string.** Use this when the fixture already holds a string and the domain import would serve only to convert it.

**Map keys and slice elements** need the same treatment. Convert entity IDs to strings at every insertion and lookup in a string-keyed map.

`reflect.DeepEqual` and any other `interface{}`-boxing equality function exhibit
the same type-mismatch behaviour.

## The harness: run tests, not just build/vet

After introducing a string newtype and migrating struct fields to it, running
`go build ./...` and `go vet ./...` is insufficient. Both complete successfully
because the call is type-correct at the Go level. The required gate is:

```bash
go test -v -race -covermode=atomic ./...
```

The test runner surfaces every `Not equal` assertion failure that build/vet
silently accepted. Make this the final step of any newtype migration — not an
optional check after the diff looks clean.

## Grep both arg orders, then run the suite

Search for literal expectations and run the suite for variable mismatches across each
`_test.go` file touched by the migration:

```bash
# Flavor 1: string literal in the expected (first) position
grep -rn 'require\.Equal(t, "' backend/ --include='*_test.go'

# Flavor 2: typed field compared against a string variable — no grep can
# distinguish this from a correctly typed comparison; only the test suite can.
go test -v -race ./...
```

A literal grep finding zero hits does not mean the codebase is clean. The suite
run is required.

## Worked example — issue #438

During the DDD ID-typing cleanup that changed `Cardgroup.OwnerID` from `string`
to `domain.UserID` and `Cardgroup.ID` from `string` to `domain.CardgroupID`,
three test files required assertion fixes:

- `TestNewCard` in `backend/internal/domain/card_test.go` uses a typed cardgroup ID as the expectation.
- `TestCardgroup_Rename` in `backend/internal/domain/cardgroup_test.go` checks the group and owner IDs with their respective types.
- Repository tests converted the actual owner ID to match a fixture string. See `TestCardgroupRepository_CreateTx` in `backend/internal/repository/cardgroup_createtx_test.go`. Cursor checks that already converted sorted IDs to `domain.CardgroupID` needed no change.

The domain-package tests were caught by the test suite immediately; the
repository-test Flavor 2 failures only appeared after the integration test suite
ran against a real database. Neither `go build` nor `go vet` flagged any of them.
