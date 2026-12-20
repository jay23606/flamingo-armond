import type { AuthError } from "@supabase/supabase-js";

// A structurally valid JWT can reference a deleted auth.users row.
export function isStaleSessionError(err: AuthError | null): boolean {
  return (
    err?.name === "AuthApiError" &&
    typeof err.message === "string" &&
    err.message.includes("does not exist")
  );
}

export function isIgnorableAuthError(err: AuthError | null): boolean {
  return err === null || err.name === "AuthSessionMissingError" || isStaleSessionError(err);
}
