#!/usr/bin/env python3
"""Prove the 3.15.0-beta.250 merge dropped no upstream change.

The fork and upstream share no history, so phase 3 merged a synthesized base
tree into the fork instead of a real merge base:

  pre    = fork parent   077a9080
  base   = synthetic base b13bf8cc  (upstream beta.200 with per-file overrides)
  target = upstream tip  44072f20   (tag upstream-315-target, beta.250)
  head   = the merge result

Every path shared by all four trees falls into one class, each with a check
that does not require guessing anyone's intent:

  A  pre == base            fork never changed it, so head must equal target.
                            A non-whitespace difference is a silent gap.
  B  pre != base, base == target
                            upstream never moved it, so head must equal pre.
                            A non-whitespace difference means the merge edited
                            a fork file for no upstream reason.
  C  pre != base != target  both sides diverge and upstream moved. head must
                            contain every line upstream added. Lines that are
                            genuinely gone are listed in ALLOWED_LINES with the
                            reason (the fork replaced that code on purpose).
  D  absent from base+pre  upstream added the file after the base, so head must
                            contain it. A file present but edited is reported as
                            an adaptation: a new upstream file sometimes has to
                            call the fork's signatures. Skipping this class hid
                            a dropped new upstream file until it was added.
  E  absent from pre only  the path existed at the base and the fork already
                            excluded it (upstream's own plans/, the v3 modals it
                            removed). Informational: excluded by design.

Whitespace-only differences count as equal: phase 3 ran gofmt over the
resolved files, so alignment differs while the code does not.

Usage: python verify-completeness.py [repo]
Exit code 0 means no violations.
"""

from __future__ import annotations

import subprocess
import sys
from pathlib import Path

PRE = "077a9080"
BASE = "b13bf8cc"
TARGET = "44072f20"
HEAD = "HEAD"

ASSETS = Path("plans/261130-2212-upstream-315-merge/assets")

# Files edited after the merge commit on purpose (fixes, tests, ratchets).
POST_MERGE = {
    "cmd/gateway_methods.go",
    "cmd/gateway_subagent_cancel_scope_test.go",
    "internal/http/providers.go",
    "internal/agent/adaptive_thinking.go",
    "internal/agent/adaptive_thinking_test.go",
    "internal/channels/telegram/session_prefs.go",
    "internal/channels/telegram/commands_prefs_test.go",
    "internal/tools/subagent_config.go",
    ".github/workflows/release-fork.yaml",
    "internal/i18n/catalog_parity_test.go",
    "internal/i18n/testdata/catalog_parity_baseline.json",
    "ui/web/src/__tests__/i18n-locale-key-parity.test.ts",
    "ui/web/src/i18n/parity-baseline.json",
    ".github/workflows/ci.yaml",
    "docs/14-skills-runtime.md",
    "CHANGELOG.md",
    "README.md",
    "ui/web/src/i18n/locales/en/chat.json",
    "ui/web/src/i18n/locales/vi/chat.json",
    "ui/web/src/i18n/locales/zh/chat.json",
    "ui/web/src/i18n/locales/ko/chat.json",
    "ui/web/src/i18n/locales/ru/chat.json",
    "ui/web/src/i18n/locales/vi/agents.json",
    "ui/web/src/i18n/locales/zh/agents.json",
    "ui/web/src/i18n/locales/ko/agents.json",
    "ui/web/src/i18n/locales/ru/agents.json",
    "ui/web/src/i18n/locales/en/providers.json",
    "ui/web/src/i18n/locales/vi/providers.json",
    "ui/web/src/i18n/locales/zh/providers.json",
    "ui/web/src/i18n/locales/ko/providers.json",
    "ui/web/src/i18n/locales/ru/providers.json",
}

# Upstream lines that legitimately never reach the merged tree: (path, fragment
# of the line, why). Phase 3 decided each of these; anything not matched here
# fails the run, so a new loss cannot hide behind the allowlist.
ALLOWED_LOSSES: list[tuple[str, str, str]] = [
    ("README.md", "20+ LLM Providers", "fork keeps its own provider list, extended with Requesty"),
    ("README.md", "`latest-base`", "fork publishes version tags, not upstream's channel names"),
    ("cmd/auth.go", "Use model prefix", "fork generalised the example to <model> for every alias"),
    ("cmd/gateway_cron_test.go", "handler := makeCronJobHandler", "fork handler takes a different argument list"),
    ("docs/14-skills-runtime.md", "| Full | `full` |", "merge kept the fork's testing-tools wording in that row"),
    ("internal/pipeline/context_stage.go", "Compute overhead tokens", "merge dropped the early block and calls budgetOverheadTokens once, later"),
    ("internal/pipeline/pipeline.go", "// AbortRun:", "comment only; the stop reason exists in the merged file"),
    ("internal/pipeline/think_stage.go", "if errors.Is(err, ErrContextBudgetExceeded) {", "merged check also covers isFinalRequestBudgetErr"),
    ("internal/providers/anthropic.go", "Legacy manual thinking still needs", "comment moved to the request builder"),
    ("internal/providers/anthropic.go", "Adaptive thinking (Claude 4.7+", "comment moved to the request builder"),
    ("internal/providers/anthropic.go", 'httpReq.Header.Set("anthropic-beta"', "header is set through the betas slice and the adapter"),
    ("internal/providers/ollama.go", "Ollama emits tool calls", "comment rewritten when the per-chunk collection was transplanted"),
    ("internal/providers/ollama.go", "then a final done=true chunk", "comment rewritten when the per-chunk collection was transplanted"),
    ("internal/providers/ollama.go", "them from every chunk", "comment rewritten when the per-chunk collection was transplanted"),
    ("internal/providers/ollama.go", "repeats calls already seen", "comment rewritten when the per-chunk collection was transplanted"),
    ("internal/providers/ollama.go", "executing a tool twice", "comment rewritten when the per-chunk collection was transplanted"),
    ("internal/store/sqlitestore/subagent-tasks_test.go", "ListByParent(ctxA, rootAID", "fork signature takes an archived flag"),
    ("internal/tools/web_search.go", "force a specific provider", "fork list also names searxng; superset of upstream's"),
    ("internal/upgrade/version.go", "const RequiredSchemaVersion", "fork aliases the constant to the upstream ledger version"),
    ("ui/web/src/types/provider.ts", '"off", "auto", "none"', "merged list also accepts adaptive"),
    ("docs/14-skills-runtime.md", "| Latest | `latest` |", "rewritten to the tag pattern the fork actually publishes"),
    ("docs/14-skills-runtime.md", "| Base | `base` |", "the fork publishes no base variant; the row became the API-only build"),
    ("docs/14-skills-runtime.md", "the case for the `base` variant", "reworded: that variant is not published"),
    ("ui/web/src/i18n/locales/vi/agents.json", '"maxDesc":', "translated after the merge"),
    ("ui/web/src/i18n/locales/zh/agents.json", '"maxDesc":', "translated after the merge"),
    ("ui/web/src/i18n/locales/ko/agents.json", '"maxDesc":', "translated after the merge"),
    ("ui/web/src/i18n/locales/ru/agents.json", '"maxDesc":', "translated after the merge"),
]

IGNORED_PREFIXES = ("import ", "package ", "//go:build", "// +build")


def git_bytes(*args: str, repo: Path) -> bytes:
    out = subprocess.run(["git", *args], cwd=repo, capture_output=True)
    if out.returncode != 0:
        raise SystemExit(f"git {' '.join(args)} failed: {out.stderr.decode(errors='replace')}")
    return out.stdout


def tree_hashes(ref: str, repo: Path) -> dict[str, str]:
    entries: dict[str, str] = {}
    for record in git_bytes("ls-tree", "-r", "-z", ref, repo=repo).split(b"\0"):
        if not record:
            continue
        meta, _, path = record.partition(b"\t")
        parts = meta.split(b" ")
        if len(parts) != 3 or parts[1] != b"blob":
            continue
        entries[path.decode("utf-8", errors="replace")] = parts[2].decode()
    return entries


_blobs: dict[str, str] = {}


def blob_text(sha: str, repo: Path) -> str:
    if sha not in _blobs:
        _blobs[sha] = git_bytes("cat-file", "blob", sha, repo=repo).decode("utf-8", errors="replace")
    return _blobs[sha]


def squash(text: str) -> str:
    return "".join(text.split())


def upstream_added_lines(path: str, repo: Path) -> list[str]:
    diff = git_bytes("diff", "-U0", BASE, TARGET, "--", path, repo=repo).decode("utf-8", errors="replace")
    added = []
    for line in diff.splitlines():
        if not line.startswith("+") or line.startswith("+++"):
            continue
        body = line[1:].strip()
        if not body or body.startswith(IGNORED_PREFIXES):
            continue
        added.append(body)
    return added


def read_asset(name: str) -> set[str]:
    path = ASSETS / name
    if not path.exists():
        return set()
    paths = set()
    for line in path.read_text(encoding="utf-8").splitlines():
        line = line.strip()
        if not line or line.startswith("#"):
            continue
        # conflicts.txt is "hunks path"; the auto-merged asset is one path per line.
        paths.add(line.split()[-1])
    return paths


def main() -> int:
    repo = Path(sys.argv[1] if len(sys.argv) > 1 else ".").resolve()
    pre, base = tree_hashes(PRE, repo), tree_hashes(BASE, repo)
    target, head = tree_hashes(TARGET, repo), tree_hashes(HEAD, repo)

    conflicts = read_asset("conflicts.txt")
    auto_merged = read_asset("auto-merged-both-sides.txt")

    silent_gaps: list[str] = []
    fork_drift: list[str] = []
    lost_lines: list[tuple[str, str]] = []
    missing_additions: list[str] = []
    adapted: list[str] = []
    classes = {"A": 0, "A-format": 0, "B": 0, "B-format": 0, "C": 0, "D": 0, "E": 0}
    deleted: list[str] = []
    used: set[int] = set()

    for path in sorted(set(target) - set(pre)):
        if path in base:
            classes["E"] += 1
            continue
        classes["D"] += 1
        if path not in head:
            missing_additions.append(path)
        elif head[path] != target[path]:
            adapted.append(path)

    for path in sorted(set(pre) & set(base) & set(target)):
        head_hash = head.get(path)
        if head_hash is None:
            deleted.append(path)
            continue
        head_text = blob_text(head_hash, repo)

        if pre[path] == base[path]:
            if head_hash == target[path]:
                classes["A"] += 1
            elif squash(head_text) == squash(blob_text(target[path], repo)):
                classes["A-format"] += 1
            else:
                silent_gaps.append(path)
            continue

        if base[path] == target[path]:
            if head_hash == pre[path]:
                classes["B"] += 1
            elif path in POST_MERGE or squash(head_text) == squash(blob_text(pre[path], repo)):
                classes["B-format"] += 1
            else:
                fork_drift.append(path)
            continue

        classes["C"] += 1
        present = {" ".join(line.split()) for line in head_text.splitlines()}
        for line in upstream_added_lines(path, repo):
            if " ".join(line.split()) in present:
                continue
            for i, (allowed_path, fragment, _) in enumerate(ALLOWED_LOSSES):
                if path == allowed_path and fragment in line:
                    used.add(i)
                    break
            else:
                lost_lines.append((path, line))

    print(f"A fork untouched, equals target: {classes['A']} (+{classes['A-format']} whitespace-only)")
    print(f"B fork changed, equals pre:      {classes['B']} (+{classes['B-format']} whitespace-only)")
    print(f"D upstream-added after base:     {classes['D']} (head must carry them)")
    print(f"E excluded by the fork earlier:  {classes['E']} (kept excluded by design)")
    print(f"C both diverged:                 {classes['C']} "
          f"(recorded: {len(conflicts)} conflicts, {len(auto_merged)} auto-merged)")
    print(f"deleted in head: {len(deleted)}")
    print(f"silent gaps (A): {len(silent_gaps)}")
    print(f"fork drift (B): {len(fork_drift)}")
    print(f"upstream lines missing from head (C): {len(lost_lines)}")
    print(f"upstream-added files missing from head (D): {len(missing_additions)}")
    print(f"upstream-added files adapted by the fork (D): {len(adapted)}")

    for path in missing_additions:
        print(f"  MISSING ADDITION {path}")
    for path in adapted:
        print(f"  ADAPTED {path}")
    for path in silent_gaps:
        print(f"  SILENT GAP {path}")
    for path in fork_drift:
        print(f"  FORK DRIFT {path}")
    for path in deleted:
        print(f"  DELETED {path}")
    unused = [entry for i, entry in enumerate(ALLOWED_LOSSES) if i not in used]
    print(f"allowlist entries used: {len(used)}/{len(ALLOWED_LOSSES)} (unused means the code moved on)")
    for path, line in lost_lines:
        print(f"  LOST {path}: {line[:160]}")
    for path, fragment, reason in unused:
        print(f"  STALE ALLOW {path}: {fragment} ({reason})")

    return 0 if not silent_gaps and not fork_drift and not lost_lines and not missing_additions and not deleted else 1


if __name__ == "__main__":
    raise SystemExit(main())
