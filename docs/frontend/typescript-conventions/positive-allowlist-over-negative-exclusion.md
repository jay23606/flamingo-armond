# Positive allowlist over negative exclusion in discriminated-union narrowing

> Part of [`docs/frontend/typescript-conventions.md`](../typescript-conventions.md). See the index for related rules.

For a union discriminated by `kind`, allow only the variants that support the action. Use the fallback for null and unrecognized actions. Excluding one variant silently admits future ones.

**Why:** extension-by-default is rarely what consumer code intends. A new variant added to the union (e.g. a future `kind: "bulk-card"`) silently slips through the negative-exclusion form because `action.kind !== "cardgroup"` is true for the new variant too. The positive-allowlist form forces the addition to surface as a compile decision: either the new variant belongs in this consumer's allow list (add it) or it does not (the default branch handles it). This is the consumer-side mirror of the type-design analyzer's exhaustiveness pattern.

**How to apply:** any consumer that branches on a discriminated union's `kind` should enumerate the variants it actually wants — never the variants it does not want. The single exception is the type-system-enforced exhaustive `switch` with a `never`-defaulted guard; there, every variant is named and the compiler enforces totality. The canonical example is `handleCreate` in `frontend/src/components/nav/logo-drawer.tsx`, which switches on `createAction.kind` across `"cardgroup"`, `"card-with-group"`, and `"role"`. The default branch logs the unexpected action and returns.

Assigning the unmatched value to `_exhaustive: never` turns any future unhandled variant into a compile error, making exhaustiveness a build-time guarantee rather than a runtime convention.
