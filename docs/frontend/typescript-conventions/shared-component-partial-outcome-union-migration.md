# Shared form components migrating to outcome unions: additive `validationError` prop, keep legacy `error`

> Part of [`docs/frontend/typescript-conventions.md`](../typescript-conventions.md). See the index for related rules.
> Cross-references [`docs/backend/error-wrapping/outcome-union-enforcement.md`](../../backend/error-wrapping/outcome-union-enforcement.md)
> (the backend-side migration sequence) and
> [`docs/backend/error-wrapping/result-union-errors-as-data.md`](../../backend/error-wrapping/result-union-errors-as-data.md).

## Why

A single form component is often shared between a "create" caller and an
"edit" caller, while outcome-union promotion happens **one mutation at a
time** from the schema-lint allowlist (see
[`outcome-union-enforcement.md`](../../backend/error-wrapping/outcome-union-enforcement.md)).
The two callers diverge during the migration window: the promoted caller
receives a typed `InputValidationError` variant via `__typename` narrowing
and has no need for the Apollo `error` parsing path, while the unpromoted
caller still consumes `BAD_USER_INPUT` via `useMutation`'s `error` and
`getBackendFieldErrors`. The form component cannot pick one path without
breaking the other.

The temptation is to:

1. Migrate the form to consume only the new `validationError` shape (breaks
   the unpromoted caller — its server-side validation messages disappear).
2. Wait until every caller is promoted before changing the form
   (couples N mutation promotions into one PR; busts the 800-line ceiling in
   [`.claude/rules/pr-sizing.md`](../../../.claude/rules/pr-sizing.md)).
3. Branch on `mode` inside the form (couples the form to the caller's
   migration status, which is the wrong axis — the migration is per-mutation,
   not per-mode).

The right shape is **additive**: introduce a new `validationError` prop for
the promoted caller, keep the legacy `error` prop for the unpromoted caller,
and have the form prefer `validationError` for the matching field. The two
props are semantically distinct, so the form's render logic can resolve them
deterministically without consulting any external state.

## What

During the migration, `CardgroupForm` accepted both props. A matching
`validationError` took precedence over the parsed `BAD_USER_INPUT` message.
The rename form kept passing only the Apollo `error` from `updateCardgroup`.
Step 5 of [How to apply](#how-to-apply) describes how that window closed.

The create caller narrowed the result by `__typename` and saved the field
and message from `InputValidationError` in local state. Keep success and
`CardgroupLimitReachedError` separate from field validation. The limit
branch carries the cap and current count. Unknown variants use the generic
error path. See `CreateCardgroupResult` in `schema/cardgroup.graphql`.

## How to apply

When a mutation is promoted to an outcome union but its consuming form is
shared with one or more unpromoted callers:

1. Add an optional, nullable `validationError` prop with a field name and
   message so existing callers continue to compile.
2. Prefer the typed message when the field names match. Otherwise use the
   entry for that field from `getBackendFieldErrors`. The migration is
   per-mutation, so keep the decision independent of `mode`.
3. The promoted caller passes `validationError` from `__typename` narrowing
   (see [`capture-typename-before-narrowing.md`](capture-typename-before-narrowing.md))
   and does not pass `error`.
4. The unpromoted caller keeps passing `error` and does not pass
   `validationError`.
5. When the last unpromoted caller is promoted (the allowlist entry for its
   mutation is deleted per the promotion checklist in
   [`outcome-union-enforcement.md`](../../backend/error-wrapping/outcome-union-enforcement.md)),
   remove the legacy `error` prop and its `getBackendFieldErrors` parsing.
   At that point the form has a single error pathway and the migration window
   closes.

`CardgroupForm` has completed step 5: `createCardgroup` and `updateCardgroup`
both return outcome unions (`CreateCardgroupResult` / `UpdateCardgroupResult`
in `schema/cardgroup.graphql`) and neither is in
`backend/cmd/schema-lint/allowlist.txt`, so the form takes only
`validationError` and displays its message only for a matching `name` field.

## Testing both paths

The shared form's test file must cover three field-error cases so a future
change cannot quietly break either caller:

- A matching field displays the typed server message.
- A different field still allows the parsed `BAD_USER_INPUT` message for
  the current field to appear.
- A null `validationError` leaves the legacy caller’s parsed field error
  visible.

`frontend/src/components/cardgroups/cardgroup-form.test.tsx` covered all three
cases while `updateCardgroup` was on the allowlist. Once the form completed
step 5, the `error` prop and its parsed-field fallback were removed, so the
file now checks that a matching `name` error displays the typed message
and any other field renders nothing under the name input.
