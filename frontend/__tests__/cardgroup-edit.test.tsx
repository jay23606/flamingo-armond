// @vitest-environment happy-dom

import { InMemoryCache } from "@apollo/client";
import { MockedProvider } from "@apollo/client/testing/react";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { CardsByCardgroupConnectionDocument } from "@/generated/graphql";
import { cardsConnectionFixture, cardsFixture } from "./fixtures/cardgroups";

vi.mock("next/navigation", () => ({
  redirect: vi.fn((url: string) => {
    throw new Error(`REDIRECT:${url}`);
  }),
  notFound: vi.fn(() => {
    throw new Error("NOT_FOUND");
  }),
  useRouter: () => ({ push: vi.fn(), refresh: vi.fn() }),
  usePathname: () => "/cardgroups/cg-int-1/edit",
}));

vi.mock("next/link", () => ({
  default: ({
    href,
    children,
    ...rest
  }: {
    href: string;
    children: React.ReactNode;
    [key: string]: unknown;
  }) => (
    <a href={href} {...rest}>
      {children}
    </a>
  ),
}));

vi.mock("next/headers", () => ({
  headers: vi.fn(async () => new Headers({ "x-auth-status": "authenticated" })),
}));

vi.mock("@/lib/apollo/server", () => ({
  gqlFetch: vi.fn(),
}));

import { NextIntlClientProvider } from "next-intl";
import EditCardgroupPage from "@/app/cardgroups/[id]/edit/page";
import { cardsDefaultVars } from "@/features/cards/documents";
import { gqlFetch } from "@/lib/apollo/server";
import { UndoDeleteProvider } from "@/lib/undo-delete";
import enMessages from "../messages/en.json";

class FakeIntersectionObserver {
  observe() {}
  unobserve() {}
  disconnect() {}
  takeRecords(): IntersectionObserverEntry[] {
    return [];
  }
}

const CG_ID = "cardgroup-001";
const CG_NAME = "Test Cardgroup";

const CARDGROUP_RESPONSE = {
  cardgroup: { id: CG_ID, name: CG_NAME, updatedAt: "2026-01-15T00:00:00Z" },
};

const POPULATED_CONNECTION = cardsConnectionFixture(cardsFixture.slice(0, 3), false, 3);
const EMPTY_CONNECTION = cardsConnectionFixture([], false, 0);

function mockEditPageGql(connection: ReturnType<typeof cardsConnectionFixture>): void {
  vi.mocked(gqlFetch)
    .mockResolvedValueOnce(CARDGROUP_RESPONSE as never)
    .mockResolvedValueOnce({ cardsByCardgroupConnection: connection } as never);
}

async function renderPage(
  connection: ReturnType<typeof cardsConnectionFixture>,
  cgId = CG_ID,
): Promise<void> {
  const cache = new InMemoryCache();
  cache.writeQuery({
    query: CardsByCardgroupConnectionDocument,
    // Omitting search: null creates a different cache key and silently falls back to the initial edges.
    variables: cardsDefaultVars(cgId),
    data: { cardsByCardgroupConnection: connection },
  });

  const jsx = await EditCardgroupPage({ params: Promise.resolve({ id: cgId }) });

  render(
    <MockedProvider mocks={[]} cache={cache}>
      <NextIntlClientProvider locale="en" messages={enMessages} timeZone="UTC">
        <UndoDeleteProvider>{jsx as React.ReactElement}</UndoDeleteProvider>
      </NextIntlClientProvider>
    </MockedProvider>,
  );
}

beforeEach(() => {
  vi.clearAllMocks();
  vi.stubGlobal("IntersectionObserver", FakeIntersectionObserver);
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("EditCardgroupPage — broad integration (RSC + management screen)", () => {
  it("renders the cardgroup name as the h1 page title", async () => {
    mockEditPageGql(POPULATED_CONNECTION);
    await renderPage(POPULATED_CONNECTION);

    expect(screen.getByRole("heading", { level: 1, name: CG_NAME })).toBeInTheDocument();
  });

  it("renders all SSR-seeded card front texts via the embedded CardsClient", async () => {
    mockEditPageGql(POPULATED_CONNECTION);
    await renderPage(POPULATED_CONNECTION);

    expect(screen.getByText("front-001")).toBeInTheDocument();
    expect(screen.getByText("front-002")).toBeInTheDocument();
    expect(screen.getByText("front-003")).toBeInTheDocument();
  });

  it("renders the kebab button and card count in the page header", async () => {
    mockEditPageGql(POPULATED_CONNECTION);
    await renderPage(POPULATED_CONNECTION);

    expect(screen.getByRole("button", { name: /cardgroup options/i })).toBeInTheDocument();
    expect(screen.getByText("3 cards")).toBeInTheDocument();
  });

  it("renders Start learning link and opens the in-context Add card sheet", async () => {
    const user = userEvent.setup();

    mockEditPageGql(POPULATED_CONNECTION);
    await renderPage(POPULATED_CONNECTION);

    expect(screen.getByRole("link", { name: /start learning/i })).toHaveAttribute(
      "href",
      `/learn/${CG_ID}`,
    );
    await user.click(screen.getByRole("button", { name: /add card/i }));
    expect(screen.getByRole("heading", { name: /add card/i })).toBeInTheDocument();
  });

  it("shows the empty-state copy when gqlFetch returns an empty connection", async () => {
    mockEditPageGql(EMPTY_CONNECTION);
    await renderPage(EMPTY_CONNECTION);

    expect(screen.getByText("Add some new cards to get started.")).toBeInTheDocument();
  });
});
