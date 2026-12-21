import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { CardsByCardgroupConnectionQuery, cardsDefaultVars } from "@/features/cards/documents";
import type {
  CardgroupQuery as CardgroupQueryType,
  CardsByCardgroupConnectionQuery as CardsByCardgroupConnectionQueryType,
} from "@/generated/graphql";
import { isBadUserInputGraphQLError, redirectIfAuthError } from "@/lib/apollo/graphql-errors";
import { gqlFetch } from "@/lib/apollo/server";
import { requireAuthenticated } from "@/lib/supabase/auth-status";
import { CardgroupQuery } from "../../queries";
import { CardgroupManagementClient } from "./cardgroup-management-client";

export const metadata: Metadata = { robots: { index: false, follow: false } };

type Props = {
  params: Promise<{ id: string }>;
};

export default async function EditCardgroupPage({ params }: Props) {
  const { id } = await params;

  await requireAuthenticated("/login");

  let cardgroupData: CardgroupQueryType | null = null;
  let connectionData: CardsByCardgroupConnectionQueryType | null = null;

  try {
    [cardgroupData, connectionData] = await Promise.all([
      gqlFetch(CardgroupQuery, { variables: { id }, revalidate: 0 }),
      gqlFetch(CardsByCardgroupConnectionQuery, {
        variables: cardsDefaultVars(id),
        revalidate: 0,
      }),
    ]);
  } catch (err) {
    redirectIfAuthError(err, "/login");
    // For stale bookmarks, the connection query can reject before we see the null cardgroup.
    if (isBadUserInputGraphQLError(err)) redirect("/cardgroups");
    console.error("[cardgroups/:id/edit] gqlFetch failed:", {
      name: err instanceof Error ? err.name : "unknown",
    });
    throw err;
  }

  if (!cardgroupData?.cardgroup) redirect("/cardgroups");

  const cardgroup = cardgroupData.cardgroup;

  return (
    <CardgroupManagementClient
      cardgroup={{ id: cardgroup.id, name: cardgroup.name }}
      initialConnection={connectionData?.cardsByCardgroupConnection ?? null}
    />
  );
}
