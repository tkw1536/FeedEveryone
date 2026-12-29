import { expect, test } from "@playwright/test";
import { attachErrorChecks, expectAccessible } from "./helpers";

test.describe("stats page", () => {
  test("renders charts with interactive hover tooltips and zero a11y issues", async ({
    page,
  }) => {
    const errors = attachErrorChecks(page);
    await page.goto("/en/stats/mensa-sued");

    const lineChart = page.locator("section.stats-chart svg.stats-svg").first();
    const stackedChart = page.locator("svg.stats-stacked-svg").first();
    await expect(lineChart).toBeVisible();
    await expect(stackedChart).toBeVisible();
    await expect(page.locator("h2 a.autolink").first()).toBeVisible();

    // Hover over a line chart and confirm its tooltip becomes visible.
    await lineChart.scrollIntoViewIfNeeded();
    const lineBox = await lineChart.boundingBox();
    expect(lineBox).not.toBeNull();
    await page.mouse.move(
      lineBox!.x + lineBox!.width / 2,
      lineBox!.y + lineBox!.height / 2,
    );
    const lineTooltip = page
      .locator("section.stats-chart .stats-tooltip")
      .first();
    await expect(lineTooltip).toBeVisible();

    // Move away and confirm the tooltip hides.
    await page.mouse.move(0, 0);
    await expect(lineTooltip).toBeHidden();

    // Hover over the stacked weekday bar chart and confirm its tooltip becomes visible.
    await stackedChart.scrollIntoViewIfNeeded();
    const stackBox = await stackedChart.boundingBox();
    expect(stackBox).not.toBeNull();
    await page.mouse.move(
      stackBox!.x + stackBox!.width / 2,
      stackBox!.y + stackBox!.height / 2,
    );
    const stackTooltip = page.locator(".stats-bar-card .stats-tooltip").first();
    await expect(stackTooltip).toBeVisible();

    await expectAccessible(page);
    errors.assertClean();
  });

  test("renders accessible dark mode", async ({ page }) => {
    await page.emulateMedia({ colorScheme: "dark" });
    await page.goto("/en/stats/mensa-sued");
    await expectAccessible(page);
  });

  test("returns 404 for unknown or empty stats locations", async ({ page }) => {
    const emptyRes = await page.goto("/en/stats/cafeteria-chemikum");
    expect(emptyRes?.status()).toBe(404);

    const missingRes = await page.goto("/en/stats/does-not-exist");
    expect(missingRes?.status()).toBe(404);
  });
});
