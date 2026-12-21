import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { Suspense } from "react";
import type { CardsNewBootstrapQuery as CardsNewBootstrapQueryType } from "@/generated/graphql";
import { redirectIfAuthError } from "@/lib/apollo/graphql-errors";
import { gqlFetch } from "@/lib/apollo/server";
import { PICKER_PAGE_SIZE } from "@/lib/pagination/page-size";
import { newCardgroupPath } from "@/lib/routes";
import { requireAuthenticated } from "@/lib/supabase/auth-status";
import { CardsNewSkeleton } from "./_components/cards-new-skeleton";
import CardsNewClient from "./cards-new-client";
import { CardsNewBootstrapQuery } from "./queries";

export const metadata: Metadata = { title: "New card" };

interface CardsNewPageProps {
  searchParams: Promise<{ cardgroup?: string }>;
}

export default async function CardsNewPage({ searchParams }: CardsNewPageProps) {
  // Redirect before streaming starts so a missing auth header cannot expose protected content.
  await requireAuthenticated("/login");

  const t = await getTranslations("Cards");
  const { cardgroup: cardgroupParam } = await searchParams;

  return (
    <main className="p-8">
      <h1 className="mb-6 text-2xl font-semibold" data-testid="cards-new-page-heading">
        {t("newCardTitle")}
      </h1>
      <Suspense fallback={<CardsNewSkeleton />}>
        <CardsNewContent cardgroupParam={cardgroupParam} />
      </Suspense>
    </main>
  );
}

// Keep the query inside Suspense so the shell can stream while it resolves.
export async function CardsNewContent({ cardgroupParam }: { cardgroupParam: string | undefined }) {
  let bootstrapData: CardsNewBootstrapQueryType;
  try {
    bootstrapData = await gqlFetch(CardsNewBootstrapQuery, {
      variables: { first: PICKER_PAGE_SIZE },
      revalidate: 0,
    });
  } catch (err) {
    redirectIfAuthError(err, "/login");
    console.error("[cards-new] gqlFetch failed:", {
      name: err instanceof Error ? err.name : "unknown",
    });
    throw err;
  }

  const conn = bootstrapData.myCardgroupsConnection;
  if (!conn) {
    console.error("[cards-new] myCardgroupsConnection is null — partial response from backend");
    throw new Error("myCardgroupsConnection missing from bootstrap data");
  }
  const myCardgroups = conn.edges.map((e) => e.node);
  const lastViewedId = bootstrapData.me?.lastViewedCardgroup?.id ?? null;

  const ownedIds = new Set(myCardgroups.map((cg) => cg.id));

  let resolvedCardgroupId: string | null;
  let forcePickerOpen: boolean;

  if (cardgroupParam && ownedIds.has(cardgroupParam)) {
    resolvedCardgroupId = cardgroupParam;
    forcePickerOpen = false;
  } else if (lastViewedId && ownedIds.has(lastViewedId)) {
    resolvedCardgroupId = lastViewedId;
    forcePickerOpen = false;
  } else if (myCardgroups.length > 0) {
    resolvedCardgroupId = null;
    forcePickerOpen = true;
  } else {
    redirect(newCardgroupPath({ welcome: true }));
  }

  return (
    <CardsNewClient
      initialCardgroupId={resolvedCardgroupId}
      forcePickerOpen={forcePickerOpen}
      myCardgroups={myCardgroups}
    />
  );
}
