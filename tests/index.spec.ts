import { expect, test } from "@playwright/test";
import { attachErrorChecks, expectSafeExternalLinks } from "./helpers";

test.describe("index page", () => {
  test("renders seeded locations, stats links, and autolinks without errors", async ({
    page,
  }) => {
    const errors = attachErrorChecks(page);
    await page.goto("/en/");

    for (const slug of [
      "mensa-ansbach",
      "mensa-eichstaett",
      "mensa-ingolstadt",
      "mensa-inselschuett",
      "mensa-lmp",
      "mensa-regensburgerstr",
      "mensa-sued",
      "mensateria-ohm",
      "mensateria-st-paul",
      "mensateria-triesdorf",
      "oic",
    ]) {
      await expect(page.locator(`a[href="/en/${slug}"]`)).toBeVisible();
    }
    await expect(page.locator('a[href="/en/stats/mensa-sued"]')).toBeVisible();

    // Closed today, with next opening
    const lmpRow = page.locator("tr", { hasText: "Mensa Langemarckplatz" });
    await expect(lmpRow.locator(".badge-closed")).toHaveText("Closed");
    await expect(lmpRow.locator(".closed-note")).toHaveText(
      "re-opens Tuesday, 22nd April 2025",
    );
    await expect(lmpRow.locator(".closed-note time")).toHaveAttribute(
      "datetime",
      "2025-04-22",
    );

    const stPaulRow = page.locator("tr", {
      hasText: "Ausgabemensa St. Paul",
    });
    await expect(stPaulRow.locator(".badge-closed")).toHaveText("Closed");
    await expect(stPaulRow.locator(".closed-note")).toHaveText(
      "re-opens Tuesday, 22nd April 2025",
    );

    // Closed today, no next opening
    const triesdorfRow = page.locator("tr", { hasText: "Triesdorf" });
    await expect(triesdorfRow.locator(".badge-closed")).toHaveText(
      "Closed today",
    );
    await expect(triesdorfRow.locator(".closed-note")).toHaveCount(0);

    // Open today
    const suedRow = page.locator("tr", { hasText: "Südmensa" });
    await expect(suedRow.locator(".badge-closed")).toHaveCount(0);
    await expect(suedRow.locator(".open-note")).toHaveText("Open today");

    await expectSafeExternalLinks(page);
    errors.assertClean();
  });

  test("switches language between English and German", async ({ page }) => {
    const errors = attachErrorChecks(page);
    await page.goto("/en/");

    await page.locator('a[rel="alternate"][lang="de"]').click();
    await expect(page).toHaveURL(/\/de\/$/);
    await expect(page.locator("html")).toHaveAttribute("lang", "de");

    const lmpRow = page.locator("tr", { hasText: "Mensa Langemarckplatz" });
    await expect(lmpRow.locator(".badge-closed")).toHaveText("Geschlossen");
    await expect(lmpRow.locator(".closed-note")).toHaveText(
      "wieder offen am Dienstag, 22. April 2025",
    );
    await expect(lmpRow.locator(".closed-note time")).toHaveAttribute(
      "datetime",
      "2025-04-22",
    );

    const triesdorfRow = page.locator("tr", { hasText: "Triesdorf" });
    await expect(triesdorfRow.locator(".badge-closed")).toHaveText(
      "Heute geschlossen",
    );
    await expect(triesdorfRow.locator(".closed-note")).toHaveCount(0);

    const suedRow = page.locator("tr", { hasText: "Südmensa" });
    await expect(suedRow.locator(".badge-closed")).toHaveCount(0);
    await expect(suedRow.locator(".open-note")).toHaveText("Heute geöffnet");

    await expectSafeExternalLinks(page);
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

    await expectSafeExternalLinks(page);
    errors.assertClean();
  });
});
