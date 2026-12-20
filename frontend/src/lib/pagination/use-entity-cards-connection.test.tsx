// @vitest-environment happy-dom
import { InMemoryCache, NetworkStatus } from "@apollo/client";
import { MockLink } from "@apollo/client/testing";
import { MockedProvider } from "@apollo/client/testing/react";
import { act, renderHook, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import { describe, expect, it, vi } from "vitest";
import {
  CardsByCardgroupConnectionDocument,
  type CardsByCardgroupConnectionQuery,
  type CardsByCardgroupConnectionQueryVariables,
} from "@/generated/graphql";
import {
  defineEntityCardsConnectionConfig,
  useEntityCardsConnection,
} from "./use-entity-cards-connection";

const CARDGROUP_ID = "cg-1";

function cardsDefaultVars(cardgroupId: string): CardsByCardgroupConnectionQueryVariables {
  return { cardgroupId, first: 20, search: null };
}

const CONFIG = defineEntityCardsConnectionConfig({
  seedMode: "fill",
  document: CardsByCardgroupConnectionDocument,
  connectionField: "cardsByCardgroupConnection",
  defaultVars: cardsDefaultVars,
  logScope: "[test]",
});

type CardEdge = CardsByCardgroupConnectionQuery["cardsByCardgroupConnection"]["edges"][number];

const edge = (id: string): CardEdge => ({
  __typename: "CardEdge",
  cursor: id,
  node: {
    __typename: "Card",
    id,
    front: `front-${id}`,
    back: `back-${id}`,
    userCardState: {
      __typename: "UserCardState",
      due: "2026-01-01T00:00:00Z",
      state: 0,
    },
    cardgroupId: CARDGROUP_ID,
  },
});

const seedPageInfo = {
  __typename: "PageInfo" as const,
  hasNextPage: false,
  hasPreviousPage: false,
  startCursor: "c-1",
  endCursor: "c-1",
};

function wrapper({ children }: { children: ReactNode }) {
  return (
    <MockedProvider
      mocks={[
        {
          request: {
            query: CardsByCardgroupConnectionDocument,
            variables: cardsDefaultVars(CARDGROUP_ID),
          },
          result: {
            data: {
              cardsByCardgroupConnection: {
                __typename: "CardConnection",
                edges: [edge("c-1")],
                pageInfo: seedPageInfo,
                totalCount: 1,
              },
            },
          },
        },
      ]}
    >
      {children}
    </MockedProvider>
  );
}

const serverPage = {
  __typename: "CardConnection" as const,
  edges: [edge("c-1")],
  pageInfo: seedPageInfo,
  totalCount: 1,
};

const input = {
  ownerId: CARDGROUP_ID,
  searchQuery: null,
  initialConnection: serverPage,
  fetchMoreErrorMessage: "fetch-more-failed",
};

describe("useEntityCardsConnection", () => {
  it("does not request the first page when the server supplied it", () => {
    const { result } = renderHook(() => useEntityCardsConnection(CONFIG, input), {
      wrapper: ({ children }) => <MockedProvider mocks={[]}>{children}</MockedProvider>,
    });
    expect(result.current.queryError).toBeUndefined();
    expect(result.current.networkStatus).toBe(NetworkStatus.ready);
    expect(result.current.edges).toEqual(serverPage.edges);
  });

  it("requests the first page when the server supplied none", async () => {
    const { result } = renderHook(
      () => useEntityCardsConnection(CONFIG, { ...input, initialConnection: null }),
      { wrapper },
    );
    expect(result.current.networkStatus).toBe(NetworkStatus.loading);
    await waitFor(() => expect(result.current.networkStatus).toBe(NetworkStatus.ready));
    expect(result.current.edges).toEqual(serverPage.edges);
  });

  it("requests the next page without totalCount", async () => {
    const initialConnection = {
      ...serverPage,
      pageInfo: { ...seedPageInfo, hasNextPage: true },
      totalCount: 2,
    };
    const variables = {
      ...cardsDefaultVars(CARDGROUP_ID),
      after: "c-1",
      withTotalCount: false,
    };
    const link = new MockLink([
      {
        request: { query: CONFIG.document, variables },
        delay: 0,
        result: {
          data: {
            cardsByCardgroupConnection: {
              __typename: "CardConnection",
              edges: [edge("c-2")],
              pageInfo: { ...seedPageInfo, startCursor: "c-2", endCursor: "c-2" },
            },
          },
        },
      },
    ]);
    const request = vi.spyOn(link, "request");
    const { result } = renderHook(
      () => useEntityCardsConnection(CONFIG, { ...input, initialConnection }),
      {
        wrapper: ({ children }) => <MockedProvider link={link}>{children}</MockedProvider>,
      },
    );
    expect(result.current.totalCount).toBe(2);
    act(() => result.current.retryFetchMore());
    await waitFor(() => expect(result.current.edges).toEqual([edge("c-1"), edge("c-2")]));
    expect(request).toHaveBeenCalledOnce();
    expect(request.mock.calls[0]?.[0].variables).toEqual(variables);
    expect(result.current.totalCount).toBe(2);
  });

  it("seeds the unfiltered list even when mounted with a search query", () => {
    const cache = new InMemoryCache();
    const query = CONFIG.document;
    const variables = cardsDefaultVars(CARDGROUP_ID);
    const search = "apple";
    const request = { query, variables: { ...variables, search } };
    const { result } = renderHook(
      () => useEntityCardsConnection(CONFIG, { ...input, searchQuery: search }),
      {
        wrapper: ({ children }) => (
          <MockedProvider cache={cache} mocks={[{ request, delay: Infinity }]}>
            {children}
          </MockedProvider>
        ),
      },
    );
    expect(cache.readQuery({ query, variables })).toEqual({
      cardsByCardgroupConnection: serverPage,
    });
    expect(cache.readQuery(request)).toBeNull();
    expect(result.current.edges).toEqual(serverPage.edges);
  });

  it("renders prop-seeded edges before the query resolves and exposes queryVariables", () => {
    const { result } = renderHook(
      () =>
        useEntityCardsConnection(CONFIG, {
          ownerId: CARDGROUP_ID,
          searchQuery: null,
          initialConnection: {
            __typename: "CardConnection",
            edges: [edge("c-1")],
            pageInfo: seedPageInfo,
            totalCount: 1,
          },
          fetchMoreErrorMessage: "fetch-more-failed",
        }),
      { wrapper },
    );
    expect(result.current.edges).toHaveLength(1);
    // searchQuery null → variables are the defaultVars object verbatim (cache-key parity).
    expect(result.current.queryVariables).toEqual(cardsDefaultVars(CARDGROUP_ID));
  });

  it("treats a null initial connection as an empty page", () => {
    const { result } = renderHook(
      () =>
        useEntityCardsConnection(CONFIG, {
          ownerId: CARDGROUP_ID,
          searchQuery: null,
          initialConnection: null,
          fetchMoreErrorMessage: "fetch-more-failed",
        }),
      { wrapper },
    );
    expect(result.current.edges).toEqual([]);
    expect(result.current.totalCount).toBe(0);
    expect(result.current.pageInfo.hasNextPage).toBe(false);
  });

  it("reads edges out of the config's connection field once the query resolves", async () => {
    const { result } = renderHook(
      () =>
        useEntityCardsConnection(CONFIG, {
          ownerId: CARDGROUP_ID,
          searchQuery: null,
          initialConnection: null,
          fetchMoreErrorMessage: "fetch-more-failed",
        }),
      { wrapper },
    );
    await waitFor(() => {
      expect(result.current.edges).toHaveLength(1);
      expect(result.current.totalCount).toBe(1);
    });
    expect(result.current.edges[0]?.node.id).toBe("c-1");
  });

  it("keeps queryVariables.search in sync with a non-null search query", async () => {
    const { result } = renderHook(
      () =>
        useEntityCardsConnection(CONFIG, {
          ownerId: CARDGROUP_ID,
          searchQuery: "apple",
          initialConnection: {
            __typename: "CardConnection",
            edges: [],
            pageInfo: seedPageInfo,
            totalCount: 0,
          },
          fetchMoreErrorMessage: "fetch-more-failed",
        }),
      { wrapper },
    );
    await waitFor(() => {
      expect(result.current.queryVariables.search).toBe("apple");
      expect(result.current.queryVariables.cardgroupId).toBe(CARDGROUP_ID);
    });
  });
});
