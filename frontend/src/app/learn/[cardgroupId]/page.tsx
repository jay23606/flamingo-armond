import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { Suspense } from "react";
import type { LearnNextDueCardsQuery as LearnNextDueCardsQueryType } from "@/generated/graphql";
import { isBadUserInputGraphQLError, redirectIfAuthError } from "@/lib/apollo/graphql-errors";
import { gqlFetch } from "@/lib/apollo/server";
import { requireAuthenticated } from "@/lib/supabase/auth-status";
import { LEARN_PAGE_LIMIT, LearnNextDueCardsQuery } from "../queries";
import { LearnAddCardSheet } from "./_components/learn-add-card-sheet";
import { LearnSkeleton } from "./_components/learn-skeleton";
import { LearnClient } from "./learn-client";

// Learning sessions are private to each user.
export const metadata: Metadata = {
  title: "Learn",
  robots: { index: false, follow: false },
};

export default async function LearnPage({ params }: { params: Promise<{ cardgroupId: string }> }) {
  // The auth redirect must happen before streaming starts.
  await requireAuthenticated("/login");

  const { cardgroupId } = await params;

  return (
    <main className="flex min-h-0 flex-1 flex-col bg-background">
      <div className="mx-auto flex min-h-0 w-full max-w-5xl flex-1 flex-col p-4">
        <Suspense fallback={<LearnSkeleton />}>
          <LearnContent cardgroupId={cardgroupId} />
        </Suspense>
      </div>
      {/* The add-card drawer must remain available even when the queue is empty. */}
      <LearnAddCardSheet cardgroupId={cardgroupId} />
    </main>
  );
}

// Extra fetches would delay the card text, the largest contentful paint element.
async function LearnContent({ cardgroupId }: { cardgroupId: string }) {
  let cardsData: LearnNextDueCardsQueryType;

  try {
    cardsData = await gqlFetch(LearnNextDueCardsQuery, {
      variables: { cardgroupId, limit: LEARN_PAGE_LIMIT },
      revalidate: 0,
    });
  } catch (err) {
    redirectIfAuthError(err, "/login");
    if (isBadUserInputGraphQLError(err)) {
      redirect("/cardgroups");
    }
    console.error("[learn] gqlFetch failed:", {
      name: err instanceof Error ? err.name : "unknown",
    });
    throw err;
  }

  if (cardsData.me == null) {
    console.warn("[learn] me.learnDisplayMode unavailable; defaulting to FLIP_TO_REVEAL");
  }

  return (
    <LearnClient
      cardgroupId={cardgroupId}
      initialCards={cardsData.learnNextDueCards}
      displayMode={cardsData.me?.learnDisplayMode ?? "FLIP_TO_REVEAL"}
    />
  );
}
