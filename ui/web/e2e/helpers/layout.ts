import { expect, type Locator, type Page } from "@playwright/test";

import { knownOverflowSelectors } from "./known-overflows";

/** Sub-pixel rounding makes strict equality useless on scaled viewports. */
const PX_TOLERANCE = 1;

export interface HorizontalOverflow {
  selector: string;
  scrollWidth: number;
  clientWidth: number;
}

/**
 * Containers that scroll sideways: the document root, the app shell's `main`,
 * and any element that renders its own horizontal scrollbar.
 *
 * Only `overflow-x: auto|scroll` counts. `hidden`/`clip` boxes are clipping
 * containers, not scrollers — `.sr-only` (1px wide, `overflow: hidden`) and
 * `.truncate` (`text-overflow: ellipsis`) belong to that group and must not be
 * reported as overflow. Clipping is asserted through `assertNotClipped`, which
 * is the check that actually catches content a user cannot reach.
 */
export async function findHorizontalOverflow(
  page: Page,
  allowlist: string[] = knownOverflowSelectors,
): Promise<HorizontalOverflow[]> {
  return page.evaluate(
    ([tolerance, allow]) => {
      const describe = (el: Element): string => {
        const id = el.id ? `#${el.id}` : "";
        const raw = typeof el.className === "string" ? el.className : "";
        const classes = raw
          .trim()
          .split(/\s+/)
          .filter(Boolean)
          .slice(0, 4)
          .map((cls) => `.${cls}`)
          .join("");
        return `${el.tagName.toLowerCase()}${id}${classes}`;
      };
      // The allowlist names the scroller itself, so match the element rather
      // than its ancestors: a narrow toolbar nested inside a table wrapper is
      // still a real defect.
      const isAllowed = (el: Element): boolean =>
        (allow as string[]).some((selector) => {
          try {
            return el.matches(selector);
          } catch {
            return false;
          }
        });

      const report: HorizontalOverflow[] = [];
      const seen = new Set<Element>();
      const push = (el: Element): void => {
        if (seen.has(el) || isAllowed(el)) return;
        if (el.scrollWidth <= el.clientWidth + (tolerance as number)) return;
        seen.add(el);
        report.push({
          selector: describe(el),
          scrollWidth: el.scrollWidth,
          clientWidth: el.clientWidth,
        });
      };

      const scrolling = document.scrollingElement ?? document.documentElement;
      push(scrolling);

      const main = document.querySelector("main");
      if (main) push(main);

      for (const el of Array.from(document.body.querySelectorAll<HTMLElement>("*"))) {
        if (el.scrollWidth === 0 && el.clientWidth === 0) continue;
        const { overflowX } = getComputedStyle(el);
        if (overflowX !== "auto" && overflowX !== "scroll") continue;
        push(el);
      }

      return report;
    },
    [PX_TOLERANCE, allowlist] as const,
  );
}

/**
 * Fails with the offending selectors and their measured widths.
 *
 * Note that `expect.poll` resolves on the first *passing* sample, so this
 * asserts the state as soon as one measurement is clean — it is not a "stays
 * clean for N seconds" check. Callers that measure a lazily rendered page must
 * wait for their own readiness signal first.
 */
export async function assertNoHorizontalOverflow(
  page: Page,
  options: { allowlist?: string[]; timeout?: number } = {},
): Promise<void> {
  await expect
    .poll(() => findHorizontalOverflow(page, options.allowlist), {
      timeout: options.timeout ?? 5_000,
      message: "horizontal overflow persisted",
    })
    .toEqual([]);
}

/** Scrolls the locator into view and proves a user could actually reach it. */
export async function assertReachable(locator: Locator): Promise<void> {
  await expect(locator).toBeVisible();
  await locator.scrollIntoViewIfNeeded();
  await expect(locator).toBeInViewport();
}

/**
 * An ancestor that hides overflowing content is a clipping container: the
 * content is there, `scrollIntoViewIfNeeded()` can even bring it into sight
 * programmatically, but a user cannot scroll to it. This is the exact shape of
 * the original bug (`#root { height: 100%; overflow: hidden }` cutting the
 * standalone `/login` and `/setup` pages in half), so it needs its own check —
 * reachability alone passes on clipped pages.
 *
 * `document.documentElement` is included: re-adding `overflow: hidden` to `html`
 * alone reintroduces the bug at the root, and stopping at `body` would miss it.
 * The scroll lock Radix puts on `body` while a dialog is open is exempt, because
 * there the clipping is the point.
 */
export async function findClippedAncestors(page: Page, locator: Locator): Promise<string[]> {
  return locator.evaluate(
    (node, tolerance) => {
      const describe = (el: Element): string => {
        const id = el.id ? `#${el.id}` : "";
        const raw = typeof el.className === "string" ? el.className : "";
        const classes = raw
          .trim()
          .split(/\s+/)
          .filter(Boolean)
          .slice(0, 4)
          .map((cls) => `.${cls}`)
          .join("");
        return `${el.tagName.toLowerCase()}${id}${classes}`;
      };

      const clipped: string[] = [];
      let current: Element | null = node;
      while (current) {
        const { overflowY } = getComputedStyle(current);
        const hidesOverflow = overflowY === "hidden" || overflowY === "clip";
        const scrollLocked = current === document.body && "scrollLocked" in document.body.dataset;
        if (hidesOverflow && !scrollLocked && current.scrollHeight > current.clientHeight + tolerance) {
          clipped.push(describe(current));
        }
        current = current.parentElement;
      }
      return clipped;
    },
    PX_TOLERANCE,
  );
}

/** Fails when any ancestor clips the locator instead of letting the page scroll. */
export async function assertNotClipped(page: Page, locator: Locator): Promise<void> {
  await expect
    .poll(() => findClippedAncestors(page, locator), {
      timeout: 5_000,
      message: "the page clips its content instead of scrolling to it",
    })
    .toEqual([]);
}

export interface DocumentScrollState {
  scrollHeight: number;
  clientHeight: number;
  scrollsHorizontally: boolean;
}

export async function documentScrollState(page: Page): Promise<DocumentScrollState> {
  return page.evaluate(() => {
    const root = document.scrollingElement ?? document.documentElement;
    return {
      scrollHeight: root.scrollHeight,
      clientHeight: root.clientHeight,
      scrollsHorizontally: root.scrollWidth > root.clientWidth + 1,
    };
  });
}

/**
 * The app shell must never grow the document: a shell taller than the viewport
 * shows a second scrollbar next to `main`. Checked on authenticated routes.
 */
export async function assertNoDeadBand(page: Page, timeout = 5_000): Promise<void> {
  await expect
    .poll(async () => {
      const state = await documentScrollState(page);
      return state.scrollHeight - state.clientHeight;
    }, { timeout, message: "document taller than the viewport" })
    .toBeLessThanOrEqual(PX_TOLERANCE);
}
