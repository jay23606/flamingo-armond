import { isUserOnboarded } from "@/lib/auth/onboarding";
import {
  ONBOARDING_COOKIE_TTL_SECONDS,
  signOnboardingCookie,
  verifyOnboardingCookie,
} from "@/lib/auth/onboarding-cookie";
import { newRequestId, REQUEST_ID_HEADER } from "@/lib/observability/request-id";

const ONBOARDING_ENTRY_PATH = "/onboarding";

// Keep exemptions independent of the middleware matcher to prevent redirect loops and redirected readiness probes if it widens.
const GATE_EXEMPT_PREFIXES = [
  "/onboarding",
  "/login",
  "/auth",
  "/api",
  "/_next",
  "/terms",
  "/privacy",
] as const;

// Metadata routes must serve assets even during onboarding, and the exemptions must survive middleware matcher changes.
const GATE_EXEMPT_PATHS = [
  "/robots.txt",
  "/sitemap.xml",
  "/opengraph-image",
  "/favicon.ico",
  "/sw.js",
  "/offline.html",
  "/manifest.webmanifest",
] as const;

function isOnboardingGateExempt(pathname: string): boolean {
  if (GATE_EXEMPT_PATHS.some((path) => pathname === path)) return true;
  return GATE_EXEMPT_PREFIXES.some(
    (prefix) => pathname === prefix || pathname.startsWith(`${prefix}/`),
  );
}

// Printing a TypedDocumentNode would pull graphql-js into the Edge middleware bundle for one small query.
const ONBOARDING_GATE_QUERY = "query OnboardingGateMe { me { id displayName } }";

// Distinguish lookup failures so a backend outage cannot strand every user on `/onboarding`.
async function fetchOnboardedFlag(
  backendUrl: string,
  accessToken: string,
): Promise<boolean | null> {
  let json: { data?: { me?: { displayName?: string | null } | null } | null; errors?: unknown };
  try {
    const res = await fetch(`${backendUrl}/query`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Accept: "application/graphql-response+json, application/json;q=0.9",
        authorization: `Bearer ${accessToken}`,
        [REQUEST_ID_HEADER]: newRequestId(),
      },
      body: JSON.stringify({ query: ONBOARDING_GATE_QUERY }),
      cache: "no-store",
    });
    if (!res.ok) {
      console.warn("[onboarding-gate] display-name lookup returned HTTP", res.status);
      return null;
    }
    json = await res.json();
  } catch (err) {
    // Backend-echoed error messages can carry user data.
    console.warn(
      "[onboarding-gate] display-name lookup failed:",
      err instanceof Error ? err.name : "unknown",
    );
    return null;
  }
  if (json.errors != null || json.data == null) return null;
  return isUserOnboarded(json.data.me);
}

export type OnboardingGateResult = {
  redirectTo: string | null;
  setCookie: string | null;
  clearCookie: boolean;
};

export const ALLOW_ONBOARDING_GATE: OnboardingGateResult = {
  redirectTo: null,
  setCookie: null,
  clearCookie: false,
};

export const CLEAR_ONBOARDING_HINT: OnboardingGateResult = {
  redirectTo: null,
  setCookie: null,
  clearCookie: true,
};

export type OnboardingGateInput = {
  pathname: string;
  sub: string;
  cookieValue: string | undefined;
  secret: string | undefined;
  backendUrl: string;
  getAccessToken: () => Promise<string | null>;
  nowMs?: number;
};

let warnedAboutMissingSecret = false;

// Authorization must remain independent of this fail-open onboarding UX gate.
export async function resolveOnboardingGate(
  input: OnboardingGateInput,
): Promise<OnboardingGateResult> {
  const { pathname, sub, cookieValue, secret, backendUrl, getAccessToken, nowMs } = input;

  if (isOnboardingGateExempt(pathname)) return ALLOW_ONBOARDING_GATE;
  if (sub === "") return ALLOW_ONBOARDING_GATE;

  if (secret === undefined) {
    if (!warnedAboutMissingSecret) {
      warnedAboutMissingSecret = true;
      console.warn(
        `[onboarding-gate] ONBOARDING_GATE_SECRET is unset — the signed fast-path cookie is disabled and every gated navigation costs a backend lookup. Set a secret of at least 32 characters to enable the ${ONBOARDING_COOKIE_TTL_SECONDS}s cache.`,
      );
    }
  } else if (await verifyOnboardingCookie(cookieValue, secret, sub, nowMs)) {
    return ALLOW_ONBOARDING_GATE;
  }

  const accessToken = await getAccessToken();
  if (accessToken == null) return ALLOW_ONBOARDING_GATE;

  const onboarded = await fetchOnboardedFlag(backendUrl, accessToken);
  if (onboarded === null) return ALLOW_ONBOARDING_GATE;
  if (!onboarded) {
    return { redirectTo: ONBOARDING_ENTRY_PATH, setCookie: null, clearCookie: true };
  }
  if (secret === undefined) return ALLOW_ONBOARDING_GATE;
  return {
    redirectTo: null,
    setCookie: await signOnboardingCookie(secret, sub, nowMs),
    clearCookie: false,
  };
}
