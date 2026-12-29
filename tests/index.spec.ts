import { expect, test } from "@playwright/test";
import { attachErrorChecks, expectAccessible } from "./helpers";

test.describe("index page", () => {
  test("renders seeded locations, stats links, and autolinks without errors", async ({
    page,
  }) => {
    const errors = attachErrorChecks(page);
    await page.goto("/en/");

    await expect(page.locator('a[href="/en/mensa-sued"]')).toBeVisible();
    await expect(page.locator('a[href="/en/mensa-lmp"]')).toBeVisible();
    await expect(page.locator('a[href="/en/stats/mensa-sued"]')).toBeVisible();

    await expectAccessible(page);
    errors.assertClean();
  });

  test("switches language between English and German", async ({ page }) => {
    const errors = attachErrorChecks(page);
    await page.goto("/en/");

    await page.locator('a[rel="alternate"][lang="de"]').click();
    await expect(page).toHaveURL(/\/de\/$/);
    await expect(page.locator("html")).toHaveAttribute("lang", "de");

    await expectAccessible(page);
    errors.assertClean();
  });

  test("toggles color scheme and persists choice in localStorage", async ({
    page,
  }) => {
    const errors = attachErrorChecks(page);
    await page.goto("/en/");

    const toggle = page.getByRole("link", { name: /Dark Mode|Light Mode/i });
    await expect(toggle).toBeVisible();

    await toggle.click();
    const themeAfterClick = await page.evaluate(
      () => document.documentElement.dataset.theme,
    );
    expect(["light", "dark"]).toContain(themeAfterClick);

    const stored = await page.evaluate(() => localStorage.getItem("theme"));
    expect(stored).toBe(themeAfterClick);

    await page.reload();
    const themeAfterReload = await page.evaluate(
      () => document.documentElement.dataset.theme,
    );
    expect(themeAfterReload).toBe(themeAfterClick);

    await expectAccessible(page);
    errors.assertClean();
  });
});
