import { randomUUID } from "node:crypto";
import { expect, type Page, test } from "@playwright/test";
import { loginAs, seedCardgroup, seedUser } from "./_auth";

const runId = randomUUID().slice(0, 8);
const owner = {
  email: `cardgroup-import-${runId}@example.test`,
  password: "e2e-password",
};

let cardgroup: Awaited<ReturnType<typeof seedCardgroup>>;

const frontA = `e2ealpha${runId}`;
const frontB = `e2ebeta${runId}`;
// Code points keep the fixture source ASCII-only.
const defA = String.fromCodePoint(0x308a, 0x3093, 0x3054);
const defB = String.fromCodePoint(0x72ac);
const defA2 = String.fromCodePoint(0x732b);
const defB2 = String.fromCodePoint(0x9b5a);
const payload = `${frontA}\t${defA}\n${frontB}\t${defB}`;
const updatedPayload = `${frontA}\t${defA2}\n${frontB}\t${defB2}`;

async function openBatchImport(page: Page) {
  const response = await page.goto(`/cardgroups/${cardgroup.id}/edit`);
  expect(response?.ok(), `goto returned status ${response?.status()}`).toBe(true);
  await expect(page.getByRole("heading", { level: 1, name: cardgroup.name })).toBeVisible();

  await page.getByTestId("cardgroup-add-more-options").click();
  await page.getByTestId("cardgroup-batch-import-menuitem").click();
  await expect(page.getByTestId("batch-import-payload")).toBeVisible();
}

test.describe
  .serial("cardgroup batch import", () => {
    test.beforeAll(async () => {
      const user = await seedUser({
        email: owner.email,
        password: owner.password,
        role: "general",
        displayName: "E2E Cardgroup Import",
      });
      cardgroup = await seedCardgroup({
        ownerId: user.id,
        name: `E2E import ${runId}`,
      });
    });

    test.beforeEach(async ({ context }) => {
      await loginAs(context, owner);
    });

    test("validates and imports a card payload", async ({ page }) => {
      await openBatchImport(page);

      await page.getByTestId("batch-import-payload").fill(payload);
      await page.getByTestId("batch-import-step1-btn").click();

      await expect(page.getByTestId("batch-import-validate-status")).toBeVisible();
      await expect(page.getByTestId("batch-import-validate-status")).toContainText("2");

      await page.getByTestId("batch-import-preview-toggle").click();
      await expect(page.getByRole("cell", { name: frontA })).toBeVisible();
      await expect(page.getByRole("cell", { name: frontB })).toBeVisible();

      await page.getByTestId("batch-import-step1-btn").click();

      await page.getByTestId("batch-import-confirm-btn").click();

      // The textarea unmounts before confirmation, so its absence cannot prove the sheet closed.
      await expect(page.getByTestId("batch-import-confirm-btn")).toBeHidden();
      await expect(page.getByText(frontA, { exact: true })).toBeVisible();
      await expect(page.getByText(frontB, { exact: true })).toBeVisible();
      await expect(page.getByText(defA, { exact: true })).toBeVisible();
    });

    test("re-importing the same fronts updates the cards without duplicating", async ({ page }) => {
      await openBatchImport(page);

      await page.getByTestId("batch-import-payload").fill(updatedPayload);
      await page.getByTestId("batch-import-step1-btn").click();

      await expect(page.getByTestId("batch-import-validate-status")).toBeVisible();
      await expect(page.getByTestId("batch-import-validate-status")).toContainText("2");

      await page.getByTestId("batch-import-step1-btn").click();
      await page.getByTestId("batch-import-confirm-btn").click();
      await expect(page.getByTestId("batch-import-confirm-btn")).toBeHidden();

      await expect(page.getByText(defA2, { exact: true })).toBeVisible();
      await expect(page.getByText(defB2, { exact: true })).toBeVisible();
      await expect(page.getByText(frontA, { exact: true })).toHaveCount(1);
      await expect(page.getByText(frontB, { exact: true })).toHaveCount(1);
    });
  });
