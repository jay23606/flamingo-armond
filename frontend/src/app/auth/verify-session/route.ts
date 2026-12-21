import { type NextRequest, NextResponse } from "next/server";
import { isUnauthenticatedGraphQLError } from "@/lib/apollo/graphql-errors";
import { gqlFetch } from "@/lib/apollo/server";
import { SESSION_INVALID_REASON } from "@/lib/auth/session-invalid";
import { createSupabaseServerClient } from "@/lib/supabase/server";
import { VerifySessionQuery } from "./queries";

// Deleted accounts can loop between / and /login.
// Unconditional sign-out would let a cross-site link log the user out.
export async function GET(request: NextRequest) {
  const origin = new URL(request.url).origin;
  try {
    await gqlFetch(VerifySessionQuery, { revalidate: 0 });
  } catch (err) {
    if (isUnauthenticatedGraphQLError(err)) {
      const supabase = await createSupabaseServerClient();
      // Only this device's session is known to be invalid.
      const { error } = await supabase.auth.signOut({ scope: "local" });
      if (error) {
        console.warn("[auth/verify-session] signOut failed:", { name: error.name });
      }
      const loginUrl = new URL("/login", origin);
      loginUrl.searchParams.set("reason", SESSION_INVALID_REASON);
      return NextResponse.redirect(loginUrl);
    }
    console.error("[auth/verify-session] gqlFetch failed:", {
      name: err instanceof Error ? err.name : "unknown",
    });
  }
  return NextResponse.redirect(new URL("/", origin));
}
