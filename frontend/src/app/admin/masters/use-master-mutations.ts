"use client";

import { useApolloClient, useMutation } from "@apollo/client/react";
import { useCallback } from "react";
import {
  prependConnectionEdge,
  removeConnectionEdgeAcrossVariants,
} from "@/lib/apollo/connection-cache";
import { classifyAndLogAuthOutcome } from "@/lib/apollo/errors";
import type {
  MutationOutcome,
  UnexpectedPayload,
  ValidationFailure,
} from "@/lib/apollo/mutation-outcome";
import type { MasterFormValues } from "./admin-master-form";
import {
  ADMIN_MASTERS_DEFAULT_VARS,
  AdminCreateMasterMutation,
  AdminDeleteMasterMutation,
  AdminMastersQuery,
  AdminPublishMasterMutation,
  AdminUnpublishMasterMutation,
  AdminUpdateMasterMutation,
} from "./queries";

export type CreateMasterOutcome = MutationOutcome<
  { id: string },
  ValidationFailure | UnexpectedPayload
>;
export type UpdateMasterOutcome = MutationOutcome<object, ValidationFailure | UnexpectedPayload>;
export type DeleteMasterOutcome = MutationOutcome;
export type PublishMasterOutcome = MutationOutcome<object, { status: "empty" } | UnexpectedPayload>;
export type UnpublishMasterOutcome = MutationOutcome<object, UnexpectedPayload>;

/**
 * Owns the five admin-masters mutations and their Apollo cache writes. The client
 * maps the returned typed outcomes to toast copy, sheet navigation, and validation
 * state. Mirrors the thin-outcome-hook shape of `useCreateCardgroup` /
 * `useImportMaster`.
 *
 * No `optimisticResponse`: typed errors (InputValidationError, FORBIDDEN) can fail
 * these mutations and Apollo does not reliably roll back optimistic writes for
 * typed GraphQL errors — see .claude/rules/pagination.md.
 */
export function useMasterMutations() {
  const apolloClient = useApolloClient();

  const [runCreate, { loading: creating, reset: resetCreate }] = useMutation(
    AdminCreateMasterMutation,
    {
      update(cache, { data }) {
        // Narrow before touching .master so a validation/unknown variant cannot
        // mutate the cache.
        if (data?.adminCreateMasterCardgroup?.__typename !== "CreateMasterCardgroupSuccess") return;
        const created = data.adminCreateMasterCardgroup.master;
        // Write the search=null variant only; ADMIN_MASTERS_DEFAULT_VARS keeps the key
        // in sync with the unfiltered list query. The shared helper
        // handles the warm-prepend / cold-seed branches and adds a node.id dedup
        // guard. See .claude/rules/pagination.md.
        prependConnectionEdge(cache, {
          document: AdminMastersQuery,
          variables: ADMIN_MASTERS_DEFAULT_VARS,
          connectionField: "adminMasters",
          edgeTypename: "MasterCatalogEdge",
          node: created,
          buildColdConnection: () => ({
            __typename: "MasterCatalogConnection" as const,
            edges: [
              { __typename: "MasterCatalogEdge" as const, cursor: created.id, node: created },
            ],
            pageInfo: {
              __typename: "PageInfo" as const,
              hasNextPage: false,
              hasPreviousPage: false,
              startCursor: created.id,
              endCursor: created.id,
            },
            totalCount: 1,
          }),
        });
      },
    },
  );
  const [runUpdate, { loading: updating, reset: resetUpdate }] =
    useMutation(AdminUpdateMasterMutation);
  const [runDelete] = useMutation(AdminDeleteMasterMutation);
  const [runPublish] = useMutation(AdminPublishMasterMutation);
  const [runUnpublish] = useMutation(AdminUnpublishMasterMutation);

  const createMaster = useCallback(
    async (values: MasterFormValues): Promise<CreateMasterOutcome> => {
      try {
        const result = await runCreate({ variables: { input: values } });
        const payload = result.data?.adminCreateMasterCardgroup;
        const typename = payload?.__typename ?? null;
        if (payload?.__typename === "InputValidationError") {
          return { status: "validation", field: payload.field, message: payload.message };
        }
        if (payload?.__typename === "CreateMasterCardgroupSuccess") {
          return { status: "success", id: payload.master.id };
        }
        console.warn("[useMasterMutations] unexpected createMaster payload", { typename });
        return { status: "unexpected" };
      } catch (err) {
        return classifyAndLogAuthOutcome(err, "useMasterMutations", "createMaster");
      }
    },
    [runCreate],
  );

  const updateMaster = useCallback(
    async (id: string, values: MasterFormValues): Promise<UpdateMasterOutcome> => {
      try {
        const result = await runUpdate({ variables: { id, input: values } });
        const payload = result.data?.adminUpdateMasterCardgroup;
        const typename = payload?.__typename ?? null;
        if (payload?.__typename === "InputValidationError") {
          return { status: "validation", field: payload.field, message: payload.message };
        }
        if (payload?.__typename === "UpdateMasterCardgroupSuccess") {
          return { status: "success" };
        }
        console.warn("[useMasterMutations] unexpected updateMaster payload", { typename });
        return { status: "unexpected" };
      } catch (err) {
        return classifyAndLogAuthOutcome(err, "useMasterMutations", "updateMaster", {
          masterId: id,
        });
      }
    },
    [runUpdate],
  );

  const deleteMaster = useCallback(
    async (id: string): Promise<DeleteMasterOutcome> => {
      try {
        const result = await runDelete({ variables: { id } });
        if (!result.data?.adminDeleteMasterCardgroup) {
          console.warn("[useMasterMutations] deleteMaster returned false", { masterId: id });
          return { status: "rejected" };
        }
        removeConnectionEdgeAcrossVariants(apolloClient.cache, {
          connectionField: "adminMasters",
          entityTypename: "MasterCardgroup",
          id,
        });
        return { status: "success" };
      } catch (err) {
        return classifyAndLogAuthOutcome(err, "useMasterMutations", "deleteMaster", {
          masterId: id,
        });
      }
    },
    [apolloClient, runDelete],
  );

  const publishMaster = useCallback(
    async (id: string): Promise<PublishMasterOutcome> => {
      try {
        const result = await runPublish({ variables: { id } });
        const payload = result.data?.adminPublishMasterCardgroup;
        const typename = payload?.__typename ?? null;
        if (payload?.__typename === "PublishMasterCardgroupSuccess") {
          return { status: "success" };
        }
        if (payload?.__typename === "MasterCardgroupEmptyError") {
          return { status: "empty" };
        }
        console.warn("[useMasterMutations] unexpected publishMaster payload", {
          masterId: id,
          typename,
        });
        return { status: "unexpected" };
      } catch (err) {
        return classifyAndLogAuthOutcome(err, "useMasterMutations", "publishMaster", {
          masterId: id,
        });
      }
    },
    [runPublish],
  );

  const unpublishMaster = useCallback(
    async (id: string): Promise<UnpublishMasterOutcome> => {
      try {
        const result = await runUnpublish({ variables: { id } });
        if (!result.data?.adminUnpublishMasterCardgroup) {
          console.warn("[useMasterMutations] unpublishMaster returned null payload", {
            masterId: id,
          });
          return { status: "unexpected" };
        }
        return { status: "success" };
      } catch (err) {
        return classifyAndLogAuthOutcome(err, "useMasterMutations", "unpublishMaster", {
          masterId: id,
        });
      }
    },
    [runUnpublish],
  );

  return {
    createMaster,
    updateMaster,
    deleteMaster,
    publishMaster,
    unpublishMaster,
    creating,
    updating,
    resetCreate,
    resetUpdate,
  };
}
