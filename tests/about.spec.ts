import { expect, test } from "@playwright/test";
import { attachErrorChecks, expectAccessible } from "./helpers";

test.describe("about page", () => {
  test("renders data source attribution and license notices without errors", async ({
    page,
  }) => {
    const errors = attachErrorChecks(page);
    await page.goto("/en/about");

    await expect(page.locator("#legal")).toBeVisible();
    await expect(page.locator("#licenses")).toBeVisible();
    await expect(page.locator("pre.legal-notices")).not.toBeEmpty();

    await expectAccessible(page);
    errors.assertClean();
  });

  test("renders accessible German and dark mode views", async ({ page }) => {
    await page.emulateMedia({ colorScheme: "dark" });
    await page.goto("/de/about");
    await expect(page.locator("pre.legal-notices")).not.toBeEmpty();
    await expectAccessible(page);
  });
});
