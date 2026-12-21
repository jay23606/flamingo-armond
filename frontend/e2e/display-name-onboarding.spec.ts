import { randomUUID } from "node:crypto";
import { expect, test } from "@playwright/test";
import { assertNoPublishedMasters, loginAs, seedUser } from "./_auth";

const runId = randomUUID().slice(0, 8);
const onboarder = {
  email: `display-name-onboarding-${runId}@example.test`,
  password: "e2e-password",
};

test.describe
  .serial("display name onboarding redirect", () => {
    test.beforeAll(async () => {
      await assertNoPublishedMasters();
      await seedUser({
        email: onboarder.email,
        password: onboarder.password,
        role: "general",
        displayName: "",
      });
    });

    test("the display-name gate redirects to /onboarding, the form accepts a display name, then lands on /cardgroups/new?welcome=1 via the /onboarding/start chooser fallback", async ({
      context,
      page,
    }) => {
      await loginAs(context, onboarder);

      await page.goto("/");
      await page.waitForURL("**/onboarding", { timeout: 10_000 });

      await page.goto("/cardgroups");
      await page.waitForURL("**/onboarding", { timeout: 10_000 });

      const displayNameInput = page.locator("#displayName");
      await expect(displayNameInput).toBeVisible();

      await displayNameInput.fill("E2E Onboarder");
      await page.getByTestId("onboarding-submit").click();

      await page.waitForURL("**/cardgroups/new?welcome=1", { timeout: 15_000 });
    });
  });
