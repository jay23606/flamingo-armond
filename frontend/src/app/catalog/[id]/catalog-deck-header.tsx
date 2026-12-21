"use client";

import { useTranslations } from "next-intl";
import { CatalogImportButton } from "@/app/catalog/_components/catalog-import-button";
import { DetailPageHeader } from "@/components/nav/detail-page-header";
import type { CatalogMasterDeckQuery } from "@/generated/graphql";

export type CatalogDeck = NonNullable<CatalogMasterDeckQuery["masterCardgroup"]>;

type CatalogDeckHeaderProps = {
  deck: CatalogDeck;
  cardCount: number;
  importing: boolean;
  imported: boolean;
  onImport: (id: string) => void;
};

// Placing Import below the description makes it the primary action.
export function CatalogDeckHeader({
  deck,
  cardCount,
  importing,
  imported,
  onImport,
}: CatalogDeckHeaderProps) {
  const t = useTranslations("Catalog");

  return (
    <DetailPageHeader
      backHref="/catalog"
      backLabel={t("backToCatalog")}
      title={deck.name}
      meta={
        <span className="text-sm text-muted-foreground">
          {t("cardCount", { count: cardCount })}
        </span>
      }
    >
      {deck.description && (
        <div className="mt-2 flex flex-col items-center gap-2">
          <p
            className="max-w-2xl text-center text-sm text-muted-foreground"
            data-testid="catalog-deck-description"
          >
            {deck.description}
          </p>
        </div>
      )}
      <div className="mt-2">
        <CatalogImportButton
          deck={{ id: deck.id }}
          importing={importing}
          imported={imported}
          onImport={onImport}
          testIdPrefix="catalog-deck-import"
          className="w-full"
        />
      </div>
    </DetailPageHeader>
  );
}
