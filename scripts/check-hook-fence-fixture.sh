#!/bin/sh
# Red fixture for the spec-fence gate — docs/v0-spec.md section 16, the
# spec-fence step's property 3: identity exits 0 while a one-character
# difference in the body, an absent marker, a doubled marker, an unclosed
# fence and a missing side each exit non-zero naming the failure, because a
# gate that cannot fail is decoration.
#
# The gate reads a document and a template that live in the working tree, so
# proving it fails must not mean corrupting one: a fixture killed between
# planting a divergence and restoring it would strand a mutilated
# docs/v0-spec.md, and the repository would carry the damage into its next
# commit. This fixture therefore never reads, writes or diffs a tracked file.
# It asks the gate for its fence table (--list), SYNTHESIZES a scratch
# document and template with the same relative paths under a temporary
# directory, and points the gate there through its ROOT argument. Synthesized
# rather than copied, so the fixture stays independent of the specification's
# future rewording and its identity assertion stays a statement about the
# gate rather than about the document; the gate's own run against the real
# document, seconds later in the same make target, is what couples to the
# tracked file.
#
# Every row of the table is exercised rather than one representative row: a
# row the gate silently ignored — a typo in a path, a loop that stops at the
# first fence — would show up here as a green run after a planted divergence.
#
# Exits 0 when the gate behaves as specified; 1 with the failing assertion.
set -eu

gate="$(dirname "$0")/check-hook-fence.sh"
[ -f "$gate" ] || {
  echo "check-hook-fence-fixture: $gate not found" >&2
  exit 1
}

fail() {
  echo "check-hook-fence-fixture: FAILED — $*" >&2
  exit 1
}

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT INT TERM

out=""
status=0
# The gate is run with stdin closed. It does not need to be: every loop in
# check-hook-fence.sh is fed by its own here-document and nothing there reads
# inherited stdin, so today this redirect changes no behaviour. It is kept as
# insulation, because run_gate is called from inside a `while read` loop fed
# by a here-document: were the gate ever to grow a read from stdin, it would
# consume the rows this fixture has not processed yet and the fixture would
# silently stop exercising them.
run_gate() {
  out=$(sh "$gate" "$work" 2>&1 </dev/null) && status=0 || status=$?
}

rows=$(sh "$gate" --list)
[ -n "$rows" ] || fail "the gate lists no fences to guard"

# A row is three '|'-separated fields. The gate refuses a row of any other
# shape, so this fixture must recognise the same shape: reading two fields
# where the gate reads three would turn a malformed row into a green gate the
# fixture then reports as "identity must exit 0, got 1" — blaming the gate for
# refusing correctly. Sets doc, marker and template for the row it is given.
split_row() {
  doc=${1%%|*}
  _rest=${1#*|}
  marker=${_rest%%|*}
  template=${_rest#*|}
  case "$template" in
  *'|'*) fail "malformed fence row from the gate's --list (expected 'document|marker|template'): $1" ;;
  esac
  if [ "$_rest" = "$1" ] || [ "$template" = "$_rest" ] ||
    [ -z "$doc" ] || [ -z "$marker" ] || [ -z "$template" ]; then
    fail "malformed fence row from the gate's --list (expected 'document|marker|template'): $1"
  fi
}

# The scratch template: a few lines that look like a hook and carry no line
# that is a bare fence delimiter.
write_template() {
  cat >"$1" <<'TEMPLATE'
#!/bin/sh
echo "scratch template" >&2
exit 0
TEMPLATE
}

# The scratch document, written WHOLE from this one generator on every plant
# rather than patched back, so no plant can leave a residue the next
# assertion reads. $1 out, $2 marker, $3 the template whose bytes the fenced
# block carries, $4 the shape:
#   full      the guarded fence, well formed
#   nomarker  the same document with the lead-in line removed
#   doubled   the lead-in line a second time, further down; the FIRST
#             occurrence still opens a well-formed block, so a gate that
#             counted occurrences only at extraction time would go green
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
    echo '```sh'
    cat "$3"
    case "$4" in
    unclosed) ;;
    *) echo '```' ;;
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
      echo "an unrelated fenced block, which is not the hook"
      echo '```'
      ;;
    esac
  } >"$1"
}

# Build the scratch tree from the gate's own table, so adding a row to the
# gate needs no change here.
count=0
while IFS= read -r row; do
  [ -n "$row" ] || continue
  split_row "$row"
  count=$((count + 1))
  mkdir -p "$work/$(dirname "$doc")" "$work/$(dirname "$template")"
  write_template "$work/$template"
  write_doc "$work/$doc" "$marker" "$work/$template" full
done <<ROWS
$rows
ROWS

# 1. Green: identity exits 0, and the summary names the row count.
run_gate
if [ "$status" -ne 0 ]; then
  fail "identity must exit 0, got $status:
$out"
fi
if ! printf '%s\n' "$out" |
  grep -qxF "check-hook-fence: $count guarded fences identical to their templates"; then
  fail "the gate went green without naming the $count guarded fences:
$out"
fi

# 2. The step names what it does not compare (spec section 16, property 2).
case "$out" in
*"post-commit"*) ;;
*) fail "the gate must name post-commit as not compared; it printed:
$out" ;;
esac

# Red, row by row.
while IFS= read -r row; do
  [ -n "$row" ] || continue
  split_row "$row"

  # 3. A one-character difference in the body. The DRIFT line for this row is
  # matched as a WHOLE LINE: an exit code alone does not prove the gate found
  # this defect, and a bare substring search over the combined output would
  # also be satisfied by the not-compared note the gate prints on every run.
  awk 'NR == 1 { print $0 "x"; next } { print }' \
    "$work/$template" >"$work/variant.tmp"
  write_doc "$work/$doc" "$marker" "$work/variant.tmp" full
  rm -f "$work/variant.tmp"
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "a one-character divergence in the fence body of $doc did not fail the gate"
  fi
  if ! printf '%s\n' "$out" |
    grep -qxF "check-hook-fence: DRIFT the fence body in $doc differs from $template"; then
    fail "the gate failed without reporting drift for $doc:
$out"
  fi
  write_doc "$work/$doc" "$marker" "$work/$template" full
  run_gate
  if [ "$status" -ne 0 ]; then
    fail "restoring the fence body of $doc left the gate red ($status):
$out"
  fi

  # 4a. An absent marker, named.
  write_doc "$work/$doc" "$marker" "$work/$template" nomarker
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "an absent lead-in marker in $doc did not fail the gate"
  fi
  if ! printf '%s\n' "$out" |
    grep -qxF "check-hook-fence: the lead-in marker is not in $doc: $marker"; then
    fail "the gate failed without naming the absent marker in $doc:
$out"
  fi

  # 4b. A doubled marker, named with its count. Two plants, because a gate
  # that counted occurrences only at extraction time would pass this one by
  # matching the first occurrence and going green.
  write_doc "$work/$doc" "$marker" "$work/$template" doubled
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "a doubled lead-in marker in $doc did not fail the gate"
  fi
  if ! printf '%s\n' "$out" |
    grep -qxF "check-hook-fence: the lead-in marker appears 2 times in $doc, expected exactly once: $marker"; then
    fail "the gate failed without naming the doubled marker in $doc:
$out"
  fi

  # 5. An unclosed fence, naming the document.
  write_doc "$work/$doc" "$marker" "$work/$template" unclosed
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "an unclosed fence in $doc did not fail the gate"
  fi
  if ! printf '%s\n' "$out" |
    grep -qxF "check-hook-fence: the fenced block after the lead-in marker in $doc is never closed"; then
    fail "the gate failed without naming the unclosed fence in $doc:
$out"
  fi
  write_doc "$work/$doc" "$marker" "$work/$template" full

  # 6a. An absent template.
  mv "$work/$template" "$work/$template.away"
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "a missing template $template did not fail the gate"
  fi
  if ! printf '%s\n' "$out" |
    grep -qxF "check-hook-fence: the fence table names a template that is not there: $template"; then
    fail "the gate failed without naming the missing template $template:
$out"
  fi
  mv "$work/$template.away" "$work/$template"

  # 6b. An absent document.
  mv "$work/$doc" "$work/$doc.away"
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "a missing document $doc did not fail the gate"
  fi
  if ! printf '%s\n' "$out" |
    grep -qxF "check-hook-fence: the fence table names a document that is not there: $doc"; then
    fail "the gate failed without naming the missing document $doc:
$out"
  fi
  mv "$work/$doc.away" "$work/$doc"

  run_gate
  if [ "$status" -ne 0 ]; then
    fail "restoring $doc and $template left the gate red ($status):
$out"
  fi
done <<ROWS
$rows
ROWS

echo "check-hook-fence-fixture: identity exits 0 and names its rows; a one-character difference in the fence body, an absent lead-in marker, a doubled lead-in marker, an unclosed fence, a missing template and a missing document each exit non-zero naming the failure, on each of the $count guarded rows"
