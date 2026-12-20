# Required `string | null` over optional `?: string | null` for security-relevant or caller-deliberate props

> Part of [`docs/frontend/typescript-conventions.md`](../typescript-conventions.md). See the index for related rules.

`prop?: string | null` and `prop: string | null` are not interchangeable. An optional prop allows callers to omit it. A consumer that treats `undefined` and `null` alike can lose that distinction. When a prop has security implications (e.g. a redirect destination, a sanitized user-supplied value) or when the calling component must make an explicit choice (pass a value or acknowledge absence), require the prop and allow explicit `null`.

The required form surfaces callers that forgot to wire the prop (compile error: "returnTo is missing") rather than silently defaulting to `undefined`. Reference: `frontend/src/app/cardgroups/new/new-cardgroup-client.tsx` (`returnTo: string | null`) after a review finding that the optional form allowed callers to skip the prop and lose the sanitized redirect value without any error. The required-vs-optional principle is independent of which nullable type is used: it applies equally to `string | undefined` — for example, `frontend/src/app/providers.tsx` types its CSP `nonce` prop as `nonce: string | undefined` (required-nullable) rather than `nonce?: string` (optional), so a call site that forgets to wire the nonce fails to compile rather than silently passing `undefined` unnoticed.

### Widen `string` to `string | null` rather than fabricating an empty-string default

When a value has natural absence semantics — e.g. a Supabase user without an email, an unset profile bio, an optional last-viewed cardgroup — type the field as `string | null` and let consumers branch on `null`. Pass the nullable email through the layout to the shell. Substituting an empty string hides the distinction between a missing email and an explicitly empty one.

String operations and rendering still work with the fallback, so consumers can silently display a blank value. Check for `null` before rendering the email.

**Why:** `T | null` is a single forcing function; `T = ""` is a per-consumer convention that has to be re-asserted at every read site, and any consumer that forgets is a silent bug. The same rule extends to numeric fields where `0` is a legitimate value (use `number | null`, not `number = 0`) and to dates (use `Date | null`, not the epoch). Reference: `frontend/src/components/nav/global-rail.tsx` and `frontend/src/components/nav/app-shell.tsx` (`user: { email: string | null } | null`). This rule pairs with the required-vs-optional rule above: prefer `email: string | null` (required, nullable) over `email?: string` (optional, narrower-than-it-looks).
