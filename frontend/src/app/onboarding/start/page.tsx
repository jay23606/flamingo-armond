import type { Metadata } from "next";
import { redirect } from "next/navigation";
import type { OnboardingStartQuery as OnboardingStartQueryType } from "@/generated/graphql";
import { redirectIfAuthError } from "@/lib/apollo/graphql-errors";
import { gqlFetch } from "@/lib/apollo/server";
import { isUserOnboarded } from "@/lib/auth/onboarding";
import { LIST_PAGE_SIZE } from "@/lib/pagination/page-size";
import { newCardgroupPath } from "@/lib/routes";
import { requireAuthenticated } from "@/lib/supabase/auth-status";
import { OnboardingStartClient } from "./onboarding-start-client";
import { OnboardingStartQuery } from "./queries";

export const metadata: Metadata = { title: "Get started" };

// This route bypasses AppShell, so it needs its own <main> landmark.
export default async function OnboardingStartPage() {
  await requireAuthenticated("/login");

  let data: OnboardingStartQueryType;
  try {
    data = await gqlFetch(OnboardingStartQuery, {
      variables: { first: LIST_PAGE_SIZE },
      revalidate: 0,
    });
  } catch (err) {
    redirectIfAuthError(err, "/login");
    // gqlFetch messages can contain backend-echoed content. The error name suffices for triage.
    console.error(
      "[onboarding-start] gqlFetch failed:",
      err instanceof Error ? err.name : "unknown",
    );
    throw err;
  }

  if (!isUserOnboarded(data.me)) redirect("/onboarding");

  const catalog = data.masterCatalog;
  if (!catalog) {
    console.error("[onboarding-start] masterCatalog is null — partial response from backend");
    throw new Error("masterCatalog missing from onboarding-start data");
  }
  if (catalog.totalCount === 0) redirect(newCardgroupPath({ welcome: true }));

  const cardgroups = catalog.edges.map((edge) => edge.node);

  return (
    <main>
      <OnboardingStartClient cardgroups={cardgroups} />
    </main>
  );
}
