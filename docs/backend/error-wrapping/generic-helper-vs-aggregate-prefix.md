# Generic helper vs aggregate-specific wrap prefix

> Part of the [error wrapping convention](../../../.claude/rules/error-wrapping.md) rules.
> Related: [Canonical layer prefix](../../../.claude/rules/error-wrapping.md#canonical-layer-prefix).

## Why

The canonical-layer-prefix rule states that the `layer:` token is the package
name. Inside `internal/domain/` most wraps originate inside a named aggregate
constructor or method, so a second segment naturally identifies the aggregate:

```
domain: swipe record: new uuid v7
domain: card: parse front
```

When a reader sees `domain: swipe record:` in a log chain they know to look in
the swipe-record aggregate code. The prefix is a grep anchor.

`domain.NewID()` is different. It is an aggregate-agnostic generic helper — any
aggregate constructor can call it. Wrapping with an aggregate prefix would claim
the error originated inside that aggregate, which is false. Every aggregate that
calls `domain.NewID()` would need a separate identical handler, or one of them
would claim ownership it does not have.

## What

When a helper is aggregate-agnostic (callable from any aggregate in the package),
use the bare package name as the wrap prefix. `NewID` in
`backend/internal/domain/ids.go` wraps UUID v7 generation failures with
`domain: new uuid v7`. The empty ID is invalid. Stop construction on failure
and propagate the error without adding a second prefix for ID generation.

For aggregate-specific validation, include the aggregate as the second segment.
A missing required card ID, for instance, belongs to the aggregate that checks it.

## Decision rule

| Helper type | Example | Wrap prefix |
|---|---|---|
| Aggregate-agnostic generic | `domain.NewID()` | `domain:` (bare package) |
| Aggregate-specific | code inside `NewSwipeRecord`, `NewCard`, etc. | `domain: <aggregate>:` |

The test: if removing the call from aggregate A and adding it to aggregate B
would require renaming the wrap prefix, it is aggregate-specific. If the prefix
would stay the same, it is generic.

## Why the distinction matters

Error chain entries are grep anchors. A future contributor seeing
`domain: swipe record: new uuid v7` in a log will search
`internal/domain/swipe_record.go`. If `domain.NewID()` were wrapped with
`domain: swipe record:`, that search would point at the wrong file — the
wrapping happens inside `ids.go`, not `swipe_record.go`.

The same grep discipline that motivates the two-segment prefix for usecase files
(`usecase: card: update front`) motivates the package-level prefix for generic
domain helpers: the prefix should name the producing site, not the consuming site.
