"use client";

import { useMutation } from "@apollo/client/react";
import { useCallback } from "react";
import { classifyAndLogAuthOutcome } from "@/lib/apollo/errors";
import type {
  MutationOutcome,
  UnexpectedPayload,
  ValidationFailure,
} from "@/lib/apollo/mutation-outcome";
import { toLowerLikeGo, trimLikeGo } from "@/schemas/go-text";
import {
  AdminCreateRoleMutation,
  AdminDeleteRoleMutation,
  AdminUpdateRoleMutation,
} from "./queries";

export type CreateRoleOutcome = MutationOutcome<object, ValidationFailure | UnexpectedPayload>;
export type UpdateRoleOutcome = MutationOutcome<
  object,
  { status: "systemRole"; message: string } | ValidationFailure | UnexpectedPayload
>;

function normalizeName(name: string): string {
  return toLowerLikeGo(trimLikeGo(name));
}

// Apollo may not roll back optimistic writes for typed GraphQL errors. See .claude/rules/pagination.md.
export function useRoleMutations() {
  const [runCreate, { loading: creating, reset: resetCreateRole }] =
    useMutation(AdminCreateRoleMutation);
  const [runUpdate, { loading: updating, reset: resetUpdateRole }] =
    useMutation(AdminUpdateRoleMutation);
  const [runDelete, { loading: deleting }] = useMutation(AdminDeleteRoleMutation);

  const createRole = useCallback(
    async (values: { name: string }): Promise<CreateRoleOutcome> => {
      try {
        const result = await runCreate({ variables: { name: normalizeName(values.name) } });
        const payload = result.data?.createRole;
        const typename = payload?.__typename ?? null;
        if (payload?.__typename === "InputValidationError") {
          return { status: "validation", field: payload.field, message: payload.message };
        }
        if (payload?.__typename === "CreateRoleSuccess") {
          return { status: "success" };
        }
        console.warn("[useRoleMutations] unexpected createRole payload", { typename });
        return { status: "unexpected" };
      } catch (err) {
        return classifyAndLogAuthOutcome(err, "useRoleMutations", "createRole");
      }
    },
    [runCreate],
  );

  const updateRole = useCallback(
    async (id: string, values: { name: string }): Promise<UpdateRoleOutcome> => {
      try {
        const result = await runUpdate({ variables: { id, name: normalizeName(values.name) } });
        const payload = result.data?.updateRole;
        const typename = payload?.__typename ?? null;
        if (payload?.__typename === "InputValidationError") {
          return { status: "validation", field: payload.field, message: payload.message };
        }
        if (payload?.__typename === "CannotModifySystemRoleError") {
          return { status: "systemRole", message: payload.message };
        }
        if (payload?.__typename === "UpdateRoleSuccess") {
          return { status: "success" };
        }
        console.warn("[useRoleMutations] unexpected updateRole payload", { typename });
        return { status: "unexpected" };
      } catch (err) {
        return classifyAndLogAuthOutcome(err, "useRoleMutations", "updateRole", {
          roleId: id,
        });
      }
    },
    [runUpdate],
  );

  // The undo handler relies on promise rejection to classify delete failures.
  const deleteRole = useCallback((id: string) => runDelete({ variables: { id } }), [runDelete]);

  return {
    createRole,
    updateRole,
    deleteRole,
    creating,
    updating,
    deleting,
    resetCreateRole,
    resetUpdateRole,
  };
}
