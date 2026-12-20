"use client";

import { useTranslations } from "next-intl";
import type { ReactNode } from "react";
import { CardListScreen, type SectionHeaderArgs } from "@/components/cardgroups/card-list-screen";
import type { AdminMasterCardsConnectionQuery } from "@/generated/graphql";
import { useHeaderTakeoverSearch } from "@/hooks/use-header-takeover-search";
import { type AddMasterCardDetail, FLAMINGO_EVENT } from "@/lib/events/flamingo-events";
import { MasterBatchImportForm } from "./master-batch-import-form";
import { useMasterCardMutations } from "./use-master-card-mutations";
import { useMasterCardsConnection } from "./use-master-cards-connection";

type Props = {
  masterId: string;
  deckName: string;
  initialConnection: AdminMasterCardsConnectionQuery["adminMasterCardsConnection"] | null;
  /**
   * Renders the page-level header above the search box with the live
   * `totalCount` (sourced from the Apollo cache, kept in sync with
   * create/delete/fetchMore) and the add-card and batch-import openers.
   */
  sectionHeader: (args: SectionHeaderArgs) => ReactNode;
};

export function MasterCardsClient({ masterId, deckName, initialConnection, sectionHeader }: Props) {
  const t = useTranslations("Cards");
  const search = useHeaderTakeoverSearch();

  const connection = useMasterCardsConnection({
    masterId,
    searchQuery: search.query,
    initialConnection,
    fetchMoreErrorMessage: t("fetchMoreFailed"),
  });

  const mutations = useMasterCardMutations({ masterId, queryVariables: connection.queryVariables });

  return (
    <CardListScreen
      search={search}
      connection={connection}
      mutations={mutations}
      ownerId={masterId}
      addCardEvent={{
        name: FLAMINGO_EVENT.addMasterCard,
        matches: (detail) => (detail as AddMasterCardDetail | undefined)?.masterId === masterId,
      }}
      bulkDeleteLog={{ scope: "[MasterCardsClient]", ownerKey: "masterId" }}
      sectionHeader={sectionHeader}
      importSheetTitle={deckName}
      renderImportForm={({ onImported, onCancel }) => (
        <MasterBatchImportForm
          masterId={masterId}
          deckName={deckName}
          onImported={onImported}
          onCancel={onCancel}
        />
      )}
    />
  );
}
