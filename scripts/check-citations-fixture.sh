#!/bin/sh
# Red fixture for the citation-and-size gate — docs/v0-spec.md section 16,
# the citation-and-size step's property 3: identity exits 0; a citation past
# the end of its file in a living document, one in a Go comment, a
# basename-only citation, a resolving line citation of the specification,
# an unapplied proposal one byte over its ceiling and one declaring no
# class each exit non-zero naming the file; a commit-pinned citation of the
# specification, and a line citation of it in an unapplied proposal, stay
# green; the same
# broken citation under docs/research/, in an applied proposal and in an
# untracked file, and an applied proposal over its ceiling, each leave the
# step green. Property 2's named failures are exercised too: a root that is
# not a git work tree, a doubled revision-history heading and a proposal
# declaring both classes.
#
# The fixture reads and writes no tracked file: every case is a scratch git
# work tree it SYNTHESIZES under its own temporary directory and hands to
# the gate as its ROOT argument, so the assertions are statements about the
# gate rather than about this repository's documents.
#
# Exits 0 when the gate behaves as specified; 1 with the failing assertion.
set -eu

gate="$(dirname "$0")/check-citations.py"
[ -f "$gate" ] || {
  echo "check-citations-fixture: $gate not found" >&2
  exit 1
}

fail() {
  echo "check-citations-fixture: FAILED — $*" >&2
  exit 1
}

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT INT TERM

# base DIR: a scratch work tree whose every citation resolves.
base() {
  d=$1
  mkdir -p "$d/docs/research" "$d/openspec/changes/held" "$d/openspec/changes/done" "$d/internal/x"
  printf 'one\ntwo\nthree\n' > "$d/internal/x/a.go"
  {
    printf '# Spec\n\nStatus: draft.\n\n## Revision history\n\n'
    printf 'Applied: `done`.\n\nSee internal/x/a.go:2-3 here.\n'
  } > "$d/docs/v0-spec.md"
  printf '# Held\n\nSize class: light.\n\nCites internal/x/a.go:1.\n\n## Status\n\nAccepted; not applied.\n' \
    > "$d/openspec/changes/held/proposal.md"
  printf '# Done\n\nSize class: light.\n\n## Status\n\nApplied.\n' > "$d/openspec/changes/done/proposal.md"
  printf 'package x\n\n// see internal/x/a.go:3\n' > "$d/internal/x/b.go"
  printf 'research cites internal/x/a.go:1.\n' > "$d/docs/research/r.md"
  git -C "$d" init -q
  git -C "$d" add -A
}

# run DIR: the gate's exit status, its output kept in DIR.out.
run() {
  set +e
  python3 "$gate" "$1" > "$1.out" 2>&1
  rc=$?
  set -e
  return $rc
}

green() { # NAME DIR
  run "$2" || fail "$1 must exit 0; got: $(cat "$2.out")"
}

red() { # NAME DIR NEEDLE
  if run "$2"; then fail "$1 must exit non-zero"; fi
  grep -Fq "$3" "$2.out" || fail "$1 must name $3; got: $(cat "$2.out")"
}

d=$work/identity; base "$d"; green "identity" "$d"

d=$work/past-end; base "$d"
printf 'See internal/x/a.go:4.\n' > "$d/docs/v0-guide.md"; git -C "$d" add -A
red "a citation past the end of its file" "$d" "docs/v0-guide.md:1"

d=$work/go-comment; base "$d"
printf 'package x\n\n// see internal/x/a.go:9\n' > "$d/internal/x/b.go"; git -C "$d" add -A
red "a broken citation in a Go comment" "$d" "internal/x/b.go:3"

d=$work/basename; base "$d"
printf 'See a.go:1.\n' > "$d/docs/v0-guide.md"; git -C "$d" add -A
red "a basename-only citation" "$d" "a basename alone is not a path"

d=$work/spec-line; base "$d"
printf 'See docs/v0-spec.md:2.\n' > "$d/docs/v0-guide.md"; git -C "$d" add -A
red "a resolving line citation of the specification" "$d" "cites docs/v0-spec.md by line"

d=$work/spec-pinned; base "$d"
printf 'See docs/v0-spec.md@abc1234:2.\n' > "$d/docs/v0-guide.md"; git -C "$d" add -A
green "a commit-pinned citation of the specification" "$d"

d=$work/spec-line-proposal; base "$d"
printf '# Held\n\nSize class: light.\n\nCites docs/v0-spec.md:2.\n\n## Status\n\nAccepted; not applied.\n' \
  > "$d/openspec/changes/held/proposal.md"; git -C "$d" add -A
green "a line citation of the specification in an unapplied proposal" "$d"

d=$work/over; base "$d"
f=$d/openspec/changes/held/proposal.md
size=$(wc -c < "$f" | tr -d ' ')
awk -v n=$((4097 - size)) 'BEGIN { for (i = 0; i < n; i++) printf "x" }' >> "$f"; git -C "$d" add -A
red "an unapplied proposal one byte over its ceiling" "$d" "openspec/changes/held/proposal.md: 4097 bytes"

d=$work/no-class; base "$d"
printf '# Held\n\n## Status\n\nAccepted; not applied.\n' > "$d/openspec/changes/held/proposal.md"; git -C "$d" add -A
red "an unapplied proposal declaring no class" "$d" "openspec/changes/held/proposal.md: declares no size class"

d=$work/both; base "$d"
printf '# Held\n\nSize class: light.\n\nSize class: full.\n\n## Status\n\nNot applied.\n' \
  > "$d/openspec/changes/held/proposal.md"; git -C "$d" add -A
red "an unapplied proposal declaring both classes" "$d" "declares both size classes"

d=$work/twice; base "$d"
printf '\n## Revision history\n' >> "$d/docs/v0-spec.md"; git -C "$d" add -A
red "a doubled revision-history heading" "$d" "'## Revision history' heading 2 times"

d=$work/not-a-tree; mkdir -p "$d"
red "a root that is not a git work tree" "$d" "is not a git work tree"

d=$work/research; base "$d"
printf 'research cites internal/x/a.go:99.\n' > "$d/docs/research/r.md"; git -C "$d" add -A
green "a broken citation under docs/research/" "$d"

d=$work/applied-cite; base "$d"
printf '# Done\n\nSize class: light.\n\nCites internal/x/a.go:99.\n\n## Status\n\nApplied.\n' \
  > "$d/openspec/changes/done/proposal.md"; git -C "$d" add -A
green "a broken citation in an applied proposal" "$d"

d=$work/untracked; base "$d"
printf 'See internal/x/a.go:99.\n' > "$d/docs/v0-untracked.md"
green "a broken citation in an untracked file" "$d"

d=$work/applied-over; base "$d"
f=$d/openspec/changes/done/proposal.md
size=$(wc -c < "$f" | tr -d ' ')
awk -v n=$((4097 - size)) 'BEGIN { for (i = 0; i < n; i++) printf "x" }' >> "$f"; git -C "$d" add -A
green "an applied proposal over its ceiling" "$d"

echo "check-citations-fixture: identity exits 0; a citation past its file's end, a broken one in a Go comment, a basename-only one, a resolving line citation of the specification, an unapplied proposal one byte over its ceiling, one declaring no class and one declaring both, a doubled revision-history heading and a root outside git each exit 1 naming it; a commit-pinned citation of the specification, a line citation of it in an unapplied proposal, a broken citation under docs/research/, in an applied proposal and in an untracked file, and an applied proposal over its ceiling, stay green"
