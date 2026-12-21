import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Suspense } from "react";
import type {
  CatalogMasterCardsConnectionQuery as CatalogMasterCardsConnectionQueryType,
  CatalogMasterDeckQuery as CatalogMasterDeckQueryType,
} from "@/generated/graphql";
import { isBadUserInputGraphQLError, redirectIfAuthError } from "@/lib/apollo/graphql-errors";
import { gqlFetch } from "@/lib/apollo/server";
import { requireAuthenticated } from "@/lib/supabase/auth-status";
import { CatalogDeckSkeleton } from "./_components/catalog-deck-skeleton";
import CatalogDeckClient from "./catalog-deck-client";
import {
  CatalogMasterCardsConnectionQuery,
  CatalogMasterDeckQuery,
  catalogCardsDefaultVars,
} from "./queries";

export const metadata: Metadata = { title: "Deck" };

type Props = { params: Promise<{ id: string }> };

export default async function CatalogDeckPage({ params }: Props) {
  // Authenticating inside Suspense would flash the skeleton before the login redirect.
  await requireAuthenticated("/login");

  const { id } = await params;

  return (
    <Suspense fallback={<CatalogDeckSkeleton />}>
      <CatalogDeckContent id={id} />
    </Suspense>
  );
}

// The named export lets RSC tests bypass React's Suspense renderer.
export async function CatalogDeckContent({ id }: { id: string }) {
  let deckData: CatalogMasterDeckQueryType;
  let cardsData: CatalogMasterCardsConnectionQueryType;
  try {
    [deckData, cardsData] = await Promise.all([
      gqlFetch(CatalogMasterDeckQuery, { variables: { id }, revalidate: 0 }),
      gqlFetch(CatalogMasterCardsConnectionQuery, {
        variables: catalogCardsDefaultVars(id),
        revalidate: 0,
      }),
    ]);
  } catch (err) {
    redirectIfAuthError(err, "/login");
    // Draft and empty decks must be indistinguishable from unknown decks.
    if (isBadUserInputGraphQLError(err)) notFound();
    console.error("[catalog/:id] gqlFetch failed:", {
      name: err instanceof Error ? err.name : "unknown",
    });
    throw err;
  }

  const deck = deckData.masterCardgroup;
  if (deck == null) notFound();

  const connection = cardsData.masterCardsConnection;
  // Partial responses can contain null despite the generated non-null type (GraphQL over HTTP §5.2).
  if (connection == null) {
    console.error("[catalog/:id] masterCardsConnection is null — partial response from backend");
    throw new Error("masterCardsConnection missing from catalog deck data");
  }

  return <CatalogDeckClient id={id} initialDeck={deck} initialConnection={connection} />;
}
