import type { Metadata } from "next";
import { Suspense } from "react";
import {
  CARDGROUPS_DEFAULT_VARS,
  MyCardgroupsConnectionQuery,
} from "@/features/cardgroups/documents";
import type { MyCardgroupsConnectionQuery as MyCardgroupsConnectionQueryType } from "@/generated/graphql";
import { redirectIfAuthError } from "@/lib/apollo/graphql-errors";
import { gqlFetch } from "@/lib/apollo/server";
import { requireAuthenticated } from "@/lib/supabase/auth-status";
import { CardgroupsSkeleton } from "./_components/cardgroups-skeleton";
import CardgroupsClient from "./cardgroups-client";

export const metadata: Metadata = { title: "Cardgroups" };

export default async function CardgroupsPage() {
  // Redirecting inside Suspense would flash the skeleton before login.
  await requireAuthenticated("/login");

  return (
    <Suspense fallback={<CardgroupsSkeleton />}>
      <CardgroupsContent />
    </Suspense>
  );
}

// The named export lets RSC tests bypass the Suspense renderer.
export async function CardgroupsContent() {
  let data: MyCardgroupsConnectionQueryType;
  try {
    data = await gqlFetch(MyCardgroupsConnectionQuery, {
      variables: CARDGROUPS_DEFAULT_VARS,
      revalidate: 0,
    });
  } catch (err) {
    // Structural parsing follows .claude/rules/frontend-rsc-error-handling.md.
    redirectIfAuthError(err, "/login");
    console.error("[cardgroups] gqlFetch failed:", {
      name: err instanceof Error ? err.name : "unknown",
    });
    throw err;
  }

  const initialConnection = data.myCardgroupsConnection;
  if (!initialConnection) {
    console.error("[cardgroups] myCardgroupsConnection is null — partial response from backend");
    throw new Error("myCardgroupsConnection missing from cardgroups data");
  }

  return <CardgroupsClient initialConnection={initialConnection} />;
}
