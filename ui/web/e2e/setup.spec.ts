import { expect, test } from "@playwright/test";

import { authEnv, seedAuth } from "./helpers/auth";
import {
  assertNoHorizontalOverflow,
  assertNotClipped,
  assertReachable,
} from "./helpers/layout";

/**
 * Setup wizard layout. Read-only on purpose: it measures the stepper and the
 * skip footer and never submits the provider/agent forms, so a local run
 * against a real gateway cannot change its state.
 */
const env = authEnv();

test.describe("setup wizard", () => {
  test.skip(!env.enabled, env.reason);

  test.beforeEach(async ({ page }) => {
    await seedAuth(page, env.userId, env.token, env.tenantSlug);
    await page.goto("/setup");
    // /login also renders an h1, so the URL is the only proof the seed worked.
    await expect(page).toHaveURL(/\/setup$/);
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  });

  test("page scrolls instead of clipping the footer", async ({ page }) => {
    await assertNotClipped(page, page.getByTestId("setup-content"));
    await assertNoHorizontalOverflow(page);
  });

  test("skip footer is reachable", async ({ page }) => {
    const skip = page.getByRole("button", { name: /skip setup/i });
    await assertReachable(skip);
    await assertNotClipped(page, skip);
  });

  test("stepper fits the content width", async ({ page }) => {
    const stepper = page.getByTestId("setup-stepper");
    await expect(stepper).toBeVisible();

    const measured = await stepper.evaluate((node) => ({
      scrollWidth: node.scrollWidth,
      clientWidth: node.clientWidth,
    }));
    expect(measured.scrollWidth).toBeLessThanOrEqual(measured.clientWidth + 1);
  });

  test("wizard content stays inside the viewport", async ({ page }) => {
    await expect(page.getByTestId("setup-content")).toBeVisible();
    await assertNoHorizontalOverflow(page);
  });
});
