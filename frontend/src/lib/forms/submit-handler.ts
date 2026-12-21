import type { FormEvent } from "react";

type SubmittableForm = { handleSubmit: () => Promise<unknown> };

export function submitFormHandler(form: SubmittableForm) {
  return (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    e.stopPropagation();
    form.handleSubmit().catch(() => {
      // The inner handler has already surfaced and logged the failure, so swallowing prevents an unhandled rejection.
    });
  };
}

export function wrapSubmit<T>(
  scope: string,
  submit: (value: T) => Promise<void>,
): (value: T) => Promise<void> {
  return (value: T) =>
    submit(value).catch((err: unknown) => {
      // Backend messages may echo user-authored input.
      console.error(`[${scope}] submit rejected`, {
        name: err instanceof Error ? err.name : "unknown",
      });
      throw err; // Keep formState.isSubmitSuccessful false on failure.
    });
}
