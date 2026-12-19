# go-arch-lint deepScan attributes concrete-type value-flow to the producing component

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

With `deepScan` enabled (the v3 default, made explicit in
`backend/.go-arch-lint.yml`), go-arch-lint does more than read the import graph
at a wiring site: it tracks the **concrete type of a value** flowing into a
constructor and attributes a dependency edge to the component that *produces*
that value — even when every individual import is legal.

Passing the result of `cefr.NewWordList` directly to `service.NewCEFRClassifier` or through a concrete local creates a forbidden dependency. The CEFR component may depend only on the domain.

```text
Dependency cefr --> domain_service not allowed
```

The fix is to **widen the value to the consumer-defined port interface at the
wiring site**, so the inferred edge becomes the allowed
`domain_service --> domain` instead of `cefr --> domain_service`. Use a local typed as `domain.CEFRWordList`.

## Why it matters

This is invisible at the import-graph level: `cmd/server` legally imports both
`cefr` and `domain/service`, and each constructor's imports are individually
allowed. Only deepScan's value-flow analysis surfaces the forbidden edge. The
fix is a one-line interface-typed local at the composition root — **not** an
archfile change. Reaching for a `mayDependOn` widening would instead punch a
permanent hole in the layer model to paper over a fixable wiring detail.

The `auth` wiring also shows why a consumer-defined port may need to be
exported. `RoleChecker` is named by `cmd/server` so a concrete
`repository.UserRoleRepository` value can be widened before entering the auth
constructor, avoiding an exception allowing auth to depend on the repository.

This refines the blanket "import statement only" framing in
[`go-arch-lint-violation-output-and-scope.md`](go-arch-lint-violation-output-and-scope.md):
with `deepScan` enabled, a *value-flow* edge can appear where no import-level
violation exists.

See `cefrWords` and its wiring comment in `backend/cmd/server/main.go` and the `deepScan` setting in `backend/.go-arch-lint.yml`.
