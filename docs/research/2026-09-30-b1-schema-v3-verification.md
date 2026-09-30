# B1 of the schema-version-3 bump: independent verification

Date: 2026-09-30. Object: the uncommitted working tree over HEAD 9fb7e53
carrying batch B1 of task #344 (proposals `tasks-carry-their-story`,
`criteria-carry-their-commits`, `stories-link-their-artifacts`, and the
parts of `link-and-show-take-a-story-reference` B1's code reaches). A
fresh-context read-only verifier checked it against the task statement, the
four proposals and `docs/v0-spec.md`. Its report is kept below verbatim;
the adjudication follows it.

## Verifier report (verbatim)

```
§1 VERDICT: no (FAIL): BLOCKER 0 · MAJOR 3 · MINOR 9

§2 FINDINGS, most severe first
V-1 · MAJOR · internal/rules/r17.go:51,81-89 · scope: in. R17 does not scan `tasks.story` or any column of `story_artifacts`, although the #344 note says "R17 column lists" are done.
      evidence: r17.go:51 says "textScans covers every TEXT column of §5's schema". The tasks entry (81-89) lists title, status, status_note, parked, epic, created_at, updated_at and has no `story`. `grep -rln story_artifacts internal/rules internal/verify` finds no file. Spec docs/v0-spec.md:3336 (R17) requires that "every text column holds valid UTF-8" and that the story id matches `S<decimal>`.
      fix: add `{name:"story"}` to the tasks scan (story-id ident), and add a `story_artifacts` scan over epic, story, role and note.
V-2 · MAJOR · internal/verb/tasks_show.go:175-202 · scope: ruling. `show epic:SLUG` prints no `  commits:` line, but spec §6.2 says it does. A test pins the opposite behaviour, and its comment misstates the spec.
      evidence: docs/v0-spec.md:3116: "`epic show` and `show epic:SLUG` print `  commits: <value>` under the criterion line when the column is non-empty". `showEpic` prints only the header and artifacts. internal/cli/testdata/criteria-commits.txtar:46-51 asserts `! stdout 'commits:'` and claims "§6.2's `show` row names the header and the linked artifacts alone". TC-EPIC-179 (docs/v0-test-design.md:1813) pins the same reading. The premise of proposal 2 is false: criteria-carry-their-commits/proposal.md:280-282 says "`show epic:SLUG` shares this reader", but it shares only `epicHeader`. The #344 note does not list this among its readings.
      fix: the owner rules between an amendment that drops `show epic:SLUG` from :3116 and code that prints criterion lines on `show epic:SLUG`.
V-3 · MAJOR · internal/verb/tasks_edit.go:537-549 · scope: ruling. The code lands a refusal the spec does not state (`--epic` alone on a task that carries a story), and no change proposal exists for it.
      evidence: spec :3112 names only "`--story SID` re-homes…" and "`--detach` clears the story with the epic". `grep -n "kept story\|epic alone" docs/v0-spec.md` and a grep of openspec/ return nothing. The #344 note itself says "spec gap - needs an amendment". .claude/CLAUDE.md non-negotiable 1 requires the proposal to exist before the deviating code merges. TC-TASK-209 (test-design :2489) pins the refusal.
      fix: draft the proposal (or get a ruling) before B1's commit, or hold the refusal out of B1.
V-4 · MINOR · PROMPT.md:421 (all three copies). Proposal 6 Edit 6(b2) is unapplied, so the privacy list still names the dropped `consumes/produces`, and the deferral is recorded nowhere.
      evidence: `grep -nF consumes/produces PROMPT.md` → 421. The Before of (b2) needs "artifact-link notes", which proposal 3's Edit 4b adds (link-carries-a-note/proposal.md:172-183), so the chain forces the deferral. The #344 note's REMAINING list still says "proposal 6 Edits 6 and 7".
      fix: record in #344 that 6(b2) rides with proposal 3's Edit 4b in B2.
V-5 · MINOR · docs/v0-test-design.md:1812 (TC-EPIC-178) · scope: ruling. Keeping `--consumes`/`--produces` declared follows the spec but contradicts proposal 6's code and test obligations, and nothing reconciles the two texts.
      evidence: spec :3112 says "either flag is now the foreign-flag `usage` refusal" and gives the example message "`--goal/--dod/--consumes/--produces do not apply to a task`". link-and-show-take-a-story-reference/proposal.md:332-333 says the flags "leave the flag set", and :349-350 says "the two flags leave the story's and the epic's foreign sets and the task's given set". The amended TC-EPIC-178 does the opposite of :349-350.
      fix: correct proposal 6's obligations in the later round (the spec wins).
V-6 · MINOR · internal/verb/tasks_edit.go:422-424. The refusal of `--story` together with `--detach` is unstated in the spec and is missing from the #344 readings list.
      evidence: the spec signature `[--epic SLUG\|--detach] [--story SID]` (:3112) does not make the two exclusive. A grep for a story "mutually exclusive" clause in the spec returns nothing.
      fix: add it to the readings sent to the owner.
V-7 · MINOR · internal/verb/criteria.go:276-297 · scope: in. Proposal 2's obligation that `lookupCriterion`/`storedCriterion` carry `commits` is not met.
      evidence: the SELECT is still `criterion, met, evidence`, and the struct has no commits field. criteria-carry-their-commits/proposal.md:273-276 requires both. A row with met=0, evidence='' and commits≠'' (reachable only via `load --force`) loses its range with no note in the event.
      fix: select the column, or record why the event note does not need it.
V-8 · MINOR · internal/load/steps_v2.go:146 · scope: ruling. T_2 tests for an exactly empty `dod`, but proposal 5 says "a blank `dod` receives the line alone".
      evidence: `if dod == ""`; stories-link-their-artifacts/proposal.md:51. A whitespace-only `dod` becomes `"   --- inputs: …"`.
      fix: decide whether "blank" means empty or §6.1-blank, and align the code or the wording.
V-9 · MINOR · docs/v0-test-design.md:2486,2487,1977. Three row claims are not asserted by any test.
      evidence: TC-TASK-206 "the dump's `tasks` row carrying the pair": task-story.txtar checks `show` and the column header only, never the row. TC-TASK-207 "a story the … given epic does not hold → not-found": only the stored-epic leg (`edit 2 --story S9`) is run. TC-CRIT-91 "the value bounded per §5.9": no over-long `--commits` value is tested.
      fix: add the three assertions.
V-10 · MINOR · docs/v0-test-design.md:4589 vs test/surface/surface_test.go:864-871. TC-REG-30 drops `--consumes`/`--produces`, but the test still asserts "--consumes carries no text" and "--produces carries no text" on the story reference. Row and test have drifted apart; the text screen also runs before the foreign-flag refusal that :3112 names.
      fix: align the row and the test.
V-11 · MINOR · internal/cli/help.go:421-424. The RANGE gloss still says "story done checks its shape only"; `criteria met --commits` now checks the shape too.
      fix: name both doors.
V-12 · MINOR · internal/verb/tasks.go:38. A stale comment: "as storyFields already spells dod/consumes/produces" (storyFields now holds `dod` alone).
      fix: reword.

§3 CHECKS
1 PASS: `cmp PROMPT.md internal/scaffold/templates/PROMPT.md` exit 0. `cmp PROMPT.md …/golden/PROMPT.md` exit 0. `go test ./...` exit 0 (all packages ok). `python3 scripts/check-test-design.py` exit 0 ("OK: 1911 cases, 29 prefixes"; also with `--manifest` exit 0). `make check-copies check-doc-links` exit 0.
  grep -F on PROMPT.md: the After text is present exactly once for each of P1 8(a)(b)(c), P2 6 and 6b, and P6 6(c) and 7. Before text absent (0) for 8(a), `[--consumes C]`, P2 6, P2 6b, and 6(c)'s "`consumes` /". P6 6(b2) is not applied (V-4).
  `git status --porcelain`: 68 entries (61 M plus the 7 untracked paths the brief names); none unaccounted for; unchanged after `go test`.
2 FAIL (V-1, V-2, V-7).
  PASS: ddl.sql matches the spec mirror byte for byte for tasks, stories, story_artifacts and the role comment (diff of spans empty). The one difference, epic_criteria's commits comment, is prescribed by P2 Edits 1 and 2.
  PASS: ddl_v2.sql == `git show HEAD:internal/schema/ddl.sql` (cmp 0), and tablesV2 == the expectedColumns at HEAD.
  PASS: Version and stampSQL are 3. The parse and serialize column lists are correct, with story_artifacts after epic_artifacts.
  PASS: T_2 does tasks.story NULL after epic, commits '' last, and the dod fold in the order inputs then outputs.
  PASS: create/edit `--story` (shape, needs-an-epic, not-found, event `story: old→new`); `--detach` clears both columns; show token and key are conditional.
  PASS: `criteria met --commits` is gated by checkCommitsShape, and the event appends `; commits: <bounded>`. `criteria edit` resets commits. `criteria check` and close_conditions.go are untouched (not in the diff).
  PASS: the importer, the story branch of edit/show, and the help texts.
3 Readings:
  (1) Proposal 7's DDL comment pulled into B1: FORCED. ddl.sql:5-6 ("Editing it is a schema version change"); spec :2496 carries it; r13-watches…/proposal.md:9 and :51-53. Side effect: the comment describes R13 and `create --home` behaviour this binary lacks (rules_fs.go:579-585) until B-later.
  (2) consumes/produces kept declared: FORCED by spec :3112 (see V-5).
  (3) Refusing `--epic` alone: spec SILENT (V-3).
  (4) JSON commits appended to the composed line: spec silent for criteria, and consistent with :3115 ("the section's composed line is what `--json` carries").
  (5) `show epic:SLUG` prints no commits line: spec FORBIDS this reading (:3116, V-2).
4 FAIL (V-9, V-10). PASS for TC-TASK-208/209, TC-OBS-165, TC-CRIT-90/92/93, TC-EPIC-179's text and JSON legs, TC-MIG-16 (steps_v2_test.go), TC-STORY-97 and TC-OBS-115/116/119 (TC-OBS-115 txtar), TC-STORY-113 (render_escape_test.go) and TC-EPIC-178 (surface_test.go). Every test-design bullet of proposals 1, 2 and 5, and every row proposal 6 names, has a row.
5 PASS: v2/old.sql S1 (both values, empty dod) → 'inputs: docs/research/in.md; outputs: docs/research/out.md'. S2 (produces only, dod '$ make gates') → '$ make gates --- outputs: a report'. S3 (neither) is unchanged. No story_artifacts rows. Tasks carry story NULL and criteria carry commits ''. v1/expected-v3.sql follows the same rules.

§4 UNCOVERED
- Proposal 6's link/unlink/show door for stories and the per-story artifacts in `epic show` (outside B1 by the brief).
- `blocked` in show story (proposal 4).

RESULT: fail
MINOR: 9
DEVIATIONS: 1 — TC-STORY-11: no test for the amended row was found by a grep of the tests for the STATE.md/`--dod` pair; not traced further (budget).
GATES: cmp PROMPT.md templates=0; cmp PROMPT.md golden=0; go test ./...=0; check-test-design.py=0 (with --manifest=0); make check-copies check-doc-links=0. Not run: make gates or binaries (both rebuild bin/strk).
```
## Adjudication

Refute-by-default, by the session that made the change. Forks were
researched in separate agents and each recommendation was attacked by a
further agent before it was taken, on the owner's word of 2026-09-30.

| Finding | Disposition |
|---|---|
| V-1 | Fixed: `internal/rules/r17.go` scans `tasks.story` and the four text columns of `story_artifacts`, each plain as `worklog.story` and `epic_artifacts.epic` are (the identifier shape is judged on `stories.id`, the referenced row). New `internal/rules/r17_coverage_test.go` compares the scans with every TEXT column of the built schema in both directions; it fails when `story` is taken out. |
| V-2 | Spec corrected, code unchanged: amendment `show-epic-prints-no-criterion-line` (spec 3.159). Research: `docs/research/2026-09-30-b1-fork-show-epic-commits.md`; the attack found no better option. |
| V-3 | Spec states the refusal, code unchanged: amendment `moving-the-epic-never-carries-the-story` (spec 3.160, `PROMPT.md` in three copies). Research: `docs/research/2026-09-30-b1-fork-edit-home-flags.md`; the attack upheld refusal and corrected one of its reasons. |
| V-4 | Accepted as a deferral: proposal 6 Edit 6(b2)'s Before exists only after proposal 3's Edit 4b, which is batch B2; recorded on #344 with the B1 commit. |
| V-5 | No change in B1: the spec's `edit` row (the flags stay as the foreign-flag refusal) is authoritative over proposal 6's code obligations; the contradiction in that proposal is recorded on #344 for the later round. |
| V-6 | Stated in the spec by the same amendment as V-3. |
| V-7 | No change: the spec fixes the two texts of the `criteria edit` event's parenthesis (`docs/v0-spec.md`, the `criteria` row: `(was met; evidence cleared)`, `(evidence cleared)`), so naming `commits` there would be a deviation; a row with only `commits` set is reachable only through `load --force`. Recorded on #344 with the B1 commit as a reading for the later round. |
| V-8 | No change: "blank" read as the empty string. Research: `docs/research/2026-09-30-b1-fork-blank-dod-fold.md` (no whitespace-only `dod` in this tracker; §6.1's trimmed blank is a flag-door rule). A test case pins the reading. |
| V-9 | Fixed: `task-story.txtar` asserts the stored pair in the dump row and the given-epic `not-found` leg; `criteria-commits.txtar` asserts a value past the 40-rune bound stored whole and cut in the event. |
| V-10 | Fixed: the two blank-flag cases on a story reference leave `test/surface/surface_test.go`, matching `TC-REG-30`. |
| V-11 | Fixed: the `RANGE` gloss in `internal/cli/help.go` names both shape-checking doors and says `verify` checks worklog rows. |
| V-12 | Fixed: the comment in `internal/verb/tasks.go`. |

## Second pass (verbatim)

A fresh verifier re-checked the tree after the fixes above and the two new
amendments.

```
§1 VERDICT: no (FAIL): BLOCKER 0 · MAJOR 1 · MINOR 5

§2 FINDINGS, most severe first
V-1 · MAJOR · docs/research/2026-09-30-b1-schema-v3-verification.md:92,95 · scope: in. The adjudication says first-pass V-4 and V-7 are "recorded on #344". Neither is recorded there.
      evidence: `strk log '#344'` shows the last write is event 2030, 2026-09-30T22:45:32Z (the note as of HEAD 9fb7e53). `strk show '#344'` says nothing about proposal 6 Edit 6(b2) being deferred to B2, and nothing about the lookupCriterion/storedCriterion reading. The note's REMAINING still lists "proposal 6 Edits 6 and 7" and still says "--epic alone on a task carrying a story refused usage (spec gap - needs an amendment)". V-5's contradiction is recorded ("against proposal 6's 'leave the flag set'").
      fix: record the 6(b2) deferral and the V-7 reading on #344, or change the two table rows to say they are pending.
V-2 · MINOR · internal/cli/testdata/task-story.txtar:76-78,87-89 · scope: in. Two test-design rows claim more than the tests assert. TC-TASK-209 (docs/v0-test-design.md:2489) says the message names both spellings (`--epic SLUG --story SID`, `--detach`), but the test checks only `stderr 'carries story S1 of epic'`. TC-TASK-208 (:2488) says "nothing written" for `--story S1 --detach`, and no dump cmp asserts it.
      evidence: `grep -rn -e 'clear both' -e 'move it with' --include='*.go' --include='*.txtar' .` finds only internal/verb/tasks_edit.go.
      fix: add `stderr` lines for both spellings, and a `cmp` of the dump around the `--story --detach` refusal.
V-3 · MINOR · openspec/changes/show-epic-prints-no-criterion-line/proposal.md:9,12-13,27 and openspec/changes/moving-the-epic-never-carries-the-story/proposal.md:12,37 · scope: in. The proposals cite spec lines by their HEAD numbers without marking them as HEAD-anchored. The proposals' own 7 revision-history lines move those rows: the criteria row 3116→3123, the show row 3106→3113, the epic row 3115→3122, the edit row 3112→3119.
      evidence: `grep -n` on the tree gives the `edit` row at 3119 and the `criteria` row at 3123. On `git show HEAD:docs/v0-spec.md` they are at 3112 and 3116. :757 is unaffected.
      fix: cite the post-apply lines, or mark the citations as HEAD 9fb7e53.
V-4 · MINOR · internal/rules/r17.go:339 · scope: in. A comment is stale after the V-1 fix. It says "a NULL column — `tasks.epic` is the only text one —", but `tasks.story` is now a nullable TEXT column (internal/schema/ddl.sql:86 `story TEXT,`) and is scanned at r17.go:86.
      fix: name both nullable columns.
V-5 · MINOR · internal/verb/tasks_edit.go:530-536 · scope: in. The screenStoryEdit comment still says §6.2 gives "no outcome for moving the epic under a kept story id". Spec rev 3.160 now states that outcome (docs/v0-spec.md:3119, amendment `moving-the-epic-never-carries-the-story`).
      fix: cite the amendment instead of the gap.
V-6 · MINOR · docs/v0-spec.md:1849,1852 · scope: in. The new revision-history lines are 110 and 113 characters long. The rest of the paragraph wraps at about 72 (for example lines 1846-1848 and 1850-1851 are 71-74). This comes from joining the After block at the "→ this revision." seam without re-wrapping.
      fix: re-wrap the two lines.

§3 CHECKS
1 Deterministic: PASS.
  `go test ./...` exit 0, all packages ok.
  `python3 scripts/check-test-design.py` exit 0; class totals 175+1683+53 = 1911.
  `make check-copies check-doc-links` exit 0.
  `cmp PROMPT.md internal/scaffold/templates/PROMPT.md` exit 0. `cmp PROMPT.md internal/scaffold/testdata/golden/PROMPT.md` exit 0.
  `wc -c`: show-epic proposal 3240 bytes, moving-the-epic proposal 4762 bytes. Both are declared full and are under 16384.
  Spec diff: `git diff HEAD --stat` gives 11 insertions and 4 deletions in 3 hunks. The word-diff shows only the Status change 3.158→3.160, the two rev-history entries (3.159, 3.160), the edit-row insertion (moving Edit 1) and the criteria-row rewrite (show-epic Edit 1). Nothing else changed.
  `git status --porcelain` lists 76 entries before and after `go test`.
2 First-pass findings V-1..V-12:
  V-1 resolved. r17.go scans `tasks.story` and story_artifacts' epic/story/role/note. This is plain, like worklog.story (:106) and epic_artifacts.epic. The story-id shape is judged on stories.id (:98) through the (epic, story) foreign key. r17_coverage_test.go:44-57 checks both directions over the built schema's `pragma_table_info` TEXT columns. The DDL has 51 `TEXT` and no lowercase column types. Residue: V-4 above.
  V-2 resolved. Amendment applied. showEpic (tasks_show.go:175-203) never reads epic_criteria. criteria-commits.txtar:46-51 now cites the amendment.
  V-3 resolved. The spec now states the refusal and the code matches it: tasks_edit.go:545-551 refuses `usage` inside the transaction, before the UPDATE; task-story.txtar:79-80 shows the row unchanged. Residue: V-2 and V-5 above.
  V-4 disposition disputed. The deferral is valid: `grep -nF consumes/produces PROMPT.md` still hits line 423. But the claim that it is recorded on #344 is false (V-1 above).
  V-5 resolved (no change). The reason holds: the spec edit row's example message is "`--goal/--dod/--consumes/--produces do not apply to a task`", and #344 records the conflict with proposal 6.
  V-6 resolved. Spec :3119 states `--story` beside `--detach` is a `usage` refusal; the code is at tasks_edit.go:422-424.
  V-7 disposition partly disputed. The reason holds: spec :3123 fixes the two texts, `(was met; evidence cleared)` and `(evidence cleared)`. But "Recorded on #344" is false (V-1 above).
  V-8 resolved (no change). The reason holds. §6.1 (spec :2853-2858) says the blank rule "is a **flag-door** rule and stands nowhere else". steps_v2_test.go:26-29 pins the reading: `"  "` becomes `"   --- inputs: C"`.
  V-9 resolved. task-story.txtar:22 checks the dump row; task-story.txtar:67-69 covers the given-epic not-found case; criteria-commits.txtar:65-70 checks the 40-rune bound.
  V-10 resolved. The two story-reference blank cases are removed from surface_test.go, matching TC-REG-30. The text screen still runs before the foreign-flag screen (tasks_edit.go:139-150). That order is pre-existing and shared with `--goal` on a task, so I did not raise it.
  V-11 resolved. help.go:421-423 matches spec :3123 ("R5 does **not** read this column").
  V-12 resolved. tasks.go:38 now reads "as storyFields already spells dod."
3 The two new amendments: PASS, apart from V-3 above.
  - Before blocks at HEAD: `grep -cF` finds show-epic Edit 1's Before once at HEAD and 0 times in the tree. "and clearing the story alone has no flag in v0." occurs once at HEAD and once in the tree. "→ this revision." occurs once in each.
  - moving Edit 2's Before is line 3 of tasks-carry-their-story Edit 8(c)'s After.
  - After blocks: each Edit 1 After is found once in the tree by `grep -cF -f`. moving Edit 2's After is at PROMPT.md:226-228, and the three PROMPT.md copies are identical.
  - Four parts: both proposals have Rationale, Inline delta, Status (size class and tier: MEDIUM, "round replaced by the sweep of rule (a)") and a dated Ratification.
  - Code agreement: the spec text matches screenEditHome/screenStoryEdit and showEpic.
  - Citations: tasks-carry-their-story/proposal.md:44-47 ("re-homing travels `--epic SLUG --story SID`") resolves, as does criteria-carry-their-commits/proposal.md:281-282.
4 Consistency with the rest: PASS, apart from V-2, V-4 and V-5 above.
  - The rows for TC-TASK-206..209, TC-EPIC-179 and TC-MIG-16 match the code and tests.
  - The revision-93 entry of docs/v0-test-design.md names the new amendment for TC-TASK-206..209.
  - No other spec, PROMPT.md or help text claims `show epic:SLUG` prints criteria: I grepped for `show epic:` there. The only such claim left is the closed criteria-carry-their-commits proposal's premise at :281.

§4 UNCOVERED
- The fork research documents (show-epic-commits, edit-home-flags): read only as far as the proposals cite them; their own citations were not swept.

RESULT: fail
MINOR: 5
DEVIATIONS: 0 — none
GATES: go test ./...=0; check-test-design.py=0; make check-copies check-doc-links=0; cmp PROMPT.md templates=0; cmp PROMPT.md golden=0; wc -c 3240/4762 (cap 16384). Not run: make gates or binaries, or any build writing bin/strk.
```

### Second-pass adjudication

All six accepted and fixed in the tree: V-1 by rewording the two rows
to say the record is written on #344 with the B1 commit (tracker verbs
run just before the commit they belong to); V-2 by the two `stderr`
lines and a dump `cmp` in `task-story.txtar`; V-3 by stating in each
proposal that its line numbers are those before the change; V-4 and V-5
by the two comments; V-6 by re-wrapping the two lines.
