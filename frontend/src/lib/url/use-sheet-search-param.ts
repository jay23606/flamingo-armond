"use client";

import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useCallback, useMemo } from "react";

// Sentinel edit ids for singleton resources must avoid collisions with real ids on the same surface.
export type SheetState = { mode: "closed" } | { mode: "new" } | { mode: "edit"; id: string };

type OpenSheetState = Exclude<SheetState, { mode: "closed" }>;

type CloseOptions = {
  refresh?: boolean;
};

const SHEET_PARAM_BY_MODE = {
  new: "new",
  edit: "edit",
} as const satisfies Record<Exclude<SheetState["mode"], "closed">, string>;

const SHEET_PARAM_NAMES = Object.values(SHEET_PARAM_BY_MODE);

function buildHref(pathname: string, params: URLSearchParams) {
  const query = params.toString();
  return query ? `${pathname}?${query}` : pathname;
}

function cloneWithoutSheetParams(searchParams: URLSearchParams) {
  const params = new URLSearchParams(searchParams.toString());
  for (const name of SHEET_PARAM_NAMES) {
    params.delete(name);
  }
  return params;
}

export function useSheetSearchParam(): {
  state: SheetState;
  open: (next: OpenSheetState) => void;
  close: (options?: CloseOptions) => void;
} {
  const pathname = usePathname();
  const router = useRouter();
  const searchParams = useSearchParams();

  const state = useMemo<SheetState>(() => {
    if (searchParams.get(SHEET_PARAM_BY_MODE.new) === "true") {
      return { mode: "new" };
    }

    const editId = searchParams.get(SHEET_PARAM_BY_MODE.edit);
    if (editId === "") {
      console.warn("[useSheetSearchParam] ignoring empty ?edit= value");
      return { mode: "closed" };
    }
    if (editId !== null) {
      return { mode: "edit", id: editId };
    }

    return { mode: "closed" };
  }, [searchParams]);

  const open = useCallback(
    (next: OpenSheetState) => {
      const params = cloneWithoutSheetParams(searchParams);

      if (next.mode === "new") {
        params.set(SHEET_PARAM_BY_MODE.new, "true");
      } else {
        if (next.id === "") {
          throw new Error(
            "useSheetSearchParam.open: edit mode requires a non-empty id (got empty string)",
          );
        }
        params.set(SHEET_PARAM_BY_MODE.edit, next.id);
      }

      router.push(buildHref(pathname, params), { scroll: false });
    },
    [pathname, router, searchParams],
  );

  const close = useCallback(
    (options: CloseOptions = {}) => {
      const params = cloneWithoutSheetParams(searchParams);

      router.replace(buildHref(pathname, params), { scroll: false });
      if (options.refresh === true) {
        router.refresh();
      }
    },
    [pathname, router, searchParams],
  );

  return { state, open, close };
}
