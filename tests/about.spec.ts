import { expect, test } from "@playwright/test";
import { attachErrorChecks, expectSafeExternalLinks } from "./helpers";

test.describe("about page", () => {
  test("renders data source attribution and license notices without errors", async ({
    page,
  }) => {
    const errors = attachErrorChecks(page);
    await page.goto("/en/about");

    await expect(page.locator("#legal")).toBeVisible();
    await expect(page.locator("#licenses")).toBeVisible();
    await expect(page.locator("pre.legal-notices")).not.toBeEmpty();

    await expectSafeExternalLinks(page);
    errors.assertClean();
  });

  test("renders German view without errors", async ({ page }) => {
    const errors = attachErrorChecks(page);
    await page.goto("/de/about");
    await expect(page.locator("pre.legal-notices")).not.toBeEmpty();
    await expectSafeExternalLinks(page);
    errors.assertClean();
  });
});
