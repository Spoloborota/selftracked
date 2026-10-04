# Critic round #445 — the fork amendments of story S3: outcome

Date: 2026-10-04 (opened 2026-10-03). Object: the net change `git diff
e5ec0a1 e78a1d9` — the amendments that answered the nine forks critic
round #386 froze, and the six sets of risk fixes that followed them, in
story S3 of epic `plugin-implementation`: 32 paths (15 added, 17
modified), 18,740 lines at the pin, specification revisions 3.172-3.180.
Pin `e78a1d9`. The tracker files `.selftracked/dump.sql` and `STATE.md`
are not object. Mode `impl`, review tier FULL. The round ran
autonomously under a pre-signed contract (Non-Goals NG-1 to NG-8; a
stopping rule of one round, at most six fix batches and at most two
verification passes; the lens panel and the commit sanction; all signed
before the round opened, none decided live). Run
`2026-10-03-232502-445-s3-fork-amendments`. No round telemetry.

## What the round did

Seven lenses, one `sonnet` critic each: T the applied specification text
against each proposal and ruling; H the plugin's runtime scripts and
hook members; K the adoption skill, the README and the record; I the
binary (`init`, R18, the schema gate); G the gates and tests; E empirics
(commands for executors and a mutation sweep); S security-and-leak (the
declared security lens, given by the owner). The critics raised 71
findings (13 major, 58 minor, no blocker): T 16, H 5, K 11, I 7, G 11,
E 13, S 8.

Before adjudication every critic's confirm-or-kill commands were
executed on scratch copies by executors; lens T's read-only commands
were run by the orchestrator. Of the 71, 34 stand upheld. Adjudication
built one class-kill row (CK-1, below) and assigned the profile for a
large round. The fixers' noticed channel added 4 rows (NB-101, NB-102,
NB-201, NB-202) and the verification passes 1 (V-D-1): 77 rows in all.

## The fix batches

Five batches of the six allowed, each applied by a separate fixer with
no shell, each committed by explicit path after `make gates` exited 0;
the micro-batch allowance was not used.

| Batch | Commit | What it changed |
|---|---|---|
| B1 | `eace769` | `init`'s refusal on a clone names `git checkout HEAD -- <dump>`: the form without `HEAD` restores the staged copy and stops on an unmerged path, where the message promised the committed version (reproduced before the fix). Neither that refusal nor the schema gate's empty-database refusal calls the dump tracked, since neither asks git; the empty-database refusal names `init` alone as what leaves a zero-byte file. |
| B2 | `c372c69` | R18's negation finding names each line clipped to 60 characters and with invisible characters escaped: before the fix a 5,000-character line with terminal escape bytes was printed whole (5,276 bytes, escape bytes included). The comments on the raw-line comparison no longer say git reads an ignore line as written. The negation test gains a line after the entries and a count of two. |
| B3 | `0566f16` | Tests for conditions nothing failed on when reverted: `init` over a keeper that is already there and over a link at a keeper's name; the `exists` and `clone` refusal codes; the empty-database refusal on a path that is not a regular file; the rule lines themselves in the instruction texts' test. |
| B4 | `9702a3a` | The adoption skill's bookkeeping commit names the keeper of each seeded root (before the fix the command it printed left five keepers untracked and a clone had five R2 findings); its layout stage no longer says a tracker refreshed with `init --force` holds the keepers. The README row of the permission member says what its guard covers. |
| B5 | `c9c725b` | The plugin gate gains three cases (the unstamped notice counted against the limit; the limit counted in bytes under a UTF-8 locale; a `SessionStart` key other than `command` naming `strk prime`), each with a fixture plant, and plants for the exact-fit case and the permission member's positive control. |

## Class-kill: unpinned-condition (gate CK-1)

Fourteen upheld rows of lenses G and E were one class: a condition, a
message or an output the object states that no test or gate fails on
when it is reverted. The kill is a mutation gate kept with the run: 13
mutants over the session script, the scaffold, the two refusals, the
schema gate's empty-file branch, R18's negation detection, the plugin
gate's two unplanted assertions and the rule text, each applied to a
scratch copy after the unmutated controls pass. On the tree before the
fixes all 13 survived; on the tree at `c9c725b` all 13 are killed. The
gate was re-run whole by a verifier of pass 1.

## Verification

Pass 1, lens-split and full-scope, four fresh `sonnet` verifiers: three
over the 32 fixed rows (15, 13 with the class-kill row, 4) and one
connectedness reading of the object whole. 32 landed, 0 partial, 0 not
landed; deleted lines judged 45 of 45; rework share 2.0 % (368 changed
lines over 18,740). One new finding, minor (V-D-1: the adoption skill's
stage 4 row still calls the dump of a clone tracked; text the object did
not change).

Pass 2, residue-scoped as the contract's signature grants: one fresh
verifier re-derived the ground of V-D-1's disposition with read-only git
and read the text the object added and the fix commits changed for the
same wording family. No finding. Two consecutive passes without a major
or a not-landed row; no row of the round was ever partial or not landed.

## State of the round

77 rows: 32 `verified-landed`; 15 `refuted-with-reason`; 21
`out-of-scope-by-contract`; 3 `frozen-carried` (the fork below); 1
`accepted-residue` in a pre-ratified class; 5 security-class rows that
wait for the owner's word, each on its own (below). The ledger stays
open for those five. No blocker was ever open.

**Closure, 2026-10-04 (later the same day).** The owner signed the five
waiting rows, each on its own question, and decided the fork and the
candidates as recommended:
`docs/research/2026-10-04-round-445-owner-rulings.md`. The recount then
printed "round closable" and the ledger was closed as a residual-risk
close through the freeze of the three fork rows, which re-open in the
review of the amendment task #455 carries. The paragraphs of this
document that say "awaits" or "waits" describe the state before that
ruling.

## Security-class rows

Eight rows of the security lens. Three were fixed and verified: the
unbounded, unescaped negation line in R18's finding (S-1, batch B2); the
README row that said the permission member does nothing at all under a
`PATH` with an empty or relative component (S-4, batch B4); the clone
refusal's restore command (S-8, batch B1).

Five have a non-fix ruling. Each was re-checked blind by a fresh agent
given the finding and the object only. None is closed on the
pre-signature: an out-of-scope ruling of a security row is not
pre-signed at all, and the two refutations were not met by a re-check
that simply agrees. Each waits for the owner's own word:

| Row | Subject | Ruling | Blind re-check |
|---|---|---|---|
| S-2 (major) | §11.4's residue sentence names the opening `sh` and the other hook commands, and not the tools the plugin's scripts call by bare name inside themselves (reproduced: a planted `awk`, `git`, `head` and `sed` ran) | out of scope by NG-5: this reach is what task #446 records, and the owner ruled its cure on 2026-10-03 (each script rebuilds `PATH`; the members start `/bin/sh`) | partly holds, minor; fully recorded by #446; may wait for #446 |
| S-3 (major) | §11.4 says the dispatcher needs no such guard, while the dispatcher calls `head`, `wc`, `awk` and `sed` by bare name (reproduced) | out of scope by NG-5, the same reach | partly holds, minor; the sentence is true of the name `strk`; may wait for #446 |
| S-5 (minor) | a tracked research document describes how planted code runs through the hooks, before the cure lands | refuted: the document is the evidence base of the question the owner ruled on, §11.4 states the residue, and the recipe adds nothing a reader of the scripts lacks | holds as a fact, minor; the order in which the document and the cure reach a reader is the owner's call |
| S-6 (minor) | the session script reads the whole of `.claude/settings.json` into one awk string; a settings file of 1.5 million lines took 442 seconds against the hook's 20-second timeout | out of scope by NG-3: the scan is unchanged from the base commit | holds, minor; predates the change; no task records it; whoever writes that file can already add a `SessionStart` command of their own |
| S-7 (minor) | the deferral matches the words `strk prime` in any `SessionStart` command, so a member that only carries the words drops the hooks warning and the state | refuted: §11.1 states that the match is textual, and whoever writes that file can already place a command there | holds as behaviour, minor; predates the change, which narrowed it (the rule is still printed) |

## Out-of-scope-by-contract

Twenty-one rows, none hidden:

- **NG-5, the reach task #446 records** (3): T-1, T-2, H-1 — the same
  claim as S-2 and S-3 from the text and the runtime sides.
- **NG-2, text the object did not change: amendment candidates** (8):
  the R18 row's lead-in "the one file its value names" before a clause
  that names two homes (T-3); the ignore-file clause's silence on a
  symbolic link (T-6, beside task #455); §11.2's "every session" without
  §11.1's qualification (T-9); a sentence of §11.5 that still names
  §11.4's direct member (T-10); §9's stages 2 and 6 on the legacy copies
  (T-11) and stage 6's "a `.claude/rules/` entry" (T-12); what a deferred
  state past the output limit does (T-14); the session script's silent
  exit on a fault of the gate library, which §11.1 does not state (H-4).
- **NG-3, behaviour the object did not change: triage candidates** (7):
  the rule file's closing line "the state below" copied into an
  instruction file by the skill's option C (K-11); a byte-order mark
  before the heading hides the section from R18's recogniser (I-6,
  reproduced); the divergence recipe offers `load --force` whether or
  not the dump loads (I-7); the "reports no version" notice has no gate
  case (G-9); the interrupted-migration message still says "the tracked
  dump" (NB-101); two comments of the scaffold do (NB-102); the adoption
  skill's stage 4 row does (V-D-1).
- **NG-7, a risk an earlier validation already weighed** (1): the
  empty-database refusal names `load --force` when the dump itself is
  unusable (I-4).
- **NG-4, no behaviour changes** (1): a subsumed alternative in the
  permission member's guard (E-6).
- **NG-1, a recorded ruling: reversal candidate** (1): E-1 — a
  `.selftracked/.gitignore` saved with CRLF line endings is red under
  R18 while git still ignores every file it names (reproduced; `init
  --force` repairs it). The raw-line comparison is the owner's ruling of
  2026-10-03 and the code follows it; whether the over-report is still
  wanted for this spelling is the owner's to revisit, together with the
  fork below.

One refuted row is listed as a triage candidate all the same: under a
bare `.selftracked` directory with no database and no dump, the session
script names that directory's parent as the root where the verbs walk
further up (H-2, reproduced; §11.1 as applied states the script's
predicate, so the text is followed).

## Residue

One row, in pre-ratified class (A) of the contract — a test whose
assertion could be tighter while it still fails when the behaviour it
names is reverted: the seeded-roots clone test models a clone by copying
files and never asks git, so an ignore line that swallows a keeper
leaves it green (G-10). The golden `init` test fails in that case, and
the mutant that drops the keeper write is killed. Review by 2027-10-04.

A register row of an earlier round on another object passed its
review-by date on 2026-09-30 (`init-preserved-amendment`, V1-1); it
re-opens in the next round on that object and is not this round's.

## The fork frozen to the tracker

Three rows (T-5, T-16, NB-201) need a new sentence of the R18 row, which
the round may not write: its stated reason for the raw-line comparison
("git reads an ignore line as written") is true of a leading space only
— git still honours an entry followed by a trailing space or a carriage
return — and it does not say which characters continue the word
`selftracked` in a heading, where the code counts a hyphen, an
underscore and a digit. The options are worked out in
`docs/research/2026-10-04-r18-row-two-sentences-fork.md`; in both
questions the other options are contradicted by a ruling or by the
code's stated choice, and the recommendation is one light amendment
together with the clause task #455 keeps. The question is task #456, in
review; story S3 is blocked on it as the contract prescribes.

## Awaiting the owner

1. The five security rows above, one word each.
2. Task #456 (the fork), and with it the reversal candidate E-1.
3. The eight amendment candidates and the eight triage candidates
   (seven out-of-scope rows and H-2): no task is filed for any of them
   without the owner's word.
4. S3's `story done`: not run. The story is blocked on #456, and its
   closing round still has security-class rows open.

## Gates

`make gates` exited 0 before each of the five batch commits, before
`7bdc1a0` (the fork document and its tracker records) and before the
commit that adds this document.

## Limits of this round

- Nothing was observed in CI or in a live harness session: the hook
  scripts were run directly with the plugin root pointed at a copy.
- The byte-count case of the plugin gate is decided by a shell that
  counts characters under a UTF-8 locale; on a shell that counts bytes
  in every locale the fixture reports its plant as not run. No Linux run
  was made.
- git's reading of ignore lines was measured with git 2.54.0 on this
  machine only.
- The harness's handling of a hook that passes its timeout, and of
  `PATH` when it starts a hook, was not re-measured.

## Retro

Stops: none of the contract's kind (no blocker, no live question); one
compaction mid-round, resumed in the same run folder. Near-stops: a
criterion script of the orchestrator's own that could never pass (it
looked for the word "tracked" in a message that prints the path
`.selftracked`), found when the first batch came back and corrected with
its failing baseline re-taken; a scope note to the connectedness reader
that named two proposals which do not exist, which the reader reported
instead of guessing. What helped: executors before any ruling; criterion
scripts with a recorded failing baseline; the mutation gate with a
baseline in which every mutant survived; batches cut by file, so that
five fixers produced no finding of fix-application origin. To refine: a
criterion script is run against its own expected-pass fixture before the
batch is dispatched, not only against the failing tree; a scope note's
file names are globbed before the verifier is spawned.
