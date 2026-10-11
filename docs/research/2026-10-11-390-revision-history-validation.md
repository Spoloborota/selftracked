# #390 validation: does moving the spec's revision history fix stale citations?

Date 2026-10-11. Repository HEAD 564dcb9. Validates docs/research/2026-10-10-390-revision-history-placement-options.md. All experiments ran on throwaway copies (a `git archive HEAD` extract, re-initialised as its own git repo so the gates can run); the real repository was only read.

## 1 Answer

- The history position is a real cause of citation drift but a minor one in absolute terms. Today every spec commit moves 100% of body line numbers (every commit adds a history entry); with the history at the end, a commit moves about 40% of them (only those below a body edit). Over the last 40 spec commits (8 days, 2026-10-03 to 2026-10-10) 0% of body lines kept their number under today's layout and about 10% would under option B. Body edits would have broken 90% anyway.
- Living files barely cite by line: 8 line cites against 6,812 `§N` cites. The 1,832 line cites that exist sit in frozen research documents and proposals, which the gate exempts and which are snapshots by design. So a move repairs little of what actually hurts.
- Option B (history to the end) is safe to apply: with the history block moved on a copy, `check-citations.py`, `check-doc-links.sh`, five other gates and the full `go test ./...` all pass, as on the unmodified copy. Option C (separate file) breaks two gates (`check-citations.py`, `check-binary-name.sh`) and changes the meaning of a third's fixture case.
- Agents do not read the top of the spec: of 423 `Read` calls on it in 2,204 transcripts, 3 had no offset (limit 20 or 30) and 20 started at line 16 or below; the main access is grep (1,215 commands) and sed ranges (3,592). A move changes the token cost of almost none of this.
- Recommendation (section 5): B is cheap and harmless but its benefit is modest; the problem is better attacked by the citation convention. The choice between "B plus nothing", "B plus a convention" and "A plus a convention" is the owner's.

## 2 Measured harm today

2.1 Per-commit body drift (script run read-only against `git log`/`git diff -U0`; method: for each of the last 40 commits touching docs/v0-spec.md, each body line of the parent is classified by whether hunks above it, in the history range or in the body range, changed its line number).
- 40 commits, 7093c96 (2026-10-10) back to 1eabe33 (2026-10-03). Body size 4,102-4,337 lines each. Total 169,602 body-line instances: 101,152 moved by history growth only, 68,450 by history plus body edits, 0 by body edits only, 0 unmoved. So 100% moved, and only 40.4% (median per commit 42%) would have moved without the history in front.
- 10 of the 40 commits are pure-history commits (no body hunk with a line shift): under B they would shift nothing.
- Chained over all 40 commits (hunk-following per line, edited lines dropped): of 4,102 body lines at the start, 3,811 survived unedited, 0 sat at the same number; counterfactual with history hunks ignored: 3,770 survived, 412 (10%) at the same number.
- Reading: B cuts the per-commit shift from every line to roughly two in five; it does not stop drift. The citation lifetime goes from "dead on the next commit" to "dead within a few commits".

2.2 Live evidence that body edits alone kill line cites quickly: openspec/changes/the-hook-prints-the-contract-sections/proposal.md (last commit 1c32b1d, 2026-10-09) cites `docs/v0-spec.md:4011-4020`. At 1c32b1d^ line 4011 read "1. The DDL block must **byte-equal the compiled-in canonical DDL** for the"; at HEAD line 4011 reads "  working tree, not a decision to keep it. A missing". Nine spec commits lie between (`git log --oneline 1c32b1d..HEAD -- docs/v0-spec.md | wc -l` gave 9; observed with `git show 1c32b1d^:docs/v0-spec.md | sed -n 4011p` against `sed -n 4011p docs/v0-spec.md`).

2.3 Where line cites live (`git grep -cE 'v0-spec\.md:[0-9]+'`, tracked files, as of HEAD 564dcb9):
- Living set (outside docs/research, openspec/changes, dump.sql): 8 line cites: docs/v0-residue-spec.md lines 74, 75, 242, 413, 525, 535, 536 and internal/verb/journal_writes_test.go:246. Against 6,812 `§N` cites in the same set.
- All 8 are already wrong at HEAD. Examples: residue-spec:525 cites `docs/v0-spec.md:1610`, which is now a history line about `selftracked prime --json`; the cited text (§8.5 step 2) is at 4067 onward; residue-spec:242 cites :1655, now a history line; journal_writes_test.go:246 cites :2896-2900 for §6.1's `wrote_row` text, now DDL comments inside §5. The residue-spec cite at :1610 was added 2026-08-11 (2d04ccf), when the body was shorter. The gate cannot see this: it checks only that the line is within the file (scripts/check-citations.py NOT_CHECKED, lines 36-41).
- Frozen: docs/research and openspec/changes carry 1,832 line cites versus 7,375 `§` cites. The gate exempts them (scripts/check-citations.py:14-15).
- docs/v0-test-design.md, docs/v0-entity-state-reference.md, `.claude/`, plugin/, docs/decisions/, AGENTS.md, README: 0 line cites of the spec (`git grep` count 0).
- .selftracked/dump.sql: 69 line cites (generated).

2.4 Is the history position the cause? Partly. Of the 8 living cites, those pointing into 1242-1655 were body lines when written and landed in the history only because the history grew past them (history growth pushed them down). B would have prevented that systematic push, but body edits would still have moved them; no pinned commit or section was recorded with them either way.

## 3 Experiments

Setup: `git archive HEAD | tar -x -C ${TMPDIR%/}/q2/copy`; `git init` + commit inside the copy (the gates need a work tree); copies `B` and `C` from it. Baseline on `copy`: `python3 scripts/check-citations.py` prints "ok - 23 living file(s) incl. 1 unapplied proposal(s), 248 Go file(s)"; `sh scripts/check-doc-links.sh` "all relative links resolve".

3.1 Option B on `B`: lines 15-2166 (the "## Revision history" block up to, not including, "## Markers and provenance") cut and appended after the last section behind a `---` rule; preamble sentence not edited (not needed by any check). Result file 6,523 lines; "## Markers and provenance" now at line 15, "## Revision history" at 4372.
| Check | Result on B |
|---|---|
| `python3 scripts/check-citations.py` | ok - 23 living file(s) incl. 1 unapplied proposal(s), 248 Go file(s) (as baseline) |
| `sh scripts/check-doc-links.sh` | all relative links resolve |
| `sh scripts/check-citations-fixture.sh` | exit 0 |
| check-schema-fence.py, check-test-design.py, check-binary-name.sh, check-hook-fence.sh, check-installed-copies.sh, check-settings-fence.py, check-pins.sh, check-plugin.sh | exit 0 each |
| `GOFLAGS=-count=1 go test ./...` | every package ok, no failure line (this run is on the copy; the real bin/strk was not touched) |
Not green but not caused by B: `python3 scripts/check-inventory.py` exits 2 on baseline and on B ("docs/v0-traceability-inventory.md not found", a file absent from the tracked tree; not investigated).
Why it passes: the gate looks the heading up by name (scripts/check-citations.py:198, `section()` lines 83-94); the Go test that parses the spec cuts on the first "\n### <heading>" (internal/scaffold/rule_section_test.go:22) and no `###` heading sits in the history; the binary-name allow list is keyed on path plus verbatim line text (scripts/check-binary-name-allow.txt, rule at scripts/check-binary-name.sh:23-25), so a moved line stays allowed in the same file.

3.2 Option C on `C`: history to docs/v0-spec-history.md (2,152 lines, same heading dropped), spec 4,368 lines.
| Check | Result on C |
|---|---|
| `python3 scripts/check-citations.py` | FAIL "docs/v0-spec.md carries the '## Revision history' heading 0 times, not once" |
| `sh scripts/check-binary-name.sh` | exit 1: docs/v0-spec-history.md:1596 and :1606 flagged ("the old binary name appears as an invoked command"); the allow file has path docs/v0-spec.md for those two lines |
| `sh scripts/check-citations-fixture.sh` | exit 0 but its doubled-heading case now tests a different layout |
| check-doc-links.sh, schema-fence, test-design, hook-fence, installed-copies | exit 0 |
| `go test ./...` | every package ok |
So C needs: edit scripts/check-citations.py (two read paths) and its fixture, edit scripts/check-binary-name-allow.txt (2 path keys), §16 text (docs/v0-spec.md:6409-6413), preamble and openspec README wording. The prior report's list omitted the binary-name allow file.

## 4 Options re-weighed

| Option | Edits | Effect on drift (measured) | Breaks | Agent token cost |
|---|---|---|---|---|
| A keep | none | 100% of body lines move per commit; 0% survive 40 commits | nothing new | unchanged |
| B end of file | one block move, preamble wording | about 40% per commit; 10 of 40 commits shift nothing; 10% survive 40 commits | nothing in 14 gates and the full Go suite; 8 living line cites become wrong (they already are) | unchanged for grep/sed (hits and ranges identical, only numbers differ) |
| C separate file | B plus 2 scripts, fixture, allow file, §16, README | same as B | citation gate and binary-name gate fail until edited | unchanged |
| D1 keep, tell agents to skip | agent-contract sentence | none | none | none measurable (agents already use offsets) |
| E convention: living files cite `§N.N` (+ quoted phrase), never `:line` | amend the contract/§16 wording; rewrite 8 cites | removes the 8 living failures; frozen documents stay snapshots | none | none |
| F convention: research/proposal line cites pin a commit (`path@sha:line`) | one rule in the contract | makes every frozen cite checkable with `git show` | none | none |
| G generated section index (script emitting heading to line map) | new script + gate | gives agents a map, adds a derived artefact that itself goes stale on every amendment | extra gate | minor saving |
| H split the body into several files | large rewrite | would localise drift per file | breaks every §/file reference, gates, the "single authoritative spec" non-negotiable (.claude/CLAUDE.md read-these table) | n/a |

## 5 Recommendation and why

- Do E and F first, whatever happens to the history: they target where harm lies (living files already cite by section 6,812 times and by line 8 times; the 8 are already wrong and the gate is blind to it, 2.3), cost no spec move, and need no renumbering.
- B is safe (3.1) and halves-and-more the shift per amendment, so it is worth doing if the owner wants fewer broken fresh citations; but its measured benefit is "dies in a few commits instead of at once" (2.1), and it costs one amendment with a review round. Do not choose C: it fails two gates and adds nothing B lacks.
- The prior report's reading holds: B is the cheapest move. What it missed: B does not make line cites durable, and C breaks the binary-name gate.

## 6 Not checked

- Files outside the tracked tree (only tracked files were swept).
- Token cost: no tokens were measured. The byte count of the history is 149,345 (python, lines 15-2166); the 4-bytes-per-token figure is an assumption, giving roughly 37k tokens, which an agent pays only if it reads that range. Transcripts show 117 Reads with offsets 17-2166 and 1,128 sed ranges starting below 2167, but whether they target history deliberately or land there via stale cites was not classified; offsets from earlier eras (when the body started lower) are included.
- The transcript scan covered 2,204 jsonl files under the project folder, counted by regex on tool_use inputs; sessions in which the spec was read through another path (for example a subagent reading via a Task prompt) are not seen.
- Whether the cited text in the 8 living cites ever matched exactly (checked only against HEAD and one date).
- The preamble edit and §16 wording under B were not applied; the full amendment (proposal, review round) was not drafted.
- Why check-inventory.py fails on baseline (missing docs/v0-traceability-inventory.md); not relevant to the question.
- Chained-survival figure ignores hunks straddling the history/body boundary (a few lines).
