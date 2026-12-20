# Context-neutral docstrings on shared-context value objects

> Part of the [DDD patterns](./../../../.claude/rules/ddd-patterns.md) rules.

## Why

When the same value object encodes a trinary state that is consumed from
multiple contexts, a docstring that bakes in one context's meaning misleads
readers in the other. The `Bio` VO carries the same wire shape (`nil` /
pointer-to-`""` / pointer-to-non-empty) but the meaning diverges:

| Wire shape | Patch-context meaning (`UpdateProfileInput`) | Read-context meaning (DB column) |
|---|---|---|
| `nil` pointer | "leave the stored value unchanged" | "the column is NULL" |
| pointer to `""` | "explicitly clear the stored value" | "the column stores the empty string" |
| pointer to `"x"` | "set the stored value to `\"x\"`" | "the column stores `\"x\"`" |

A reader who finds `Bio` via the read path and sees a patch-context docstring
("`nil` means no change") will interpret a `BioFromPtr(nil)` result as "this
field was not part of the patch", which is wrong — the field is `NULL` in the
database. The reverse failure is just as bad: a patch-context caller who reads
"`nil` means NULL column" will not understand why omitting `Bio` from the input
preserves the existing value.

## What

Docstrings on the VO type, the constructors, and the accessors enumerate
**both** contexts. The aggregate or the consumer-specific helper carries the
context-specific intent.

### Bio (`backend/internal/domain/bio.go`)

Describe the three values independently of caller intent. In a patch, absent, empty and populated mean leave unchanged, clear and set. On read they represent NULL, stored empty text and stored nonempty text.

The shared `Ptr` accessor in `backend/internal/domain/trinary_text.go` returns a defensive copy. Its docs list the wire shape mapping (the "what") and then
enumerate the per-context interpretation (the "why this shape"). The reader
arriving from either context sees their own meaning without having to follow
the implementation trail to the call site.

### Context-specific helpers carry context-specific docstrings

`ParseBio` is patch-context: it takes user input and may surface
`ErrBioTooLong`. Its docstring talks about the patch contract.

`BioFromPtr` is read-context: it takes a database column value and never
errors. Its docstring talks about NULL columns and defensive copying.

`ParseBio` trims input. `BioFromPtr` preserves even an empty stored string and protects the stored value from subsequent changes through the caller’s pointer.

The constructor that *receives* user input owns the validation contract; the
constructor that *receives* DB data trusts the DB and never validates. Two
constructors with one struct VO keeps the per-context concerns separated
while the VO itself stays single-source.

## The aggregate carries the context-shared posture

The `User` aggregate's field docstring touches all three contexts where `Bio`
appears (patch-context, read-context, and the in-memory aggregate state) and
explicitly disclaims the patch-context "no change" interpretation. The user row is keyed by `auth.users.id`. A nil display name and a zero-value bio both represent NULL columns. A populated bio can hold empty or nonempty text.

Reserve the “no change” interpretation for `UpdateProfileInput` so readers of `User.Bio` understand that it represents stored state.

## When this matters

This pattern applies whenever a struct VO is shared by:

- An input DTO that uses a `nil` field to signal "absent".
- A repository row that uses a `nil` column to signal "NULL".

The trinary VO docstring chapter
([`docs/backend/ddd-patterns/trinary-value-object.md`](trinary-value-object.md))
covers the underlying VO design; this chapter covers the docstring discipline
that keeps the design legible from both ends.
