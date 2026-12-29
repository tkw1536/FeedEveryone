import { expect, test } from "@playwright/test";
import { attachErrorChecks, expectAccessible } from "./helpers";

test.describe("menu page", () => {
  test("navigates calendar days and expands detail tables cleanly", async ({
    page,
  }) => {
    const errors = attachErrorChecks(page);
    await page.goto("/en/mensa-sued/");

    await expect(page.locator("table.calendar")).toBeVisible();
    await expect(page.locator("ul#autosort-list li").first()).toBeVisible();
    await expect(page.locator("a.annot").first()).toBeVisible();
    await expectAccessible(page);

    // Expand all price/nutrition details and check accessibility in expanded state.
    await page.evaluate(() => {
      document.querySelectorAll("details").forEach((d) => {
        d.open = true;
      });
    });
    await expectAccessible(page);

    // Navigate to another day via the calendar grid.
    const otherDayLink = page
      .locator('table.calendar a:not([aria-current="page"])')
      .first();
    const targetHref = await otherDayLink.getAttribute("href");
    expect(targetHref).toBeTruthy();
    await otherDayLink.click();
    await expect(page).toHaveURL(
      new RegExp(targetHref!.replaceAll("/", "\\/")),
    );

    errors.assertClean();
  });

  test("autosort reorders items and cycles ascending, descending, reset", async ({
    page,
  }) => {
    const errors = attachErrorChecks(page);
    await page.goto("/en/mensa-sued/");

    const sortLinks = page.locator("#autosort-ui a[data-sort-criterion]");
    await expect(sortLinks.first()).toBeVisible();

    const firstSort = sortLinks.first();
    // Click 1: ascending
    await firstSort.click();
    await expect(firstSort).toHaveAttribute("data-sort-stage", "1");
    await expect(firstSort).toHaveAttribute("aria-current", "true");
    await expect(
      page.locator("ul#autosort-list .sort-value").first(),
    ).toBeVisible();

    // Click 2: descending
    await firstSort.click();
    await expect(firstSort).toHaveAttribute("data-sort-stage", "2");

    // Click 3: reset
    await firstSort.click();
    await expect(firstSort).toHaveAttribute("data-sort-stage", "0");
    await expect(page.locator("ul#autosort-list .sort-value")).toHaveCount(0);

    errors.assertClean();
  });

  test("annotation links resolve to existing legend rows and navigate on click", async ({
    page,
  }) => {
    const errors = attachErrorChecks(page);
    await page.goto("/en/mensa-sued/");

    const annotLinks = page.locator("a.annot");
    await expect(annotLinks.first()).toBeVisible();

    // Every annotation anchor must point to an element ID present on the page.
    const broken = await page.evaluate(() => {
      const links = Array.from(document.querySelectorAll("a.annot"));
      return links
        .map((a) => a.getAttribute("href") ?? "")
        .filter(
          (href) =>
            !href.startsWith("#") || !document.getElementById(href.slice(1)),
        );
    });
    expect(broken, "annotation links with missing targets").toEqual([]);

    const firstLink = annotLinks.first();
    const targetHref = await firstLink.getAttribute("href");
    expect(targetHref).toMatch(/^#/);

    await firstLink.click();
    await expect(page).toHaveURL(new RegExp(`${targetHref}$`));
    await expect(page.locator(targetHref!)).toBeVisible();

    errors.assertClean();
  });

  test("renders accessible dark mode", async ({ page }) => {
    await page.emulateMedia({ colorScheme: "dark" });
    await page.goto("/en/mensa-sued/");
    await expectAccessible(page);
  });

  test("handles empty known location with 200 and unknown location with 404", async ({
    page,
  }) => {
    const errors = attachErrorChecks(page);
    const emptyRes = await page.goto("/en/cafeteria-chemikum/");
    expect(emptyRes?.status()).toBe(200);
    await expectAccessible(page);
    errors.assertClean();

    const missingRes = await page.goto("/en/does-not-exist/");
    expect(missingRes?.status()).toBe(404);
  });
});
