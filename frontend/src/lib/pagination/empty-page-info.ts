import type { PageInfo } from "@/generated/base-types";

// The generated base type avoids coupling this constant to a single operation's inline type.
export const EMPTY_PAGE_INFO: PageInfo = {
  __typename: "PageInfo",
  hasNextPage: false,
  hasPreviousPage: false,
  startCursor: null,
  endCursor: null,
};
