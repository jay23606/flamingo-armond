import { randomUUID } from "node:crypto";
import { expect, test } from "@playwright/test";
import { loginAs, seedCardgroup, seedUser } from "./_auth";

const runId = randomUUID().slice(0, 8);
const UUID_RE = /^[0-9a-f-]{36}$/;

const withCardgroup = {
  email: `cg-flow-${runId}@example.test`,
  password: "e2e-password",
};

let seededCardgroupName: string;

const emptyUser = {
  email: `cg-empty-${runId}@example.test`,
  password: "e2e-password",
};

test.describe
  .serial("cardgroups flow", () => {
    test.beforeAll(async () => {
      const user = await seedUser({
        email: withCardgroup.email,
        password: withCardgroup.password,
        role: "general",
        displayName: "E2E CG Flow",
      });
      const cg = await seedCardgroup({
        ownerId: user.id,
        name: `E2E cardgroup ${runId}`,
      });
      seededCardgroupName = cg.name;

      await seedUser({
        email: emptyUser.email,
        password: emptyUser.password,
        role: "general",
        displayName: "E2E CG Empty",
      });
    });

    test("primary action on /cardgroups opens the create-cardgroup drawer in place", async ({
      context,
      page,
    }) => {
      await loginAs(context, withCardgroup);

      const response = await page.goto("/cardgroups");
      expect(response?.ok(), `goto /cardgroups returned ${response?.status()}`).toBe(true);

      await expect(page.getByText(seededCardgroupName)).toBeVisible();

      const newCardgroupButton = page.getByTestId("cardgroups-header-new-btn");
      await expect(newCardgroupButton).toBeVisible();

      await newCardgroupButton.click();
      await expect(page.locator('input[name="name"]')).toBeVisible();
      await expect(page.getByTestId("cardgroup-form-submit")).toBeVisible();

      expect(new URL(page.url()).pathname).toBe("/cardgroups");
    });

    test("empty state on /cardgroups shows the empty-state copy and primary action", async ({
      context,
      page,
    }) => {
      await loginAs(context, emptyUser);

      const response = await page.goto("/cardgroups");
      expect(response?.ok(), `goto /cardgroups returned ${response?.status()}`).toBe(true);

      await expect(page.getByTestId("cardgroups-empty")).toBeVisible();

      // Both actions share a label, so a text locator would match both.
      await expect(page.getByTestId("cardgroups-header-new-btn")).toBeVisible();

      await expect(page.getByTestId("cardgroups-empty-cta")).toBeVisible();

      await expect(page.getByTestId("cardgroups-header-new-btn")).toHaveCount(1);
      await expect(page.getByTestId("cardgroups-empty-cta")).toHaveCount(1);
    });

    test("picker 'Create new cardgroup…' link returns to /cards/new with new cardgroup pre-selected", async ({
      context,
      page,
    }) => {
      await loginAs(context, withCardgroup);

      const response = await page.goto("/cards/new");
      expect(response?.ok(), `goto /cards/new returned ${response?.status()}`).toBe(true);

      // Radix hides the underlying page from the accessibility tree while the picker is open.
      const dialog = page.getByTestId("cardgroup-picker-dialog");
      await expect(dialog).toBeVisible();

      const createLink = dialog.locator('a[href*="/cardgroups/new"]');
      await expect(createLink).toBeVisible();

      await createLink.click();
      await page.waitForURL("**/cardgroups/new?returnTo=%2Fcards%2Fnew", { timeout: 10_000 });
      await expect(page.getByTestId("new-cardgroup-page-heading")).toBeVisible();

      const newCgName = `E2E picker-return ${runId}`;
      await page.locator('input[name="name"]').fill(newCgName);
      await page.getByTestId("cardgroup-form-submit").click();

      await page.waitForURL(/\/cards\/new\?cardgroup=[0-9a-f-]{36}/, { timeout: 15_000 });

      const url = new URL(page.url());
      const newCgId = url.searchParams.get("cardgroup") ?? "";
      expect(newCgId).toMatch(UUID_RE);

      await expect(page.getByTestId("cards-new-page-heading")).toBeVisible();
      await expect(page.locator('input[name="front"]')).toBeVisible();

      await expect(page.getByTestId("cardgroup-chip")).toContainText(newCgName);
    });

    test("open-redirect: external returnTo is rejected and falls back to /cardgroups/<id>/edit", async ({
      context,
      page,
    }) => {
      await loginAs(context, withCardgroup);

      const response4a = await page.goto("/cardgroups/new?returnTo=//evil.com");
      expect(response4a?.ok(), `goto returned ${response4a?.status()}`).toBe(true);
      await expect(page.getByTestId("new-cardgroup-page-heading")).toBeVisible();

      const name4a = `E2E redirect-a ${runId}`;
      await page.locator('input[name="name"]').fill(name4a);
      await page.getByTestId("cardgroup-form-submit").click();

      await page.waitForURL(/\/cardgroups\/[0-9a-f-]{36}\/edit$/, { timeout: 15_000 });
      const finalUrl4a = page.url();
      expect(finalUrl4a).not.toContain("evil.com");
      expect(finalUrl4a).not.toMatch(/\/cards\/new/);
      const createdId4a = finalUrl4a.split("/").at(-2) ?? "";
      expect(createdId4a).toMatch(UUID_RE);

      const response4b = await page.goto("/cardgroups/new?returnTo=https://evil.com");
      expect(response4b?.ok(), `goto returned ${response4b?.status()}`).toBe(true);
      await expect(page.getByTestId("new-cardgroup-page-heading")).toBeVisible();

      const name4b = `E2E redirect-b ${runId}`;
      await page.locator('input[name="name"]').fill(name4b);
      await page.getByTestId("cardgroup-form-submit").click();

      await page.waitForURL(/\/cardgroups\/[0-9a-f-]{36}\/edit$/, { timeout: 15_000 });
      const finalUrl4b = page.url();
      expect(finalUrl4b).not.toContain("evil.com");
      expect(finalUrl4b).not.toMatch(/\/cards\/new/);
      const createdId4b = finalUrl4b.split("/").at(-2) ?? "";
      expect(createdId4b).toMatch(UUID_RE);
    });
  });
