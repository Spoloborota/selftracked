#!/bin/sh
# Red fixture for the doc-links gate — docs/v0-spec.md section 16, amendment
# ci-runs-the-gate-not-a-copy-of-it, property 3: a deliberately broken
# relative link exits non-zero and names the file, identity exits 0, because
# a gate that cannot fail is decoration.
#
# The gate reads the tracked file list of the tree it is pointed at, so
# proving it fails must not mean breaking a link in a tracked document: a
# fixture killed between planting the break and repairing it would strand a
# mutilated file the repository would carry into its next commit. This
# fixture therefore never reads, writes or diffs a tracked file. It builds a
# scratch git work tree under `mktemp -d` — `git init` plus `git add`, no
# commit, since the index is all `git ls-files` reads, and no commit means no
# identity configuration and no author string anywhere — and points the REAL
# gate at it through the gate's ROOT argument.
#
# Four assertions, in order:
#   1. identity: two tracked files, one linking the other, exit 0;
#   2. a broken relative link in a tracked file: non-zero, and the
#      `BROKEN: <file> -> <link>` line for that file, matched as a whole
#      line — an exit code alone does not prove the gate found THIS defect;
#   3. an UNTRACKED file carrying a broken link leaves the gate green — the
#      assertion that pins the file list to the tracked set rather than
#      restating it, since it is red against a directory walk;
#   4. a root that is not a git work tree exits non-zero — a gate that
#      cannot run must not report success.
#
# Exits 0 when the gate behaves as specified; 1 with the failing assertion.
set -eu

gate="$(dirname "$0")/check-doc-links.sh"
[ -f "$gate" ] || {
  echo "check-doc-links-fixture: $gate not found" >&2
  exit 1
}

fail() {
  echo "check-doc-links-fixture: FAILED — $*" >&2
  exit 1
}

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT INT TERM

out=""
status=0
# stdin is closed for the same reason the installed-copy fixture closes it:
# the gate reads none today, and a gate that later grew a read from stdin
# would consume this script's own input instead.
run_gate() {
  out=$(sh "$gate" "$1" 2>&1 </dev/null) && status=0 || status=$?
}

repo="$work/repo"
mkdir -p "$repo/docs"
git init -q "$repo" >/dev/null 2>&1 || fail "could not create the scratch git work tree"
printf '# index\n\nSee [the note](docs/note.md).\n' >"$repo/README.md"
printf '# note\n\nBack to [the index](../README.md).\n' >"$repo/docs/note.md"
git -C "$repo" add README.md docs/note.md

# 1. Identity: every tracked link resolves.
run_gate "$repo"
if [ "$status" -ne 0 ]; then
  fail "two resolving links must exit 0, got $status:
$out"
fi
if ! printf '%s\n' "$out" | grep -qxF "check-doc-links: all relative links resolve"; then
  fail "the gate exited 0 without its all-resolve line:
$out"
fi

# 2. Red: a tracked file's link target does not exist.
printf '# note\n\nBack to [the index](../MISSING.md).\n' >"$repo/docs/note.md"
run_gate "$repo"
if [ "$status" -eq 0 ]; then
  fail "a broken relative link in a tracked file did not fail the gate"
fi
if ! printf '%s\n' "$out" | grep -qxF "BROKEN: docs/note.md -> ../MISSING.md"; then
  fail "the gate failed without naming the broken link:
$out"
fi
printf '# note\n\nBack to [the index](../README.md).\n' >"$repo/docs/note.md"
run_gate "$repo"
if [ "$status" -ne 0 ]; then
  fail "repairing the link left the gate red ($status):
$out"
fi

# 3. The tracked set is the set: an UNTRACKED file with a broken link, placed
# where a `find docs` walk would reach it, leaves the gate green.
printf '# scratch\n\n[gone](./nowhere.md)\n' >"$repo/docs/scratch.md"
run_gate "$repo"
if [ "$status" -ne 0 ]; then
  fail "an untracked file's broken link must not fail the gate — the file list is the tracked set ($status):
$out"
fi
rm "$repo/docs/scratch.md"

# 4. A root that is not a git work tree refuses.
plain="$work/plain"
mkdir -p "$plain"
run_gate "$plain"
if [ "$status" -eq 0 ]; then
  fail "a root that is not a git work tree must refuse, not report success:
$out"
fi

echo "check-doc-links-fixture: identity exits 0; a broken link in a tracked file exits non-zero naming the file; an untracked file's broken link stays green; a non-repository root refuses"
