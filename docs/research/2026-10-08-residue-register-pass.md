# Residue register pass: 27 rows past or near their review-by date

Date: 2026-10-08. Task #479. The critic-ledger residue register held 27
ratified rows whose `review-by` date had passed (one on 2026-09-30,
twelve on 2026-10-08) or falls by 2026-10-16 (fourteen). Each row was
re-checked at HEAD by one of four read-only researchers (grouped by
origin round) and the key claims re-checked by the session. The owner
accepted the dispositions below on 2026-10-08.

## How a row leaves the register

The plugin's register has four statuses: `nominated`, `ratified`,
`expired-reopened` and `withdrawn`. A ratified row has one way forward:
when its date passes it re-opens and "enters the next round on this
object as a re-opened finding"; a finding nominated again after it has
once been re-opened is never ratified inside a batch act, and goes to the owner one
row at a time with a fresh justification (the plugin's
`templates/residue-register.md`, section "Deadlines, and what happens
when one passes"). There is no "fixed" status and no renewal in bulk.

So every row below is advanced to `expired-reopened 2026-10-08`, and the
next round over these objects is the pre-publication sweeping FULL round
(#473), which reads all tracked prose changed since the last
publication. The sweep enters the 27 as re-opened findings with the
disposition recorded here: it closes the resolved ones on this evidence,
fixes the ones routed to it, and puts each re-acceptance to the owner
one row at a time with the justification given here.

## Resolved: close at the sweep on this evidence (13)

| Row | What it said | Why it no longer holds |
|---|---|---|
| init-preserved-amendment/V1-1 | dead type-assertion guard in a scaffold test | the whole block was removed in `eba5736` (spec 3.169) |
| s5-process-amendments/V1-1, V2-1 | ADR 0003 and the rule home name different tier records | ADR 0004 supersedes ADR 0003's clause (b) (`docs/decisions/0004-the-tier-rule-is-executable-from-tracked-files.md:41-42`); `.claude/critic-lenses.md` section 0 names the outcome document |
| s5-process-amendments/O-4 | the MEDIUM tier's domain lens is unnamed | a closed list of three (`.claude/critic-lenses.md:38-44`) |
| s5-process-amendments/S-1 | commits carry a co-author trailer a rule forbids | the rule was withdrawn (`docs/research/2026-09-09-r1-queue-rulings.md:46-48`) |
| s5-process-amendments/NB-3 | the sweep names no actor or event | it starts on the owner's word (`.claude/critic-lenses.md` section 0 rule (a)); the run is #473 |
| s5-process-amendments/NB-2 | does the tier rule bind edits to its own rule homes | yes, from 2026-09-09 on, not retroactively (critic-lenses section 0 rule (e); ADR 0004) |
| s5-process-amendments/N-3 | the spec and the rule home define the tiers differently | the testing spec defers to ADR 0003 (`docs/v0-refactoring-testing-spec.md:377-383`; applied in `8c10e0f`) |
| r5-schema-pack/NB-401, NB-402, NB-405 | wording in the pack's proposals | the proposals are applied (schema v3; round #397 closed 2026-10-01); the text is history that guides no further action |
| r5-schema-pack/NB-403 | the entity-state reference quotes an old privacy list | corrected by #394 (`e5fe220`) |
| r5-schema-pack/NB-404 | proposal 1 cites a line range past the end of `tasks.go` | the citation was replaced on 2026-09-16 (`f3c25b8`); `grep -rln 'tasks.go:338' openspec docs` lists only this document |

NB-404 was already `expired-reopened (#1)`, so this is its second cycle
and the owner's own fork. Fresh justification: since the first
acceptance the dead range was replaced by named, in-bounds citations
(`f3c25b8`), the proposal was applied and its implementation round
closed (#397). The risk was an implementer misled by a dead range; the
implementation has happened, so nothing is left to mislead. The owner
closes it as fixed.

## Covered by #309: re-accept until the citation and size gate lands (3)

| Row | What it said | State today |
|---|---|---|
| s5-process-amendments/CK-1 | citation drift has no gate | still true; #309 (ratified 2026-09-26, not built) is the cure |
| s5-process-amendments/NB-1 | the proposal size ceiling is a manual command | still true (`openspec/README.md:19`); #309's size half |
| hygiene-and-refactors/NB-203 | the entity-state reference cites Go files by bare name | still true; `epics.go` is ambiguous and one range has drifted; #309 treats a bare basename as unresolved |

Justification for re-acceptance: the cure is ratified and tracked; a
separate fix now would duplicate #309. Review again when #309 lands.

## Accepted for good: re-accept with a long date (7)

| Row | What it said | Why it is accepted |
|---|---|---|
| s5-process-amendments/NB-202 | nothing compares an applied amendment with its ratified delta | accepted by the owner on 2026-09-09 (#311) |
| s5-process-amendments/CK-2 | one clause in three homes, nothing compares them | accepted by the owner on 2026-09-09 (#310) |
| s5-process-amendments/R-3 | the divergence recipe lives in Go constants and in the contract with no cross-test | the two agree today and each side is pinned to the shared phrases (`internal/scaffold/content_test.go:227-239`, `internal/cli/testdata/pipeline-divergence.txtar:28`) |
| s6-journal-storage-integrity/A-2 | a proposal counts the clock seam's call sites wrongly | a count in a record of change; no telemetry code reads the clock outside the seam |
| s2-help-page-and-hint/NB-101 | a test comment names only one of the two inputs it reads | the body reads both; a comment gap |
| hygiene-and-refactors/E-3 | two file-mode tests claim to hold under any umask without setting one | both pass under umask 077 and 000 |
| hygiene-and-refactors/E-5 | no gate keeps the tracker directory name in one declaration | one declaration today (`internal/instance/instance.go:37`) |

Justification for re-acceptance: each risk is either already accepted by
an owner ruling or immaterial, and its cure costs more than the risk
(owner's standard of 2026-10-07, "no over-engineering").

## Routed to the sweep for fixing (4)

| Row | What is wrong |
|---|---|
| s6-journal-storage-integrity/A-1 | a proposal says `anyDay` learned three file names; it learned one |
| s2-help-page-and-hint/A-1 | a proposal says `Usage()` fills the dispatcher hints; each refusal site does |
| hygiene-and-refactors/A-3, NB-1 | a proposal's rationale cites the wrong line ranges in `storage.go` and `instance.go` |

Behaviour is correct in all four; the sentences are in applied proposals
the sweep reads anyway.
