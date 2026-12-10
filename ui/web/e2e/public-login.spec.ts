import { expect, test } from "@playwright/test";

import config from "../playwright.config";

import {
  assertNoHorizontalOverflow,
  assertNotClipped,
  assertReachable,
  documentScrollState,
} from "./helpers/layout";

/**
 * Login page at every target viewport. Needs no gateway: the form is static, so
 * this is the only spec CI runs (`pnpm test:e2e:public`).
 */

test.beforeEach(async ({ page }) => {
  await page.goto("/login");
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
});

test("harness is configured for every target viewport", async () => {
  // Pins the project list to the acceptance sizes. This reads configuration, not
  // execution, so it cannot detect a truncated run — `pnpm test:e2e:public`
  // failing with "no tests found" does that.
  const viewports = (config.projects ?? [])
    .map((project) => project.use?.viewport)
    .filter((viewport): viewport is { width: number; height: number } => Boolean(viewport));

  for (const expected of [
    { width: 1366, height: 650 },
    { width: 390, height: 844 },
    { width: 360, height: 740 },
    { width: 667, height: 375 },
  ]) {
    expect(viewports).toContainEqual(expect.objectContaining(expected));
  }
});

test("login page does not scroll sideways", async ({ page }) => {
  await assertNoHorizontalOverflow(page);
});

test("connect button is reachable without a hidden scroll region", async ({ page }) => {
  const connect = page.locator('form button[type="submit"]');
  await assertReachable(connect);
  await assertNotClipped(page, connect);
});

test("both credential inputs stay inside the viewport", async ({ page }) => {
  const inputs = page.locator("form input");
  await expect(inputs).toHaveCount(2);

  const viewportWidth = page.viewportSize()!.width;
  for (const input of await inputs.all()) {
    // Measure before scrolling: assertReachable() scrolls the page, which would
    // hide exactly the horizontal overflow this test is looking for.
    const box = await input.boundingBox();
    expect(box, "input has no layout box").not.toBeNull();
    expect(box!.x).toBeGreaterThanOrEqual(0);
    expect(box!.x + box!.width).toBeLessThanOrEqual(viewportWidth);

    await assertReachable(input);
  }
});

test("credential inputs use a 16px minimum font size on touch devices", async ({ page }, testInfo) => {
  test.skip(!testInfo.project.use?.hasTouch, "font-size guard only applies to touch viewports");

  const sizes = await page
    .locator("form input")
    .evaluateAll((nodes) => nodes.map((node) => Number.parseFloat(getComputedStyle(node).fontSize)));

  expect(sizes.length).toBeGreaterThan(0);
  for (const size of sizes) {
    // Below 16px iOS Safari zooms the whole page when the field is focused.
    expect(size).toBeGreaterThanOrEqual(16);
  }
});

test("the document does not scroll sideways", async ({ page }) => {
  // Clipping is asserted by assertNotClipped on the Connect button; this only
  // covers the document's own horizontal scrollbox.
  const state = await documentScrollState(page);
  expect(state.scrollsHorizontally).toBe(false);
});
