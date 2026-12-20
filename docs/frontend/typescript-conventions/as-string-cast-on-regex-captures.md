# `as string` cast on regex captures under `noUncheckedIndexedAccess`

> Part of [`docs/frontend/typescript-conventions.md`](../typescript-conventions.md). See the index for related rules.

The frontend tsconfig enables `noUncheckedIndexedAccess`, which widens `RegExpExecArray[number]` to `string | undefined`. For a capture group the regex makes mandatory (i.e. the regex cannot match without producing that capture), cast the capture to `string` after a successful match and document why it is required. In `resolveHeaderCreateAction`, the edit and learn routes both require capture group 1. Decode that segment with `safeDecodePathSegment` and return no action if decoding fails. Otherwise, use the decoded group ID for the route's create action.

Direct string coercion can turn a missing capture into the text `undefined`. An empty-string fallback also hides the missing value. Either can corrupt a URL. A bare non-null assertion leaves the invariant unexplained.

**Why:** `noUncheckedIndexedAccess` is a project-wide flag that future contributors may not be aware of. Without the comment, the `as string` cast looks superfluous and is a candidate for "cleanup" by anyone reading the code in isolation. The comment names the invariant (capture group N is required by this regex) so the cast survives review.

**How to apply:** for every regex-capture access where the capture is required by the regex, use `as string` with a one-line comment naming the required capture group. The comment is load-bearing — do not delete it during refactoring. The same pattern applies to other `noUncheckedIndexedAccess`-affected accesses (e.g. `Object.keys(o)[0]`); the rule is "explain the invariant, not just satisfy the compiler." Reference: `frontend/src/components/nav/header-create-action.ts` (`resolveHeaderCreateAction`).
