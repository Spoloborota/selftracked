#!/usr/bin/env python3
"""Schema-fence gate — docs/v0-spec.md §16, amendment
openspec/changes/the-schema-section-is-gated/ (task #345).

internal/schema/ddl.sql calls itself "Verbatim from the specification's §5":
it is the file the binary compiles in and every dump carries, and §5 is where
a reader learns the schema. Nothing held the two together — a schema version
edits both by hand, and their agreement was a reviewer's diff. This gate
holds §5's SQL to the file.

The rule is §16's, implemented here without liberties.

  1. The section is the unit. The heading line `## 5. Data model` must occur
     in the document exactly once, matched as a whole line; zero and
     more-than-one are two distinct named failures. The section runs from
     that line to the next line beginning `## `, or to the end of the
     document.
  2. Every fenced block in the section whose opening line is exactly three
     backticks followed by `sql` is taken, in document order; its body is
     every line strictly between that fence and the first following line
     that is a closing fence alone (three backticks, trailing spaces and
     tabs tolerated on that delimiter line only). A fenced block opened by
     any other line is walked to its own closing fence and left out, so a
     line inside it cannot be mistaken for an opener. A fence never closed
     inside the section and a section holding no `sql` block are named
     failures. The bodies are concatenated.
  3. In the extracted text and in the file alike, a `--` comment is dropped
     from the two dashes to the end of its line, in ONE left-to-right pass
     that tracks single-quoted string literals: a `--` inside a literal is
     content, a doubled quote inside a literal is an escaped quote, and an
     apostrophe inside a comment opens nothing. The pass must be a single
     one — the file carries a `--` inside a literal and apostrophes inside
     comments, and either order of two separate passes gets one of them
     wrong. A literal still open at the end of a text is a named failure.
  4. Trailing whitespace is trimmed and a line left empty is dropped. The
     lines that remain must be equal, in order and with their indentation.
     Nothing else is tolerated: the file's header forbids reformatting it,
     and the text that quotes it is held to the same lines. The file is
     compared whole, so a statement in it that §5 does not quote is a
     difference and not an extra.

A difference names both paths and the first differing line of each with its
line number in its own file — a place, not merely a verdict.

Comments are the one thing left out, because they differ by design: the file
is frozen with its schema version while §5's comments take every amendment's
reasons. See the not-compared note printed on every run.

This gate writes no file at all.

Usage:
  check-schema-fence.py [ROOT]   compare §5's SQL with the DDL file under ROOT

ROOT defaults to the current directory, which is the repository root when
make runs this. The argument exists for the fixture, which points this gate
at a scratch tree it builds itself rather than mutating a tracked file to
prove the gate can fail.

Exits 0 when the two agree, 1 when they do not — refusals included, because
a failure class belongs in a message a reader can act on rather than in a
code table a caller must learn.
"""
import os
import sys

NAME = "check-schema-fence"

DOC = "docs/v0-spec.md"
HEADING = "## 5. Data model"
DDL = "internal/schema/ddl.sql"

SECTION_END = "## "
FENCE = "```"
SQL_OPENER = "```sql"

# Printed on every run, green or red: "the schema fence is green" must not be
# read as "§5 and the file say the same thing in their comments".
NOT_COMPARED = f"""{NAME}: NOT compared — comments. {DDL} is frozen with
  its schema version while §5's comments take every amendment's reasons, so
  the two differ there by design. Nor the frozen per-version copies the
  migration chain loads: §5 describes the current version only. Green here
  means the SQL outside comments is the same, line for line."""


class Refusal(Exception):
    """A named failure: the message is the whole report."""


def read_lines(root, rel):
    path = os.path.join(root, rel)
    try:
        with open(path, encoding="utf-8", newline="") as fh:
            text = fh.read()
    except FileNotFoundError:
        raise Refusal(f"{rel} is missing") from None
    except (OSError, UnicodeDecodeError) as err:
        raise Refusal(f"{rel} cannot be read: {err}") from None
    # A line ends at LF alone; a carriage return before it stays on the
    # line. A carriage return is trimmed from a compared line with the rest
    # of the trailing whitespace, so a CRLF copy of the DDL file compares
    # equal to its LF copy. The heading and fence lines of the specification
    # are matched carriage return included, so a CRLF specification is
    # refused at the heading, which none of its lines then equals.
    lines = text.split("\n")
    if lines and lines[-1] == "":
        lines.pop()
    return lines


def is_closing_fence(line):
    return line.startswith(FENCE) and line[len(FENCE):].strip(" \t") == ""


def section_sql(lines):
    """The (line number, text) pairs of every sql block of the section."""
    at = [i for i, line in enumerate(lines) if line == HEADING]
    if not at:
        raise Refusal(f"the heading {HEADING!r} does not occur in {DOC}")
    if len(at) > 1:
        raise Refusal(
            f"the heading {HEADING!r} occurs {len(at)} times in {DOC}; "
            "it must occur exactly once")
    start = at[0] + 1
    end = len(lines)
    for i in range(start, len(lines)):
        if lines[i].startswith(SECTION_END):
            end = i
            break

    out = []
    blocks = 0
    i = start
    while i < end:
        line = lines[i]
        if not line.startswith(FENCE):
            i += 1
            continue
        taken = line == SQL_OPENER
        opened = i
        i += 1
        while i < end and not is_closing_fence(lines[i]):
            if taken:
                out.append((i + 1, lines[i]))
            i += 1
        if i >= end:
            raise Refusal(
                f"the fence opened at {DOC}:{opened + 1} is never closed "
                "inside the section")
        if taken:
            blocks += 1
        i += 1
    if blocks == 0:
        raise Refusal(
            f"the section {HEADING!r} of {DOC} holds no block opened by "
            f"{SQL_OPENER!r}")
    return out, blocks


def without_comments(numbered, rel):
    """Drop `--` comments in one literal-aware pass; trim; drop empty lines."""
    out = []
    literal_from = 0  # the line a still-open literal began on; 0 when none
    for number, line in numbered:
        kept = []
        i = 0
        while i < len(line):
            ch = line[i]
            if literal_from:
                kept.append(ch)
                if ch == "'":
                    if line[i + 1:i + 2] == "'":
                        kept.append("'")
                        i += 1
                    else:
                        literal_from = 0
            elif ch == "'":
                literal_from = number
                kept.append(ch)
            elif line.startswith("--", i):
                break
            else:
                kept.append(ch)
            i += 1
        text = "".join(kept).rstrip()
        if text:
            out.append((number, text))
    if literal_from:
        raise Refusal(
            f"the string literal opened at {rel}:{literal_from} is never "
            "closed")
    return out


def describe(rel, lines, index):
    if index < len(lines):
        number, text = lines[index]
        # The line is file content echoed to a terminal or a log: a rune
        # that is not printable — a control, a line or paragraph separator,
        # a bidirectional override — is shown as its escape, never raw.
        shown = "".join(ch if ch.isprintable() else ascii(ch)[1:-1]
                        for ch in text)
        return f"  {rel}:{number}: {shown}"
    return f"  {rel}: no further line"


def main(argv):
    if len(argv) > 2:
        print(f"usage: {os.path.basename(argv[0])} [ROOT]", file=sys.stderr)
        return 1
    root = argv[1] if len(argv) == 2 else "."

    print(NOT_COMPARED)
    try:
        doc_sql, blocks = section_sql(read_lines(root, DOC))
        doc = without_comments(doc_sql, DOC)
        ddl = without_comments(
            list(enumerate(read_lines(root, DDL), start=1)), DDL)
    except Refusal as refusal:
        print(f"{NAME}: FAIL — {refusal}", file=sys.stderr)
        return 1

    for index in range(max(len(doc), len(ddl))):
        same = (index < len(doc) and index < len(ddl)
                and doc[index][1] == ddl[index][1])
        if not same:
            print(
                f"{NAME}: FAIL — the SQL of {DOC}'s section 5 and {DDL} "
                "differ; first differing line of each:\n"
                f"{describe(DOC, doc, index)}\n{describe(DDL, ddl, index)}",
                file=sys.stderr)
            return 1

    print(f"{NAME}: {len(ddl)} lines of SQL identical in {DOC} section 5 "
          f"({blocks} blocks) and {DDL}")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
