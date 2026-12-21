interface EdgesSlice {
  edges: readonly unknown[];
  totalCount?: number;
}

export function makeMergeConnection<TData>(
  connectionField: keyof TData,
): (prev: TData, more: TData) => TData {
  return (prev, more) => {
    const prevConn = prev[connectionField] as EdgesSlice;
    const moreConn = more[connectionField] as EdgesSlice;
    return {
      ...more,
      [connectionField]: {
        ...moreConn,
        edges: [...prevConn.edges, ...moreConn.edges],
        totalCount: prevConn.totalCount,
      },
    } as TData;
  };
}
