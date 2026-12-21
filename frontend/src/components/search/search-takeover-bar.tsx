"use client";

import { ArrowLeft, X } from "lucide-react";
import { useTranslations } from "next-intl";
import { useEffect, useRef } from "react";
import { SearchInput } from "@/components/search/search-input";

interface SearchTakeoverBarProps {
  open: boolean;
  value: string;
  onChange: (value: string) => void;
  onClear: () => void;
  onClose: () => void;
  placeholder: string;
  ariaLabel: string;
}

export function SearchTakeoverBar({
  open,
  value,
  onChange,
  onClear,
  onClose,
  placeholder,
  ariaLabel,
}: SearchTakeoverBarProps) {
  const t = useTranslations("Search");
  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (open) inputRef.current?.focus();
  }, [open]);

  // Listen on window so Escape still works after focus leaves the input.
  useEffect(() => {
    if (!open) return;
    function onKeyDown(e: KeyboardEvent) {
      if (e.key === "Escape") onClose();
    }
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [open, onClose]);

  if (!open) return null;

  return (
    // biome-ignore lint/a11y/useSemanticElements: the <search> element is not yet mapped to role "search" by the installed aria-query, breaking getByRole("search") in vitest; role="search" on a div is a valid ARIA landmark.
    <div
      role="search"
      data-testid="search-takeover"
      className="fixed inset-x-0 top-0 z-50 flex h-18 items-center gap-2 border-b bg-background px-3 md:hidden motion-safe:animate-in motion-safe:fade-in motion-safe:slide-in-from-top-2 motion-safe:duration-200"
    >
      <button
        type="button"
        onClick={onClose}
        aria-label={t("back")}
        data-testid="search-takeover-close"
        className="rounded-md p-2 hover:bg-accent focus:outline-none focus:ring-2 focus:ring-ring"
      >
        <ArrowLeft className="h-5 w-5" aria-hidden="true" />
      </button>
      <div className="flex-1">
        <SearchInput
          icon
          ref={inputRef}
          value={value}
          onChange={(e) => onChange(e.target.value)}
          placeholder={placeholder}
          aria-label={ariaLabel}
          data-testid="search-takeover-input"
          className="py-2.5"
        />
      </div>
      {value !== "" && (
        <button
          type="button"
          onClick={onClear}
          aria-label={t("clear")}
          className="rounded-md p-2 hover:bg-accent focus:outline-none focus:ring-2 focus:ring-ring"
        >
          <X className="h-5 w-5" aria-hidden="true" />
        </button>
      )}
    </div>
  );
}
