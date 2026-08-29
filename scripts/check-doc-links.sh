#!/bin/sh
# Docs link-check (plan S12; amendment ci-runs-the-gate-not-a-copy-of-it):
# every relative markdown link in a TRACKED markdown file must resolve to an
# existing file. The file list is the tracked set — `git ls-files '*.md'` —
# not a directory walk: a walk both misses tracked documents outside the
# walked directories and sweeps untracked scratch files that are nobody's
# contract. External URLs are out of scope (no network in gates); anchors are
# stripped. Inline links only: reference-style links ([text][ref]) are not
# matched — none exist in this repository's docs, and adding one silently
# escapes this check.
#
# Usage:
#   check-doc-links.sh [ROOT]   check every tracked markdown file under ROOT
#
# ROOT defaults to the repository this script ships in. The argument exists
# for the fixture, which points this gate at a scratch tree it builds itself
# rather than shipping a second implementation of the check.
#
# Exits 0 when every relative link resolves and 1 when any does not. A ROOT
# that is not a git work tree makes the gate REFUSE rather than report
# success: a gate that cannot run must not report success.
set -eu
cd "${1:-$(dirname "$0")/..}"
command -v git >/dev/null 2>&1 || {
  echo "check-doc-links: git is not on PATH; the file list is the tracked set, and a gate that cannot run must not report success" >&2
  exit 1
}
git rev-parse --is-inside-work-tree >/dev/null 2>&1 || {
  echo "check-doc-links: $(pwd) is not a git work tree; the file list is the tracked set, and a gate that cannot run must not report success" >&2
  exit 1
}
fail=0
# The list is collected BEFORE the loop, not piped into it: a `while read` on
# the right of a pipe runs in a subshell and the `fail` flag set inside would
# be lost. Word-splitting is retained knowingly — no tracked markdown path
# contains a space, the same assumption the `find` form this replaced made.
files=$(git ls-files '*.md')
# shellcheck disable=SC2086
for f in $files; do
  # `git ls-files` still lists a path removed from the work tree without a
  # `git rm`/`git add` (an unstaged deletion). Skip it rather than let `set -e`
  # abort the run on a grep of a missing file: a link check is not a
  # completeness check.
  [ -f "$f" ] || continue
  dir=$(dirname "$f")
  links=$(grep -o ']([^)]*)' "$f" | sed 's/^](//; s/)$//' \
    | grep -v '^https\?:' | grep -v '^mailto:' | grep -v '^#' || true)
  for l in $links; do
    target=${l%%#*}
    [ -z "$target" ] && continue
    # code snippets like `steps[v](...)` match the link pattern; a target
    # made only of dots is not a path
    case $target in *[!.]*) ;; *) continue ;; esac
    case $target in
      /*) path=".$target" ;;
      *) path="$dir/$target" ;;
    esac
    if [ ! -e "$path" ]; then
      echo "BROKEN: $f -> $l"
      fail=1
    fi
  done
done
if [ "$fail" -eq 0 ]; then
  echo "check-doc-links: all relative links resolve"
fi
exit $fail
