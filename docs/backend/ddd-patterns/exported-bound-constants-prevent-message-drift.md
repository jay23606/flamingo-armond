# Exported bound constants prevent message drift

> Part of the [DDD patterns](./../../../.claude/rules/ddd-patterns.md) rules.

## Why

If the validation cap is an unexported constant inside the domain package and the
usecase error message hardcodes the literal (`"50 characters"`), the cap and the
message can drift independently:

- Changing `roleNameMax` from 50 to 100 inside `domain` still compiles.
- The usecase message still says "50 characters" until someone remembers to
  update it — and they usually do not.

The mismatch is invisible in tests unless the test pins the exact message string.

## What

Export the domain limits even when only the domain enforces them. Under
`backend/internal/domain/`, see `RoleNameMax` in `role_name.go`,
`DisplayNameMax` in `display_name.go` and `BioMax` in `bio.go`.

In `backend/internal/usecase/validators.go`, `translateRoleNameErr`,
`translateDisplayNameErr` and `translateBioErr` use those limits to report
the maximum length against the corresponding input field.

The cap lives in one place (`domain/*.go`); the message is derived from it at the
`translate*Err` call site. Updating the cap automatically propagates to the
user-facing message.

## Rule of thumb

Export any bound that appears in a user-facing validation message. If it is
used only in unexported sentinel formatting inside the domain package, it could stay
unexported — but the sentinel's presence on the wire (via `translate*Err`) makes the
cap effectively public, and exporting the symbol makes that fact explicit.
