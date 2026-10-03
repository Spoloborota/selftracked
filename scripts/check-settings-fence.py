#!/usr/bin/env python3
"""Settings-fence gate — docs/v0-spec.md §16, amendment
openspec/changes/the-fence-covers-the-sessionstart-command/, extended to
§11.4's correlation hooks by amendment
openspec/changes/the-journal-record-carries-correlation/ (Edit 7).

Each guarded hook member exists three times in this repository: its fenced
block inside the specification (§11.1's SessionStart command, §11.4's
PreToolUse and PermissionRequest members), the scaffold template
internal/scaffold/templates/claude_settings.json, and that template's golden
internal/scaffold/testdata/golden/.claude/settings.json. TestInitGolden holds
the golden to the template today; nothing held the specification's copy to
either, and two amendments in one week diffed the three by hand. This gate
holds them equal, so a template edit that did not propagate can no longer
surface first as a specification describing a hook the tool does not install
— the more so here, §11.1's copy being the one an adopter reads when
hand-installing the hook into a settings file the scaffold declines to
overwrite.

The extraction rule is §16's, shared word for word with
scripts/check-hook-fence.sh and implemented here without liberties. Per row,
in this order:
  1. the lead-in marker must occur in the document exactly once, matched as
     a whole line; zero and more-than-one are two distinct named failures;
  2. the first non-blank line after the marker must open a fenced block — a
     line beginning with three backticks. A non-blank, non-fence line there
     is a failure, not a search that continues: the block is identified by
     adjacency to its lead-in, and a gate that scanned forward for the next
     fence anywhere would silently compare a different block after a reword;
  3. the body is every line strictly between that opening fence and the
     first following line that is a closing fence alone (three backticks,
     trailing spaces and tabs tolerated on that delimiter line only).
     Reaching end of file first is a failure.

Past the extraction this gate DECODES where its sibling compares bytes, and
the reason is stated rather than left to the reader. Each guarded block
quotes a FRAGMENT — its only top-level member is `hooks`, while the template
carries `permissions` beside it — at its own indentation, and the
specification's command line even carries the block's closing braces on the
same line. There is no byte comparison between them that could exist: not
whole-file, and not line-wise after stripping indentation. What the three
copies genuinely share is the decoded member each row names, so:
  4. body, template and golden are decoded as JSON, the member named by the
     row is selected from each by walking its dotted path, and the three
     values are compared with `==`. That member and not the whole `hooks`
     object is the comparison level: §11.1 documents the SessionStart member
     alone and §11.4 its PreToolUse and PermissionRequest members, and a
     template that later carried a second hook event must not redden a
     block that never claimed to quote it.
A disagreement names all three paths and the first differing byte of a
canonical serialization (sorted keys, no spaces), so the offset is a stable
place in the value rather than an artifact of authoring order or indentation.

The pairs compared are document<->template and template<->golden, which
between them cover the three: a divergence in any one copy names it and the
copy it broke away from, with the third named on its own line. The golden
leg is redundant with TestInitGolden today — `init` writes the settings file
from the embedded template verbatim — and is kept for the case that write
ever grows a substitution, the golden being regenerated from the generator
rather than from the template.

This gate writes no file at all, and it never reads this repository's own
.claude/settings.json: see the not-compared note it prints on every run.

Usage:
  check-settings-fence.py [ROOT]   compare every guarded member under ROOT
  check-settings-fence.py --list   print the table, one row per line

ROOT defaults to the current directory, which is the repository root when
make runs this: make runs a recipe at the Makefile's directory, so there is
no root to resolve and the paths below are literal. The argument exists for
the fixture, which points this gate at a scratch tree it builds itself
rather than mutating a tracked file to prove the gate can fail.

Exits 0 when every guarded member is identical across its three copies, 1
when any is not — refusals included, because a failure class belongs in a
message a reader can act on rather than in a code table a caller must learn.
"""
import json
import os
import sys

NAME = "check-settings-fence"

# Marks a body extract() took from a `sh` fence: the caller compares the rest
# as a string value instead of decoding it.
SH_BODY = "\0sh:"

# The guarded members, as data: the document, the lead-in marker that locates
# the block inside it, the dotted member path compared after decoding, then
# the template and the golden the block must agree with. Guarding one more
# member is one more row here — deliberately not a code path, and the fixture
# reads this same table through --list.
#
# Fields are separated by '|', not whitespace, because a lead-in marker
# carries spaces and backticks while no path in this repository and no lead-in
# of this shape carries a pipe. A row whose field count is not five is refused
# below, so a marker that ever did contain one fails loudly rather than
# silently comparing the wrong block.
# Since amendment the-tracker-arrives-as-a-plugin the copies an adopter runs
# are the plugin's (plugin/hooks/hooks.json): §11.1 quotes the plugin's
# SessionStart command as a `sh` fence, compared with the command string at
# a dotted path that indexes into the member's lists; §11.4's two members are
# compared plugin<->document and plugin<->scaffold template, the template's
# own golden leg staying until the scaffold retires the template. The
# plugin's PreToolUse member is §11.5's dispatcher (the version gate, which
# runs §11.4's handler itself), so §11.4's PreToolUse row keeps the
# template<->golden leg only and §11.5's row holds the plugin's copy.
MEMBERS = """docs/v0-spec.md|### 11.1 SessionStart hook + `prime` contract|hooks.SessionStart.0.hooks.0.command|plugin/hooks/hooks.json|plugin/hooks/hooks.json
docs/v0-spec.md|### 11.5 Version gate|hooks.PreToolUse|plugin/hooks/hooks.json|plugin/hooks/hooks.json
docs/v0-spec.md|### 11.4 Correlation hooks|hooks.PermissionRequest|plugin/hooks/hooks.json|internal/scaffold/templates/claude_settings.json
docs/v0-spec.md|### 11.4 Correlation hooks|hooks.PreToolUse|internal/scaffold/templates/claude_settings.json|internal/scaffold/testdata/golden/.claude/settings.json
docs/v0-spec.md|### 11.4 Correlation hooks|hooks.PermissionRequest|internal/scaffold/templates/claude_settings.json|internal/scaffold/testdata/golden/.claude/settings.json"""

# Printed on every run, green or red, for the reason the installed-copy step
# names .claude/settings.json: "the settings fence is green" must not be read
# as "the settings files match".
NOT_COMPARED = f"""{NAME}: NOT compared — this repository's own .claude/settings.json,
  which check-installed-copies.sh names as the pair that must stay unguarded:
  local configuration an adopter's scaffold has no business receiving. Nor the
  'permissions' object — each guarded block quotes only the member(s) it
  names, and the deny list is verify R18's subject (§7). Green here means the
  guarded members match in the three copies above, not that the settings
  files do."""

RECONCILE = (
    "  read the difference first, then reconcile deliberately: any of the "
    "three can be the right one, which is why nothing here copies anything "
    "for you. The golden is regenerated with 'go test ./internal/scaffold "
    "-update-golden'; the specification's block and the template never are."
)


def fail(message):
    print(f"{NAME}: {message}", file=sys.stderr)


def parse_table():
    """Validate the table once, before anything reads it — --list included.

    The fixture builds its scratch tree from --list, and a row with a '..'
    component would put files outside the temporary directory it cleans up.
    A bad row is a defect in the table itself, not drift in a member, so it
    refuses the whole run rather than one comparison.
    """
    rows = []
    for raw in MEMBERS.split("\n"):
        if not raw:
            continue
        fields = raw.split("|")
        shape = "expected 'document|marker|member|template|golden'"
        if len(fields) != 5 or not all(fields):
            fail(f"malformed settings row ({shape}): {raw}")
            sys.exit(1)
        doc, marker, member, template, golden = fields
        if any(segment == "" for segment in member.split(".")):
            fail(f"malformed settings row ({shape}): {raw}")
            sys.exit(1)
        for path in (doc, template, golden):
            if ".." in path.split("/"):
                fail(f"settings row contains a '..' path component: {raw}")
                sys.exit(1)
        rows.append((doc, marker, member, template, golden))
    # A gate that compared nothing is not green. An emptied table would
    # otherwise report "0 guarded members identical" and exit 0, which is the
    # failure mode this whole step exists to make impossible.
    if not rows:
        fail("the settings table is empty — nothing was compared")
        sys.exit(1)
    return rows


def read_text(path, name):
    """Read a file as UTF-8 with no newline translation.

    newline="" rather than the default, because a CR is content: a CRLF
    document must not be silently normalized into agreement.
    """
    try:
        with open(path, "r", encoding="utf-8", newline="") as handle:
            return handle.read()
    except UnicodeDecodeError:
        fail(f"{name} is not valid UTF-8")
        return None
    except OSError as exc:
        fail(f"{name} could not be read: {exc.strerror}")
        return None


def extract(lines, marker):
    """Return (body, None) for a well-formed block, else (None, kind).

    kind is 'nofence' when the marker is not followed by a fenced block and
    'unclosed' when that block reaches end of file. The marker's multiplicity
    is counted by the caller rather than inferred here: an extractor that
    stopped at the first occurrence would go green on a document carrying the
    marker twice, which is exactly the state a reword produces.
    """
    index = 0
    total = len(lines)
    while index < total and lines[index] != marker:
        index += 1
    index += 1
    while index < total and lines[index] == "":
        index += 1
    if index >= total or not lines[index].startswith("```"):
        return None, "nofence"
    language = lines[index][3:].strip()
    index += 1
    body = []
    while index < total:
        if lines[index].rstrip(" \t") == "```":
            text = "".join(line + "\n" for line in body)
            # A `sh` fence quotes one command line, compared as the string
            # value the member path selects (§11.1 since the plugin
            # amendment); every other fence is decoded as JSON by the caller.
            if language == "sh":
                return SH_BODY + text.strip(), None
            return text, None
        body.append(lines[index])
        index += 1
    return None, "unclosed"


def select(value, member):
    """Walk the dotted member path. Returns (found, value, missing segment).

    A segment that is all digits indexes a list when the current value is a
    list (§11.1's row reaches the command string inside the SessionStart
    member's arrays); on a dict it is an ordinary key, which is what the
    fixture's synthesized objects carry.
    """
    current = value
    for segment in member.split("."):
        if isinstance(current, list) and segment.isdigit():
            index = int(segment)
            if index >= len(current):
                return False, None, segment
            current = current[index]
            continue
        if not isinstance(current, dict) or segment not in current:
            return False, None, segment
        current = current[segment]
    return True, current, None


def canonical(value):
    """The serialization the reported byte offset is an offset into.

    Sorted keys and no separator spaces, so "the first differing byte" is a
    stable place in the value and not an artifact of authoring order or of
    the indentation each copy happens to carry.
    """
    return json.dumps(
        value, sort_keys=True, ensure_ascii=False, separators=(",", ":")
    ).encode("utf-8")


def first_difference(left, right):
    for index in range(min(len(left), len(right))):
        if left[index] != right[index]:
            return index
    # Equal on the whole length of the shorter one: the first difference is
    # the byte past its end, named as such below rather than as a mismatch.
    return min(len(left), len(right))


def describe(buffer, index):
    if index >= len(buffer):
        return f"nothing (its canonical form ends at byte {len(buffer)})"
    byte = buffer[index]
    if 0x20 <= byte < 0x7F:
        return f"0x{byte:02x} ({chr(byte)!r})"
    return f"0x{byte:02x}"


def report_drift(member, name_a, value_a, name_b, value_b, third):
    left, right = canonical(value_a), canonical(value_b)
    at = first_difference(left, right)
    fail(f"DRIFT {member} differs between {name_a} and {name_b}")
    print(
        f"  first difference at byte {at} of the canonical form; "
        f"{name_a} has {describe(left, at)}, "
        f"{name_b} has {describe(right, at)}",
        file=sys.stderr,
    )
    print(f"  the third copy is {third}", file=sys.stderr)
    print(RECONCILE, file=sys.stderr)


def compare_row(root, doc, marker, member, template, golden):
    """Compare one row. Returns True when it is identical across its copies."""
    # "$1 unset" and "$1 passed as an empty string" are different mistakes;
    # the root is resolved by the caller, and here only joined.
    missing = False
    for label, relative in (
        ("document", doc),
        ("template", template),
        ("golden", golden),
    ):
        if not os.path.isfile(os.path.join(root, relative)):
            fail(f"the settings table names a {label} that is not there: {relative}")
            print(
                f"  (running from the repository root? ROOT was '{root}')",
                file=sys.stderr,
            )
            missing = True
    if missing:
        return False

    text = read_text(os.path.join(root, doc), doc)
    if text is None:
        return False
    lines = text.split("\n")

    occurrences = sum(1 for line in lines if line == marker)
    if occurrences == 0:
        fail(f"the lead-in marker is not in {doc}: {marker}")
        return False
    if occurrences != 1:
        fail(
            f"the lead-in marker appears {occurrences} times in {doc}, "
            f"expected exactly once: {marker}"
        )
        return False

    body, kind = extract(lines, marker)
    if kind == "nofence":
        fail(f"the lead-in marker in {doc} is not followed by a fenced block")
        return False
    if kind == "unclosed":
        fail(f"the fenced block after the lead-in marker in {doc} is never closed")
        return False

    values = {}
    doc_is_command = body.startswith(SH_BODY)
    try:
        if doc_is_command:
            # A `sh` fence: the quoted command line IS the value the member
            # path selects in the other copies (a JSON string there), so the
            # document's copy is taken as already selected below.
            values[doc] = body[len(SH_BODY):]
        else:
            values[doc] = json.loads(body)
    except json.JSONDecodeError as exc:
        fail(f"the fenced block in {doc} is not valid JSON: {exc}")
        return False
    undecodable = False
    for relative in (template, golden):
        text = read_text(os.path.join(root, relative), relative)
        if text is None:
            undecodable = True
            continue
        try:
            values[relative] = json.loads(text)
        except json.JSONDecodeError as exc:
            fail(f"{relative} is not valid JSON: {exc}")
            undecodable = True
    if undecodable:
        return False

    selected = {}
    absent = False
    for relative in (doc, template, golden):
        if relative == doc and doc_is_command:
            selected[relative] = values[relative]
            continue
        found, value, segment = select(values[relative], member)
        if not found:
            fail(f"the member {member} is absent from {relative}: no '{segment}' there")
            absent = True
            continue
        selected[relative] = value
    if absent:
        return False

    drifted = False
    for name_a, name_b, third in ((doc, template, golden), (template, golden, doc)):
        if selected[name_a] != selected[name_b]:
            report_drift(
                member, name_a, selected[name_a], name_b, selected[name_b], third
            )
            drifted = True
    if drifted:
        return False

    print(f"  ok  {doc} ({member}) == {template} == {golden}")
    return True


def main(argv):
    rows = parse_table()

    if len(argv) >= 2 and argv[1] == "--list":
        print(MEMBERS)
        return 0

    # "ROOT unset" and "ROOT passed as an empty string" are different
    # mistakes: the first is the documented default, the second is a caller
    # that computed a root and got nothing.
    if len(argv) >= 2:
        root = argv[1]
        if not root:
            fail(
                "ROOT was passed as an empty string; pass a directory, or "
                "pass no argument for the default '.'"
            )
            return 1
    else:
        root = "."
    if not os.path.isdir(root):
        fail(f"ROOT '{root}' is not a directory")
        return 1

    failed = 0
    for doc, marker, member, template, golden in rows:
        if not compare_row(root, doc, marker, member, template, golden):
            failed = 1

    if failed == 0:
        print(f"{NAME}: {len(rows)} guarded members identical across their three copies")
    else:
        fail("guarded members drifted across their three copies")
    print(NOT_COMPARED)
    return failed


if __name__ == "__main__":
    sys.exit(main(sys.argv))
