# Development flow: redundancy and excess

Date: 2026-12-05. Task #525. The owner, 2026-12-05, by meaning: analyse the
development flow in this repository and find redundancy and excess that slow
development, create paperwork, or produced code for situations whose risk was
never proven. This document lists candidates; it decides and changes nothing.
Every removal below is the owner's call.

Method. One researcher read the rules in force (`.claude/CLAUDE.md`,
`.claude/critic-lenses.md`, `openspec/README.md`, `docs/decisions/`,
`Makefile`, `.selftracked/hooks/pre-commit`), counted files and bytes with
`wc`/`git log`, and read the invocation journal through `strk telemetry tail`
(21,134 records, 2026-09-07T02:29:55Z to 2026-12-05T19:59:47Z, this
repository only). Journal figures were aggregated by exit code and verb with a
scratch script. Builds on `docs/research/2026-12-05-change-process-overhead.md`
(called "the overhead document" below); cut E there is already accepted and is
not re-listed. Origins were read from the first 5-10 matching lines of each
proposal, not in full.

Journal context for Part 2. 338 of 21,134 records exit non-zero. By code:
`usage` 296 (224 at exit 2, 72 at exit 1), `not-found` 21, `constraint` 13,
`wip` 4, `verify` 2, `exists` 1, one unclassified. 11,538 records (55 %) are
`<help>`. `verify` ran 393 times and was red twice. So the integrity guards
almost never fire as refusals here; the refusals that fire are agents guessing
syntax. Caveat: the guards shaped the agents' behaviour, so a zero is weaker
evidence than a non-zero (survivor bias), and 90 days of one repository is short.

## Process and paperwork

| Candidate | What it costs (measured) | What it caught or guards | What removing it gives up | Confidence |
|---|---|---|---|---|
| P1. Spec revision history inside `docs/v0-spec.md` (overhead cut B) | Lines 15-2189 of 6,603 = 33 % of lines; 150,804 bytes by `awk 'NR>=15 && NR<2190' \| wc -c` (CONFIRMS the overhead document's 150 KB / 27 %) | Provenance of each amendment; `git log` carries the same | History in one file; gates or citations that point into it (not checked) | high |
| P2. Proposal directory for every spec wording change (cut C) | 245 proposals. By month of first commit: Jul 64 / 274 KB, Aug 68 / 2,136 KB (median 40,401 B), Sep 48 / 868 KB (median 14,592 B), Oct 63 / 409 KB (median 5,205 B), Nov 0, Dec 2 / 17 KB. NUANCE to the overhead document: its "4 MB" is mostly Aug-Sep; the size classes (`openspec/README.md:9-27`, added 2026-09-06 by e31c71b) already cut the median to 5 KB. 58 proposals exceed 16 KB (2.66 MB), 42 of them from August | Spec/code drift; the ratification quote | Trail for wording-only edits; light class already makes this about 4 KB | medium |
| P3. One dated outcome/verifier document per review | By file name in `docs/research`: 55 "outcome", 33 "verifier", 22 "critic-round", 41 "review" (overlapping, 299 files in all). `git log --since=2026-09-01`: 83 subjects start with "research", 69 mention "bookkeeping", 136 mention "amendment" or start "spec" | Re-runnable evidence (CLAUDE.md non-negotiable 3 cites them in worklog `gate`/`review`) | Re-run material; overhead cut A is the same idea (CONFIRMED, not re-measured) | medium |
| P4. The review-tier rule has five homes | `.claude/critic-lenses.md:12-53` (section 0), ADR 0003 (3,385 B), ADR 0004 (4,711 B), the user-level rule, and amendments `review-proportionality-tiers`, `the-tier-rule-is-executable-from-tracked-files`, `the-testing-spec-defers-its-tiers-to-adr-0003`. Rule (e) makes an edit to any of them a graded change itself | A round-depth rule that agents otherwise improvise | One rule text instead of five. Cut E (accepted) concerns verifiers, not critic rounds, and does not by itself amend section 0 or the ADRs | medium |
| P5. Sweep rule (a) of critic-lenses section 0 | The rule says per-amendment LIGHT/MEDIUM rounds "no longer hold" for prose a pre-publication sweep covers. No sweep outcome document exists (`ls docs/research \| grep -i sweep` finds only `2026-08-11-git-argv-sweep.md`, an unrelated topic) | Leak-class findings in prose (privacy; see Part 2 note) | Nothing yet: it has not run. Excess only if the owner never wants it | low |
| P6. Spec text that quotes code or templates verbatim, each with its own byte-equality gate | Gates `check-hook-fence`, `check-settings-fence`, `check-schema-fence`, `check-copies` (`Makefile:126-148,193`), and their fixtures: `scripts/*fixture*` total 2,215 lines of 5,413 script lines. Commits 1c32b1d (citations gate) and 1e3bcc4 (design gate) added more | Drift between spec text and code (one fact kept in two places by hand) | Replace quotation by a pointer to the file and the four fence gates and fixtures go; spec loses its self-contained reading | medium |
| P7. A fixture script per gate ("a check nobody is obliged to run is not a gate", `Makefile:197-198`) | Same 2,215 fixture lines; `make gates` about 203 s, 85 % in `make test` (100 s) and the plugin check (73 s) (overhead document, not re-timed). 4952a8a already cut the plugin fixture 365 s to 99 s | Each gate being able to fail | Proof that a gate can fail; overhead cut D (fast set for prose-only commits) is the lighter alternative | medium |
| P8. `strk dump` + `strk state` after every write verb | Journal: `dump` 1,207 and `state` 1,206 of 21,134 records (11 %), hook-driven | Deterministic dump and STATE.md | Cost per call is small (journal `duration_ms` not aggregated); listed only as a volume fact | low |
| P9. Proposals for rule-text churn: add then retire | Correlation fields in the journal: `the-journal-record-carries-correlation`, `the-journal-record-carries-the-trace-context`, then `the-correlation-hook-retires`, `the-fence-and-the-disclosures-drop-the-correlation-members`, `the-journal-record-drops-the-hook-keys` (5 proposals); 15 of 245 proposals are journal/telemetry/correlation by name | Nothing measured | A habit, not a file: ship a field only after a reader exists (proposal `the-idle-anchor-has-a-reader` names the same gap once) | low |

Confirmed from the overhead document: cuts A, B, C, D as stated. Contradicted
or narrowed: the proposal volume (P2) is a past cost; Oct-Dec is far lighter.
Not covered there: P4, P5, P6, P7's fixture share, P9.

## Code for unproven risks

Sizes: non-test Go lines (from `find ... ! -name '*_test.go' | xargs cat | wc -l`),
then test lines (same, tests only) where cheap.

| Candidate | Origin | Evidence it happens | Size | Class | Confidence |
|---|---|---|---|---|---|
| C1. `import` verb and its hardening: bounds, duplicate keys, HTML comments, dates, give-up on a stalled source, repeat-corpus refusal (`internal/verb/import*.go`) | 18 proposals (501,423 bytes in all): e.g. `import-bounds-the-corpus-it-reads` (47,832 B, from a critic round, `:781`), `corpus-json-refuses-duplicate-keys` (from the 2026-08-31 verification round, `:17`), `import-gives-up-on-a-source-that-stops` (`:97` "The hang is reproduced, not inferred") | Journal: `import` invoked once in 90 days. One hang reproduced; the rest are critic-found shapes on a hostile or malformed corpus. CLAUDE.md "the tracker has no adversary" applies to hostile-input hardening | 3,619 Go; 4,577 tests; 20 spec-visible proposals | plain (bounded read is a security-lite) | medium |
| C2. Text-escaping family: bidi/control rune rendering, glyph refusal at the dictionary and link doors, R17 stored-text rule (`internal/textrules`, `internal/rules/r17.go`) | 5 proposals, 299,156 B: `the-projection-escapes-the-text-it-embeds` (#176, owner ruling 2026-08-13), `the-projection-escapes-the-reference-it-prints` (#201), `text-mode-shows-the-rune-instead-of-obeying-it` (#183, #198), the two door amendments (#208) | #201: "the reproduction is two ordinary commands" (`...-reference-it-prints/proposal.md:135`). #183: rendering inconsistency "found by #173's triage" (no user hit); #198 control bytes: no reproduction read | 375 Go textrules + 352 `r17.go`; 439 + 867 tests | privacy/security-adjacent (renders into a public STATE.md): mark, do not recommend removal; the owner ruled #176 | medium |
| C3. Runnable-criteria approval record (`internal/approval`, `criteria approve`, refusal in `criteria check`) | `runnable-criteria-run-only-when-approved-here`, `round-461-approval-record-wording`; finding 11 | Reproduced: task #421 note "a criterion from the dump ran after load" (journal record 2026-10-03). Journal: `criteria check` 0 invocations, `criteria approve` 1 | 299 Go; 347 tests; 4 research documents | security (code execution from a cloned dump): separate, keep unless owner rules | high that it is a real risk |
| C4. Journal machinery beyond writing a record: shape versions, cap, dropped counters, archived-day protection, correlation (`internal/telemetry`, `internal/verb/telemetry.go`) | 11 journal/telemetry proposals; `the-journal-never-overwrites-an-archived-day` (`:13` "Reproduced with ..."), `the-lockless-residual-names-a-claim` | Journal works (21,134 records). Reproduced: day overwrite. Not shown: any cap hit (`strk telemetry status`: "capped: false", "dropped: 0 today, 0 since cleared") | 2,267 + 461 Go; 2,061 tests | plain | medium |
| C5. `verify` install partition, R18/R19, six `adopt.*` rows (`internal/verify/install.go`, `r11.go`) | `verify-gains-an-install-partition-and-the-schema-moves-to-2` (102,285 B, largest proposal) | Origin text read shows design reasoning; no incident found. Journal: `verify` red twice in 393 runs, rule not recorded | 543 + 273 Go; test 1,759-line `verify_test.go` is shared | plain | low |
| C6. Advisory rules R10, R13, R15, R16 (`docs/v0-spec.md:3739-3760`) | `r13-watches-the-standalone-task` (16,361 B): R13 "fired on every OPEN task for the tracker's whole life" without one acquiring a home, then narrowed instead of dropped | R13's own origin shows noise, not a caught defect. Others: none found | within `internal/rules` 1,147 Go | plain | low |
| C7. Worklog refusal-text amendments: `worklog-commits-shape-is-gated`, `worklog-mixed-increments-shape-is-refused`, `worklog-refusals-name-the-routes`, `worklog-add-prose-matches-the-verb`, `worklog-story-guard-rule-pointer` | 5 proposals | Journal: 149 worklog records, no `constraint` refusal from `worklog` in the 13 listed | verb code in `internal/verb/worklog.go` (397 lines, whole file) | plain | low |
| C8. Verbs with zero journal invocations: `epic pause`, `epic dissolve`, `paths move`, `rel rm`, `criteria edit`, `criteria check`; one each: `reopen`, `unlink`, `criteria add`, `migrate`, `gate` | Published verbs (`strk help`) | Journal 90 days, one repository, shipped verbs are the owner's interface (CLAUDE.md "Decision forks") | not sized; `epics.go` 723, `criteria.go` 634 whole files | plain; owner-scope | low |
| C9. Schema migration engine (`internal/migrate`) | `schema-migration-is-honest-and-self-describing`, `schema-version-4` | `migrate` 1 invocation; schema is at version 3 and moved twice. Guards a stored database | 754 Go; 1,102 tests | data-loss guard: separate, not a removal candidate; the multi-version path is the only excess question | low |
| C10. Hook guard refusing to overwrite a pulled dump (`the-hook-refuses-to-overwrite-a-pulled-dump`) and the unborn-branch guard (`the-pre-commit-guards-the-unborn-branch`) | second one `:15` "reproduced 2026-10-05 in a scratch repository" | Reproduced | small | data-loss / plain: keep | high |
| C11. WIP-1 story limit (`internal/verb/stories.go:304-315`) | spec rule | Journal: `wip` code 4 times, all one epic (`telemetry`) | a few lines | plain | low (it fires, it is wanted) |
| C12. Six "doors" amendments each 58-67 KB: `a-given-flag-carries-text`, `every-door-takes-the-form-the-tool-prints`, `three-doors-compose-the-refusal-the-driver-used-to-print`, `close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store`, `the-hook-copies-are-gated`, `an-html-comment-is-data-to-the-reader` | August-September, before the size classes | Journal: `usage` refusals 296 of 338 non-zero exits show input-form guessing is real; escaping/canonical-form depth beyond that was not shown to fire | 360 KB of proposals; code share not separated | plain | low |
| C13. Plugin gate precision: settings-scan bound 10 s to 3 s for a "quadratic form it must catch" (3cdb9ef); every hook strk call must carry `STRK_CALLER=hook` (d8ef037); `scripts/check-plugin.sh` 643 lines | commits named | None found: no reproduction of the quadratic input in ordinary use; the caller label serves the journal | 643 + fixture | plain | low |

## Ranked shortlist

1. P1: move the spec revision history to its own file (cut B confirmed; 33 % of lines, 150,804 bytes). Smallest loss.
2. P6/P7: stop quoting code or templates verbatim in the spec, and drop the matching fence gates and fixtures (about 2,215 fixture lines) or run them only at stage close (cut D).
3. P4: collapse the review-tier rule to one home (critic-lenses section 0); ADRs 0003/0004 become pointers.
4. C1: decide the importer's scope. One journal invocation in 90 days against 3,619 lines, 4,577 test lines and 18 proposals; hostile-corpus hardening conflicts with "the tracker has no adversary". Candidate: freeze the existing hardening, accept no further import amendments.
5. P2: wording-only proposals (cut C); note the problem is already mostly past (median 5 KB since October), so the gain is the remaining light-class directories.
6. C4: stop adding fields to the journal record until a named reader exists; correlation was added and then retired in five proposals.
7. C12: no new 60 KB-class amendments; the 16 KB cap now exists, so confirm it is enforced (`make check-citations` reports class overrun).
8. C7 and C6: stop amending refusal wording and advisory-rule scope unless a journal refusal or an incident cites it.
9. P3: fold verifier outcome documents into the worklog (cut A, confirmed idea).
10. C5: before the next change to the install partition, ask for the incident it answers; none found.

Held back as exceptions, not for removal without the owner's word: C2
(privacy/security-adjacent), C3 (security, reproduced), C9 and C10 (data-loss
guards).

## Not verified

- Origins were read from grep hits in the first lines of each proposal, not in full; "no incident found" means not found there, not that none exists in the research documents.
- The journal covers one repository, 2026-09-07 to 2026-12-05, and records no rule id for `verify` or for advisory warnings; zero invocations of a verb is a lead, not proof.
- Estimates: the per-month proposal figures use the first commit adding each `proposal.md` (`git log --diff-filter=A`); line counts for C1-C5 count whole packages, not only the guard branches, and so overstate guard-specific size. C8 and C12 are unsized.
- P4's "five homes" counts files and amendments by name, not by overlap of text; ADR contents were not diffed.
- `make gates` timings are the overhead document's; not re-run (the task forbids `make`).
- Contents of the owner's user-level rules were not read for P4.
- Re-checked by the session after the researcher: the spec history range and its 150,804 bytes, 245 proposal directories, 2,215 fixture lines, the importer's 3,619 and 4,577 lines, the journal's 338 non-zero exits with their codes, `import` 1, `migrate` 1, `verify` 393, `dump` 1,207, `state` 1,206 and the zero-invocation verbs, and the four quotations with a line number. Everything else is the researcher's.
- `PROMPT.md` (505 lines) and the session-start payload were not weighed; `strk prime` prints 3,757 bytes.
