import { useCallback, useEffect, useState } from "react";

export interface UseDebouncedSearchInput {
  delayMs?: number;
}

export interface UseDebouncedSearchResult {
  input: string;
  query: string | null;
  setInput: (next: string) => void;
  clear: () => void;
}

export function useDebouncedSearch(opts?: UseDebouncedSearchInput): UseDebouncedSearchResult {
  const delayMs = opts?.delayMs ?? 300;

  const [input, setInput] = useState<string>("");
  const [query, setQuery] = useState<string | null>(null);

  useEffect(() => {
    const id = setTimeout(() => {
      const trimmed = input.trim();
      setQuery(trimmed !== "" ? trimmed : null);
    }, delayMs);
    return () => {
      clearTimeout(id);
    };
  }, [input, delayMs]);

  const clear = useCallback(() => {
    setInput("");
    setQuery(null);
  }, []);

  return { input, query, setInput, clear };
}
