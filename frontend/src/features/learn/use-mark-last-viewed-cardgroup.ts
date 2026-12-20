import { useApolloClient } from "@apollo/client/react";
import { useCallback, useEffect, useRef } from "react";
import { liftGraphQLCodes } from "@/lib/apollo/graphql-errors";
import { LastViewedCardgroupFieldsFragment, SetLastViewedCardgroupMutation } from "./documents";

export function useSetLastViewedCardgroup(logScope: string): (cardgroupId: string) => void {
  // The client API keeps cache writes independent of renders and limits effect dependencies.
  // Apollo Client v3 may fail to roll back optimistic writes on typed errors. See .claude/rules/pagination.md.
  const client = useApolloClient();

  return useCallback(
    (cardgroupId: string) => {
      void client
        .mutate({
          mutation: SetLastViewedCardgroupMutation,
          variables: { cardgroupId },
          update: (cache, { data }) => {
            const payload = data?.setLastViewedCardgroup;
            if (payload?.__typename !== "SetLastViewedCardgroupSuccess") return;
            cache.writeFragment({
              id: cache.identify({
                __typename: "User",
                id: payload.user.id,
              }),
              fragment: LastViewedCardgroupFieldsFragment,
              data: {
                __typename: "User",
                lastViewedCardgroup: payload.user.lastViewedCardgroup,
              },
            });
          },
        })
        .then((result) => {
          const payload = result.data?.setLastViewedCardgroup;
          if (!payload) {
            console.warn(`${logScope} setLastViewedCardgroup returned null payload`);
            return;
          }
          if (payload.__typename !== "SetLastViewedCardgroupSuccess") {
            console.warn(`${logScope} setLastViewedCardgroup non-success variant`, {
              typename: payload.__typename,
            });
          }
        })
        .catch((err) => {
          // Backend error messages may echo user input.
          console.warn(`${logScope} setLastViewedCardgroup failed`, {
            cardgroupId,
            name: err instanceof Error ? err.name : "unknown",
            codes: liftGraphQLCodes(err),
          });
        });
    },
    [client, logScope],
  );
}

export function useMarkLastViewedCardgroup(cardgroupId: string, logScope: string): void {
  // Checking the current value would add a query to the LCP critical path.
  // Async state updates could allow duplicate mutations under Strict Mode.
  const setLastViewedCardgroup = useSetLastViewedCardgroup(logScope);
  const lastDispatchedRef = useRef<string | null>(null);
  useEffect(() => {
    if (lastDispatchedRef.current === cardgroupId) return;
    lastDispatchedRef.current = cardgroupId;
    setLastViewedCardgroup(cardgroupId);
  }, [cardgroupId, setLastViewedCardgroup]);
}
