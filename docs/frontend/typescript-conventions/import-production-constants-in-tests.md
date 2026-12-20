# Import production constants in tests — never hardcode magic numbers for boundary conditions

> Part of [`docs/frontend/typescript-conventions.md`](../typescript-conventions.md). See the index for related rules.

When a test exercises a boundary condition defined by a production constant — a page-size limit, a prefetch threshold, a maximum retry count — import the constant from the production source and use it directly. Hardcoding a literal that mirrors the constant's current value creates silent drift: if the production constant changes, the test continues to pass at the old boundary and misses the regressions at the new one.

Build the queue at `PREFETCH_THRESHOLD` from `frontend/src/app/learn/[cardgroupId]/use-learn-queue.ts` and set the mock query limit from `LEARN_PAGE_LIMIT` in `frontend/src/app/learn/queries.ts`.

**Why this matters beyond correctness:** a test that uses a magic number encodes both the current value and the intent that "this value is the threshold" in the same literal. If the threshold moves from 5 to 8, the test silently covers the wrong range. With the import, any change to the constant is automatically reflected in every test that uses it; if the new boundary requires a different fixture size (e.g. a queue one card above `PREFETCH_THRESHOLD` for the "above threshold" case), the test fails at the right site with a clear signal.

**Exporting constants from production modules:** a constant used in tests must be exported from the production module. If the constant was previously unexported, add the `export` keyword rather than duplicating the value in the test file. The test's import is a compile-time link — a future rename or removal of the constant becomes a compile error rather than silent mismatch.

**Prefer named arithmetic expressions over magic offsets:** express values above or below the threshold as offsets from the production constant. Use the constant itself at the boundary.

**Scope:** this rule applies to any numeric or string constant that defines a boundary the test is intended to exercise — page sizes, limits, timeouts, retry counts, thresholds. It does not apply to incidental fixture values (e.g. the exact text content of a card's front, a specific date string) that are not meaningful boundaries. Reference: `frontend/src/app/learn/[cardgroupId]/learn-client.test.tsx` importing `LEARN_PAGE_LIMIT` and `PREFETCH_THRESHOLD` to verify the background prefetch boundary condition.
