import { useCallback, useEffect, useState } from "react";
import { dispatchFlamingo, FLAMINGO_EVENT, subscribeFlamingo } from "@/lib/events/flamingo-events";
import { type UseDebouncedSearchResult, useDebouncedSearch } from "./use-debounced-search";

export interface UseHeaderTakeoverSearchResult extends UseDebouncedSearchResult {
  searchOpen: boolean;
  closeSearch: () => void;
}

export function useHeaderTakeoverSearch(opts?: {
  delayMs?: number;
}): UseHeaderTakeoverSearchResult {
  const search = useDebouncedSearch(opts);
  const searchQuery = search.query;
  const [searchOpen, setSearchOpen] = useState(false);

  useEffect(() => {
    return subscribeFlamingo(FLAMINGO_EVENT.openSearch, () => setSearchOpen(true));
  }, []);

  useEffect(() => {
    dispatchFlamingo(FLAMINGO_EVENT.searchState, {
      detail: { active: searchQuery !== null && searchQuery !== "", visible: searchOpen },
    });
  }, [searchQuery, searchOpen]);

  useEffect(() => {
    return () => {
      dispatchFlamingo(FLAMINGO_EVENT.searchState, {
        detail: { active: false, visible: false },
      });
    };
  }, []);

  const closeSearch = useCallback(() => setSearchOpen(false), []);
  return { ...search, searchOpen, closeSearch };
}
