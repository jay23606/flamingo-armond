# Radix `AlertDialogAction` closes the dialog synchronously — call `e.preventDefault()` to keep it open on failure

> Part of [`docs/frontend/typescript-conventions.md`](../typescript-conventions.md). See the index for related rules.

Radix UI's `AlertDialogAction` calls `onOpenChange(false)` synchronously when its `onClick` handler returns, before an async operation settles, regardless of whether the action succeeded or failed. For a confirm action that may fail and must keep the dialog mounted (e.g. an overwrite mutation that returns a typed `BAD_USER_INPUT`), this means a failed action still closes the dialog and the user loses any inline error message.

The fix: call `e.preventDefault()` at the start of the `onClick` handler and let the consuming component decide when to close the dialog based on the outcome of the operation.

Prevent the default before awaiting confirmation. Close only after success. On failure, keep the dialog mounted and display the error inline.

The cancel path uses the standard `AlertDialogCancel` component, which closes correctly without `preventDefault`. The cancel path is the catch-all close path for any non-action close (backdrop click, Escape key, explicit cancel).

**How to apply:** any `AlertDialogAction` whose `onClick` fires an async operation that can fail and must keep the dialog mounted MUST call `e.preventDefault()` at the top of the handler. The current `DuplicateOverwriteDialog` in `frontend/src/components/cards/duplicate-overwrite-dialog.tsx` delegates to `ConfirmDestructiveDialog` in `frontend/src/components/ui/confirm-destructive-dialog.tsx`, which uses a regular button for explicit control over closing.
