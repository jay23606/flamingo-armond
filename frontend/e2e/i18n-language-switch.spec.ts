import { randomUUID } from "node:crypto";
import { expect, test } from "@playwright/test";
import { loginAs, seedUser } from "./_auth";

const runId = randomUUID().slice(0, 8);
const user = {
  email: `i18n-switch-${runId}@example.test`,
  password: "e2e-password",
};

test.describe
  .serial("language round-trip", () => {
    test.beforeAll(async () => {
      await seedUser({
        email: user.email,
        password: user.password,
        role: "general",
        displayName: `I18n Switch ${runId}`,
      });
    });

    test("Japanese initial state, switch to English and back", async ({ context, page }) => {
      await loginAs(context, user);
      await page.goto("/profile");
      await page.waitForURL("**/profile", { timeout: 15_000 });

      // Playwright's ja-JP locale sets the initial language through Accept-Language.
      await expect(page.locator("html")).toHaveAttribute("lang", "ja", { timeout: 10_000 });
      await expect(page.getByRole("link", { name: "カードグループ" })).toBeVisible();

      const langTrigger = page.getByRole("combobox");
      await expect(langTrigger).toBeVisible();
      await langTrigger.click();

      const englishOption = page.getByRole("option", { name: "English" });
      await expect(englishOption).toBeVisible({ timeout: 5_000 });
      await englishOption.click();

      await expect(page.locator("html")).toHaveAttribute("lang", "en", { timeout: 15_000 });
      await expect(page.getByRole("link", { name: "Cardgroups" })).toBeVisible();

      await langTrigger.click();
      const jaOption = page.getByRole("option", { name: "日本語" });
      await expect(jaOption).toBeVisible({ timeout: 5_000 });
      await jaOption.click();

      await expect(page.locator("html")).toHaveAttribute("lang", "ja", { timeout: 15_000 });
      await expect(page.getByRole("link", { name: "カードグループ" })).toBeVisible();
    });
  });
