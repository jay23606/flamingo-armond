import { createServerClient } from "@supabase/ssr";
import { type NextRequest, NextResponse } from "next/server";
import { env } from "@/env";
import {
  ONBOARDING_COOKIE_NAME,
  ONBOARDING_COOKIE_TTL_SECONDS,
} from "@/lib/auth/onboarding-cookie";
import {
  ALLOW_ONBOARDING_GATE,
  CLEAR_ONBOARDING_HINT,
  resolveOnboardingGate,
} from "@/lib/auth/onboarding-gate";
import { ADMIN_ROLE_NAME } from "@/lib/auth/roles";
import { buildHtmlCsp } from "@/lib/security/csp";
import { isIgnorableAuthError, isStaleSessionError } from "@/lib/supabase/auth-errors";
import {
  AUTH_STATUS_HEADER,
  type AuthStatus,
  IDENTITY_HEADERS,
  USER_EMAIL_HEADER,
  USER_IS_ADMIN_HEADER,
} from "@/lib/supabase/auth-status";

const NONCE_BYTES = 18;

function generateNonce(): string {
  const bytes = new Uint8Array(NONCE_BYTES);
  crypto.getRandomValues(bytes);
  return Buffer.from(bytes).toString("base64url");
}

function createMiddlewareResponse(requestHeaders: Headers, cspPolicy: string | null) {
  const response = NextResponse.next({ request: { headers: requestHeaders } });
  if (cspPolicy != null) {
    response.headers.set("Content-Security-Policy", cspPolicy);
  }
  return response;
}

// Dropping caller-controlled query strings limits the reflected-input surface.
function createRedirectResponse(request: NextRequest, cspPolicy: string | null, target: string) {
  const url = request.nextUrl.clone();
  url.pathname = target;
  url.search = "";
  const response = NextResponse.redirect(url);
  if (cspPolicy != null) {
    response.headers.set("Content-Security-Policy", cspPolicy);
  }
  return response;
}

export async function updateSession(request: NextRequest) {
  const requestHeaders = new Headers(request.headers);
  const nonce = generateNonce();

  // Prevent clients from spoofing verified identity headers.
  for (const name of IDENTITY_HEADERS) {
    requestHeaders.delete(name);
  }

  let cspPolicy: string | null = null;
  try {
    cspPolicy = buildHtmlCsp({
      nonce,
      supabaseUrl: env.NEXT_PUBLIC_SUPABASE_URL,
      allowUnsafeEval: process.env.NODE_ENV !== "production",
    });
  } catch (err) {
    console.error(
      "[supabase/middleware] buildHtmlCsp failed — enforcing Content-Security-Policy and x-nonce omitted from this response:",
      err,
    );
  }

  if (cspPolicy != null) {
    requestHeaders.set("Content-Security-Policy", cspPolicy);
    requestHeaders.set("x-nonce", nonce);
  }

  let supabaseResponse = createMiddlewareResponse(requestHeaders, cspPolicy);

  const supabase = createServerClient(
    env.NEXT_PUBLIC_SUPABASE_URL,
    env.NEXT_PUBLIC_SUPABASE_ANON_KEY,
    {
      cookies: {
        getAll() {
          return request.cookies.getAll();
        },
        setAll(cookiesToSet) {
          for (const { name, value } of cookiesToSet) {
            request.cookies.set(name, value);
          }
          supabaseResponse = createMiddlewareResponse(requestHeaders, cspPolicy);
          for (const { name, value, options } of cookiesToSet) {
            supabaseResponse.cookies.set(name, value, options);
          }
        },
      },
    },
  );

  // Asymmetric signing keys and auth-js's module-global JWKS cache let getClaims() verify JWTs locally.
  // getClaims() also refreshes expiring tokens via getSession() and supports Edge via jose/WebCrypto.
  // The Custom Access Token Hook injects the admin role into the JWT only, so read it from verified claims.
  let authStatus: AuthStatus = "anonymous";
  let email = "";
  let isAdmin = false;
  let sub = "";
  try {
    const { data: claimsData, error: claimsError } = await supabase.auth.getClaims();
    if (claimsError != null) {
      // Deleted-user detection is bounded by the jwt_expiry refresh cadence in supabase/config.toml.
      if (isStaleSessionError(claimsError)) {
        authStatus = "stale";
      } else if (isIgnorableAuthError(claimsError)) {
        authStatus = "anonymous";
      } else {
        authStatus = "error";
        // Supabase auth error messages may carry user-identifying content.
        console.error("[supabase/middleware] getClaims() failed:", claimsError.name);
      }
    } else if (claimsData == null) {
      authStatus = "anonymous";
    } else {
      authStatus = "authenticated";
      email = claimsData.claims.email ?? "";
      isAdmin = claimsData.claims.app_metadata?.role === ADMIN_ROLE_NAME;
      // A non-conforming issuer may omit the nominally non-null sub claim, so avoid binding a cookie to "undefined".
      sub = claimsData.claims.sub ?? "";
    }
  } catch (err) {
    // validateExp and WebCrypto can throw exceptions outside the SDK's internal AuthError catch.
    authStatus = "error";
    console.warn(
      "[supabase/middleware] getClaims() threw unexpectedly — degrading to error status:",
      err instanceof Error ? err.name : "unknown",
    );
  }

  requestHeaders.set(AUTH_STATUS_HEADER, authStatus);
  requestHeaders.set(USER_EMAIL_HEADER, email);
  requestHeaders.set(USER_IS_ADMIN_HEADER, isAdmin ? "true" : "false");

  // Middleware coverage includes new matched routes that an authenticated-layout gate could silently miss.
  let gate = ALLOW_ONBOARDING_GATE;
  if (authStatus === "authenticated") {
    gate = await resolveOnboardingGate({
      pathname: request.nextUrl.pathname,
      sub,
      cookieValue: request.cookies.get(ONBOARDING_COOKIE_NAME)?.value,
      secret: env.ONBOARDING_GATE_SECRET,
      backendUrl: env.BACKEND_URL,
      getAccessToken: async () => {
        const { data } = await supabase.auth.getSession();
        return data.session?.access_token ?? null;
      },
    });
  } else if (request.cookies.has(ONBOARDING_COOKIE_NAME)) {
    // Clear the hint so the next signed-in visitor is re-checked from scratch.
    // An account switch needs no explicit clear because the MAC is bound to the subject.
    gate = CLEAR_ONBOARDING_HINT;
  }

  const finalResponse =
    gate.redirectTo != null
      ? createRedirectResponse(request, cspPolicy, gate.redirectTo)
      : createMiddlewareResponse(requestHeaders, cspPolicy);
  for (const cookie of supabaseResponse.cookies.getAll()) {
    finalResponse.cookies.set(cookie);
  }
  if (gate.setCookie != null) {
    finalResponse.cookies.set(ONBOARDING_COOKIE_NAME, gate.setCookie, {
      httpOnly: true,
      sameSite: "lax",
      secure: process.env.NODE_ENV === "production",
      path: "/",
      maxAge: ONBOARDING_COOKIE_TTL_SECONDS,
    });
  } else if (gate.clearCookie) {
    finalResponse.cookies.delete(ONBOARDING_COOKIE_NAME);
  }
  return finalResponse;
}
