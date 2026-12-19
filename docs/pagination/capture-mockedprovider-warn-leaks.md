# Capture `console.warn` for MockedProvider leaks, then assert in teardown

> Part of the [pagination](../../.claude/rules/pagination.md) rules. Cross-referenced by `docs/backend.md` and `frontend/CLAUDE.md`.

Counting a single mock delivery can miss duplicate requests — `MockedProvider` matches per-entry, single-use, keyed on `(query, variables)`, so a leaked second `fetchMore` does not throw. It prints `"No more mocked responses for the query"` to `console.warn` and the `useQuery` hook resolves with `undefined` `data`; tests that depend on the second-page data thus silently pass on stale or missing data. The contract is **capture-then-explicit-assert**, not auto-fail-on-warn: `installApolloMockLeakSpy` in `frontend/__tests__/utils/mock-apollo-paginated.ts` records every matching warning, and an `assertNoLeaks()` call in `afterEach` converts the captured set into a hard test failure. Restore the spy in the same `afterEach`. Without this, double-fetch regressions pass the call-count assertion silently.

## Single-mock behavioral test for the in-flight guard

The leak-spy infrastructure also lets a test assert "the production guard prevents a double-fire" without re-implementing the guard in the test. Stage exactly **one** next-page mock and trigger the IO callback twice synchronously within the same tick. Match the page size and last cursor, count deliveries in the result callback, wait for a second-page item to appear and check that the callback ran once.

If the production ref guard is missing or broken, the second intersection causes a second `fetchMore` request, no second mock matches, and `MockedProvider` warns. `assertNoLeaks()` in `afterEach` turns that warning into a hard failure. The single-call count assertion alone is the partial-tautology case described above — the leak spy is what closes the loop. See `installApolloMockLeakSpy` in `frontend/src/app/cardgroups/cardgroups-client.test.tsx` for spy setup.

## Spy stacking: install order is outer-first, teardown is LIFO

When a test file installs the leak spy AND a second spy for unrelated warnings, the second `spyOn` becomes the **outer** spy: every `console.warn` call hits it first, and only forwards to the leak spy if the outer spy's `mockImplementation` does so. Two consequences:

1. **Do not install a no-op implementation on the outer spy** — it swallows every warning before the leak spy records it, and `assertNoLeaks()` becomes a no-op while real leaks ship to production unnoticed. The `cards-new-client.test.tsx` regression that exposed this rule: a no-op implementation was added to silence persist-failure warnings in a single test, and the leak spy stopped catching unmatched mocks for every test in the file.
2. **Restore in LIFO order**: outer spy first (so `console.warn` is back to the leak spy's mock), then the leak spy (so `console.warn` is back to the real implementation). Reversing leaves the leak spy's mock installed permanently.

If a single test needs to suppress a specific `console.warn` call, prefer asserting it explicitly with `toHaveBeenCalledWith` — the assertion documents intent and the call still flows through to the leak spy. The leak spy itself is silent by default (`installApolloMockLeakSpy` swallows the formatted leak warning to keep CI output clean), so the outer spy does not need its own silencer.
