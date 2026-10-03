#!/bin/sh
# Red fixture for the settings-fence gate — docs/v0-spec.md §16, the
# settings-fence step's property 3: identity exits 0 while a one-byte
# divergence in the document, a one-byte divergence in a §11.4 member, a
# one-byte divergence in the golden, an absent marker, a doubled marker, a
# marker not followed by a fence, a fence never closed, an undecodable body,
# an undecodable side, an absent member and a missing side each exit
# non-zero naming the failure, because a gate that cannot fail is
# decoration. A row whose member is a command string is also quoted in the
# document as an `sh` fence, the shape §11.1's block takes: identity is
# green and a one-byte divergence in that fence's body exits non-zero
# naming the row.
#
# The gate reads a document, a template and a golden that live in the working
# tree, so proving it fails must not mean corrupting one: a fixture killed
# between planting a divergence and restoring it would strand a mutilated
# docs/v0-spec.md, and the repository would carry the damage into its next
# commit. This fixture therefore never reads, writes or diffs a tracked file.
# It asks the gate for its table (--list), SYNTHESIZES a scratch document,
# template and golden with the same relative paths under a temporary
# directory, and points the gate there through its ROOT argument.
# Synthesized rather than copied, so the fixture stays independent of the
# specification's future rewording and its identity assertion stays a
# statement about the gate rather than about the document; the gate's own run
# against the real three copies, seconds later in the same make target, is
# what couples to the tracked files.
#
# Several rows of the gate's table can share ONE fenced block in the
# specification, as §11.4's PreToolUse and PermissionRequest members do
# (§11.4 quotes both in a single JSON object). The scratch document therefore carries one fenced
# section per DISTINCT marker, not per row: a marker with several members
# gets one section whose decoded body merges all of them, mirroring the real
# §11.4 block. Building the scratch tree from the gate's own table (--list)
# means a row added later — sharing an existing marker or introducing a new
# one — needs no change here; the grouping is derived from the table on
# every run.
#
# The scratch tree is built so that the GREEN leg is itself an assertion
# about the comparison level. The document carries each marker's members
# alone, compact and unindented, as the specification's fragments do; the
# template carries a `permissions` sibling before the merged members,
# indented; the golden carries the same sibling after them, indented
# differently again. Identity across those three is green, which is only
# true of a comparison over the decoded member — the naive design, cmp
# against the template file, is red on this tree by construction.
#
# Each member's scratch value is a bare JSON string built from the member's
# own dotted path ("scratch <member> value"), so its canonical form is the
# JSON string literal: byte 0 is the opening quote and byte 1 the first
# character of the string. The one-byte plants below flip that first
# character's case ('s' -> 'S'), which is why the offset every assertion
# expects is 1 regardless of which member is under test.
#
# Every row of the table is exercised rather than one representative row: a
# row the gate silently ignored — a typo in a path, a loop that stops at the
# first row — would show up here as a green run after a planted divergence.
# A plant targets exactly the row under test: a sibling member sharing the
# same marker, or a sibling row sharing the same document, template or
# golden, is rebuilt at its default value alongside the plant, so a
# divergence in one member cannot be masked by, nor accidentally implicate,
# another. Every plant is followed by a restore that must return the gate to
# green, so no assertion can pass on a previous plant's residue.
#
# Exits 0 when the gate behaves as specified; 1 with the failing assertion.
set -eu

gate="$(dirname "$0")/check-settings-fence.py"
[ -f "$gate" ] || {
  echo "check-settings-fence-fixture: $gate not found" >&2
  exit 1
}

fail() {
  echo "check-settings-fence-fixture: FAILED — $*" >&2
  exit 1
}

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT INT TERM

out=""
status=0
# The gate is run with stdin closed. It does not need to be: the gate reads
# no stdin today. It is kept as insulation, because run_gate is called from
# inside a `while read` loop fed by a here-document: were the gate ever to
# grow a read from stdin, it would consume the rows this fixture has not
# processed yet and the fixture would silently stop exercising them.
run_gate() {
  out=$(python3 "$gate" "$work" 2>&1 </dev/null) && status=0 || status=$?
}

rows=$(python3 "$gate" --list)
[ -n "$rows" ] || fail "the gate lists no members to guard"

# A row is five '|'-separated fields. The gate refuses a row of any other
# shape, so this fixture must recognise the same shape: reading four fields
# where the gate reads five would turn a malformed row into a green gate the
# fixture then reports as "identity must exit 0, got 1" — blaming the gate
# for refusing correctly. Sets doc, marker, member, template and golden.
split_row() {
  _shape="malformed settings row from the gate's --list (expected 'document|marker|member|template|golden'): $1"
  _fields=$(printf '%s' "$1" | awk -F'|' '{print NF}')
  [ "$_fields" -eq 5 ] || fail "$_shape"
  doc=${1%%|*}
  _rest=${1#*|}
  marker=${_rest%%|*}
  _rest=${_rest#*|}
  member=${_rest%%|*}
  _rest=${_rest#*|}
  template=${_rest%%|*}
  golden=${_rest#*|}
  if [ -z "$doc" ] || [ -z "$marker" ] || [ -z "$member" ] ||
    [ -z "$template" ] || [ -z "$golden" ]; then
    fail "$_shape"
  fi
}

byte_ok="0x73 ('s')"
byte_bad="0x53 ('S')"

# Every member's default/divergent scratch value, keyed off its own dotted
# path so two members never collide and no table changes when a row is
# added. The first character is always 's'/'S', so byte_ok/byte_bad above
# hold for every member without change.
member_value_ok() { printf 'scratch %s value' "$1"; }
member_value_bad() { printf 'Scratch %s value' "$1"; }

# merge_json PAIR...  — PAIR is "dotted.path=jsonvalue". Builds one compact
# JSON object holding every pair at its own nested path, merging paths that
# share a prefix (both of §11.4's members nest under "hooks"). Delegated to
# python3 rather than hand-built shell string surgery, because two members
# sharing a parent object is exactly the case string splicing gets wrong.
merge_json() {
  python3 -c '
import json, sys

result = {}


def setpath(d, path, value):
    parts = path.split(".")
    cur = d
    for part in parts[:-1]:
        cur = cur.setdefault(part, {})
    cur[parts[-1]] = value


for pair in sys.argv[1:]:
    member, value = pair.split("=", 1)
    setpath(result, member, json.loads(value))
print(json.dumps(result, separators=(",", ":")))
' "$@"
}

# absent_member MEMBER — the same path with its LAST segment renamed, so a
# document built from it carries every level but the leaf and the gate names
# the leaf as the missing one.
absent_member() {
  case "$1" in
  *.*) printf '%s.absent-sibling' "${1%.*}" ;;
  *) printf 'absent-sibling' ;;
  esac
}

# The distinct docs/templates/goldens/markers named by the table, each
# de-duplicated in first-seen order so a table growing new rows against
# files or markers already present needs no change here.
distinct_field() {
  # $1 the 1-based '|' field index
  printf '%s\n' "$rows" | awk -F'|' -v f="$1" '{ if (!seen[$f]++) print $f }'
}
docs_list() { distinct_field 1; }
templates_list() { distinct_field 4; }
goldens_list() { distinct_field 5; }

markers_for_doc() {
  # $1 doc — every marker occurring in that doc, first-seen order
  printf '%s\n' "$rows" | awk -F'|' -v d="$1" '$1==d { if (!seen[$2]++) print $2 }'
}

members_for_marker() {
  # $1 doc, $2 marker — every member sharing that (doc, marker)
  printf '%s\n' "$rows" | awk -F'|' -v d="$1" -v mk="$2" '$1==d && $2==mk { print $3 }'
}

all_members() { distinct_field 3; }

# build_marker_body DOC MARKER — the fenced body for one marker, merging
# every member that shares it. Reads the override globals OV_MEMBER,
# OV_VALUE, OV_RENAME (any unset/empty means "no override"): when a row's
# member equals OV_MEMBER, its value becomes OV_VALUE (if set) and/or its
# path becomes OV_RENAME (if set) — otherwise every member gets its default
# value at its own path, which is how a sibling member sharing this marker
# stays well-formed while the one under test is planted.
build_marker_body() {
  bmb_doc=$1
  bmb_marker=$2
  set --
  while IFS= read -r bmb_mem; do
    [ -n "$bmb_mem" ] || continue
    bmb_key=$bmb_mem
    bmb_val=$(printf '"%s"' "$(member_value_ok "$bmb_mem")")
    if [ -n "${OV_MEMBER:-}" ] && [ "$bmb_mem" = "$OV_MEMBER" ]; then
      [ -n "${OV_RENAME:-}" ] && bmb_key=$OV_RENAME
      [ -n "${OV_VALUE:-}" ] && bmb_val=$OV_VALUE
    fi
    set -- "$@" "$bmb_key=$bmb_val"
  done <<BMB_MEMBERS
$(members_for_marker "$bmb_doc" "$bmb_marker")
BMB_MEMBERS
  merge_json "$@"
}

# build_full_object — the merged object of EVERY guarded member across the
# whole table, at its own dotted path, honouring the same override globals.
# This is what a scratch template or golden carries: one file, every member,
# regardless of which marker or document quotes each one.
build_full_object() {
  set --
  while IFS= read -r bfo_mem; do
    [ -n "$bfo_mem" ] || continue
    bfo_key=$bfo_mem
    bfo_val=$(printf '"%s"' "$(member_value_ok "$bfo_mem")")
    if [ -n "${OV_MEMBER:-}" ] && [ "$bfo_mem" = "$OV_MEMBER" ]; then
      [ -n "${OV_RENAME:-}" ] && bfo_key=$OV_RENAME
      [ -n "${OV_VALUE:-}" ] && bfo_val=$OV_VALUE
    fi
    set -- "$@" "$bfo_key=$bfo_val"
  done <<BFO_MEMBERS
$(all_members)
BFO_MEMBERS
  merge_json "$@"
}

# write_marker_section OUT MARKER BODY_FILE SHAPE — appends one marker's
# section to OUT. SHAPE:
#   full      the guarded block, well formed
#   nomarker  the lead-in line omitted; the fenced block is still written
#   nofence   the lead-in line followed by prose instead of a fence
#   unclosed  the closing fence removed, so the block genuinely reaches end
#             of file (or the next section's fence) unclosed
#   doubled   the lead-in line a second time, further down; the FIRST
#             occurrence still opens a well-formed block, so a gate that
#             counted occurrences only at extraction time would go green
#   sh        the guarded block, well formed, opened as an `sh` fence
#             instead of a `json` one (BODY_FILE then holds a command line)
write_marker_section() {
  wms_out=$1
  wms_marker=$2
  wms_body=$3
  wms_shape=$4
  case "$wms_shape" in
  nomarker) ;;
  *) printf '%s\n' "$wms_marker" >>"$wms_out" ;;
  esac
  echo >>"$wms_out"
  case "$wms_shape" in
  nofence)
    echo "A paragraph where the fenced block should be." >>"$wms_out"
    ;;
  *)
    case "$wms_shape" in
    sh) echo '```sh' >>"$wms_out" ;;
    *) echo '```json' >>"$wms_out" ;;
    esac
    cat "$wms_body" >>"$wms_out"
    case "$wms_shape" in
    unclosed) ;;
    *) echo '```' >>"$wms_out" ;;
    esac
    ;;
  esac
  echo >>"$wms_out"
  echo "Prose after the block." >>"$wms_out"
  case "$wms_shape" in
  doubled)
    echo >>"$wms_out"
    printf '%s\n' "$wms_marker" >>"$wms_out"
    echo >>"$wms_out"
    echo "More prose, after the second occurrence." >>"$wms_out"
    ;;
  esac
}

# write_doc_multi OUT DOC TARGET_MARKER SHAPE — the scratch document WHOLE,
# one section per marker occurring in DOC. Every marker other than
# TARGET_MARKER is written well-formed at its default values, unaffected by
# the override globals (saved and cleared around that section, then
# restored) — a plant on one marker's member must not leak into a sibling
# marker's section. TARGET_MARKER, when non-empty, is written LAST with
# SHAPE and the active override globals, and the unrelated trailing fence
# block is appended only when SHAPE is not "unclosed": anything closing a
# fence after a genuinely unclosed block would close it, defeating the test.
# RAW_BODY, when set, is used verbatim as the target section's body instead
# of a merged one — the undecodable-body assertion's hook, and the sh
# fence's command line.
write_doc_multi() {
  wdm_out=$1
  wdm_doc=$2
  wdm_target=$3
  wdm_shape=$4
  {
    echo "Prose before the block, mentioning no marker at all."
    echo
  } >"$wdm_out"
  while IFS= read -r wdm_mk; do
    [ -n "$wdm_mk" ] || continue
    [ "$wdm_mk" = "$wdm_target" ] && continue
    wdm_body="$work/.mbody.other"
    wdm_sm=${OV_MEMBER:-} wdm_sv=${OV_VALUE:-} wdm_sr=${OV_RENAME:-}
    unset OV_MEMBER OV_VALUE OV_RENAME
    build_marker_body "$wdm_doc" "$wdm_mk" >"$wdm_body"
    [ -n "$wdm_sm" ] && OV_MEMBER=$wdm_sm
    [ -n "$wdm_sv" ] && OV_VALUE=$wdm_sv
    [ -n "$wdm_sr" ] && OV_RENAME=$wdm_sr
    write_marker_section "$wdm_out" "$wdm_mk" "$wdm_body" full
  done <<WDM_MARKERS
$(markers_for_doc "$wdm_doc")
WDM_MARKERS
  if [ -n "$wdm_target" ]; then
    wdm_body="$work/.mbody.target"
    if [ -n "${RAW_BODY:-}" ]; then
      cp "$RAW_BODY" "$wdm_body"
    else
      build_marker_body "$wdm_doc" "$wdm_target" >"$wdm_body"
    fi
    write_marker_section "$wdm_out" "$wdm_target" "$wdm_body" "$wdm_shape"
  fi
  if [ "$wdm_shape" != "unclosed" ]; then
    {
      echo
      echo '```'
      echo "an unrelated fenced block, which is not the settings block"
      echo '```'
    } >>"$wdm_out"
  fi
}

write_template() {
  wt_obj=$(build_full_object)
  printf '  {"permissions": {"deny": ["Bash(sqlite3:*)"]}, %s\n' "${wt_obj#?}" >"$1"
}

# The golden: the same sibling AFTER the members and indented with a tab, so
# the green leg also asserts that object order and indentation do not reach
# the comparison.
write_golden() {
  wg_obj=$(build_full_object)
  printf '\t%s,"permissions":{"deny":["Bash(sqlite3:*)"]}}\n' "${wg_obj%?}" >"$1"
}

# restore_all — the whole scratch tree, every doc/template/golden, back to
# identity, with no override active.
restore_all() {
  unset OV_MEMBER OV_VALUE OV_RENAME RAW_BODY
  while IFS= read -r ra_d; do
    [ -n "$ra_d" ] || continue
    write_doc_multi "$work/$ra_d" "$ra_d" "" full
  done <<RA_DOCS
$(docs_list)
RA_DOCS
  for ra_t in $(templates_list); do
    write_template "$work/$ra_t"
  done
  for ra_g in $(goldens_list); do
    write_golden "$work/$ra_g"
  done
}

# Build the scratch tree's directories from the gate's own table, so adding
# a row to the gate needs no change here.
count=0
while IFS= read -r row; do
  [ -n "$row" ] || continue
  split_row "$row"
  count=$((count + 1))
  mkdir -p "$work/$(dirname "$doc")" "$work/$(dirname "$template")" \
    "$work/$(dirname "$golden")"
done <<ROWS
$rows
ROWS
restore_all

# 1. Green: identity exits 0, and the summary names the row count. The tree
# it is green on carries three different indentations and two different
# object orders, so this is already the assertion that the comparison is over
# the decoded member.
run_gate
if [ "$status" -ne 0 ]; then
  fail "identity must exit 0, got $status:
$out"
fi
if ! printf '%s\n' "$out" |
  grep -qxF "check-settings-fence: $count guarded members identical across their copies"; then
  fail "the gate went green without naming the $count guarded members:
$out"
fi

# 2. The step names what it does not compare (§16, property 2). Matched as a
# substring rather than a whole line: the note's own lines carry an em dash
# and a section sign, and a case glob compares bytes in every locale.
case "$out" in
*"NOT compared"*".claude/settings.json"*"PreToolUse"*"permissions"*) ;;
*) fail "the gate must name this repository's own settings file and the permissions object as not compared; it printed:
$out" ;;
esac

# Red, row by row.
while IFS= read -r row; do
  [ -n "$row" ] || continue
  split_row "$row"
  leaf=${member##*.}
  absent=$(absent_member "$member")

  # 3. A one-byte divergence in the DOCUMENT's member value. The DRIFT line
  # is matched as a WHOLE LINE: an exit code alone does not prove the gate
  # found this defect, and a bare substring search over the combined output
  # would also be satisfied by the not-compared note printed on every run.
  # The offset line is asserted too, so "names the first differing byte" is a
  # claim about a place and not about a sentence.
  OV_MEMBER=$member
  OV_VALUE=$(printf '"%s"' "$(member_value_bad "$member")")
  write_doc_multi "$work/$doc" "$doc" "$marker" full
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "a one-byte divergence in the member value of $doc did not fail the gate"
  fi
  if ! printf '%s\n' "$out" |
    grep -qxF "check-settings-fence: DRIFT $member differs between $doc and $template"; then
    fail "the gate failed without reporting drift between $doc and $template:
$out"
  fi
  if ! printf '%s\n' "$out" |
    grep -qxF "  first difference at byte 1 of the canonical form; $doc has $byte_bad, $template has $byte_ok"; then
    fail "the gate reported drift in $doc without naming the planted byte:
$out"
  fi
  # The third-copy line names a file not already in the report, so a row
  # whose two file columns are one file carries none.
  if [ "$template" != "$golden" ] && ! printf '%s\n' "$out" |
    grep -qxF "  the third copy is $golden"; then
    fail "the gate reported drift in $doc without naming the third copy:
$out"
  fi
  restore_all
  run_gate
  if [ "$status" -ne 0 ]; then
    fail "restoring $doc left the gate red ($status):
$out"
  fi

  # 4. The same one-byte divergence in the GOLDEN instead — the leg that
  # proves the third copy is compared and not merely printed. A row whose
  # template and golden are ONE file (§11.1's since the plugin amendment:
  # the plugin's hooks.json carries the only JSON copy of its command) has
  # no third copy to plant; the plant then lands in the template, and the
  # drift is between the document and that file.
  OV_MEMBER=$member
  OV_VALUE=$(printf '"%s"' "$(member_value_bad "$member")")
  write_golden "$work/$golden"
  unset OV_MEMBER OV_VALUE
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "a one-byte divergence in the member value of $golden did not fail the gate"
  fi
  if [ "$template" = "$golden" ]; then
    if ! printf '%s\n' "$out" |
      grep -qxF "check-settings-fence: DRIFT $member differs between $doc and $template"; then
      fail "the gate failed without reporting drift between $doc and $template (one-file row):
$out"
    fi
    if ! printf '%s\n' "$out" |
      grep -qxF "  first difference at byte 1 of the canonical form; $doc has $byte_ok, $template has $byte_bad"; then
      fail "the gate reported drift in $template without naming the planted byte:
$out"
    fi
  else
    if ! printf '%s\n' "$out" |
      grep -qxF "check-settings-fence: DRIFT $member differs between $template and $golden"; then
      fail "the gate failed without reporting drift between $template and $golden:
$out"
    fi
    if ! printf '%s\n' "$out" |
      grep -qxF "  first difference at byte 1 of the canonical form; $template has $byte_ok, $golden has $byte_bad"; then
      fail "the gate reported drift in $golden without naming the planted byte:
$out"
    fi
    if ! printf '%s\n' "$out" |
      grep -qxF "  the third copy is $doc"; then
      fail "the gate reported drift in $golden without naming the third copy:
$out"
    fi
  fi
  restore_all
  run_gate
  if [ "$status" -ne 0 ]; then
    fail "restoring $golden left the gate red ($status):
$out"
  fi

  # 5a. An absent marker, named.
  unset OV_MEMBER OV_VALUE OV_RENAME RAW_BODY
  write_doc_multi "$work/$doc" "$doc" "$marker" nomarker
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "an absent lead-in marker in $doc did not fail the gate"
  fi
  if ! printf '%s\n' "$out" |
    grep -qxF "check-settings-fence: the lead-in marker is not in $doc: $marker"; then
    fail "the gate failed without naming the absent marker in $doc:
$out"
  fi

  # 5b. A doubled marker, named with its count. Two plants, because a gate
  # that counted occurrences only at extraction time would pass this one by
  # matching the first occurrence and going green.
  write_doc_multi "$work/$doc" "$doc" "$marker" doubled
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "a doubled lead-in marker in $doc did not fail the gate"
  fi
  if ! printf '%s\n' "$out" |
    grep -qxF "check-settings-fence: the lead-in marker appears 2 times in $doc, expected exactly once: $marker"; then
    fail "the gate failed without naming the doubled marker in $doc:
$out"
  fi

  # 5c. A marker not followed by a fenced block.
  write_doc_multi "$work/$doc" "$doc" "$marker" nofence
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "a lead-in marker not followed by a fence in $doc did not fail the gate"
  fi
  if ! printf '%s\n' "$out" |
    grep -qxF "check-settings-fence: the lead-in marker in $doc is not followed by a fenced block"; then
    fail "the gate failed without naming the missing fence in $doc:
$out"
  fi

  # 5d. An unclosed fence, naming the document.
  write_doc_multi "$work/$doc" "$doc" "$marker" unclosed
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "an unclosed fence in $doc did not fail the gate"
  fi
  if ! printf '%s\n' "$out" |
    grep -qxF "check-settings-fence: the fenced block after the lead-in marker in $doc is never closed"; then
    fail "the gate failed without naming the unclosed fence in $doc:
$out"
  fi
  restore_all

  # 6. An undecodable body and an undecodable side, each naming the file and
  # the decoder's position. Matched as a whole line through a pattern rather
  # than a literal: the decoder's own wording is Python's, not this gate's,
  # and pinning it here would make the fixture red on a stdlib reword. The
  # anchors are the gate's own prefix and the position the assertion is about.
  printf '{not json\n' >"$work/.rawbody"
  RAW_BODY="$work/.rawbody"
  write_doc_multi "$work/$doc" "$doc" "$marker" full
  unset RAW_BODY
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "an undecodable fenced body in $doc did not fail the gate"
  fi
  if ! printf '%s\n' "$out" |
    grep -qE "^check-settings-fence: the fenced block in $doc is not valid JSON: .*line [0-9]+ column [0-9]+.*$"; then
    fail "the gate failed without naming the undecodable body in $doc and its position:
$out"
  fi
  restore_all

  for side in "$template" "$golden"; do
    printf '{not json\n' >"$work/$side"
    run_gate
    if [ "$status" -eq 0 ]; then
      fail "an undecodable $side did not fail the gate"
    fi
    if ! printf '%s\n' "$out" |
      grep -qE "^check-settings-fence: $side is not valid JSON: .*line [0-9]+ column [0-9]+.*$"; then
      fail "the gate failed without naming the undecodable $side and its position:
$out"
    fi
    restore_all
  done

  # 7. The member removed from each of the three copies in turn, naming the
  # copy and the segment that is not there.
  OV_MEMBER=$member
  OV_RENAME=$absent
  write_doc_multi "$work/$doc" "$doc" "$marker" full
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "a member absent from $doc did not fail the gate"
  fi
  if ! printf '%s\n' "$out" |
    grep -qxF "check-settings-fence: the member $member is absent from $doc: no '$leaf' there"; then
    fail "the gate failed without naming the absent member in $doc:
$out"
  fi
  restore_all

  OV_MEMBER=$member
  OV_RENAME=$absent
  write_template "$work/$template"
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "a member absent from $template did not fail the gate"
  fi
  if ! printf '%s\n' "$out" |
    grep -qxF "check-settings-fence: the member $member is absent from $template: no '$leaf' there"; then
    fail "the gate failed without naming the absent member in $template:
$out"
  fi
  restore_all

  OV_MEMBER=$member
  OV_RENAME=$absent
  write_golden "$work/$golden"
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "a member absent from $golden did not fail the gate"
  fi
  if ! printf '%s\n' "$out" |
    grep -qxF "check-settings-fence: the member $member is absent from $golden: no '$leaf' there"; then
    fail "the gate failed without naming the absent member in $golden:
$out"
  fi
  restore_all

  # 8. Each of the three files removed in turn, named by its role.
  for pair in "document:$doc" "template:$template" "golden:$golden"; do
    label=${pair%%:*}
    side=${pair#*:}
    mv "$work/$side" "$work/$side.away"
    run_gate
    if [ "$status" -eq 0 ]; then
      fail "a missing $label $side did not fail the gate"
    fi
    if ! printf '%s\n' "$out" |
      grep -qxF "check-settings-fence: the settings table names a $label that is not there: $side"; then
      fail "the gate failed without naming the missing $label $side:
$out"
    fi
    mv "$work/$side.away" "$work/$side"
  done

  restore_all
  run_gate
  if [ "$status" -ne 0 ]; then
    fail "restoring the scratch tree for $doc left the gate red ($status):
$out"
  fi
done <<ROWS
$rows
ROWS

# 9. The `sh` fence. A row whose member path ends at a command string (its
# leaf is `command`) and whose marker quotes no other member may be quoted in
# the document as an `sh` fence holding the command line itself, which the
# gate compares, as a string, with the value the member path selects in the
# other copies. Every such row gets that document: identity is green, a
# one-byte divergence in the fence's body is red naming the row and the
# planted byte, and a restore returns to green. A table with no such row
# leaves this path unexercised, which is a failure of its own.
sh_rows=0
while IFS= read -r row; do
  [ -n "$row" ] || continue
  split_row "$row"
  [ "${member##*.}" = command ] || continue
  [ "$(members_for_marker "$doc" "$marker" | wc -l | tr -d ' ')" = 1 ] || continue
  sh_rows=$((sh_rows + 1))

  printf '%s\n' "$(member_value_ok "$member")" >"$work/.shbody"
  RAW_BODY="$work/.shbody"
  write_doc_multi "$work/$doc" "$doc" "$marker" sh
  unset RAW_BODY
  run_gate
  if [ "$status" -ne 0 ]; then
    fail "identity with $member quoted as an sh fence in $doc must exit 0, got $status:
$out"
  fi
  if ! printf '%s\n' "$out" |
    grep -qxF "check-settings-fence: $count guarded members identical across their copies"; then
    fail "the gate went green on the sh fence in $doc without naming the $count guarded members:
$out"
  fi

  printf '%s\n' "$(member_value_bad "$member")" >"$work/.shbody"
  RAW_BODY="$work/.shbody"
  write_doc_multi "$work/$doc" "$doc" "$marker" sh
  unset RAW_BODY
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "a one-byte divergence in the sh fence quoting $member in $doc did not fail the gate"
  fi
  if ! printf '%s\n' "$out" |
    grep -qxF "check-settings-fence: DRIFT $member differs between $doc and $template"; then
    fail "the gate failed without reporting drift between the sh fence in $doc and $template:
$out"
  fi
  if ! printf '%s\n' "$out" |
    grep -qxF "  first difference at byte 1 of the canonical form; $doc has $byte_bad, $template has $byte_ok"; then
    fail "the gate reported drift in the sh fence in $doc without naming the planted byte:
$out"
  fi

  restore_all
  run_gate
  if [ "$status" -ne 0 ]; then
    fail "restoring the sh fence in $doc left the gate red ($status):
$out"
  fi
done <<ROWS
$rows
ROWS
[ "$sh_rows" -gt 0 ] || fail "the gate's table names no row whose member is a command string quoted alone under its marker, so no row exercises the sh-fence comparison"

echo "check-settings-fence-fixture: identity exits 0 across three indentations and two object orders and names its rows; a one-byte difference in the document's member value, the same difference in the other copy's, an absent lead-in marker, a doubled lead-in marker, a marker not followed by a fence, an unclosed fence, an undecodable body, an undecodable template, an undecodable golden, the member absent from each of the three copies and each of the three files missing in turn each exit non-zero naming the failure, on each of the $count guarded rows; on each of the $sh_rows command-string rows, the document's copy quoted as an sh fence is green at identity and red naming the planted byte on a one-byte difference in the fence's body"
