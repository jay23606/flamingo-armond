# Resolver-injected usecase: interface field unlocks unit tests for outcome-union guards

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.
> Closely related to [`docs/backend/error-wrapping/outcome-union-enforcement.md`](../error-wrapping/outcome-union-enforcement.md)
> and [`docs/backend/library-gotchas/xor-invariant-outcome-struct.md`](xor-invariant-outcome-struct.md).

## Why

The [XOR-invariant outcome struct](xor-invariant-outcome-struct.md) pattern leaves
the resolver with a defensive guard: when every variant pointer in the returned
`<Op>Outcome` is `nil` and the `error` slot is also `nil`, the resolver MUST
convert the impossible state to `gqlerr.Internal`. The guard is structural —
it documents the producer/consumer contract — and the only reliable way to
prove it stays wired up correctly across refactors is a unit test that drives
the usecase to return a zero-value outcome.

The field type in `backend/graph/resolver/resolver.go` determines whether
a test can substitute the producer and force this state.

## What

`Resolver.CardgroupUC` and `Resolver.LastViewedCardgroupUC` now both accept
interfaces. In `backend/graph/resolver/last_viewed_cardgroup_resolver_test.go`,
`TestSetLastViewedCardgroup_NilVariant_ReturnsInternal` configures
`mockLastViewedCardgroupUsecase` to return an empty outcome with no error.
The test drives the mutation and checks that the GraphQL error code is `INTERNAL`.

With the former concrete cardgroup dependency, tests could stub the repository
and exercise success and validation, but the real usecase always populated the
success variant on a nil-error success path. Even a Postgres integration test
could not force the empty outcome. Keep the guard so a future producer bug
cannot silently return a missing result without an error.

## How to apply

When promoting a mutation to an outcome union, choose the resolver field shape
deliberately:

- **Interface field** (preferred for new code): declare the usecase as an
  exported interface (`LastViewedCardgroupUsecase` is the precedent) and have
  the concrete implementation satisfy it. Resolver-package tests can mock the
  interface, exercise the nil-variant guard, and pin the structural invariant.

- **Concrete struct pointer** (legacy shape): the nil-variant guard is still
  required — see [`xor-invariant-outcome-struct.md`](xor-invariant-outcome-struct.md)
  for why — but accept that the unit-test coverage of the guard is structural
  only. Explain the gap at the test site. Exercise the nearest reachable
  infrastructure failure and name the test for that failure. For example,
  `TestResolver_HandleSwipe_InfrastructureError_ReturnsInternal` in
  `backend/graph/resolver/swipe_resolver_test.go` uses a real usecase with
  a missing transaction runner to test the `INTERNAL` mapping. This checks
  error conversion only. The swipe field now also accepts an interface.

Migrating an existing concrete-struct field to an interface is a separate
refactor: extract the usecase's exported method set into an interface
declaration in the same package, change the resolver field type, and update
every production call site that constructs a Resolver. Out of scope for an
outcome-union promotion PR — the 800-line ceiling in
[`.claude/rules/pr-sizing.md`](../../../.claude/rules/pr-sizing.md) excludes
unrelated shape changes.
For the step-by-step mechanics of that promotion — the interface + unexported struct template,
type assertions for private access in same-package tests, `WithTx` constructor refactoring,
and the pointer-to-interface anti-pattern — see
[`usecase-interface-promotion-pattern.md`](usecase-interface-promotion-pattern.md).

## References

- `backend/internal/usecase/cardgroup.go` defines the `CardgroupUsecase` interface.
- `backend/graph/resolver/cardgroup_resolvers_test.go` exercises the guard in
  `TestResolver_UpdateCardgroup_NilVariant_ReturnsInternal`.
