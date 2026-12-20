"use client";

import { useMutation } from "@apollo/client/react";
import { useCallback } from "react";
import { prependMyCardgroupEdge } from "@/features/cardgroups/cache";
import { classifyAndLogAuthOutcome } from "@/lib/apollo/errors";
import type { MutationOutcome } from "@/lib/apollo/mutation-outcome";
import { type CardgroupLimitReached, toCardgroupLimitReached } from "@/lib/cardgroups/quota";
import { ImportMasterCardgroupMutation } from "./documents";

/**
 * Discriminated outcome of an import-master attempt. The catalog client branches
 * on `status`: `success` shows a confirmation and the imported deck appears on
 * `/cardgroups` (the connection cache is updated inside this hook); `not_found`,
 * `limit_reached`, and `rejected` surface a banner; `auth` surfaces a sign-in prompt.
 * The shared cardgroup quota module defines the `CardgroupLimitReached` variant.
 *
 * `not_found` carries no payload: it collapses both "unknown id" and "exists but
 * unpublished", and the backend's `MasterNotFoundError.message` must never reach
 * the user (it could disclose draft existence or echo user input). The client
 * renders its own localized copy, so the server message is intentionally dropped
 * at this boundary rather than threaded through as a dead field.
 *
 * Unlike the sibling `CreateCardgroupOutcome` (which splits `unexpected` from
 * `rejected`), the resolved-but-unparseable and transport-error cases are
 * collapsed into a single `rejected` here, because no catalog caller
 * distinguishes them — both render the same generic error banner.
 *
 * `limit_reached` indicates a non-admin caller already owns the maximum number
 * of cardgroups. Its `limit` and `current` are non-sensitive counts the client
 * interpolates into localized copy. The backend message is dropped.
 *
 * `importMasterCardgroup` currently only emits UNAUTHENTICATED.
 * The caller handles `forbidden` defensively with the sign-in prompt.
 */
export type ImportMasterOutcome = MutationOutcome<
  { cardgroupId: string; cardgroupName: string },
  { status: "not_found" } | CardgroupLimitReached
>;

export type ImportMasterSuccess = Extract<ImportMasterOutcome, { status: "success" }>;

/**
 * Wraps `importMasterCardgroup` and, on success, prepends the new user-owned
 * cardgroup to the `myCardgroupsConnection` cache so it appears on `/cardgroups`
 * without a refetch.
 *
 * No `optimisticResponse`: the mutation can resolve with a typed `MasterNotFoundError`
 * or fail with UNAUTHENTICATED, and Apollo does not consistently roll back optimistic
 * writes for typed GraphQL errors. See .claude/rules/pagination.md.
 */
export function useImportMaster() {
  const [importMaster, { loading }] = useMutation(ImportMasterCardgroupMutation, {
    update(cache, { data }) {
      // Narrow on __typename before touching .cardgroup so a MasterNotFoundError
      // or unknown variant does not mutate the cache.
      if (data?.importMasterCardgroup?.__typename !== "ImportMasterCardgroupSuccess") return;
      prependMyCardgroupEdge(cache, data.importMasterCardgroup.cardgroup);
    },
  });

  const importMasterCardgroup = useCallback(
    async (masterCardgroupId: string): Promise<ImportMasterOutcome> => {
      try {
        const result = await importMaster({ variables: { masterCardgroupId } });
        const payload = result.data?.importMasterCardgroup;
        // Capture typename before narrowing so the unknown-variant branch can log
        // it (TypeScript narrows to `never` after the known cases).
        const typename = payload?.__typename ?? null;
        if (payload?.__typename === "MasterNotFoundError") {
          // The backend message is deliberately discarded (non-disclosure); the
          // client surfaces its own localized copy.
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
        // Null payload, partial-response null bubble, or a future union variant
        // the client was not regenerated against.
        console.warn("[useImportMaster] unexpected importMasterCardgroup payload", { typename });
        return { status: "rejected" };
      } catch (err) {
        // FORBIDDEN / UNAUTHENTICATED → typed auth outcome; otherwise a scoped
        // structured warn (omitting err.message, which may echo user input) and
        // a rejected outcome. The resolved-but-unparseable success-path case
        // above also collapses into `rejected` — no catalog caller distinguishes
        // the two. See lib/apollo/errors classifyAndLogAuthOutcome.
        return classifyAndLogAuthOutcome(err, "useImportMaster", "importMasterCardgroup");
      }
    },
    [importMaster],
  );

  return { importMasterCardgroup, loading };
}
