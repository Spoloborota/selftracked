# NEEDS-TRIAGE defect batch: root cause, fix locus, fix class

Date: 2026-09-06. As of dump `4e3d13203eed`. Tasks: **#247, #249, #250,
#251, #260, #263, #267, #272**.

## 0. Method

For each task: read `selftracked show '#N'` (read-only), locate the cited
code/doc, and where a claim is mechanically checkable, check it — either by
reading the two texts side by side or by reproducing the behaviour in a
throwaway git repository and, for one item, a throwaway shell script, both
under a scratch directory outside this repository. No tracker write verb was
run; no state in this repository changed except this document.

## 1. #247 — import's author-date derivation resolves by existence, not reachability

**Code.** `internal/verb/import_dates.go:221-233`, `authorDate`:

```go
out, err := exec.CommandContext(ctx,
    "git", "show", "-s", "--format=%aI", sha+"^{commit}").Output()
```

`git show` succeeds on any object the local store holds, reachable or not.
Compare `internal/verify/rules_fs.go:264-270,691-714`: R5 was amended
(`r5-reachable-not-merely-resolvable`, task #237) to require BOTH resolution
(`git cat-file --batch-check`) AND reachability from some ref or HEAD
(`git rev-list --all`), specifically because "a parentless object pointed at
by no ref resolves in the local store... but is gc-eligible" (rules_fs.go:268-270).
`import_dates.go`'s `authorDate` was never given the same treatment.

**Reproduction.** In a scratch repo: committed `HEAD`, then created an
orphan commit as a child of `HEAD` via `git commit-tree` (so it is not an
ancestor of any ref — confirmed absent from `git rev-list --all`). `git show
-s --format=%aI <orphan>^{commit}` exited 0 and printed a date.

**Verdict:** confirmed defect. Same reachability blindness R5 had before
#237, exactly as filed.

**Fix class:** code-only. §6.2 already says "the newest resolvable cited
commit" and does not promise reachability for import; the fix is bringing
`authorDate` in line with R5's now-stricter predicate, which does not
require new spec text — R5's amendment already established that
resolvability is not the property `docs/v0-spec.md` wants for date
derivation. If the owner instead wants the spec to explicitly bind import's
predicate to R5's, that sentence is a light proposal (wording).

**Fix locus:** `internal/verb/import_dates.go:221-233` (`authorDate`) needs a
reachability check alongside the existing `git show`; `internal/verify/rules_fs.go:691-714`
(`gitReachableCommits`) is the existing helper shape to reuse or share
(currently unexported to `internal/verify`, so either the check moves to a
shared location or `import` gets its own `rev-list --all` walk, one per
import run rather than per-object as today's per-object `git show` calls
already are). Test: no existing case covers this (grep of
`docs/v0-test-design.md` shows no TC for `authorDate`/date-reachability); a
new case beside `TestImportGitFirstPriority`
(`internal/verb/import_test.go:154`) exercising an orphan-commit citation is
the pin.

**Size:** small — one function gains one precondition check; the harder part
is deciding whether the reachability walk is shared with R5 or duplicated.

## 2. #263 — post-commit hook: unquoted glob loop pathname-expands the config value

**Code.** `internal/scaffold/templates/hooks/post-commit:19-30`:

```sh
globs=$(selftracked config ls 2>/dev/null | sed -n 's/^production_globs = //p')
...
  for f in $files; do
    for g in $globs; do
      case "$f" in $g) touched_prod=1 ;; esac
    done
```

`for g in $globs` is unquoted: POSIX `/bin/sh` word-splits `$globs` AND
then pathname-expands each resulting word, since it's outside quotes.
`internal/scaffold/testdata/golden/.selftracked/hooks/post-commit` is
byte-identical to the template (`diff` confirms), so the golden carries the
same bug.

**Reproduction (real `/bin/sh`, not the interactive shell — `bash` alone
does not reproduce it since it isn't invoked in `sh` mode).**
`production_globs = internal/**`, working tree with `internal/verb/` already
present: `for g in $globs` expanded `internal/**` to the literal
`internal/verb`. `case "internal/verb/foo.go" in internal/verb)` does not
match (exact-string vs. prefix), so `touched_prod` stayed 0 for a file that
should have matched. End-to-end reproduction with the actual hook script and
a stub `selftracked` on `PATH`, committing to `internal/verb/foo.go` then to
`internal/importer/bar.go` with an untraced message: the second commit's
post-commit printed nothing (bug); after adding `set -f` / `set +f` around
the inner loop, the identical scenario printed the "untraced commit"
warning. The **existing** test
`internal/scaffold/hookscript_test.go:340` ("untraced production commit
warns") does not catch this: it commits only `internal/x.go`, so the
pathname-expanded glob (`internal/x.go`, since `internal` holds one entry)
coincidentally equals the touched file — the false-negative needs a second,
pre-existing entry under the glob's root, which the test fixture never sets
up.

**Verdict:** confirmed defect, reproduced end to end via the real hook
script.

**Correction to the task note's stated fix class.** The note reads "the
spec quotes this script verbatim (section 9)... amendment flow." That is
not what §9 does: `docs/v0-spec.md:3716-3741` prints a verbatim fenced
block only for **pre-commit**; the very next lines
(`docs/v0-spec.md:3743-3751`) describe `post-commit` in narrative prose
with **no** verbatim block, and `docs/v0-spec.md:4744-4749` states this
explicitly ("What it does not compare is `post-commit`: §9 describes that
hook in narrative prose and quotes no verbatim block, so there is nothing to
extract"). The narrative merely says the warning fires when a commit
"touches `meta.production_globs` paths" with no traced reference — it does
not specify or sanction the shell mechanics that break that promise.

**Fix class:** code-only (no spec text changes) — fixing the loop makes the
implementation match the narrative the spec already states; the "quotes it
verbatim" premise for an amendment is factually wrong and the amendment
flow it implies does not apply here.

**Fix locus:** `internal/scaffold/templates/hooks/post-commit:23-29` (`set
-f` / `set +f` around the `for g in $globs` loop, or an `IFS`-only
work-around that still disables pathname expansion — quoting `$g` alone
does not help, since it is `$g` supplying the case *pattern* and that
still needs its glob characters live); the identical change must land in
`internal/scaffold/testdata/golden/.selftracked/hooks/post-commit` since
`internal/scaffold/sync_test.go` and the golden test compare that file to
the template byte-for-byte. Test: extend
`internal/scaffold/hookscript_test.go:326` (`TestGeneratedPostCommitWarnings`)
with a case that pre-creates a second directory under the glob's root
before committing a nested file under it — the exact shape that currently
slips through.

**Size:** small — a two-line shell change plus the golden mirror and one
new subtest.

## 3. #250 — spec calls story DoD "PROMPT.md-enforced"; PROMPT.md states no such rule

**Spec.** `docs/v0-spec.md:1729`: "DoD is a command/invariant, never prose
— an authoring discipline (**PROMPT.md-enforced**), not a schema/verb
gate, since no check distinguishes a command from prose."

**PROMPT.md.** Grepped for `dod`/"definition of done": `PROMPT.md:208` only
lists `--dod D` as an `edit` flag; `PROMPT.md:314` and `:396` mention story
DoD only inside the "one language" and "privacy & publication" sections
(what language it's written in, that it may leak paths). No sentence
anywhere in `PROMPT.md` (checked against the tracked, generated
`internal/scaffold/templates/PROMPT.md` too — same content) states the
"DoD must be a command/invariant, never prose" rule or otherwise teaches
that discipline to an authoring agent.

**Verdict:** confirmed — exactly as filed. The spec's parenthetical
over-claims what the generated onboarding document actually carries.

**Fix class:** light proposal either way — a wording-only fix with two
options and no rule/threshold change: (a) drop "(PROMPT.md-enforced)" from
`docs/v0-spec.md:1729`, or (b) add the missing sentence to
`internal/scaffold/templates/PROMPT.md` (and its golden). Both are
formally an amendment under this repository's non-negotiable 1 (the spec
text changes either way), sized light: at most 4 KB, no code/test change,
a one-line rationale, an owner ratification quote.

**Fix locus:** `docs/v0-spec.md:1729` (drop the parenthetical) or
`internal/scaffold/templates/PROMPT.md` + `internal/scaffold/testdata/golden/PROMPT.md`
(add the discipline sentence, most naturally near `PROMPT.md:314`'s "The
language of what you write" section or a new short subsection). No test
pins prose content in `PROMPT.md` today beyond the golden byte-compare, so
option (b) needs no new test; option (a) needs none either.

**Size:** small — a proposal document plus a one-line edit either way; the
only judgment call is which side gives.

## 4. #251 — duplicate (task, artifact) pair surfaces as the raw UNIQUE driver message

**Code.** `internal/verb/import_insert.go:1376-1398` (`resolveTaskArtifacts`)
builds one `resolvedTaskArtifact{task, artifact, role}` per `artifacts[]`
entry with no duplicate check across entries on the same task.
`internal/verb/import_insert.go:1217-1225` then inserts each into
`task_artifacts` in a plain loop:

```go
for _, a := range arts {
    if _, err := tx.ExecContext(ctx,
        `INSERT INTO task_artifacts (task, artifact, role) VALUES (?, ?, ?)`,
        a.task, a.artifact, a.role); err != nil {
        return err //nolint:wrapcheck // the role CHECK and the PK speak through the mapper
    }
}
```

`internal/schema/ddl.sql:178-186`: `task_artifacts` has `PRIMARY KEY (task,
artifact)` — role is not part of the key, so two `artifacts[]` entries
naming the same path on one task (even with different roles) collide on
insert.

**Reproduction.** Built the CLI (`go build ./cmd/selftracked`), ran `init`
in a scratch git repo, registered `docs/research`, then `import --file
corpus.json --legacy` with one task carrying two `artifacts[]` entries at
the same path (`role: home` and `role: evidence`). Output:

```
{"error":{"code":"constraint","message":"constraint failed: UNIQUE constraint failed: task_artifacts.task, task_artifacts.artifact (1555)"}}
```

— the raw SQLite driver string, not a composed message naming the row,
array index or path, unlike `checkTaskLinkShape`/`checkTaskLinkVocabulary`'s
own refusals (`internal/verb/import_insert.go:1239-1287`), which all name
`tasks[] row N (task %q): artifacts[j] ...`.

**Verdict:** confirmed defect, reproduced end to end against the real
binary.

**Fix class:** code-only, not spec-touching — the note's own read is
correct: the refusal code stays `constraint`, only the message composition
changes.

**Fix locus:** `internal/verb/import_insert.go:1376-1398`
(`resolveTaskArtifacts`) is where a composed pre-check belongs — track
`(task index, resolved artifact id)` pairs seen so far in the loop and
refuse `constraint` with a `taskArrayLocator`-style message (row, bounded
path) on a repeat, before ever reaching the `INSERT`. Test: add a
TC-IMP row and a case beside
`TestImportTaskArtifactExistence`/`TestImportTaskArtifactClearsR13`
(`internal/verb/import_links_artifacts_test.go:84,121`) with two
`artifacts[]` entries at the same path on one task.

**Size:** small — one map/loop addition in one function plus one test.

## 5. #260 — fidelity audit's statistical floor can pass a corpus with a nonzero real defect rate

**Guide, as it reads today.** `docs/migration-guide.md:477-491` (§9, "2.
Sample"): the 20-row/10% floor, the stratification rule, and — already
present — "Twenty is a floor with a known reach: it catches a defect
present in 10% of rows about **88%** of the time, and a clean twenty bounds
the real defect rate near **15%**, not at zero (29 rows would bound it at
10%, 59 at 5%). Raise it if you want a tighter bound."

**History.** `git log` on `docs/migration-guide.md` shows this exact
section — including these numbers — landed in `fbff33b` ("Apply amendment
import-fidelity-is-audited-not-assumed... migration guide gains section 9"),
dated 2026-09-01, i.e. **before** the research document
(`docs/research/2026-09-03-adopter-journey-failure-modes.md:165-189`, dated
2026-09-03) that raised this as candidate C5. The research document's own
citation, "`docs/migration-guide.md:444-446`", is the `## 9.` section
header today; the floor sentence itself is at `docs/migration-guide.md:486-488`
— consistent with the guide having been already in the state the finding
describes when the finding was written, not with the finding describing an
absent statement.

**Verdict:** the first of the note's two candidate fixes — "state the floor
in the guide's DoD" — is **already done**, in full, with the exact
detection-probability numbers the research doc itself would want stated.
What remains true, and is not in dispute, is the second half of the
finding: the one *enforced* command-level gate
(`criteria add <slug> --text '$ test -f <audit-doc>'`,
`docs/migration-guide.md:453-461`) checks the audit document's existence
only, never its content or its sample's honesty — and the guide says so
itself, in the same section ("Nothing lints this guide, so the rest of
this section is discipline you keep, not a gate you pass",
`docs/migration-guide.md:466-467`). That is a **stated, deliberate**
design choice, not a silent gap: `docs/v0-spec.md`'s content-vs-shape
boundary (§10, cited at `docs/v0-spec.md:1341-1352`, the
`import-fidelity-is-audited-not-assumed` amendment) draws this line on
purpose, for the same reason #249 was detached — a statistical or
procedural gate over corpus *content* needs a real corpus to validate
against, which the guide does not have today.

**Fix class:** none needed for the documentation half (done). The
remaining candidate — "scale the sample with corpus size" beyond the
already-stated 20/10% floor, or add a second enforced signal — would be a
**full proposal**: it changes a DoD threshold/rule in
`docs/v0-spec.md`/`docs/migration-guide.md` §9, not wording.

**Fix locus:** if the owner wants to pursue the second candidate:
`docs/migration-guide.md:477-491` (the sample-size rule) and, if it becomes
a runnable criterion, the criterion text pattern at
`docs/migration-guide.md:453-461`.

**Size:** N/A for the confirmed-done half; medium for a scaled-sample rule
if pursued (a spec/guide rule change, not code — no verb reads corpus
content today so no code moves either way).

## 6. #249 — verify advisory rule for imported DONE-with-empty-DoD residue (R20, detached)

**Code.** `internal/verify/install.go:20-21`: `ruleR18 = "R18"`,
`ruleR19 = "R19"` — both already claimed by the `--install` partition
(landed under `verify-gains-an-install-partition-and-the-schema-moves-to-2`,
spec rev 3.132). `grep -rn "R20"` over `internal/` (excluding tests) finds
nothing: the rule the note describes does not exist in the engine, the
schema, or `docs/v0-spec.md`'s rule table.

**Verdict:** the task's own description is accurate and current — this is
not yet built, and the owner ruling quoted in the note (2026-09-04,
DETACHED "an import-round follow-up, to be built when the next real import
round can exercise its red fixture on a real corpus") is the standing
disposition. There is nothing new to reproduce: the finding is "this does
not exist yet," confirmed by its absence.

**Fix class:** full proposal, when picked up — a new advisory rule (R20)
is a new row in `docs/v0-spec.md` §7's rule table plus new §16/test-design
rows; per the guide's own stated need (a red fixture requires "a real
import round... on a real corpus" per the owner ruling), it cannot be
built and pinned honestly against a synthetic fixture alone.

**Fix locus (when unblocked):** a new function beside
`internal/verify/rules_fs.go`'s existing R-rules (data-shape, pure SQL
over `stories`/`worklog`, per §7's advisory table) counting DONE stories
with empty `dod` and DONE stories whose worklog rows are all `legacy:`
commits; wired into `advisoryRules` (`internal/verify/verify.go:82-88`)
alongside R10/R13/R15/R16; a red fixture in
`internal/verify/verify_test.go`'s `TestRuleFixtureCoverage` fixture map
(`internal/verify/verify_test.go:1353` onward) is mandatory per the
project's own "every rule ships with one" rule.

**Size:** medium — new rule, new fixture, new spec/test-design rows — but
correctly gated on an external precondition (a real corpus) the project
does not control today, so "small first step, blocked on data" more than
"large."

## 7. #267 — the meta-gate over verify's rule severities is partition-blind after the --install partition

**Live source of truth.** `internal/verify/verify.go:82-92`:

```go
var advisoryRules = map[string][]Partition{
    "R10": {Full, Fast, Install},
    "R11": {Full, Fast},
    ...
}
```

R11 is the one rule whose advisory-ness is partition-dependent (advisory
in Full/Fast, red in Install — absent from the Install list, per §7's own
statement quoted at `docs/v0-spec.md:2929`).

**The meta-gate's hand side.** `internal/verify/verify_test.go:1372`:
`advisory := map[string]bool{"R10": true, "R11": true, "R13": true,
"R15": true, "R16": true}` — a **flat** map with no partition dimension at
all: R11 reads simply "advisory," full stop.

**The parser side.** `internal/verify/declared_rules_test.go:150-193`
(`declaredAdvisoryRules`) walks `advisoryRules`'s AST, and — despite
correctly parsing and validating each rule's **partition list**
(`parts.Elts`, checked against `declPartitions` at line 179) — throws that
information away at line 183: `set[id] = true`. The function's return type
is `[]string`, a bare rule-id set.

**The comparison.** `internal/verify/verify_test.go:1568-1590` compares
`declaredAdvisory` (rule-id list) against `testAdvisory` (keys of the flat
`advisory` map) by **count and set membership only** — never by partition.
Confirmed by reading: neither side of the comparison touches a `Partition`
value anywhere after parsing/building it. `TestRuleFixtureCoverage`
(`internal/verify/verify_test.go:1364-1421`) also only ever runs R11's
fixture under one partition (whatever `fx.partition` names — `Full` by
default per the `ruleFixture.partition` doc comment,
`internal/verify/verify_test.go:1343-1349`), so the Install-specific
severity is exercised by neither the fixture nor the meta-gate; the task's
own note is correct that `TC-HOOKS-58` (`install_test.go`) covers the
*behaviour* but not this *gate*.

**Consequence, reasoned rather than run** (no source file was mutated to
demonstrate it, per this probe's read-only constraint): if `advisoryRules`
regressed so that R11 also carried `Install` in its list (silently making
it advisory in the one partition where §7 requires it red), or dropped
`Full`/`Fast` (making it red everywhere), `TestRuleFixtureCoverage` would
still pass — `declaredAdvisoryRules` returns the same rule-id set either
way (R11 is still a key with a non-empty partition list), and the flat
`advisory` map still says `"R11": true`. The count and both-directions
membership check `docs/v0-test-design.md:4002`'s row promises for
`TC-OBS-146` would report agreement where none of substance exists.

**Also found:** `docs/v0-test-design.md:4002`'s TC-OBS-146 row text is
stale — it still describes the pre-partition shape ("an entry whose value
is not the identifier `true`"), which does not match today's
`map[string][]Partition` (a composite-literal slice value, not the
identifier `true`). The row's prose has not been updated since the R11
partition amendment landed, even though the code and test it describes
have.

**Verdict:** confirmed defect, established by direct reading of both
comparison sites — the partition information is parsed, validated, and
then discarded before any comparison happens.

**Fix class:** code-only (no `docs/v0-spec.md` change — §7's rule table
already correctly states R11's partition dependence); a test-design row
correction (`docs/v0-test-design.md:4002`) rides the same change to
describe the corrected shape and the partition-aware promise, per this
repository's own convention that a test-design change accompanies the
code it describes.

**Fix locus:** `internal/verify/declared_rules_test.go:150-193`
(`declaredAdvisoryRules`) needs to return partition-keyed data (e.g.
`map[string][]Partition` or a sorted `map[string]string` of rule→joined
partitions) instead of a bare `[]string`;
`internal/verify/verify_test.go:1372`'s `advisory` map needs the same
shape, and the comparison at `internal/verify/verify_test.go:1568-1590`
needs to walk partitions, not just ids. `docs/v0-test-design.md:4002`
(TC-OBS-146 row) needs its "value is not the identifier `true`" language
replaced with the composite-literal/partition-list shape and an explicit
statement that per-partition membership is compared, not merely rule-id
membership.

**Size:** medium — two test files change shape together (the AST walker
and its comparison target), plus one test-design row; no production code
changes (`internal/verify/verify.go`'s `advisoryRules` is already correct
and is the thing the gate should have been protecting).

## 8. #272 — edit --note silently replaces the task note instead of appending

**Code.** `internal/verb/tasks.go:1795-1798` (`editSet`):

```go
if note != "" && note != cur.Note {
    set, args = append(set, "status_note = ?"), append(args, note)
    changes = append(changes, fmt.Sprintf("note: %s→%s", bounded(cur.Note), bounded(note)))
}
```

A plain `UPDATE tasks SET status_note = ?` — the old value is not appended,
only replaced, and the sole surviving trace is the `events` row's `detail`
text, which is **bounded to 40 runes each side**
(`internal/verb/tasks.go:1409`, `editPrefix = 40`, applied via `bounded()`
at `internal/verb/tasks.go:1427-1434`). `internal/verb/tasks.go:1736-1757`
(`validateEdit`) confirms the only guard is against a **blank**-overwrite
(`refuseBlankOverwrite(flagNoteArg, note)`, line 1747) — there is no guard
against replacing a non-empty note with different non-empty text, and no
`--append-note` alternative exists anywhere in `editFields`
(`internal/verb/tasks.go:1471-1474`).

**Verdict: spec-sanctioned, not a defect** — the behaviour the task
observed is exactly what `docs/v0-spec.md` documents by design, at three
points:
- `docs/v0-spec.md:2288-2294` (§5.9, the `--note` design note):
  "`status_note` is a single overwritten column and the trail is where a
  superseded note survives" — stated in general, for every verb that
  writes `--note`, not only `edit`.
- `docs/v0-spec.md:2711` (`edit`'s own row): "Corrections/re-homing;
  old→new **logged**" — i.e. the spec's own contract for `edit` is that
  the *old* value is captured only in the logged old→new pair, never kept
  in the live column, and that this applies uniformly to every `edit`
  field ("the §5.9 `detail` convention that branch's other three fields
  already keep").
- The 40-rune bound on that logged old→new pair is not special-cased for
  `--note`: `editPrefix`/`bounded()` (`internal/verb/tasks.go:1409-1434`)
  is applied identically to `title`, `note`, `goal`, `dod`, `consumes`,
  `produces` — the spec's edit row treats the field bound as one
  convention, not a per-field choice made unsafely for notes alone.

  So the loss the task observed (having to restore from dump history) is a
  real, reproducible property of the documented design — a superseded note
  longer than 40 runes is not fully recoverable from the events trail,
  only from git history of `dump.sql` — but it is not a *deviation* from
  `docs/v0-spec.md`; it is what `docs/v0-spec.md` says happens.

**What is a legitimate, undecided product question** (not itself a defect):
whether the operator should get a **warning** or an **append mode** at the
CLI surface, given how costly the current design's failure mode already
proved in practice (two notes actually lost, per the task's own report).
This is the fork the task should carry forward, since the current spec
text does not resolve it either way.

**Fix class, depending on which candidate the owner picks:**
- **A stderr warning printed before the overwrite** (echoing the current
  note when it is non-empty) is additive CLI-surface behaviour the spec
  does not currently forbid or specify either way — closest to
  documentation-only/code-only: it changes no logged data, no schema, no
  event shape, only what `edit --note` prints; the help text
  (`internal/verb/tasks.go:1447-1452`'s `Usage` string and the
  `"new status note (tasks)"` flag description) should also be reworded to
  state the replace semantics regardless of which candidate is chosen, per
  the note's own closing line — that part is documentation-only.
- **An `--append-note` flag** is a new flag with new grammar and a new
  `edit` semantics clause — a **full proposal**: it adds to
  `docs/v0-spec.md:2711`'s `edit` row and to `editFields`'s flag set, and
  needs a decision on whether the appended form still respects the 40-rune
  event bound, whether it changes `status_note`'s column semantics
  (single value vs. accumulating text), and how it interacts with
  `refuseBlankOverwrite`.

**Fix locus:** `internal/verb/tasks.go:1795-1798` (`editSet`, if an append
mode is chosen), `internal/verb/tasks.go:1736-1757` (`validateEdit`, for
either the warning or a new flag's validation), `internal/verb/tasks.go:1447-1452`
(`editVerb`'s `Usage`/flag help text, for the documentation-only half
either way). Test: a case beside the existing `edit` tests asserting the
new stderr line or the new flag's SQL effect.

**Size:** small for the warning + help text; medium for `--append-note`
(new flag, new spec clause, a design decision on how it interacts with the
bound and with `status_note`'s single-column design).

## Summary

| Task | Verdict | Fix class | Size |
|---|---|---|---|
| #247 | Confirmed defect (reproduced) | Code-only | Small |
| #263 | Confirmed defect (reproduced end to end); task's "spec quotes it verbatim" premise is factually wrong | Code-only (template + golden) | Small |
| #250 | Confirmed defect | Light proposal (either side) | Small |
| #251 | Confirmed defect (reproduced against the real binary) | Code-only | Small |
| #260 | Half already fixed (guide states the floor plainly, since 2026-09-01); remaining half is a stated, deliberate tradeoff, not a defect | None needed now; full proposal only if the owner wants a stronger gate | N/A / Medium if pursued |
| #249 | Confirmed absent from the engine, as described; owner already detached it | Full proposal, blocked on a real corpus | Medium |
| #267 | Confirmed defect (established by reading both comparison sites) | Code-only + a test-design row correction | Medium |
| #272 | Spec-sanctioned (matches documented design); the real question is an unresolved product/UX fork | None for current behavior; light (warning+docs) or full (`--append-note`) depending on the owner's choice | Small / Medium |

**Suggested order:** #251, #251-adjacent #263 and #247 first (all three are
small, confirmed, code-only, and each already has a near-miss test to
extend); #250 next (smallest possible proposal); #267 after those, since
its fix touches two test files that need to agree on a new shape; #272 last
among the "act now" items, pending the owner's warning-vs-append choice;
#260 and #249 need no action today beyond noting #260's first half is
already done and #249 stays parked on a real corpus.
