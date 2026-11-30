# Upstream sync runbook

How this fork absorbs a new GoClaw release. Written after the 3.15.0-beta.250
sync (~240 upstream changes, 1,117 fork-only files preserved), so the numbers
below come from a real run.

## Why not `git merge upstream/dev`

The fork's history was rewritten, so it shares no commit with upstream. `git
merge` therefore has no merge base: it either fails or treats every file as a
conflict. The sync instead synthesizes a base tree file by file and merges
through it (`scripts/sync-upstream.sh`).

## Cadence

Every two weeks, or sooner when upstream ships a provider fix or a security
advisory. Each sync costs roughly what the diff touches: the 3.15 sync had 45
conflicted files and 157 files changed on both sides.

## 1. Pick the base

The base is the upstream tag the fork **already absorbed**, never the newest
tag. It must be older or equal to the newest tag whose changes are already in
the fork; otherwise the changes between the two tags disappear from the diff and
the merge silently skips them.

```bash
git fetch --no-tags https://github.com/nextlevelbuilder/goclaw \
  refs/tags/v3.15.0-beta.250:refs/tags/upstream-315-target
git tag --list 'upstream-*'          # what the fork already absorbed
```

Record the base and target tags in the plan for the sync before touching code.

## 2. Report the conflict set

```bash
scripts/sync-upstream.sh --base v3.15.0-beta.200 --target v3.15.0-beta.250
```

The script fetches both tags, builds the base tree, chains `base → fork` and
`base → target`, and runs `git merge-tree --write-tree`. It writes objects only:
no commit, no ref, no working-tree change. It prints the conflicted files and
the files changed on both sides.

Add `--override` for every path both sides add independently — with no base
entry git cannot merge it. The recurring case is migrations, because the fork
numbers its own files in the same `000NNN` space:

```bash
scripts/sync-upstream.sh --base TAG --target TAG \
  --override migrations/000098_vault_document_chunks.up.sql \
  --override migrations/000098_vault_document_chunks.down.sql
```

Verify the numbers against the plan's estimate; the script's count is
authoritative, and any difference means the fork moved since the plan was
written.

## 3. Merge and resolve

```bash
git checkout -B merge-upstream-<version> <fork-ref>
git merge --no-ff <upstream-synth-commit>   # or replay the script's steps by hand
```

Resolve by intent, never by side: keep the fork feature and take the upstream
change it collided with. Grouped by area, the rules that held for 3.15:

| Area | Rule |
|---|---|
| `internal/config/*` | keep fork keys and forks' defaults, take upstream's new keys and comments |
| `internal/providers/*` | take upstream streaming/thinking/tool-call logic, keep the fork's extra providers and watchdog retries |
| `internal/agent/*`, `internal/pipeline/*` | upstream owns loop and compaction; keep the fork's hooks, and check both sides' tests still pass |
| `internal/http/*`, `internal/gateway/*`, `cmd/*` | union routes and RPC registrations; adapt the fork's call-sites to changed signatures |
| `internal/store/*`, `internal/scheduler/*`, `internal/tools/*` | upstream, except where the fork added fields the scheduler or tools read |
| `internal/i18n/*` | union every catalog then de-duplicate — a duplicate key in a Go map literal is a compile error |
| `ui/web/*`, `docs/*`, `README.md`, `Dockerfile`, `CHANGELOG.md` | merge both, and fix the numbers the docs state (provider count, channel count, image tags) |

Rules learned the hard way:

- A file changed on both sides can still be semantically wrong even when git
  merged it without a marker. In 3.15, `internal/http/providers.go` lost
  `updates["settings"] = rawSettings` and no test outside that package noticed.
- A conflict-free merge can still break a call-site: upstream scoped
  `tools.TaskScope` to the origin session, and the fork's `subagents.cancel`
  silently stopped cancelling live runs.
- Re-run `git diff --diff-filter=D <fork-ref> HEAD` after resolving. It must be
  empty: the merge may not delete a fork file.

## 4. Validate

```bash
go build ./... && go build -tags sqliteonly ./...
go vet ./...
go test ./...                                  # compare with the baseline list
TEST_DATABASE_URL=... go test -tags integration ./tests/integration/ ./tests/invariants/...
cd ui/web && pnpm install && pnpm build
```

Keep a baseline of the failures the environment produces before the merge (this
repo's is `plans/261130-2212-upstream-315-merge/assets/baseline-failures.txt`:
Windows path/symlink/npm cases) and compare test by test, not package by
package.

Then prove nothing was dropped:

```bash
python plans/261130-2212-upstream-315-merge/assets/verify-completeness.py .
```

It divides every shared path into three classes: the fork never touched it (head
must equal the new tag), only the fork touched it (head must equal the fork),
and both touched it (every line upstream added must survive). Exit 0 is the gate.

Audit the files changed on both sides by reading what upstream did to each one;
a per-file verdict is the only way to catch a semantic loss like the one above.

## 5. Migrations

The two chains are separate on purpose (see `plans/261130-2212-upstream-315-merge/phase-02-migration-ledger.md`):

| Ledger | Location | Contents | Version constant |
|---|---|---|---|
| upstream | `migrations/` | upstream 1..99, byte-identical | `forkmigrations.UpstreamVersion` = 99 |
| fork | `migrations/fork/` | fork 1..31, renumbered from 097, 099, 100..128 | `forkmigrations.Version` = 31 |
| upstream (SQLite) | `internal/store/sqlitestore/schema.go` | 1..60 | `SchemaVersion` = 60 |
| fork (SQLite) | `internal/store/sqlitestore/fork_schema.go` | 1..30 | `ForkSchemaVersion` = 30 |

Renumbering map: fork `097`→`1`, `099`→`2`, `100..128`→`3..31`. The old
`000098_channel_message_archive` was dropped because it is byte-identical to
upstream's `000097`.

When upstream adds migrations, they land in `migrations/` under their own names
and `UpstreamVersion` moves with them. When the fork needs schema, add the file
under `migrations/fork/` with the next free fork number and bump
`forkmigrations.Version`; do the same for SQLite with `fork_schema.go` and
`ForkSchemaVersion`. Never renumber an existing fork migration: the ledger
records what already ran.

A database that has not been converted yet keeps the legacy ledger until
`goclaw migrate up` runs the conversion once, in a single transaction, after a
mandatory backup. A pre-5.1.0 binary must not run against a converted database;
it refuses to start instead of writing to the wrong ledger.

## 6. Release

Bump the version, add a changelog entry that names the absorbed upstream tag,
and warn in the release notes when the release needs the migration conversion.
Tag `vX.Y.Z`, let `release-fork.yaml` build and push, then run the release
checklist.

## Review this document

The numbers and file paths here rot. Re-read it during every release and fix
what changed; a runbook nobody re-reads is worse than none.
