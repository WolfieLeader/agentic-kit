// Copy-and-adapt Playwright 1.66 E2E configuration.
//
// Design rules:
// - Headless by default so automated runs never steal desktop focus.
// - Never use `page.waitForTimeout(...)` (banned by `coding-kit/no-real-time-wait-in-tests`);
//   rely on web-first assertions (`await expect(locator).toBeVisible()`).
// - Reuse a running local dev server outside CI instead of spawning a second instance.
//
// In your repo, wrap with `defineConfig` and `devices` from "@playwright/test":
//   import { defineConfig, devices } from "@playwright/test";

const isCi = Boolean(process.env["CI"]);
const baseURL = process.env["E2E_BASE_URL"] ?? "http://127.0.0.1:3000";

export const playwrightConfig = {
  testDir: "./e2e",
  fullyParallel: true,
  forbidOnly: isCi,
  retries: isCi ? 2 : 0,
  workers: isCi ? 2 : undefined,
  timeout: 30_000,
  expect: {
    timeout: 5_000,
  },
  reporter: isCi ? [["github"], ["html", { open: "never" }]] : [["list"]],
  use: {
    baseURL,
    headless: true,
    trace: "on-first-retry",
    screenshot: "only-on-failure",
    video: "retain-on-failure",
    actionTimeout: 10_000,
    navigationTimeout: 15_000,
  },
  projects: [
    {
      name: "desktop-chromium",
      use: {
        viewport: { width: 1280, height: 800 },
      },
    },
    {
      name: "mobile-chromium",
      use: {
        viewport: { width: 390, height: 844 },
        isMobile: true,
        hasTouch: true,
      },
    },
  ],
  webServer: {
    command: "pnpm dev --port 3000",
    url: baseURL,
    reuseExistingServer: !isCi,
    timeout: 60_000,
  },
} as const;

export default playwrightConfig;
