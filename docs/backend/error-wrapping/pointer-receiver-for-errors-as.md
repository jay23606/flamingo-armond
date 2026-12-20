# Pointer-receiver discipline for typed errors used with `errors.As`

> Part of the [error wrapping convention](../../../.claude/rules/error-wrapping.md) rules.

## What

A typed error returned from a usecase or repository **must** define `Error() string` on a pointer receiver and be constructed via `&T{...}`. Callers that recover the value via `errors.As(err, &target)` must declare `target` as a pointer-to-struct (`var t *T`). Mixing value-receiver definitions with pointer-receiver `errors.As` targets — or vice versa — silently falls through to the default branch. Return a pointer and match that pointer type through `errors.As` or, on Go 1.26+, `errors.AsType`.

## Why

`errors.As(err, target)` matches **assignability**, not type identity. A `T` (value) and a `*T` (pointer) are distinct types: `errors.As` against a `**T` target only walks the chain looking for a `*T` link, and a `T{}` value in the chain is invisible to it. The reverse is also true.

The failure mode is silent and transport-shaped: the conversion site (e.g. `gqlerr.FromUsecaseError`) falls through to the default branch (`Internal`) and a validation error becomes `INTERNAL` on the wire — no compile error, no panic, no log entry that screams "this was a typed error that I missed." The first signal is a frontend bug report.

The pointer convention is the easier half of the contract to enforce because:

- It interacts well with eris: `eris.Wrap(&T{...}, "...")` preserves the `*T` link so `errors.As` continues to match through the chain. A `T{}` value link survives `eris.Wrap` but loses identity through any layer that takes an interface and re-issues a wrapped value.
- It matches the convention used by `*pgconn.PgError`, `*gqlerror.Error`, `*url.Error`, and most other stdlib / third-party typed errors.

## How to apply

Document the pointer-allocation requirement **on the type definition**, not only at the conversion site. Explain that the pointer must remain recoverable through `eris.Wrap`.

Cross-reference: the conversion-site rules in [`from-usecase-error-conversion-site.md`](from-usecase-error-conversion-site.md) assume every typed usecase error already follows this discipline.

## Test the invariant explicitly

The pointer-receiver discipline is silent when broken, so a unit test on the conversion site is the only mechanism that catches a regression. The `from_usecase_test.go` table includes both bare and `eris.Wrap`-wrapped inputs for every typed error precisely so a value-receiver mistake cannot pass review. Both forms must produce the same classification.

When introducing a new typed error, add the pair of cases as part of the same change.

## Constructor pairing: compile-time + runtime invariant

A typed error whose `Error()` is on a pointer receiver provides two distinct protections that must not be conflated.

**Compile-time.** Because `Error()` is defined on `*T`, the bare value form `T{...}` does **not** satisfy the `error` interface. The Go compiler rejects any site that tries to return or assign a `T{}` as an `error` — there is no silent runtime fallthrough; the failure is a build error.

**Runtime panic (constructor invariant).** A constructor such as `NewValidationError` centralises enforcement of semantic invariants the type-system cannot express. For example, an empty `field` string on a `ValidationError` produces `extensions.field == ""` on the wire, which the frontend cannot render into a field-scoped message. The constructor panics rather than allowing that state to be constructed. See `NewValidationError` in `backend/internal/usecase/ucerr/errors.go`.

`NewForbiddenError` uses a pointer return for the same compile-time guarantee but carries no panic — an empty `message` is a degraded but renderable wire state, so the invariant is recoverable.

**When to add a constructor.** Always pair a pointer-receiver typed error with a constructor when the type has one or more fields whose zero value is semantically invalid at the wire level. The constructor is the only enforcement point short of a linter; the compile-time guarantee alone does not prevent callers from passing an empty string.
