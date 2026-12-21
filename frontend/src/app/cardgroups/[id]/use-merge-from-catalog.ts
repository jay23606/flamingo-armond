"use client";

import { useApolloClient, useMutation } from "@apollo/client/react";
import { useCallback, useMemo } from "react";
import { cardsDefaultVars } from "@/features/cards/documents";
import {
  CardsByCardgroupConnectionDocument,
  type CardsByCardgroupConnectionQueryVariables,
} from "@/generated/graphql";
import { classifyAndLogAuthOutcome } from "@/lib/apollo/errors";
import type { MutationOutcome } from "@/lib/apollo/mutation-outcome";
import { MergeMasterCardgroupMutation } from "./queries";

export type MergeFromCatalogOutcome = MutationOutcome<
  { addedCount: number; updatedCount: number },
  { status: "not_found" }
>;

// Apollo may not roll back optimistic writes for typed errors like MasterNotFoundError.
export function useMergeFromCatalog(targetCardgroupId: string) {
  const apollo = useApolloClient();
  const refetchVariables = useMemo(() => cardsDefaultVars(targetCardgroupId), [targetCardgroupId]);

  const [mergeMasterCardgroup, { loading }] = useMutation(MergeMasterCardgroupMutation);

  const mergeFromCatalog = useCallback(
    async (masterCardgroupId: string): Promise<MergeFromCatalogOutcome> => {
      try {
        const result = await mergeMasterCardgroup({
          variables: {
            input: {
              masterCardgroupId,
              cardgroupId: targetCardgroupId,
            },
          },
        });
        const payload = result.data?.mergeMasterCardgroup;
        const typename = payload?.__typename ?? null;

        if (payload?.__typename === "MasterNotFoundError") {
          return { status: "not_found" };
        }
        if (payload?.__typename === "MergeMasterCardgroupSuccess") {
          try {
            await apollo.refetchQueries({
              include: [CardsByCardgroupConnectionDocument],
              onQueryUpdated: (observableQuery) => {
                const variables = observableQuery.options.variables as
                  | CardsByCardgroupConnectionQueryVariables
                  | undefined;
                if (!variables || variables.cardgroupId !== refetchVariables.cardgroupId) {
                  return false;
                }
                // Keep the active search filter and page.
                return true;
              },
            });
          } catch (refetchErr) {
            console.warn("[useMergeFromCatalog] refetch after successful merge failed", {
              targetCardgroupId,
              name: refetchErr instanceof Error ? refetchErr.name : "unknown",
            });
          }
          return {
            status: "success",
            addedCount: payload.addedCount,
            updatedCount: payload.updatedCount,
          };
        }

        console.warn("[useMergeFromCatalog] unexpected mergeMasterCardgroup payload", {
          typename,
          targetCardgroupId,
        });
        return { status: "rejected" };
      } catch (err) {
        return classifyAndLogAuthOutcome(err, "useMergeFromCatalog", "mergeMasterCardgroup", {
          targetCardgroupId,
        });
      }
    },
    [apollo, mergeMasterCardgroup, refetchVariables, targetCardgroupId],
  );

  return { mergeFromCatalog, loading };
}
