# Critic round #386 — the tracker arrives as a plugin (story S3): outcome

Date: 2026-10-03. Object: the net change `git diff 9f119b0 864d99a` —
story S3 of epic `plugin-implementation`, eighteen object commits by
the contract's count, 108 object files (38,141 lines at the pin): the applied specification text of
revisions 3.164-3.171, the plugin directory, the narrowed `init`, R18
and R19, the gates, the riders and the cutover. Pin `864d99a`. The
tracker files `.selftracked/dump.sql` and `STATE.md` are not object.
Mode `impl`, review tier FULL. The round ran autonomously under a
pre-signed contract (Non-Goals NG-1 to NG-8; a stopping rule of one
round, at most seven fix batches and at most two verification passes;
the lens panel and the commit sanction; all signed in the drafting
session, none decided live). Run `2026-10-03-092118-386-plugin-s3`. No
round telemetry.

One contract amendment was recorded; it restates the privacy-gate
answer and touches no signed field.

## What the round did

Eight lenses, one `sonnet` critic each: T the applied spec text against
the rulings and the corrected proposal; H the hooks (delivery, gate,
silence); K the adoption skill and the agent contract; I `init` and
R18 on fresh and old repositories; G the gates; A the riders, the
cutover and the record; E empirics (commands for executors and a
mutation sweep); S security-and-leak (the declared security lens, given
by the owner). The critics raised 131 findings (32 major, 99 minor, no
blocker).

Before adjudication every critic's confirm-or-kill commands were
executed on scratch copies by executors; lens T's read-only commands
were run by the orchestrator. Of the 131, 116 stand upheld; adjudication also built
one class-kill row (CK-1, below) and assigned the profile for a large
round. The fixers' noticed channel added 25 rows (NB-1 to NB-25) and
the two verification passes 19 (V-A to V-E), for 176 rows in all.

## The fix batches

Seven batches and the one micro-batch the contract allows beyond them,
each applied by a separate fixer with no shell, each committed by
explicit paths after its criteria, the mutation gate and `make gates`
passed:

| Batch | Commit | What it carried |
|---|---|---|
| B1 | `3b4b06b` | ten defects of the plugin's hook scripts: the binary-absent branch, the gate from a subdirectory, the gate's own call journalled as hook traffic, the deferral scoped to the SessionStart member, a payload at the read bound, JSON escapes, the command taken from `tool_input`, the pin read from the plugin root, a gate library that cannot be sourced, a version line that fails the character test |
| B2 | `16b6668` | the plugin gate runs the session script and the dispatcher on their working paths; the refusal ends as section 11.5 quotes it; the hooks find `strk` by walking the absolute components of `PATH` and run it by that path |
| B3 | `e5cbb82` | the gates and fixtures pin what they did not: the sh fence, the pin's dots, each repair alternative, the fragment's plugin key, a folded description, the old name behind `./`, `.exe` and a `=`-valued flag, the CLI resolving in CI, the installed-copies counts |
| B4 | `2b7cc1b` | `init --force` creates no seeded root; R18's `claude_md` takes either project home; the section is a heading, not a mention; the ignore file is written before the database and never through a link; `verify` reads only regular files; the R18 predicates' untested branches; the staging test; a machine-path test over the shipped texts |
| B5 | `a8ec49a` | ten corrections of the adoption skill against section 9 |
| B6 | `e3e807d` | the rule text, the plugin README, the agent contract and five further points of the skill, with the disclosure that the approved `strk epic close` runs the criteria the tracked dump carries |
| B7 | `e4f432b` | the riders and five proposals' Status sections, with the tail of noticed minors |
| MB1 | `1c0b7b3` | three corrections of the round's own fixes |

Two fixes needed a second pass inside their batch: the `PATH` lookup of
B2 (the first form relied on `command -v`, which under one shell
answers an absolute path for an empty component) and one lint finding
in B4. One row (A-11) came back as criterion-unworkable, was
re-adjudicated and landed in the same batch. One upheld finding (A-5)
was the adjudicator's error: its fix changed a correct count, the first
verification pass caught it (V-D-1), and the micro-batch restored the
text; A-5 closed as refuted.

## Class-kill: unpinned-condition (gate CK-1)

Lenses E and G showed that many conditions of the plugin's scripts and
of the gates could be reverted with every gate green. The round built a
mutation gate in its run folder: 27 mutants over the session script,
the dispatcher, the version gate, the shim, three gates and one Go
package, each reverting one stated condition, with unmutated controls.
At baseline all 27 survived; after batches B2 to B4 all 27 are killed,
and the gate was re-run after every later batch (27 of 27 each time).
The gate is the round's instrument and is not a tracked file; what it
pinned lives in `scripts/check-plugin.sh`, three fixtures and two Go
tests.

## Verification

Pass 1 was lens-split and full-scope: four fresh verifiers over the 97
ids the seven batches fixed (duplicates included) and a fifth for the
connectedness reading. Verdicts 97 LANDED, 0 PARTIAL, 0 NOT LANDED;
198 of 198 deleted lines judged; 19 new findings, all minor. The rework
share was 3.5 % (1,337 changed lines in files that existed at the pin,
of 38,141), under the 5 % threshold for a full re-inspection.

Pass 2 was residue-scoped, as the contract grants: the micro-batch's
three ids and one duplicate, with a targeted connectedness check of
what that commit changed. Verdicts 4 LANDED; no new finding.

Two consecutive passes without a major or a NOT LANDED: the convergence
signal is met, at the same point where the stopping rule's limits are
reached (seven of seven batches, the micro-batch, two of two passes).

## State of the round

176 rows: 100 `verified-landed`; 10 `refuted-with-reason`; 1
`refused-user-signed` on the pre-signature (S-14, below); 10
`out-of-scope-by-contract`; 15 `accepted-residue` in the pre-ratified
classes; 26 `frozen-carried` (the forks below); 14 `awaiting-signature`.
The ledger stays open: the recount prints "round awaiting ratification"
for the fourteen. No blocker was ever open.

The share of findings caused by a batch's own fix was high in several
batches (fifteen rows carry the fix-application origin; the recount
printed its advisory after B6 and again at the end). The contract's
answer for that advisory is to continue and list it here.

**Closure, 2026-10-03 (later the same day).** The owner signed the
fourteen waiting rows: the twelve minors in two acts of at most ten, and
S-17 and V-E-8 each on its own word with its re-check (S-17 with a
lockfile as the cure, task #438; V-E-8 cured by fork 9, task #437). The
owner decided all nine forks as recommended below; question task #428
is closed and the work is tasks #429 to #437, one per fork, in whose
review rounds the 26 frozen rows are re-opened. The recount then printed
"round closable" and the ledger was closed as a residual-risk close
through the stop rule's freeze. The paragraphs of this document that
say "awaits" describe the state before that ruling.

## Security-class rows

Fixed in the round and verified: S-2, S-3, S-4 (the dispatcher's read
bound, extractor and escapes), S-5 and S-6 (which `strk` the hooks run
and where the pin is read), S-7 and S-8 (the README's table of what
runs; the offered commit), S-9, S-12 and S-13 (with I-9 and E-17), S-15,
S-16, S-18.

- **S-9** — the allow list approves `strk epic close`, which runs the
  criteria the tracked dump carries. First ruled out of scope (the
  provenance gate belongs to open task #421 (a refusal before running
  a criterion that arrived through `load`), the disclosure of what runs
  on the machine to #420, and the allow entry to #424 (the adoption
  stage's explicit allow list)). The blind re-check disagreed on one part: neither the
  plugin README's table nor stage 7 of the skill disclosed it, and no
  task held that. By the contract's answer for a disagreeing re-check
  the row took the stricter route and the disclosure was added (B6).
  Both positions are recorded for the owner.
- **S-14** — a checksum line that can pass on a missing file: refuted;
  a blind deterministic probe by another actor agrees; closed on the
  pre-signature for that case and listed here.
- **S-1** (with H-5, E-14, NB-25), **S-11** (with G-17), **S-10** —
  upheld, not fixable without a specification sentence; frozen with the
  forks below (forks 7, 8 and 5).
- **S-17** — the merge-gating CI job installs a pinned npm package
  whose install scripts run. Upheld, minor; a blind re-check holds. Not
  fixable here: nothing on this machine observes CI. Awaits the owner's
  word; the researched options are under "Awaiting the owner" below.
- **V-E-8** — the PermissionRequest hook member the plugin ships runs
  `strk` by its bare name, the hazard S-5 removed elsewhere. Upheld,
  minor; a blind probe by another actor confirms that with an empty
  `PATH` component a `strk` file of the working directory runs. The
  member's text is quoted by section 11.4 and held equal by the
  settings fence, so the cure is an amendment. Awaits the owner's word
  (fork 9).

The recount reports the security class as due for a class-kill (three
rows the adjudicator marked: I-9, E-17, V-E-8) with no kill in flight;
by the procedure a third recurrence goes to the owner, and it is listed
here.

## Out-of-scope-by-contract

Ten rows, each disposed by a signed Non-Goal: T-2, T-13, I-2, K-16 and
NB-15 (where `STATE.md` is written and the key for that choice: open
task #423); G-8 (the release-tag step cannot run before the first tag);
A-14 (a commit message of the object, NG-2); A-15 and A-17 (README
statements about routes and platform behaviour that exist only after
publication); A-16 (the marketplace fragment in this repository's own
settings, NG-8).

## Residue

Accepted on the contract's pre-signature (minors only):

- class A, a test that could be tighter while it still fails on the
  named reversal: G-9, G-16 (with E-8), NB-9, NB-10 (with V-B-1),
  NB-12, V-A-1;
- class B, a record inaccuracy that misleads no reader about behaviour:
  A-12, A-13 (two commit messages), NB-21 (with V-D-2: one row of the
  entity-state reference still cites revision 3.163 for the ignore-file
  amendment), NB-22, NB-23;
- class D, a platform this machine cannot produce: V-A-3 (the
  dispatcher's JSON scan takes 1.2 to 1.4 s at the read bound here,
  against a 5 s hook timeout; other awk implementations not measured).

## Awaiting the owner

Fourteen rows, nominated and not ratified. Twelve are minors outside
the pre-ratified classes, found after the batches were spent; each is a
small text or message correction:

| Row | What |
|---|---|
| V-C-1 (with V-E-2) | stage 4 of the skill stops on the text of a root `STATE.md` that no stage reads |
| V-C-2 | the stage-3 `PATH` check runs a login shell that is not interactive |
| V-E-1 | no branch for a refusal at stage 4's stop |
| V-E-3 | stage 6's default keys on a root `CLAUDE.md` only |
| V-E-4 | two code comments and `init`'s help text say `init` writes into no adopter-owned file |
| V-E-5 | the new refusal's message says to run `init` again where `init --force` is the repair |
| V-E-6 | stage 4's clone row and a tracker older than the instance ignore file |
| V-E-7 | the dispatcher's header comment still says "on a green gate" |
| V-E-10 | two READMEs keep "nothing of yours is written without a question" beside the root `STATE.md` clause |
| NB-19 | the agent contract's "which of the two cases" after two shape bullets |
| NB-24 | route B's platform-dependent lines when chained |

and two are the security rows S-17 and V-E-8 above.

**S-17, researched.** The package has no runtime dependency; its eight
optional platform packages are pinned by the package itself to the same
version. `--ignore-scripts` leaves a stub that exits 1, so the gate
would always fail. The job's token is read-only and the workflow
references no secret (`.github/workflows/ci.yml:22-23`). Options: keep
the version pin alone; a small committed lockfile with `npm ci`, which
verifies an integrity hash of each unpacked package; a separate job
with no token; dropping the CLI validation from the merge gate, which
section 16 binds. Recommended: the lockfile. Everything about the
runners' behaviour is unverified until a CI run.

## The forks frozen to the tracker

Twenty-six rows need a sentence of the specification, or a behaviour,
that no ratified text or ruling holds; the round may not write one. Each
was researched after the last pass (one fresh researcher per question,
key facts re-read in the main session). They are filed as one question
task in `plugin-implementation` (#428), and story S3 is blocked on it.

**Fork 1 — seven wording defects of the specification (T-1, T-4, T-5,
T-6, T-9, T-10, A-10 with NB-23).** *Question:* may seven sentences be
corrected to what the surrounding text and the code already say?
*History:* the plugin amendments inserted the stage list and narrowed
`init`; seven neighbouring sentences were left behind. *Stakes:* none
changes a rule; left alone, the text contradicts itself in each place.
*Finding:* dissolved — each has one forced correction: the `--force`
paragraph names the ignore file beside the hooks (`init` writes it on
every run that proceeds, `internal/scaffold/scaffold.go:296-316`);
stage 3 cites section 11, which names the channels, not section 16; "It
prints the per-machine activation" names `init`; "task #234's stage 1"
is glossed as the first stage of the owner's ruling; the 3.168 history
entry says "the only copies an adopter runs"; stage 9 names stage 4's
`adopt.gitignore = merged`; the entry that commit `1e83e98` created
names the light amendment. *Recommendation:* one light wording
proposal, or two if the delta passes the light cap.

**Fork 2 — what R18's instruction-host row names (T-3 with NB-14,
V-B-2).** *Question:* which files does each `adopt.instruction_host`
value name, and what is "the selftracked section"? *History:* the row
says "the file its value names" (`docs/v0-spec.md:3428`) and names
none; the skill offers two homes for `CLAUDE.md`; the round made the
code accept both and read the section as a heading that begins with the
word (B4). *Stakes:* without the sentence the code's reading has no
text to be checked against. *Options:* (A) an exact Markdown grammar in
the spec, code changed to match; (B) the row names the files and the
heading form and states the remaining corners (an indented code block,
mixed fence markers) as a best-effort ceiling, as R11's row does, code
unchanged; (C) name the files only. *Recommendation:* (B), a full
proposal (the second home widens what R18 accepts).

**Fork 3 — three hook outcomes the specification does not state (T-7,
H-15, V-A-2).** *Question:* should sections 11.1 and 11.5 state what
the scripts do in a subdirectory session, past the output cap, and for
a binary that reports no version? *History:* an earlier adjudication
ruled the one-line subdirectory outcome and pre-decided the pointer
past the cap (`docs/research/2026-10-02-plugin-pitfalls-adjudicated-a.md:40`,
`:45`); the sentences were never written. *Stakes:* three behaviours
with no text; the 8,000-byte threshold lives only in a script comment,
and the measured headroom under the harness cap is small.
*Finding:* largely dissolved — the scripts follow the earlier rulings
and the spec's own class definition; changing them is contradicted.
*Recommendation:* three sentences stating the behaviour, no code
change; full class, because a threshold enters the text.

**Fork 4 — the rule text against section 11.2 (H-14 with K-5).**
*Question:* the rule every session receives carries four clauses
section 11.2 does not state, while the text says the rule is that
section's "and nothing more": trim the rule or widen the section?
*History:* the clauses come from the scaffold's rule template and were
added after incidents (two verbs that read like readers and write); a
Go test pins them phrase by phrase
(`internal/scaffold/content_test.go:608-625`). *Options:* (A) trim the
rule — saves about 800 bytes per session, weakens a pinned test, and
the warning survives only in the on-demand skill; (B) widen section
11.2 by one paragraph naming the four clauses — shipped bytes
unchanged; (C) drop "and nothing more" — removes the only textual
guard. *Recommendation:* (B) with a test that holds the rule text to
the section.

**Fork 5 — the plugin-free SessionStart hook prints no rule (K-2 with
S-10).** *Question:* a repository that commits the plugin-free member
gets the state from it and the rule from nowhere, because the plugin's
hook defers to the member entirely: which side moves? *History:* the
member is the old scaffold's state-only command; section 11.1 has the
plugin defer "so no session hears the rule twice"; the spec and the
skill promise "the rule and the state" from the member
(`docs/v0-spec.md:4294-4297`). The fragment's command is held by no
equality gate. A plugin-free session still receives rule text through
the instruction host of stage 6, options A to C. *Options:* (A) the
committed command also prints the rule — a second hand-kept copy and a
new gate, or a binary change; (B) the plugin's hook keeps printing the
rule and defers only the guard and the state; (C) drop the deferral —
the state prints twice. *Recommendation:* (B), with the promise
corrected to "the state"; full class.

**Fork 6 — class roots across a clone (I-1 with NB-16).** *Question:*
the seeded roots are empty directories git does not track, so a clone
is red on R2 for each: who carries them? *History:* reproduced on a
throwaway tracker (five R2 lines after clone and load). The spec says a
tracked README carries the roots through a clone
(`docs/v0-spec.md:2330-2332`) and, since the plugin amendment, that
`init` no longer writes the READMEs (`docs/v0-spec.md:4099-4100`). An
earlier ruling rejected verbs that create untracked directories and
made "R2 reports the row" the contract. *Options:* (A) `init` writes
an empty tracked placeholder into each seeded root; (B) `load` creates
missing roots — against the earlier ruling; (C) R2 exempts an absent
root — weakens the detector; (D) the skill writes a placeholder for a
root the adopter maps. *Recommendation:* (A) and (D) together, split by
who owns the root; full class.

**Fork 7 — the red gate's repair allowlist (S-1 with H-5, E-14,
NB-25).** *Question:* the allowlist bounds the first word of each
segment, so repair verbs pass with any arguments: is the gate a
security boundary? *History:* the ruling behind the gate calls it a
mechanical restriction against an agent ignoring an instruction and
leaves reads and edits working
(`openspec/changes/the-plugin-pins-the-binary-it-was-released-with/proposal.md:13-22`);
no text claims containment, and file edits stay open under red.
*Options:* (A) keep the allowlist and say in section 11.5 and the
README that it is a guard, not a sandbox; optionally exclude `#`, which
today lets a chained call skip its tail in silence; (B) a per-verb
argument grammar — refuses legitimate installs and still contains
nothing; (C) exact command templates — the plugin holds no asset list.
*Recommendation:* (A); light without the `#` change, full with it.

**Fork 8 — the instance ignore file: a negation, and the new refusal
(S-11 with G-17; NB-13).** *Question (a):* R18 checks that the
template's entries are present; a later `!/db.sqlite*` leaves it green
while git no longer ignores the database (reproduced). *Options:*
refuse a line that negates a template entry and state the remaining
ceiling; ask git instead of reading text; state the ceiling only.
*Recommendation:* the first; full class. *Question (b):* the refusal
`init` gained for a non-regular ignore file is uncoded, so it exits as
an environment error, and its message names a repair that an existing
tracker refuses. *Finding:* the spec enumerates no token list for
`init`, so a code needs no amendment by precedent. *Recommendation:* a
code beside `exists` and `clone`, exit 1, and a message naming
`strk init --force` (this also settles V-E-5).

**Fork 9 — the PermissionRequest member (V-E-8).** *Question:* how is
the bare-name call cured, given that section 11.4 quotes the member?
*History:* the hook environment's `PATH` is undocumented; the member
only counts and never decides. *Options:* (A) route it through a
plugin script that uses the resolver — the spec then quotes no
executable text; (B) an inline guard that does nothing unless every
`PATH` component is absolute — the same text in the spec and in
`hooks.json`, the fence unchanged (probed: it runs no working-directory
file under sh and dash); (C) accept and document; (D) drop the member —
loses the count. *Recommendation:* (B); full class.

## Other items for the owner

- **Readings made by fixers where the specification is silent:** the
  value recorded for a manual install (`release_download` or
  `path_incumbent`), for a refused host diff (`plugin_only`), and when
  `adopt.session_delivery` is `none` (K-13); the heading match is
  case-insensitive (I-5); `verify` follows a symbolic link for the
  instruction and settings files and not for the instance ignore file
  (S-13).
- **A-2's open point:** this repository's own deny entry was narrowed
  to the instance by the cutover; whether it keeps a wider one is the
  owner's.
- **A-16:** the marketplace fragment is absent from this repository's
  settings until the first publication.
- **H-3 beside #338:** the gate's own version call is now journalled as
  hook traffic, which touches open task #338 (the plugin's session hook runs
  `strk prime` without the caller marker).
- **Test-design rows:** the tests added by B4 carry no new case id; the
  reference pass after the round (#427, the scaffold card of the
  entity-state reference shrinks to what `init` still writes) is the
  natural place.
- **The installed plugin copy** (corrected the same day): this item
  said the running session's hooks come from the cached copy and named
  `claude plugin update selftracked@selftracked` as the next step. Both
  are wrong; the probes are in
  `docs/research/2026-10-03-plugin-update-needs-a-version-change.md`.

## Gates

`make gates` exited 0 before each of the eight commits, last at
`1c0b7b3`.

## Limits of this round

- Nothing was observed in CI or in a live harness session: the hook
  scripts were run directly with the plugin root pointed at a copy.
- The dash runs are this machine's dash; no Linux run was made.
- The fork research re-derived facts from files; where a researcher
  marked a point "not checked" (the harness's handling of `PATH`, the
  runners' npm, byte sizes of undrafted proposals) it stays unchecked.
- Twelve small corrections wait in the residue queue because the batch
  limit was reached; none is hidden, and none changes a rule.

## Retro

Stops: none of the contract's kind (no blocker, no live question); one
compaction mid-round, resumed in the same run folder. Near-stops: a
fix that relied on one shell's `command -v` answer; an adjudication
that upheld a wrong count; a batch limit that left twelve one-line
corrections unapplied. What helped: executors before any ruling;
criterion scripts with a recorded failing baseline; the mutation gate;
the noticed channel (25 rows, four of them real defects of fresh
fixes); the connectedness reading (ten rows). To refine: a criterion
that corrects a count re-derives it per commit, not over the object's
whole diff; a text batch is followed by a connectedness reading before
the batch limit is spent; the micro-batch allowance is sized against
the share of fix-application findings a text-heavy round produces.
