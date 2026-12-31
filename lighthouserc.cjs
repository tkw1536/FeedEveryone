const { chromium } = require("@playwright/test");

const BASE_URL = "http://127.0.0.1:3124";

const LANGS = ["en", "de"];

const REPRESENTATIVE_PATHS = LANGS.flatMap((lang) => [
  `/${lang}/`, // index
  `/${lang}/about`, // about
  `/${lang}/mensa-sued/`, // open menu
  `/${lang}/mensa-lmp/`, // closed menu (with next opening)
  `/${lang}/cafeteria-chemikum/`, // empty known location
  `/${lang}/stats/mensa-sued`, // stats charts
]);

module.exports = {
  ci: {
    collect: {
      chromePath: chromium.executablePath(),
      startServerCommand:
        'go run -ldflags "-X go.tkw01536.de/feedeveryone/internal/version.Commit=0123456789abcdef0123456789abcdef01234567" ./cmd/devserver -addr 127.0.0.1:3124 -no-export',
      startServerReadyPattern: "devserver listening",
      startServerReadyTimeout: 60000,
      url: REPRESENTATIVE_PATHS.map((path) => `${BASE_URL}${path}`),
      numberOfRuns: 1,
      settings: {
        // Lighthouse's CDP robots.txt fetch fails under our strict `default-src 'none'` CSP.
        skipAudits: ["robots-txt"],
      },
    },
    assert: {
      assertions: {
        "categories:accessibility": ["error", { minScore: 1 }],
        "categories:best-practices": ["error", { minScore: 1 }],
        "categories:seo": ["error", { minScore: 1 }],
        "categories:performance": ["error", { minScore: 1 }],
      },
    },
    upload: {
      target: "filesystem",
      outputDir: ".lighthouseci",
    },
  },
};
