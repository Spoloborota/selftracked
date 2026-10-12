#!/bin/sh
# Release-version gate (docs/v0-spec.md section 16, amendment
# release-archives-are-built-at-the-tag): at a release tag the three copies
# of one version agree - the tag, the plugin manifest's `version` and what
# the stamped binary built for the release prints. Section 11's "one
# version" sentence and section 11.5's pin compare exactly these strings.
#
# Usage: check-release-version.sh TAG BINARY
#   TAG     the release tag, vX.Y.Z or vX.Y.Z-rc.N
#   BINARY  a strk binary built for that tag (release.yml passes one of the
#           archive builds goreleaser left under dist/)
#
# Exits 0 when all three agree, 1 naming the copy that differs, 2 on usage.
# Reads plugin/.claude-plugin/plugin.json relative to the current directory.
set -eu
[ $# -eq 2 ] || { echo "usage: check-release-version.sh TAG BINARY" >&2; exit 2; }
tag=$1 bin=$2
red() { echo "check-release-version: $*" >&2; exit 1; }
printf '%s\n' "$tag" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+(-rc\.[0-9]+)?$' \
  || red "tag $tag is not release-shaped (vX.Y.Z or vX.Y.Z-rc.N)"
want=${tag#v}
manifest=plugin/.claude-plugin/plugin.json
[ -f "$manifest" ] || red "$manifest not found (run from the repository root)"
have=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["version"])' "$manifest") \
  || red "$manifest carries no readable version"
[ "$have" = "$want" ] || red "tag $tag but plugin.json version is $have"
[ -x "$bin" ] || red "binary $bin not found or not executable"
printed=$("$bin" --version 2>/dev/null | head -1) || red "$bin --version failed"
[ "$printed" = "strk $want" ] || red "tag $tag but $bin prints '$printed', want 'strk $want'"
echo "check-release-version: ok - tag $tag, plugin.json $have, binary prints $printed"
