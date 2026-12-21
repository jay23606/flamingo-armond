import type { Metadata } from "next";
import { graphql } from "@/generated";
import type { AdminRolesPageQuery as AdminRolesPageQueryType } from "@/generated/graphql";
import { redirectIfAuthError } from "@/lib/apollo/graphql-errors";
import { gqlFetch } from "@/lib/apollo/server";
import { AdminRolesClient } from "./admin-roles-client";

export const metadata: Metadata = {
  title: "Roles",
  robots: { index: false, follow: false },
};

const AdminRolesPageQuery = graphql(`
  query AdminRolesPage {
    roles {
      id
      name
    }
  }
`);

export default async function AdminRolesPage() {
  let data: AdminRolesPageQueryType;
  try {
    data = await gqlFetch(AdminRolesPageQuery, { revalidate: 0 });
  } catch (err) {
    redirectIfAuthError(err, "/", { forbidden: true });
    console.error("[admin/roles] gqlFetch failed:", {
      name: err instanceof Error ? err.name : "unknown",
    });
    throw err;
  }
  return <AdminRolesClient initialRoles={data.roles} />;
}
