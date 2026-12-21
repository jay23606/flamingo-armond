import type { ApolloCache } from "@apollo/client";
import {
  MyCardgroupsConnectionDocument,
  type MyCardgroupsConnectionQuery,
} from "@/generated/graphql";
import { prependConnectionEdge } from "@/lib/apollo/connection-cache";
import { CARDGROUPS_DEFAULT_VARS } from "./documents";

type MyCardgroupNode =
  MyCardgroupsConnectionQuery["myCardgroupsConnection"]["edges"][number]["node"];

// The new edge must be visible even without an SSR seed. See .claude/rules/pagination.md.
export function prependMyCardgroupEdge(cache: ApolloCache, node: MyCardgroupNode): void {
  prependConnectionEdge(cache, {
    document: MyCardgroupsConnectionDocument,
    variables: CARDGROUPS_DEFAULT_VARS,
    connectionField: "myCardgroupsConnection",
    edgeTypename: "CardgroupEdge",
    node,
    buildColdConnection: () => ({
      __typename: "CardgroupConnection" as const,
      edges: [{ __typename: "CardgroupEdge" as const, cursor: node.id, node }],
      pageInfo: {
        __typename: "PageInfo" as const,
        hasNextPage: false,
        hasPreviousPage: false,
        startCursor: node.id,
        endCursor: node.id,
      },
      totalCount: 1,
    }),
  });
}
