import { defineConfig } from "@playwright/test";

/**
 * Layout regression suite for the web UI.
 *
 * Every project pins one of the target viewports from the responsive
 * acceptance criteria. `public-login` runs with no gateway; the authenticated
 * setup/sweep specs skip themselves unless E2E_USER_ID/E2E_TOKEN are set and
 * the base URL is loopback (see e2e/helpers/auth.ts).
 */
const baseURL = process.env.E2E_BASE_URL ?? "http://localhost:5173";

/** Phones held sideways: the login page must stay operable at 375px tall. */
const landscape = {
  viewport: { width: 667, height: 375 },
  hasTouch: true,
  isMobile: true,
};

/** Touch emulation changes hit-target and tap behaviour, so it gets its own project. */
const mobileTouch = {
  viewport: { width: 390, height: 844 },
  hasTouch: true,
  isMobile: true,
};

/**
 * Smallest phone width the setup wizard must survive. Scoped to the standalone
 * pages: the authenticated shell has more chrome than fits below ~350px.
 */
const tiny = { viewport: { width: 320, height: 640 }, hasTouch: true, isMobile: true };

export default defineConfig({
  testDir: "./e2e",
  fullyParallel: true,
  forbidOnly: Boolean(process.env.CI),
  retries: 0,
  // A failed layout assertion is a product bug, not a slow-network flake: no retries.
  reporter: process.env.CI ? [["github"], ["list"]] : [["list"]],
  use: {
    baseURL,
    // Trace and video capture are the bulk of the artifact cost on a layout
    // suite whose failures are always reproducible from the reported numbers.
    trace: "off",
    video: "off",
    screenshot: "only-on-failure",
  },
  webServer: {
    command: "pnpm dev --port 5173 --strictPort",
    url: baseURL,
    // Local runs reuse whatever is on 5173; CI always starts its own, so a stale
    // server cannot silently stand in for the checkout under test.
    reuseExistingServer: !process.env.CI,
    timeout: 120_000,
  },
  projects: [
    {
      name: "desktop",
      use: { viewport: { width: 1366, height: 650 } },
    },
    {
      name: "mobile",
      use: { viewport: { width: 390, height: 844 } },
    },
    {
      name: "narrow",
      use: { viewport: { width: 360, height: 740 } },
    },
    {
      name: "landscape",
      use: landscape,
      testMatch: /public-login\.spec\.ts/,
    },
    {
      name: "mobile-touch",
      use: mobileTouch,
      testMatch: /(public-login|setup)\.spec\.ts/,
    },
    {
      name: "tiny",
      use: tiny,
      testMatch: /(public-login|setup)\.spec\.ts/,
    },
  ],
});
