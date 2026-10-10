#!/bin/sh
# Red fixture for the design-counts gate — docs/v0-spec.md section 16,
# amendment the-design-gate-reads-its-own-summary, property 3: the gate
# recomputes the test design's counts AND compares them with the figures
# section 13 states, so a planted disagreement exits non-zero naming the
# field, because a gate that cannot fail is decoration.
#
# The gate reads one document and writes nothing, so proving it fails means
# planting the defect in a COPY: a fixture killed between planting and
# repairing must never strand a mutilated tracked file. This fixture copies
# docs/v0-test-design.md read-only into its own `mktemp -d` directory and
# plants every defect in a fresh derivation of that copy. It writes no
# tracked file. It runs the REAL gate rather than re-implementing it, and
# without --manifest, so it needs neither test/expected-fail.txt nor the
# tracked dump.
#
# Every plant is a stream edit into a NEW file — `sed 's/…/…/' copy >
# planted` — never `sed -i`, whose in-place flag differs between BSD and GNU
# sed (`-i ''` versus `-i`) and would make the fixture behave differently
# depending on the host.
#
# Five assertions, in order:
#   1. identity: an unmodified copy exits 0 and prints a line matching the
#      PATTERN `OK: N cases, N prefixes` — never a literal number, which
#      would go stale with the next landing that adds a case row;
#   2. a stale prose total: non-zero, and the line naming the field matched
#      as a whole line — an exit code alone does not prove the gate found
#      THIS defect — after which the untouched copy is re-asserted green;
#   3. a stale per-prefix table row: non-zero, naming the prefix — the
#      assertion that earns the table half of the comparison, since it is
#      green against a check reading only the prose sentence;
#   4. a stale `As of revision`: non-zero, naming the revision disagreement
#      — every other field agrees, so only the revision can be what failed;
#   5. a DUPLICATED anchor: the totals sentence planted twice inside section
#      13 exits non-zero reporting the multiplicity rather than silently
#      matching the first occurrence and going green;
#   6. a target citing a section the reference does not have
#      (`this reference §99`) exits non-zero naming the row and the section
#      (amendment design-targets-name-sections-that-exist, #401), and a
#      copy with no reference beside it exits non-zero naming the absence.
#
# Exits 0 when the gate behaves as specified; 1 with the failing assertion.
set -eu

here="$(dirname "$0")"
gate="$here/check-test-design.py"
design="$here/../docs/v0-test-design.md"
[ -f "$gate" ] || {
  echo "check-test-design-fixture: $gate not found" >&2
  exit 1
}
[ -f "$design" ] || {
  echo "check-test-design-fixture: $design not found" >&2
  exit 1
}

fail() {
  echo "check-test-design-fixture: FAILED — $*" >&2
  exit 1
}

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT INT TERM

out=""
status=0
# stdin is closed for the same reason the doc-links fixture closes it: the
# gate reads none today, and a gate that later grew a read from stdin would
# consume this script's own input instead.
run_gate() {
  out=$(python3 "$gate" "$1" 2>&1 </dev/null) && status=0 || status=$?
}

copy="$work/copy.md"
cp "$design" "$copy"
# The section-existence check reads the reference beside the design.
cp "$here/../docs/v0-entity-state-reference.md" "$work/v0-entity-state-reference.md"

# 1. Identity: the unmodified copy is green, and says so in the shape the
# gate's success block has always had.
run_gate "$copy"
if [ "$status" -ne 0 ]; then
  fail "an unmodified copy of the design document must exit 0, got $status:
$out"
fi
if ! printf '%s\n' "$out" | grep -qE '^OK: [0-9]+ cases, [0-9]+ prefixes$'; then
  fail "the gate exited 0 without its 'OK: N cases, N prefixes' line:
$out"
fi

# 2. Red: the prose total disagrees with the rows.
planted="$work/stale-total.md"
sed 's/\*\*[0-9][0-9]* cases\*\*/**999901 cases**/' "$copy" >"$planted"
if cmp -s "$copy" "$planted"; then fail "the stale-total plant changed nothing"; fi
run_gate "$planted"
if [ "$status" -eq 0 ]; then
  fail "a stale prose total did not fail the gate"
fi
if ! printf '%s\n' "$out" | grep -qE '^ +[^ ]+:[0-9]+: section 13 says 999901 cases, the rows say [0-9]+$'; then
  fail "the gate failed without naming the stale total:
$out"
fi
# The untouched copy is still green — the repair half of assertion 2.
run_gate "$copy"
if [ "$status" -ne 0 ]; then
  fail "the unmodified copy went red after a plant in a separate file ($status):
$out"
fi

# 3. Red: a per-prefix table row disagrees with the rows. Green against a
# check that reads only the prose sentence, so it discriminates.
planted="$work/stale-prefix.md"
sed 's/| TC-OBS | [0-9][0-9]* |/| TC-OBS | 999902 |/' "$copy" >"$planted"
if cmp -s "$copy" "$planted"; then fail "the stale-per-prefix plant changed nothing"; fi
run_gate "$planted"
if [ "$status" -eq 0 ]; then
  fail "a stale per-prefix table row did not fail the gate"
fi
if ! printf '%s\n' "$out" | grep -qE "^ +[^ ]+:[0-9]+: section 13's table says TC-OBS 999902, the rows say [0-9]+\$"; then
  fail "the gate failed without naming the stale per-prefix row:
$out"
fi

# 4. Red: the stated `As of revision` disagrees with the document's own
# revision line. Every count still agrees, so only the revision can fail.
planted="$work/stale-revision.md"
sed 's/As of revision [0-9][0-9]*:/As of revision 999903:/' "$copy" >"$planted"
if cmp -s "$copy" "$planted"; then fail "the stale-revision plant changed nothing"; fi
run_gate "$planted"
if [ "$status" -eq 0 ]; then
  fail "a stale 'As of revision' did not fail the gate"
fi
if ! printf '%s\n' "$out" | grep -qE "^ +[^ ]+:[0-9]+: section 13 says as of revision 999903, the document's revision line says [0-9]+\$"; then
  fail "the gate failed without naming the revision disagreement:
$out"
fi

# 5. Red: an anchor present TWICE inside section 13. The second copy carries
# the correct figures, so a parse that matches the first occurrence and stops
# would report a false green.
planted="$work/duplicate-anchor.md"
awk '/^As of revision /{print; print; next} {print}' "$copy" >"$planted"
if cmp -s "$copy" "$planted"; then fail "the duplicate-anchor plant changed nothing"; fi
run_gate "$planted"
if [ "$status" -eq 0 ]; then
  fail "a duplicated section 13 anchor did not fail the gate"
fi
if ! printf '%s\n' "$out" | grep -qE '^ +[^ ]+:[0-9]+: duplicate .+ in section 13 \([0-9]+ occurrences\); '; then
  fail "the gate failed without reporting the multiplicity:
$out"
fi

# 6. Red: a target cites a section the reference does not have, and a copy
# with no reference beside it cannot run the check.
planted="$work/missing-section.md"
awk '!done && /^\| TC-[A-Z]+-[0-9]+ \| this reference §8 /{sub(/this reference §8 /, "this reference §99 "); done=1} {print}' "$copy" >"$planted"
if cmp -s "$copy" "$planted"; then fail "the missing-section plant changed nothing"; fi
run_gate "$planted"
if [ "$status" -eq 0 ]; then
  fail "a target citing a section the reference lacks did not fail the gate"
fi
if ! printf '%s\n' "$out" | grep -qE ': TC-[A-Z]+-[0-9]+: target cites this reference §99, which the reference does not have$'; then
  fail "the gate failed without naming the missing section:
$out"
fi
alone="$work/alone"
mkdir "$alone"
cp "$copy" "$alone/copy.md"
run_gate "$alone/copy.md"
if [ "$status" -eq 0 ]; then
  fail "a design with no reference beside it did not fail the gate"
fi
if ! printf '%s\n' "$out" | grep -qF 'v0-entity-state-reference.md does not exist'; then
  fail "the gate failed without naming the absent reference:
$out"
fi

echo "check-test-design-fixture: an unmodified copy exits 0 printing 'OK: N cases, N prefixes'; a stale prose total, a stale per-prefix row and a stale 'As of revision' each exit non-zero naming the field; a duplicated section 13 anchor exits non-zero reporting the multiplicity; a target citing a section the reference lacks, and a design with no reference beside it, each exit non-zero naming it"
