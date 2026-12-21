export interface FetchNextPageInput {
  hasNextPage: boolean;
  endCursor: string | null;
  searchQuery: string | null;
}

export type EdgeOf<TConn> = TConn extends { edges: readonly (infer TEdge)[] } ? TEdge : never;
export type PageInfoOf<TConn> = TConn extends { pageInfo: infer TPageInfo } ? TPageInfo : never;

export interface PageInfoLike {
  hasNextPage: boolean;
  endCursor?: string | null;
}

export interface ConnectionShape<TEdge, TPageInfo> {
  edges: TEdge[];
  pageInfo: TPageInfo;
  totalCount: number;
}
