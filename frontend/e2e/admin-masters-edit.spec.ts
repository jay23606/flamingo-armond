import { expect, test } from "@playwright/test";
import { loginAs, seedMaster, seedUser } from "./_auth";

test.describe("admin master edit navigation", () => {
  test("clicking a master row navigates to its edit page", async ({ context, page }) => {
    const runId = `${Date.now()}-${test.info().workerIndex}`;
    const admin = await seedUser({
      email: `admin-edit-${runId}@example.com`,
      password: "Password123!",
      role: "admin",
      displayName: "Admin Edit",
    });
    const deck = await seedMaster({
      name: `E2E Deck ${runId}`,
      cards: [{ front: "hola", back: "hello" }],
    });

    await loginAs(context, { email: admin.email, password: admin.password });
    await page.goto("/admin/masters");

    await page.getByTestId(`master-catalog-row-${deck.id}`).click();

    await page.waitForURL(new RegExp(`/admin/masters/${deck.id}/edit$`), { timeout: 15_000 });
    await page.getByTestId("master-edit-more-options").click();
    await page.getByTestId("master-edit-deck-settings").click();
    await expect(page.getByTestId("master-field-name")).toBeVisible();
  });
});

test.describe("admin master card CRUD", () => {
  test("add then edit then delete a card on the master edit page", async ({ context, page }) => {
    const runId = `${Date.now()}-${test.info().workerIndex}`;
    const admin = await seedUser({
      email: `admin-card-crud-${runId}@example.com`,
      password: "Password123!",
      role: "admin",
      displayName: "Admin Card CRUD",
    });
    const deck = await seedMaster({
      name: `CRUD Deck ${runId}`,
      status: "DRAFT",
      cards: [{ front: "seedfront", back: "seedback" }],
    });

    await loginAs(context, { email: admin.email, password: admin.password });
    await page.goto(`/admin/masters/${deck.id}/edit`);
    await expect(page.getByTestId("master-cards-section")).toBeVisible({ timeout: 15_000 });

    const cardFront = `e2efront-${runId}`;
    const cardBack = "e2eback";
    await page.getByTestId("master-add-card").click();
    await page.locator("#add-card-front-field").fill(cardFront);
    await page.locator("#add-card-back-field").fill(cardBack);
    await page.locator('[data-testid="form-sheet-body"]').locator('button[type="submit"]').click();
    await expect(page.getByText(cardFront)).toBeVisible({ timeout: 10_000 });

    // The add sheet stays open after saving, so the edit locators could match both sheets.
    await page.keyboard.press("Escape");
    await expect(page.locator("#add-card-back-field")).toHaveCount(0);

    const editedBack = "e2eback-edited";
    const cardRow = page.locator("li").filter({ hasText: cardFront });
    await cardRow.locator('[data-testid^="card-edit-target-"]').click();
    const backInput = page
      .locator('[data-testid="form-sheet-body"]')
      .locator('[id$="-back-field"]');
    await backInput.fill(editedBack);
    await page.locator('[data-testid="form-sheet-body"]').locator('button[type="submit"]').click();
    await expect(page.getByText(editedBack)).toBeVisible({ timeout: 10_000 });

    const deletedRow = page.locator("li").filter({ hasText: cardFront });
    await deletedRow.locator('[data-testid^="card-select-"]').check();
    await page.getByTestId("cards-bulk-delete-button").click();
    await page.getByTestId("cards-bulk-confirm").click();
    await expect(page.getByText(cardFront)).not.toBeVisible({ timeout: 10_000 });
  });
});
