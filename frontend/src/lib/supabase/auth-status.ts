import { headers } from "next/headers";
import { redirect } from "next/navigation";

export type AuthStatus = "authenticated" | "anonymous" | "stale" | "error";

// These identity headers must remain server-internal and never reach the browser.
export const AUTH_STATUS_HEADER = "x-auth-status";
export const USER_EMAIL_HEADER = "x-user-email";
export const USER_IS_ADMIN_HEADER = "x-user-is-admin";

export const IDENTITY_HEADERS = [
  AUTH_STATUS_HEADER,
  USER_EMAIL_HEADER,
  USER_IS_ADMIN_HEADER,
] as const;

export type AuthContext = {
  status: AuthStatus;
  email: string | null;
  // UI hint only. The authorization gate is in app/admin/layout.tsx.
  isAdmin: boolean;
};

const VALID_STATUS: ReadonlySet<string> = new Set(["authenticated", "anonymous", "stale", "error"]);

// Fail closed if the auth status header is missing or malformed.
export function readAuthContext(requestHeaders: Headers): AuthContext {
  const raw = requestHeaders.get(AUTH_STATUS_HEADER);
  const status: AuthStatus =
    raw != null && VALID_STATUS.has(raw) ? (raw as AuthStatus) : "anonymous";
  const email = requestHeaders.get(USER_EMAIL_HEADER) || null;
  const isAdmin = requestHeaders.get(USER_IS_ADMIN_HEADER) === "true";
  return { status, email, isAdmin };
}

// Call outside Suspense because Next.js cannot redirect mid-stream and would flash the skeleton first.
export async function requireAuthenticated(target: string): Promise<AuthContext> {
  const auth = readAuthContext(await headers());
  if (auth.status !== "authenticated") redirect(target);
  return auth;
}
