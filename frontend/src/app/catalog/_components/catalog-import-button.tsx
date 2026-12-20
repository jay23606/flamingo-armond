"use client";

import { Check, Download } from "lucide-react";
import { useTranslations } from "next-intl";
import { Button } from "@/components/ui/button";

export type CatalogImportButtonProps = {
  /** The deck to import — only `id` is read (the click-handler arg and the `data-testid` suffix). */
  deck: { id: string };
  /** True while this cardgroup's import mutation is in flight. */
  importing: boolean;
  /** True once this cardgroup has been imported in the current session. */
  imported: boolean;
  onImport: (id: string) => void;
  /** Optional `data-testid` prefix on the Import button. Defaults to `"catalog-import"`. */
  testIdPrefix?: string;
  /**
   * Layout class passthrough merged onto the rendered `Button` (e.g. `w-full` on the
   * deck-detail header). `Button` merges it with its variant classes via `cn`.
   */
  className?: string;
};

/**
 * The Import CTA on the /catalog deck-detail header (`CatalogDeckHeader`): imported / in-flight /
 * idle rendering. `data-testid` is `{testIdPrefix}-{id}` (default prefix `catalog-import`; the
 * header passes `catalog-deck-import`) so tests select it without depending on translated copy.
 * Invariant: `importing` and `imported` are never both true; if they are, imported (done) wins.
 */
export function CatalogImportButton({
  deck,
  importing,
  imported,
  onImport,
  testIdPrefix,
  className,
}: CatalogImportButtonProps) {
  const t = useTranslations("Catalog");

  const idPrefix = testIdPrefix ?? "catalog-import";

  return (
    <Button
      type="button"
      variant={imported ? "outline" : "brand"}
      onClick={() => onImport(deck.id)}
      disabled={importing || imported}
      data-testid={`${idPrefix}-${deck.id}`}
      className={className}
    >
      {imported ? (
        <>
          <Check aria-hidden="true" className="h-4 w-4" />
          <span className="break-keep">{t("imported")}</span>
        </>
      ) : (
        <>
          <Download aria-hidden="true" className="h-4 w-4" />
          <span className="break-keep">{importing ? t("importing") : t("import")}</span>
        </>
      )}
    </Button>
  );
}
