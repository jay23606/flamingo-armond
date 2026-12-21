import { redirect } from "next/navigation";
import type { ReactNode } from "react";
import { graphql } from "@/generated";
import type { AdminLayoutMeQuery as AdminLayoutMeQueryType } from "@/generated/graphql";
import { redirectIfAuthError } from "@/lib/apollo/graphql-errors";
import { gqlFetch } from "@/lib/apollo/server";
import { ADMIN_ROLE_NAME } from "@/lib/auth/roles";
import { requireAuthenticated } from "@/lib/supabase/auth-status";

// Server-side checks prevent a flash of admin content.
// Per-page session checks provide defense in depth.
const AdminLayoutMeQuery = graphql(`
  query AdminLayoutMe {
    me {
      id
      roles {
        id
        name
      }
    }
  }
`);

export default async function AdminLayout({ children }: { children: ReactNode }) {
  // Home offers sign-in without sending signed-in non-admins back to login.
  await requireAuthenticated("/");

  // The access token can expire between middleware and the GraphQL request.
  let meData: AdminLayoutMeQueryType;
  try {
    meData = await gqlFetch(AdminLayoutMeQuery, { revalidate: 0 });
  } catch (err) {
    redirectIfAuthError(err, "/", { forbidden: true });
    console.error("[admin-layout] gqlFetch failed:", {
      name: err instanceof Error ? err.name : "unknown",
    });
    throw err;
  }

  const isAdmin = meData.me?.roles.some((r) => r.name === ADMIN_ROLE_NAME) ?? false;
  if (!isAdmin) redirect("/");

  return <>{children}</>;
}
