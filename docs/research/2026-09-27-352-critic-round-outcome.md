# Critic round #352 — telemetry S6 tails, S7 and S8: outcome

Date: 2026-09-27. Object: the combined change set named by task #352 (the
FULL round of #337's step 7): story S6's tails `9740d9e`; story S7's
`475c3c0` and `66abd9d`, plus the hook half of the spec-text commit
`79352ca` (the pre-commit marker line and the SessionStart command in the
settings template and their goldens); story S8's `26e6358`, `afe3fc4`,
`7fbb627`, `6b55841` and `fe1108a`; and #347's `4dbb4af`. That is 47 files
outside the dump, `STATE.md`, the spec and `openspec/`. Pin `4d2b275`
(HEAD at open, a bookkeeping commit after the range). Read against
`docs/v0-spec.md` §6.1, §6.2, §8.6, §9, §11.1, §11.4, §14 and §16 as they
stand at the pin, and against the two applied proposals
`openspec/changes/the-journal-record-names-its-shape/proposal.md` (S7) and
`openspec/changes/the-journal-record-carries-correlation/proposal.md` (S8).
Mode `impl`, review tier FULL (hooks, the dispatcher and scaffold
templates, per `.claude/critic-lenses.md` §0 and both proposals' Status
sections). The owner signed the round contract's Non-Goals and stopping
rule live, added `79352ca`'s hook half to the object, and sanctioned the
orchestrator's batch commits. The critic-ledger plugin copy used was the
installed snapshot `0.4.0-dev.20260921.9afbee3`. Run id
`2026-09-27-202144-352-telemetry-s6-s8`; no round telemetry.

## What the round did

Six lenses, one `sonnet` critic each: the correlation hook (H), record
shape 2 and the `--x-corr` flag (X), the S6 storage tails and the shell
hooks (W), conformance to the two applied amendments (A), empirics —
commands for executors (E), and security-and-leak (S, the declared
security lens). Four questions from #352's note went to the critics as
questions, not findings (below).

Before adjudication, four fresh executors ran the critics' own commands
on scratch copies, each against a binary built from the pin: the hook
under a newer tracked dump and through the shipped wrapper, the
PermissionRequest half on a compound command, a 100 MB stdin payload, a
symlinked correlation marker, the flag as another flag's value, a refused
`telemetry hook` call, every §11.4 branch of the hook, journal read-back
per route in a fresh tracker, and two mutation probes. The orchestrator
added two probes of its own: a scratch repository settling how
`git rev-parse --git-path hooks` resolves a relative `core.hooksPath`
from a subdirectory, and a compiling form of one mutation the executor
could not build.

The critics raised 18 findings (1 blocker, 11 major, 6 minor); the two
fixers noticed 3 more beside their batches. Of the 21 rows:

| Terminal status | Rows | Ids |
|---|---|---|
| verified-landed | 6 | H-2, X-1, S-1, E-4 (a duplicate of S-1), S-2, E-1 |
| refuted-with-reason | 11 | H-1, X-2, W-1, W-2, E-2, E-3, E-5, E-6, E-7, NB-102, NB-201 |
| out-of-scope-by-contract | 4 | W-3 (NG-1), A-1 and A-2 (NG-2), NB-101 (NG-3) |

Two fix batches, both committed by the orchestrator after `make gates`
and `make lint` exited 0 and the round's executable criteria passed:

- `fdbdb23` (B1: H-2, X-1, S-1, E-4, S-2). The PermissionRequest half now
  counts a request only when a simple `strk` command carries the flag as
  the dispatcher recognises it. A token that a preceding value-taking
  flag reads as its own value is that flag's value, never the hidden
  flag: the recognition resolves the sub's flag set from the registry,
  and `telemetry hook` strips against the same registry. `telemetry
  hook` bounds its stdin read at 4 MiB, so a longer payload takes §11.4's
  fault route. The correlation marker counts only as a regular file. The
  batch's first form failed `make lint` (one magic number) and was
  corrected by the same fixer before the commit.
- `caa0bfd` (B2: E-1). A hook test puts a byte-for-byte copy of the test
  binary on `PATH`, so §11.4's same-binary comparison is reached.

One verification pass, a fresh `sonnet` verifier that was not shown the
fixers' reports: 6 LANDED, 0 PARTIAL, 0 NOT LANDED, no new finding, 20 of
20 deleted lines judged. The rework share was 1.81 % (289 changed lines
over 15,945 object lines at the pin), under the full re-inspection
threshold. The profile was F (6 confirmed findings), no row was ever
PARTIAL or NOT LANDED, and so the second pass was skipped by default.
Exit family: clean-streak.

## The four questions from #352's note

- **Q1 — the `touched` vocabulary.** §6.1 names eight types, among them
  `criterion` and `link`. The mapper `touchedOf`
  (`internal/verb/telemetry.go`) types an entity by its events row: a
  `criteria` event's entity is its epic, and a `link` event's entity is
  the link's target. So neither type is ever produced, and the S7 guard's
  typing table pins that mapping. §6.1 says the types are drawn "from the
  closed set", which an unused member does not contradict. Whether a
  `link` call should also list the artifact, and a `rel add` call both
  tasks, is a question for the spec, not a code defect.
- **Q2 — the version gate.** `telemetry hook` passes §8.6's version gate
  like every verb, because §11.4 does not exempt it. Against a newer
  tracked dump the raw binary exits 2 and prints nothing. The shipped
  command still exits 0 (finding H-1, refuted). The first run after a
  binary upgrade can migrate inside the hook. That run is bounded by the
  hook's 5-second timeout and is crash-safe by §8.6's sentinel. The
  gate's own cost on the fast path was 0.006 s end to end.
- **Q3 — `corr` on refused calls.** §6.1 says the group is present "only
  when a valid `--x-corr` (§11.4) was given", with no condition on the
  outcome. A journal read-back showed it on a success, on a refusal for
  an unrelated reason and on a help page, which is what the text says.
- **Q4 — exit 0 always.** The shipped command
  `sh -c 'o=$(strk telemetry hook 2>/dev/null) && printf %s "$o"; exit 0'`
  exited 0 on every executed path, including a version-gate refusal
  underneath it.

## Measured evidence

- Stdin bound (S-1): on a 100 MB `tool_input`, the maximum resident set
  size was 462,225,408 bytes before the fix (the criterion's baseline
  run) and 24,936,448 bytes after it. The verifier's re-run measured
  25,051,136 bytes. A small payload used 11,763,712 bytes.
- Same-binary check (E-1): with `return os.SameFile(a, b)` forced to
  `true`, every hook test passed before B2 and fails after it.
- Journal guard (E-7): with `PublishedWrites` forced to report nothing,
  `TestEveryWriteSubJournalsWhatItDid` fails on all 35 sub-tests. That is
  the healthy result, so the finding was refuted.
- Relative `core.hooksPath` (W-2): from a subdirectory,
  `git rev-parse --git-path hooks` printed `../sub/hooks`, which resolves
  against the repository root (git 2.54.0). The finding was refuted.

## Security-class rows

S-1, S-2 and E-4 (E-4 is S-1's duplicate) carry the class mark. All
three are verified-landed by the fresh verifier's re-run of each row's
executable criterion. None was refused or accepted as residue, so none
waits for the owner's signature.

## For the owner: spec questions and candidates

Refuted because the code follows the signed text, with the question
routed back to the text (`spec-delta-candidate`):

- H-1: whether `telemetry hook` should skip §8.6's version gate (Q2).
- X-2: whether §6.1's journal exception for `telemetry hook` should
  cover a refused manual call. Today such a call leaves no record.
- W-1: this repository's own `.claude/settings.json` SessionStart command
  carries the caller export and no hooks-active detector, as S7's Status
  prescribes. The detector exists only in the scaffold template and its
  golden.

Also for the owner:

- Q1 above: `criterion` and `link` in the `touched` vocabulary are never
  produced.
- Amendment candidates (NG-2): the S7 proposal's Status list of packages
  the application touches omits `internal/derived`, `internal/dump`,
  `internal/load`, `internal/migrate`, `internal/scaffold/scaffold.go`,
  `cmd/strk` and the new `internal/catalog` (A-1). The S8 list omits
  `test/jsonsweep` (A-2).
- Triage candidate (NG-3): the §6.1 journal `off` marker is still read
  with `os.Stat`, which follows a link. It predates the object and fails
  toward silence (NB-101).

## Corrections this round made

- The round contract's Goal "the SessionStart detector … identical in
  this repository's copies" overstated the ruled scope, and Amendment 2
  corrected it (W-1).
- #352's note cited `internal/verb/telemetry.go:366-388` for the
  `touched` mapper. S8 moved it, and the round read it at `touchedOf`.
- An executor's summary reported the caller kind of a
  `STRK_CALLER=hook` call as `other`. The raw output shows `hook`, and
  the raw output is the evidence.

## Gates

`make gates` exit 0 and `make lint` exit 0 at `fdbdb23` and again at
`caa0bfd`; `strk prime` exit 0 after each batch.

## Limits of this round

- Claude Code's own application of `updatedInput` and of
  PermissionRequest was not exercised (NG-5). The dated evidence
  documents remain the record.
- Locking and the hooks ran on macOS (darwin) only. Linux and Windows
  are exercised by CI after a push, which is the owner's act.
- The spec text of both amendments was contract text, not object. It
  had its own independent verification before ratification.
- Session 1's inline edits to the S8 binary had no independent
  verification before this round. This round is their review of record.
