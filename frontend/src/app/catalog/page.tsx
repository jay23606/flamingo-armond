import type { Metadata } from "next";
import { Suspense } from "react";
import { CATALOG_DEFAULT_VARS, MasterCatalogQuery } from "@/features/catalog/documents";
import type { MasterCatalogQuery as MasterCatalogQueryType } from "@/generated/graphql";
import { redirectIfAuthError } from "@/lib/apollo/graphql-errors";
import { gqlFetch } from "@/lib/apollo/server";
import { requireAuthenticated } from "@/lib/supabase/auth-status";
import { CatalogSkeleton } from "./_components/catalog-skeleton";
import CatalogClient from "./catalog-client";

export const metadata: Metadata = { title: "Catalog" };

export default async function CatalogPage() {
  // Redirecting inside Suspense would briefly show the skeleton before login.
  await requireAuthenticated("/login");

  return (
    <Suspense fallback={<CatalogSkeleton />}>
      <CatalogContent />
    </Suspense>
  );
}

// A named export lets the RSC test bypass React's Suspense renderer.
export async function CatalogContent() {
  let data: MasterCatalogQueryType;
  try {
    data = await gqlFetch(MasterCatalogQuery, {
      variables: CATALOG_DEFAULT_VARS,
      revalidate: 0,
    });
  } catch (err) {
    redirectIfAuthError(err, "/login");
    console.error("[catalog] gqlFetch failed:", {
      name: err instanceof Error ? err.name : "unknown",
    });
    throw err;
  }

  const initialConnection = data.masterCatalog;
  if (!initialConnection) {
    console.error("[catalog] masterCatalog is null — partial response from backend");
    throw new Error("masterCatalog missing from catalog data");
  }

  return <CatalogClient initialConnection={initialConnection} />;
}
