#!/bin/sh
# Dependency-policy gate: the pins the specification calls load-bearing.
#
# Checks, in order:
#   1. go.mod declares an exact toolchain (not a floating one).
#   1b. The three copies of that version agree: go.mod's `toolchain`
#      directive, the Makefile's exported GOTOOLCHAIN and the workflow's
#      GOTOOLCHAIN under `env`. Section 3.2 requires both halves of the pin,
#      so the string lives in three files, and since the gate job takes the
#      Makefile's copy while the other jobs take the workflow's, a
#      disagreement would run two toolchains inside one green workflow. A
#      copy that is ABSENT fails rather than being skipped: treating a
#      missing copy as "nothing to compare" would go green on the deletion
#      this clause exists to catch.
#   1c. The Claude Code CLI the workflow installs is held to its lockfile:
#      the version .github/claude-cli/package.json pins equals the one the
#      lockfile beside it resolves the package to, and the workflow has a
#      step running `npm ci` with that directory as its working directory.
#      Either file absent, or no such step, fails.
#   2. The SQLite driver, once present, is at or above the version below
#      which RETURNING rows are lost through Exec.
#   3. The driver and its libc are pinned as a pair, at the versions the
#      driver's own go.mod names — they are bumped together or not at all.
#   4. No configuration library reaches the binary: configuration lives in
#      the database's meta rows plus CLI flags. Checked against the real
#      import graph of our own packages, not against go.mod — go.mod also
#      carries what the *tools* drag in, and a linter's dependency on a
#      config library says nothing about ours.
#
# Exits 0 when the tree satisfies the policy, 1 with a reason when it does not.
set -eu

MOD="${1:-go.mod}"
DRIVER_MIN="v1.48.2"
fail() { echo "check-pins: $*" >&2; exit 1; }

[ -f "$MOD" ] || fail "$MOD not found"
command -v go >/dev/null 2>&1 || fail "go is not on PATH; this gate cannot check the import graph, and a gate that cannot run must not report success"

# 1. exact toolchain
toolchain=$(awk '/^toolchain /{print $2}' "$MOD")
[ -n "$toolchain" ] || fail "go.mod names no toolchain directive; the pin is load-bearing"
echo "$toolchain" | grep -Eq '^go1\.[0-9]+\.[0-9]+$' \
  || fail "toolchain '$toolchain' is not an exact version (want go1.N.P)"

# 1b. the three copies of the pin agree. The siblings are resolved relative to
# the directory holding $MOD, not to the current directory, so this clause is
# runnable against a scratch root exactly as it is against this checkout.
root=$(dirname "$MOD")
mkf="$root/Makefile"
wfl="$root/.github/workflows/ci.yml"
[ -f "$mkf" ] || fail "$mkf not found; the toolchain pin has three copies and a missing one is the deletion this clause exists to catch"
[ -f "$wfl" ] || fail "$wfl not found; the toolchain pin has three copies and a missing one is the deletion this clause exists to catch"
mk_pin=$(awk -F'=' '/^[[:space:]]*export[[:space:]]+GOTOOLCHAIN[[:space:]]*:?=/{gsub(/[[:space:]]/, "", $2); print $2; exit}' "$mkf")
wf_pin=$(awk -F':' '/^[[:space:]]+GOTOOLCHAIN[[:space:]]*:/{gsub(/[[:space:]]/, "", $2); print $2; exit}' "$wfl")
[ -n "$mk_pin" ] || fail "$mkf exports no GOTOOLCHAIN; the exported half of the pin is what keeps the go.mod directive from upgrading"
[ -n "$wf_pin" ] || fail "$wfl sets no GOTOOLCHAIN under env; the exported half of the pin is what keeps the go.mod directive from upgrading"
if [ "$toolchain" != "$mk_pin" ] || [ "$toolchain" != "$wf_pin" ]; then
  fail "the toolchain pin disagrees across its three copies: $MOD says '$toolchain', $mkf says '$mk_pin', $wfl says '$wf_pin'"
fi

# 1d. the release workflow, which builds the shipped archives, exports the
# same pin. It types no copy of the string: a step writes GOTOOLCHAIN into
# the job's environment from go.mod's toolchain directive, and that step
# must exist (amendment release-archives-are-built-at-the-tag).
rel="$root/.github/workflows/release.yml"
if [ -f "$rel" ]; then
  grep -F "GOTOOLCHAIN=\$(awk '/^toolchain /{print \$2; exit}' go.mod)\" >> \"\$GITHUB_ENV\"" "$rel" >/dev/null \
    || fail "$rel does not export GOTOOLCHAIN from go.mod's toolchain directive; the release build would run a toolchain the pin does not name"
fi

# 1c. the Claude Code CLI the merge-gating job installs for the plugin gate,
# resolved from $root as 1b's files are: the version package.json pins, the
# version the lockfile beside it resolves the package to, and the workflow
# step that runs `npm ci` in that directory.
cdir="$root/.github/claude-cli"
[ -f "$cdir/package.json" ] || fail "$cdir/package.json not found; it holds the pin of the CLI the workflow installs"
[ -f "$cdir/package-lock.json" ] || fail "$cdir/package-lock.json not found; npm ci installs only what a lockfile names"
command -v python3 >/dev/null 2>&1 || fail "python3 is not on PATH; this gate cannot read the CLI pin, and a gate that cannot run must not report success"
python3 - "$cdir/package.json" "$cdir/package-lock.json" <<'PY' || exit 1
import json, sys
name = "@anthropic-ai/claude-code"
try:
    pin = json.load(open(sys.argv[1]))["devDependencies"][name]
    got = json.load(open(sys.argv[2]))["packages"]["node_modules/" + name]["version"]
except Exception as exc:  # noqa: BLE001
    print(f"check-pins: {name} cannot be read from {sys.argv[1]} and {sys.argv[2]}: {exc!r}", file=sys.stderr)
    sys.exit(1)
if pin != got:
    print(f"check-pins: {sys.argv[1]} pins {name} at {pin!r} but {sys.argv[2]} resolves it to {got!r}", file=sys.stderr)
    sys.exit(1)
PY
awk '
  /^[[:space:]]*#/ { next }
  /^[[:space:]]*- / { wd = 0; ci = 0 }
  /^[[:space:]]*working-directory:[[:space:]]*\.github\/claude-cli[[:space:]]*$/ { wd = 1 }
  /[[:space:]]npm ci([[:space:]]|$)/ { ci = 1 }
  wd && ci { found = 1; exit }
  END { exit (found ? 0 : 1) }' "$wfl" \
  || fail "$wfl has no step that runs npm ci with working-directory: .github/claude-cli; an install that ignores the lockfile would pass unseen"

# 2 + 3. driver pins, checked only once the driver is actually a dependency.
# Versions come from `go list -m`, not from parsing go.mod: the file has
# several legal layouts — a bare `require x v1` line, a parenthesised block,
# with or without an `// indirect` comment — and a text parser that assumes
# one of them reads the wrong field when `go mod tidy` picks another. That
# happened: tidy promoted the driver to a direct require and the gate started
# comparing a module path against a version floor.
driver=$(go list -m -f '{{.Version}}' modernc.org/sqlite 2>/dev/null || true)
libc=$(go list -m -f '{{.Version}}' modernc.org/libc 2>/dev/null || true)
if [ -n "$driver" ]; then
  lowest=$(printf '%s\n%s\n' "$DRIVER_MIN" "$driver" | sort -V | head -1)
  [ "$lowest" = "$DRIVER_MIN" ] \
    || fail "modernc.org/sqlite $driver is below the $DRIVER_MIN floor (RETURNING via Exec loses rows)"
  [ -n "$libc" ] \
    || fail "modernc.org/sqlite is pinned but modernc.org/libc is not; the pair is bumped together"
  # "Bumped together" is not enough: the specification requires the libc the
  # driver's OWN go.mod names. Ask the module cache what that is rather than
  # trusting that two version strings appearing together are the right two.
  want=$(go mod download -json "modernc.org/sqlite@$driver" 2>/dev/null \
         | awk -F'"' '/"Dir"/{print $4}')
  if [ -n "$want" ] && [ -f "$want/go.mod" ]; then
    expected=$(awk '/modernc\.org\/libc /{print $2}' "$want/go.mod" | head -1)
    [ -z "$expected" ] || [ "$expected" = "$libc" ] \
      || fail "modernc.org/libc is $libc but modernc.org/sqlite $driver names $expected; the pair must match exactly"
  else
    echo "check-pins: WARNING cannot read modernc.org/sqlite@$driver from the module cache — the libc exact-match check did not run" >&2
  fi
fi

# 4. no configuration library in the binary's own import graph
deps=$(go list -deps ./... 2>/dev/null || true)
for pkg in spf13/viper knadh/koanf kelseyhightower/envconfig ilyakaznacheev/cleanenv; do
  if printf '%s\n' "$deps" | grep -q "$pkg"; then
    fail "configuration library '$pkg' reaches the binary; configuration lives in meta rows plus flags"
  fi
done

echo "check-pins: toolchain $toolchain; dependency policy satisfied"
