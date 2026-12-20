# URL-backed sheet state

How `useSheetSearchParam` represents drawer / sheet open-state in the URL search params so the sheet survives browser back/forward, is deep-linkable, and does not lose listing-page scroll position. Applies to every drawer or sheet that opens *over* a listing page on `/admin/users`, `/admin/roles`, `/profile`, and similar surfaces.

## Why URL state, not component-local state

A drawer that lives in `useState` works for a single in-page open/close, but it loses three properties the product needs:

- **Browser back closes the sheet.** Without URL backing, "back" navigates away from the listing entirely — surprising and destructive when the user just wanted to dismiss the drawer.
- **Deep-link to a specific open sheet.** Support, ops, and admins paste links like `/admin/roles?edit=role-7` to one another. Component-local state cannot carry this.
- **Scroll position survives.** The old "navigate to `/admin/users/<id>/edit` and back" flow re-mounted the listing, losing scroll. A sheet on the same route keeps the listing mounted; URL state lets `router.push` / `router.replace` set `{ scroll: false }` so the listing does not jump.

URL state is the only design that gets all three. The cost is one shared hook (`useSheetSearchParam`) and a discipline about how every consumer reads/writes the two reserved keys.

## The hook API

`frontend/src/lib/url/use-sheet-search-param.ts` exports `useSheetSearchParam`, which returns the current state and the open and close actions.

The URL determines the sheet state.

| URL | `state` |
|---|---|
| `?new=true` | `{ mode: "new" }` |
| `?edit=<id>` | `{ mode: "edit", id }` |
| neither | `{ mode: "closed" }` |

`open()` and `close()` clone the current search params, strip both sheet keys, and write the new pair via `router.push` / `router.replace`. `{ scroll: false }` keeps the listing in place. `close({ refresh: true })` additionally calls `router.refresh()` so the parent RSC re-fetches after a mutation.

## Discriminated union + `Exclude` make illegal `open()` calls unrepresentable

`SheetState` is a discriminated union. Consumers branch on `state.mode` and only see `state.id` after narrowing to `"edit"` — there is no `id: string | null` flat field to misread.

`open()` accepts `OpenSheetState = Exclude<SheetState, { mode: "closed" }>`. The compiler refuses `open({ mode: "closed" })` — that is what `close()` is for. Calling `open()` only opens; calling `close()` only closes. This split is intentional: every other shape would need a runtime guard.

## Mutual exclusion of `?new` and `?edit` is enforced by construction

Both `open()` and `close()` route through `cloneWithoutSheetParams`, which strips both keys before setting the new one. Two consumers cannot interleave a `?new=true` write with an `?edit=<id>` write to produce `?new=true&edit=role-1`. The parser also prefers `new` over `edit` if both are somehow present (the hook tests pin this precedence), but this is a fail-safe — the path that produces both at once is not reachable from the hook itself.

The mode → param-name map is centralized so a future third mode (`"duplicate"`, `"preview"`) does not silently leave the new param behind. See `SHEET_PARAM_BY_MODE` in `frontend/src/lib/url/use-sheet-search-param.ts`.

`satisfies` keeps the literal types (so `params.set(SHEET_PARAM_BY_MODE.edit, id)` is a string literal, not a widened `string`) while requiring every non-`closed` mode to be present at compile time. Adding `mode: "duplicate"` without extending this map is a `tsc --noEmit` error.

## Empty `?edit=` value is a silent-fallthrough trap — warn and treat as closed

`URLSearchParams.get("edit")` returns `""` for `?edit=` (key present, value empty). A naive `if (editId)` truthy check lets the empty string fall through to `mode: "closed"`. The user clicks Edit, the URL says `?edit=`, the sheet does not open, and nothing surfaces in DevTools.

The hook warns and returns the closed state for an empty edit ID. A nonempty ID opens the edit sheet.

`open()` also throws on `open({ mode: "edit", id: "" })` — this is a developer error (the caller passed an empty string from upstream), and a runtime throw is preferable to a URL write that produces `?edit=` and the same silent fallthrough. The throw is opt-in only at the call site — `open({ mode: "edit", id })` with a non-empty `id` works as documented.

## Singleton-resource sentinel for pages with no per-entity id

Some pages (`/profile`, account settings) edit a singleton aggregate — there is no per-entity id to encode. The natural fit is still `{ mode: "edit", id }`, but `id` becomes a fixed sentinel rather than a real id. In `frontend/src/app/profile/profile-page-client.tsx`, both the open action and the edit-state check use `PROFILE_SHEET_SENTINEL_ID` (`self`).

The choice of sentinel matters: pick a value that cannot collide with any real id on the same surface. `"self"` is safe for `/profile` because no other admin page routes entities named `self`; `"true"` would be a footgun because a future entity id of `"true"` would be ambiguous, and the value reads like a boolean flag to anyone scanning the code.

A named constant + load-bearing comment makes the sentinel intent explicit. A bare `id === "self"` literal is harder to grep and easier to misread.

## Load the record for an edit sheet

Pass the current edit ID from the URL to [`useSheetEditTarget`](../../frontend/src/lib/url/use-sheet-edit-target.ts). The hook starts the query in an effect and exposes `loading`, `error`, and `reload` alongside the selected target. Unmask fragments at the call site with the generated `useFragment` helper.

In `frontend/src/app/admin/roles/admin-roles-client.tsx`, `useSheetEditTarget` receives a null ID outside edit mode. It runs `AdminRoleQuery` without caching, selects the role and tags diagnostics with the admin roles scope.

The hook uses `useSheetTargetLoading` to report loading before the first request starts and while the query is in flight. It compares the query's `variables.id` to the current URL edit ID, so changing from one ID to another immediately hides the previous result, even when the selected node is fragment-masked. Once loading finishes, the sheet can show a query error, the form, or a not-found message.

`reload()` runs the query again for the current edit ID. The hook logs rejected requests with the supplied scope, the ID, the error name, and GraphQL error codes.

## Confirm-on-dismiss wiring: child Form → parent Sheet via callbacks

`FormSheet` opens a discard-confirmation dialog when the user dismisses while `dirty === true` and `submitting === false`. The form lives inside the sheet body and owns the dirty/submitting state; the sheet owns the dismiss flow. Bridging the two requires the form to expose its state via callbacks. In `frontend/src/app/profile/profile-page-client.tsx`, `onCancel` requests dismissal and `handleSaved` resets the form before closing with a refresh.

`onDirtyChange` and `onSubmittingChange` mirror form state into the sheet. `onSaved` signals completion. `onRegisterReset` is a one-shot handshake that captures the form's reset function into a ref the parent can call before closing. Naming-wise, `on*` for the mirrors stays consistent with the React convention; `onRegisterReset` is a partial outlier but preserves the pattern's visual coherence at the call site.

The callbacks are declared `optional` on `ProfileForm` because the same component is reused outside the sheet (standalone page mode). Sheet consumers must pass all four — type-system enforcement would require a `mode: "standalone" | "embedded"` discriminated union, which was considered but deferred to a future PR; see the type-design review notes for that change.

## URL writes use `push` for open and `replace` for close

`open()` uses `router.push` so browser back closes the sheet (creates a history entry). `close()` uses `router.replace` so dismissing the sheet does not stack a redundant entry. The pair makes the back button intuitive: each open is a navigation, each close just rewrites the current URL.

Both writes set `{ scroll: false }` so the listing's scroll position is preserved across open/close.

## Test patterns

The hook has a small isolated test file (`use-sheet-search-param.test.ts`) covering the discriminated-union states, the mutual-exclusion writes, and the empty-value warn guard. Each sheet consumer also tests:

- `?edit=<id>` deep-link → sheet opens with the data hydrated
- `loading` / `queryError` / `not-found` branches render the right body
- Race-guard: switching `editId` while a query is in flight drops the stale result
- Empty `?edit=` URL warns and stays closed (regression guard for the silent-fallthrough trap)
- Save success calls `close({ refresh: true })` → `replace` + `router.refresh`

Use a `vi.mock("next/navigation", ...)` block that returns mutable `mockPathname` / `mockSearchParamsValue` strings; the tests assert against `mockPush` / `mockReplace` / `mockRefresh` spies. The fixture pattern is identical in `use-sheet-search-param.test.ts`, `admin-roles-client.test.tsx`, `admin-users-client.test.tsx`, and `profile-page-client.test.tsx` — copy from any of those.
