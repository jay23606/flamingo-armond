# XOR-invariant outcome structs for mutually-exclusive results

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

When a function has multiple mutually-exclusive successful outcomes — for example, "created
a record" versus "found an existing duplicate and returned its identity" — Go offers three
encoding options.

## Option 1: struct with `*X` and `*Y` exclusive pointers + documented XOR invariant

The simplest approach. Document the invariant in the struct comment, and add a runtime guard
at the consumer. In `backend/internal/usecase/card.go`, `CreateCardOutcome` carries exactly one of the created card and the duplicate details for a front already taken in that cardgroup.

In `backend/graph/resolver/card.resolvers.go`, `CreateCard` converts usecase failures with `gqlerr.FromUsecaseError`, then checks for a duplicate before looking for the card. If both fields are nil, `newNoVariantSetError` reports an internal error instead of silently violating the non-null schema contract.

The "both non-nil" case is implicitly handled: `outcome.Duplicate != nil` wins and the
resolver returns the error variant, while the card is silently unused. For tighter
observability, add an explicit guard before the `Duplicate` check if both variants being
set signals a producer bug.

**Pros**: zero boilerplate, easy to read, Go-idiomatic for small structs.
**Cons**: the type does not enforce the invariant at compile time. A future producer that
sets both fields or neither will compile cleanly. The runtime guard at the resolver detects
the missing-variant case in tests and production, but only at the consumer, not at the producer.

## Option 2: sealed interface (sum type)

Give each variant a distinct concrete type implementing a shared private marker method.

Every consumer must type-switch. A panic in the default branch catches unhandled variants at runtime.

**Pros**: compile-time enforcement that exactly one variant is returned (the producer
returns a concrete type, not a struct with pointer fields).
**Cons**: boilerplate for every consumer. In Go, sealed interfaces require a package-private
marker method, which leaks implementation detail.

**Migrate to this option when**: there are multiple producers, or the variant logic is
complex enough that the type system's enforcement is worth the boilerplate cost.

## Option 3: multiple return values

Return the card, duplicate information and error separately.

Clear at the call site, but the result cannot be stored in a variable and passed around
without introducing an intermediate struct — which is option 1.

## Why this project uses option 1 for `CreateCardOutcome`

The current producer/consumer count is 1+1 (`CardUsecase.Create` + `mutationResolver.CreateCard`).
The runtime guard at the resolver converts a missing variant into an INTERNAL error
that surfaces in tests and structured logs, making drift loud without the boilerplate cost
of a sealed interface. If a second producer or consumer is added, migrate to option 2.

## Testability of the nil-variant guard depends on the resolver field shape

Whether the nil-variant `newNoVariantSetError` guard can be exercised by a unit test depends
on whether the resolver's usecase dependency is an interface or a concrete struct pointer.
A concrete-struct field cannot be mocked at the resolver-package boundary; the symmetric
unit test for the guard is structurally impossible and the guard remains correct but
unverifiable in isolation. See
[`resolver-usecase-interface-vs-concrete-testability.md`](resolver-usecase-interface-vs-concrete-testability.md)
for the testing implications. In `backend/graph/resolver/resolver.go`, both `Resolver.CardgroupUC` and `Resolver.LastViewedCardgroupUC` now hold interfaces.
