"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { CatalogDeckFieldsFragment } from "@/features/catalog/documents";
import { type FragmentType, useFragment } from "@/generated/fragment-masking";
import { catalogDeckPath } from "@/lib/routes";

export type CatalogListItemProps = {
  node: FragmentType<typeof CatalogDeckFieldsFragment>;
};

// The ja-JP end-to-end tests need a selector independent of translated text.
export function CatalogListItem({ node }: CatalogListItemProps) {
  const t = useTranslations("Catalog");
  const deck = useFragment(CatalogDeckFieldsFragment, node);

  return (
    <li>
      <Link
        href={catalogDeckPath(deck.id)}
        data-testid={`catalog-row-${deck.id}`}
        aria-label={t("viewDeckAriaLabel", { name: deck.name })}
        className="group block rounded-md border border-border p-4 transition-[box-shadow,transform,background-color] duration-150 ease-out hover:-translate-y-0.5 hover:bg-accent hover:shadow-md motion-reduce:transition-none motion-reduce:hover:translate-y-0 sm:py-3"
      >
        <div className="flex items-baseline gap-3">
          <h3 className="min-w-0 flex-1 truncate text-[15px] font-semibold leading-[1.3] tracking-[-0.01em] text-foreground">
            {deck.name}
          </h3>
          <span className="shrink-0 whitespace-nowrap">
            <span className="text-sm font-semibold tabular-nums text-foreground">
              {t("cardCountStat", { count: deck.cardCount })}
            </span>{" "}
            <span className="text-[10px] text-muted-foreground">
              {t("unitCards", { count: deck.cardCount })}
            </span>
          </span>
        </div>

        <div className="mt-1.5 flex items-center justify-end gap-2">
          <span
            aria-hidden="true"
            className="shrink-0 text-border transition-transform duration-150 ease-out group-hover:translate-x-0.5 motion-reduce:transition-none motion-reduce:group-hover:translate-x-0"
          >
            ›
          </span>
        </div>

        {/* Keep the description in the DOM for screen readers even when collapsed. */}
        {deck.description?.trim() && (
          <div className="grid grid-rows-[0fr] opacity-0 transition-[grid-template-rows,opacity] duration-200 ease-out group-hover:grid-rows-[1fr] group-hover:opacity-100 group-focus-within:grid-rows-[1fr] group-focus-within:opacity-100 motion-reduce:transition-none">
            <div className="overflow-hidden">
              <p
                data-testid={`catalog-row-desc-${deck.id}`}
                className="mt-1.5 line-clamp-1 text-[11px] leading-[1.5] text-muted-foreground"
              >
                {deck.description}
              </p>
            </div>
          </div>
        )}
      </Link>
    </li>
  );
}
