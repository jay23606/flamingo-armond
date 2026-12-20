# DataLoader two-step chain: hydrate aggregate A, then key aggregate B from its field

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

`userResolver.LastViewedCardgroup` in `backend/graph/resolver/last_viewed_cardgroup.resolvers.go` batches preferences by user ID, then loads cardgroups by distinct target ID. If the loader middleware is missing, return an internal error. Skip the second lookup when either the preference or its target ID is absent. A missing target also resolves to null. At both stages, distinguish cancellation from internal failures.

Two batched queries can replace up to two lookups per user. Keeping the second lookup separate lets other resolvers reuse the same per-request cardgroup cache.

## Each loader stays scoped to its own aggregate

The `UserPreferenceLoader` returns `*domain.UserPreference`, never a hydrated `*domain.Cardgroup`. The resolver is the one place that knows both aggregates exist; the loader package stays free of cross-aggregate joins, so its batch function corresponds 1:1 with one repository method (`FindByUserIDs`). The chain composes at the resolver, not inside a "smart loader" that pre-joins — pre-joining would duplicate cardgroup hydration with the existing `CardgroupLoader` and double-fetch the same row whenever both fields appear in the same query.

## Missing-key semantics differ between layers — see the divergence note

The two loaders are **not symmetric** in how they report "no row found": the cardgroup loader returns `repository.ErrNotFound` (absence is a fetch failure for that aggregate); the user-preference loader returns `nil data` with `nil error` (absence is a legitimate "user has set no preferences yet" state). The resolver branches on both shapes — `pref == nil` short-circuits to `nil, nil`, and `errors.Is(err, repository.ErrNotFound)` on the cardgroup step also short-circuits to `nil, nil`. The full rule and the rationale live in [`docs/backend/library-gotchas/dataloader-missing-key-semantics.md`](dataloader-missing-key-semantics.md).

## Reference

`backend/graph/resolver/last_viewed_cardgroup.resolvers.go` — `userResolver.LastViewedCardgroup` is the canonical example. `backend/internal/loader/user_preference.go` carries the first-step loader; `backend/internal/loader/cardgroup.go` carries the second-step loader. Both registries are built per-request by the `loader.For(ctx)` middleware so the batch window matches the GraphQL request scope.
