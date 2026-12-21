import type { Metadata } from "next";
import { notFound } from "next/navigation";
import type {
  AdminMasterCardsConnectionQuery as AdminMasterCardsConnectionQueryType,
  AdminMasterQuery,
} from "@/generated/graphql";
import { redirectIfAuthError } from "@/lib/apollo/graphql-errors";
import { gqlFetch } from "@/lib/apollo/server";
import { requireAuthenticated } from "@/lib/supabase/auth-status";
import { AdminMasterCardsConnectionQuery, masterCardsDefaultVars } from "./cards/queries";
import { MasterManagementClient } from "./master-management-client";
import { AdminMasterQueryDocument } from "./queries";

export const metadata: Metadata = { robots: { index: false, follow: false } };

type Props = { params: Promise<{ id: string }> };

export default async function EditMasterPage({ params }: Props) {
  const { id } = await params;

  // Defense in depth alongside the admin layout.
  await requireAuthenticated("/");

  let deckData: AdminMasterQuery | null = null;
  let connectionData: AdminMasterCardsConnectionQueryType | null = null;
  try {
    [deckData, connectionData] = await Promise.all([
      gqlFetch(AdminMasterQueryDocument, { variables: { id }, revalidate: 0 }),
      gqlFetch(AdminMasterCardsConnectionQuery, {
        variables: masterCardsDefaultVars(id),
        revalidate: 0,
      }),
    ]);
  } catch (err) {
    redirectIfAuthError(err, "/", { forbidden: true });
    console.error("[admin/masters/:id/edit] gqlFetch failed:", {
      name: err instanceof Error ? err.name : "unknown",
    });
    throw err;
  }

  if (!deckData?.adminMaster) notFound();

  return (
    <MasterManagementClient
      master={deckData.adminMaster}
      initialConnection={connectionData?.adminMasterCardsConnection ?? null}
    />
  );
}
