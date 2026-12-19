# Same-underlying-type pointer cast for VO bridging

> Part of the [DDD patterns](./../../../.claude/rules/ddd-patterns.md) rules.

## Why

A repository row struct stores nullable string columns as `*string` (so that
NULL columns round-trip as a Go nil pointer). The domain field carrying the
same value is `*<DomainStringNewtype>` — the domain side wants the type
discipline of `DisplayName`, but the wire-shape contract (NULL → nil) is the
same as for the raw pointer.

The pointer types differ, but their base types share the same underlying
string type. Go permits a direct conversion between these unnamed pointers.
In `backend/internal/repository/user.go`, `userToDomain` converts the display
name pointer directly, preserving nil without copying the string.

The alternatives are strictly worse:

- **Helper function**: introduces a function call, an
  extra symbol to find and read, and a nil-check that the cast does not need.
  Zero behavioural benefit because the conversion has no validation step.
- **Explicit nil check and dereference** adds a branch and copies the string header into a temporary value just to take its address.

The same cast applies in the other direction (`(*string)(domainPtr)`) if a
repository write path ever needs to thread the domain pointer back out
through a primitive field. Today the repository writes via a primitive-typed
`UserUpdate.DisplayName *string`, so the reverse cast does not appear.

## When the cast does NOT apply

The pointer cast is legal only when both sides have the **same underlying
type**. Two situations where it does not apply:

- **Struct VO (`Bio`)** — `Bio` is `struct { value *string }`, not a string
  newtype. There is no `(*Bio)(someStringPtr)` conversion; the bridging
  helper (`BioFromPtr`) is mandatory.
- **Underlying-type mismatch** — `type UserID uint64` cannot be cast from
  `*string` even if the on-the-wire shape is the same. The cast is a Go
  type-system operation, not a semantic equivalence.

## Reference

- `backend/internal/repository/user.go` — `userToDomain` uses the cast for `DisplayName` and falls back to `BioFromPtr` for `Bio`.
- `backend/internal/domain/display_name.go` — `type DisplayName string` (the underlying-type match that legalises the cast).
- `backend/internal/domain/bio.go` — `type Bio struct { value *string }` (the struct VO that requires the helper).
