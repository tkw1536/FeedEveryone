import { expect, type Page } from "@playwright/test";

export interface ErrorCollector {
  pageErrors: Error[];
  consoleErrors: string[];
  cspViolations: string[];
  assertClean: () => void;
}

export function attachErrorChecks(page: Page): ErrorCollector {
  const pageErrors: Error[] = [];
  const consoleErrors: string[] = [];
  const cspViolations: string[] = [];

  page.on("pageerror", (err) => pageErrors.push(err));
  page.on("console", (msg) => {
    if (msg.type() === "error") {
      consoleErrors.push(msg.text());
    }
  });
  page.on("requestfailed", (req) => {
    const reason = req.failure()?.errorText ?? "";
    if (reason.includes("csp")) {
      cspViolations.push(`${req.url()}: ${reason}`);
    }
  });

  return {
    pageErrors,
    consoleErrors,
    cspViolations,
    assertClean() {
      expect(pageErrors, "unexpected page errors").toEqual([]);
      expect(consoleErrors, "unexpected console errors").toEqual([]);
      expect(cspViolations, "unexpected CSP violations").toEqual([]);
    },
  };
}

export async function expectSafeExternalLinks(page: Page): Promise<void> {
  const badLinks = await page.evaluate(() => {
    const out: string[] = [];
    for (const a of document.querySelectorAll('a[href^="http"]')) {
      const target = a.getAttribute("target");
      const rel = a.getAttribute("rel") ?? "";
      if (
        target !== "_blank" ||
        !rel.includes("noopener") ||
        !rel.includes("noreferrer")
      ) {
        out.push(a.outerHTML);
      }
    }
    return out;
  });
  expect(badLinks, "external links missing target=_blank/rel").toEqual([]);
}
