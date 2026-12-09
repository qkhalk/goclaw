# Changelog

All notable changes to GoClaw are documented here. For full documentation, see [docs.goclaw.sh](https://docs.goclaw.sh).

## v5.2.0

A provider-layer release that also carries the fixes from the dev line. Gateway routes
(9router, LiteLLM and anything else behind a custom base URL) now keep the upstream
prompt cache instead of losing it at every restart, tool schemas serialize to the same
bytes across process starts, and browser pairing plus tenant membership got the
corrections that were queued behind them.

### Added

- **Automatic prompt cache on gateway routes** — a new `PromptCache` capability is kept
  separate from `CacheControl` because the two cache mechanisms differ: `CacheControl`
  means the provider honours Anthropic-style `cache_control` blocks, `PromptCache` means
  the upstream keeps a byte-prefix cache on its own. It is enabled for an AIMLAPI
  provider whose `api_base` was changed, for any OpenAI-compatible provider with a
  user-supplied `api_base`, and explicitly with `settings.prompt_cache`; native OpenAI
  keeps its existing behaviour.
- **`prompt_cache` provider setting** — `{"prompt_cache": true|false}` in the provider
  settings JSONB decides the capability for the branded endpoints, which stay opt-in.
- **Per-session cache keys on those routes** — the agent loop now derives the same
  `goclaw/<hash>` key from tenant, agent, provider and session for a `PromptCache`
  provider, exactly as it already did for Codex. `prompt_cache_retention` stays
  native-only because it selects an OpenAI retention tier that a proxy would only pass
  on as an unknown field.

### Changed

- **System prompt is split for cache-capable proxies** — the first system message is cut
  at `CacheBoundaryMarker` into a stable message and a per-turn tail, and the marker is
  removed from the wire body. Only the tail changes between iterations, so the cached
  prefix survives a tool loop. Native OpenAI and non-cache providers keep one message.
- **Cache-TTL pruning understands both cache mechanisms** — the soft-prune gate now
  treats a live automatic prefix cache as cache-destructive, not just a live
  `cache_control` marker.

### Fixed

- **Tool schemas no longer drift between process starts** — `enum` arrays built from Go
  maps changed order on every boot, which invalidated the provider's cached tool prefix.
  Tool schemas are canonicalized (`enum` and `required` sorted, `anyOf`/`oneOf` order
  preserved because it is author-defined) and the Telegram action enum is sorted at its
  source.
- **Browser pairing** keeps a stable sender, cleans up sibling rows and handles an
  expired code with a usable message instead of a dead end.
- **Tenant membership** — the owner membership is bootstrapped into the master tenant,
  and cross-tenant admins can list every tenant from `tenants.mine` again.
- **Skills dependency check** maps manifest pip names to import names and no longer
  times out on a slow index.
- **Provider errors** carry their upstream text in the `debug.llm.first_response` log
  line, so a 400 is diagnosable without a packet capture.
- **Compose** points the fork's images at the fork registry, so a stack brought up from
  `docker-compose.yml` pulls an image that exists.

### Internal

- Tests cover the capability defaults, the middleware gate for a proxy base, the system
  prompt split, schema canonicalization, the prune gate and the settings parser.
- `go build ./...`, `go build -tags sqliteonly ./...` and `go vet ./...` are clean;
  `internal/providers`, `internal/pipeline`, `internal/store` and `internal/tools` pass.
- Surface parity: web UI N/A because `prompt_cache` is a provider-level setting with no
  control in the provider dialog yet, and the target gateway route needs no setting at
  all; the CLI/runtime surface needs no change because the flag is read from provider
  settings and the capability is derived at registration.

## v5.1.0

Absorbs upstream GoClaw `v3.15.0-beta.250` and keeps every fork feature. The
sync procedure is now scripted and documented in
[`docs/upstream-sync-runbook.md`](docs/upstream-sync-runbook.md).

> **Database conversion required.** This release splits the migration ledger:
> `migrations/` is the upstream chain, `migrations/fork/` is the fork chain, and
> a database created by v5.0.x or earlier is converted once by
> `goclaw migrate up`, in a single transaction, after a mandatory `pg_dump`.
> **A pre-5.1.0 binary must not run against a converted database** — it refuses
> to start rather than writing to the wrong ledger, and an explicit
> `goclaw upgrade` from an old binary leaves the ledger dirty. Restore the dump
> to go back. `pg_dump` must match the server's major version.

### Added (from upstream)

- **Mattermost channel** — full inbound/outbound support alongside the fork's ten existing channels.
- **AnySearch skill** — bundled skill (`skills/anysearch`, v3.1.1) for vertical-domain search, batch search and page extraction; works anonymously or with `ANYSEARCH_API_KEY`.
- **Serply web search provider** — joins the web-search chain, selectable per request with the `provider` argument.
- **Requesty and API Route providers** — two OpenAI-compatible routers, including env-var keys and secrets masking.
- **Permanent channel pairing** — a pairing can be made permanent or returned to the 30-day term, from the web UI or `pairing.update`.
- **Team task cancel/retry** — `teams.tasks.cancel` and `teams.tasks.retry` reachable from the dashboard; the task dialog also shows the full task UUID with one-click copy.
- **Vault body search** — full-text search reaches document bodies, not just titles, while keeping the existing filters.
- **Packages update flow** — proactive update checks for GitHub binaries, pip and npm, with a UI to apply them.
- **Adaptive thinking for Claude 4.7+/Claude 5** and a `max` reasoning level.
- **Ollama tool-call ordering** — tool calls are collected per chunk, so they are no longer lost or executed twice when repeated in the final chunk.
- **GPT Image 2.5** — new default image model with an editing-focused variant.

### Fixed (from upstream)

- Queued agent runs no longer inherit the context of the session's first request.
- Media tools work again for `claude_cli` agents and `/v1/tools/invoke`.
- Channel reload no longer hangs after a failed channel start.
- Duplicate vault links no longer abort the whole link write.
- Upstream security remediation for the gateway's no-token fallback and related paths.
- Multi-attachment messages no longer trigger one agent reply per attachment.

### Fixed (fork)

- `subagents.cancel` cancels the live run again: the manager scope now carries the task's origin session, which upstream made mandatory. Previously the handler marked the row cancelled while the run kept executing.
- Provider settings persist again on update: the handler writes the marshaled JSON back into the update map.
- The `max` reasoning level is honoured where a user can pick it: it appears in the Telegram `/thinking` menu and the composer, and is forwarded to subagent runs.
- Fork release binaries now carry `cmd.CommitSHA`, so build provenance is no longer empty.

### Internal

- Catalog parity is now a test, not a habit: `internal/i18n` compares every locale's key set against English, and the web package does the same for its namespaces. Both record today's known gaps in a baseline so a new gap fails while translations catch up.
- `scripts/sync-upstream.sh` reproduces the merge shape (conflicts plus files changed on both sides) without touching any branch.
- `verify-completeness.py` proves the merge kept every upstream line and every fork file.

## Unreleased

### Added
- **OAuth subscription providers: Claude Pro/Max + GitHub Copilot** — two new
  provider types join `chatgpt_oauth`. `claude_oauth`: sign in with a Claude
  Pro/Max account (claude.ai PKCE, paste-back callback) and chat via the
  Anthropic Messages API with the OAuth beta header; refresh tokens auto-rotate
  in the encrypted secrets store. `copilot_oauth`: GitHub device flow — the UI
  shows a one-time code, GoClaw validates Copilot access and resolves the
  account API base (SSRF-allowlisted). Shared chatgpt_oauth token architecture
  (access token encrypted in `llm_providers`, on-demand refresh with a 5-minute
  margin, stale-token fallback). CLI `goclaw auth status|logout` resolves the
  flow per provider type; docs in `docs/31-provider-oauth-subscriptions.md`.

- **6 more OpenClaw-parity API-key providers** — NVIDIA NIM, StepFun,
  Venice AI, Baseten, Chutes, and Hugging Face Router (all OpenAI-compat:
  defaults, `GOCLAW_*_API_KEY` env overlay, gateway + tenant registration,
  web UI entries).

- **7 new API-key providers** — Moonshot AI (Kimi Platform), Together AI,
  Fireworks AI, Cerebras, Synthetic.new (Anthropic-compatible), Kilo Code
  Gateway, and OpenCode Zen. Backend: default base URLs/models, env overlay
  (`GOCLAW_MOONSHOT_API_KEY` etc.), gateway startup + DB switch, tenant
  registration endpoints. Web UI: new provider entries plus a searchable
  provider type selector in the add-provider form.

- **Cloud: dedicated sidebar group + storage provider catalog** — the Cloud
  page moved out of Connectivity into its own sidebar group right after
  Conversations, and the page now lists supported storage providers
  (Google Drive available; OneDrive / Dropbox / S3 marked coming soon on the
  shared rclone engine).


- **Cloud Accounts (Google OAuth: Gmail + Drive)** — new Web UI **Cloud** page
  where each user connects their own Google accounts (multi-account,
  per-tenant isolation, tokens AES-256-GCM encrypted at rest in the new
  `cloud_accounts` table). OAuth is bring-your-own client (BYO) with PKCE +
  HMAC-signed state; the callback redirects back to `/cloud`. Agent tools:
  `cloud_accounts`, `mail_search` / `mail_read` / `mail_archive` (label ops
  only — no permanent delete anywhere), `mail_unsubscribe` (RFC 8058 analyze
  by default, execution consent-gated), and rclone-backed Drive tools
  `cloud_ls` / `cloud_read` / `cloud_fetch` / `cloud_about` (rcd on loopback
  with random basic-auth). Standard edition; docs in
  `docs/30-cloud-accounts.md`; `mail-digest` skill for scheduled daily
  digests via cron.

- **Telegram interactive UX polish + picker tap fix** — `/skills` buttons now
  read "Name — what it does" (one full-width button per skill) so the list is
  scannable without tapping; `/language` renders a native-name picker
  keyboard (🇬🇧/🇻🇳/🇨🇳/🇰🇷/🇷🇺, ✅ current) instead of requiring typed locale
  arguments; the `/status` header uses the agent's web-UI avatar emoji and a
  `v`-prefixed version (`🦊 GoClaw v3.19.1`); the web UI connection indicator
  shows the `v`-prefixed version too.

- **Provider type combobox no longer opens by itself** — opening the
  Add Provider dialog auto-focused the combobox (Radix focuses the first
  field) and its dropdown popped open without user input. The dropdown now
  opens only on click, ArrowDown, or typing.

- **Cloud page i18n** — `cloud.json` used flat dotted keys while i18next
  resolves nested keys (default `keySeparator: "."`), and the `cloud`
  namespace was never registered, so the Cloud page rendered raw keys.
  Keys converted to nested structure and the namespace registered for all
  5 locales.


- **Inline-picker taps no longer report "expired"** — the callback dispatcher
  forwarded the full callback payload (`th:high`) to the pick appliers, whose
  validators expect the bare value (`high`) and rejected it as stale data,
  editing the card to "⌛ This picker has expired" on every tap. The prefix is
  now stripped before dispatch; covered by a full-loop happy-path regression
  test (send picker → tap → preference persisted + confirmation edit).

- **Telegram interactive UX: inline pickers, paged skills, ask_options, localized commands** —
  `/thinking`, `/reasoning`, and `/dev` now render inline keyboards and edit their card in
  place on tap (`/thinking` filters levels by model capability and always offers Default);
  `/skills` becomes a 2-column paged browser (10 per page, tap for the full description,
  reply to a skill card with a request to run it); the new `ask_options` tool lets the agent
  ask a clarifying question with 1–4 option buttons plus Other (tap an option or reply to
  the question — both flow into the session as the user's answer; Telegram only);
  `/language` persists the chat locale and every picker/card/`/status` label is localized
  across the 5 catalogs (en/vi/zh/ko/ru, falling back to the sender's Telegram client
  language, then English); dev mode prompt now teaches ask_options usage and
  verify-before-conclude. Callback handlers gained the same panic guard as message
  handlers. See `docs/25-telegram-runtime-commands.md`.

### Changed

- **Bitrix24 channel migrated to imbot v2 messaging API** — outbound text now uses
  `imbot.v2.Chat.Message.send` (replacing `imbot.message.add`); bot verification/lookup
  uses `imbot.v2.Bot.list` (replacing `imbot.bot.list` + the legacy `imbot.list` fallback);
  bot teardown uses `imbot.v2.Bot.unregister` (replacing `imbot.unregister`). Bot
  registration intentionally stays on v1 `imbot.register` — v2 `imbot.v2.Bot.register`
  changes the event-delivery model (per-event handler URLs → `eventMode`), which would
  require rewriting the inbound event parser. No user-facing behavior change.

### Fixed

- **Reply-language pin no longer contradicts the user's message** — The
  language pin introduced for mixed-language replies keyed off the channel
  client locale (Telegram `language_code`). A Vietnamese user running an
  English Telegram UI got "Every reply MUST be written entirely in English"
  injected over a Vietnamese question — conflicting instructions that made
  weak models code-switch harder (English phrases and garbage tokens inside
  Vietnamese replies). The pin now resolves from the writing script of the
  message itself first (Vietnamese diacritics, CJK ideographs without kana,
  hangul — scripts that are unambiguous at rune level), falls back to a
  supported non-English client locale (covering accentless Vietnamese from a
  vi-UI user), and never pins English: English is the neutral default models
  match naturally, so en/unknown locales keep the locale-agnostic
  "match the user's language" guidance. Japanese is detected (kana) and
  deliberately left unpinned; Spanish/French accents cannot trigger a
  Vietnamese pin. i18n status notices are unchanged (still client locale).
- **Failed runs no longer erase the user's message from session history** —
  When a run failed before its first history flush (e.g. an iteration-0
  provider failure such as a gateway 524), the user's input message was never
  persisted to the session. The turn left no trace: every later reply behaved
  as if the message had never been sent ("agent only received my first
  message"), even though traces proved the full text reached the run. The
  pipeline error path now persists the unflushed input (enriched media form
  when the media stage ran) before returning the error, using a
  cancellation-proof context. Resume runs skip this (their input was already
  flushed by the earlier attempt's checkpoint), as does any turn whose
  identical message is already the latest user turn in history — covering
  verifier continuation passes and fresh-fallback resumes without duplicates.
- **Provider retry hang + silent run failures on chat channels** — A run whose
  provider call kept failing left the user staring at a frozen
  "Provider busy, retrying... (2/3)" placeholder with no error and no reply.
  Three compounding defects: (1) HTTP 524 (Cloudflare origin timeout — common
  for LLM gateways in front of slow/free origins) was non-retryable, so the
  final attempt aborted the run; now 520/522/524 retry like other 5xx.
  (2) `Retry-After` was honoured verbatim with no cap — a gateway advertising
  `Retry-After: 3600` parked the turn for an hour; it is now capped at 30s
  everywhere it is honoured (`providers.computeDelay`, the pipeline recovery
  engine's `BackoffRetryAfter`, and the reliability coordinator's armed
  cooldown, which previously grew uncapped and made subsequent admission
  checks abort deterministically). (3) Run failures on external channels
  (Telegram, FB, …) suppressed the error with an empty outbound — which the
  dispatch layer drops before any channel sees it, leaving the retry
  placeholder as the last visible state; channels now receive a short
  localized notice (`status.run_failed`, all 5 catalogs) in the sender's
  locale, and cancelled runs likewise get the localized cancelled notice
  instead of a dropped empty outbound. The same failure notice replaces the
  silent suppression in the subagent announce path. Long-message coalescing
  was re-verified against production traces: the agent does receive the full
  merged text — the perceived data loss was this silent failure.
- **Channel replies pinned to the sender's language** — Agents replying on
  Telegram (especially via small/free models) code-switched: Vietnamese replies
  sprinkled with English words or garbled tokens, despite the "match the user's
  language" line in the AGENTS_CORE.md context file. The gateway never pinned
  the reply language because channel inbounds carried no locale (only WS
  `connect` and HTTP `Accept-Language` set one, and the context does not cross
  the message bus). Telegram now propagates the sender's client language
  (`language_code`) as `user_locale` inbound metadata; the consumer injects it
  via `store.WithLocale`, and the system prompt emits a mandatory `## LANGUAGE`
  section pinning the reply language for supported locales (`en`, `vi`, `zh`;
  regional variants normalize, unknown locales pin nothing). The recency
  reminder is updated to "reply in <language> only" when pinned. The Web UI
  prompt preview reflects the pin when the caller's locale is set.
- **Telegram: agent only received the first fragment of long messages** — The
  Telegram client splits an outbound message longer than 4096 chars into several
  consecutive messages, and each part previously reached the agent as its own
  run (`gateway.inbound_debounce_ms` defaults to 0, which disables text merging
  in the shared bus debouncer; only media has a floor). The Telegram channel now
  coalesces plain-text parts per chat|sender|topic: a silence window (default
  1000ms, configurable via `channels.telegram.text_coalesce_ms`, `0` = off)
  flushes them as one inbound with newline-joined content and all part message
  IDs seeded into `merged_message_ids` for consumer dedup. Media and album
  messages keep their existing paths (album aggregator + media debounce floor).

### Added

- **Telegram `/skills` command + skill shortcuts in the `/` bot menu** — Typing `/`
  in Telegram now shows frequently used skills (`cook`, `plan`, `fix`, `review`,
  `test` by default) next to the built-in commands, configurable per channel via
  `channels.telegram.menu_skills` (nil = defaults, `[]` = none; DB instances use
  `menu_skills` in instance config). Telegram bot commands only accept
  `[a-z0-9_]`, so entries are plain `/cook`-style (which already activate skills
  via the agent's slash-command resolver); `/gc:cook …` spelling still works when
  typed manually. New `/skills` command replies instantly (no LLM call) with the
  full skill list and descriptions, HTML-escaped, chunked under Telegram's 4000-
  char limit, capped at 50 entries, and filtered by group/topic skill whitelists.
  Skills are injected into the channel via the new `WithSkillsLister` option
  (backed by `skills.Loader`), wired through both the DB-instance factory and
  the config-fallback path.

- **Built-in testing skills: `security-audit`, `loadtest`, `netstress`, `ssl-audit`** —
  Pre-production testing skill set. `security-audit`: authorized web/host
  assessment (nmap recon, TLS review, header baseline, nikto, scoped sqlmap
  injection checks, auth/session review, severity-ranked findings report).
  `loadtest`: HTTP Layer-7 capacity testing with wrk/hey ramp profiles, SLO
  verdicts, and server-side bottleneck correlation. `netstress`: Layer-4
  resilience testing on owned infrastructure (iperf3 throughput, rate-capped
  hping3 connection tests, concurrency ceilings, saturation behavior).
  `ssl-audit`: TLS health check (cert chain/expiry, protocol/cipher hygiene,
  HSTS, OCSP stapling) with openssl fallbacks. All four declare system deps in
  frontmatter (`deps:`) so the existing install-deps flow provisions them
  (nmap/nikto/wrk/hey/iperf3/curl/openssl + pip sqlmap on the Docker full
  variant), and each opens with a mandatory authorization gate restricting use
  to requester-owned or explicitly authorized targets.

- **Task detail dialog shows the full task UUID with one-click copy** — the
  short identifier (`T-015-cc8e`) carries only the last four hex characters of
  the UUID, while the agent-facing `team_tasks` tool and RPCs take the full
  UUID, so a human had no way to name a task to the lead from the dashboard.

- **Dashboard can cancel and retry stuck team tasks** — new WS RPCs
  `teams.tasks.cancel` (any task not yet completed/cancelled; optional reason is
  posted as a comment) and `teams.tasks.retry` (stale / failed / cancelled /
  in_review, and blocked tasks that nothing blocks any more; a human comment is
  required and is both posted on the task and appended to the assignment prompt).
  Task detail dialog gets Retry and Cancel buttons. Previously these transitions
  were reachable only through the lead agent's `team_tasks` tool, so a task that
  ended up blocked or stale could not be recovered from the UI (#506).

- **Behavior UX sidecar delivery overrides** — Adds sidecar-generated Quick
  Acknowledgement and Intermediate Replies with provider/model, timeout, token,
  and char caps. Effective config resolves Channel > Agent > Workspace, with
  agent overrides stored in `other_config.delivery_behavior`.

- **Built-in skill `workspace-organizing`** — closes #71. Discipline skill that
  teaches agents to keep personal, team, and delegate workspaces tidy.
  Enforces a purpose-based folder convention with two modes: flat
  (`notes/`, `data/`, `outputs/`, `scripts/`, `archive/`) for ad-hoc work
  and project (`projects/<slug>/{docs,assets,source,reports,research}/`)
  for named multi-file work. Per-agent namespacing under
  `shared/<agent_key>/` prevents collisions in team workspaces. Integrates
  pre-write discovery via `vault_search`, `memory_search`, and
  `knowledge_graph_search` to surface related files before writing and
  avoid duplicates; documents Vault scope mirroring and id-routing rules.
- **Bitrix24 channel 2-way media (file) transfer** — Inbound media downloads via
  `imbot.v2.File.download` (one-time authenticated URL) with MIME preservation for
  images, PDFs, audio, and video. Outbound uploads via `imbot.v2.File.upload` (base64).
  Shared `media_max_mb` config knob (default 20 MB) caps both directions. Requires
  `imbot` OAuth scope (no `disk` scope needed). Inbound handled by new
  `internal/channels/bitrix24/download.go`; outbound by `send_media.go`. New
  `BaseChannel.HandleMessageMedia()` method centralizes media-aware message handling.
  See `docs/05-channels-messaging.md` § 16 (Bitrix24) for configuration.

- **Skill agent manage grants** — Adds per-agent skill edit/delete grants with
  backend checks, HTTP/WS support, SQLite and PostgreSQL schema updates, and web
  dashboard controls for granting and revoking manage access.

- **Packages Update Flow (Phase 2a: pip + npm)** — closes #900 (Phase 2a). Extends
  Phase 1 update infrastructure to pip and npm package sources. `/v1/packages/updates`
  now returns mixed-source results with an `availability: {github, pip, npm}` map.
  Multi-source UI with per-source filter pills; unavailable sources (binary not on PATH
  or Lite edition) hidden automatically. apk deferred to Phase 2b.
  See `docs/packages-pip-npm.md` for command matrix, runbook, and min versions.

- **Packages Update Flow (Phase 1: GitHub binaries)** — closes #900. Proactive
  "N updates available" badge + per-row `[Update]` + `[Update All]` on the
  Runtime & Packages page. Backend endpoints under `/v1/packages/updates*`
  (master-scope). ETag-aware polling (304 responses don't burn rate limit),
  stale-while-revalidate cache, atomic two-phase `.bak` swap with rollback.
  Pre-release detection via regex + GitHub API flag; semver ordering via
  `golang.org/x/mod/semver`; non-semver tags use string-inequality fallback
  with downgrade protection. WebSocket events `package.update.*` for owner
  clients. See `docs/packages-github.md` § "Updating Installed Packages".

### Changed

- **Behavior UX simplification** — Retires user-facing Tool Status Messages and
  deterministic tool-status channel text. Show Reasoning remains separate for
  debugging/testing, while Quick Acknowledgement and Intermediate Replies are
  delivery-only sidecar messages. Legacy `block_reply` config remains readable
  as an inherited Intermediate Replies default but is no longer exposed as a
  separate Web UI control.

- **ChatGPT Subscription (OAuth)** — default model and backend-owned model catalog
  now prefer `gpt-5.5`, with reasoning metadata and context-window defaults updated
  for provider-first model selection.

### Fixed

- **Anthropic model picker lists every model, not only the first 20** — the
  models request used the API's default page size and never followed
  `has_more` / `after_id`. It now asks for 1000 per page and follows the cursor
  (bounded to 20 pages); a failure on a later page keeps the models already
  fetched.

- **Queued agent runs no longer inherit the context of the session's first request (#1662)** — a run
  that waited behind an active one started from the context of the first `Enqueue` of that
  session. It got that request's team dispatch tracker, so the team create lock taken by
  `team_tasks` `list`/`search` was never released (all later calls for that team and chat
  blocked forever) and tasks it created were never dispatched; if that context was cancelled,
  the run was cancelled too. Each run now derives from the context of its own `Enqueue`.

- **Media tools work again for `claude_cli` agents and `/v1/tools/invoke` (#1649)** —
  `read_image`, `read_audio` and `read_video` failed with `agent budget wiring
  error: missing agent_context_window,agent_max_tokens` because the MCP bridge
  middleware and the `/v1/tools/invoke` handler never put the agent's context
  window and max tokens into the tool context. Both now start from the default
  budget and overwrite it from the agent row, and log a warning when the agent
  lookup returns an error. Subagents spawned through the bridge now inherit the calling
  agent's context window instead of the default.

- **Channel reload no longer hangs after a failed channel start (#1627)** —
  `PendingHistory.StopFlusher` waited on the flush goroutine's `stopped`
  channel even when `StartFlusher` had never run. Telegram starts its flusher
  only after `getMe` and long polling succeed, so a Telegram instance whose
  `Start()` failed (network down at boot) blocked `InstanceLoader.Reload`
  forever inside `Stop()` with the loader mutex held — every later channel
  save from the dashboard queued silently behind it and only a process
  restart recovered. The same wait sat in `LoadInstanceByID`, loader `Stop`
  and the timed-out-start cleanup path. `StopFlusher` now returns immediately
  when the flusher was never started and is idempotent (`sync.Once` around
  `close(stopCh)`, so a second `Stop()` no longer panics with
  `close of closed channel`); `StartFlusher` spawns at most one loop.

- **Quick Acknowledgement generated mode** — Generated acknowledgements now use
  the sidecar delivery generator instead of always falling back to fixed
  templates. Sidecar failures stay non-blocking and fall back to templates.

- **Intermediate Replies are sidecar-generated** — Tool-call progress no longer
  appends fixed "I'll use ..." text or relies on main-pipeline assistant content.
  Visible progress is generated from bounded delivery metadata and is kept out
  of session history.

- **Multi-attachment messages no longer trigger N agent replies (#63).**
  Three coalescing surfaces hardened so a single user action produces ONE
  agent run regardless of how the platform delivers attachments:
  1. **Bus debouncer** — removed the media-bypass shortcut that fired
     immediately for any message with attachments; media now goes through
     the same per-(channel, chatID, senderID, agentID) silence window as
     text. Media-floor (`max(configured, mediaFloor)`) guarantees a
     minimum window when attachments are present so multi-file uploads
     coalesce. Dedup seed prevents the same `MessageID` from being
     buffered twice on bursty arrivals.
  2. **Web Chat debouncer** (`internal/gateway/methods/chat_debounce.go`) —
     parallel structure for `/v1/chat/completions` streaming: per-session
     buffer + media floor + Take/Discard semantics for flush/cancel
     control. Merges queued payloads at flush time (latest params win;
     text concatenated newline-separated).
  3. **Telegram album aggregator** (`internal/channels/telegram/album_aggregator.go`) —
     channel-layer coalescing for albums. Telegram delivers a media-group
     (multiple photos/videos shared as one user action) as N separate
     `Message` updates sharing a `MediaGroupID`. The aggregator buffers
     by `(chatID, MediaGroupID)` after all access gates pass, pins the
     sender on first arrival as a security tripwire, and dispatches ONE
     `processResolvedMessage` call with all members on a 500ms silence
     window. `Stop()` synchronously drains pending buffers before
     `pollCancel` so in-flight albums always publish.

  Cross-surface invariants (see CONTRIBUTING.md → "Multi-attachment
  coalescing"): no media bypass, media floor on every surface,
  drop-and-log dual caps, no `time.Timer.Reset` (use `AfterFunc` +
  `Stop`), sender pin on first arrival, post-stop pushes rejected
  with warn log.

- **Upstream critical security remediation** — hardens gateway no-token fallback,
  Feishu/Lark and Pancake webhooks, sandbox path/write handling, tenant-admin
  checks for mutable HTTP surfaces, and Lite hook schema migration verification.

- **SecureCLI runtime npm binaries** — binary discovery and credentialed exec now
  resolve tools installed under the GoClaw runtime directories, including
  `{runtimeDir}/npm-global/bin`, and support single-binary npm package aliases
  such as `openrouter-cli` exposing `orc`.

### Breaking Changes

- **Context pruning now opt-in.** Previously tool-result trimming ran by default
  for all providers; now requires explicit `contextPruning.mode: "cache-ttl"` in
  `config.agents.defaults` to enable. Matches upstream TS design and prevents
  silent prompt-cache invalidation on Anthropic.

  Migration — add to `config.json5`:
  ```json5
  agents: {
    defaults: {
      contextPruning: { mode: "cache-ttl" }
    }
  }
  ```

### New Features

- **Pancake private-reply (comment → DM).** Enables a one-time DM to commenters
  after the public reply. Stateless on GoClaw side — no DB dedup table, no
  in-memory state:
  - Config: `features.private_reply` (bool) + `private_reply_message` (text).
  - **Template variables** `{{commenter_name}}` and `{{post_title}}` with
    literal-replace semantics (pre-sanitizes `{{`/`}}` from var values to
    prevent var-in-var substitution).
  - Empty `private_reply_message` → English fallback constant.
  - **Dedup strategy**: webhook-level comment_id dedup (already in
    `comment_handler.go`) + Facebook's per-comment idempotent `private_replies`
    endpoint handle duplicates platform-side. No GoClaw state required.
  - No DB migration.

### Improvements

- **Context pruning cleanup.** Removed redundant Pass 0 (per-result 30% guard),
  deduplicated double prune call per iteration, added SanitizeHistory to
  PruneStage for broken tool_use/tool_result pair cleanup.
- **Context pruning config backfill (migration).** Agents with existing custom
  `context_pruning` config (e.g., `softTrimRatio`, `keepLastAssistants`) but
  missing a `mode` field get auto-backfilled with `mode: "cache-ttl"` to
  preserve their intent after the opt-in flip. Rows with NULL config stay
  NULL (new opt-in default applies). PG migration 51; SQLite schema v19.
- **Pancake channel metadata routing.** Whitelist in
  `internal/channels/routing_metadata.go` now preserves `post_id` and
  `display_name` across the inbound → outbound hop so the private-reply
  template variables survive the agent pipeline round-trip.

### Fixed

- **Skill grant tenant isolation.** Agent skill grants now validate both the
  skill and agent tenant scope before insert, revoke, grant listing, or
  can-manage checks. Visibility auto-promote/auto-demote updates are scoped to
  the calling tenant or system skills so one tenant cannot mutate another
  tenant's skill.

- **Agent provider switching.** Saving an agent after changing provider/model now
  handles cleared ChatGPT OAuth routing config without writing SQL NULL into
  NOT NULL JSON config columns.

## Project Status

### Implemented & Tested in Production

- **Agent management & configuration** — Create, update, delete agents via API and web dashboard. Agent types (`open` / `predefined`), agent routing, and lazy resolution all tested.
- **Telegram channel** — Full integration tested: message handling, streaming responses, rich formatting (HTML, tables, code blocks), reactions, media, chunked long messages.
- **Seed data & bootstrapping** — Auto-onboard, DB seeding, migration pipeline tested end-to-end.
- **User-scope & content files** — Per-user context files (`user_context_files`), agent-level context files (`agent_context_files`), virtual FS interceptors, per-user seeding (`SeedUserFiles`), and user-agent profile tracking all implemented and tested.
- **Core built-in tools** — File system tools (`read_file`, `write_file`, `edit_file`, `list_files`, `search`, `glob`), shell execution (`exec`), web tools (`web_search`, `web_fetch`), and session management tools tested in real agent loops.
- **Memory system** — Long-term memory with pgvector hybrid search (FTS + vector) implemented and tested with real conversations.
- **Agent loop** — Think-act-observe cycle, tool use, session history, auto-summarization, and subagent spawning tested in production.
- **WebSocket RPC protocol (v3)** — Connect handshake, chat streaming, event push all tested with web dashboard and integration tests.
- **Store layer (PostgreSQL)** — All PG stores (sessions, agents, providers, skills, cron, pairing, tracing, memory, teams) implemented and running.
- **Browser automation** — Rod/CDP integration for headless Chrome, tested in production agent workflows.
- **Lane-based scheduler** — Main/subagent/team/cron lane isolation with concurrent execution tested. Group chats support up to 3 concurrent agent runs per session with adaptive throttle and deferred session writes for history isolation.
- **Security hardening** — Rate limiting, prompt injection detection, CORS, shell deny patterns, SSRF protection, credential scrubbing all implemented and verified.
- **Web dashboard** — Channel management, agent management, pairing approval, traces & spans viewer, skills, MCP, cron, sessions, teams, and config pages all implemented and working.
- **Prompt caching** — Anthropic (explicit `cache_control`), OpenAI/MiniMax/OpenRouter (automatic). Cache metrics tracked in trace spans and displayed in web dashboard.
- **Agent delegation** — Inter-agent task delegation with permission links, sync/async modes, per-user restrictions, concurrency limits, and hybrid agent search. Tested in production.
- **Agent teams** — Team creation with lead/member roles, shared task board (create, claim, complete, search, blocked_by dependencies), team mailbox (send, broadcast, read). Tested in production.
- **Evaluate loop** — Generator-evaluator feedback cycles with configurable max rounds and pass criteria. Tested in production.
- **Delegation history** — Queryable audit trail of inter-agent delegations. Tested in production.
- **Skill system** — BM25 search, ZIP upload, SKILL.md parsing, and embedding hybrid search. Tested in production.
- **MCP integration** — stdio, SSE, and streamable-http transports with per-agent/per-user grants. Tested in production.
- **Cron scheduling** — `at`, `every`, and cron expression scheduling. Tested in production.
- **Docker sandbox** — Isolated code execution in containers. Tested in production.
- **Text-to-Speech** — OpenAI, ElevenLabs, Edge, MiniMax providers. Tested in production.
- **HTTP API** — `/v1/chat/completions`, `/v1/agents`, `/v1/skills`, etc. Tested in production. Interactive Swagger UI at `/docs`.
- **API key management** — Multi-key auth with RBAC scopes, SHA-256 hashed storage, show-once pattern, optional expiry, revocation. HTTP + WebSocket CRUD. Web UI for management.
- **Hooks system** — Event-driven hooks with command evaluators (shell exit code) and agent evaluators (delegate to reviewer). Blocking gates with auto-retry and recursion-safe evaluation.
- **Media tools** — `create_image` (DashScope, MiniMax), `create_audio` (OpenAI, ElevenLabs, MiniMax, Suno), `create_video` (MiniMax, Veo), `read_document` (Gemini File API), `read_image`, `read_audio`, `read_video`. Persistent media storage with lazy-loaded MediaRef.
- **Additional provider modes** — Claude CLI (Anthropic via stdio + MCP bridge), Codex (OpenAI gpt-5.3-codex via OAuth).
- **Google Cloud Vertex AI provider** — Enterprise GCP integration via Vertex OpenAI-compatible endpoint. OAuth2 service account auth (inline JSON or file path) with automatic token refresh, plus Application Default Credentials (ADC) for GKE/Cloud Run/Compute Engine. Regional endpoints for data residency (e.g. `asia-southeast1`, `us-central1`). Addresses [#576](https://github.com/nextlevelbuilder/goclaw/issues/576).
- **Knowledge graph** — LLM-powered entity extraction, graph traversal, force-directed visualization, and `knowledge_graph_search` agent tool.
- **Memory management** — Admin dashboard for memory documents (CRUD, semantic search, chunk/embedding details, bulk re-indexing).
- **Persistent pending messages** — Channel messages persisted to PostgreSQL with auto-compaction (LLM summarization) and monitoring dashboard.
- **Heartbeat system** — Periodic agent check-ins via HEARTBEAT.md checklists with suppress-on-OK, active hours, retry logic, and channel delivery.

### Implemented but Not Fully Tested

- **Slack** — Channel integration implemented, not yet validated with real users.
- **Other messaging channels** — Discord, Zalo OA, Zalo Personal, Feishu/Lark, WhatsApp channel adapters are implemented but have not been tested end-to-end in production. Only Telegram has been validated with real users.
- **OpenTelemetry export** — OTLP gRPC/HTTP exporter implemented (build-tag gated). In-app tracing works; external OTel export not validated in production.
- **Tailscale integration** — tsnet listener implemented (build-tag gated). Not tested in a real deployment.
- **Redis cache** — Optional distributed cache backend (build-tag gated). Not tested in production.
- **Browser pairing** — Pairing code flow implemented with CLI and web UI approval. Basic flow tested but not validated at scale.
