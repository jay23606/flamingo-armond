# `errors.AsType[T error]` — generic narrowing helper (Go 1.26+)

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

## What

Go 1.26 added `errors.AsType`, which returns the matching typed error and a
boolean indicating success. Declaring a target before calling `errors.As`
still works but leaves that target visible after the branch. Bind both results
in the conditional initializer when only the matching branch needs them.
In `backend/internal/gqlerr/from_usecase.go`, `FromUsecaseError` uses this
to pass a validation error's field and message to `BadUserInput`.

This repo pins its Go toolchain well above 1.26 (see `backend/mise.toml`), so the helper is available everywhere in `backend/`.

## Why

- **Scope hygiene.** `var ve *T` declares the binding in the enclosing function scope, so `ve` lives past the `if` even when the branch did not match. `AsType[T]` introduces the binding inside the `if` initializer, so a subsequent reference outside the matching branch fails to compile.
- **Reads as a single classification.** The `errors.As` form requires the reader to glance at the declaration and the call to figure out the target type. `AsType[*T]` puts the target in the function-name position where it is read first.
- **Same matching semantics as `errors.As`.** `AsType` is a thin wrapper — it walks the same chain, including eris-wrapped values, so adoption is mechanical and behavior-preserving.

## When NOT to use

- **Pre-Go-1.26 code paths.** Any module pinned below 1.26 (none in this repo today, but worth checking when copying snippets out) must keep the `errors.As` form.
- **Multiple downstream uses of the captured value.** When the matched value is consumed across several branches in the same function, the explicit `var ve *T` declaration gives every branch a single readable name without re-running `AsType` per branch.

## Adoption

Today's call sites are `backend/internal/gqlerr/from_usecase.go` and `backend/internal/usecase/validators.go` (`liftValidationErr`). New conversion-site classifiers should default to the `AsType` form unless one of the "when not to use" conditions applies.
