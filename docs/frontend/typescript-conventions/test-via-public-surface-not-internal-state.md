# Test hooks via their public surface, not their internal state

> Part of [`docs/frontend/typescript-conventions.md`](../typescript-conventions.md). See the index for related rules.

A hook test that asserts "calling `setState` produces the expected `state` value" tests React, not the hook. The hook under test is its **public contract**: which inputs drive it, which outputs it exposes, and which externally-observable transitions those inputs trigger. Internal state setters are an implementation detail; exposing them through the public API is only justified when they represent a user-facing action, not a testing convenience.

## Wrong: pin the setter itself

Manually setting a pagination error and reading it back checks only that the state changed.

This test passes as long as React's `useState` works. It does not verify the hook's invariant — "`fetchMoreError != null` halts the IO loop" — and it would pass even if the IO loop were broken or missing entirely.

## Right: drive the hook through its real input path

Use `MockedProvider` to load the first page successfully and reject the next request. Trigger pagination through the observer, wait for the error to appear, then trigger the observer again. Verify the request count stays unchanged while the error is present. See `useConnectionPagination` in `frontend/src/lib/pagination/use-connection-pagination.ts`.

See [`docs/pagination/two-mocked-responses-for-retry-test.md`](../../pagination/two-mocked-responses-for-retry-test.md) for the two-mock pattern that covers the Retry-after-error path in the same suite.

## Why

Exposing `setFetchMoreError` through the hook's return value creates an API surface that callers can misuse: any consumer can clear or override the error state without going through the intended `retryFetchMore` action. The setter test reinforces that misuse by building a test harness around the low-level primitive instead of the invariant it is meant to enforce.

The asymmetry to watch for: if removing a test causes no invariant to go uncovered, the test was exercising an implementation detail, not the hook's contract. Apply the "would this test catch a bug in the hook's stated purpose?" filter before writing. A test that fails when the IO loop keeps firing despite a non-null error is load-bearing; a test that fails when React's `useState` is broken is not.

**How to apply:** write the test against the hook's stated purpose — the documented invariant in the JSDoc or the hook's README section. If the invariant cannot be triggered without exposing an internal setter, that is a signal to add a purpose-built action to the public API (e.g. `retryFetchMore` instead of `setFetchMoreError`) so the test can drive the hook naturally. See [`docs/pagination/two-mocked-responses-for-retry-test.md`](../../pagination/two-mocked-responses-for-retry-test.md) for the concrete Apollo-mock pattern.
