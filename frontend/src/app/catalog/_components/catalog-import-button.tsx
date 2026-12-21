"use client";

import { Check, Download } from "lucide-react";
import { useTranslations } from "next-intl";
import { Button } from "@/components/ui/button";

export type CatalogImportButtonProps = {
  deck: { id: string };
  importing: boolean;
  imported: boolean;
  onImport: (id: string) => void;
  testIdPrefix?: string;
  className?: string;
};

// Test IDs keep selectors independent of translated copy.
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
