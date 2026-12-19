# Mock snapshot at call time for "X before Y" ordering assertions

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

When a usecase mutates an aggregate in place (step X) and then calls a
repository method (step Y), a test must prove that X happened before Y — not
just that both happened. Reading the aggregate's field value through the
captured pointer **after** the usecase returns does not prove this: the pointer
reflects whatever state the aggregate ended up in, regardless of when the
mutation occurred.

## Symptom

A mock repository stores the pointer returned by `FindByID`. The test checks its `Name` field only after the usecase returns.

This assertion passes even if `Rename` were called after `repo.Update`, or
removed entirely and the name were set by a direct field assignment anywhere
in the call chain.

## Why it passes incorrectly

`lastFoundCardgroup` is a pointer alias for `existing` inside the usecase.
When the usecase calls `existing.Rename(name)`, it mutates the struct through
that pointer. Reading `lastFoundCardgroup.Name` at test time always returns the
final state of the struct — there is no record of what the field held at the
moment `repo.Update` was invoked. Go pointer aliasing means the mock and the
usecase share the same memory location; the mock has no independent snapshot.

## Fix

Inside the mock's `Update`, copy the name from the saved aggregate into
`nameAtUpdateCall` if the pointer is non-nil. Assert that the snapshot contains
the new name. A late or missing rename now fails the test. The snapshot proves
when the value changed, though a direct assignment before the call would also pass.

## Caveats

Snapshot a copy or a plain value type, not another pointer to the same struct;
reset state reliably by constructing a fresh mock instance per test case rather
than relying on zero-value fields between table-driven sub-tests.

## References

- `backend/internal/usecase/cardgroup_test.go` — `mockCardgroupRepository.nameAtUpdateCall` field
  and `TestCardgroupUsecase_Update_NameChange_Success` for the aggregate-rename ordering test.
