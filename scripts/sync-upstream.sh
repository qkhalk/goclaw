#!/usr/bin/env bash
#
# Report what a merge from an upstream GoClaw tag would conflict on.
#
# The fork and upstream share no git history, so `git merge upstream/dev` is
# meaningless: there is no merge base. This script rebuilds one file by file and
# runs `git merge-tree`, which writes a tree and reports conflicts without
# touching the working tree, the index or any ref.
#
#   base   = the upstream tag the fork already absorbed
#            plus any --override path taken from the target (see below)
#   fork   = --fork (default HEAD)
#   target = the upstream tag to absorb
#
# Overrides exist because a path can be added independently on both sides, which
# git cannot merge without a base entry: giving the base the target's blob turns
# the add/add conflict into "ours changed, theirs did not", so the fork's copy
# survives. The fork's own migrations are the recurring case, since it numbers
# them in the same 000NNN space as upstream.
#
# Requires git >= 2.38 for `merge-tree --write-tree`.
#
# Usage:
#   scripts/sync-upstream.sh --base v3.15.0-beta.200 --target v3.15.0-beta.250
#   scripts/sync-upstream.sh --base TAG --target TAG \
#       --override migrations/000098_vault_document_chunks.up.sql \
#       --override migrations/000098_vault_document_chunks.down.sql
#
# Exit status: 0 when the merge was computed (conflicts or not), 2 on bad input.

set -euo pipefail

UPSTREAM_URL="https://github.com/nextlevelbuilder/goclaw"
BASE_TAG=""
TARGET_TAG=""
FORK_REF="HEAD"
OVERRIDES=()

usage() {
    sed -n '3,30p' "$0" | sed 's/^# \{0,1\}//'
}

die() {
    echo "sync-upstream: $*" >&2
    exit 2
}

while [ $# -gt 0 ]; do
    case "$1" in
        --base) BASE_TAG="${2:-}"; shift 2 ;;
        --target) TARGET_TAG="${2:-}"; shift 2 ;;
        --fork) FORK_REF="${2:-}"; shift 2 ;;
        --override) OVERRIDES+=("${2:-}"); shift 2 ;;
        --upstream) UPSTREAM_URL="${2:-}"; shift 2 ;;
        -h|--help) usage; exit 0 ;;
        *) die "unknown argument: $1" ;;
    esac
done

[ -n "$BASE_TAG" ] || die "--base is required (the upstream tag the fork already absorbed)"
[ -n "$TARGET_TAG" ] || die "--target is required (the upstream tag to absorb)"

git rev-parse --git-dir >/dev/null 2>&1 || die "not a git repository"

BASE_REF="refs/sync/base"
TARGET_REF="refs/sync/target"
echo "sync-upstream: fetching $BASE_TAG and $TARGET_TAG from $UPSTREAM_URL"
git fetch --no-tags --force "$UPSTREAM_URL" \
    "refs/tags/${BASE_TAG}:${BASE_REF}" \
    "refs/tags/${TARGET_TAG}:${TARGET_REF}" >/dev/null

BASE_COMMIT=$(git rev-parse "${BASE_REF}^{commit}")
TARGET_COMMIT=$(git rev-parse "${TARGET_REF}^{commit}")
FORK_COMMIT=$(git rev-parse "${FORK_REF}^{commit}")

for path in ${OVERRIDES+"${OVERRIDES[@]}"}; do
    git cat-file -e "${TARGET_COMMIT}:${path}" 2>/dev/null ||
        die "--override path is not in ${TARGET_TAG}: ${path}"
    # The override puts the target's blob in the base, which only helps when the
    # fork has its own copy at that path. Without one the merge sees "ours
    # deleted, theirs unchanged" and drops the file.
    git cat-file -e "${FORK_COMMIT}:${path}" 2>/dev/null ||
        die "--override path is not in ${FORK_REF}: ${path} (an override would delete it)"
done

# 1. Build the base tree: the old upstream tag, with overrides taken from target.
IDX=$(mktemp -u "${TMPDIR:-/tmp}/goclaw-sync-base.XXXXXX")
trap 'rm -f "$IDX"' EXIT
export GIT_INDEX_FILE="$IDX"
git read-tree "${BASE_COMMIT}^{tree}"
if [ "${#OVERRIDES[@]}" -gt 0 ]; then
    info=""
    for path in "${OVERRIDES[@]}"; do
        sha=$(git rev-parse "${TARGET_COMMIT}:${path}")
        info+="100644 ${sha}	${path}"$'\n'
    done
    printf '%s' "$info" | git update-index --index-info
fi
BASE_TREE=$(git write-tree)
unset GIT_INDEX_FILE

# 2. Chain the three trees through the base so merge-tree has a merge base.
BASE_SYNTH=$(git commit-tree "$BASE_TREE" -m "sync base: ${BASE_TAG} + ${#OVERRIDES[@]} override(s)")
FORK_SYNTH=$(git commit-tree "${FORK_COMMIT}^{tree}" -p "$BASE_SYNTH" -m "sync fork: ${FORK_REF}")
TARGET_SYNTH=$(git commit-tree "${TARGET_COMMIT}^{tree}" -p "$BASE_SYNTH" -m "sync target: ${TARGET_TAG}")

# 3. Merge without touching anything: --write-tree only records objects.
#    Exit status is 0 for a clean merge, 1 when there are conflicts, and
#    anything above that means merge-tree itself failed (git < 2.38, bad object).
#    --no-messages keeps stdout to the tree id plus the conflicted paths; its
#    informational section (auto-merge notes) would otherwise be interleaved.
set +e
RESULT=$(git merge-tree --write-tree --name-only --no-messages "$FORK_SYNTH" "$TARGET_SYNTH")
MERGE_STATUS=$?
set -e
if [ "$MERGE_STATUS" -gt 1 ]; then
    echo "sync-upstream: git merge-tree failed (status ${MERGE_STATUS}); git >= 2.38 is required" >&2
    exit 3
fi
CONFLICT_LIST=$(printf '%s\n' "$RESULT" | tail -n +2 | sed '/^$/d')

FORK_CHANGED=$(git diff --name-only "$BASE_COMMIT" "$FORK_COMMIT" | sort)
TARGET_CHANGED=$(git diff --name-only "$BASE_COMMIT" "$TARGET_COMMIT" | sort)
BOTH_CHANGED=$(comm -12 <(printf '%s\n' "$FORK_CHANGED") <(printf '%s\n' "$TARGET_CHANGED"))

count_of() { [ -z "$1" ] && echo 0 || printf '%s\n' "$1" | wc -l | tr -d ' '; }

CONFLICT_COUNT=$(count_of "$CONFLICT_LIST")
BOTH_COUNT=$(count_of "$BOTH_CHANGED")

echo
echo "base:   $BASE_TAG ($BASE_COMMIT) + ${#OVERRIDES[@]} override(s)"
echo "fork:   $FORK_REF ($FORK_COMMIT)"
echo "target: $TARGET_TAG ($TARGET_COMMIT)"
echo "merge:  git merge --no-ff $TARGET_SYNTH   # target tree chained to the synthesized base"
echo
echo "${CONFLICT_COUNT} conflicted files"
if [ "$CONFLICT_COUNT" -gt 0 ]; then
    printf '%s\n' "$CONFLICT_LIST" | sed 's/^/  /'
fi
echo "${BOTH_COUNT} files changed on both sides (auto-merged, no marker: audit these by hand)"
if [ "$BOTH_COUNT" -gt 0 ]; then
    printf '%s\n' "$BOTH_CHANGED" | sed 's/^/  /'
fi
echo
echo "Nothing was committed or modified. Next: see docs/upstream-sync-runbook.md"
exit 0
