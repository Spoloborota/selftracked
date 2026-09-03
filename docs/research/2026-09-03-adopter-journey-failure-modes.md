# Adopter-journey failure-mode pass (bounded)

Date: 2026-09-03. HEAD: `306baf6a9eeeeb231ca7291605606e70c94d8c67`. Task: #246.

## 0. Method (the bound, stated up front)

Task #246 carries the owner's own caveat: an unbounded "what could go wrong"
list is not useful, so this pass is restricted to exactly two sources and a
hard candidate cap.

1. **The coverage traces of the two 2026-08-31 verification reports.** The
   reports themselves live in a private archive that this research does not
   read. What is used instead is their PUBLIC residue:
   tracker task notes that cite them by name (`./bin/selftracked show N`,
   read-only, for `N` in 230..248), plus the coverage/residue language that
   made it into committed docs derived from them
   (`docs/migration-guide.md` §6/§9, and the "residue"/"not verified"
   sections of `docs/research/2026-09-0[1-3]-*.md`).
2. **A structured walk of the adopter journey**: install, hook chaining
   (SessionStart, git pre-commit), legacy import, daily use, verify/load —
   asking at each stage what a command actually does, per the code, not per
   its comment or its spec prose.

**Rule for inclusion**: a candidate needs a concrete scenario — an exact
command sequence, the observable wrong result, and a `file:line` (code or
doc) read in this session that lets it happen. No scenario, no entry. Cap:
12 candidates across all stages; stop early once the highest-consequence
ones are exhausted. No invented catalog beyond what a command run in this
session actually showed.

## 1. Source 1 — what the two verification reports' public traces name

Of tasks #230–#251, two task notes explicitly cite a named 2026-08-31
verification report in their first sentence (the rest either post-date it,
cite a different research doc, or are the owner's own rulings):

- **#232** — *"From the 2026-08-31 adoption-verification report (private
  archive)."* Names as not-effectively-checked: install completeness.
  `verify` exited 0 before hook activation and before the SessionStart
  member was chained, because the rules that would catch either (R10, R11)
  are advisories.
- **#245** — *"V-19, import-verification 2026-08-31."* Names a stale
  confidentiality denylist (guard hygiene, not an adopter-journey defect —
  excluded below as out of this pass's scope, since it describes the
  research process itself, not a thing an adopter's install/import/daily-use
  path can trip over).
- **#244** — resolved 2026-08-31, corrects two prior worklog overclaims (a
  prime-delivery claim, and S4 citation defects) that the verification
  reports had found; both are bookkeeping corrections already closed, not
  live risks.

The public docs written from that round add two more explicit coverage
admissions, both read directly in this session:

- `docs/migration-guide.md:444-446` — the import fidelity audit's row
  sample is a **statistical floor, not a completeness guarantee**: "a clean
  twenty bounds the real defect rate near **15 %**, not at zero."
- `docs/migration-guide.md:419-423` — the ONE enforced gate on that audit
  (`criteria add ... test -f <audit-doc>`) "checks **existence only**.
  Whether the audit was honestly conducted, and whether its verdict was
  right, is a reviewer's judgement."
- `docs/research/2026-09-01-r5-reachability-options.md:101-127` — states, as
  a residue accepted into the amendment that closed #237, that the fixed R5
  rule checks reachability, not full object-graph completeness, and not
  published-ness; both are out of R5's scope by design.

## 2. Stage walk — candidates

Eight candidates cleared the concrete-scenario bar (well under the 12 cap;
the highest-consequence ones were exhausted first). Two are included as
**baseline contrast cases** — grounded failure modes that turned out to
already be fully covered, included so the "neither" table below is read
against what good coverage looks like.

### Install

**C1 — a preserved incumbent `.claude/settings.json` silently drops
`permissions.deny`, and the freshly-written `PROMPT.md` then asserts the
missing protection exists.**
Scenario: target repo already has any `.claude/settings.json` (even `{}`).
`selftracked init` runs. `writeStatic` (`internal/scaffold/scaffold.go:301-317`)
finds the file exists, adds it to `preserved`, and never writes the
template — so the template's `"permissions": {"deny":
["Bash(sqlite3:*)"]}` (`internal/scaffold/templates/claude_settings.json:1-4`)
never lands. `preservedNotice` → `settingsRecipe()`
(`internal/scaffold/scaffold.go:341-376`) reads only
`doc.Hooks["SessionStart"]` and prints only that member — it never reads or
prints `doc.Permissions`, so the operator is given no hint that the deny
rule needs adding by hand. Meanwhile `init` unconditionally writes
`PROMPT.md` from `internal/scaffold/templates/PROMPT.md:174-176`, whose
rule states flatly: "The generated `.claude/settings.json` carries a
deny-list entry for `sqlite3`." The scaffolded working contract now asserts
a Bash-level protection that this particular install never installed.
Tracked: **#230** (OPEN, epic:pilot-rework, triaged for S4).
Covered by test: **neither** — `docs/v0-test-design.md` has no row
mentioning "permissions" or "deny" for the scaffold, and
`internal/scaffold/scaffold_test.go:489`
(`TestPreservedNoticeCarriesTheSettingsRecipe`) asserts only the
SessionStart-member content, never anything about `permissions`.

### Hook chaining — SessionStart

**C2 — the SessionStart hook's shell pipeline exits 0 in every branch, and
interactive-mode delivery has never been observed.**
Scenario: `internal/scaffold/templates/claude_settings.json:13` wires
SessionStart to
`sh -c 'selftracked prime --json 2>/dev/null || { selftracked load ... && selftracked prime --json; } || echo "{...error...}"'`.
Whichever branch fires, the pipeline's last command always returns 0 (a
successful `prime --json`, or the terminal `echo`), so the hook process
itself never signals failure to Claude Code. Per the tracker note's cited
root cause (`docs/research/2026-09-01-plugin-distribution-feasibility.md`
§5, experiment 02), Claude Code parses the hook's valid-JSON stdout under
its own hook-output protocol and drops unrecognized keys, so `prime`'s
content never reaches the agent's context — confirmed only in headless
(`-p`) mode; the task note states plainly "Interactive-mode delivery not
observed."
Tracked: **#233** (NEEDS-TRIAGE, epic:pilot-rework).
Covered by test: **neither** — no TC id in `docs/v0-test-design.md`
exercises SessionStart JSON delivery or its exit-code behavior.

### Hook chaining — git pre-commit / `core.hooksPath`

**C3 — `core.hooksPath` activation is a machine-local git config that
travels in no committed file, and its only detector (R11) is advisory, so
`verify` cannot serve as an install gate.**
Scenario: `internal/scaffold/activate.go:57-61` (`takeoverAdvice`) only
**prints** `git config core.hooksPath .selftracked/hooks`; `init` never
runs it, and nothing tracked (dump.sql, STATE.md, PROMPT.md) records that
the step is still owed. An adopter runs it by hand on machine A, commits,
pushes. A teammate — or the same adopter on a second machine — does a
plain `git clone`: `.git/config` is never part of a clone's tracked
content, so `core.hooksPath` is unset there and the pre-commit gate is
inert. `internal/verify/r11.go:34-36` documents R11 as advisory by design:
"an unchained hook is reported and never sets the exit code — a fresh
clone that has not installed hooks is a warning, not a broken tracker." So
`selftracked verify` exits 0 on the second machine with the gate fully
inactive — exactly #232's finding.
Tracked: **#231 + #232** (both OPEN/NEEDS-TRIAGE, epic:pilot-rework).
Covered by test: **split** — the detection half is well covered
(`TC-HOOKS-02/06/07/08/12/13/17/22/23/27` in `docs/v0-test-design.md`
exercise R11's warning logic in detail), but the enforcement gap — that
this warning cannot fail a build or CI — has no test asserting a nonzero
exit in this state, which is precisely the open half of #232.

### Legacy import — author-date reachability

**C4 — `import`'s author-date derivation trusts any resolvable sha, not
just a reachable one: the same blind spot R5 had before #237.**
Scenario: a corpus's worklog `commits` cell cites a sha that is a real
object in the local store but reachable from no ref (e.g. a rebase-orphaned
commit still sitting in the local object database).
`internal/verb/import_dates.go:221-232` (`authorDate`) runs
`git show -s --format=%aI <sha>^{commit}` — `git show` resolves any object
present in the store, with no reachability check — so it returns a valid
author date and the import proceeds as if the citation were legitimate. A
real clone negotiates only reachable objects (the reasoning
`docs/migration-guide.md:274-280` gives for switching rehearsal to
`--no-local`), so the same sha can be entirely absent from anyone else's
checkout while the tracker already carries a date silently derived from it.
Tracked: **#247** (NEEDS-TRIAGE, parked "sequenced after the R5
reachability amendment lands", epic:pilot-rework).
Covered by test: **neither** — no TC id in `docs/v0-test-design.md`
mentions `authorDate` or date-reachability.

### Legacy import — fidelity-audit statistical floor

**C5 — the fidelity audit's minimum sample can pass a corpus with a
measurable real defect rate, and the only enforced gate checks the audit
document's existence, not its content.**
Scenario: `docs/migration-guide.md:444-446` states the 20-row/10 % floor
"catches a defect present in 10 % of rows about 88 % of the time, and a
clean twenty bounds the real defect rate near **15 %**, not at zero." The
one command-level gate is `docs/migration-guide.md:394-421` and
`docs/migration-guide.md:475`
(`criteria add <slug> --text '$ test -f <audit-doc>'`), which the guide
itself states "checks **existence only**." Concrete failure: a 200-row
corpus samples 20 rows and all match; among the un-sampled 180, a handful
carry a mis-derived `status` or `commits` field (a script misreading
ambiguous prose, e.g. "moved to IN-REVIEW then closed" read as DONE). The
audit document exists and is honestly filled in for its 20 rows; `epic
close` succeeds. The tracker now holds a silently wrong status or commit
range in an un-sampled row, indistinguishable from a correct one without
manually re-reading the source prose again.
Tracked: **neither** — no task id in the #229–#251 range covers this; the
guide frames it explicitly as "discipline you keep, not a gate you pass"
(`docs/migration-guide.md:424-425`), an accepted tradeoff with no follow-up
task attached.
Covered by test: **neither** — guide-level discipline; nothing lints or
tests it by the guide's own statement.

### Daily use — baseline contrast case

**C6 — a repeat/delta import into a tracker with already-CLOSED epics can
re-open the conditions the epic was closed on (R16).**
Scenario, per `docs/migration-guide.md` §7.1: a delta corpus that omits an
epic from its `epics[]` list but still references the slug from a story,
task or worklog row lands those children under the already-closed epic and
exits 0; the importer evaluates no close condition on insert. This is
**by design** (the guide states the repair commands directly:
`edit <id> --detach`, `story dissolve <slug> <sid> --why …`) and is fully
exercised by `TC-EPIC-158`..`TC-EPIC-163` in `docs/v0-test-design.md`
(R16 finding shapes, scope, and discriminator). Included as a contrast
case: this is what "tracked and covered" looks like next to C1–C5.
Tracked: n/a (documented, intentional behavior). Covered by test: **yes**
(`TC-EPIC-158`–`163`).

### Verify/load — baseline contrast case

**C7 — the pre-commit hook silently no-ops when the `selftracked` binary
is not on `PATH`.**
Scenario: `internal/scaffold/templates/hooks/pre-commit:2-3` runs
`command -v selftracked >/dev/null 2>&1 || { echo "...gate skipped..."; exit 0; }`
— a fresh clone (or a machine where the binary was never installed) prints
one stderr line and lets the commit through with no gate run at all. This
looks identical in shape to C3, but here the spec documents it explicitly
(`docs/v0-spec.md:3442-3443`) and it is fully covered:
`TC-SKIP-18` and `TC-HOOKS-04` in `docs/v0-test-design.md` both assert
exactly this "one stderr line, exit 0, no gate run" outcome. Included as a
second contrast case, and as the reason C3's residual gap is worth
tracking: the codebase clearly *can* close this class of gap when it
chooses to.
Tracked: n/a (documented, intentional). Covered by test: **yes**
(`TC-SKIP-18`, `TC-HOOKS-04`).

## 3. "Neither" candidates recommended as new tracker tasks

Only candidates with **no** existing task id and **no** test coverage
qualify here. Of C1–C7, only C5 meets that bar — C1/C2/C4 already have a
task id (#230/#233/#247), and C3's enforcement half is what #232 already
tracks. Per the story DoD ("new tasks only for risks with a concrete
failure scenario"), one row:

| Title | Note |
|---|---|
| Fidelity audit's statistical floor can pass a corpus with a nonzero real defect rate | The audit's sample-size floor bounds, not eliminates, the residual defect rate, and the only enforced gate (`criteria add ... test -f <audit-doc>`) checks the document's existence, not its content or its sample's honesty; consider a stronger signal (an escalating sample tied to corpus size, or a spot-check requirement on epic close) for rounds where the bound matters. |

## 4. What this research deliberately did not do

It did not read the 2026-08-31 verification reports themselves (private
archive, off limits by the task's own confidentiality bound), so any
"not checked" item those reports name but that left no public trace in a
tracker note or a derived doc is invisible to this pass — the two reports
may name more residue than the five items surfaced in §1. It did not walk
every adopter-journey stage the owner's original task note listed (binary
upgrade against an older dump, second-machine/fresh-clone as its own
stage) as a separate structured section — those concerns surface here only
where they intersect a stage the task's final wording named (install, hook
chaining, legacy import, daily use, verify/load); a dedicated pass over
upgrade/fresh-clone specifically was out of the time-box. It did not
speculate beyond a scenario reproducible from a command or a citation read
in this session: several plausible risks (e.g. STATE.md/dump.sql drift
under a killed write verb, a corrupted-but-locally-reachable object
graph passing the amended R5 as in #248's own incident) were considered
and dropped because they either had no fresh `file:line` grounding found
in the time available, or resolved to an already-documented, already-tested
behavior on inspection. It did not audit confidentiality-guard hygiene
(#245) as an adopter-journey risk, since it describes this project's own
research process rather than something an adopter's install/import/daily-use
path can trip over.

## 5. Verification commands

```sh
git rev-parse HEAD
./bin/selftracked show 230   # ... through 251, read-only
grep -n "not checked\|Unverified\|residue" docs/research/2026-09-0[1-3]-*.md docs/migration-guide.md
sed -n '251,430p' docs/migration-guide.md
sed -n '95,135p' docs/research/2026-09-01-r5-reachability-options.md
sed -n '218,233p' internal/verb/import_dates.go
sed -n '1,70p' internal/scaffold/activate.go
sed -n '295,377p' internal/scaffold/scaffold.go
sed -n '165,180p' internal/scaffold/templates/PROMPT.md
grep -n "permissions\|deny" docs/v0-test-design.md
grep -n "authorDate" docs/v0-test-design.md
grep -n "TC-.*R16\b" docs/v0-test-design.md
grep -n "SessionStart" docs/v0-test-design.md
sed -n '1,15p' internal/scaffold/templates/hooks/pre-commit
```
