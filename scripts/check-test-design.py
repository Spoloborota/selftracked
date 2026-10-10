#!/usr/bin/env python3
"""Deterministic S4 DoD gate over docs/v0-test-design.md.

Checks, fail-closed:
  1. The document exists and is non-empty.
  2. English-only: no characters from non-Latin scripts (Cyrillic, CJK,
     Arabic, Hebrew, Greek letters) anywhere in the file.
  3. Citation contract: every case row (a table row whose first cell
     matches TC-<PREFIX>-<n>) has a non-empty `target` cell and a `cites`
     cell matching at least one allowed provenance pattern.
  4. Id integrity: no duplicate case ids; ids contiguous per prefix is NOT
     required (renumber-free edits allowed), duplicates are.
  5. Section existence: every `this reference §N` a target cell cites names
     a numbered heading of the entity-state reference read beside the
     design (docs/v0-entity-state-reference.md); a missing reference is a
     failure. The label after the number is informal and not checked
     (amendment design-targets-name-sections-that-exist, task #401).
Exit 0 with a per-section count table on success; exit 1 naming every
violating line otherwise.

With `--manifest PATH` it additionally runs the expected-fail assertion of
docs/v0-refactoring-testing-spec.md section 5 over that manifest:
  a. every manifest id exists in the design as a `pending` or `regression`
     row;
  b. no manifest id belongs to a task the tracker records as DONE, the task
     status being read from the tracked dump (`--dump`, default
     .selftracked/dump.sql) by text parse — no git, no sqlite3;
  c. section 13's counts are recomputed and COMPARED with the figures
     section 13 states, exactly as they are without the flag — the
     comparison runs on every invocation, flag or no flag.
Without `--manifest` the behaviour is unchanged.

Section 13's stated figures are compared with the computed ones on every
run: the stated revision against the document's own revision line, the
total case count, the prefix count, the three class counts, and the
per-prefix summary table in BOTH directions. Each of the six anchors the
comparison reads must be present exactly once inside section 13's own
text (its `## 13` heading to the next `## ` heading); zero occurrences
and more than one are each a violation naming the anchor, never a skip.

Usage: check-test-design.py [DESIGN] [--manifest PATH] [--dump PATH]
"""
import bisect
import os
import re
import sys
import unicodedata
from collections import Counter, defaultdict

DEFAULT_DESIGN = "docs/v0-test-design.md"
DEFAULT_DUMP = ".selftracked/dump.sql"
CASE_ID = re.compile(r"^TC-[A-Z]+-\d+$")
CITES_OK = re.compile(
    r"(spec:§|SS-\d+|T-\d+|audit:|#\d+|pending #\d+|adr:0001|"
    r"convention|scope of this document|the reference §|"
    r"format authority|coverage-technique authority)"
)
BAD_SCRIPTS = ("CYRILLIC", "CJK", "ARABIC", "HEBREW", "GREEK", "HANGUL",
               "HIRAGANA", "KATAKANA")
PENDING_TASK = re.compile(r"pending\s+#(\d+)")
FIRST_TASK = re.compile(r"#(\d+)")
TASKS_INSERT = re.compile(
    r"^INSERT INTO tasks \(([^)]*)\) VALUES \((.*)\);\s*$")
DONE_STATUSES = ("DONE",)

# Section 13's stated figures. Every pattern below runs against section 13's
# text with its newlines flattened to spaces, because the totals sentence is
# wrapped across two source lines and a line-anchored regex would match none
# of it — and, under the fail-closed rule, report a violation on a correct
# document.
SECTION13_HEAD = re.compile(r"^## 13\b")
DOC_REVISION = re.compile(r"^Revision (\d+),")
AS_OF = re.compile(r"As of revision\s+(\d+)")
TOTALS = re.compile(r"\*\*(\d+)\s+cases\*\*\s+across\s+(\d+)\s+section prefixes")
CLASS_LINE = re.compile(
    r"`contract`\s+(\d+),\s+`char`\s+(\d+),\s+`regression`\s+(\d+)")
TABLE_HEADER_TEXT = "| Prefix | Cases | Prefix | Cases |"
TABLE_HEADER = re.compile(re.escape(TABLE_HEADER_TEXT))
PENDING_CLAUSE_TEXT = "no `pending` row left"
PENDING_CLAUSE = re.compile(re.escape(PENDING_CLAUSE_TEXT))
PREFIX_CELL = re.compile(r"^TC-[A-Z]+$")


def check_section_13(path, lines, total, per_prefix, by_class):
    """Compare section 13's STATED figures with the computed ones.

    Returns a list of violation strings in the `errors` list's PATH:LINE form.
    Fail-closed: a missing heading, anchor or numeric field is a violation
    naming the field rather than a skip, and an anchor found more than once
    inside section 13 is a separate, named violation — a second, unedited
    copy beside an edited one would otherwise let the parse match the wrong
    occurrence and report a false green.
    """
    errs = []
    start = None
    for i, line in enumerate(lines):
        if SECTION13_HEAD.match(line):
            start = i
            break
    if start is None:
        return [f"{path}: section 13's heading (`## 13`) not found; the "
                f"stated counts cannot be compared, and a check that cannot "
                f"run must not report success"]
    end = len(lines)
    for j in range(start + 1, len(lines)):
        if lines[j].startswith("## "):
            end = j
            break
    body = lines[start:end]

    # Offsets map 1:1 onto the flattened text, so a match position becomes a
    # source line number by bisecting the per-line start offsets.
    offsets, off = [], 0
    for line in body:
        offsets.append(off)
        off += len(line) + 1
    flat = "\n".join(body).replace("\n", " ")

    def lineno(pos):
        return start + bisect.bisect_right(offsets, pos)

    def one(pattern, label):
        found = list(pattern.finditer(flat))
        if not found:
            errs.append(f"{path}: section 13's {label} not found; the check "
                        f"fails closed rather than skipping the field")
            return None
        if len(found) > 1:
            errs.append(f"{path}:{lineno(found[1].start())}: duplicate "
                        f"{label} in section 13 ({len(found)} occurrences); "
                        f"the parse must not choose between copies")
            return None
        return found[0]

    # 1. The stated revision against the document's own revision line.
    doc_rev = None
    for line in lines:
        m = DOC_REVISION.match(line)
        if m:
            doc_rev = m.group(1)
            break
    as_of = one(AS_OF, "`As of revision` line")
    if doc_rev is None:
        errs.append(f"{path}: the document's `Revision N, DATE.` line not "
                    f"found; section 13's stated revision cannot be compared")
    elif as_of is not None and as_of.group(1) != doc_rev:
        errs.append(f"{path}:{lineno(as_of.start())}: section 13 says as of "
                    f"revision {as_of.group(1)}, the document's revision line "
                    f"says {doc_rev}")

    # 2-3. The total case count and the prefix count.
    totals = one(TOTALS, "totals sentence (`**N cases** across N section prefixes`)")
    if totals is not None:
        stated_cases, stated_prefixes = int(totals.group(1)), int(totals.group(2))
        at = lineno(totals.start())
        if stated_cases != total:
            errs.append(f"{path}:{at}: section 13 says {stated_cases} cases, "
                        f"the rows say {total}")
        if stated_prefixes != len(per_prefix):
            errs.append(f"{path}:{at}: section 13 says {stated_prefixes} "
                        f"section prefixes, the rows say {len(per_prefix)}")

    # 4. The three class counts.
    classes = one(CLASS_LINE, "class line (`contract` N, `char` N, `regression` N)")
    if classes is not None:
        at = lineno(classes.start())
        for n, klass in enumerate(("contract", "char", "regression"), 1):
            stated = int(classes.group(n))
            if stated != by_class[klass]:
                errs.append(f"{path}:{at}: section 13 says {klass} {stated}, "
                            f"the rows say {by_class[klass]}")

    # 5. The per-prefix summary table, in both directions.
    header = one(TABLE_HEADER, "per-prefix table header")
    errs.extend(check_prefix_table(path, body, start, per_prefix, header))

    # 6. The `pending` clause, one direction only: red when the literal
    # claims emptiness and `pending` rows exist. The reverse is deliberately
    # not asserted — it would pin an English phrasing rather than a number.
    pending = one(PENDING_CLAUSE, "`pending`-clause sentence")
    if pending is not None and by_class["pending"]:
        errs.append(f"{path}:{lineno(pending.start())}: section 13 says "
                    f"{PENDING_CLAUSE_TEXT}, the rows say "
                    f"{by_class['pending']} pending")
    return errs


def check_prefix_table(path, body, start, per_prefix, header):
    """Compare section 13's summary table with `per_prefix`, both directions.

    A wrong count, a prefix the table omits and a prefix the table names that
    no case row carries are three distinct violations: a one-directional
    comparison goes green on a deleted row, which is the drift most likely to
    survive a hand edit.
    """
    errs = []
    # The table rows as a block: maximal runs of consecutive table lines
    # inside section 13. Exactly one such run must exist.
    runs, run = [], None
    for k, line in enumerate(body):
        if line.lstrip().startswith("|"):
            if run is None:
                run = [k, k]
            else:
                run[1] = k
        else:
            if run is not None:
                runs.append(run)
            run = None
    if run is not None:
        runs.append(run)
    if not runs:
        return errs + [f"{path}: section 13's per-prefix rows block not "
                       f"found; the check fails closed rather than skipping "
                       f"the table"]
    if len(runs) > 1:
        return errs + [f"{path}:{start + runs[1][0] + 1}: duplicate "
                       f"per-prefix rows block in section 13 "
                       f"({len(runs)} occurrences); the parse must not "
                       f"choose between copies"]
    if header is None:
        return errs
    first, last = runs[0]
    stated, seen_at = {}, {}
    for k in range(first, last + 1):
        line = body[k].strip()
        at = start + k + 1
        if line == TABLE_HEADER_TEXT or set(line) <= set("|- :"):
            continue
        cells = [c.strip() for c in line.strip("|").split("|")]
        if len(cells) != 4:
            errs.append(f"{path}:{at}: section 13's table row has "
                        f"{len(cells)} cells, expected 4 (two prefix/count "
                        f"pairs)")
            continue
        for prefix, count in ((cells[0], cells[1]), (cells[2], cells[3])):
            if not prefix and not count:
                continue
            if not PREFIX_CELL.match(prefix):
                errs.append(f"{path}:{at}: section 13's table names "
                            f"{prefix!r}, which is not a TC-<SECTION> prefix")
                continue
            if not count.isdigit():
                errs.append(f"{path}:{at}: section 13's table gives {prefix} "
                            f"a non-numeric count {count!r}")
                continue
            if prefix in stated:
                errs.append(f"{path}:{at}: section 13's table names {prefix} "
                            f"twice (also at {path}:{seen_at[prefix]})")
                continue
            stated[prefix] = int(count)
            seen_at[prefix] = at
    for prefix in sorted(stated):
        if prefix not in per_prefix:
            errs.append(f"{path}:{seen_at[prefix]}: section 13's table names "
                        f"{prefix}, which no case row carries")
        elif stated[prefix] != per_prefix[prefix]:
            errs.append(f"{path}:{seen_at[prefix]}: section 13's table says "
                        f"{prefix} {stated[prefix]}, the rows say "
                        f"{per_prefix[prefix]}")
    header_at = start + first + 1
    for prefix in sorted(per_prefix):
        if prefix not in stated:
            errs.append(f"{path}:{header_at}: section 13's table omits "
                        f"{prefix}, which the rows carry "
                        f"({per_prefix[prefix]})")
    return errs


def parse_args(argv):
    """Hand-rolled so the no-flag invocation stays byte-identical."""
    design, manifest, dump = None, None, DEFAULT_DUMP
    i = 0
    while i < len(argv):
        arg = argv[i]
        if arg in ("--manifest", "--dump"):
            i += 1
            if i >= len(argv):
                print(f"FAIL: {arg} needs a path")
                sys.exit(2)
            if arg == "--manifest":
                manifest = argv[i]
            else:
                dump = argv[i]
        elif arg.startswith("--manifest="):
            manifest = arg.split("=", 1)[1]
        elif arg.startswith("--dump="):
            dump = arg.split("=", 1)[1]
        elif arg.startswith("--"):
            print(f"FAIL: unknown option {arg}")
            sys.exit(2)
        elif design is None:
            design = arg
        else:
            print(f"FAIL: unexpected argument {arg}")
            sys.exit(2)
        i += 1
    return design or DEFAULT_DESIGN, manifest, dump


def split_sql_values(text):
    """Split one SQL VALUES tuple body on its top-level commas.

    Single-quoted strings are returned unquoted with '' un-escaped; every
    other token is returned verbatim (NULL, integers). Deterministic text
    parsing, which is the point: the gate must not need a database.
    """
    out, buf, in_str, i = [], [], False, 0
    while i < len(text):
        ch = text[i]
        if in_str:
            if ch == "'":
                if i + 1 < len(text) and text[i + 1] == "'":
                    buf.append("'")
                    i += 2
                    continue
                in_str = False
                i += 1
                continue
            buf.append(ch)
            i += 1
            continue
        if ch == "'":
            in_str = True
            i += 1
            continue
        if ch == ",":
            out.append("".join(buf).strip())
            buf = []
            i += 1
            continue
        buf.append(ch)
        i += 1
    out.append("".join(buf).strip())
    return out


def task_statuses(path):
    """Return {task id: status} from the tracked dump's tasks INSERT rows."""
    try:
        with open(path, encoding="utf-8") as fh:
            lines = fh.read().splitlines()
    except FileNotFoundError:
        return None, f"{path} does not exist (task statuses unreadable)"
    statuses = {}
    for line in lines:
        m = TASKS_INSERT.match(line)
        if not m:
            continue
        cols = [c.strip() for c in m.group(1).split(",")]
        vals = split_sql_values(m.group(2))
        if len(cols) != len(vals):
            return None, (f"FAIL: {path}: tasks row with {len(vals)} values "
                          f"for {len(cols)} columns")
        row = dict(zip(cols, vals))
        if "id" not in row or "status" not in row:
            return None, f"FAIL: {path}: tasks INSERT names no id/status column"
        statuses[int(row["id"])] = row["status"]
    if not statuses:
        return None, f"FAIL: {path}: no tasks rows found"
    return statuses, None


def case_task(cid, klass, target, cites):
    """The task a pending/regression case belongs to, or None.

    A `pending` row cites its task as `pending #N`; a `regression` row names
    its task as the first `#N` of the target cell (the defect it guards).
    """
    if klass == "pending":
        m = PENDING_TASK.search(cites) or PENDING_TASK.search(target)
        return int(m.group(1)) if m else None
    if klass == "regression":
        m = FIRST_TASK.search(target) or FIRST_TASK.search(cites)
        return int(m.group(1)) if m else None
    return None


def read_manifest(path):
    """Return (ids in file order, errors). Blanks and `#` lines are ignored."""
    try:
        with open(path, encoding="utf-8") as fh:
            lines = fh.read().splitlines()
    except FileNotFoundError:
        return None, [f"{path} does not exist"]
    ids, errs, seen = [], [], set()
    for n, line in enumerate(lines, 1):
        text = line.strip()
        if not text or text.startswith("#"):
            continue
        if not CASE_ID.match(text):
            errs.append(f"{path}:{n}: {text!r} is not a TC-<SECTION>-<n> case id")
            continue
        if text in seen:
            errs.append(f"{path}:{n}: duplicate manifest id {text}")
            continue
        seen.add(text)
        ids.append(text)
    return ids, errs


PATH, MANIFEST, DUMP = parse_args(sys.argv[1:])

try:
    with open(PATH, encoding="utf-8") as f:
        lines = f.read().splitlines()
except FileNotFoundError:
    print(f"FAIL: {PATH} does not exist")
    sys.exit(1)
if not lines:
    print(f"FAIL: {PATH} is empty")
    sys.exit(1)

errors = []
ids = Counter()
per_prefix = defaultdict(int)
by_class = Counter()
case_meta = {}

for i, line in enumerate(lines, 1):
    for ch in line:
        if ord(ch) > 127:
            name = unicodedata.name(ch, "")
            if any(s in name for s in BAD_SCRIPTS):
                errors.append(f"{PATH}:{i}: non-English character {ch!r} ({name})")
                break
    if not line.lstrip().startswith("|"):
        continue
    cells = [c.strip().replace("\x00", r"\|")
             for c in line.strip().replace(r"\|", "\x00").strip("|").split("|")]
    if not cells or not CASE_ID.match(cells[0]):
        continue
    cid = cells[0]
    ids[cid] += 1
    per_prefix[cid.rsplit("-", 1)[0]] += 1
    if len(cells) != 6:
        errors.append(f"{PATH}:{i}: {cid}: {len(cells)} cells, expected 6")
        continue
    _, target, klass, vehicle, case, cites = cells
    by_class[klass] += 1
    case_meta[cid] = (klass, target, cites, i)
    if not target:
        errors.append(f"{PATH}:{i}: {cid}: empty target cell")
    if klass not in ("contract", "pending", "char", "regression"):
        errors.append(f"{PATH}:{i}: {cid}: unknown class {klass!r}")
    if vehicle not in ("unit", "cli", "prop", "fuzz"):
        errors.append(f"{PATH}:{i}: {cid}: unknown vehicle {vehicle!r}")
    if not CITES_OK.search(cites) and not CITES_OK.search(target):
        errors.append(f"{PATH}:{i}: {cid}: cites cell matches no allowed provenance pattern: {cites!r}")

REF_PATH = os.path.join(os.path.dirname(PATH), "v0-entity-state-reference.md")
try:
    with open(REF_PATH, encoding="utf-8") as f:
        ref_sections = set(re.findall(r"^#{2,4} (\d+(?:\.\d+)*)\.? ", f.read(), re.M))
except FileNotFoundError:
    errors.append(f"{REF_PATH} does not exist; the section-existence check cannot run")
    ref_sections = None
if ref_sections is not None:
    for cid, (_, target, _, row) in case_meta.items():
        for sec in re.findall(r"this reference §(\d+(?:\.\d+)*)", target):
            if sec not in ref_sections:
                errors.append(f"{PATH}:{row}: {cid}: target cites this reference §{sec}, "
                              f"which the reference does not have")

for cid, n in sorted(ids.items()):
    if n > 1:
        errors.append(f"{PATH}: duplicate case id {cid} ({n} occurrences)")

manifest_ids = []
if MANIFEST is not None:
    manifest_ids, manifest_errs = read_manifest(MANIFEST)
    errors.extend(manifest_errs)
    if manifest_ids is None:
        manifest_ids = []
    statuses, dump_err = task_statuses(DUMP)
    if dump_err:
        errors.append(dump_err)
        statuses = {}
    for cid in manifest_ids:
        meta = case_meta.get(cid)
        if meta is None:
            errors.append(f"{MANIFEST}: {cid} matches no case row in {PATH}")
            continue
        klass, target, cites, row = meta
        if klass not in ("pending", "regression"):
            errors.append(
                f"{MANIFEST}: {cid} is class {klass!r} at {PATH}:{row}; "
                f"only pending and regression rows may be listed")
            continue
        task = case_task(cid, klass, target, cites)
        if task is None:
            errors.append(f"{MANIFEST}: {cid} at {PATH}:{row} names no task id")
            continue
        status = statuses.get(task)
        if status is None:
            errors.append(
                f"{MANIFEST}: {cid} cites task #{task}, absent from {DUMP}")
            continue
        if status in DONE_STATUSES:
            errors.append(
                f"{MANIFEST}: {cid} outlives its task #{task}, which is "
                f"{status}: delete the id, the landing flips by deletion")

total = sum(ids.values())
errors.extend(check_section_13(PATH, lines, total, per_prefix, by_class))

if errors:
    print(f"FAIL: {len(errors)} violation(s)")
    for e in errors:
        print("  " + e)
    sys.exit(1)

print(f"OK: {total} cases, {len(per_prefix)} prefixes")
for p in sorted(per_prefix):
    print(f"  {p}: {per_prefix[p]}")
print("by class: " + ", ".join(f"{k}={v}" for k, v in sorted(by_class.items())))
if MANIFEST is not None:
    expected = by_class["pending"] + by_class["regression"]
    print(f"manifest OK: {len(manifest_ids)} id(s) in {MANIFEST}, all backed by a "
          f"pending/regression row and no DONE task "
          f"({expected - len(manifest_ids)} already flipped)")
