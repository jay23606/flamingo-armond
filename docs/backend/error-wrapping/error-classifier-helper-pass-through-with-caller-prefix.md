# Error classifier helper: pass-through sentinels and typed errors, wrap infra errors with caller-supplied prefix

> Part of the [error wrapping convention](../../../.claude/rules/error-wrapping.md) rules.
> Related: [Canonical layer prefix](../../../.claude/rules/error-wrapping.md#canonical-layer-prefix) and
> [Sentinels](../../../.claude/rules/error-wrapping.md#sentinels).

## Why

When multiple usecase methods share a common gate check, each caller needs
infrastructure errors wrapped with its own per-module prefix. If the helper hardcodes `usecase: admin gate: check admin`, every caller logs that prefix
regardless of which file or operation triggered the failure. The caller-specific
module ("admin role", "admin user") is gone; `grep -n 'usecase: admin role:'`
returns nothing for these paths, and `assertInternalChain` cannot pin a stable
per-file substring.

## Pattern: consolidated method with caller-supplied prefix

The canonical solution is a method that accepts the prefix as a parameter,
applies the sentinel pass-through logic internally, and wraps infrastructure
errors with the caller-supplied string. This eliminates the "forgot the
classifier wrap" footgun: the wrap is unconditionally applied inside `Require`,
so there is no separate step the caller can omit.

`AdminGate.Require` in `backend/internal/usecase/admin_gate.go` requires a nonempty prefix.
A missing caller or empty subject yields `ucerr.ErrUnauthenticated`. The gate passes
through cancellation, deadline expiry, unauthenticated errors and typed forbidden
errors from `IsAdmin`. It wraps all other checker errors once with the supplied prefix.
A negative result yields a forbidden error with the reason `admin only`. Success
returns the caller's subject as the user ID.

The `List` methods in `backend/internal/usecase/admin_role.go` and
`backend/internal/usecase/admin_user.go` supply `usecase: admin role: check admin`
and `usecase: admin user: check admin` respectively.

## Design principles

1. **Sentinels and typed errors always pass through.** `ucerr.ErrUnauthenticated`,
   `*ucerr.ForbiddenError`, `context.Canceled`, and `context.DeadlineExceeded`
   must reach the resolver layer unchanged so `gqlerr.FromUsecaseError` can
   classify them correctly.
2. **Caller owns the prefix.** The prefix encodes the caller's module and
   operation (`"usecase: admin role: check admin"`), not the helper's identity.
   This preserves the two-segment prefix convention and keeps `grep` and
   `assertInternalChain` usable at the per-file level.
3. **The wrap is unconditional for infrastructure errors.** Applying the wrap
   inside `Require` removes the two-step call pattern and ensures no caller can
   accidentally skip the wrap.

## Anti-pattern: helper-internal fixed-prefix wrap causes double-wrapping

If a future refactor embeds a fixed prefix inside the helper and callers wrap
again with their own prefix, both prefixes appear before the database error.

```
"usecase: admin role: check admin": "usecase: admin gate: check admin": <db error>
```

The outer message is correct; the inner one is redundant noise that pollutes the
`error_chain` log attribute and breaks `assertInternalChain` assertions that pin
on a single stable prefix. The fix is always to move the prefix into the caller
parameter rather than hardcoding it in the helper.

## Evolution

This pattern was originally implemented as a split pair: a pure pass-through
helper (`requireAdmin`) that returned infrastructure errors unwrapped, plus a
companion classifier (`wrapAdminGateError`) that callers invoked with their own
prefix string. The split worked correctly but required every caller to remember
the two-step invocation. The pattern was consolidated into `AdminGate.Require`
(issue #215), which accepts `callerPrefix` as a parameter and applies the
classification ladder internally. The underlying invariant — the prefix must
come from the caller, not be hardcoded in the helper — is unchanged; only the
call shape is simpler.
