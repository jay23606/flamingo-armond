# Derive a banner/subset union from the outcome union with `Exclude` — don't re-declare it

> Part of [`docs/frontend/typescript-conventions.md`](../typescript-conventions.md). See the index for related rules.

A component that renders a banner for the *failure* subset of a hook outcome needs a type covering "every outcome except success". The tempting move is to hand-write a second union; the correct move is to derive it from the outcome union with `Exclude`, so the two stay linked at the type level.

Excluding success keeps every new failure in the banner type automatically. An exhaustive copy function then fails to compile until it handles the new case.

**Why:** a re-declared union has no type-level link to the outcome it shadows. When the outcome gains a variant, the compiler flags the consuming `switch` (because its return type is `string`, exhaustiveness is enforced there) but says nothing about the orphaned banner type — so a reader sees the banner type as "complete" when it is one variant short. A divergent discriminant key (`type` vs the codebase-wide `status`) compounds the drift: every assignment must rename fields by hand, and the inconsistency invites a wrong-key narrowing bug.

**How to apply:** when a component needs a subset of a hook/mutation outcome union (typically "all the displayable failures"), use `Exclude` to remove the success variant. Keep the discriminant key identical to the source union — every outcome union in this codebase discriminates on `status` (`ImportMasterOutcome`, `CreateCardgroupOutcome`, the `MasterMutation*Outcome` family), so a new one must too. The consumer then narrows on `status` and assigns the outcome object directly instead of mapping field-by-field. See `MergeFromCatalogOutcome` in `frontend/src/app/cardgroups/[id]/use-merge-from-catalog.ts` for the source union. Related: [Discriminated union over flat DTO](discriminated-union-over-flat-dto.md) (why the outcome is a union at all) and [Capture `__typename` to a local before narrowing](capture-typename-before-narrowing.md).
