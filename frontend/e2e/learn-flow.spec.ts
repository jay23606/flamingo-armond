import { randomUUID } from "node:crypto";
import { expect, test } from "@playwright/test";
import { loginAs, seedCardgroup, seedCards, seedUser } from "./_auth";

const runId = randomUUID().slice(0, 8);
const learner = {
  email: `learn-flow-${runId}@example.test`,
  password: "e2e-password",
};

let cardgroup: Awaited<ReturnType<typeof seedCardgroup>>;

test.beforeAll(async () => {
  const user = await seedUser({
    email: learner.email,
    password: learner.password,
    role: "general",
    displayName: "E2E Learner",
  });
  cardgroup = await seedCardgroup({
    ownerId: user.id,
    name: `E2E learn ${runId}`,
  });
  await seedCards(
    Array.from({ length: 12 }, (_, index) => ({
      cardgroupId: cardgroup.id,
      front: `learn-${runId}-${index + 1}`,
      back: `answer-${index + 1}`,
    })),
  );
});

test.beforeEach(async ({ context }) => {
  await loginAs(context, learner);
});

test("swipes easy cards and advances through the deck", async ({ page }) => {
  const response = await page.goto(`/learn/${cardgroup.id}`);
  expect(response?.ok(), `goto returned status ${response?.status()}`).toBe(true);

  // The learn page omits the cardgroup name, so the seeded prefix identifies the deck.
  const activeCard = page.locator('[data-testid="swipe-card"][tabindex="0"]');
  await expect(activeCard).toHaveAccessibleName(new RegExp(`^Flashcard: learn-${runId}-`));

  // The rating label varies by locale, but the keyboard shortcut is stable.
  const easyButton = page.locator('button[aria-keyshortcuts="ArrowRight"]');

  const seen: string[] = [];
  for (let i = 0; i < 3; i += 1) {
    const before = await activeCard.getAttribute("aria-label");
    if (before) seen.push(before);
    await expect(easyButton).toBeEnabled();
    await activeCard.click();
    await easyButton.click();
    await expect(activeCard).not.toHaveAttribute("aria-label", before ?? "");
  }

  const after = await activeCard.getAttribute("aria-label");
  expect(seen).not.toContain(after);
  await expect(activeCard).toHaveAccessibleName(new RegExp(`^Flashcard: learn-${runId}-`));
});
