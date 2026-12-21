"use client";

import type { OperationVariables, TypedDocumentNode } from "@apollo/client";
import { useCallback, useMemo } from "react";
import { getBackendErrorBanner } from "@/lib/apollo/errors";
import { EMPTY_PAGE_INFO } from "@/lib/pagination/empty-page-info";
import { makeMergeConnection } from "@/lib/pagination/make-merge-connection";
import type { ConnectionShape, EdgeOf, PageInfoLike, PageInfoOf } from "@/lib/pagination/types";
import {
  type UseConnectionPaginationResult,
  useConnectionPagination,
} from "@/lib/pagination/use-connection-pagination";
import { useSeedConnectionCache } from "@/lib/pagination/use-seed-connection-cache";

type CardsConnectionVariables = OperationVariables & {
  // GraphQL ID input scalars allow both strings and numbers.
  after?: string | number | null;
  search?: string | null;
  withTotalCount?: boolean;
};

export interface EntityCardsConnectionConfig<
  TData,
  TVars extends CardsConnectionVariables,
  TConnKey extends keyof TData,
> {
  document: TypedDocumentNode<TData, TVars>;
  connectionField: TConnKey;
  defaultVars: (ownerId: string) => TVars;
  logScope: string;
  // Back navigation can supply a stale server page that would overwrite cached additions and deletions.
  seedMode: "replace" | "fill";
}

export function defineEntityCardsConnectionConfig<
  TData,
  TVars extends CardsConnectionVariables,
  TConnKey extends keyof TData,
>(
  config: EntityCardsConnectionConfig<TData, TVars, TConnKey>,
): EntityCardsConnectionConfig<TData, TVars, TConnKey> {
  return config;
}

export interface UseEntityCardsConnectionInput<TConnection> {
  ownerId: string;
  searchQuery: string | null;
  initialConnection: TConnection | null;
  // Localize errors in the listed entity's namespace per .claude/rules/pagination.md.
  fetchMoreErrorMessage: string;
}

export function useEntityCardsConnection<
  TData,
  TVars extends CardsConnectionVariables,
  TConnKey extends keyof TData,
>(
  config: EntityCardsConnectionConfig<TData, TVars, TConnKey>,
  input: UseEntityCardsConnectionInput<TData[TConnKey]>,
): UseConnectionPaginationResult<
  TData,
  EdgeOf<TData[TConnKey]>,
  PageInfoOf<TData[TConnKey]>,
  TVars
> {
  type TEdge = EdgeOf<TData[TConnKey]>;
  type TPageInfo = PageInfoOf<TData[TConnKey]>;

  const { document, connectionField, defaultVars, logScope } = config;
  const { ownerId, searchQuery, initialConnection, fetchMoreErrorMessage } = input;

  // Unfiltered variables must match the SSR seed's cache key exactly.
  const variables = useMemo<TVars>(
    () =>
      searchQuery === null
        ? defaultVars(ownerId)
        : ({ ...defaultVars(ownerId), search: searchQuery } as TVars),
    [defaultVars, ownerId, searchQuery],
  );

  const buildFetchMoreVariables = useCallback(
    (endCursor: string | null, search: string | null): TVars =>
      ({ ...defaultVars(ownerId), after: endCursor, search, withTotalCount: false }) as TVars,
    [defaultVars, ownerId],
  );

  const mergeConnection = useMemo(
    () => makeMergeConnection<TData>(connectionField),
    [connectionField],
  );

  useSeedConnectionCache({
    document,
    variables: defaultVars(ownerId),
    data: { [connectionField]: initialConnection },
    mode: config.seedMode,
  });

  return useConnectionPagination<TData, TVars, TEdge, TPageInfo & PageInfoLike>({
    document,
    variables,
    searchQuery,
    selectConnection: (data) =>
      data == null
        ? undefined
        : (data[connectionField] as unknown as ConnectionShape<TEdge, TPageInfo & PageInfoLike>),
    buildFetchMoreVariables,
    mergeConnection,
    initial: (initialConnection ?? {
      edges: [],
      pageInfo: EMPTY_PAGE_INFO,
      totalCount: 0,
    }) as unknown as ConnectionShape<TEdge, TPageInfo & PageInfoLike>,
    resolveFetchMoreError: (err) => getBackendErrorBanner(err) ?? fetchMoreErrorMessage,
    logScope,
  });
}
