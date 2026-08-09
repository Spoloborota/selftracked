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
"""
import re
import sys
import unicodedata
from collections import Counter, defaultdict

PATH = sys.argv[1] if len(sys.argv) > 1 else "docs/v0-test-design.md"
CASE_ID = re.compile(r"^TC-[A-Z]+-\d+$")
CITES_OK = re.compile(
    r"(spec:§|SS-\d+|T-\d+|audit:|#\d+|pending #\d+|adr:0001|"
    r"convention|scope of this document|the reference §|"
    r"format authority|coverage-technique authority)"
)
BAD_SCRIPTS = ("CYRILLIC", "CJK", "ARABIC", "HEBREW", "GREEK", "HANGUL",
               "HIRAGANA", "KATAKANA")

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
