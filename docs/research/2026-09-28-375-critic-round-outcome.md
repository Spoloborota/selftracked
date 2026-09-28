# Critic round #375 — the telemetry trace-context implementation: outcome

Date: 2026-09-28. Object: commit `56a3c33` — story S9's (#373, #374)
implementation and the application of the amendment
`the-journal-record-carries-the-trace-context`, `docs/v0-spec.md` revision
3.157. The tracker files `.selftracked/dump.sql` and `STATE.md` are not
object. Mode `impl`, review tier FULL. The round ran autonomously under a
pre-signed contract (Non-Goals, stopping rule, lens panel and commit
sanction signed in the drafting session, none decided live during the
run). Run `2026-09-28-171311-375-telemetry-trace-context`. No round
telemetry.

## What the round did

Six lenses, one `sonnet` critic each: the reader's grammar (P), the record
(R), `telemetry status` (T), conformance to the ratified delta and spec
3.157 (A), empirics — executed reproductions and mutation probes (E), and
security-and-leak (S, the declared security lens). Six questions (Q1-Q6,
below) went to the critics as inputs, not findings.

Before adjudication, one executor per report ran each critic's commands
on its own scratch copy: probe tests of the grammar, the binary run with
`TRACEPARENT` set explicitly (valid, empty, unset) and the journal record
read back, `telemetry status` over a seeded day file, and one mutation of
a test file. Two of lens E's commands ran void as written (a mutation
pattern that never matched, a script that aborted on its first no-match
grep); the orchestrator re-ran both in corrected form on the same copy.
The orchestrator also built the mutation sweep of gate K-1 (below).

The critics raised 11 findings (0 blocker, 6 major, 5 minor); 5 were
upheld and 6 refuted. The orchestrator added the class-kill row K-1
(major, upheld) built from three of them (below). Three further rows were noticed outside the panel
(`NB`, all minor) and one procedural row came from the verification pass.
16 ledger rows in total:

| Terminal status | Rows | Ids |
|---|---|---|
| verified-landed | 6 | K-1, P-2, T-2, T-3, A-1, E-3 |
| refuted-with-reason | 8 | V1-1, NB-201, P-1, R-1, T-1, E-1, E-2, E-4 |
| out-of-scope-by-contract | 2 | NB-101 (NG-4), NB-301 (NG-3) |

By lens, the 11 panel findings: P 2 (1 upheld), R 1 (0 upheld), T 3
(2 upheld), A 1 (1 upheld), E 4 (1 upheld), S 0; the class-kill row K-1
counts separately (1, upheld).

Three fix batches, each committed by the orchestrator after `make gates`
and `make lint` exited 0:

- `69ff5d3` (B1: K-1, P-2, E-3, T-3) — test cases added to
  `internal/telemetry/telemetry_test.go`'s `TestParseTraceparent` table and
  to `internal/verb/telemetry_test.go`'s
  `TestTelemetryStatusSeparatesTheHookFromTheTraceContext`, closing the
  class-kill gate (below) and the two findings that named its conditions.
- `9bc6851` (B2: T-2) — `internal/verb/help_session.go`'s
  `telemetry status` help Notes gain the fourth conjunct (today's file
  holds `caller=claude` records) that `traceCoverageLost` already requires.
- `0f38c54` (B3: A-1) — the comment above `type Corr` in
  `internal/telemetry/record.go` rewritten: it now scopes `Corr` to the
  `--x-corr` part of the `corr` group and states that `trace`/`span` join
  the group from the trace context in `corrGroup`, not from `Corr`.

## Class-kill: unpinned-condition (gate K-1)

Two findings (P-2, E-3) named the same unpinned boundary — the 256/257
byte cap on a `TRACEPARENT` value — and a third (T-3) named the
`trace_warning` conjunct that today's file holds at least one
`caller=claude` record. The orchestrator classed all three
`class:unpinned-condition` and built one gate, `K-1`, a mutation sweep
over every condition `56a3c33` added: 24 mutants. Before the fix, 8
survived (every test still passing): the cap in both directions
(`M01-cap-low`, `M02-cap-high` — P-2, E-3), the records-exist conjunct
(`M23-no-claude-records` — T-3), and five more that no lens had raised —
the first and third field dash (`M05-first-dash`, `M06-third-dash`) and
the version, span-id and flags hex tests (`M07-version-hex`,
`M09-span-hex`, `M10-flags-hex`). The B1 fix kills all 24; the gate file
itself was not touched by any fix commit.

## The six questions

- **Q1 — does `parseTraceparent` admit exactly §6.1's grammar?** After the
  B1 fix, all 24 K-1 mutants are killed. The critics named one unpinned
  grammar condition, the cap (P-2, E-3); the sweep found five more (above).
  The unmutated code passes every added case, each written from §6.1's
  rule, so no grammar defect was found in the code itself.
- **Q2 — is the trace context read under the journal's switches alone,
  and does `env` state a set-but-empty `TRACEPARENT` as present?**
  `envGroup`'s presence boolean (`os.Getenv(name) != ""`) is one
  pre-existing rule for the whole allowlist, unchanged by `56a3c33`, which
  joined `TRACEPARENT` to it with no new marker. Under that rule an empty
  value reads as absent, not as a present-but-rejected value (P-1, R-1,
  refuted as code defects, carried forward as a spec-delta candidate below).
- **Q3 — do `CorrelationSummary`'s readers still read what §6.2 names,
  and does a day-file line whose `corr` is not a JSON object change any
  count?** Confirmed changed: such a line is no longer counted at all
  (`ClaudeTotal` 1 of 2 over a two-line fixture). Before `56a3c33` the
  same line was counted, with a decode fault reported as `HasCorr true`
  — a reading the function's own stated posture forbids. The writer never
  emits a non-object `corr`; the change moves already-damaged lines onto
  the stated posture, and no text of §6.2 asks for the old count (T-1,
  refuted).
- **Q4 — can `trace_warning` appear where it should not, or fail to
  appear where it should?** The warning text prints only when
  `traceCoverageLost` holds, which requires `ClaudeTotal > 0`; at every
  printing the conjunct it restates is true (NB-201, refuted). The
  untested case — a day with zero `caller=claude` records — was the K-1
  `M23` survivor, closed by the B1 fix (T-3). The help Notes in
  `internal/verb/help_session.go` omitted this fourth conjunct until B2
  (T-2, upheld).
- **Q5 — does any raw trace or span id reach the record, `telemetry
  status`, or a log line?** `CorrelationSummary` holds one bool and three
  ints, and `telemetryStatus` prints only those plus the switch reason,
  the path, the correlation word and two constants — no environment value
  has a path to status output. An executed search found 0 matches for
  either raw id in status text, status JSON or the day file, which carries
  only the digests (E-4, refuted).
- **Q6 — does each new test fail on revert, and does every
  journal-writing test neutralise an inherited `TRACEPARENT`?** The
  neutralisation line `56a3c33` added to
  `internal/cli/journal_test.go`'s `journalTracker` is load-bearing: with
  it removed and a valid `TRACEPARENT` set, two tests fail
  (`TestXCorrRefusalKeepsTheRawValueOutOfArgvAndMessage`,
  `TestXCorrAsAnotherFlagsValueIsThatValue`), confirmed only after the
  executor's own probe was rerun in corrected form (E-1, refuted as a
  finding). The seven pre-existing tests
  of `internal/telemetry/telemetry_test.go` that E-2 names build a record
  via `marshal`,
  which writes no journal and does not depend on `TRACEPARENT` (7 of 7
  passing under unset, valid and 300-byte values); they are not the
  journal-writing tests Q6 names (E-2, refuted).

## Security-class rows

None. Lens S filed no finding.

## Out-of-scope-by-contract

- `NB-301` (NG-3): an over-length comment line in
  `internal/telemetry/record.go` predates `56a3c33` (`git blame` names an
  earlier commit) and `make lint` passes over it.
- `NB-101` (NG-4): a test fixture literal in
  `internal/verb/telemetry_test.go` repeats, by hand, the raw ids
  `internal/telemetry/telemetry_test.go` uses for its own unexported
  `rawTraceID`/`rawSpanID` — an observation with no behaviour, output key,
  assertion or normative-sentence change; `verb` cannot import
  `telemetry`'s unexported identifiers.

## Spec-delta candidates for the owner

`P-1` and `R-1` read the same ground: whether `docs/v0-spec.md` §6.1
should state explicitly that a set-but-empty `TRACEPARENT` counts as
*absent* for `env`'s presence boolean, as the rest of the allowlist
already treats an empty value, or should keep its present wording, under
which a reader may take an empty string — it fails the grammar's length
floor — as "a rejected value", and so the variable as present. No text of §6.1
answers this either way for `TRACEPARENT` specifically; the code follows
the allowlist's pre-existing rule (empty = absent), unchanged by
`56a3c33`.

## Verification

One pass, a fresh verifier not shown the fixer's report: 6 LANDED, 0
PARTIAL, 0 NOT LANDED, full scope (K-1, P-2, E-3, T-3, T-2, A-1); the
deleted-line walk judged 11 of 11 lines, no fix-loss. It raised one
procedural finding (`V1-1`, minor): a transient write to a temp path
outside the repository during its own pass, removed in the same turn
before the pass continued — refuted as a defect of the object. The
second pass was skipped by default: profile F, 6 upheld findings under
the round's soft threshold of 20, no row ever PARTIAL or NOT LANDED.
Rework share: 34 changed lines over 10,209 object lines at the pin, 0.33%.

## Gates

`make gates` exit 0 and `make lint` exit 0 before each of the three batch
commits — `69ff5d3`, `9bc6851`, `0f38c54`.

## Limits of this round

- Behaviour was exercised on macOS (darwin) only; Linux and Windows are
  reached by cross-compilation and by CI after a push, which is the
  owner's act.
- The harness setting `TRACEPARENT` on a real tool call was not
  exercised; executors set the variable by hand for every probe.
- The join of a record to the OpenTelemetry stream was not exercised;
  that join belongs to a later story.

No residue was nominated or carried into the next round on this object.
