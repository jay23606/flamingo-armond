# Value object Parse pattern

> Part of the [DDD patterns](./../../../.claude/rules/ddd-patterns.md) rules.

## Why

Validation failures in a domain VO are expected business outcomes, not exceptional
conditions. A constructor that panics (or silently truncates) hides the failure
from the caller. An explicit `error` return forces the caller to handle it at the
trust boundary — the point where raw user input meets the domain model.

## What

Name the parser with the `Parse` prefix and the value object’s type name. Accept a string and return the typed value and an error.

Applied in `backend/internal/domain/` for `RoleName`, `CardText`, `DisplayName`,
and `Bio`. Each `Parse*` function:

1. Trims surrounding whitespace.
2. Validates a lower bound (non-empty after trim).
3. Validates an upper bound (byte count or grapheme cluster count, depending on
   whether the field is ASCII-restricted or multi-script).
4. Returns either the typed value or a domain-owned sentinel error.

### RoleName example (`domain/role_name.go`)

In `backend/internal/domain/role_name.go`, `ParseRoleName` trims whitespace and lowercases the input before checking for an empty name, the 50-byte limit and invalid characters.

`RoleName` is ASCII-restricted (the pattern enforces `[a-z0-9_-]`), so byte
length equals grapheme count and `len()` is correct.

### DisplayName example (`domain/display_name.go`)

In `backend/internal/domain/display_name.go`, `ParseDisplayName` trims the input, requires 1 to 50 graphemes and rejects reserved names case-insensitively.

Multi-script display names use `domain.GraphemeCount` (`clipperhouse/uax29/v2`)
because a single visible character can be multiple UTF-8 bytes. Byte-counting
would impose a different effective cap depending on the script.

## Caller responsibility

Callers at the usecase layer translate domain sentinels into wire-typed errors via a
`translate<Type>Err` helper (see
[`docs/backend/ddd-patterns/exported-bound-constants-prevent-message-drift.md`](exported-bound-constants-prevent-message-drift.md)).
The domain layer owns the cap; the usecase layer owns the user-facing message.
