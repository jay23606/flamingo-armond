"use client";

import { useMutation } from "@apollo/client/react";
import { useCallback } from "react";
import { prependMyCardgroupEdge } from "@/features/cardgroups/cache";
import { classifyAndLogAuthOutcome } from "@/lib/apollo/errors";
import type { MutationOutcome } from "@/lib/apollo/mutation-outcome";
import { SeedDefaultStartersMutation } from "./queries";

export type SeedDefaultStartersOutcome = MutationOutcome<{ count: number }>;

// Apollo may not roll back optimistic writes on typed errors like UNAUTHENTICATED (see .claude/rules/pagination.md).
export function useSeedDefaultStarters() {
  const [seed, { loading }] = useMutation(SeedDefaultStartersMutation, {
    update(cache, { data }) {
      const cgs = data?.seedDefaultStarterCardgroups?.cardgroups;
      if (!cgs) return;
      for (const cg of cgs) prependMyCardgroupEdge(cache, cg);
    },
  });

  const seedDefaultStarters = useCallback(async (): Promise<SeedDefaultStartersOutcome> => {
    try {
      const result = await seed();
      const cgs = result.data?.seedDefaultStarterCardgroups?.cardgroups;
      if (!cgs) {
        console.warn("[useSeedDefaultStarters] unexpected payload");
        return { status: "rejected" };
      }
      return { status: "success", count: cgs.length };
    } catch (err) {
      return classifyAndLogAuthOutcome(
        err,
        "useSeedDefaultStarters",
        "seedDefaultStarterCardgroups",
      );
    }
  }, [seed]);

  return { seedDefaultStarters, loading };
}
