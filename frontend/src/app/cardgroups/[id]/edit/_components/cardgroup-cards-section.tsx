"use client";

import { Import, Layers, Play, Plus } from "lucide-react";
import Link from "next/link";
import { useTranslations } from "next-intl";
import { type ReactNode, useEffect, useState } from "react";
import { toast } from "sonner";
import { MergeFromCatalogSheet } from "@/app/cardgroups/[id]/edit/_components/merge-from-catalog-sheet";
import { CardsClient } from "@/app/cardgroups/[id]/edit/cards/cards-client";
import { Button } from "@/components/ui/button";
import { SplitButtonMenu } from "@/components/ui/split-button-menu";
import type { CardsByCardgroupConnectionQuery } from "@/generated/graphql";
import { FLAMINGO_EVENT, subscribeFlamingo } from "@/lib/events/flamingo-events";
import { learnPath } from "@/lib/routes";

type Props = {
  cardgroupId: string;
  cardgroupName: string;
  initialConnection: CardsByCardgroupConnectionQuery["cardsByCardgroupConnection"] | null;
  renderPageHeader: (args: { totalCount: number }) => ReactNode;
};

export function CardgroupCardsSection({
  cardgroupId,
  cardgroupName,
  initialConnection,
  renderPageHeader,
}: Props) {
  const learnHref = learnPath(cardgroupId);
  const t = useTranslations("Cardgroups");
  const [mergeOpen, setMergeOpen] = useState(false);
  const onMerge = () => setMergeOpen(true);

  useEffect(() => {
    return subscribeFlamingo(FLAMINGO_EVENT.merge, (detail) => {
      if (detail?.ownerId !== cardgroupId) return;
      setMergeOpen(true);
    });
  }, [cardgroupId]);

  // The render prop avoids a duplicate query for the live count.
  const renderHeader = ({
    totalCount,
    onAddCard,
    onBatchImport,
  }: {
    totalCount: number;
    onAddCard: () => void;
    onBatchImport: () => void;
  }) => (
    <div>
      {renderPageHeader({ totalCount })}
      <div className="mb-3 flex flex-col gap-2 md:flex-row md:items-center md:justify-end md:gap-2">
        <Button asChild variant="brand" className="h-11 w-full px-8 md:h-9 md:w-auto md:px-4">
          <Link href={learnHref}>
            <Play aria-hidden="true" className="h-4 w-4" />
            {t("startLearning")}
          </Link>
        </Button>
        {/* The outline keeps Start learning as the only primary action. */}
        <div className="hidden md:inline-flex">
          <Button
            type="button"
            variant="outline"
            size="sm"
            className="rounded-r-none"
            onClick={onAddCard}
          >
            {t("addCardButton")}
          </Button>
          <SplitButtonMenu
            triggerLabel={t("addMoreOptions")}
            data-testid="cardgroup-add-more-options"
            items={[
              {
                key: "add",
                icon: <Plus aria-hidden="true" className="h-4 w-4" />,
                label: t("addACard"),
                onSelect: onAddCard,
              },
              {
                key: "import",
                icon: <Import aria-hidden="true" className="h-4 w-4" />,
                label: t("batchImport"),
                onSelect: onBatchImport,
                "data-testid": "cardgroup-batch-import-menuitem",
              },
              {
                key: "merge",
                icon: <Layers aria-hidden="true" className="h-4 w-4" />,
                label: t("mergeFromCatalog"),
                onSelect: onMerge,
                "data-testid": "cardgroup-merge-menuitem",
              },
            ]}
          />
        </div>
      </div>
    </div>
  );

  return (
    <>
      <CardsClient
        cardgroupId={cardgroupId}
        cardgroupName={cardgroupName}
        initialConnection={initialConnection}
        sectionHeader={renderHeader}
      />
      <MergeFromCatalogSheet
        open={mergeOpen}
        onOpenChange={setMergeOpen}
        targetCardgroupId={cardgroupId}
        targetCardgroupName={cardgroupName}
        onMerged={({ addedCount, updatedCount }) => {
          toast(t("mergeSuccess", { added: addedCount, updated: updatedCount }));
        }}
      />
    </>
  );
}
