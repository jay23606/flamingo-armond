"use client";

import type { ErrorLike, TypedDocumentNode } from "@apollo/client";
import { useLazyQuery } from "@apollo/client/react";
import { useCallback, useEffect } from "react";
import { liftGraphQLCodes } from "@/lib/apollo/graphql-errors";
import { useSheetTargetLoading } from "./use-sheet-target-loading";

export interface UseSheetEditTargetInput<TData, TTarget> {
  editId: string | null;
  document: TypedDocumentNode<TData, { id: string }>;
  fetchPolicy: "network-only" | "no-cache";
  select: (data: TData) => TTarget | null | undefined;
  logScope: string;
}

export interface SheetEditTarget<TTarget> {
  target: TTarget | null;
  loading: boolean;
  error: ErrorLike | undefined;
  reload: () => void;
}

export function useSheetEditTarget<TData, TTarget>({
  editId,
  document,
  fetchPolicy,
  select,
  logScope,
}: UseSheetEditTargetInput<TData, TTarget>): SheetEditTarget<TTarget> {
  const [load, query] = useLazyQuery(document, {
    fetchPolicy,
    notifyOnNetworkStatusChange: true,
  });
  const { matchesSheet, loading } = useSheetTargetLoading(editId, query);

  const reload = useCallback(() => {
    if (editId === null) return;
    void load({ variables: { id: editId } }).catch((err: unknown) => {
      console.warn(`${logScope} load edit target rejected`, {
        id: editId,
        name: err instanceof Error ? err.name : "unknown",
        codes: liftGraphQLCodes(err),
      });
    });
  }, [editId, load, logScope]);

  useEffect(() => {
    reload();
  }, [reload]);

  return {
    target: matchesSheet && query.data !== undefined ? (select(query.data) ?? null) : null,
    loading: editId !== null && loading,
    error: matchesSheet ? query.error : undefined,
    reload,
  };
}
