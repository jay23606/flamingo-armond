import { randomUUID } from "node:crypto";
import { expect, test } from "@playwright/test";
import { loginAs, seedCardgroup, seedCards, seedUser } from "./_auth";

const runId = randomUUID().slice(0, 8);
const learner = {
  email: `returning-learn-${runId}@example.test`,
  password: "e2e-password",
};
const SWIPE_CARD = '[data-testid="swipe-card"]';

let groupA: Awaited<ReturnType<typeof seedCardgroup>>;
let groupB: Awaited<ReturnType<typeof seedCardgroup>>;

test.describe
  .serial("returning user learn redirect", () => {
    test.beforeAll(async () => {
      const user = await seedUser({
        email: learner.email,
        password: learner.password,
        role: "general",
        displayName: "E2E Returning Learner",
      });
      groupA = await seedCardgroup({
        ownerId: user.id,
        name: `E2E learn A ${runId}`,
      });
      groupB = await seedCardgroup({
        ownerId: user.id,
        name: `E2E learn B ${runId}`,
      });
      await seedCards([
        { cardgroupId: groupA.id, front: `a-${runId}-1`, back: "answer-a-1" },
        { cardgroupId: groupA.id, front: `a-${runId}-2`, back: "answer-a-2" },
        { cardgroupId: groupB.id, front: `b-${runId}-1`, back: "answer-b-1" },
        { cardgroupId: groupB.id, front: `b-${runId}-2`, back: "answer-b-2" },
      ]);
    });

    test("home redirects to the most recently visited cardgroup across sessions", async ({
      context,
      page,
    }) => {
      await loginAs(context, learner);

      await page.goto("/");
      await page.waitForURL("**/cardgroups", { timeout: 10_000 });

      // The learn page does not display the cardgroup name.
      const activeCard = page.locator(`${SWIPE_CARD}[tabindex="0"]`);
      const responseA = await page.goto(`/learn/${groupA.id}`);
      expect(responseA?.ok(), `goto /learn/A returned ${responseA?.status()}`).toBe(true);
      await expect(activeCard).toHaveAccessibleName(new RegExp(`^Flashcard: a-${runId}-`));

      // The mount mutation can finish before page.goto returns.
      const persistB = page.waitForResponse(
        (res) =>
          res.url().includes("/api/graphql") &&
          res.request().postDataJSON()?.operationName === "SetLastViewedCardgroup",
      );
      const responseB = await page.goto(`/learn/${groupB.id}`);
      expect(responseB?.ok(), `goto /learn/B returned ${responseB?.status()}`).toBe(true);
      await expect(activeCard).toHaveAccessibleName(new RegExp(`^Flashcard: b-${runId}-`));

      // networkidle can fire before Apollo persists the last viewed cardgroup.
      await persistB;

      await context.clearCookies();
      await page.goto("/");
      await page.waitForURL("**/login", { timeout: 10_000 });

      await loginAs(context, learner);
      await page.goto("/");
      await page.waitForURL(`**/learn/${groupB.id}`, { timeout: 10_000 });

      await expect(activeCard).toHaveAccessibleName(new RegExp(`^Flashcard: b-${runId}-`));
    });
  });
