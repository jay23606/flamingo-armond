# Caller-supplied sentinels in a shared error translator

> Part of the [DDD patterns](../../../.claude/rules/ddd-patterns.md) rules.

## Why

A bio and a master cardgroup description both allow an explicit clear.
Each has its own grapheme cap and error sentinel. The usecase layer needs
to report the correct field and limit when validation fails.

## What

In [validators.go](../../../backend/internal/usecase/validators.go),
`translateBioErr` and `translateDescriptionErr` supply the field name,
domain limit, sentinel and wrapping context to one helper.

`translateTrinaryTextErr` returns nil on success. It uses `errors.Is` to match
the caller’s length sentinel and reports the field and limit in a typed validation
error. It wraps unexpected errors with the caller’s context.

Only the supplied sentinel matches the validation branch. For example,
`translateBioErr` wraps `domain.ErrDescriptionTooLong` as an unexpected
error because it cannot describe a bio validation failure.

## Domain validation

[Bio and Description](trinary-value-object.md) use `bioRule` and
`descriptionRule` to validate non-nil input. The parser panics if `tooLong` is nil.
A nil `required` permits an empty value after trimming.
`ParseCardFront` and `ParseCardBack` each supply both errors through
their own rules and return the same `CardText` type.
