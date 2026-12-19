# TanStack Form `_handleSubmit` re-throws — chain `.catch()` on `form.handleSubmit()`

> Part of [`docs/frontend/typescript-conventions.md`](../typescript-conventions.md). See the index for related rules.

`@tanstack/form-core` v1.x's `_handleSubmit` wraps the user-supplied `onSubmit` in a handler that finishes submission bookkeeping and rethrows failures. The re-throw is necessary for `formState.isSubmitSuccessful` to remain `false` when the submission fails. The typical JSX call shape `void form.handleSubmit()` discards the resulting rejected promise and produces a browser "Uncaught (in promise)" warning.

Use `submitFormHandler` in `frontend/src/lib/forms/submit-handler.ts` at the JSX boundary. It prevents native submission, stops propagation and attaches a documented no-op rejection handler.

**Why:** only the user's `onSubmit` callback's rejection propagates through `_handleSubmit` — validation failures hit `return`, not `throw`. The inner `.catch` in `onSubmit` already logs the failure, so the outer `.catch` is a deliberate, documented swallow.

**How to apply:** replace every `void form.handleSubmit()` call site with `submitFormHandler(form)`. Pair it with `wrapSubmit` in the same file so the inner callback logs and rethrows the failure.
