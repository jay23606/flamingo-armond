"use client";

import { Input } from "@/components/ui/input";
import type { useHeaderTakeoverSearch } from "@/hooks/use-header-takeover-search";

interface AdminListSearchProps {
  search: ReturnType<typeof useHeaderTakeoverSearch>;
  placeholder: string;
  ariaLabel: string;
}

export function AdminListSearch({ search, placeholder, ariaLabel }: AdminListSearchProps) {
  return (
    <div className="hidden md:block">
      <Input
        type="search"
        placeholder={placeholder}
        value={search.input}
        onChange={(e) => search.setInput(e.target.value)}
        aria-label={ariaLabel}
      />
    </div>
  );
}
