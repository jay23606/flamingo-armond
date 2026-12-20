# Typed classifier field over string-prefix matching at conversion boundaries

> Part of the [error wrapping convention](../../../.claude/rules/error-wrapping.md) rules.

## What

When a package-internal error type must be converted to a public type at a layer boundary, carry a **typed enum field** alongside the human-readable message string. Callers branch on the field; the message string is UI-facing only. Map internal kinds explicitly to public kinds so an unmapped value fails at the boundary.

In `backend/internal/textdic/service.go`, `ValidationError` carries a `SkipKind`. Its diagnostic string defaults to `UNKNOWN` for the zero value or an unexpected kind. In `backend/internal/usecase/card_import.go`, `cardImportErrorKindFromSkipKind` maps hard failures, front-only rows, back-only rows and unrecognized rows to `HARD`, `FRONT_ONLY`, `BACK_ONLY` and `UNRECOGNIZED` respectively. `DUPLICATE` belongs to the import layer.

`cardImportErrorsFromTextdic` preserves the line, message and optional snippet while converting the kind. The wire format omits empty snippets. Unknown or unmapped kinds abort conversion instead of reaching the resolver.

## Why

A classifier that matches `strings.HasPrefix(e.Message, "skipped:")` works until someone renames the prefix for a UI copy change, a localisation pass, or a grammar improvement. The rename looks harmless in the package that owns the string; it silently flips the classification in every caller that string-matched it. The bug only surfaces when a previously-skip-only sync starts deleting cards — a data-loss failure mode with no compiler signal.

A typed enum field with an explicit boundary mapping:

- Cannot be broken by renaming the message string.
- Makes every parser kind explicit at the conversion site.
- Rejects an unmapped parser kind before it reaches the resolver.
- Carries the semantic through as many wrapping layers as needed without each layer re-parsing the string.

## Where the pattern applies

Any conversion boundary where an internal type must carry a discriminated category to an outer type:

1. Package-internal `parseError` → public `textdic.ValidationError` (`backend/internal/textdic/service.go`).
2. `textdic.ValidationError` → `usecase.CardImportError` (`backend/internal/usecase/card_import.go`, `notion_sync.go`).
3. Any future parser or validator whose callers need to distinguish multiple failure modes without re-parsing the message.
