# Critic round #397 — the schema-version-3 implementation: outcome

Date: 2026-10-01. Object: eleven commits `eb04e9a ccebd17 49b51e8
e80b487 54145da c6911d7 a7f9c1e ef124ed d767dcc 0c8b7d0 1f2a8e7` — the
implementation of the schema-version-3 amendment pack (task #344,
batches B1-B6), the schema-fence gate (#345) and the catalog gate
(#395); story S2 of epic `schema-review`. Read as the net change
`git diff eb04e9a^ 1f2a8e7` over 106 object files (40,141 lines at the
pin; 5,267 added, 759 removed). Pin `1f2a8e7`. The tracker files
`.selftracked/dump.sql` and `STATE.md`, and `docs/research/`, are not
object. Mode `impl`, review tier FULL. The round ran autonomously under
a pre-signed contract (Non-Goals NG-1 to NG-8, stopping rule of one
round, at most six fix batches and at most two verification passes,
lens panel and commit sanction; all signed in the drafting session,
none decided live). Run `2026-10-01-175420-397-schema-v3-implementation`.
No round telemetry.

Two contract amendments were recorded; neither touches a signed field.
The first restates the privacy-gate answer. The second records two
readings made at adjudication: the zone map's "names a test that
exists" is read "is matched by a test that exists", since a test-design
row has no column that names a test (A-9); and the reason clause of
NG-6 calling `internal/load/ddl_v2.sql` digest-pinned did not hold at
the pin (M-3). NG-6's routing was not changed.

## What the round did

Eight lenses, one `sonnet` critic each: M migration and storage; W the
write doors of tasks and criteria; L artifact links; O observation
(`show`, `epic show`, help pages); R rules and gates; A conformance to
the proposals and spec 3.163; E empirics (commands for executors and a
mutation sweep); S security-and-leak (the declared security lens, given
by the owner). Twelve questions (Q1-Q12, below) went to the critics as
inputs, not findings.

Before adjudication every critic's confirm-or-kill commands were
executed on scratch copies, one executor per report. Lens E's 34 steps
were run by the orchestrator as executor, because a full `-race` suite
exceeds an agent's command limit; among them a sweep of 73 mutants over
the Go code (all killed by the suite), a sweep over the schema-fence
script (four mutants survived) and a batch of thirteen mutants that
survived together. Four of lens E's step oracles (steps 7, 13, 18, 20)
were themselves wrong and produced no finding. One executor step, a
direct database write on a scratch tracker, was refused by the
permission system and not retried; the two rows it concerned (S-5,
L-5) rest on code reading plus another executed step.

The panel raised 62 findings: 0 blocker, 1 major (W-1, refuted), 61
minor. By lens, raised/upheld: M 4/2, W 6/2, L 5/4, O 7/5, R 4/4,
A 12/11, E 16/10, S 8/6. That is 44 upheld, 14 refuted, 2 out of scope
(O-1, O-2) and 2 waiting for the owner (S-3, S-8). Ten of the upheld
rows are cross-lens duplicates of another row: M-1 = A-7, W-2 = A-6,
W-4 = A-1, L-5 = S-5, O-3 = S-6, O-6 = S-4, A-8 = L-1, A-10 = R-1,
E-10 = R-2, E-11 = R-3.

Rows added during the round: the class-kill row K-1 (minor, upheld);
11 rows noticed by fixers outside their batches (NB-1 to NB-11: 2
upheld, NB-7 and NB-9; 2 security rows waiting, NB-1 and NB-2; 1
refuted, NB-3; 6 out of scope); 9 rows from the two verification
passes (V1B-1, V1C-1, V1C-2, V2-1 to V2-6: 5 upheld, 1 refuted, 3 out
of scope). 83 ledger rows in total. The recount after batch B7: 78
terminal, 4 open, 1 awaiting signature.

| Terminal status | Rows | Ids |
|---|---|---|
| verified-landed | 51 | K-1, M-1, M-3, W-2, W-4, L-1, L-2, L-4, L-5, O-3, O-4, O-5, O-6, O-7, R-1, R-2, R-3, R-4, A-1, A-2, A-3, A-4, A-5, A-6, A-7, A-8, A-10, A-11, A-12, E-4, E-5, E-6, E-7, E-8, E-9, E-10, E-11, E-12, E-13, S-1, S-2, S-4, S-5, S-6, S-7, NB-7, NB-9, V1B-1, V1C-2, V2-4, V2-6 |
| refuted-with-reason | 16 | M-2, M-4, W-1, W-3, W-5, W-6, L-3, A-9, E-1, E-2, E-3, E-14, E-15, E-16, NB-3, V2-5 |
| out-of-scope-by-contract | 11 | O-1, O-2, V2-1, V2-2 (NG-2); NB-4, NB-5, NB-6, NB-10, NB-11, V1C-1 (NG-3); NB-8 (NG-4) |
| awaiting the owner's signature (nominated residue) | 1 | V2-3 |
| open, waiting for the owner's word | 4 | S-3, S-8, NB-1, NB-2 |

The last two lines are the state at the closure commit; the five rows
were signed on 2026-10-01 (see State of the round).

## The fix batches

Each was committed by the orchestrator after `make gates` and
`make lint` exited 0. B7 is the one micro-batch the contract allows
beyond its limit of six.

- `d8c799c` B1 (O-4, O-5, O-7, L-4, S-4, S-5): `show` escapes a stored
  story identifier on a task's headline and on an artifact's `linked:`
  line, with a test that plants such an identifier by raw SQL; the
  `--home` help says what the door requires; the `criteria edit` help
  names the cleared commits; a comment names a CHECK by content instead
  of a line number; the checklist of link-table readers lists every
  place that enumerates the link tables.
- `c744273` B2 (L-1, L-2, S-1, S-6, E-4 to E-9): tests only. The reverse
  lookup's order (tasks, epics, stories); a link to a missing story
  writes nothing; the bidirectional override moved from a tracked
  fixture into the harness's rune variables; the escape of `epic show`'s
  commits line; the text screen on `criteria met --commits`; two
  `edit --epic` cases; the whole foreign-flag list for the story and
  epic kinds; the new optional flags on four usage lines; R17 over the
  columns and the table version 3 added.
- `632cf08` B3 (R-1, R-2, R-3, R-4, E-12, E-13, S-2, S-7): four cases
  added to the schema-fence gate's red fixture; the gate escapes a
  non-printable rune in the differing line it echoes; the comment on
  CRLF copies corrected; the catalog tests walk the shipped verb list;
  a test comment cites the document that holds its measurement.
- `f48b18d` B4 (A-1 to A-7, A-11, A-12): the records of eight applied
  proposals, only `### Code obligations` subsections and `## Status`
  sections (see Proposal paragraphs corrected).
- `a230fb7` B5 (M-3): a new test pins the sha256 of the two frozen DDL
  texts.
- `051f346` B6 (V1C-2, NB-9): one stale clause removed from a
  proposal's Status.
- `37720fa` B7 (V2-4, V2-6): the TC-ART-54 row of
  `docs/v0-test-design.md` says what its fixture now does; a test
  comment no longer calls four usage tokens section 6.2 signatures.

A fixer was returned to inside a batch, before its commit, twice: B1
once (a line over the linter's length limit) and B3 once (the
withdrawal of the S-3 fix).

## Class-kill: unpinned-condition (gate K-1)

Lens E's sweep and lenses L, R and S named conditions, messages and
outputs that the spec or the test design states and that no test fails
on when reverted. Twelve upheld rows carry the class (L-1, R-2, R-3,
E-4, E-5, E-6, E-7, E-8, E-9, E-12, E-13, S-6); the last pass found one
more (V2-3). The orchestrator built one gate, K-1: a mutation sweep
over a scratch copy of the tree, 18 mutants at closure (T1, O1, S4, S5,
K1, E4, E3, E10a, E10b, U1 to U4, R4, G3, G4, G5, G6), each reverting
one condition a row names.

Baseline before any fix, twenty mutants listed: 16 survived, 3 could not
be planted (S4, S5 and G7 — their anchors are created by the fixes of
S-4, S-5 and S-3) and one, C1 (the catalog emptied), was killed by an
existing test. C1 left the gate and its row R-4 left the class (R-4
stayed upheld on its own claim); G7 left the gate when S-3 was
re-adjudicated and its fix withdrawn.
After the batches, 18 of 18 were killed on the final tree; the gate was
re-run after every batch.

Verification pass 1 found a defect in the gate itself (V1B-1): it ran no
control on the unmutated copy, so a tree already red in a stage would
have printed every mutant of that stage as killed, and an empty
selection printed a pass. Neither fired in this round (each kill named
a different, specific test, and `make gates` was green before every
batch commit), but the gate is the criterion of twelve rows and must
not be able to pass vacuously. The orchestrator repaired it (an
unmutated control, a refusal of an empty selection, a planted-red
self-test) and re-ran it whole: the control passed over 7 stages and 18
of 18 were killed. Pass 2 verified the repair.

## The twelve questions

Each question is restated in one clause; answers are from the ledger's
verdict cells.

**Q1, Q2 (M): the migration `T_2` and the dump/load path.** Does every
version-2 dump reach version 3 losing nothing the proposals do not
name, and does a version-3 dump rebuild in the emitted table order with
the loader's DDL byte comparison holding? No stored value is lost.
Reading "blank" as the empty string keeps a whitespace-only `dod`; the
text left the word ambiguous and
`docs/research/2026-09-30-b1-fork-blank-dod-fold.md` recommended that
reading, so the code is right and only the record was missing (M-1,
upheld in its record half as A-7). M-2 refuted: a mutant moving the new
NULL `story` column is killed by `TestTransformV2ReshapesTheThreeTables`.
M-4 refuted: a version-3 dump in the table order of the commits between
the bump and the order fix is not a dump the binary at the pin emits,
and the loader's refusal of a row order that breaks a foreign key is the
contracted fail-closed behaviour. M-3 upheld: the only digest pinning
the version-2 DDL text was replaced by the version-3 digest in the bump,
so the frozen text and its corpora could be edited together with every
test green; fixed by a test pinning both frozen texts, no frozen file
edited.

**Q3, Q4, Q7 (W): the write doors.** Does the code follow the spec or
the proposal on the retired `--consumes`/`--produces` flags, does
`criteria edit`'s event lose a stored range silently, is `criteria met
--commits` refused for every excluded shape, and do `create --home` and
the epic-move rules behave as section 6.2 says? The code follows the
spec's `edit` row: both flags stay declared and are refused as foreign
on every kind; the proposal said otherwise and recorded nothing (W-4 =
A-1). The `criteria edit` event keeps the spec's two cleared texts,
which meets the criteria row; the proposal's obligation that the
readers carry `commits` was not followed and not recorded (W-2 = A-6).
W-1/E-16 refuted: the door runs the worklog verbs' grammar check as the
criteria row prescribes, so it admits what those doors admit. W-3/E-15
refuted: a repeated `criteria met` without `--commits` empties the
column, as the row's sentence says. W-5, W-6, E-1, E-2, E-3 refuted:
each is a refusal before any write that differs only in which error
code answers — for E-2 and E-3 on a value no door can store, for W-5
and E-1 by the screen order every foreign flag already had, for W-6 on
a well-formed reference that names no story. No ledger row names a departure of
`create --home` other than its help wording (O-4) and the catalog
sentence (V2-1).

**Q5, Q6 (L, O): links and observation.** Is `epic show --json`'s
commits carriage consistent with section 6.2, do all link-table readers
read story links, do the artifact lines pass the text-mode escape, and
does a story reference naming no story stay `not-found`? L-3 refuted:
the link door checks the role before it resolves the entity for all
three kinds. O-1 and O-2 are out of scope (NG-2): the spec prescribes
the layouts they object to. O-4, O-5, O-7 and L-4 were help and comment
corrections. A stored story identifier printed raw was fixed (S-4, S-5,
with O-6 and L-5). The reverse lookup's order and the missing-story
write-nothing claim were unpinned and are now pinned (L-1, L-2).

**Q8, Q10 (R): rules and gates.** Does R13 fire only as stated, does
R17 judge every text column version 3 adds, can the schema-fence gate
stay green while section 5's SQL and `ddl.sql` differ, and can the
catalog test pass with a verb missing from `PROMPT.md`? R-1 to R-4
upheld and fixed: a comment about CRLF copies was false for the
specification side; the gate's fixture gained four cases, each failing
for its own reason; the catalog tests now walk the shipped verb list.

**Q9 (A): conformance of the record.** Is each departure of the code
from the proposals' Code obligations recorded, and does any break a
spec sentence? Eleven of twelve upheld: the departures follow the spec
and are record defects, corrected in the proposals under the contract's
grant. A-9 refuted: no test-design row has a column naming a test, that
format predates the object, and the critic matched all 36 added rows to
existing tests by content.

**Q11 (E): does each new or changed test fail on revert?** See the
class-kill section: ten upheld rows of lens E, 18 mutants, all killed
after the batches. E-14 refuted: a test-only migrate-before-build guard
cannot run once the tracker is at the binary's version.

**Q12 (S): is newly printable or writable stored prose bounded, escaped
and free of raw control bytes; is any SQL built from a caller's string;
is there a path or reference-grammar bypass?** See the next section. No
ledger row names assembled SQL or a bypass.

## Security-class rows

Fixed and verified:

- S-1: a raw bidirectional override in a tracked fixture; the fixture
  now takes the rune from the harness's variables (B2).
- S-2: the gate echoed a differing line raw; it now escapes
  non-printable runes (B3).
- S-4, S-5: a stored story identifier printed raw by `show` (B1).
- S-6: the escape on `epic show`'s commits line was unpinned; a test now
  seeds a hostile value (B2).
- S-7: a comment narrating a measurement now cites the document that
  holds it (B3).

Waiting for the owner at the closure commit (signed 2026-10-01, see
State of the round):

- S-3 — refuted, waiting. First upheld, with a fix narrowing the gate's
  trim of trailing whitespace to space, tab and carriage return. The
  fixer of batch B3 reported that section 16 says "trailing whitespace
  is then trimmed"; the orchestrator re-read the paragraph and withdrew
  the fix before the batch commit, because the narrowing is a spec
  deviation the round may not make. The first ruling was therefore
  wrong and was corrected inside the batch (NB-7 records it). The
  premise is real: a trailing U+00A0, U+2028, U+0085, VT, FF or FS on
  one side leaves the gate green. Spec-delta candidate: what
  "whitespace" means there.
- S-8 — out of scope by NG-3 and NG-6, waiting. It concerns a comment
  phrase in the schema text, older than the object, which the object
  carried into the byte-frozen copies of that text. A blind re-check by
  a fresh agent that saw no ruling agreed. It can change only with a
  schema version. On the owner's word it joins #396's list.
- NB-1, NB-2 — out of scope by NG-3, waiting. On `show <task>`'s
  headline the `epic:` token and the `parked:` text print stored values
  raw; both lines stand unchanged at the object's base (a deterministic
  check of the base commit's file). A security row leaves through a
  Non-Goal only on its own live signature. Triage candidates.
- V2-3 — upheld, nominated as residue, awaiting the owner's signature.
  The escape batch B3 added (S-2) is held by no tracked test: the
  fixture plants no control or bidirectional rune, so reverting the echo
  to raw leaves `make gates` green. Found by the last permitted pass
  with the six batches spent; the micro-batch beyond them excludes a
  security row. The fix is one fixture case.

## Out-of-scope-by-contract

Eleven rows.

- NG-2 (the spec or a ratified Edit prescribes what the finding objects
  to; amendment candidates): O-1 (the `epic show` text arm gives a
  story's artifact lines and the epic's own under one heading); O-2
  (`epic show --json` carries the commits only inside the composed
  criteria line); V2-1 (the catalog sentence in `PROMPT.md` and its
  copies still says `create --home` links "an existing artifact",
  ratified text, while the flag's help was corrected); V2-2 (the success
  line and the catalog sentence of `criteria edit` name two cleared
  fields where the write clears three).
- NG-3 (pre-existing text the object did not change; triage
  candidates): NB-4, NB-5 (comments in the e2e harness), NB-6 (a failure
  message in the surface test), NB-10, NB-11, V1C-1 (drafting-time line
  numbers in two proposals' Code obligations).
- NG-4: NB-8 (the fixture's header comment does not list the new cases).

## Spec-delta candidates for the owner

Rows tagged `spec-delta-candidate`; none is applied.

- W-1, E-16: the criteria row says `--commits` is "shape-gated at the
  door by the same grammar-only check the worklog verbs run"; the door
  does that, so a list of shas, a padded value or `legacy:why` pass as
  they pass `story done --commits`. The finding asked the door to refuse
  them; narrowing it for criteria alone breaks the sentence, narrowing
  it for all doors changes worklog behaviour that predates the object.
  Should section 5.7's three forms exclude those values.
- W-3, E-15: the row says an omitted flag "leaves the column empty", so
  a repeated `criteria met` replaces the stored range with the empty
  string, and the event carries what was written. Should a
  re-attestation keep or name the earlier range.
- W-2 (behaviour half): the `criteria edit` event names no cleared
  range. Should it.
- O-1: the link row prescribes one `  artifacts:` line per link under
  that story's `  stories:` line, the epic's own lines under the same
  heading. The finding asked for a discriminator in the text arm.
- O-2: the epic row says the section's composed line is what `--json`
  carries; the criteria row is silent on the JSON arm. The composed
  string cannot tell a stored commits value from criterion text ending
  in ` commits: x`. A separate key would be a new output key the spec
  must name.
- S-3: section 16's "trailing whitespace is then trimmed" is read by a
  bare `rstrip()` as all Unicode whitespace. What the word means there.
- V2-1: should the catalog sentence for `create --home` say what the
  door requires, as the flag's help now does.
- V2-2: should the outputs and the catalog sentence of `criteria edit`
  name the cleared commits (the same question as W-2).

## Other items for the owner

- The reading of "blank" in `T_2` (A-7, M-1): the empty string, recorded
  in the Status of `stories-link-their-artifacts`.
- The usage line of `link` spells `[--note N]` where section 6.2's row
  spells `[--note]` (A-4, V2-6). Recorded in the proposal; whether the
  spec row should carry the metavariable is the owner's.
- Triage candidates (NG-3; the round filed none as a task): two
  story-id predicates, `ref.ValidStoryID` and `textrules.StoryNum`
  (W-6); `internal/verb/epics.go` citing `ddl.sql:43-44`, stale before
  the object; the raw `epic:` and `parked:` tokens (NB-1, NB-2); NB-4,
  NB-5, NB-6; line numbers in applied proposals (NB-10, NB-11, V1C-1);
  and one stalled test process: a single run of
  `go test -race -run TestR17 ./internal/verify/` on one scratch copy
  did not return and was killed by its 20-minute timeout with no failing
  test named, while other scratch copies ran suites on the same machine;
  six repeats on the same copy passed (84 PASS). Not explained.
- Residue register: one nomination by this round (V2-3). One older row
  on another object has passed its review-by date (2026-09-30) and
  re-opens by default at the next round on that object.

## Proposal paragraphs corrected

Under the contract's grant, in `openspec/changes/<name>/proposal.md`:

- `link-and-show-take-a-story-reference`: Code obligations say
  `--consumes`/`--produces` stay declared and are refused as foreign on
  every reference kind (A-1, W-4); Status names batch B1 (`eb04e9a`)
  beside batch B4 (A-2).
- `show-prints-the-gate-and-the-block`: Code obligations, Tests — one
  e2e fixture, no unit test (A-3).
- `link-carries-a-note`: Code obligations — the usage line carries
  `[--note N]` (A-4).
- `r13-watches-the-standalone-task`: Status names the batch that carried
  the `ddl.sql` comment (A-5); the file is 16,361 bytes of 16,384.
- `criteria-carry-their-commits`: Code obligations — the two criterion
  readers do not carry `commits`; the edit event keeps the two cleared
  texts (A-6, W-2).
- `stories-link-their-artifacts`: Status records the reading of a blank
  `dod` and an empty half (A-7, M-1).
- `the-schema-section-is-gated`: Status names the gate's landing commit
  `0c8b7d0` (A-11) and no longer says the round is still to start
  (V1C-2, NB-9, in B6).
- `four-columns-store-null`: Status names the commit `1f2a8e7` in which
  the comment landed (A-12).

Each carries one sentence, "Corrected by round #397 on 2026-10-01 under
the same ratification", except `r13-watches-the-standalone-task`, which
has no room for it. No Edit, Rationale or Ratification text was touched;
every file is under the 16,384-byte cap. The criterion for A-11 pinned
only the first of the two stale phrases the finding named, so pass 1
judged it landed with the second still in place; the verifier raised it
as V1C-2, and the fixer's own note of the same clause (NB-9), refuted
too early, was re-adjudicated onto V1C-2.

At closure the Status sections of `the-schema-section-is-gated` and
`four-columns-store-null` gained `round held:` with the path of this
document, as the contract's closure targets name; the eight pack
proposals' Status sections are not rewritten at closure — their record
of this round is this document and task #397.

## Verification

- Pass 1, full scope, split by lens over three fresh verifiers not shown
  any fixer's report: 46 ids (20 + 14 + 12), 46 LANDED, 0 PARTIAL, 0 NOT
  LANDED; the deleted-line walk judged 66 of 66 lines (37 + 9 + 20), no
  fix-loss. Three new findings, all minor: V1B-1 (upheld, the gate),
  V1C-1 (out of scope), V1C-2 (upheld).
- Pass 2, residue-scoped as the contract's stopping rule grants (pass 1
  full-scope with 0 NOT LANDED): one fresh verifier, the new findings of
  pass 1 and the gate's row (V1C-2, NB-9, V1B-1, K-1), 4 LANDED, 2 of 2
  deleted lines judged; plus a reading of the connectedness of the
  round's whole change, which raised six minor findings (V2-1 to V2-6: 3
  upheld, 1 refuted, 2 out of scope).
- V2-4 and V2-6 were fixed in micro-batch B7 and checked mechanically by
  the orchestrator (the criterion's greps, `make check-test-design`
  inside `make gates`, the named test). No third pass exists under the
  contract, so those two rows had no fresh-context verifier.
- Convergence: two consecutive passes with zero major and zero NOT
  LANDED; no row was ever PARTIAL or NOT LANDED. The stopping rule's
  limits were reached (6 of 6 batches plus the allowed micro-batch, 2 of
  2 passes). Profile L (52 upheld rows at closure; 46 when assigned).
- Rework share at closure: 391 changed lines (323 added, 68 removed) in
  the 25 files that existed at the pin, over 40,141 object lines:
  0.97 %; added: 37 lines in 1 new file. The figure given to the
  verifiers of both passes was 316 lines, 0.79 %, counted over the
  contract's object file list alone. Under the 5 % threshold either way,
  so no full re-inspection.
- Injection: four upheld rows were caused by the round's own fixes: NB-7
  and V2-3 by batch B3, V2-4 and V2-6 by batch B2.

## Gates

`make gates` exit 0 and `make lint` exit 0 before each of the seven
batch commits — `d8c799c`, `c744273`, `632cf08`, `f48b18d`, `a230fb7`,
`051f346`, `37720fa` — and before the closure commit that carries this
document. Gate K-1 was re-run after every batch and on the final tree.

## State of the round

At the closure commit the ledger stayed open: five rows waited for the
owner, S-3, S-8, NB-1 and NB-2 (the owner's word) and V2-3 (the owner's
signature on a nominated residue), everything else terminal.

**Signed 2026-10-01.** The owner ruled on each waiting row separately,
after a fresh researcher had attacked the session's recommendation on
each (`docs/research/2026-10-01-397-waiting-rows-rulings.md`):

- S-3 — refused, signed: the code is not changed; what section 16 means
  by whitespace stays a spec-delta candidate.
- S-8 — out of scope, signed: the line joins task #396's list.
- NB-1, NB-2 — out of scope, signed: the `epic:` token needs no change;
  task #399 is filed for the `parked:` text and for the path root
  `paths ls` prints raw, a site the attack found.
- V2-3 — accepted residue, signed, and fixed outside the round by task
  #398 (`c149976`): case 17 of the gate's fixture; a gate whose echo is
  reverted to raw makes the fixture exit 1.

The recount: 83 rows, 83 terminal. The ledger is closed. Exit family:
residual-risk close — the stop rule's limits were reached with the
verdict streak met, and the one nominated row was ratified.

## Limits of this round

- Behaviour was exercised on macOS only; Linux and Windows by
  cross-compilation and by CI after a push, which is the owner's act.
- The object is large; each lens read its own group in full and the rest
  by the diff.
- This repository's own tracker migrated to version 3 inside `eb04e9a`
  and cannot be migrated again; the migration was exercised on the test
  corpora and on dumps the executors seeded.
- A defect in a schema object cannot be fixed by a round; it can only be
  found and put to the owner (S-8).
- Critics run nothing; their commands were executed before adjudication.
