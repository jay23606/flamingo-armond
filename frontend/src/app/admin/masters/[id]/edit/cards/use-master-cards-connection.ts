import {
  AdminMasterCardsConnectionDocument,
  type AdminMasterCardsConnectionQuery,
  type AdminMasterCardsConnectionQueryVariables,
} from "@/generated/graphql";
import type { UseConnectionPaginationResult } from "@/lib/pagination/use-connection-pagination";
import {
  defineEntityCardsConnectionConfig,
  type UseEntityCardsConnectionInput,
  useEntityCardsConnection,
} from "@/lib/pagination/use-entity-cards-connection";
import { masterCardsDefaultVars } from "./queries";

type MasterCardEdge =
  AdminMasterCardsConnectionQuery["adminMasterCardsConnection"]["edges"][number];
type MasterCardConnectionPageInfo =
  AdminMasterCardsConnectionQuery["adminMasterCardsConnection"]["pageInfo"];

type MasterCardsConnection = AdminMasterCardsConnectionQuery["adminMasterCardsConnection"];

export type UseMasterCardsConnectionInput = Omit<
  UseEntityCardsConnectionInput<MasterCardsConnection>,
  "ownerId"
> & { masterId: string };

export type UseMasterCardsConnectionResult = UseConnectionPaginationResult<
  AdminMasterCardsConnectionQuery,
  MasterCardEdge,
  MasterCardConnectionPageInfo,
  AdminMasterCardsConnectionQueryVariables
>;

const MASTER_CARDS_CONNECTION_CONFIG = defineEntityCardsConnectionConfig({
  seedMode: "fill",
  document: AdminMasterCardsConnectionDocument,
  connectionField: "adminMasterCardsConnection",
  defaultVars: masterCardsDefaultVars,
  logScope: "[master-cards-client]",
});

export function useMasterCardsConnection(
  input: UseMasterCardsConnectionInput,
): UseMasterCardsConnectionResult {
  const { masterId, ...rest } = input;
  return useEntityCardsConnection(MASTER_CARDS_CONNECTION_CONFIG, { ownerId: masterId, ...rest });
}
