import {
  CatalogMasterCardsConnectionDocument,
  type CatalogMasterCardsConnectionQuery,
  type CatalogMasterCardsConnectionQueryVariables,
} from "@/generated/graphql";
import type { UseConnectionPaginationResult } from "@/lib/pagination/use-connection-pagination";
import {
  defineEntityCardsConnectionConfig,
  type UseEntityCardsConnectionInput,
  useEntityCardsConnection,
} from "@/lib/pagination/use-entity-cards-connection";
import { catalogCardsDefaultVars } from "./queries";

type CatalogCardEdge = CatalogMasterCardsConnectionQuery["masterCardsConnection"]["edges"][number];
type CatalogCardPageInfo = CatalogMasterCardsConnectionQuery["masterCardsConnection"]["pageInfo"];

type CatalogCardsConnection = CatalogMasterCardsConnectionQuery["masterCardsConnection"];

export type UseCatalogCardsConnectionInput = Omit<
  UseEntityCardsConnectionInput<CatalogCardsConnection>,
  "ownerId"
> & { masterCardgroupId: string };

export type UseCatalogCardsConnectionResult = UseConnectionPaginationResult<
  CatalogMasterCardsConnectionQuery,
  CatalogCardEdge,
  CatalogCardPageInfo,
  CatalogMasterCardsConnectionQueryVariables
>;

const CATALOG_CARDS_CONNECTION_CONFIG = defineEntityCardsConnectionConfig({
  seedMode: "replace",
  document: CatalogMasterCardsConnectionDocument,
  connectionField: "masterCardsConnection",
  defaultVars: catalogCardsDefaultVars,
  logScope: "[catalog-deck]",
});

export function useCatalogCardsConnection(
  input: UseCatalogCardsConnectionInput,
): UseCatalogCardsConnectionResult {
  const { masterCardgroupId, ...rest } = input;
  return useEntityCardsConnection(CATALOG_CARDS_CONNECTION_CONFIG, {
    ownerId: masterCardgroupId,
    ...rest,
  });
}
