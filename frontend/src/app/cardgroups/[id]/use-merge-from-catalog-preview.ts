"use client";

import { useLazyQuery } from "@apollo/client/react";
import { useCallback } from "react";
import { classifyAndLogAuthOutcome } from "@/lib/apollo/errors";
import { MergeMasterCardgroupPreviewQuery } from "./queries";
import type { MergeFromCatalogOutcome } from "./use-merge-from-catalog";

// Apollo v4 useLazyQuery can resolve with result.error on transport failure.
export function useMergeFromCatalogPreview(targetCardgroupId: string) {
  const [runPreview, { loading }] = useLazyQuery(MergeMasterCardgroupPreviewQuery, {
    fetchPolicy: "network-only",
  });

  const previewMerge = useCallback(
    async (masterCardgroupId: string): Promise<MergeFromCatalogOutcome> => {
      try {
        const result = await runPreview({
          variables: { input: { masterCardgroupId, cardgroupId: targetCardgroupId } },
        });
        const payload = result.data?.mergeMasterCardgroupPreview;
        const typename = payload?.__typename ?? null;
        if (payload?.__typename === "MasterNotFoundError") {
          return { status: "not_found" };
        }
        if (payload?.__typename === "MergeMasterCardgroupPreview") {
          return {
            status: "success",
            addedCount: payload.addedCount,
            updatedCount: payload.updatedCount,
          };
        }
        if (result.error) {
          return classifyAndLogAuthOutcome(
            result.error,
            "useMergeFromCatalogPreview",
            "mergeMasterCardgroupPreview",
            { targetCardgroupId },
          );
        }
        console.warn("[useMergeFromCatalogPreview] unexpected preview payload", {
          typename,
          targetCardgroupId,
        });
        return { status: "rejected" };
      } catch (err) {
        return classifyAndLogAuthOutcome(
          err,
          "useMergeFromCatalogPreview",
          "mergeMasterCardgroupPreview",
          { targetCardgroupId },
        );
      }
    },
    [runPreview, targetCardgroupId],
  );

  return { previewMerge, loading };
}
