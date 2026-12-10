import type { Page } from "@playwright/test";

/**
 * Guard for the specs that need a live gateway.
 *
 * They are opt-in on purpose: the suite must never silently pass by skipping,
 * so callers surface `reason` in the skip annotation instead of a bare
 * `test.skip()`. Authenticated checks also refuse non-loopback base URLs — a
 * layout crawl of a shared or production gateway would hammer real endpoints
 * and read real data.
 */
export interface AuthEnv {
  enabled: boolean;
  reason: string;
  baseURL: string;
  userId: string;
  token: string;
  /**
   * Tenant scope for the seeded session. Required for owner tokens: with no
   * `goclaw:tenant_id` the app chooses a tenant itself and calls
   * `window.location.reload()` (ws-provider), which destroys whichever layout
   * measurement is in flight.
   */
  tenantSlug: string;
}

const LOOPBACK_HOSTS = new Set(["localhost", "127.0.0.1", "[::1]", "::1"]);

function isLoopback(baseURL: string): boolean {
  try {
    return LOOPBACK_HOSTS.has(new URL(baseURL).hostname);
  } catch {
    return false;
  }
}

export function authEnv(): AuthEnv {
  const baseURL = process.env.E2E_BASE_URL ?? "http://localhost:5173";
  const userId = process.env.E2E_USER_ID ?? "";
  const token = process.env.E2E_TOKEN ?? "";

  const tenantSlug = process.env.E2E_TENANT_SLUG ?? "";

  if (!userId || !token) {
    return {
      enabled: false,
      baseURL,
      userId,
      token,
      tenantSlug,
      reason:
        "Authenticated layout checks need E2E_USER_ID and E2E_TOKEN from a running local gateway. " +
        "See docs/web-viewport-testing.md.",
    };
  }
  if (!isLoopback(baseURL)) {
    return {
      enabled: false,
      baseURL,
      userId,
      token,
      tenantSlug,
      reason:
        `Authenticated layout checks only run against a loopback gateway; E2E_BASE_URL is ${baseURL}. ` +
        "See docs/web-viewport-testing.md.",
    };
  }
  return { enabled: true, baseURL, userId, token, tenantSlug, reason: "" };
}

/**
 * Seeds the persisted Zustand slice `goclaw:auth` before the app boots, so
 * `RequireAuth` passes without driving the login form.
 */
export async function seedAuth(page: Page, userId: string, token: string, tenantSlug = ""): Promise<void> {
  await page.addInitScript(
    ([uid, tok, slug]) => {
      localStorage.setItem(
        "goclaw:auth",
        JSON.stringify({ state: { token: tok, userId: uid, senderID: "" }, version: 0 }),
      );
      // Keep assertions language-independent: pin the UI locale.
      localStorage.setItem(
        "goclaw:ui",
        JSON.stringify({ state: { language: "en", theme: "light" }, version: 0 }),
      );
      if (slug) localStorage.setItem("goclaw:tenant_id", slug);
    },
    [userId, token, tenantSlug] as const,
  );
}
