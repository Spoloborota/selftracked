#!/bin/sh
# Red fixture for the settings-fence gate — docs/v0-spec.md §16, the
# settings-fence step's property 3: identity exits 0 while a one-byte
# divergence in the document, a one-byte divergence in the golden, an absent
# marker, a doubled marker, a marker not followed by a fence, a fence never
# closed, an undecodable body, an undecodable side, an absent member and a
# missing side each exit non-zero naming the failure, because a gate that
# cannot fail is decoration.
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
# The scratch tree is built so that the GREEN leg is itself an assertion
# about the comparison level. The document carries the member alone, compact
# and unindented, as §11.1's fragment does; the template carries a
# `permissions` sibling before it, indented; the golden carries the same
# sibling after it, indented differently again. Identity across those three
# is green, which is only true of a comparison over the decoded member — the
# naive design, cmp against the template file, is red on this tree by
# construction.
#
# The scratch member's value is a bare JSON string, so its canonical form is
# the JSON string literal: byte 0 is the opening quote and byte 1 the first
# character of the string. The one-byte plants below change that first
# character, which is why the offset the assertions expect is 1.
#
# Every row of the table is exercised rather than one representative row: a
# row the gate silently ignored — a typo in a path, a loop that stops at the
# first row — would show up here as a green run after a planted divergence.
# Every plant is followed by a restore that must return the gate to green, so
# no assertion can pass on a previous plant's residue.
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

# The scratch member's value, and the one-byte divergence: the first
# character of the string, lower case against upper case.
command_ok='scratch SessionStart command'
command_bad='Scratch SessionStart command'
byte_ok="0x73 ('s')"
byte_bad="0x53 ('S')"

# build_object MEMBER VALUE — the nested object a dotted member path names,
# compact and on one line: `a.b` with value V becomes {"a":{"b":V}}. Built
# from the row rather than hard-coded, so a second row with a different
# member path needs no change here.
build_object() {
  _m=$1
  _open=''
  _close=''
  while [ -n "$_m" ]; do
    case "$_m" in
    *.*)
      _seg=${_m%%.*}
      _m=${_m#*.}
      ;;
    *)
      _seg=$_m
      _m=''
      ;;
    esac
    _open="$_open{\"$_seg\":"
    _close="$_close}"
  done
  printf '%s%s%s' "$_open" "$2" "$_close"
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

# The fenced body: the member alone, compact, as §11.1's fragment is.
write_body() {
  build_object "$2" "$3" >"$1"
  echo >>"$1"
}

# The template: a `permissions` sibling BEFORE the member, and the whole
# object indented. ${_obj#?} drops the object's opening brace so the sibling
# can be spliced in ahead of it.
write_template() {
  _obj=$(build_object "$2" "$3")
  printf '  {"permissions": {"deny": ["Bash(sqlite3:*)"]}, %s\n' "${_obj#?}" >"$1"
}

# The golden: the same sibling AFTER the member and indented with a tab, so
# the green leg also asserts that object order and indentation do not reach
# the comparison. ${_obj%?} drops the object's closing brace.
write_golden() {
  _obj=$(build_object "$2" "$3")
  printf '\t%s,"permissions":{"deny":["Bash(sqlite3:*)"]}}\n' "${_obj%?}" >"$1"
}

# The scratch document, written WHOLE from this one generator on every plant
# rather than patched back, so no plant can leave a residue the next
# assertion reads. $1 out, $2 marker, $3 the file whose bytes the fenced
# block carries, $4 the shape:
#   full      the guarded block, well formed
#   nomarker  the same document with the lead-in line removed
#   doubled   the lead-in line a second time, further down; the FIRST
#             occurrence still opens a well-formed block, so a gate that
#             counted occurrences only at extraction time would go green
#   nofence   the lead-in line followed by prose instead of a fence
#   unclosed  the closing fence of the guarded block removed, and with it
#             every later fence delimiter, so the block genuinely reaches end
#             of file unclosed rather than being closed by the next one
# Every other shape carries a second, unrelated fenced block after the
# guarded one, so a rule that scanned for "the next fence anywhere" rather
# than the fence adjacent to its lead-in is caught here.
write_doc() {
  {
    echo "Prose before the block, mentioning no marker at all."
    echo
    case "$4" in
    nomarker) ;;
    *) printf '%s\n' "$2" ;;
    esac
    echo
    case "$4" in
    nofence)
      echo "A paragraph where the fenced block should be."
      ;;
    *)
      echo '```json'
      cat "$3"
      case "$4" in
      unclosed) ;;
      *) echo '```' ;;
      esac
      ;;
    esac
    echo
    echo "Prose after the block."
    case "$4" in
    doubled)
      echo
      printf '%s\n' "$2"
      echo
      echo "More prose, after the second occurrence."
      ;;
    esac
    case "$4" in
    unclosed) ;;
    *)
      echo
      echo '```'
      echo "an unrelated fenced block, which is not the settings block"
      echo '```'
      ;;
    esac
  } >"$1"
}

# restore ROW — the whole scratch tree for one row, back to identity.
restore() {
  write_body "$work/.body" "$member" "\"$command_ok\""
  write_doc "$work/$doc" "$marker" "$work/.body" full
  write_template "$work/$template" "$member" "\"$command_ok\""
  write_golden "$work/$golden" "$member" "\"$command_ok\""
}

# Build the scratch tree from the gate's own table, so adding a row to the
# gate needs no change here.
count=0
while IFS= read -r row; do
  [ -n "$row" ] || continue
  split_row "$row"
  count=$((count + 1))
  mkdir -p "$work/$(dirname "$doc")" "$work/$(dirname "$template")" \
    "$work/$(dirname "$golden")"
  restore
done <<ROWS
$rows
ROWS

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
  grep -qxF "check-settings-fence: $count guarded members identical across their three copies"; then
  fail "the gate went green without naming the $count guarded members:
$out"
fi

# 2. The step names what it does not compare (§16, property 2). Matched as a
# substring rather than a whole line: the note's own lines carry an em dash
# and a section sign, and a case glob compares bytes in every locale.
case "$out" in
*"NOT compared"*".claude/settings.json"*"permissions"*) ;;
*) fail "the gate must name this repository's own settings file and the permissions object as not compared; it printed:
$out" ;;
esac

# Red, row by row.
while IFS= read -r row; do
  [ -n "$row" ] || continue
  split_row "$row"
  leaf=${member##*.}
  absent=$(absent_member "$member")

  # 3. A one-byte divergence in the DOCUMENT's command string. The DRIFT line
  # is matched as a WHOLE LINE: an exit code alone does not prove the gate
  # found this defect, and a bare substring search over the combined output
  # would also be satisfied by the not-compared note printed on every run.
  # The offset line is asserted too, so "names the first differing byte" is a
  # claim about a place and not about a sentence.
  write_body "$work/.body" "$member" "\"$command_bad\""
  write_doc "$work/$doc" "$marker" "$work/.body" full
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "a one-byte divergence in the command string of $doc did not fail the gate"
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
  if ! printf '%s\n' "$out" |
    grep -qxF "  the third copy is $golden"; then
    fail "the gate reported drift in $doc without naming the third copy:
$out"
  fi
  restore
  run_gate
  if [ "$status" -ne 0 ]; then
    fail "restoring $doc left the gate red ($status):
$out"
  fi

  # 4. The same one-byte divergence in the GOLDEN instead — the leg that
  # proves the third copy is compared and not merely printed.
  write_golden "$work/$golden" "$member" "\"$command_bad\""
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "a one-byte divergence in the command string of $golden did not fail the gate"
  fi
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
  restore
  run_gate
  if [ "$status" -ne 0 ]; then
    fail "restoring $golden left the gate red ($status):
$out"
  fi

  # 5a. An absent marker, named.
  write_doc "$work/$doc" "$marker" "$work/.body" nomarker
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
  write_doc "$work/$doc" "$marker" "$work/.body" doubled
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
  write_doc "$work/$doc" "$marker" "$work/.body" nofence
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
  write_doc "$work/$doc" "$marker" "$work/.body" unclosed
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "an unclosed fence in $doc did not fail the gate"
  fi
  if ! printf '%s\n' "$out" |
    grep -qxF "check-settings-fence: the fenced block after the lead-in marker in $doc is never closed"; then
    fail "the gate failed without naming the unclosed fence in $doc:
$out"
  fi
  restore

  # 6. An undecodable body and an undecodable side, each naming the file and
  # the decoder's position. Matched as a whole line through a pattern rather
  # than a literal: the decoder's own wording is Python's, not this gate's,
  # and pinning it here would make the fixture red on a stdlib reword. The
  # anchors are the gate's own prefix and the position the assertion is about.
  printf '{not json\n' >"$work/.body"
  write_doc "$work/$doc" "$marker" "$work/.body" full
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "an undecodable fenced body in $doc did not fail the gate"
  fi
  if ! printf '%s\n' "$out" |
    grep -qE "^check-settings-fence: the fenced block in $doc is not valid JSON: .*line [0-9]+ column [0-9]+.*$"; then
    fail "the gate failed without naming the undecodable body in $doc and its position:
$out"
  fi
  restore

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
    restore
  done

  # 7. The member removed from each of the three copies in turn, naming the
  # copy and the segment that is not there.
  write_body "$work/.body" "$absent" "\"$command_ok\""
  write_doc "$work/$doc" "$marker" "$work/.body" full
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "a member absent from $doc did not fail the gate"
  fi
  if ! printf '%s\n' "$out" |
    grep -qxF "check-settings-fence: the member $member is absent from $doc: no '$leaf' there"; then
    fail "the gate failed without naming the absent member in $doc:
$out"
  fi
  restore

  write_template "$work/$template" "$absent" "\"$command_ok\""
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "a member absent from $template did not fail the gate"
  fi
  if ! printf '%s\n' "$out" |
    grep -qxF "check-settings-fence: the member $member is absent from $template: no '$leaf' there"; then
    fail "the gate failed without naming the absent member in $template:
$out"
  fi
  restore

  write_golden "$work/$golden" "$absent" "\"$command_ok\""
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "a member absent from $golden did not fail the gate"
  fi
  if ! printf '%s\n' "$out" |
    grep -qxF "check-settings-fence: the member $member is absent from $golden: no '$leaf' there"; then
    fail "the gate failed without naming the absent member in $golden:
$out"
  fi
  restore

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

  restore
  run_gate
  if [ "$status" -ne 0 ]; then
    fail "restoring the scratch tree for $doc left the gate red ($status):
$out"
  fi
done <<ROWS
$rows
ROWS

echo "check-settings-fence-fixture: identity exits 0 across three indentations and two object orders and names its rows; a one-byte difference in the document's command string, the same difference in the golden's, an absent lead-in marker, a doubled lead-in marker, a marker not followed by a fence, an unclosed fence, an undecodable body, an undecodable template, an undecodable golden, the member absent from each of the three copies and each of the three files missing in turn each exit non-zero naming the failure, on each of the $count guarded rows"
