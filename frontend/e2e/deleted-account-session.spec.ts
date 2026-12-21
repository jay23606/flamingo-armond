import { randomUUID } from "node:crypto";
import { expect, test } from "@playwright/test";
import { deleteAuthUser, loginAs, seedUser } from "./_auth";

const runId = randomUUID().slice(0, 8);
const learner = {
  email: `deleted-session-${runId}@example.test`,
  password: "e2e-password",
};

test("deleted account with a live session cookie lands on /login", async ({ context, page }) => {
  const user = await seedUser({
    email: learner.email,
    password: learner.password,
    role: "general",
    displayName: "E2E Deleted Learner",
  });
  await loginAs(context, learner);

  // A pending redirect could interrupt navigation to / after account deletion.
  await page.goto("/cardgroups");
  await expect(page.getByTestId("cardgroups-empty")).toBeVisible();

  await deleteAuthUser(user.id);

  // A client-side redirect loop can let goto resolve without rendering the login button.
  await page.goto("/");

  // The local JWT signing key type affects whether the loop reproduces.
  await page.waitForURL(/\/login(\?|$)/, { timeout: 10_000 });
  await expect(page.getByTestId("login-google-button")).toBeVisible();
});
