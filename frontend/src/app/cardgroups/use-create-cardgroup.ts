"use client";

import { useMutation } from "@apollo/client/react";
import { useCallback } from "react";
import { prependMyCardgroupEdge } from "@/features/cardgroups/cache";
import { classifyAndLogAuthOutcome } from "@/lib/apollo/errors";
import type {
  MutationOutcome,
  UnexpectedPayload,
  ValidationFailure,
} from "@/lib/apollo/mutation-outcome";
import { type CardgroupLimitReached, toCardgroupLimitReached } from "@/lib/cardgroups/quota";
import { CreateCardgroupMutation } from "./queries";

export type CreateCardgroupOutcome = MutationOutcome<
  { cardgroupId: string },
  ValidationFailure | CardgroupLimitReached | UnexpectedPayload
>;

// Apollo can fail to roll back optimistic writes for typed GraphQL errors.
// See .claude/rules/pagination.md.
export function useCreateCardgroup() {
  const [createCardgroup, { loading }] = useMutation(CreateCardgroupMutation, {
    update(cache, { data }) {
      if (data?.createCardgroup?.__typename !== "CreateCardgroupSuccess") return;
      prependMyCardgroupEdge(cache, data.createCardgroup.cardgroup);
    },
  });

  const create = useCallback(
    async (name: string): Promise<CreateCardgroupOutcome> => {
      try {
        const result = await createCardgroup({ variables: { input: { name } } });
        const payload = result.data?.createCardgroup;
        // TypeScript narrows the payload to never after the known cases.
        const typename = payload?.__typename ?? null;
        if (payload?.__typename === "InputValidationError") {
          return { status: "validation", field: payload.field, message: payload.message };
        }
        if (payload?.__typename === "CardgroupLimitReachedError") {
          return toCardgroupLimitReached(payload);
        }
        if (payload?.__typename === "CreateCardgroupSuccess") {
          return { status: "success", cardgroupId: payload.cardgroup.id };
        }
        console.warn("[useCreateCardgroup] unexpected createCardgroup payload", { typename });
        return { status: "unexpected" };
      } catch (err) {
        // Error messages may echo user input.
        return classifyAndLogAuthOutcome(err, "useCreateCardgroup", "createCardgroup");
      }
    },
    [createCardgroup],
  );

  return { create, loading };
}
