# Critic round #461: rulings on the items left to the owner

**Question.** Critic round #461 (outcome:
`docs/research/2026-10-07-461-critic-round-outcome.md`) left to the owner
the three items the contract reserved (Q6, Q13, Q14), five residue rows
nominated after its first verification pass, six fork tasks (#462-#467)
and one architectural risk named at its close (NB-401). The five
security-class rows were signed by the owner, each on its own question,
later the same day (the last section).

**How the answer was reached.** On 2026-10-07 the owner delegated these
decisions to the session (recorded by meaning: decide the three reserved
items yourself through separate researchers; do the same for the
residue rows, the six tasks and the risk; take the tasks into work
together with the fixes that survive), and set the standard for them:
no over-engineering — first establish whether the risk a fix guards
against is real and how much it matters, and reject elaborate mechanics
that serve only a hypothetical, rare case. Each item went to a separate
researcher; then a separate agent attacked every recommendation against
that standard and against the process cost of the fix (the review tier
of `.claude/critic-lenses.md` §0 and the proposal size classes of
`openspec/README.md`). The session re-checked the premises the rulings
rest on: no release tag exists (`git tag` prints nothing); the stage-5
text of the adoption skill and §9 prescribe `git mv`, and no test pins
that command; the dispatcher's 262,144-byte read bound appears nowhere in
the specification; no proposal-size gate exists in `scripts/` or the
`Makefile`. Nothing is implemented by this document; what each ruling
owes is named beside it.

**Outcome in one line.** Three wording fixes and one stage-5 fix go into
the next batch; every fix that would need a code or hook change, and so
a FULL critic round of its own, is deferred to the first change that
already pays for that round; one task is closed; the size ceiling stays.

## Fixed in the next batch

1. **#462 — stage 5's move of a `STATE.md` git does not track.** Real
   and frequent: every fresh adopter who answers "root" at stage 5 runs
   `git mv` on a file nothing has staged yet, and git refuses (exit 128,
   reproduced twice). Nothing is lost, but the offered answer cannot run
   as written. Ruling: the minimal cure — the move is `git mv` when git
   tracks the file and `mv` otherwise, and the stage stops and asks when
   the destination already exists (a plain `mv` overwrites silently,
   reproduced). One clause in §9 stage 5 and the skill's stage 5; no
   restored stage-4 stop, no code. The attack on this item held the stop
   unnecessary as a rule; the ruling keeps it as one clause because the
   plain `mv` the cure introduces is what overwrites, and `git mv` never
   did. A proposal (it adds a rule), reviewed at the MEDIUM tier — a
   judgment between LIGHT and MEDIUM, taken upward.
2. **One shared wording amendment for §6.2, §9 and §14** (carrier: task
   #466), LIGHT tier if the bundle fits the light size cap, otherwise
   MEDIUM:
   - **#466:** §6.2 says `criteria add` and `edit` open the approval
     record "before their transaction"; the code opens it inside, and
     every failure is still met before any write (a directory, a FIFO, a
     link and an unreadable file at the record path were each refused
     with no row written). The sentence takes a wording true of both
     orders, "before the row is written".
   - **#467:** "in no clone" (§9, §14) beside "absent from every other
     clone" (§6.2) are not contradictory — the record lives in the
     clone's git directory and git never carries it — but one fact gets
     one wording; it rides as a passenger.
   - **Q13 — ADR 0001 and the approval record's refusal class.** The
     refusal touches nothing ADR 0001 promises: the record lives under
     the git common directory, never under `.selftracked/`, and a
     symlinked `.selftracked/` keeps working (reproduced). The ADR's
     decision is not reversed, so no new ADR and no edit to the ADR
     (ADRs are not corrected in place). The specification never states
     the relation, so critics rediscover it; one §6.2 sentence states
     it.
3. **The test design's revision 105** (task #468; wording, no round): row
   TC-REG-25 and its revision-104 paragraph say the import-planted bare
   `$ ` row is refused until this machine approves it, while the test asserts
   that `criteria approve` refuses that shape `usage` and `criteria edit`
   is its repair (residue rows V-D-2 and G-19); rows TC-SCAF-60 and
   TC-SCAF-62 describe the plugin-free SessionStart member before it
   printed a failed `load`'s refusal ahead of the unavailable line
   (residue rows V-F-1 and V-C-1). The row texts follow the tests; no case
   count changes.

## Deferred, each with its trigger

4. **Q6 — the pre-commit's two "not bypassable as RED" lines (task
   #469).** True as a label in the hook that introduced it (the branch is
   not a verify RED), false as a claim under `STRK_SKIP=1`, which the hook
   honours before `verify` runs. Seen only when `verify` cannot run or
   `prime` fails, and the misreading errs toward caution. A reword touches
   the hook template, its golden and installed copies, the test pins and
   §9, which is a FULL round on its own. Trigger: the next change to the
   generated pre-commit; the reword rides that change.
5. **V-A-1 — no tracked test pins the approval line written after a failed
   post-commit tail (task #470).** The behaviour is correct and the gap is
   real (a mutant that drops it leaves `go test` green); a regression
   would cost the author one `criteria approve` and loses no data; the
   tail failing is rare. A prototype of about twelve lines in
   `internal/cli/testdata/criteria-approve.txtar` kills the mutant.
   Trigger: the next change to the `criteria` write path, or the next FULL
   round over the binary, whichever comes first.
6. **#463 — `prime`'s migration line when the dump was not rewritten.**
   The state needs a database one schema behind and a sidecar that already
   disagrees with the dump; with no release, it cannot arise until a
   schema after v3 exists. A cure also reads the migration gate's own
   stderr notices for the same state. Trigger: the first schema version
   after v3 is drafted.
7. **#465 — the scripts and the shim when the PATH-guard library is
   missing.** Reached only through a damaged or hand-edited plugin
   directory; the hooks fail open silently and the shim's line sends the
   user to install a binary they may have. The fail-open behaviour is
   already pinned by the plugin gate. Trigger: the next change to the shim
   or §11.4's shim clause, where the line becomes neutral.
8. **NB-401 — the PreToolUse dispatcher's payload scan (task #471).** The
   scan is quadratic in the payload and crosses the hook's 5-second
   timeout between about 150 and 250 KB of a single Bash command,
   depending on its escapes (on this machine a 207,834-byte heredoc took
   2.49 s, an escape-dense one 4.8 s at 150 KB and 10.4 s at 200 KB); a
   payload that reaches the 262,144-byte read bound is not scanned, and a
   red gate refuses it. Only Bash calls reach this hook, and a single
   command of that size is rare (whole files are written with the Write
   tool, which this hook does not see). What Claude Code does on a hook
   timeout was not verified. Accepted for now; the cheapest cure, if one
   is wanted, is a lower read bound, not a rewrite of the scan. Trigger:
   the next change to `plugin/scripts/pre-tool-use.sh`.

## Closed or kept as is

9. **#464 — a root `STATE.md` with the marker written before the binary
   rename.** That marker existed from 2026-07-20 to 2026-09-07, no
   release carried it, and the generated pre-commit rewrites the file on
   every commit, so a tracker heals at its first commit with a renamed
   binary. A file left over is an orphan copy beside the instance's; the
   instance's copy is read and `verify` stays green. Closed WONT-DO;
   reopened if an adopter reports one.
10. **Q14 — the proposal size-class ceiling.** Kept at 16,384 bytes with
    no new sentence. Since the ceiling was set, 63 proposals have been
    written; two exceed it, by 18 and 85 bytes, both through lines added
    after they were applied, and the accepted size-gate proposal checks
    only unapplied ones. No gate exists yet that could misfire, and no
    harm from authors trimming toward the ceiling was found. When the
    size gate is built, its commit states that the ceiling binds at the
    applying commit.

## The five security rows

Each was put to the owner as its own question after a blind re-check
that held; the owner answered each (recorded by meaning).

11. **S-2 (with H-1, T-2, E-4) — the PreToolUse correlation member calls
    `strk` by its bare name, without the guard its PermissionRequest
    sibling carries.** The member runs a planted `./strk` only when the
    user's `PATH` holds `.` or an empty component, correlation is on and
    the repository is hostile. Signed: accepted as an assumption — the
    user's `PATH` holds no `.` and no empty component — with no guard
    added, and §11.4's residue sentence names the assumption (task
    #472).
12. **S-5 — the approval record's trust is not tied to the account that
    wrote it.** A process that can write the git directory can already
    run code through its hooks, so an owner or mode check closes
    nothing. Signed: accepted, nothing changes.
13. **S-6 — a tracker nested in another repository shares that
    repository's record.** An approval is keyed to a command's text, not
    to the directory it runs in; the nested layout is rare. Signed: accepted, nothing changes.
14. **S-7 — the `PATH` guard keeps every absolute component and §11.4
    does not say so.** Signed: one sentence in §11.4's residue states
    that absolute components are kept (task #472).
15. **S-8 (with T-7) — §14 and the two READMEs present the approval
    record as the gate without its residual.** Signed: one sentence in
    §14, `README.md` and `plugin/README.md` — the record guards against
    committed or imported criterion text, not against a process, an
    agent included, that can write under the git directory (task #472).

Task #472 rides the next batch with #462 and shares its MEDIUM round.
