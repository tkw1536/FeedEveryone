import { chromium } from "@playwright/test";
import { spawn } from "node:child_process";
import { mkdir } from "node:fs/promises";
import path from "node:path";

const PORT = 3124;
const BASE_URL = `http://127.0.0.1:${PORT}`;
const OUT_DIR = path.resolve("images/screenshots");

async function waitForServer(url, timeoutMs = 30_000) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    try {
      const res = await fetch(`${url}/api/v1/healthcheck`);
      if (res.ok) return;
    } catch {
      // Server not ready yet.
    }
    await new Promise((r) => setTimeout(r, 200));
  }
  throw new Error(`Timed out waiting for ${url}`);
}

async function main() {
  await mkdir(OUT_DIR, { recursive: true });

  const server = spawn(
    "go",
    [
      "run",
      "./cmd/devserver",
      "-addr",
      `127.0.0.1:${PORT}`,
      "-no-export",
      "-no-banner",
    ],
    { stdio: "inherit", detached: true },
  );

  try {
    await waitForServer(BASE_URL);

    const browser = await chromium.launch();
    try {
      const page = await browser.newPage({
        viewport: { width: 1200, height: 800 },
        deviceScaleFactor: 2,
      });

      // 1. Front page at mobile width (compact crop to footer bottom)
      await page.setViewportSize({ width: 390, height: 800 });
      await page.goto(`${BASE_URL}/en/`, { waitUntil: "networkidle" });
      const footerBox = await page.locator("footer").first().boundingBox();
      if (!footerBox) {
        throw new Error("Could not find footer on index page");
      }
      await page.screenshot({
        path: path.join(OUT_DIR, "index.png"),
        fullPage: true,
        clip: {
          x: 0,
          y: 0,
          width: 390,
          height: Math.ceil(footerBox.y + footerBox.height + 24),
        },
      });

      // 2. Single canteen menu in German at mobile width with a sort option selected (clipped cleanly after first meal)
      await page.setViewportSize({ width: 390, height: 800 });
      await page.goto(`${BASE_URL}/de/mensa-sued/`, {
        waitUntil: "networkidle",
      });
      await page.locator("#autosort-ui a[data-sort-criterion]").first().click();
      await page.waitForSelector("ul#autosort-list .sort-value");
      await page.evaluate(() => {
        if (document.activeElement instanceof HTMLElement) {
          document.activeElement.blur();
        }
      });
      const firstArticleBox = await page
        .locator("article")
        .first()
        .boundingBox();
      if (!firstArticleBox) {
        throw new Error("Could not find first meal article on menu page");
      }
      await page.screenshot({
        path: path.join(OUT_DIR, "menu.png"),
        fullPage: true,
        clip: {
          x: 0,
          y: 0,
          width: 390,
          height: Math.ceil(firstArticleBox.y + firstArticleBox.height + 6),
        },
      });

      // 3. Stats page in dark mode at mobile width from the top through the Dietary mix section only
      await page.setViewportSize({ width: 390, height: 800 });
      await page.emulateMedia({ colorScheme: "dark" });
      await page.goto(`${BASE_URL}/en/stats/mensa-sued`, {
        waitUntil: "networkidle",
      });
      const sectionBox = await page
        .locator("section.stats-section")
        .first()
        .boundingBox();
      if (!sectionBox) {
        throw new Error("Could not find Dietary mix section");
      }
      await page.screenshot({
        path: path.join(OUT_DIR, "stats.png"),
        fullPage: true,
        clip: {
          x: 0,
          y: 0,
          width: 390,
          height: Math.ceil(sectionBox.y + sectionBox.height + 24),
        },
      });
    } finally {
      await browser.close();
    }
  } finally {
    if (server.pid) {
      try {
        process.kill(-server.pid, "SIGTERM");
      } catch {
        // Process already exited.
      }
    }
  }
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
