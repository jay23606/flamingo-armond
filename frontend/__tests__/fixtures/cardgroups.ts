// Fixed IDs and timestamps keep snapshots stable across runs.

import type { Card, CardConnection, CardEdge, Cardgroup, PageInfo } from "@/generated/base-types";

const userCardState = (due: string) => ({
  __typename: "UserCardState" as const,
  due,
  state: 0,
});

const cardgroupFixture: Cardgroup = {
  __typename: "Cardgroup",
  id: "cardgroup-001",
  name: "Test Cardgroup",
  updatedAt: "2026-01-15T00:00:00Z",
};

// Zero padding keeps lexicographic and numeric ID order aligned.
export const cardsFixture: Card[] = [
  {
    __typename: "Card",
    id: "card-001",
    front: "front-001",
    back: "back-001",
    cefrLevel: null,
    cardgroupId: "cardgroup-001",
    cardgroup: cardgroupFixture,
    userCardState: userCardState("2026-02-01T00:00:00Z"),
  },
  {
    __typename: "Card",
    id: "card-002",
    front: "front-002",
    back: "back-002",
    cefrLevel: null,
    cardgroupId: "cardgroup-001",
    cardgroup: cardgroupFixture,
    userCardState: userCardState("2026-02-02T00:00:00Z"),
  },
  {
    __typename: "Card",
    id: "card-003",
    front: "front-003",
    back: "back-003",
    cefrLevel: null,
    cardgroupId: "cardgroup-001",
    cardgroup: cardgroupFixture,
    userCardState: userCardState("2026-02-03T00:00:00Z"),
  },
  {
    __typename: "Card",
    id: "card-004",
    front: "front-004",
    back: "back-004",
    cefrLevel: null,
    cardgroupId: "cardgroup-001",
    cardgroup: cardgroupFixture,
    userCardState: userCardState("2026-02-04T00:00:00Z"),
  },
  {
    __typename: "Card",
    id: "card-005",
    front: "front-005",
    back: "back-005",
    cefrLevel: null,
    cardgroupId: "cardgroup-001",
    cardgroup: cardgroupFixture,
    userCardState: userCardState("2026-02-05T00:00:00Z"),
  },
];

// The server uses card IDs as edge cursors.
export function cardsConnectionFixture(
  cards: Card[],
  hasNextPage: boolean,
  totalCount: number,
): CardConnection {
  const edges: CardEdge[] = cards.map((card) => ({
    __typename: "CardEdge",
    cursor: card.id,
    node: card,
  }));

  const pageInfo: PageInfo = {
    __typename: "PageInfo",
    hasNextPage,
    hasPreviousPage: false,
    startCursor: cards[0]?.id ?? null,
    endCursor: cards[cards.length - 1]?.id ?? null,
  };

  return {
    __typename: "CardConnection",
    edges,
    pageInfo,
    totalCount,
  };
}
