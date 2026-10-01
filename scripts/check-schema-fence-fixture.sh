#!/bin/sh
# Red fixture for the schema-fence gate — docs/v0-spec.md section 16,
# amendment the-schema-section-is-gated, property 4: a gate that cannot fail
# is decoration, so before the gate reports that the two texts agree this
# fixture proves it reports when they do not.
#
# It reads, writes and diffs no tracked file. It synthesizes a scratch tree
# under its own `mktemp -d` directory — a small document with a section 5
# holding two sql blocks, and the DDL file they quote — and runs the REAL
# gate against that tree through its ROOT argument, never a re-implementation
# of it. Every case rebuilds both files from scratch, so no case inherits
# another's plant.
#
# The scratch SQL is small but carries every construct the rule turns on:
# comments that differ between the two sides, a trailing comment after code,
# an apostrophe inside a comment, a `--` inside a string literal, a doubled
# quote inside a literal, an indented continuation line, and a fenced block
# of another kind standing inside the section.
#
# Each red case asserts the exit status AND a phrase of the failure it
# planted: an exit code alone does not prove the gate found THIS defect.
set -eu

script_dir="$(cd "$(dirname "$0")" && pwd)"
gate="$script_dir/check-schema-fence.py"
name="check-schema-fence-fixture"

fail() {
  echo "$name: FAIL — $1" >&2
  exit 1
}

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT INT TERM

doc="$work/docs/v0-spec.md"
ddl="$work/internal/schema/ddl.sql"

# The three statements both sides share, as the DOCUMENT words them. The
# comment lines differ from the file's on purpose.
doc_tables() {
  cat <<'EOF'
-- 5.1 things: the document's own comment, which the file does not carry.
CREATE TABLE things (
  id INTEGER PRIMARY KEY,
  note TEXT NOT NULL DEFAULT ''  -- the owner's note; it's free prose
) STRICT;
EOF
}

doc_triggers() {
  cat <<'EOF'
CREATE TRIGGER things_note BEFORE UPDATE ON things
  WHEN NEW.note = 'it''s gone'
  BEGIN SELECT RAISE(ABORT,'pass the reason in --note'); END;
CREATE TRIGGER things_no_delete BEFORE DELETE ON things
  BEGIN SELECT RAISE(ABORT,'things are never deleted'); END;
EOF
}

# The same statements as the FILE words them: other comments, same code.
ddl_text() {
  cat <<'EOF'
-- scratch schema, version 1. Do not reformat.

CREATE TABLE things (
  id INTEGER PRIMARY KEY,
  note TEXT NOT NULL DEFAULT ''
) STRICT;

-- The file's own comment about the triggers.
CREATE TRIGGER things_note BEFORE UPDATE ON things
  WHEN NEW.note = 'it''s gone'
  BEGIN SELECT RAISE(ABORT,'pass the reason in --note'); END;
CREATE TRIGGER things_no_delete BEFORE DELETE ON things
  BEGIN SELECT RAISE(ABORT,'things are never deleted'); END;
EOF
}

# write_doc HEADING TABLES TRIGGERS — the scratch document. The section
# holds prose, a fenced block of another kind whose body LOOKS like an
# opener, the two sql blocks, and ends at the next `## ` heading, after
# which a decoy sql block stands outside the section.
write_doc() {
  mkdir -p "$(dirname "$doc")"
  {
    printf '# scratch specification\n\n## 4. References\n\nProse.\n\n'
    printf '%s\n\nProse before the first block.\n\n' "$1"
    printf '```text\n```sql is how a block opens\nCREATE TABLE decoy_inside (x);\n```\n\n'
    printf '```sql\n%s\n```\n\n### Schema gates (triggers)\n\n' "$2"
    printf '```sql\n%s\n```\n\n' "$3"
    printf '## 6. CLI\n\n```sql\nCREATE TABLE decoy_outside (x);\n```\n'
  } > "$doc"
}

write_ddl() {
  mkdir -p "$(dirname "$ddl")"
  printf '%s\n' "$1" > "$ddl"
}

restore() {
  write_doc '## 5. Data model' "$(doc_tables)" "$(doc_triggers)"
  write_ddl "$(ddl_text)"
}

run_gate() {
  status=0
  out="$(python3 "$gate" "$work" 2>&1)" || status=$?
}

expect_green() {
  run_gate
  if [ "$status" -ne 0 ]; then
    fail "$1 must exit 0, exited $status:
$out"
  fi
}

# expect_red WHAT PHRASE — non-zero, the output names the failure, and the
# not-compared note stands on a red run as on a green one.
expect_red() {
  run_gate
  if [ "$status" -eq 0 ]; then
    fail "$1 exited 0; the gate did not see it:
$out"
  fi
  case "$out" in
    *"NOT compared — comments"*) ;;
    *) fail "$1: a red run must still say that comments are not compared:
$out" ;;
  esac
  case "$out" in
    *"$2"*) ;;
    *) fail "$1 exited $status without naming the failure ($2):
$out" ;;
  esac
}

# plant_doc SED-EXPRESSION — a stream edit into a new file, never `sed -i`,
# whose in-place flag differs between BSD and GNU sed.
plant_doc() {
  sed "$1" "$doc" > "$work/planted" && mv "$work/planted" "$doc"
}

plant_ddl() {
  sed "$1" "$ddl" > "$work/planted" && mv "$work/planted" "$ddl"
}

# 1. Identity: the two sides differ in every comment and agree in every
#    line of code. The run names what it does not compare.
restore
expect_green "identity (comments differing on both sides)"
case "$out" in
  *"NOT compared — comments"*) ;;
  *) fail "a green run must say that comments are not compared:
$out" ;;
esac
case "$out" in
  *"(2 blocks)"*) ;;
  *) fail "the gate must take the two sql blocks of the section and no other:
$out" ;;
esac

# 2. A difference in comments alone, on either side, stays green.
restore
plant_doc 's/the document.s own comment/a reworded comment/'
plant_ddl 's/The file.s own comment about the triggers/Another comment; with a semicolon/'
expect_green "a difference in comments alone"

# 3. One character of a statement.
restore
plant_doc 's/id INTEGER PRIMARY KEY/id INTEGER PRIMARY KEX/'
expect_red "a one-character difference in a statement" "differ; first differing line"
case "$out" in
  *"docs/v0-spec.md:"*"KEX"*"internal/schema/ddl.sql:4:"*) ;;
  *) fail "a difference must name the first differing line of each file with its line number:
$out" ;;
esac

# 4. A difference AFTER a `--` inside a string literal: the literal is
#    content, so a pass that cut the line at the dashes would miss it.
restore
plant_ddl 's/in --note/in --notes/'
expect_red "a difference after -- inside a string literal" "differ; first differing line"

# 5. A statement present on one side only, in each direction.
restore
write_ddl "$(ddl_text)
CREATE TRIGGER things_extra BEFORE INSERT ON things
  BEGIN SELECT RAISE(ABORT,'extra'); END;"
expect_red "a statement the document does not quote" "docs/v0-spec.md: no further line"
restore
write_doc '## 5. Data model' "$(doc_tables)" "$(doc_triggers)
CREATE TRIGGER things_extra BEFORE INSERT ON things
  BEGIN SELECT RAISE(ABORT,'extra'); END;"
expect_red "a statement the file does not carry" "internal/schema/ddl.sql: no further line"

# 6. Two statements exchanged: the same lines in another order.
restore
write_doc '## 5. Data model' "$(doc_triggers)" "$(doc_tables)"
expect_red "two statements exchanged" "differ; first differing line"

# 7. A changed indentation: line structure is not normalised.
restore
plant_doc 's/^  BEGIN SELECT RAISE(ABORT,.things are never deleted.); END;/    BEGIN SELECT RAISE(ABORT,'"'"'things are never deleted'"'"'); END;/'
expect_red "a changed indentation" "differ; first differing line"

# 8. A string literal never closed.
restore
plant_ddl "s/'things are never deleted'/'things are never deleted/"
expect_red "an unclosed string literal" "is never closed"

# 9. The heading absent, then doubled.
restore
write_doc '## 5. Data models' "$(doc_tables)" "$(doc_triggers)"
expect_red "an absent heading" "does not occur"
restore
printf '\n## 5. Data model\n' >> "$doc"
expect_red "a doubled heading" "occurs 2 times"

# 10. A section holding no sql block.
restore
plant_doc 's/^```sql$/```/'
expect_red "a section with no sql block" "holds no block"

# 11. A fence never closed inside the section.
restore
awk 'BEGIN { seen = 0 }
     /^```$/ { seen++; if (seen == 3) next }
     { print }' "$doc" > "$work/planted" && mv "$work/planted" "$doc"
expect_red "an unclosed fence" "is never closed inside the section"

# 12. Each file missing in turn.
restore
rm "$doc"
expect_red "a missing document" "docs/v0-spec.md is missing"
restore
rm "$ddl"
expect_red "a missing DDL file" "internal/schema/ddl.sql is missing"

# 13. A line that is exactly the sql opener, inside a block of another kind:
#     that block is walked to its own closing fence, so the line opens
#     nothing and the decoy statement under it is not taken.
restore
plant_doc 's/^```sql is how a block opens$/```sql/'
expect_green "an exact sql opener inside a block of another kind"

# 14. Trailing spaces and a tab on the closing fence of an sql block: that
#     delimiter line still closes the block.
restore
trailing="$(printf '  \t')"
awk -v trailing="$trailing" 'BEGIN { seen = 0 }
     /^```$/ { seen++; if (seen == 2) $0 = $0 trailing }
     { print }' "$doc" > "$work/planted" && mv "$work/planted" "$doc"
expect_green "a closing fence with trailing spaces and a tab"

# 15. The DDL file with CRLF line ends: the carriage return is trimmed from
#     each compared line, so the two texts still agree.
restore
cr="$(printf '\r')"
plant_ddl "s/\$/$cr/"
expect_green "a DDL file with CRLF line ends"

# 16. A block whose opener only begins with the sql one (`sqlite`): it is
#     not taken, so the SQL-looking lines inside it are not compared.
restore
plant_doc 's/^```text$/```sqlite/'
expect_green "a block whose opener only begins with the sql one"

# 17. A differing line that carries an escape character and a bidirectional
#     override: the gate echoes that line to a terminal or a log, so it
#     shows each such rune as its escape and never raw. The two runes come
#     from printf, so this file holds neither.
restore
esc="$(printf '\033')"
rlo="$(printf '\342\200\256')"
plant_doc "s/id INTEGER PRIMARY KEY/id INTEGER PRIMARY KEY ${esc}[31m${rlo}/"
expect_red "a differing line carrying non-printable runes" "differ; first differing line"
case "$out" in
  *'\x1b[31m\u202e'*) ;;
  *) fail "the echoed line must show an escape character and a bidirectional override as their escapes:
$out" ;;
esac
case "$out" in
  *"$esc"* | *"$rlo"*) fail "the echoed line must not carry a non-printable rune raw" ;;
esac

# The untouched pair is green again: the cases above planted, they did not
# leave the gate red for a reason of their own.
restore
expect_green "the restored scratch tree"

echo "$name: identity exits 0 and so do a difference in comments alone, an exact sql opener inside a block of another kind, a closing fence with trailing spaces and a tab, a DDL file with CRLF line ends and a block whose opener only begins with the sql one; a one-character difference in a statement, a difference after -- inside a string literal, a statement on one side only (each direction), two statements exchanged, a changed indentation, an unclosed string literal, an absent heading, a doubled heading, a section with no sql block, an unclosed fence and each file missing in turn each exit non-zero naming the failure; a differing line carrying non-printable runes is echoed with each shown as its escape"
