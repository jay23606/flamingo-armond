"use client";

import { useApolloClient, useMutation } from "@apollo/client/react";
import { useCallback } from "react";
import { removeConnectionEdgeAcrossVariants } from "@/lib/apollo/connection-cache";
import { AdminDeleteUserMutation } from "./queries";

// A typed outcome would discard the error details needed for the auth banner.
// Apollo may fail to roll back optimistic writes on typed GraphQL errors such as FORBIDDEN.
export function useAdminUserMutations() {
  const apolloClient = useApolloClient();
  const [runDeleteUser] = useMutation(AdminDeleteUserMutation);

  const deleteUser = useCallback(
    async (id: string): Promise<void> => {
      const result = await runDeleteUser({ variables: { id } });
      if (!result.data?.adminDeleteUser) {
        throw new Error("adminDeleteUser returned false");
      }
      removeConnectionEdgeAcrossVariants(apolloClient.cache, {
        connectionField: "users",
        entityTypename: "User",
        id,
      });
    },
    [apolloClient, runDeleteUser],
  );

  return { deleteUser };
}
