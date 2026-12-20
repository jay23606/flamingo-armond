"use client";

import { useMutation } from "@apollo/client/react";
import { useCallback } from "react";
import { prependMyCardgroupEdge } from "@/features/cardgroups/cache";
import { classifyAndLogAuthOutcome } from "@/lib/apollo/errors";
import type { MutationOutcome } from "@/lib/apollo/mutation-outcome";
import { type CardgroupLimitReached, toCardgroupLimitReached } from "@/lib/cardgroups/quota";
import { ImportMasterCardgroupMutation } from "./documents";

// MasterNotFoundError.message could reveal a draft or echo user input. Never expose it.
export type ImportMasterOutcome = MutationOutcome<
  { cardgroupId: string; cardgroupName: string },
  { status: "not_found" } | CardgroupLimitReached
>;

export type ImportMasterSuccess = Extract<ImportMasterOutcome, { status: "success" }>;

// Apollo may fail to roll back optimistic writes for typed errors. See .claude/rules/pagination.md.
export function useImportMaster() {
  const [importMaster, { loading }] = useMutation(ImportMasterCardgroupMutation, {
    update(cache, { data }) {
      if (data?.importMasterCardgroup?.__typename !== "ImportMasterCardgroupSuccess") return;
      prependMyCardgroupEdge(cache, data.importMasterCardgroup.cardgroup);
    },
  });

  const importMasterCardgroup = useCallback(
    async (masterCardgroupId: string): Promise<ImportMasterOutcome> => {
      try {
        const result = await importMaster({ variables: { masterCardgroupId } });
        const payload = result.data?.importMasterCardgroup;
        // Capture __typename for logging before TypeScript narrows the payload to never.
        const typename = payload?.__typename ?? null;
        if (payload?.__typename === "MasterNotFoundError") {
          return { status: "not_found" };
        }
        if (payload?.__typename === "CardgroupLimitReachedError") {
          return toCardgroupLimitReached(payload);
        }
        if (payload?.__typename === "ImportMasterCardgroupSuccess") {
          return {
            status: "success",
            cardgroupId: payload.cardgroup.id,
            cardgroupName: payload.cardgroup.name,
          };
        }
        console.warn("[useImportMaster] unexpected importMasterCardgroup payload", { typename });
        return { status: "rejected" };
      } catch (err) {
        // Avoid logging err.message because it may echo user input.
        return classifyAndLogAuthOutcome(err, "useImportMaster", "importMasterCardgroup");
      }
    },
    [importMaster],
  );

  return { importMasterCardgroup, loading };
}
