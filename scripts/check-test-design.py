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
Exit 0 with a per-section count table on success; exit 1 naming every
violating line otherwise.

With `--manifest PATH` it additionally runs the expected-fail assertion of
docs/v0-refactoring-testing-spec.md section 5 over that manifest:
  a. every manifest id exists in the design as a `pending` or `regression`
     row;
  b. no manifest id belongs to a task the tracker records as DONE, the task
     status being read from the tracked dump (`--dump`, default
     .selftracked/dump.sql) by text parse — no git, no sqlite3;
  c. section 13's counts are recomputed, exactly as they are without the
     flag.
Without `--manifest` the behaviour is unchanged.

Usage: check-test-design.py [DESIGN] [--manifest PATH] [--dump PATH]
"""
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

if errors:
    print(f"FAIL: {len(errors)} violation(s)")
    for e in errors:
        print("  " + e)
    sys.exit(1)

total = sum(ids.values())
print(f"OK: {total} cases, {len(per_prefix)} prefixes")
for p in sorted(per_prefix):
    print(f"  {p}: {per_prefix[p]}")
print("by class: " + ", ".join(f"{k}={v}" for k, v in sorted(by_class.items())))
if MANIFEST is not None:
    expected = by_class["pending"] + by_class["regression"]
    print(f"manifest OK: {len(manifest_ids)} id(s) in {MANIFEST}, all backed by a "
          f"pending/regression row and no DONE task "
          f"({expected - len(manifest_ids)} already flipped)")
