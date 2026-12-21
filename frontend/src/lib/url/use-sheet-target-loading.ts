"use client";

// Before the lazy query effect runs, Apollo reports loading as false, which can flash the not-found branch.
// Switching sheet ids mid-flight can briefly expose the wrong target.
export type SheetTargetQueryState = {
  called: boolean;
  // Generated query types make variables partial before the first query execution.
  variables: { id?: string | number } | undefined;
  loading: boolean;
};

export type SheetTargetLoading = {
  matchesSheet: boolean;
  loading: boolean;
};

export function useSheetTargetLoading(
  id: string | null,
  query: SheetTargetQueryState,
): SheetTargetLoading {
  const matchesSheet = id !== null && query.variables?.id === id;
  const loading = query.loading || (id !== null && (!query.called || !matchesSheet));
  return { matchesSheet, loading };
}
