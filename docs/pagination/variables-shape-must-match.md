# Variables shape MUST match between SSR seed and client cache reads

> Part of the [pagination](../../.claude/rules/pagination.md) rules. Cross-referenced by `docs/backend.md` and `frontend/CLAUDE.md`.

Apollo's cache key is built from canonical-stringified variables. Hard-coding `first: 20` in `page.tsx` while the client uses a `PAGE_SIZE` constant is coincidence-only; bumping the constant breaks the seed-then-update pipeline silently. Lift shared connection variables to one module (e.g. `cards/queries.ts` exports `CARDS_PAGE_SIZE`) that both SSR and client import.

**Export the full default-variables object, not just the page-size scalar.** A shared page size still lets the RSC seed, client query and mutation callback disagree about whether to omit `search` or send an explicit null. Those shapes split the cache. In `frontend/src/features/cardgroups/documents.ts`, `CARDGROUPS_DEFAULT_VARS` pairs `CARDGROUPS_PAGE_SIZE` with a null search and uses the generated query variables type. Reuse the object or derive filtered variables from it.

Three call sites consume it: `page.tsx` `gqlFetch(..., { variables: CARDGROUPS_DEFAULT_VARS })`, the client `useQuery({ variables: searchQuery === null ? CARDGROUPS_DEFAULT_VARS : { ...CARDGROUPS_DEFAULT_VARS, search: searchQuery } })`, and the create-mutation `update` callback `cache.readQuery({ ..., variables: CARDGROUPS_DEFAULT_VARS })`. The TypeScript type assertion makes any future variable added to the query schema (`orderBy`, etc.) a compile-time prompt to decide whether the new variable belongs in the default — silent additions that drift one call site away from the others surface as type errors. Reference: `frontend/src/features/cardgroups/documents.ts` (`CARDGROUPS_DEFAULT_VARS`).
