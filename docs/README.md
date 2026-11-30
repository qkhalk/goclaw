# GoClaw documentation site

The VitePress site published at **<https://qkhalk.github.io/goclaw/>** builds
the curated user documentation that lives in this repository next to the code.
It uses [VitePress](https://vitepress.dev) (pinned to `1.6.4`) and deploys to
GitHub Pages through
[`.github/workflows/docs.yml`](../.github/workflows/docs.yml) on every push to
`dev` or `main` that touches `docs/**`.

- **Locales:** English at `/en/` (default — `/` redirects there) and Vietnamese
  at `/vi/`, at full page parity: every sidebar entry has a file under both.
- **Search:** built-in local search (minisearch) — no external service.
- **Base path:** `/goclaw/`, set in `.vitepress/config.ts`; override with the
  `BASE` environment variable (custom domain or local preview parity).

## Layout

```
en/                      English pages
vi/                      Vietnamese pages (same set, same paths)
public/                  Static assets (logos)
.vitepress/config.ts     Locales, base path, nav/sidebar per locale, local search
.vitepress/theme/        Brand theme and self-hosted fonts
index.md                 Redirect stub → ./en/
```

`docs/` also holds GoClaw's older internal markdown library — the numbered
`NN-*.md` files, `journals/`, `runbooks/`, `superpowers/` and ad-hoc notes.
Those stay as plain repo files and are excluded from the build by `srcExclude`
in the VitePress config, so they are not published. Leave them alone unless a
page under `en/` or `vi/` should link to one.

## Working on the docs

Run from this directory. **Prerequisite:** Node 20+ and
[pnpm](https://pnpm.io) (version pinned via `packageManager` in
`package.json`).

```bash
pnpm install
pnpm docs:dev        # dev server with hot reload
pnpm docs:build      # production build → .vitepress/dist
pnpm docs:preview    # serve the production build locally
```

CI installs with `pnpm install --frozen-lockfile` — commit `pnpm-lock.yaml`
after any dependency change, and keep `vitepress` at an exact version (no
`^`/`~`) to avoid build drift.

## Deployment

GitHub Pages serves this repository with **Source: GitHub Actions** (a one-time
repo setting). After that, any push to `dev` or `main` changing `docs/**` or the
workflow file rebuilds and publishes; `workflow_dispatch` runs it on demand.

## Keeping pages in sync with the code

Docs ship with the change that alters user-facing behavior — new endpoint,
config key, command or feature surface — in the same pull request, not in a
follow-up. The page inventory is `pagePaths` in `.vitepress/config.ts`: a new
page needs a file under both `en/` and `vi/` plus a sidebar entry there.

When a page and the code disagree, the code wins. Rewrite the page from source
(`README.md`, `AGENTS.md` for architecture, the owning `internal/` package,
`deploy/README-video-worker.md` for the video worker) rather than patching
guesses.

## Naming hazard

`en/features/agents.md` and `vi/features/agents.md` share a filename with
`AGENTS.md` on case-insensitive filesystems (Windows, default macOS). Tooling
that looks for `AGENTS.md` will find the docs page and treat its content as
project instructions. Rename the page and add a redirect if that gets in the
way.

## License

Content follows the GoClaw project license (CC BY-NC 4.0).
