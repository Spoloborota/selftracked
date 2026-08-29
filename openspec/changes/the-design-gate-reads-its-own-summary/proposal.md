# Change: the design gate reads its own summary

Target: `docs/v0-spec.md` §16, the gate battery, which gains **one** entry
— `check-test-design`, the only target in the `gates` prerequisite list
that the battery names without ever saying what it checks. Revision bump:
the next free number at application time (3.97 is current at drafting,
`docs/v0-spec.md:13`; the history's last line reads "(rev 3.97) → this
revision." at `docs/v0-spec.md:731`).

Code and files at application time:

- `scripts/check-test-design.py` (286 lines at drafting) — after the
  counts it already computes, it parses §13's **stated** figures and
  fails on every disagreement.
- `scripts/check-test-design-fixture.sh` — **new**, the red fixture,
  modelled on `scripts/check-doc-links-fixture.sh` (108 lines at
  drafting).
- `Makefile` — the existing `check-test-design` target
  (`Makefile:140-142`) becomes the fixture-then-check shape
  `check-copies` (`Makefile:121-124`) and `check-doc-links`
  (`Makefile:130-133`) already have. The `gates` prerequisite list
  (`Makefile:155`) is **unchanged**: `check-test-design` is already in it.

Rider at application time: `docs/v0-test-design.md` (rev 41 at drafting,
`docs/v0-test-design.md:3`), one `TC-OBS` row for the gate's own
behaviour and the revision paragraph the document's convention requires.
`docs/v0-entity-state-reference.md` is **untouched** — see §"What this
change does NOT do" and fork 2.

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql`.** No new verb, no new flag, no change to any
verb's arity, and no `--json` document changes. **No `verify` rule moves
partition and no rule's predicate, message or severity changes**;
`internal/`, `test/` and `cmd/` are untouched — every file this amendment
edits is a build file, a script or a document. `.github/workflows/ci.yml`
is untouched: the gates job already runs `make gates`
(`.github/workflows/ci.yml:56-57`), so the strengthened target reaches CI
by being the target.

Status: **proposed**, owner-directed 2026-08-29 (residue batch, task
#202's triage route) — task **#202**, OPEN at drafting, whose only note
is a triage line and **not** an owner ruling: "Triaged on creation:
gate-honesty defect observed during an application; small script change."
(`selftracked show '#202' --json`, quoted in the evidence anchor). The
2026-08-29 direction authorizes drafting this proposal along #202's
triage route; it is not itself the fork-1 ratification below — that
remains the owner's to give when this proposal is reviewed. Review
tier FULL (plan §5, D-EP7 — mandatory for anything touching the spec).
**Not yet applied**; the application addendum at the end is reserved and
is filled at landing. That no owner ruling exists yet is fork 1.

Every line citation in this document is a **drafting-time** one. Drafting
began against commit `46d505c`, which carried an uncommitted rider in the
working tree — `docs/v0-test-design.md` (+80 lines) and
`docs/v0-entity-state-reference.md` (+52 lines), both additions only, no
deletions — and that rider landed **mid-drafting** as commit `90c1285`
("the missing 'Revision N' paragraphs … (#207)"), with `7bb68d6` its
bookkeeping commit. Every citation below was taken against the working
tree that rider produced and re-checked against `7bb68d6` after it landed,
so the working-tree and committed line numbers now agree; §13 moved 80
lines in the process (`As of revision` at
`docs/v0-test-design.md:3512` in `46d505c`, at `:3592` from `90c1285` on).
The landing this proposal describes will move some of them again, and the
landed locations belong in the application addendum.

## Why

### The section that says "never recount by hand" is the one nothing checks

§13 opens with the rule (`docs/v0-test-design.md:3587-3590`, quoted
verbatim):

> Counts are computed by `scripts/check-test-design.py` (the S4 gate: the
> document exists, is English-only, every case row is six-cell with a
> non-empty target and an allowed provenance pattern, and no case id
> repeats). Never recount by hand; re-run the script.

The script does compute them. It prints them
(`scripts/check-test-design.py:277-281`) and then stops. A human copies
the printed figures into the prose sentence and the summary table by
hand, and **nothing compares the two**. The script's own docstring says
it best by saying it wrongly: with `--manifest` it claims "section 13's
counts are recomputed, exactly as they are without the flag"
(`scripts/check-test-design.py:23-24`) — true of the *computation* and
silent about the *comparison*, which does not exist.

The reason is mechanical, not incidental. The per-line loop skips
anything that is not a case row: a line not starting with `|` is skipped
(`scripts/check-test-design.py:208`), and a table line whose first cell
does not match `CASE_ID` (`:36`, `^TC-[A-Z]+-\d+$`) is skipped too
(`:212-213`). §13's prose sentence is not a table line at all; §13's own
summary table has `Prefix` in cell 0. Both fall through the same two
`continue`s, so the figures a reader trusts are the only figures in the
document the gate never looks at.

### The defect is not hypothetical — it is reproduced, and it already happened

Reproduced at drafting. A copy of the tracked document in a scratch
directory, with **only** the §13 prose sentence edited from `1707` to
`1689` cases and `contract` `1493` to `1478` — the exact stale pair task
#202's title names — and every case row and the summary table left
untouched:

    $ python3 scripts/check-test-design.py "$scratch/copy.md"
    OK: 1707 cases, 28 prefixes
      ...
    [exit 0]

The gate recomputes 1707 correctly and reports success three lines below
a sentence claiming 1689. That is #202's title as a command: "stale '1689
cases / contract 1478' text passed the gate".

The numbers in that title are not invented for the reproduction. They are
the figures this document actually carried after the
`ci-runs-the-gate-not-a-copy-of-it` landing —
`openspec/changes/ci-runs-the-gate-not-a-copy-of-it/proposal.md:836-838`
records "**1688 cases**, `contract` 1478" as that landing's recomputed
values — and the drift was found by eye during a later application, not
by the gate whose whole subject is those counts.

### A gate that reports its own numbers and never checks the published ones is half a gate

§16's standing rule appears twice in the battery's existing entries: "a
check nobody is obliged to run is not a gate"
(`docs/v0-spec.md:3125-3126`) and "a gate which cannot fail is
decoration" (`:3140-3141`). `check-test-design` is obliged to run — it is
in `gates` (`Makefile:155`) and CI invokes the target
(`.github/workflows/ci.yml:56-57`). It simply does not fail on the class
of defect its own section exists to prevent. The remedy is the smallest
one that removes the class: the script already holds both sides of the
comparison in memory; it must make it.

### `check-test-design` is the one battery member §16 never describes

`grep -n "check-test-design" docs/v0-spec.md` returns exactly two hits,
and neither is a battery entry: `docs/v0-spec.md:562`, inside the
revision-history entry for `ci-runs-the-gate-not-a-copy-of-it`, and
`docs/v0-spec.md:3180`, inside that amendment's §16 bullet — both naming
it only as one of three targets that used to be missing from the CI job.
The installed-copy drift step (`docs/v0-spec.md:3122-3149`), the
tracked-tracker `verify` step (`:3150-3171`), the gate-target entry
(`:3172-3200`) and the doc-links step (`:3201-3228`) each carry a bullet
stating what they check and, where a fixture applies, that a red fixture
proves they fail. `check-test-design` carries none. Strengthening it
without stating the strengthening in §16 would leave the repository's own
authoritative description of its gates silent about the one gate that
guards the test design.

## What changes

### 1. `scripts/check-test-design.py` — the stated figures are compared

After the case-row scan and before the `errors` verdict
(`scripts/check-test-design.py:271-275`), the script extracts §13's
stated figures from the same file it just counted and appends one entry
to the existing `errors` list per disagreement. No new exit code, no new
output stream, no new flag: a mismatch surfaces through the existing
`FAIL: N violation(s)` path at `:272-275`, exit 1, exactly as a citation
or class violation does today. On success the printed block
(`:277-286`) is unchanged, so no caller and no transcript in any prior
addendum becomes wrong.

**The fields compared, and nothing else.** Each is at a fixed spot in
§13 today, and each is verified unique in the document at drafting:

1. **The stated revision** against the document's own revision line.
   §13 says `As of revision 41:` (`docs/v0-test-design.md:3592`) and the
   document's head says `Revision 41, 2026-08-29.` (`:3`). One
   occurrence of `As of revision` in the file (`grep -c` → 1). The
   failure class is a landing that bumped the revision line and left
   §13's "as of" behind, which is how a reader is told stale figures are
   current.
2. **The total case count**: `**1707 cases**` versus `sum(ids.values())`.
3. **The prefix count**: `across 28 section prefixes` versus
   `len(per_prefix)`.
4. **The three class counts**: `` `contract` 1493, `char` 178,
   `regression` 36 `` versus `by_class["contract"]`, `by_class["char"]`,
   `by_class["regression"]`.
5. **The per-prefix summary table** (`docs/v0-test-design.md:3595-3610`):
   the header `| Prefix | Cases | Prefix | Cases |` (one occurrence in
   the file) followed by 14 data rows, each carrying two prefix/count
   pairs, 28 prefixes in all. The stated mapping is compared with
   `per_prefix` **in both directions**: a wrong count, a prefix the table
   omits, and a prefix the table names that no case row carries are three
   distinct violations. A one-directional comparison would go green on a
   deleted row, which is the drift most likely to survive a hand edit.
6. **The `pending` clause**, one direction only: the sentence ends "and
   no `pending` row left" (one occurrence in the file). If
   `by_class["pending"]` is **not** zero while that literal is present,
   that is a violation. The reverse — requiring the literal whenever
   `pending` is empty — is **not** asserted, because it would pin an
   English phrasing rather than a number; see unpinned choice 3.

**Fail-closed on absence, which is the property that keeps the check
alive.** If §13's heading is not found, if the totals sentence does not
match, if the summary table's header is not found, or if any one of the
numeric fields is missing from an otherwise-matching sentence, the script
reports a violation naming the field rather than skipping it. A check
that silently disables itself when the text is reworded is a check that a
single edit turns back into today's behaviour, and the reword is exactly
the moment the figures go stale.

**Fail-closed covers multiplicity, not only absence.** Each of the six
anchors — the "As of revision" line, the totals sentence, the class line,
the table header, the per-prefix rows as a block, and the "no `pending`
row left" sentence — must be found **exactly once** within §13's own
text, scanned from its `## 13` heading to the next `## ` heading and
nowhere else in the document. Zero occurrences is the absence case above;
more than one is a **separate, named violation** ("duplicate `<anchor>`
in section 13"), because a second, unedited copy of an anchor sitting
beside an edited one would let the parser silently match the wrong
occurrence and report a false green. The scope restriction — section 13's
text only, not the whole file — is deliberate: an anchor's phrase
appearing earlier in the document (for instance inside this "Why" kind of
narrative prose in a future revision) must not count toward either the
absence or the multiplicity check.

**The message shape.** One line per disagreement, in the `errors` list's
existing `PATH:LINE: …` form, naming the stated value and the computed
one so the fix is the message:

    docs/v0-test-design.md:3592: section 13 says 1689 cases, the rows say 1707
    docs/v0-test-design.md:3593: section 13 says contract 1478, the rows say 1493
    docs/v0-test-design.md:3601: section 13's table says TC-TASK 200, the rows say 201

**One parsing detail the applier must not miss:** the totals sentence is
**wrapped across two source lines** (`docs/v0-test-design.md:3592-3593`),
so the extraction runs against the joined text of §13, not against a
single line. A line-anchored regex would match nothing and — under the
fail-closed rule above — report a false violation on the correct
document.

**The docstring is corrected in the same edit.** Item (c)
(`scripts/check-test-design.py:23-24`) currently reads "section 13's
counts are recomputed, exactly as they are without the flag"; it becomes
a statement that the counts are recomputed **and compared with what §13
states**, on every invocation, flag or no flag.

### 2. `scripts/check-test-design-fixture.sh` (new)

Modelled on `scripts/check-doc-links-fixture.sh`: `set -eu`
(`scripts/check-doc-links-fixture.sh:29`) and `mktemp -d` with a
`trap 'rm -rf "$work"' EXIT INT TERM` cleanup
(`scripts/check-doc-links-fixture.sh:42-43`), both stated verbatim rather
than paraphrased so the applier copies the exact shell contract rather
than reconstructing it, it runs the **real** gate rather than
re-implementing it, it writes no tracked file, and it exits 0 when the
gate behaves as specified and 1 naming the failing assertion.

It needs no new argument on the gate: `parse_args`
(`scripts/check-test-design.py:51-79`) already takes the design path as
the first non-flag positional, defaulting to
`docs/v0-test-design.md` only when omitted — which is what the
reproduction above used. It runs the gate **without** `--manifest`, so it
needs neither `test/expected-fail.txt` nor the tracked dump.

Five assertions, in order:

1. **Identity.** An unmodified copy of the tracked design document exits
   0 and prints a line matching the **pattern**
   `OK: [0-9]+ cases, [0-9]+ prefixes` — never a literal number. A literal
   number is the next stale figure: the document's own case count changes
   with every landing that adds a row (this amendment's own application
   moves it 1707 → 1708), so an identity assertion pinned to today's count
   would itself need editing on a schedule unrelated to the fixture's
   purpose, which is proving the gate is internally consistent, not
   pinning a count the gate already computes and prints.
2. **A stale total is red.** The copy's §13 prose total is edited to a
   wrong number → non-zero, **and** the line naming the field is matched
   as a whole line, not merely the exit code. Matching the line is the
   lesson `scripts/check-doc-links-fixture.sh:78` records for its own
   gate: an exit code alone does not prove the gate found *this* defect.
   The copy is then restored and re-asserted green, as the doc-links
   fixture does at `:82-87`.
3. **A stale per-prefix row is red**, and names the prefix. This is the
   assertion that earns the table half of the comparison: it is green
   against a check that reads only the prose sentence, so it
   discriminates rather than restating assertion 2.
4. **A stale "As of revision" is red**, and names the revision
   disagreement. Likewise discriminating: the row counts are untouched in
   this case, so every other field agrees and only the revision does not.
5. **A duplicated anchor is red.** The copy's totals sentence is planted
   twice inside §13 — the second copy appended right after the first, so
   the anchor is present exactly twice within section 13's text — and the
   gate reports the multiplicity violation rather than silently matching
   the first occurrence and going green. This is the assertion that earns
   the multiplicity half of fail-closed: assertions 2–4 each prove a wrong
   value is caught, and this one proves a second, correct-looking copy of
   an anchor is caught too.

**How each plant is produced.** Every plant (assertions 2–5) is a stream
edit into a **new** file — `sed 's/<old>/<new>/' copy.md > planted.md` or
an equivalent `awk` — never `sed -i`, whose in-place flag differs between
BSD and GNU `sed` (`-i ''` versus `-i`) and would make the fixture behave
differently depending on the host. The untouched `copy.md` from assertion 1
stays on disk as the identity control that every planted variant is diffed
against in spirit, even though each assertion re-derives its own planted
file from a fresh `sed`/`awk` pass over the unmodified copy rather than
patching a previously planted one.

The fixture **reads** one tracked file — it copies
`docs/v0-test-design.md` into its scratch directory — and writes none.
That is a deliberate, stated narrowing of the doc-links fixture's
stronger property ("no tracked file is read, written or diffed",
`docs/v0-spec.md:3227-3228`): the hazard that property guards against is
a fixture killed between planting a defect and repairing it, stranding a
mutilated tracked file. Planting the defect in a copy under `mktemp -d`
removes that hazard entirely, and the tracked file is opened read-only.
The synthetic-document alternative is unpinned choice 2.

### 3. `Makefile`

`check-test-design` becomes the fixture-then-check shape the two other
fixture-bearing gates already have, and keeps its existing prerequisite
position in `gates`.

The existing four-line comment block above the target
(`Makefile:135-138`) is **replaced**, not kept verbatim: it currently
states only the arithmetic between the design gate and the manifest
("The design gate and the expected-fail manifest are one arithmetic: …
drifting apart — an id with no design row, or one outliving a DONE task,
fails here rather than at the landing that trips over it."). The
replacement is one coherent comment block that keeps that arithmetic
sentence and adds, in the shape `check-doc-links`' own comment uses
(`Makefile:126-129`: "The fixture first, then the check, for the reason
above: a check nobody is obliged to run is not a gate, and this one was
exactly that until it joined the target."), the fixture-then-check
rationale for this target too:

    # The design gate and the expected-fail manifest are one arithmetic: the same
    # parse that recomputes §13's counts is the one that says which case ids a
    # manifest entry may name. Running it with --manifest keeps the two files from
    # drifting apart — an id with no design row, or one outliving a DONE task,
    # fails here rather than at the landing that trips over it.
    # The fixture first, then the check, for the reason above: a check nobody is
    # obliged to run is not a gate, and this one was exactly that until it joined
    # the target. The fixture copies the tracked design document read-only —
    # no tracked file is written or diffed.
    .PHONY: check-test-design
    check-test-design: ## Recompute the test design's counts, compare them with section 13, and assert the expected-fail manifest
    	./scripts/check-test-design-fixture.sh
    	python3 scripts/check-test-design.py --manifest test/expected-fail.txt

The `gates` line (`Makefile:155`) is **not edited**: `check-test-design`
is already a prerequisite, between `check-doc-links` and `test-e2e`.

### 4. §16 — the battery gains the design-counts step

A new bullet after the doc-links step (`docs/v0-spec.md:3201-3228`, which
ends "diffed by the fixture." at `:3228`) and before the
implementation-phase re-verification bullet (`:3229`), in that battery's
house shape. Proposed wording:

> - **Design-counts step** (amendment
>   `the-design-gate-reads-its-own-summary`): `make gates` fails when the
>   test design's traceability section states a figure the document's own
>   case rows do not carry. It runs inside `gates`, not as a separate
>   ritual — this section's standing rule that a check nobody is obliged
>   to run is not a gate. Three properties are normative. (1) The
>   **computed side and the stated side are compared, not merely both
>   produced.** The gate has always recomputed the counts from the case
>   rows and printed them; a human then copied them into the section's
>   prose, and the copy was checked by nothing, so a stale total sat
>   three lines above the table that refuted it and the gate reported
>   success. Compared now: the stated revision against the document's own
>   revision line, the total case count, the prefix count, the per-class
>   counts, and the per-prefix summary table **in both directions** — a
>   prefix the table omits and a prefix the table invents are each a
>   failure, since a one-directional comparison goes green on a deleted
>   row. (2) The check **fails closed on absence and on multiplicity, and
>   states its ceiling.** Each of the six anchors this step reads — the
>   "As of revision" line, the totals sentence, the class line, the table
>   header, the per-prefix rows as a block, and the `pending`-clause
>   sentence — must be **present exactly once**, parsed from section 13's
>   text only (its `## 13` heading to the next `## ` heading, not the rest
>   of the document). A section whose heading, sentence, table header or
>   any one numeric field cannot be found is a failure naming the field,
>   never a skip; an anchor found twice inside section 13 is a separate,
>   named failure, not a silent match on the first occurrence. A check
>   that switches itself off when the text is reworded, or that trusts
>   whichever copy it finds first, restores the defect at the moment the
>   reword makes it likely. What is deliberately
>   **not** compared is the section's narrative — which tasks' rows
>   flipped out of `pending`, and which amendments each `regression` row
>   traces to — because neither carries a machine-readable figure to diff
>   against, and inventing one by parsing prose would buy a fragile check
>   with a wording freeze. Those paragraphs stay human-maintained and a
>   review, not this gate, is what judges them. (3) A **red fixture
>   proves it fails**: on a scratch copy of the document under its own
>   temporary directory, an unmodified copy exits 0, and a planted stale
>   total, a planted stale per-prefix row, a planted stale "as of"
>   revision and a planted **duplicate** anchor each exit non-zero
>   **naming the disagreeing or duplicated field** — four plants rather
>   than one, because a check reading only the prose sentence passes the
>   first three and a check that ignores multiplicity passes the fourth.
>   The fixture writes no tracked file; it copies the tracked document
>   read-only and plants every defect in the copy, so no run can strand a
>   mutilated document in the work tree.

### 5. The revision-history entry

`docs/v0-spec.md:731` currently ends the history with "(rev 3.97) → this
revision."; the new entry is inserted in that place and the closing line
moves to the next free number. Proposed shape, matching the entry above
it (`docs/v0-spec.md:711-731`):

> (rev 3.97) → the design gate reads its own summary: the S4 gate
> recomputed the test design's counts from its case rows, printed them,
> and never compared them with the figures §13 states — so a total, a
> class count or a per-prefix row copied in by hand could go stale and
> `make gates` still reported success, which is how a sentence claiming
> 1689 cases survived above a table holding 1707. The gate now compares
> the stated revision, the total, the prefix count, the three class
> counts and the per-prefix table in both directions, fails closed when
> a field cannot be found, and states what it deliberately does not
> compare — the `pending`-flip and `regression`-provenance narratives,
> which carry no machine-readable figure. §16 states it as a battery
> entry, the target runs a red fixture before the check the way
> `check-copies` and `check-doc-links` do, and the fixture plants three
> distinct stale fields because one plant proves only one half of the
> comparison. No `verify` rule moves, no schema change, no new verb, no
> new flag, no `--json` document changes, and CI is unchanged — the
> gates job already invokes the target
> (`the-design-gate-reads-its-own-summary`, §16; task **#202**)
> (rev 3.98) → this revision.

### 6. `docs/v0-test-design.md` — one row, and the revision paragraph

**One `TC-OBS` row**, `TC-OBS-127` — the next free id, the highest
`TC-OBS` in the document being 126 at drafting
(`docs/v0-test-design.md:3157`) — placed beside the doc-links gate's own
rows `TC-OBS-120`–`TC-OBS-122` (`:3111-3113`) in §8.3, the family
`TC-OBS-54`–`TC-OBS-57` established for the installed-copy step
(`:3107-3110`). One row, not three: the three plants are three assertions
of one property (the gate detects a stated/computed disagreement and
names the field), where the doc-links step's three rows carried three
different properties. Proposed row:

    | TC-OBS-127 | this reference §9 / `make gates` — the design-counts step | contract | cli | the stated side is compared with the computed side, and the red fixture proves it: an unmodified copy exits 0, while a planted stale total, a planted stale per-prefix row and a planted stale "as of" revision each exit non-zero **naming the field** — three plants, since a check reading only the prose sentence passes the first and fails the other two. Absence fails closed: a missing heading, sentence, table header or numeric field is a violation naming the field, never a skip. The narrative paragraphs are **not** compared, by the step's own stated ceiling | spec:§16 |

**The revision paragraph.** The document's unbroken convention is a
"Revision N records …" paragraph per landing, currently ending at
`docs/v0-test-design.md:540-547` with revision 41; commit `90c1285`
backfilled revisions 34–40 into that same block during this drafting
(task #207), which is what makes the convention unbroken rather than
merely usual. Revision 41 → 42, and the paragraph is
**required**, not optional. Proposed shape:

> Revision 42 records the amendment `the-design-gate-reads-its-own-summary`
> (spec rev 3.98), applied spec and script together. **One row is ADDED
> and none is rewritten or reclassified**: `TC-OBS-127` (contract, task
> **#202**) sits beside the doc-links gate's `TC-OBS-120`–`TC-OBS-122`,
> asserting that the S4 gate now compares §13's stated figures with the
> figures its own scan computes and that its red fixture plants three
> distinct stale fields. §13's counts are recomputed by the script —
> which, from this revision on, also **checks** them.

**The irony is load-bearing and the applier must plan for it.** This
landing changes the very figures the new check reads: `TC-OBS` goes 126 →
127, the total 1707 → 1708, `contract` 1493 → 1494, and the "as of"
revision 41 → 42. The order of operations at application time is
therefore: add the row, run the script to obtain the new figures, write
those figures into §13 and the revision line, and re-run — the last run
being the one whose exit 0 is evidence. A landing that edits §13 first
from arithmetic done by hand is the defect this amendment closes,
committed by the commit that closes it.

## Test obligations

Rows land in `docs/v0-test-design.md`; §13's counts are recomputed by
`scripts/check-test-design.py`, **never by hand** — and, from this
landing, compared by it.

1. **The fixture is red against the pre-amendment script.** Each of the
   four plants (the three stale-value plants and the duplicated-anchor
   plant) is run against `scripts/check-test-design.py` as it stands
   **before** the edit; all four must exit 0 there, proving the
   assertions discriminate rather than passing vacuously. The precedent
   for demanding this empirically rather than asserting it is
   `openspec/changes/rc-triage-verify-did-not-complete/proposal.md:51`,
   cited for the same purpose by
   `openspec/changes/ci-runs-the-gate-not-a-copy-of-it/proposal.md:451-460`.
2. **The per-prefix plant is red against a prose-only implementation.**
   Assertion 3 of the fixture exists to pin the table half of the
   comparison. The applier states in the addendum that plant 3, and plant
   4, fail while plant 2's sentence is untouched — otherwise the fixture
   proves one field three times.
3. **Fail-closed on absence is proved, not asserted.** A copy whose §13
   totals sentence is **deleted** (or whose numeric field is removed from
   an otherwise intact sentence) exits non-zero. Without this the
   fail-closed property is a comment, and it is the property that decides
   whether the check survives the next rewording.
4. **The unmodified copy is green** — the identity assertion — and the
   real document is green at the applying commit under both invocations,
   with and without `--manifest`.
5. **`make check-test-design` exits 0**, running the fixture then the
   check, and **`make gates` exits 0** at the applying commit.
6. **Nothing the gate checked before stops being checked.** The applier
   enumerates the four checks the docstring names
   (`scripts/check-test-design.py:4-14`) plus the three manifest
   assertions (`:16-24`) and states that each still runs — an addition
   to a script is a fix-loss risk exactly the size of the refactor it
   invites.
7. **The printed success block is byte-unchanged** on a green run. Prior
   addenda quote it (for instance
   `openspec/changes/ci-runs-the-gate-not-a-copy-of-it/proposal.md:836-838`
   quotes a run's recomputed figures), and this amendment adds a
   comparison, not an output format.
8. **Existing rows that must stay green and are NOT rewritten:**
   `TC-OBS-120`–`TC-OBS-122` (`docs/v0-test-design.md:3111-3113`) and
   `TC-OBS-54`–`TC-OBS-57` (`:3107-3110`) — this amendment changes
   neither the doc-links step nor the installed-copy step; and
   `TC-OBS-56` (`:3109`), which asserts that `make gates`' exit code is
   not a drift verdict, becomes *more* true with a further comparison
   inside the target, not less.

## What this change does NOT do

- **It does not generate §13.** The script gains no `--write` mode and
  rewrites no document. A generator is a different change with a
  different failure model — idempotency and a byte-diff of a generated
  block rather than a stated/computed comparison — and it is fork 3.
- **It does not check the narrative paragraphs.** The `pending`-flip
  paragraph (`docs/v0-test-design.md:3612-3623`) and the
  regression-provenance paragraph (`:3624-3646`) name tasks and
  amendments in prose; neither carries a figure in a fixed slot. The
  "seven filed outside the two audits" phrase at `:3624-3625` is the
  closest thing to a count, and diffing it would mean parsing an
  enumeration of amendment names — a check whose first false positive is
  a rewritten sentence. The §16 bullet states this ceiling rather than
  leaving it silently unchecked, on the doc-links bullet's own precedent
  of naming its limits (`docs/v0-spec.md:3213-3218`).
- **It does not require the `pending` clause's wording.** Only the
  one-directional assertion in §"What changes" item 6 is made.
- **It does not change the manifest half.** `read_manifest`
  (`scripts/check-test-design.py:160-180`), `task_statuses` (`:119-142`)
  and the expected-fail assertions (`:236-269`) are untouched, and the
  gate still reads the tracked dump by text parse — no git, no `sqlite3`.
- **It does not change `.github/workflows/ci.yml`.** The gates job's
  single step runs `make gates` (`.github/workflows/ci.yml:56-57`), so a
  strengthened prerequisite reaches CI with no workflow edit. This is the
  `ci-runs-the-gate-not-a-copy-of-it` property working as designed, and
  saying so is the whole of the CI section.
- **It does not touch `docs/v0-entity-state-reference.md`.** Checked:
  `grep -n "check-test-design" docs/v0-entity-state-reference.md` returns
  nothing (exit 1), so the reference names neither this gate nor its
  script anywhere. Its §9 observation table
  (`docs/v0-entity-state-reference.md:3575` onward) carries a row for the
  installed-copy drift step (`:3598`) and one for the doc-links step
  (`:3599`) — but **not** for the tracked-tracker `verify` step, which
  §16 also states as a battery entry and which the reference folds into
  the `verify` row's text instead (`:3596`). The precedent is therefore
  mixed, the brief's rule is "untouched unless it names the gate", and it
  does not. Fork 2 puts the choice to the owner.
- **It does not touch the pre-commit or post-commit hooks, §7, or §9.**
- **No schema change, no schema-version bump, no dump migrates, no new
  verb, no new flag, no `--json` document changes.**

## Consequences accepted

- **Every hand edit to §13 becomes gate-relevant.** Today a wrong figure
  is invisible until a reader notices; from the landing it fails
  `make gates` and blocks a stage close. That is the intent. The cost is
  that a landing which adds a case row and forgets §13 now fails at the
  gate rather than at review — earlier, louder, and on the author's own
  machine.
- **§13's prose is now partly a machine-read format.** Four
  regex-anchored spots — `As of revision N`, `**N cases**`, `across N
  section prefixes`, the three class figures — plus the summary table's
  header line become load-bearing text. Rewording any of them fails the
  gate until the parse is updated with it. This is accepted deliberately:
  fail-closed on absence is the property being bought, and the
  alternative (skip what you cannot parse) is today's behaviour under a
  new name. The §16 bullet records that the parse and the wording are one
  contract.
- **The script runs six times per `make check-test-design`.** The fixture
  invokes `scripts/check-test-design.py` once per assertion — five, after
  the duplicated-anchor assertion added above — against its own scratch
  copy or planted variant, and the target's second recipe line invokes it
  a sixth time, against the real tracked document, with `--manifest`. All
  six are read-only opens of a 3646-line document or a scratch copy of it
  (`wc -l docs/v0-test-design.md`); none writes.
- **The fixture couples to the tracked document's current state.** If the
  tracked document is *itself* stale, the fixture's identity assertion
  goes red — with a message about the identity assertion rather than
  about the document. Accepted: the check itself, run seconds later in
  the same target, names the field, so the pair is diagnostic even if the
  first line is not. The hermetic alternative is unpinned choice 2.
- **One more `python3` invocation is not added.** The fixture is `sh` and
  calls the same interpreter the target already calls
  (`Makefile:142`), so the gate's host dependencies are unchanged: `make`,
  `sh` and `python3`, all already required.
- **Publication: nothing new is exposed.** The check prints figures
  already published in the tracked document and paths inside the
  repository. The fixture prints paths under its own `mktemp -d`
  directory. No machine identity, no environment value and no gitignored
  content reaches a CI log.

## Choices this ruling does not pin

Listed so the applier does not read a drafting decision as a ruled one.
Each carries this proposal's recommendation.

1. **Where the comparison code sits in the script.** Recommended: a
   module-level function taking the already-read `lines`, the computed
   `total`, `per_prefix` and `by_class`, returning a list of violation
   strings appended to `errors` before the verdict at
   `scripts/check-test-design.py:271`. It keeps the single-pass line loop
   untouched and the verdict path single. The alternative — folding the
   §13 parse into the existing per-line loop — entangles two grammars in
   one pass for no gain.
2. **Whether the fixture copies the tracked document or builds a
   synthetic one.** Recommended: **copy**, as this proposal drafts it —
   the plants then exercise the real document's exact shape, including
   the two-line sentence wrap that a hand-written synthetic would
   probably get wrong, and the identity assertion doubles as a check that
   the real document parses. The alternative is a minimal synthetic
   design document written by the fixture (a handful of six-cell case
   rows plus a §13), which is fully hermetic and independent of the
   tracked document's future edits, at the price of a second, smaller
   definition of what the document looks like — the duplication class
   `ci-runs-the-gate-not-a-copy-of-it` exists to remove.
3. **Whether the `pending` clause is checked in both directions.**
   Recommended: **one direction only** (red when the literal claims
   emptiness and `pending` rows exist). The reverse asserts an English
   phrasing, and §13's sentence would have to be rewritten anyway the
   moment `pending` becomes non-empty.
4. **Whether the fixture is `sh` or `py`.** Recommended: **`sh`**,
   matching `scripts/check-doc-links-fixture.sh` and
   `scripts/check-installed-copies-fixture.sh` — the repository's two
   existing fixtures, neither of which shares its gate's language
   either. A Python fixture would be the first of its kind and would buy
   nothing the `sh` shape does not already have.
5. **How many `TC-OBS` rows the step gets.** Recommended: **one**, as
   drafted — the three plants assert one property. If the owner reads the
   doc-links precedent (one row per normative §16 property) as binding,
   it is three rows, `TC-OBS-127`–`TC-OBS-129`, one per numbered property
   of the new bullet, and §13's totals move by three instead of one.
6. **Whether the docstring correction is part of this amendment.**
   Recommended: **yes**, in the same edit — leaving
   `scripts/check-test-design.py:23-24` claiming what it claims today
   would leave a false sentence inside the file this amendment is about.

## Forks for the owner

Neither the task's triage note nor any prior ruling settles these.

1. **There is no owner ruling on #202 at all.** The task's only note is
   the triage line quoted in the status paragraph above, and its own
   words — "small script change" — point at option (a) as drafted here,
   but a triage note is not a ratification and §16 is spec text, which
   D-EP7 puts at review tier FULL. **Conservative branch, drafted:** this
   proposal is `proposed`, not `accepted`, and it does not land until the
   owner rules. The alternative — treating the triage note as sufficient
   because the change is small — is precisely the "an approval given in
   conversation is not an amendment" case the repository's own
   non-negotiable 1 names.
2. **Whether `docs/v0-entity-state-reference.md` gains an observation
   row.** The reference's §9 table has a row per gate step for two of the
   four §16 battery entries (`:3598`, `:3599`) and none for the
   tracked-tracker `verify` step, which is folded into the `verify` row
   (`:3596`). **Conservative branch, drafted: no row** — the reference
   does not name `check-test-design` today (verified, zero hits), the
   brief's own rule is "untouched unless it names the gate", and adding a
   row means a revision bump on a third document (rev 25 at drafting,
   `docs/v0-entity-state-reference.md:3`) for a gate that observes a
   document's arithmetic rather than an entity's state — which is what
   §9's table is about. If the owner reads the two `make gates` rows as
   the binding precedent, the row is one line beside `:3599` and the
   reference goes 25 → 26.
3. **Whether §13 should eventually be generated rather than checked.**
   Option (b) from the task's own analysis: a `--write` mode that emits
   the sentence and the table, making "never recount by hand" literally
   true instead of aspirational. **Conservative branch, drafted:
   detection now, generation not proposed.** This amendment makes the
   drift visible; if §13 keeps drifting *after* it lands — that is, if
   the gate starts failing on this class regularly rather than never —
   the generator becomes a separate, larger proposal with its own
   failure model (idempotency, and a byte-diff of the generated block
   against the tracked file, the installed-copy step's shape). Deciding
   generation now would be deciding it without the evidence the detector
   is about to produce.

## Evidence anchor

Measured 2026-08-29 (`date +%F`). Drafting opened against commit
`46d505c` with two files modified in the working tree
(`git status --porcelain`: `docs/v0-entity-state-reference.md` and
`docs/v0-test-design.md`; `git diff --stat`: 132 insertions, 0 deletions)
and closed against `7bb68d6`, that rider having landed mid-drafting as
`90c1285`; `git status --porcelain` at close reports only this proposal's
own untracked directory. The figures below were re-checked after the
rider landed and are unchanged.
Every command below is read-only; none wrote to this repository's
`.selftracked/`, none invoked a `selftracked` write verb, and none
invoked `sqlite3`.

The task, verbatim:

    $ selftracked show '#202' --json
    {"artifacts":[],"epic":"","note":"Triaged on creation: gate-honesty
    defect observed during an application; small script change.",
    "parked":"","ref":"#202","status":"OPEN","title":"check-test-design.py
    validates the manifest and row ids but not section 13's prose totals:
    stale '1689 cases / contract 1478' text passed the gate"}

The gate is green on the real document and reports the figures §13
states:

    $ python3 scripts/check-test-design.py --manifest test/expected-fail.txt
    OK: 1707 cases, 28 prefixes
      ... (28 prefix lines)
    by class: char=178, contract=1493, regression=36
    manifest OK: 0 id(s) in test/expected-fail.txt, all backed by a
    pending/regression row and no DONE task (36 already flipped)
                                                              [exit 0]

The reproduction — a scratch copy with **only** §13's prose sentence
edited (1707 → 1689 cases, contract 1493 → 1478), every case row and the
summary table untouched:

    $ grep -n 'As of revision' "$scratch/copy.md"
    3592:As of revision 41: **1689 cases** across 28 section prefixes —
    $ python3 scripts/check-test-design.py "$scratch/copy.md"
    OK: 1707 cases, 28 prefixes
    ...                                                       [exit 0]

The parse anchors, each unique in the document:

    $ grep -c 'As of revision' docs/v0-test-design.md            → 1
    $ grep -cF '| Prefix | Cases | Prefix | Cases |' \
        docs/v0-test-design.md                                   → 1
    $ grep -c 'no `pending` row left' docs/v0-test-design.md     → 1
    $ sed -n '3p' docs/v0-test-design.md
      Revision 41, 2026-08-29.
    $ sed -n '3597,3610p' docs/v0-test-design.md | wc -l         → 14
      (14 data rows × 2 prefix/count pairs = 28 prefixes)

The stated figures, working tree (`docs/v0-test-design.md:3592-3593`):

    As of revision 41: **1707 cases** across 28 section prefixes —
    `contract` 1493, `char` 178, `regression` 36, and no `pending` row left.

The mid-drafting rider's effect on line numbers — §13 moved by 80 lines,
and the citations in this document are the post-rider ones:

    $ grep -n '^## 13\. Traceability' docs/v0-test-design.md     → 3585
    $ git show 46d505c:docs/v0-test-design.md | grep -n 'As of revision'
      3512:As of revision 41: **1707 cases** across 28 section prefixes —
    $ git show 7bb68d6:docs/v0-test-design.md | grep -n 'As of revision'
      3592:As of revision 41: **1707 cases** across 28 section prefixes —
    $ grep -n 'As of revision' docs/v0-test-design.md
      3592:As of revision 41: **1707 cases** across 28 section prefixes —

§16 names `check-test-design` twice, neither a battery entry:

    $ grep -n 'check-test-design' docs/v0-spec.md
    562:`check-test-design`, `test-e2e` and `binaries` entirely, duplicating
    3180:  (`check-test-design`, `test-e2e`, `binaries`) were in the target and

The reference names it nowhere:

    $ grep -n 'check-test-design' docs/v0-entity-state-reference.md
    (no output, exit 1)
    $ grep -n 'make gates' docs/v0-entity-state-reference.md | wc -l  → 8
      — of which the §9 observation-table rows are :3598 (installed-copy)
        and :3599 (doc-links); no row for the tracked-tracker verify step,
        which :3596's `verify` row carries in prose instead.

The next free case id, and the family it joins:

    $ grep -o '^| TC-OBS-[0-9]*' docs/v0-test-design.md \
        | grep -o '[0-9]*$' | sort -n | tail -1                  → 126
    $ grep -n '^| TC-OBS-12[0-2]' docs/v0-test-design.md
      3111 / 3112 / 3113 — the doc-links step's three rows

The wiring, unchanged by this amendment except for the target's recipe:

    $ sed -n '155p' Makefile
    gates: build vet test lint fix-check vuln check-pins check-copies
    check-doc-links check-test-design test-e2e binaries ## Everything a
    stage close needs
    $ sed -n '140,142p' Makefile
    .PHONY: check-test-design
    check-test-design: ## Recompute the test design's counts and assert the expected-fail manifest
    	python3 scripts/check-test-design.py --manifest test/expected-fail.txt
    $ sed -n '56,57p' .github/workflows/ci.yml
          - name: gates
            run: make gates

Sizes, for the fixture's model and this amendment's scope:

    $ wc -l scripts/check-test-design.py                         → 286
    $ wc -l scripts/check-doc-links-fixture.sh                   → 108
    $ wc -l scripts/check-installed-copies-fixture.sh            → 163
    $ wc -l docs/v0-test-design.md                               → 3646
    $ wc -l docs/v0-spec.md                                      → 3289
    $ ls scripts/*fixture*
      scripts/check-doc-links-fixture.sh
      scripts/check-installed-copies-fixture.sh
      (no Python fixture exists; this gate would be the first Python gate
       to carry one, and unpinned choice 4 keeps the fixture itself `sh`)

The spec's revision line and history tail:

    $ sed -n '13p' docs/v0-spec.md
    Status: **DRAFT, revision 3.97 — for owner review.**
    $ sed -n '731p' docs/v0-spec.md
    (rev 3.97) → this revision.

Files read this pass, in full or at the cited ranges:
`scripts/check-test-design.py` (whole file, 286 lines);
`scripts/check-doc-links-fixture.sh` (whole file, 108 lines);
`Makefile` (`:108-165`); `.github/workflows/ci.yml` (`:44-58`, plus the
`make gates` grep); `docs/v0-spec.md` (`:13`, `:562`, `:711-735`,
§16 `:3110-3253`); `docs/v0-test-design.md` (`:1-6`, `:525-560`,
`:3095-3115`, `:3154-3157`, §13 `:3585-3646`);
`docs/v0-entity-state-reference.md` (`:3`, `:3575-3600`, plus the greps
above);
`openspec/changes/ci-runs-the-gate-not-a-copy-of-it/proposal.md` (whole
file, the format template).

## Verification

The commands whose exit 0 closes the story, in order:

1. `./scripts/check-test-design-fixture.sh` — exit 0, its summary line
   naming the five assertions it made.
2. `python3 scripts/check-test-design.py` — exit 0 on the real document
   with no flag, its printed block quoted.
3. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — exit 0, the recomputed and now-compared figures quoted.
4. The four plants run against the **pre-amendment** script (test
   obligation 1) — exit **0** for each, proving the fixture's assertions
   discriminate rather than passing vacuously. Recorded as a transcript
   in the application addendum, the way
   `openspec/changes/the-gate-names-its-partition/proposal.md:678-684`
   recorded a gate's ability to fail.
5. A copy with §13's totals sentence **deleted** (test obligation 3) —
   exit **non-zero**, naming the missing field, proving fail-closed.
6. `make check-test-design` — exit 0, running the fixture then the check.
7. `make gates` — exit 0.
8. `git diff --check` — exit 0 for whitespace.

Tracker evidence a fresh-context reviewer will look for: task **#202**
moved to its terminal status with a `status_note` naming this amendment
and the applying commit; a worklog row whose `gate` field carries the
exit-0 results of 1, 3, 6 and 7 above and whose `review` field records
the fresh-context re-run; the spec's revision line
(`docs/v0-spec.md:13`) reading one revision higher than 3.97 with the
matching history entry; and `docs/v0-test-design.md:3` reading revision
42 with §13's figures agreeing with the script's own output — which, from
this landing, is a thing the gate itself asserts.

## Application addendum (2026-08-29)

Proposal `71f3b69`; applying commit `1de75a8` — five files, 451 insertions,
10 deletions, one new (`git show --stat 1de75a8`). Citations below are the
**landed** ones, re-derived from the committed files.

1. **The comparison landed as two functions in `scripts/check-test-design.py`.**
   `check_section_13` (`:78-177`) locates the `## 13` heading, isolates its
   body up to the next `## ` heading, and compares the stated revision,
   totals sentence, class line and `pending` clause against the computed
   figures — each anchor read through a `one()` helper that fails closed on
   zero occurrences and reports a named "duplicate" violation on more than
   one. `check_prefix_table` (`:182-262`) compares the per-prefix table in
   both directions against `per_prefix`, flagging a row the table omits and
   a row it invents as distinct violations. Both are wired in via
   `errors.extend(check_section_13(PATH, lines, total, per_prefix,
   by_class))` (`:485`), which runs on every invocation, `--manifest` or not.
2. **The fixture landed as `scripts/check-test-design-fixture.sh`** (147
   lines, new file). Five assertions in order: (1) an unmodified copy exits
   0 matching the `OK: N cases, N prefixes` pattern; (2)-(4) three stream-
   edited plants (`sed 's/…/…/' "$copy" >"$planted"`, never `sed -i`) — a
   stale prose total, a stale `TC-OBS` per-prefix row, a stale `As of
   revision` — each exit non-zero naming the field, with the untouched copy
   re-asserted green after (2); (5) an `awk`-duplicated `As of revision`
   line inside section 13 exits non-zero reporting the multiplicity. `set
   -eu` (`:39`) and `trap 'rm -rf "$work"' EXIT INT TERM` (`:59`) on the
   `mktemp -d` scratch directory; no tracked file is read, written or
   diffed.
3. **The Makefile's `check-test-design` target** gained a comment block
   (fixture-then-check, matching `check-installed-copies`/`check-doc-links`)
   and now runs `./scripts/check-test-design-fixture.sh` before `python3
   scripts/check-test-design.py --manifest test/expected-fail.txt`, its
   `##` help text updated to name the comparison.
4. **`docs/v0-spec.md` 3.97 → 3.98**, status (`:13`) and history entry
   (`:731-750`): the gate compares six anchors in both directions, fails
   closed on absence and duplication, and states what it does not compare
   (the `pending`-flip and `regression`-provenance narratives). §16 gained
   the "Design-counts step" bullet (`:3247-3291`) stating the same three
   normative properties.
5. **`docs/v0-test-design.md` rev 41 → rev 42** (`:3`). The revision-42
   paragraph (`:549-558`) records the amendment, one row added, none
   rewritten. `TC-OBS-127` (`:3124`, contract, task **#202**) asserts the
   comparison and the four-plant fixture. §13: **1708 cases** (`:3603`),
   `TC-OBS` row now **127** (`:3617`).
6. **`docs/v0-entity-state-reference.md` is untouched** — absent from
   `1de75a8`'s changed-file list (`git show --stat 1de75a8`).

**Judgement calls, disclosed:** the proposal's draft spoke of "three
plants" in places; the landed fixture, TC-OBS-127 and the revision-42/§16
prose all state **four** — the artifact's own count shipped, not the
earlier draft phrasing. The `pending` clause is checked as an anchor
required exactly once (fail-closed) but compared numerically in one
direction only — red when it claims emptiness and `pending` rows exist,
not the reverse — so as not to pin an English phrasing rather than a
number. Violation messages use plain ASCII field labels rather than the
anchor patterns themselves.

**Residue:** none. No task was filed against this landing; #202 closed
directly to DONE.

**Verification status.** Six red plants — including a deleted-sentence and
a deleted-row case beyond the fixture's own four, exercising the
fail-closed "not found" branch — each exit 1 naming the field, and all six
exit 0 against the pre-change script (proving the check is new behaviour,
not a pre-existing side effect). Fixture passes `shellcheck` and a `dash`
syntax check. `make gates` exits 0. Independently verified; task **#202**
moved to DONE and `.selftracked/dump.sql`/`STATE.md` refreshed via
bookkeeping commit `c8ee0a1` ("#202 DONE — the-design-gate-reads-its-own-
summary landed end to end (1de75a8, independently verified)").
