# Critic round #461 — the release blockers of story S4: outcome

Date: 2026-10-07 (opened 2026-10-06). Object: the net change `git diff
3b688a5 babe934` — the eight tasks of story S4 of epic
`plugin-implementation`: seven applied amendments with their code (the
runnable-criteria approval gate, hook commands under a hostile `PATH`,
the honest schema migration, the execution-paths disclosure and
correlation members on demand, the pre-commit on an unborn branch, the
`uninstall` verb, the state file's own location; specification
revisions 3.181-3.187) and the CI install's pinned CLI with its
lockfile (task #438): 106 paths, 45,934
lines at the pin. Pin `5d5af4f`. The tracker files are not object. Mode
`impl`, review tier FULL. The round ran autonomously under a contract
the owner signed on 2026-10-06 before it opened (Non-Goals NG-1 to NG-8;
a stopping rule of one round, at most eight fix batches and at most two
verification passes; pre-signed answers; residue classes A-E; the
commit sanction). Run `2026-10-06-053401-461-s4-release-blockers`. No
round telemetry.

## What the round did

Seven lenses, one `sonnet` critic each: T the applied specification text
against each proposal and ruling; H the plugin's runtime scripts and
hook members; K the adoption skill, the READMEs and the record; I the
binary; G the gates and tests; E empirics (commands for executors and a
mutation sweep); S security-and-leak (the declared security lens). The
critics raised 112 findings (17 major, 95 minor, no blocker): T 25, G 22,
K 20, E 14, I 11, S 11, H 9. Executors ran every confirm-or-kill command
on scratch copies; the mutation sweep found conditions no test or gate
fails on when reverted, which the round answered with one class-kill
gate (below).

Adjudication upheld 91 of the critics' rows (22 of them duplicates of a
primary), refuted 10 and routed 11 out of scope by the contract. Fixers,
applying and verifiers raised 20 more rows (prefixes NB and V), and the
class-kill row CK-1 makes 133 rows in all.

## The fix batches

Eight batches and the contract's one micro-batch, each committed by
explicit paths after `make gates` exited 0, each with its row criteria
run before the commit:

- `0c3831f` B1 — approval record and write tail: the approval line of a
  committed row survives a failed post-commit tail; `Append` starts a
  fresh line after a hand edit; `HeaderSince` reads only a
  release-shaped `since`; `Generated` takes the title as the first
  non-blank line; tests pin the mode narrowing, a read that creates
  nothing, the stored-but-not-approved line and `edit`'s refusals.
- `6ef70e2` B2 — `uninstall` and help texts: the settings file is read
  only as a regular file and at most 1 MiB; `core.hooksPath` is shown
  escaped and bounded; approval refusals name the record by its role,
  never its absolute path; the not-as-written line; help groups and
  wording.
- `16338a5` B3 — plugin runtime: `guard_path` restores the caller's
  noglob state; a failed `load` prints its refusal ahead of the
  state-unavailable line in the session script and the fragment member;
  hook, txtar and prime tests.
- `24bbb51` B4 — gates: the linear-scan generator drives escaped quotes
  and a long line; the fixture plants the earlier scan and a reworded
  notice; the plugin gate checks the guard's IFS and noglob, a space in a
  component, a case with one absolute component, the library faults and
  a relative `$0`; `check-pins` holds the CI CLI pin to its lockfile.
- `c690cb3` B5 — plugin and user texts: the root `STATE.md` removed only
  with its marker; the double-count sentence; stage 4, 7 and 9 of the
  adoption skill; the working loop's epic-end step; the migration guide.
- `c4634cb` B6 — records: the test design's revision 104 and four rows;
  six proposals' Status sections; the instance ignore file refreshed by
  `strk init --force`.
- `a9f0709` B7a — `Amendment (full): round 461 hook texts` (spec 3.188).
- `5e0c297` B7b — `Amendment (full): round 461 state and record texts`
  (spec 3.189).
- `5caf395` MB1 — `strk` builds for Windows again: the approval record's
  `O_NOFOLLOW` moved behind build tags as the journal's already are, and
  `make gates` gained `check-cross-build`; the FIFO test moved into a
  unix-tagged file.

The two amendments are restoring corrections: each edit restores what a
ratified proposal already decides, and an independent verifier returned
ACCEPTABLE on each before it was applied. Their evidence is
`docs/research/2026-10-07-461-restoring-corrections-evidence.md`. A
first draft of each carried further edits (a guard on the quoted
PreToolUse member, a residue sentence for kept absolute `PATH`
components, a guard-library fault sentence, the approval record's open
order, the "no clone" wording); the verifier found those unruled, and
they went to the owner instead (below).

## Class-kill: unpinned-condition (gate CK-1)

Twenty-two upheld rows shared one class: a condition, message or output
that no test or gate fails on when reverted. The round built
a mutation gate in its run folder over 27 mutants of
the guard library, the plugin scripts, the approval record, `uninstall`,
`prime`'s digest, the generated hook and the fragment, run on a scratch
copy of the tracked files. Every mutant survived at adjudication; at
`5caf395` all 27 are killed and the controls are green.

## Verification

Pass 1 was lens-split: five fresh verifiers judged the 73 fixed rows,
divided by batch with no overlap and no hole, each walking the deleted
lines of its own commits (243 in all, no fix-loss); a sixth read the
object whole for contradictions. Result: 70 LANDED (one of them LANDED
OTHERWISE), 3 PARTIAL, 0 NOT LANDED; ten new findings, none major. The
rework share was 2.7 percent (1,222 changed lines over 45,934), so no
full re-inspection. Pass 2 was residue-scoped by the contract's grant:
one fresh verifier re-judged the four rows pass 1 left open (K-14, K-15
and the two rows on this document's absence) at the commit that added
this document — 4 LANDED, 0 PARTIAL, 0 NOT LANDED — and read this
document against the tree and the ledger. It found six minor errors in
this document, corrected in the closing commit: the eighth task missing
from the object's list, this paragraph pointing at a commit message for
pass 2's result, the K-8 specifics, the mutation survivors' locations,
the CK-1 subsets' extent and the Retro's count of cut edits.

## Security-class rows

Fixed: S-1 (the `since` token bounded), S-3 (the settings read), S-4
(the forged report line), S-9 (absolute paths in refusals and the
journal), S-11 (a work-local path in the migration guide), and NB-801,
found while applying B7b: the state-file reader opened a FIFO at the
root `STATE.md`, so `uninstall` hung; it now opens only a regular file.

S-10 (the CI install script) is refused under the pre-signed AR-30
answer: a blind deterministic re-check found the package tarball's
hash equal to the lockfile's integrity and the install script fetching
nothing. That re-check used the network, outside the round's no-network
rule — listed as a deviation.

Five rows wait for the owner's live word, one question each, each with
a blind re-check that holds: S-2 (with H-1, T-2, E-4) — the PreToolUse
correlation member the recipe and stage 7 write into an adopter's
settings runs `strk` by its bare name, without the guard its
PermissionRequest sibling carries; S-5 — the approval record's trust is
not tied to the account that wrote it; S-6 — a tracker inside an
enclosing repository shares that repository's record; S-7 — the `PATH`
guard keeps every absolute component and §11.4's residue sentence does
not say so; S-8 (with T-7) — the pre-fill residual of the record is
stated only in §6.2's cell.

## Out of scope by contract

The pre-commit's two "not bypassable as RED" lines are pre-existing
text (NG-3; the owner's item Q6): T-25, H-2, G-18, K-20. The relation of
revision 3.181 to ADR 0001 is the owner's item Q13 (NG-1): T-9, T-10.
Sentences the object did not change are amendment candidates (NG-2):
T-5, T-13, T-15. A DDL comment joins task #396's list (NG-6): T-19. The
reference document's stale enumerations are open tasks #400-#402
(NG-5): K-8 — named here for them: the reference's guard table and
verb table still describe `criteria check` as running and recording,
and no row of either names `criteria approve`. NB-401: the PreToolUse dispatcher's payload scan is the
whole-buffer form, pre-existing; measured at 2.5 s for a 250 KB payload
on this machine, under the hook's 5-second timeout — a triage
candidate.

The mutation sweep also left survivors no lens filed as rows: AP02 (the
record's `O_NOFOLLOW`, race-only), UN08 (`uninstall`'s migration skip),
P06 (the hook's staged-paths message), mutants G16 and G17 (the
fragment's inline guard: its `set -f` and its `unset IFS`) and mutant
G19 (the session script's clamp of a backslash run) — triage
candidates. These are mutant names of the sweep, not ledger rows.

## Residue

Pre-ratified at the contract's signing (class letter in brackets): H-7
[D] the session scan's `split()` forms on other awks; G-3 [D] and NB-402
[D] the timing case and its fixture plant on the CI runner's awk, which
the first CI run decides; G-6 [A] the gate's hand-typed tool list; G-12
[A] `Locate` without a submodule case; K-11 [B] and K-12 [B] two commit
messages; V-C-2 [A] a test comment. The runnable-criteria proposal's
Status is not edited: its 29 free bytes do not hold the round-held
sentence, so this document names it [C].

Nominated, awaiting the owner's signature: V-A-1 — no tracked test pins
the approval line written after a failed post-commit tail (a mutant
dropping it leaves `go test` green; the round's criterion script is the
only pin); V-D-2 with G-19 — the test design's TC-REG-25 row and its
revision paragraph say the bare runnable prefix is refused until
approved, while the test and §6.2 make `criteria edit` its only door;
V-F-1 with V-C-1 — the TC-SCAF-60 and TC-SCAF-62 rows describe the
fragment member before it printed a failed load's refusal. The fix
batches were spent when these were found.

## Frozen to the tracker

Six cures need a sentence no ratified text decides. Each is a task in
IN-REVIEW with an options document and a recommendation; nothing is
applied before the owner's word:

- #462 stage 5's move of a `STATE.md` git does not track (T-1, K-1,
  T-24);
- #463 `prime`'s migration line when the dump was not rewritten (T-17);
- #464 a root `STATE.md` generated before the binary rename (E-6);
- #465 the `PATH`-guard library's fault in the scripts and the shim
  (H-4, E-14);
- #466 when `criteria add` and `edit` open the approval record (T-6,
  I-2);
- #467 the approval record's "no clone" wording in §9 and §14 (T-8).

`spec-delta-candidate`: T-3 — stage 1 says what adoption does, stage 7
a condition that is then simply false; refuted as a contradiction,
returned to the author as a question.

## Awaiting the owner

The three items the contract reserved (§10.2): the pre-commit's "not
bypassable as RED" wording (Q6, with the rows above), ADR 0001's
relation to revision 3.181 (Q13), and the proposal size-class ceiling
(Q14). Then the five security rows, the five nominated residue rows and
the six tasks #462-#467.

## Deviations

- S-10's blind re-check used the network.
- The class-kill mutant G21 differs from the critic's replacement for
  G-5 (that one is already killed on macOS); G21 keeps a non-empty,
  non-leading relative component and survived until B4.
- Two criteria were defective as written and were redesigned before
  their batch's commit: H-5's zsh leg ran native zsh, where `set -f`
  never disables globbing, and G-2's timing step ran the earlier script
  outside a tracker, where it exits before the scan. G-2's adjudication
  had relied on the same 0 s measurement; inside a tracker the earlier
  scan takes 11 s or more on the old generator's file too.
- Ten rows were caused by the round's own texts or fixes. Five were
  fixed inside the round (NB-501, NB-601, NB-801 and NB-901 in the batch
  that caused them, NB-502 in the next); five went to residue (NB-402,
  V-A-1, V-C-2, V-D-2, V-F-1). The
  injection rate printed HIGH for B5 through B7b; the contract's
  pre-signed answer is to continue and list it here.
- The micro-batch the contract keeps for a finding of the last pass was
  spent before the passes, on the Windows build regression (NB-803,
  major) found while applying B7b; no micro-batch remained for pass 1.

## Gates

`make gates` exited 0 before every commit of the round; criterion
scripts ran before each batch commit; the CK-1 subsets of the mutants a
batch's rows own ran before the commits of B1-B4 (the later batches fix
no row of the class); the full CK-1 gate ran at `5caf395`.

## Retro

The restoring-correction route worked as designed: the verifier's first
pass cut six of twelve drafted edits (on five subjects) as unruled,
and those became owner questions instead of round decisions. Three defects of the
round's own after-texts reached the tree before a fixer or a gate saw
them (a quotation not found in its source, a revision bump without its
history paragraph, a missing approval-path nuance in a test-design
row); checking every after-text against the file it quotes, before the
brief goes out, would have caught all three.
