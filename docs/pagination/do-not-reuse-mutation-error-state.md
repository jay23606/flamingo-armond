# Do not reuse one mutation's Apollo-managed error state for a sibling mutation's failure surface

> Part of the [pagination](../../.claude/rules/pagination.md) rules. Cross-referenced by `docs/backend.md` and `frontend/CLAUDE.md`.

`useMutation` returns a managed `error` field that clears automatically on the next call to the same mutation. If a component runs two independent mutations (e.g. `createCard` and `updateCard`), using `createError` from `useMutation(CreateCardMutation)` to display a failure message from `updateCard` causes the banner to vanish the moment the user retries `createCard` — even before the user dismisses the error. The clearing is silent; the user sees the banner disappear with no explanation.

Use a sibling `useState<string | null>` for any error that belongs to a second mutation (or any flow not managed by the primary hook). Show the validation message for an invalid overwrite. For a rejection, prefer the back-field error, then the backend banner, then the fallback message.

In `frontend/src/lib/cards/use-duplicate-overwrite.ts`, `useDuplicateOverwrite` clears `overwriteError` when offering, cancelling or retrying an overwrite. Unrelated mutations leave it alone.
