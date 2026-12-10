# Web viewport testing

The web UI is verified at four fixed viewports plus one touch-emulated project.
The suite lives in `ui/web/e2e/` and runs on Playwright; it measures layout, so
failures name the offending element and its measured width rather than dumping a
screenshot.

## Two tiers, deliberately separate

| Tier | Spec files | Needs a gateway | Runs in CI |
|---|---|---|---|
| Public | `e2e/public-login.spec.ts` | No | Yes (`pnpm test:e2e:public`) |
| Authenticated | `e2e/setup.spec.ts`, `e2e/sweep.spec.ts` | Yes, loopback only | No |

The authenticated specs cannot be satisfied without a real gateway because they
drive `RequireAuth` routes that fetch from `/v1` and stream over `/ws`. They skip
themselves with a written reason instead of passing silently, and CI only reports
the public tier — the authenticated tier is a local gate.

## Running it

```bash
cd ui/web
pnpm test:e2e:install     # one-time: download the Chromium build
pnpm test:e2e:public      # no gateway needed

# Authenticated tier — gateway on :9600, Vite dev server on :5173
E2E_USER_ID=<user-id> E2E_TOKEN=<gateway-token> pnpm test:e2e
```

`E2E_BASE_URL` defaults to `http://localhost:5173`. The authenticated specs
refuse to run when it resolves to anything but a loopback host: a layout crawl of
a shared gateway would hit real endpoints and read real data.

The suite starts `pnpm dev --port 5173 --strictPort` itself and reuses an
already-running dev server, so `E2E_BASE_URL` should point at that same origin.

## What the assertions mean

`e2e/helpers/layout.ts` holds the primitives:

- `assertNoHorizontalOverflow` — the document root, the app shell's `main`, and
  every element with a non-visible `overflow-x` must keep
  `scrollWidth <= clientWidth + 1`.
- `assertNotClipped` — no ancestor may hide content it cannot fit
  (`overflow-y: hidden` with `scrollHeight > clientHeight`). This is what catches
  the `#root { height: 100%; overflow: hidden }` class of bug, where
  `scrollIntoViewIfNeeded()` can still reach a control that a user cannot.
- `assertReachable` — the control is visible and inside the viewport after
  scrolling.
- `assertNoDeadBand` — the document is not taller than the viewport on the app
  shell, which is what a stray `height: 100%` produces.

Measurements poll for up to a few seconds, so a lazily mounted page settles
without fixed sleeps.

## Adding a viewport

Add a project to `ui/web/playwright.config.ts` with an explicit `viewport`.
Restrict it with `testMatch` when it only makes sense for some pages — the
landscape project, for example, only runs the login spec because 375px of height
cannot hold a data table.

## Adding a route to the sweep

`e2e/sweep.spec.ts` lists every parameterless route behind `RequireAuth`. Add the
path there when you add a page. Routes with a dynamic segment are excluded on
purpose: their content depends on what happens to exist in the gateway, which
makes a layout measurement meaningless.

## The overflow allowlist

`e2e/helpers/known-overflows.ts` lists containers that are *meant* to scroll
sideways, with a reason per entry. Every entry widens the blind spot of the
suite, so add one only for a real design decision (the table wrapper
convention), never to silence a regression. Fix the layout instead.

## Interpreting a failure

The assertion diff lists selectors with `scrollWidth` and `clientWidth`. Find the
element, check whether an unbreakable child (a table, a `<pre>`, a long label, a
`grid-cols-N` without a mobile breakpoint) is forcing the width, and fix the
container rather than hiding the overflow with `overflow-x: hidden` on the page
root — that only moves the clipping out of sight.
