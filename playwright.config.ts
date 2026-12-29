import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
  testDir: "./tests",
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  reporter: "list",
  use: {
    baseURL: "http://127.0.0.1:3123",
    trace: "on-first-retry",
  },
  projects: [
    {
      name: "chromium",
      use: { ...devices["Desktop Chrome"] },
    },
  ],
  webServer: {
    command: "go run ./cmd/devserver -addr 127.0.0.1:3123 -no-export",
    url: "http://127.0.0.1:3123/api/v1/healthcheck",
    reuseExistingServer: !process.env.CI,
    timeout: 60_000,
  },
});
