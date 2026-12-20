# Zero-value docstring on string newtypes

> Part of the [DDD patterns](./../../../.claude/rules/ddd-patterns.md) rules.

## Why

Go cannot seal a string newtype the way a struct type can be sealed via unexported
fields. Any caller can write `RoleName("")` or `CardText("")` and obtain the zero
value without going through `Parse*`. The zero value is always invalid — an empty
`RoleName` that bypasses `ParseRoleName` skips the length and pattern checks and
silently enters the system.

A docstring does not prevent the bypass, but it surfaces the gap:

- Code review sees the intent before approving a raw cast.
- IDE hover shows the warning before a developer writes the bypass.
- `go doc` and generated API references carry the constraint.

## What

Document the invalid empty string on each type and name its validated constructor.

- `RoleName` is a lowercase role slug. Use `ParseRoleName` in `backend/internal/domain/role_name.go`.
- For `DisplayName`, use `ParseDisplayName` in `backend/internal/domain/display_name.go`.
- For `CardText`, choose `ParseCardFront` or `ParseCardBack` in `backend/internal/domain/card_text.go` according to the side of the card.

## Relationship to future compile-time enforcement

The docstring is a documentation pattern, not a runtime safeguard. Stronger
enforcement options — a struct wrapper with an unexported field, a linter rule that
forbids raw string conversion for these types — are tracked separately (see issue
#193). Until then, the docstring is the review-time and IDE-time checkpoint.
