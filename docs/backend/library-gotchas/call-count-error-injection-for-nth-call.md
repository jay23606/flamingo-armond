# Call-count error injection on a fake to cover the Nth call of a twice-called repo method

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

When a usecase calls the **same repository method more than once in one operation**, a
fake that injects an error through a single error field can only exercise the *first*
call — the later call's error branch stays untested, and a missing guard there is a
silent gap.

The canonical case is an operation that gates ownership and then re-reads the same
aggregate: `MergeMasterIntoCardgroup` calls `u.userCG.FindByID` twice — once inside the
pre-tx `authorizeCardgroupOrBadInput` gate, and again after the transaction commits to
build the success payload. A fake with a plain `findByIDErr error` field fails the
*ownership gate* (call 1) and never reaches the post-tx read (call 2), so the post-tx
`isContextDone` guard and the `eris.Wrap(..., "...: find destination")` branch are
unreachable by the test — exactly the branch a reviewer flagged as unguarded.

**Fix:** give the fake a 1-based call counter and an "error on call N" field. The zero
value (`0`) never injects, so every existing test that constructs the fake without the
field is unaffected.

In `backend/internal/usecase/master_deck_test.go`, `fakeUserCG.FindByID` increments the count before comparing it with `findByIDErrOnCall`. Other calls look up the fixture or return `repository.ErrNotFound`. Seed the destination and select call 2 so ownership succeeds before the post-commit read returns cancellation or a database error.

Two follow-on assertions differ by error kind, because the boundary's handling differs:

- **Context cancel on the post-tx read** is returned **bare**. Check pointer identity against `context.Canceled` as well as `assertCancelled`. Inside the transaction closure, cancellation is already wrapped before the outer guard runs, so only the `errors.Is` check in `assertCancelled` holds.
- **An infra error on the post-tx read** is wrapped. Use `assertInternalChain` to check for `usecase: master deck: merge master into cardgroup: find destination`.

Related: [`test-stub-fatal-on-exhausted-fixture.md`](test-stub-fatal-on-exhausted-fixture.md)
(queue-style stubs that pop per call — a different multi-call shape) and
[`pin-unwrapped-context-error-with-identity-check.md`](../error-wrapping/pin-unwrapped-context-error-with-identity-check.md)
(why the bare-vs-wrapped context distinction is asserted with pointer identity).
