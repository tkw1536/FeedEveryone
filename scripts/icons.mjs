import { chromium } from "@playwright/test";
import { readFile } from "node:fs/promises";
import path from "node:path";

const SVG_PATH = path.resolve("images/logo/logo.svg");
const OUT_DIR = path.resolve("images/logo");

async function renderIcon(page, svg, { size, padding, background, out }) {
  await page.setViewportSize({ width: size, height: size });
  const innerSize = size - padding * 2;
  await page.setContent(`
    <html>
      <body style="margin:0;width:${size}px;height:${size}px;display:flex;align-items:center;justify-content:center;background:${background};">
        <div style="width:${innerSize}px;height:${innerSize}px;display:flex;align-items:center;justify-content:center;">
          ${svg.replace(/width="[^"]*"/, 'width="100%"').replace(/height="[^"]*"/, 'height="100%"')}
        </div>
      </body>
    </html>
  `);
  await page.screenshot({
    path: path.join(OUT_DIR, out),
    omitBackground: background === "transparent",
  });
}

async function main() {
  const svg = await readFile(SVG_PATH, "utf8");
  const browser = await chromium.launch();
  try {
    const page = await browser.newPage({ deviceScaleFactor: 1 });
    await renderIcon(page, svg, {
      size: 32,
      padding: 0,
      background: "transparent",
      out: "favicon-32.png",
    });
    await renderIcon(page, svg, {
      size: 180,
      padding: 14,
      background: "#ffffff",
      out: "apple-touch-icon.png",
    });
  } finally {
    await browser.close();
  }
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
