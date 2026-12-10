import { expect, test } from "@playwright/test";

import { authEnv, seedAuth } from "./helpers/auth";
import { assertNoDeadBand, assertNoHorizontalOverflow } from "./helpers/layout";

/**
 * Layout crawl over every parameterless route behind `RequireAuth`.
 *
 * Authenticated routes need the real gateway (WS + `/v1`), so this only runs
 * against a loopback base URL with E2E_USER_ID/E2E_TOKEN set. Detail routes are
 * excluded: they render whatever the fixture data happens to contain, which
 * makes a layout measurement meaningless.
 *
 * Each test asserts the final URL. Several routes are role-gated and render
 * `<Navigate to="/overview" replace />` for a token below the gate — without the
 * URL assertion the test would measure `/overview` and report the route as
 * checked. Use an owner-scoped token to cover all of them.
 */
const STATIC_ROUTES = [
  "/overview",
  "/chat",
  "/agents",
  "/import-export",
  "/backup-restore",
  "/sessions",
  "/skills",
  "/cron",
  "/config",
  "/traces",
  "/runs",
  "/events",
  "/channels",
  "/cloud",
  "/contacts",
  "/approvals",
  "/nodes",
  "/logs",
  "/providers",
  "/teams",
  "/builtin-tools",
  "/mcp",
  "/tts",
  "/storage",
  "/pending-messages",
  "/memory",
  "/vault",
  "/knowledge-graph",
  "/activity",
  "/api-keys",
  "/packages",
  "/admin/tenants",
  "/hooks",
  "/webhooks",
  "/workstations",
];

const env = authEnv();

test.describe("static route sweep", () => {
  test.skip(!env.enabled, env.reason);

  for (const route of STATIC_ROUTES) {
    test(`${route} has no horizontal overflow`, async ({ page }) => {
      await seedAuth(page, env.userId, env.token, env.tenantSlug);
      await page.goto(route);

      // `main` only exists inside AppLayout, so it doubles as the "the app shell
      // rendered instead of redirecting to /login" signal.
      await expect(page.locator("main")).toBeVisible();
      // ...and the URL proves the shell is showing *this* route, not a redirect
      // target. `/overview` is where every role-gated route lands.
      await expect(page).toHaveURL(new RegExp(`${route}$`));

      await assertNoHorizontalOverflow(page, { timeout: 10_000 });
    });
  }

  test("/overview keeps the document exactly one viewport tall", async ({ page }) => {
    // The app shell owns the only scrollport. If `#root` or the shell ever grows
    // past `h-dvh`, every authenticated route gains a second scrollbar.
    await seedAuth(page, env.userId, env.token, env.tenantSlug);
    await page.goto("/overview");
    await expect(page.locator("main")).toBeVisible();
    await assertNoDeadBand(page);
  });
});
