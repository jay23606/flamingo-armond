# Trinary value object for optional profile fields

> Part of the [DDD patterns](./../../../.claude/rules/ddd-patterns.md) rules.

## Why

A profile update mutation may send three distinct intents for an optional field:

| Intent | Meaning |
|---|---|
| Field absent from input | Leave the stored value unchanged |
| Field present, value `""` | Explicitly clear the stored value |
| Field present, value `"x"` | Set the stored value to `"x"` |

A pointer can represent all three states, but dereferencing it with an empty default loses the distinction between omission and clearing. A separate flag can drift out of sync with the pointer.

## What

The trinary is single-sourced in one field-agnostic value object, `trinaryText`,
in `backend/internal/domain/trinary_text.go`. It carries a private `*string`. For non-nil inputs, `parseTrinaryText` calls
`rule.parse` to trim whitespace and check the grapheme cap. The usecase
layer [translates the field-specific sentinel](caller-supplied-sentinels-in-parser.md).

`Bio` and `Description` are distinct exported types that embed `trinaryText`, so
`Ptr()` and the trim + grapheme-cap + trinary rule are shared. Each field
keeps its own cap constant and too-long sentinel; the `Parse*` and `*FromPtr` entry
points stay stable. See `ParseBio` and `BioFromPtr` in `backend/internal/domain/bio.go` and `ParseDescription` in `backend/internal/domain/description.go`.

- Omitted input leaves the zero value and `Ptr` returns nil.
- Empty or whitespace-only input yields a pointer to an empty string, explicitly clearing the field.
- Other valid input yields a pointer to the trimmed text.

`Ptr()` returns a copy of the pointer's target so external mutation of the
returned pointer does not alter the value object's internal state.

## Usecase guard

Both profile update paths call `buildUserProfilePatch` in `backend/internal/usecase/user.go`. It skips `ParseBio` for an absent bio. The parser currently treats nil as no change, and the guard preserves that behavior if validation changes later.
