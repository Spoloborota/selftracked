# Critic round — hygiene and refactors: outcome

Date: 2026-09-15. Mode `impl`. Object: three commits reviewed together —

- `6711d58` "code hygiene: #329 #313 #314 #315 — the database is owner-only,
  one directory-name home (full)" — 20 files, +278/−57. Applies the amendment
  `openspec/changes/the-tracker-database-is-created-owner-only/proposal.md`
  (spec revision 3.145): `init` pre-creates `db.sqlite` at 0600 and the
  load/migrate rebuild keeps the temp file's 0600 instead of recreating it
  under the umask; two tests pin the mode. The tracker directory name gets
  one exported home, `instance.DirName`, from which every package's constant
  and the hooks paths derive. Four stale `ddl.sql` citations in `tasks.go`
  comments are corrected and `validateEdit` loses an unused parameter.
- `655b466` "refactor: #218 — split internal/verb/tasks.go along its verb
  boundaries" — 10 files, +1827/−1762 (a move; 1937 body lines relocated).
  The file's own section markers become six same-package files: `tasks.go`
  keeps the package prelude, the status/flag vocabulary, the `Verbs` catalog
  and the shared task-entity and refusal helpers; `tasks_create.go`,
  `tasks_show.go`, `tasks_list.go`, `tasks_status.go` and `tasks_edit.go`
  take one marker section each. Declared as a pure move: no identifier
  renamed, no signature changed, no behaviour touched.
- `a520ae5` "refactor: #219 — the skip marker becomes its own leaf unit" —
  14 files, +182/−87, new package `internal/skipmarker`. The package owns
  the gate-skip marker file — its name, its mode and its three operations
  against a `dir` parameter — plus the entity token and detail prose the
  events row carries; `ConvertSkipMarker` stays in `internal/verb` and calls
  the new unit. The `load` → `verb` edge that existed for that one symbol is
  severed at the composition root: `load.Verb` takes a converter function,
  `cmd/strk/main.go` passes `verb.ConvertSkipMarker`, and a new test pins
  that a landed load runs it exactly once.

The round was held under this project's FULL tier per `.claude/critic-lenses.md`
§0 (object class = code — refactors, hygiene, the database schema). The
round pays the FULL round `6711d58` was owed: its Status section names the
review tier as "full" per `.claude/critic-lenses.md` §0 rule (b), which
requires a proposal's status to name the round's dated outcome document
under `docs/research/` — this document is that outcome document.

## Panel

Six lenses, one `sonnet` critic each, plus the standing security lens:

- **D — split fidelity** (`655b466`): whether the split moved every
  declaration unchanged and lost nothing, and whether the surviving
  cross-document citations into `tasks.go` still resolve.
- **K — skip-marker extraction and the injected seam** (`a520ae5`): whether
  the new leaf unit and the injected `Converter` seam preserve behaviour and
  actually sever the `load` → `verb` dependency, and whether the unit's own
  contract (mode, absence handling, `Detail`, `Path`) is pinned by a test.
- **R — conformance to the amendment, the invariants and the origin
  research**: whether the applied amendment's obligations are registered in
  `docs/v0-test-design.md` and whether the record — task notes, disclosure —
  matches the ruled design fork.
- **A — record accuracy of all three commits**: whether commit messages,
  proposal Status/Rationale text and `path:line` citations these commits
  added or touched describe what actually landed.
- **E — empirical**: what the built binary and its tests actually do —
  mode bits, mutation of the added guards, whether the guards fail when what
  they guard is broken, and whether the production composition
  `load.Verb(verb.ConvertSkipMarker)` is instrumented end to end.
- **S — security-and-leak** (the declared security lens, standing per
  `.claude/critic-lenses.md` §1): vulnerabilities, publication leaks and
  reputational prose over all three commits.

Before adjudication, four executor probes (X1–X4) ran the critics' own
proposed commands — citation resolution against baseline commits, mutation
of the marker's mode and the converter seam, a nil-converter call, a planted
symlink at the marker's path, an oversized marker read, and a database-less
`ConvertSkipMarker` call — against the object and its parent commits, rather
than resting on the claims' argument alone. Findings raised per lens: D — 2
(D-1, D-2); K — 5 (K-1…K-5); R — 2 (R-1, R-2); A — 3 (A-1…A-3); E — 6
(E-1…E-6); S — 3 (S-1…S-3), for 21 lens findings. A pre-adjudication
staleness sweep over every `path:line` citation the three commits added
raised one more (NB-1), and the fixer's own out-of-batch observations across
its three batches raised nine more (NB-101…NB-104, NB-201…NB-203, NB-301,
NB-302), for 31 rows in the ledger in all, every one terminal except A-2,
explained below.

## Outcome table

| id | sev | claim (hook) | terminal status | closing commit |
|---|---|---|---|---|
| NB-301 | minor | `internal/verify/verify.go` keeps its own copies of `dbFile`/`dumpFile`, the same one-name-two-homes class as the marker, left standing | out-of-scope-by-contract (NG-3) | — |
| NB-302 | minor | a package doc comment line in `internal/verify/verify.go` is over-wide, a stale re-wrap | out-of-scope-by-contract (NG-3) | — |
| NB-201 | minor | R15's violation message hard-codes the marker path as a literal, a second hand-written copy of the name | verified-landed | `0a77525` |
| NB-202 | minor | a blank line splits `docs/v0-test-design.md`'s TC-DB case table, invisible to the gate | out-of-scope-by-contract (NG-3) | — |
| NB-203 | minor | a spec-derived oracle cites Go sources by bare file name, ambiguous since the split made six `tasks*.go` files | accepted-residue, class (B) | — |
| NB-101 | minor | `internal/verify/verify.go`'s marker-name literal is a second, uncoordinated definition next to `skipmarker.Name` | verified-landed | `defb49f` |
| NB-102 | minor | a surface test spells the tracker directory and marker names literally, a third hand-kept copy | refuted-with-reason | — |
| NB-103 | minor | a version-gate test assigns a package-global and never restores it | out-of-scope-by-contract (NG-3) | — |
| NB-104 | minor | a gate test helper re-implements the marker's bytes and mode by hand instead of using `skipmarker.Write` | refuted-with-reason | — |
| NB-1 | minor | the amendment's rationale cites the wrong lines for the identity salt's `CreateTemp`+`Chmod` | accepted-residue, class (C) | — |
| E-6 | minor | `ConvertSkipMarker` has no database-existence guard and would silently create a non-owner-only database | verified-landed | `3837384` |
| D-1 | major | the split invalidates ~268 `tasks.go` citations in dated research documents, uncaught by any gate | refuted-with-reason | — |
| D-2 | minor | the commit message's "no behaviour touched" claim omits that intra-file line numbers also shifted | refuted-with-reason | — |
| K-1 | minor | the `Converter` seam is enforced by arity only, so it can be "built" with no working converter | verified-landed | `3837384` |
| K-2 | minor | `internal/skipmarker` ships zero tests of its own | verified-landed | `3837384` |
| K-3 | major | the seam's one guard test asserts call count, never call order | verified-landed | `3837384` |
| K-4 | minor | no test proves the converter is NOT invoked when a load exits early | verified-landed | `3837384` |
| K-5 | minor | the one surviving test that reached a real cross-package converter call under a migrated load was rewired to a stub | verified-landed | `3837384` |
| R-1 | minor | the amendment's new 0600 obligation has no registered test-design case | verified-landed | `defb49f` |
| R-2 | minor | task #219's closing note discloses a divergence from origin research, but no defect is implied | refuted-with-reason | — |
| A-1 | major | a spec-derived oracle cites `tasks.go:665` for a precedence claim after the split removed that file's line 665 | verified-landed | `defb49f` |
| A-2 | major | the applied proposal's Status names the review tier but not the round's dated outcome document | open in the ledger — its own criterion is this document's existence | — |
| A-3 | minor | the proposal's Rationale cites the wrong lines for the journal's O_EXCL open | accepted-residue, class (C) | — |
| E-1 | major | the marker's 0600 mode is asserted by zero tests | verified-landed | `3837384` |
| E-2 | major | the sole seam guard cannot distinguish "runs once, only when landed" from "runs once, unconditionally" | verified-landed (=K-3) | `3837384` |
| E-3 | minor | the two mode-pinning tests claim to hold under any umask but never set one | accepted-residue, class (B) | — |
| E-4 | major | no test instruments the real production composition `load.Verb(verb.ConvertSkipMarker)` end to end | verified-landed | `3837384` |
| E-5 | minor | the "one directory-name home" invariant has no mechanical gate | accepted-residue, class (B) | — |
| S-1 | minor | the marker's exported functions take an unvalidated `dir string`, widening who can influence the path | refuted-with-reason (declassed:security-pii) | — |
| S-2 | minor | the marker unit preserves a missing-O_EXCL symlink window and an unbounded read | verified-landed (class:security-pii) | `3837384` |
| S-3 | minor | `dump.sql` lands at 0600 instead of the 0644 its sibling `STATE.md` takes | refuted-with-reason (declassed:security-pii) | — |

A-2's own row carries no `fix`, `verified` or terminal cell in the ledger —
its criterion reads "the proposal's Status section names this round's dated
outcome document under `docs/research/` by filename," and this document is
that outcome document: the applied proposal's Status (`openspec/changes/the-tracker-database-is-created-owner-only/proposal.md:100-105`)
already names the review tier as FULL per `.claude/critic-lenses.md` §0, and
now has this document to name alongside it, closing the gap
`.claude/critic-lenses.md` §0 rule (b) requires of a verifiable tier.

## What was fixed

**The marker unit's guards and its own tests.** `internal/skipmarker` (new
in `a520ae5`) shipped with no test file of its own (K-2); `3837384` adds
`internal/skipmarker/skipmarker_test.go`, eight tests pinning the mode, the
symlink refusal, the read bound, absence handling, whitespace trimming,
`Clear`'s idempotence, `Detail`'s two forms and `Path`'s join. Two of those
tests close guard gaps rather than merely documenting existing behaviour:
`Write` now opens with `O_WRONLY|O_CREATE|O_EXCL` so a planted symlink at the
marker's path is refused instead of followed, and `Read` now bounds what it
loads via `io.LimitReader` instead of an unbounded `os.ReadFile` (S-2); the
0600 mode is now asserted against a literal rather than the constant under
test, so widening `fileMode` fails the suite (E-1). A reader can check both
with `go test ./internal/skipmarker/...`.

**The load seam's nil guard, ordering assertion and negative case.**
`internal/load/verb.go` gains a package sentinel `errNoConverter` and a
guard at the top of `run` that refuses a nil `Converter` before any file is
touched, instead of the nil closure panicking after `land` had already
renamed the database into place (K-1). `TestLoadRunsTheInjectedConverter`
in `internal/load/convert_test.go` now stats the database *from inside the
converter closure* and fails if it is not yet present with nonzero size,
so a converter call moved earlier in `run` — not merely called an
unexpected number of times — fails the assertion (K-3, and E-2 by the same
fix under the ledger's `=id` convention). A new test,
`TestARefusedLoadRunsTheConverterZeroTimes`, seeds an incumbent database and
asserts a refused, unforced load calls the converter zero times (K-4). A
reader can check all three with `go test ./internal/load/...`.

**The shipped-catalog wiring test.** `cmd/strk/main.go` grows a `catalog()`
function (the base verb slice extracted verbatim from `run`), and
`cmd/strk/wiring_test.go` adds `TestShippedCatalogConvertsAPendingMarkerOnLoad`,
which registers `catalog()` into a real `cli.Registry` and drives `init`,
`gate skip-mark`, `dump` and `load --force` through `cli.Run`, then asserts
the marker file is gone and the tracked dump carries a `gate-skip` row —
the first test to exercise the real production composition
`load.Verb(verb.ConvertSkipMarker)` end to end rather than each half against
a stand-in for the other (K-5, E-4). Check with
`go test ./cmd/strk/... -run TestShippedCatalogConvertsAPendingMarkerOnLoad`.

**The refusal when no database exists.** `internal/verb/gate.go`'s
`ConvertSkipMarker` now `os.Stat`s the database path and refuses with a
`codeNotFound` `cli.CodedError` before calling `schema.OpenWrite`, leaving
the marker pending, instead of letting the driver silently create a
schemaless, non-owner-only-mode database file it then abandons on failure
(E-6). `internal/verb/gate_test.go` gained
`TestConvertSkipMarkerRefusesWithNoDatabase`. Check with
`go test ./internal/verb/... -run TestConvertSkipMarkerRefusesWithNoDatabase`.

**The test-design registration of the mode obligation.** `docs/v0-test-design.md`
revision 92 registers `TC-DB-77` (the fresh build `init` makes) and
`TC-DB-78` (the database `load` puts in place, which the migration rebuild
reaches through the same `Build`) — obligations the applied amendment added
to `docs/v0-spec.md` §9 with two Go tests but that the test design had not
named (R-1). Totals move to 1901 cases, `contract` 1673, `TC-DB` 78. Check
with `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`.

**The citation repairs.** `docs/v0-entity-state-reference.md` carried three
citations into Go sources that had gone stale before this round: SS-3's
`tasks.go:665` against `:668` for a reopen-precedence claim now reads
`tasks_status.go:403` against `:406` — the terminal-epic guard call and the
status switch (A-1); the BACKLOG and SS-14 rows' `epics.go:334-339`
citations for the two exclusive epic-close refusal branches now read
`epics.go:447-452`. Check by reading the cited lines directly:
`internal/verb/tasks_status.go:403` and `:406`, `internal/verb/epics.go:447-452`.

**The marker name's single home.** `internal/verify/verify.go:37` no longer
declares its own literal `skipMarker = "skip-pending"`; it derives the
constant as `skipMarker = skipmarker.Name` (NB-101). `internal/verify/rules_fs.go:661`'s
R15 violation message no longer hard-codes `.selftracked/skip-pending`; it
composes the same text from `instanceDir` and `skipMarker`, so the string a
user sees is unchanged (NB-201). Check with
`grep -n "skip-pending" internal/verify/verify.go internal/verify/rules_fs.go`
(no match at either file).

## What was refuted, and why

**D-1** (the split invalidates ~268 citations in dated research documents):
refuted because an executor probe checked all three sampled citations
against `655b466^` and each already failed to resolve there before the
split — the population is dated, point-in-time research documents by this
project's own convention, not a live contract the split broke.

**D-2** (the commit message's "no behaviour touched" claim omits that
intra-file line numbers also shifted): refuted because the message's claim
is about the moved bytes matching the pre-split file line for line, which
holds for the moved declarations; it makes no claim about absolute numbering
in the file that stayed behind, and no reader acts on one.

**R-2** (task #219's closing note discloses a divergence from origin
research): refuted because the finding names disclosure, not a defect — the
design fork it names is pre-signed by the round contract's NG-2.

**NB-102** (a surface test spells the tracker directory and marker names
literally): refuted because that test exists specifically to pin the
user-visible path as a literal string; deriving it from the constants the
code under test uses would make the assertion circular.

**NB-104** (a gate-test fixture helper re-implements the marker's bytes and
mode by hand): refuted because the helper deliberately writes the marker
directly so the verb package's fixtures do not depend on the unit under
test, and after the S-2 fix `skipmarker.Write` refuses an existing path,
which a fixture may legitimately need to overwrite.

**S-1** (the marker's exported functions take an unvalidated `dir string`):
declassed from security-pii and refuted — a leaf unit that owns the marker
file must take the directory as a parameter, which is the round's own ruled
shape, and all six call sites still pass the fixed instance constant; a
blinded independent re-check confirmed no attacker- or user-controlled value
reaches `dir`.

**S-3** (`dump.sql` lands at 0600 instead of 0644): declassed from
security-pii and refuted — pre-existing and untouched by any of the three
commits (confirmed against `6711d58~1`), and, independently of scope, 0600
is stricter than 0644, the opposite direction of a disclosure defect. A
blinded independent re-check agreed with both grounds.

## What is out of scope by the contract

- **NB-301, NB-302, NB-202, NB-103** — each names a defect shown to predate
  all three commits and untouched by any of them, disposed by **NG-3**
  ("a finding whose claim describes a defect that existed before `6711d58`
  and that none of the three commits touched routes to
  out-of-scope-by-contract"): the round reviews three commits, not the
  whole repository.

No finding in this round was disposed by NG-1, NG-2, NG-4, NG-5 or NG-6.

## Residue

Five rows were nominated into the project's residue register, all carrying
a review-by date of 2026-10-15:

- **NB-203** (class B) — the spec-derived oracle's bare-file-name citation
  convention became ambiguous once the split turned one `tasks.go` into six;
  closing it needs a citation convention decision plus a gate, which is
  implementation beyond this round's batches. Compensating: the three known
  citation instances in scope were corrected in the same round (A-1's fix).
- **E-3** (class B) — the two database-mode tests claim in prose to hold
  under any process umask but neither sets one, and both run in parallel so
  neither can; closing it needs a new non-parallel umask seam. Compensating:
  an executor probe ran both tests externally under umask 000 and umask 077
  and all four runs passed, and a further probe showed both tests failing
  when the mode is widened, so the property holds today and the tests are
  not vacuous.
- **E-5** (class B) — the "one directory-name home" invariant has no
  mechanical gate, and `goconst` at its default of three occurrences would
  not fire on a second literal; building the gate is implementation.
  Compensating: an executor probe counts exactly one non-test declaration of
  the literal today, and this round removed the two marker-name copies it
  found (NB-101, NB-201).
- **NB-1** (class C) — the applied amendment's rationale cites the wrong
  line range for the identity salt's `CreateTemp`+`Chmod` pair; correcting it
  means editing ratified rationale text. Compensating: the salt is in fact
  written by `CreateTemp` and chmod'ed 0600 further down the same file, and
  the staleness sweep that found the wrong citation is recorded.
- **A-3** (class C) — the same ratified proposal's rationale cites the wrong
  lines for the journal's O_EXCL open (the mode constants, not the open
  calls). Compensating: the claim the sentence makes is true — the journal
  is created 0600 with O_EXCL — only the cited line range is wrong.

## Evidence that the fixes hold

A fresh, independent verifier (pass V1) covered fourteen ids across all
three fix commits — `3837384` (K-1, K-2, K-3, E-2, K-4, K-5, E-1, E-4, E-6,
S-2), `defb49f` (A-1, NB-101, R-1) and `0a77525` (NB-201) — by reading the
ledger, the round contract and the three fix commits' full diffs directly
and re-deriving every criterion against the current working tree, rather
than trusting the fixer's prose. Result: 14 LANDED, 0 PARTIAL, 0 NOT
LANDED, no new finding. The verifier also walked all 22 lines the three fix
commits deleted, across 8 files, and judged every one: each deletion is
either a verified byte-identical relocation or an intentional, tested
behaviour or text change that is the fix itself — no loss.

A separate executor (X5) ran the mutation half of every mutation-backed
criterion on a throwaway copy of `0a77525`, confirming the mutated command
was never run against the live repository (`git status --porcelain` empty
throughout). Each mutation and the test that caught it:

- widening `fileMode` from `0o600` to `0o644` (E-1) → `TestWriteLeavesAnOwnerOnlyMarker` failed, reporting mode `0644`, want `0600`.
- replacing `Write`'s O_EXCL open with a plain `os.WriteFile` (S-2) → `TestWriteRefusesASymlinkAtTheMarkersPath` failed, reporting the write followed the planted symlink.
- replacing `Read`'s bounded read with a plain `os.ReadFile` (S-2) → `TestReadRefusesAnOversizedMarker` failed, reporting an oversized marker was read whole.
- removing the nil-converter guard in `internal/load/verb.go` (K-1) → the test binary panicked with a nil pointer dereference at the `convert(ctx)` call site, the exact shape the finding predicted.
- moving the converter call to the top of `run`, before `land` (K-3) → `TestLoadRunsTheInjectedConverter` failed ("the converter ran before the load landed") and `TestARefusedLoadRunsTheConverterZeroTimes` failed ("a refused load ran the converter 1 times, want 0").
- replacing `verb.ConvertSkipMarker` with a no-op closure in `cmd/strk/main.go` (K-5, E-4) → `TestShippedCatalogConvertsAPendingMarkerOnLoad` failed, reporting the load left the marker pending.
- removing the database-existence guard in `ConvertSkipMarker` (E-6) → `TestConvertSkipMarkerRefusesWithNoDatabase` failed, reporting the pre-fix error ("no such table: events") returned.

The executor also confirmed, unmutated, that all five affected packages
(`internal/skipmarker`, `internal/load`, `internal/verb`, `cmd/strk`,
`internal/verify`) pass together, and separately confirmed NB-201's fix by
composing the R15 message from its constants and comparing it byte-for-byte
against the pre-round literal: identical.

`make gates` exited 0 at each of the three batches (`3837384`, `defb49f`,
`0a77525`), per each commit's own message, and the verifier independently
re-ran every non-mutation `make gates` component (`build`, `vet`, `test`,
`lint`, `fix-check`, `vuln`, `check-pins`, `check-copies`, `check-hook-fence`,
`check-settings-fence`, `check-doc-links`, `binaries`) plus `check-test-design`
directly against HEAD, all exiting 0. `scripts/check-test-design.py`
reported 1901 cases (`TC-DB` 78, `contract` 1673) at HEAD, matching `defb49f`'s
own commit-message claim.

A blinded independent re-check ran on S-1 and S-3 before the security-class
ruling closed them: it confirmed both facts (the API-surface widening and
the 0600-vs-0644 mode difference are real) and independently concluded
neither is a genuine security or privacy defect of these three commits —
S-1 because no attacker- or user-controlled value reaches the `dir`
parameter and Go's `internal/` visibility caps the exposure to this module;
S-3 because it is pre-existing, out of scope by NG-3, and, even taken on the
merits, points in the under-permissive rather than the over-permissive
direction.

## What this round did NOT cover

No end-to-end coverage of the marker exists today:
`grep -rln "skip-mark" test/e2e/testdata` returns nothing, so the round's
evidence for the `gate skip-mark` → `load` path is unit tests plus executor
probes on a scratch tracker, not the repository's own e2e suite. The round
did not run the real pre-commit hook, so the marker's production writer is
exercised only through the verb it calls. Performance was not measured: the
split's effect on build or test time is out of scope. The critics read a
copy pinned at `a520ae5`; edits made to the working tree during the round
were seen by verification, not by the critics. The `6711d58` half was
reviewed two days after it landed and after four later commits touched
neighbouring files, so a finding against it had to show its defect came
from `6711d58` itself and not from a later commit.

The verifier's own coverage statement: it did not execute any mutation half
of the six mutation-backed criteria (K-1, K-3, E-1, E-4, E-6, S-2) — that
was the separate executor's task, and the verifier did not guess or infer
its result, only the unmutated half at HEAD. It did not re-verify ids
outside its assigned fourteen. It ran `make gates`'s components
individually rather than via one invocation. It did not attempt to
independently re-verify the round contract's own Non-Goal or residue-class
adjudication text — only the fixed criterion cells, the fix commits for its
fourteen ids, and the deleted-line list.

The round itself opened describing this repository as unpublished; it was
corrected mid-round by a numbered contract amendment (Amendment 1,
2026-09-15) recording that the repository is in fact published — checked
2026-09-08, when the API reported `"private": false` and an anonymous fetch
returned HTTP 200 — so the security lens's brief was read with the
repository already public, which tightens the leak facet and relaxes
nothing.

## Triage candidates

Four defects were recorded but not acted on in this round, each disposed
out-of-scope-by-contract under NG-3 because they predate all three reviewed
commits:

- **`cmd/strk/main_test.go:14`** — `TestRunWiresTheVersionGate` calls `run()`,
  which assigns the package-global `cli.VersionGate` and never restores it,
  so later tests in the `cmd/strk` binary inherit gate state from test
  ordering (NB-103).
- **`docs/v0-test-design.md:3213`** — a blank line splits section 5.3's
  TC-DB case table in two, leaving the block from TC-DB-75 onward without a
  header row; the gate that reads case rows does not notice the split
  (NB-202).
- **`internal/verify/verify.go:13`** — inside the package doc comment, a
  sentence is appended to the end of an already-full line, leaving that
  comment line far wider than its neighbours in the same block (NB-302).
- **`internal/verify/verify.go:35-36`** — `dbFile = "db.sqlite"` and
  `dumpFile = "dump.sql"` remain hand-kept second copies of the same two
  names defined (unexported) at `internal/instance/instance.go:43-44`, the
  same one-name-two-homes class this round closed for the marker's name but
  left standing for these two instance file names (NB-301).
