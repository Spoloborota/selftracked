# selftracked v0 — refactoring & testing specification and phase-4 execution plan

Revision 3, 2026-09-09. The deliverable of epic `stabilization` criterion 5
(story S7): the phase-4 specification that settles implementation
governance, the ordered bug-fix queue, the testability refactoring, and
the acceptance wiring. Inputs: `docs/v0-test-design.md` (1564 cases, four
classes), `docs/research/2026-07-26-go-testing-practices.md`
(recommendations 1–9), `docs/research/2026-07-26-entity-lifecycle-modeling-practices.md`,
`docs/v0-spec.md` §16 (the mandated quality gates), the tracker's task
notes for #93–#140, and the two divergence audits' adjudications.

**Ratification status.** Criterion 5's text requires this document to be
owner-ratified. PO decision #139 (2026-08-09) supplies the conditional
pre-ratification mechanism for the autonomous run: the document counts
as ratified once its critic round converges to a terminal fix-ledger and
`make gates` + `verify` pass on the result. That round's tier is FULL by
story S7's own owner-signed DoD ("Review: FULL critic round per the
protocol"), not by #139, whose text names no tier. The owner's live
review is deferred to pre-push, and nothing is published before that
review. The round's record and the ledger's terminal state are cited in
S7's closing evidence.

## 1. What this document settles, and what it does not

Settled here, per the story DoD: (1) where the code work lands (§2);
(2) the ordered bug-fix queue with batch shape and review tier per batch
(§3); (3) the testability refactoring — seams, libraries, and the test
infrastructure — against the research's recommendations 1–9 (§4); (4) the
acceptance wiring for the design's `pending` and `regression` cases (§5);
plus the working rules any batch obeys (§6) and the explicit deferrals
(§7).

Not settled here: the outcomes of decision tasks (#113's message-shape
ruling, #140's story-title adjudication, #125's amendment draft, the two
#141 proposals) — each is queued with its gate named, and the spec states
where its outcome slots in when the owner rules. This document adds no
scope beyond the tracker's existing records: every queue row cites a task
that already exists.

## 2. Implementation governance: a successor epic

**The code work lands under a successor epic, `hardening`; `stabilization`
closes when this specification is ratified.** Grounds:

- Criterion 5 — the epic's last open criterion — completes with this
  document's ratification. The five criteria were PO-ratified as the
  epic's phasing (2026-07-26, phases 0–4 mirror criteria 1–5), so holding
  the epic open past its met criteria to house fifty-odd code tasks would
  turn the criteria device into decoration: an epic whose close conditions
  are met but whose closure waits on work its criteria never named.
  Adding a sixth criterion post-hoc would re-open a ratified phasing —
  a scope change better served as a new epic with its own criteria than
  as an amendment to a finished one.
- The bootstrap set the precedent: `v0-bootstrap` closed and
  `stabilization` succeeded it; each epic keeps a bounded record.
- The successor inherits crisp criteria this specification can state now
  (below), where a stretched `stabilization` would inherit vague ones.

**Epic `hardening` — goal and criteria.** Goal: land the phase-4 queue
and the test infrastructure this specification defines, closing the loop
the stabilization epic opened: every adjudicated defect fixed or
explicitly deferred by the owner, every `pending`/`regression` case in
`docs/v0-test-design.md` flipped or explicitly deferred, the §16-mandated
suite classes in place. Criteria (created verbatim at epic creation):

1. The five fail-open security tasks named in the DoD of
   `stabilization`'s story S7 (#126, #127, #128, #129, #135), together
   with the two further security-class tasks the second-pass audit
   escalates (#112, #121), are closed with their design cases flipped
   and a FULL review each.
2. The test harness of §4 exists and runs in `make gates`: testscript
   e2e suite, real-SQLite unit conventions, the expected-fail manifest,
   and merged coverage reporting.
3. Every task in §3's queue is DONE, or WONT-DO/parked by an explicit
   owner ruling recorded in its note.
4. The expected-fail manifest is empty, or every residual id cites the
   owner ruling that defers it.
5. The §16 gate classes beyond the harness — property suite, whitelist
   fuzzing, serializer mutation tests, dump byte-determinism across OS
   runners, a red fixture per V-rule and per schema gate, and the R11
   variant table (kept and extended from the pre-refactor
   `internal/verify/r11_test.go`, including the must-not-match
   commented-out reference) — exist and are green in CI.

Story shape: one story per §3 batch, plus a harness story, a
property/fuzz/mutation story, and a close-audit story. Story ids are
allocated by `story add` at epic creation in exactly the order of the
table below, so the table's ids are the tracker's real ids (ids are
per-epic: `hardening`'s S1–S9 are distinct records from
`stabilization`'s). The table, not the prose order, is the normative
story-to-batch mapping:

| Story | Scope | Review tier |
|---|---|---|
| S1 | The test harness of §4 (criterion 2) | MEDIUM |
| S2 | Batch B1 | FULL |
| S3 | Batch B2 | FULL |
| S4 | Batch B3 | MEDIUM |
| S5 | Batch B4 | MEDIUM |
| S6 | Batch B5 | MEDIUM |
| S7 | Batch B6 | MEDIUM |
| S8 | Property suite, whitelist fuzzing, serializer mutation tests, dump byte-determinism across OS runners, a red fixture per V-rule and per schema gate, and the R11 variant table's extension beyond the four red fixtures #126 lands in S2 (criterion 5) | MEDIUM |
| S9 | Consolidation and close audit | FULL |

Story numbering is an inventory, not an execution order. Execution
order is S1 first, then §3's batch order (S2 through S7, each with its
batch); the rest of S8's work may proceed in parallel from S1 onward.
One part of S8 is scheduled rather than parallel: the load-door
whitelist-fuzz target lands **inside S2**, alongside #129, since the
design's TC-LOAD-35 seeds exactly the whitelist boundary #129 fixes
(meta keys outside the schema-v1 five, step 4), and its neighbouring
load-door fuzz rows TC-LOAD-33 and TC-LOAD-34 seed the same door's
step-1 byte-equality and step-2 grammar-shape boundaries; TC-PATH-23
is #128's own pending fuzz case. Stories are created when the epic
is, with DoDs derived from this section; the DoD text of each story is
owner-visible in the tracker before its work starts, per the standing
rule that the implementing agent never edits its own stage's scope.

## 3. The ordered bug-fix queue

Ordering principles, in force across the whole queue: security first
(fail-open before fail-noisy — an unnoticed hole outranks a wrong
message); within a theme, the task whose fix unblocks or de-risks the
next goes first; a decision-gated task waits for its ruling without
blocking its batch (it moves to the next batch still open); every landing
carries its tests in the same change and flips its design cases (§5).

**Batch B1 — the five fail-open security tasks. Review tier: FULL, one
task per landing.** The five-task set is the owner-signed DoD of
`stabilization`'s story S7 in its own wording, not an audit
classification. The second-pass divergence audit's §2.4 security-class
escalation list holds six items (#128, #129, #135, #112, #121, #126),
and the two of them outside this batch — #112 and #121 — land in B2
under the same criterion-1 guarantee as the five: closed with their
design cases flipped and a FULL review each. Order and rationale:

| # | Task | Why this position |
|---|---|---|
| 1 | #129 — `load` refuses `meta` keys outside the closed schema-v1 set | The load door is the stated security boundary — `docs/v0-spec.md` §8.5 ("Loading untrusted dumps") declares it, and the oracle carries it as its own §10.2 heading (`docs/v0-entity-state-reference.md`); everything else trusts what it admits |
| 2 | #128 — path-root bound at `paths set`/`move` and `import`; one resolution base | The second untrusted-input door; a root escaping the repository defeats the sandbox every other rule assumes |
| 3 | #126 — R11 existence/relativity/mode check + four red fixtures | The hook chain is the gate that runs everything else; its fail-open is the audit's oldest standing escalation |
| 4 | #135 — R12 widened matching-event predicate (facet a); the terminal-stories discriminator (facet b) is decision-gated | Closes the forged-terminal-state detection gap; depends on nothing above but is detection, not prevention — hence after the two doors and the gate. Facet (a) — correlating the matching event with the terminal transition — is queued as written and lands in S2. Facet (b) — the DISSOLVED-without-ledger discriminator — is the design question the task's own note routes to the owner: it goes as an IN-REVIEW task at S2's start, and only facet (b)'s case flips wait for that ruling; facet (a)'s do not |
| 5 | #127 — `epic dissolve` terminal-epic precheck before the cascade | Fail-open write on a terminal epic; smallest blast radius of the five |

**Batch B2 — security-adjacent surface (tier FULL).** #121 (`init`'s
activation advice can disable a host's incumbent hook chain — the advice
must detect and name the incumbent) and #112 (import echoes unbounded
corpus text into agent-read refusals — bound it like the sibling path).
#113 (the constraint-refusal message shape) is decision-gated: its ruling
lands a spec sentence first (the task's own text); if the owner rules
while B2 is open the code half joins B2, else it slots at the head of B4.

**Batch B3 — event-trail and invariant integrity (tier MEDIUM — one
fresh-context reviewer).** #94 with its second-pass extensions (the
RowsAffected guard on `epic activate`/`pause`, `park`/`unpark`,
`epic dissolve`, `config set` — one guard pattern, all sites), #93
(DUPLICATE re-affirm corrupting R7's invariant), #104 (`reopen` clears
`parked` without the mandated event), #106 (derived tokens in
`events.entity` breaking R8 resolvability), #102 (story-field `edit`
events lacking the old value), #122 (`criteria check` on a terminal epic
records while printing it recorded nothing), #107 (`bounded()` severing
UTF-8 runes into the dump).

**Batch B4 — import door (tier MEDIUM).** #109 (materialized stories
written PLANNED regardless of episode state; counts line), #117
(placeholder→`legacy:` conversion fires only on DONE rows), #123
(`a..b` resolving only its right endpoint), #130 (re-import into a
carrying instance silently duplicating worklog rows), #116 (`worklog add`
accepting `V-abc`/`V-` shapes R4 then flags red), #134 (md-table
unknown-section refusal naming the format and accepted headings).

**Batch B5 — refusal surface and validation (tier MEDIUM).** #96
(note-less DONE/WONT-DO surfacing raw driver CHECK text), #101
(`worklog add` refusals naming routes a terminal epic refuses), #103
(`--dup-of` rejecting the spec's `#NN` form), #105 (`paths`/`link`
positionals missing the §8.1 control-character gate), #111 (`stale`'s
git-not-executable exit class), #114 (close condition 5's conjunct and
condition 2's `S[0-9]*` narrowing — with its spec-alignment half), #115
(`status_note` rewritten on note-less transitions), #118 (`paths set`
scope-token validation: empty scope, colon-in-scope — its `SS-16` re-set
half is decision-gated, below), #119 (the runnable classifier's
strict-`>` boundary — decision-gated, below), #120 (`criteria met`
swallowing driver errors into `not-found`), #131 (canonical decimal for
`idle_days`/`prime_cap` — **landed early**, pulled forward into B1 as the
blocker of the load door's own round-trip refusal; the id stays listed so
the queue's accounting keeps every task it was written with), #132 (the
three divergence refusals naming both directions and the selecting
test), #133 (gitignore template covering all four staging patterns).

**Decision-gated inside B5.** Two of B5's tasks carry an open question
in their own notes and take #113's treatment. #118 splits: the
scope-token validation half (empty-but-present scope, colon-inside-scope,
and the current-root `paths move` asymmetry) is queued as written, while
the re-set semantics of an existing `(class, scope)` — the reference's
open question `SS-16`, which no task owns today — need a spec sentence
through the amendment flow before code lands on them; that half rides an
amendment proposal opened at S6's start and joins #118's landing if it is
accepted while B5 is open, else it slots into B6. #119's note ends in an
undecided fork (`>=` plus an empty-command refusal at `criteria add`, or
state the boundary as it stands); that ruling goes to the owner at S6's
start and precedes the code, which implements whichever branch is ruled.
Because each case's expected value turns on the ruling as well as on the
fix, the design's `TC-REG-24` (#118) and `TC-REG-25` (#119) stay in the
expected-fail manifest (§5) until **both** the ruling and the dependent
fix have landed.

**Batch B6 — surface consistency and minor warts (tier MEDIUM — gates
plus a single fresh-context reviewer pass).** #97 (parked NEEDS-TRIAGE rows in
`prime`'s triage queue), #108 (`--json` honoured at twelve call sites —
registry-wide), #110 (`show epic:SLUG` omitting the promised artifact
listing), #95 with #140's ruling (the story-title edit domain: #140
adjudicates which side is the defect, then #95 lands the winning fix;
linked as one queue slot), #98 (the minor-warts bundle, as one sweep).

Tasks outside the queue by design: #125 (drafting work product for the
owner, not code), #136/#137/#138 (closed), the two #141 proposals (if
ratified, `cycle-scope-is-stated` is doc-only and
`worklog-commits-shape-is-gated` appends its code half to B5), and the
pre-stabilization backlog (#1–#89), which stays outside phase 4 — §7.

## 4. Testability refactoring

The research's recommendations 1–9 are adopted as written; this section
binds each to this codebase's concrete seams. The refactoring is
deliberately minimal: seams are introduced where a §16-mandated test
class cannot otherwise be written, never speculatively.

**Adopted stack (recommendations 1, 3, 4, 5, 6, 7, 9).** Real SQLite
(`t.TempDir()` files — `:memory:` where no dump/load leg rides) for every
trigger-enforced transition; `stretchr/testify` promoted to a direct
dependency; mockery v3 with a `.mockery.yml` packages-mode config, used
**only** at the external seams below; no `suite` package (plain
functions, tables, `t.Run`, `t.Parallel()`); `pgregory.net/rapid` for the
verb-sequence property tests, taking recommendation 6's model as it is
stated there — both documents, the phase-1 oracle
(`docs/v0-entity-state-reference.md`) for the pre/postconditions and the
phase-3 design (`docs/v0-test-design.md`), whose `prop` rows are the
cases the suite encodes; no testcontainers; `paralleltest`/`tparallel`
stay enabled.

**Seams (recommendation 2 — external or nondeterministic only):**

1. **Clock.** The wall clock is read at two entry points, and the seam
   covers both. Event timestamps and worklog append dates read it inside
   the verb pipeline, through that pipeline's `now()` helper
   (`internal/verb/pipeline.go:62-64`); R10's staleness cutoff reads it
   in the verify rule-runner (`internal/verify/rules_fs.go:328`), which
   lives in package `verify`, is reached from `main`, and never travels
   the pipeline. A `Clock` interface (`Now()`) is taken at each of those
   two boundaries, real by default, mocked in unit tests that assert
   timestamp-bearing rows and R10's idle-epic cutoff. No verb body and
   no rule body takes a time parameter.
2. **Subprocess runner.** R5's `git cat-file`, `stale`'s `git diff`,
   import's date derivation and the hook-chain checks shell out, and so
   do `paths move`'s `git mv` (`internal/verb/dict.go:243`) and its
   work-tree probe `git rev-parse --is-inside-work-tree`
   (`internal/verb/dict.go:256`) — the code path #128 (B1) touches. One
   exec site is a different class, and the same seam covers it:
   `executeCriterion` (`internal/verb/criteria.go:32`) runs an arbitrary
   `sh -c` command as the `criteria check`/`criteria met` driver, where
   every git call above is a fixed-argv invocation; the queue reaches
   this site at #120 and #122, whose defects are in that driver's error
   handling. A runner interface at the exec boundary lets unit tests of
   rule logic and of driver-error handling feed canned results; the
   testscript e2e suite and the R5/R11 fixtures keep using **real git
   objects** as §16 mandates, and the criterion cases in that suite keep
   the real shell — the mock never substitutes where the spec demands
   real fixtures.
3. **Write-tail unification.** The dump + STATE.md + sidecar
   regeneration triad is not one tail today: its parts are invoked from
   five sites — the pipeline's `regenerateDerived`
   (`internal/verb/pipeline.go`), `load`'s own `run`, which writes the
   sidecar directly (`internal/load/verb.go:103`), the migration's
   `redump` (`internal/migrate/gate.go:374-377`), `init`'s
   `writeDerived` (`internal/scaffold/scaffold.go:235,245`), and the
   standalone `state` verb, which calls `renderState` on its own
   (`internal/verb/state_verb.go:40,55`). The refactor **unifies those
   five behind one component**, so verb-body unit tests run against
   real SQLite without touching the filesystem and the component itself
   is tested once, directly, including its staging and rename
   semantics. This is the one *reduced-coupling* refactor; none of the
   five call sites changes behaviour, and the unification lands as its
   own reviewed change before any batch that leans on it.

No fs-abstraction seam: path and root semantics are exactly what the
security batch fixes, and abstracting the filesystem would test the
abstraction, not the semantics. Sandboxing needs are met by
`t.TempDir()` and testscript's fresh work dirs.

**Test infrastructure (recommendation 8 and §16).** A testscript e2e
suite (one txtar per scenario, real binary, fresh temp dir, git fixtures
generated in-script, golden `cmp` on dumps and JSON, literal exit
codes); `GOCOVERDIR` wired through the testscript runs and merged with
unit-test coverage via `go tool covdata` into one reported number (no
numeric threshold is set by this document — the honest number is the
deliverable; a floor is the owner's call once the number exists);
whitelist-parser fuzzing for the `load` door; serializer mutation tests;
the dump byte-determinism matrix across OS runners; a red fixture per
V-rule and per schema gate; and the R11 variant table, which already
exists pre-refactor as `TestHookReferencesVariantTable`
(`internal/verify/r11_test.go`) — the suite keeps and extends that
table, including §16's must-not-match commented-out reference, rather
than restarting it, while #126 in B1 adds R11's four red fixtures.
Vehicle names match `docs/v0-test-design.md`'s four vehicles (`unit`,
`cli`, `prop`, `fuzz`), so a design row's vehicle names the harness
that implements it.

## 5. Acceptance wiring: how pending and regression cases flip

The design ships 47 `pending` and 29 `regression` cases — both classes
assert contracts the shipped binary does not yet keep, and both are
**expected to fail** until their task lands. The wiring makes the flip
mechanical and the suite green throughout:

- **The expected-fail manifest.** A tracked file,
  `test/expected-fail.txt`, lists the case ids currently expected to
  fail — seeded with exactly the design's `pending` and `regression`
  ids. The harness maps case ids to tests by the naming convention
  (`TC-<SECTION>-<n>` embedded in the test or txtar name) and reads
  each listed id in one of three states: **outstanding** — no authored
  test carries the id yet, which is tolerated and reported, because
  authored coverage grows batch by batch and the gates have to stay
  green from S1 on; **green** — the id's test FAILS, the expected state
  while the fix is unlanded; **red** — the id's test PASSES, meaning
  the manifest is stale, because an unexpected pass says the landing
  forgot its deletion. Refusal fires in exactly one case: a manifest id
  that matches no `pending`/`regression` row in the design — the typo
  and staleness guard on the manifest itself.
- **Multi-test ids.** Several tests may carry one case id; while the id
  is listed, the expectation applies to their conjunction — ALL of them
  must fail, and any one passing is the red-stale state above. One test
  carries at most one case id.
- **`prop` and `fuzz` cases collapse to one outcome.** A `prop` or
  `fuzz` case listed in the manifest is represented by a pinned
  deterministic instance — a fixed seed or scenario whose test name
  carries the case id — so the case collapses to one pass/fail. The
  generative run around it (rapid's random sequences, the fuzzer's
  corpus exploration) stays outside the manifest's inversion logic.
- **A landing flips by deletion.** The task's change deletes its case
  ids from the manifest in the same commit that fixes the code; the
  suite then requires those cases to pass. The deletion *is* the
  acceptance evidence, cited in the story's worklog `gate` field. A
  `pending` case whose amendment contract now holds is re-classed
  `pending` → `contract` in `docs/v0-test-design.md` (its `cites`
  trading `pending #N` for the amendment's `spec:§N`); a `regression`
  case keeps its class — it stays as the defect's guard — and only
  leaves the manifest.
- **The script is the arithmetic.** `scripts/check-test-design.py`
  gains a second input — the manifest file `test/expected-fail.txt` —
  and asserts over the two files together: (a) every manifest id exists
  in the design as a `pending` or `regression` row; (b) no manifest id
  belongs to a task the tracker records as DONE, the task status being
  read from the tracked dump, which keeps the check deterministic and
  needs no walk of git history; (c) §13's counts are recomputed as they
  are today, never hand-edited. A manifest entry that outlives its DONE
  task fails the gate under (b).
- Cases whose class the design already marks as today-true (`contract`,
  `char`) never enter the manifest; a `char` case failing after a fix
  is a register question, not a defect — the design §1 rule stands.
- **Paired today-truth rows travel with the landing.** A landing also
  updates the paired today-truth rows the design marks for its cases,
  in the same change: a `contract` row that pins the pre-fix behaviour
  — `TC-PATH-21`/`TC-PATH-22`, paired with #128's `pending` rows — is
  re-pointed at the amended contract or retired under the design's own
  pairing rule, and a `char` row whose pinned behaviour the fix changes
  — `TC-SW-19`, paired with `TC-EVENT-39`/#130 — is re-pinned with the
  register entry it cites answered. A paired row left asserting a truth
  the landing has just made false is an unlanded landing, not a
  register question.

## 6. Working rules for every batch

- **One task, one landing**: code + tests + manifest deletion + design
  re-class + paired today-truth rows updated (§5's paired-case clause)
  in one reviewed change; batches group review and ordering, not
  commits.
- **Review tiers.** The tier of a change follows the riskiest object class
  it touches (ADR 0003; the table and its rules in
  `.claude/critic-lenses.md` §0), and the three names FULL, MEDIUM and
  LIGHT mean what that table says: a full panel, two lenses, no round.
  Phase 4 was reviewed before that rule under a definition by reviewer
  presence, kept here as a historical record only and not as a live
  definition: FULL — verification commands, a fresh-context reviewer and
  the full review checklist (the batch-story closes of B1 and B2, and S9,
  the epic-close audit; B1 and B2 ran as a fresh-context critic round per
  the `critic-ledger` plugin, which on 2026-08-13 replaced the retired
  `.claude/rules/critic-protocol.md`, with the standing security-and-leak
  lens); MEDIUM — verification commands plus one fresh-context reviewer
  (B3–B6, S1 and S8); LIGHT — verification commands only, no reviewer (no
  batch). The vocabulary came from the bootstrap execution plan §5, frozen
  at S10 close. Those phase-4 assignments stand as recorded.
- **Done means a command exited 0** (non-negotiable 3): every story's
  worklog cites `make gates` and the suite run; the reviewer re-runs
  both from a fresh context.
- **Deviations travel the amendment flow** (non-negotiable 1): a fix
  that needs the spec to move files its proposal first and its batch
  slot waits; the queue explicitly tolerates a batch closing with a
  decision-gated task still open (§3's rule).
- **The tracker is written through verbs only**; every batch story ends
  with a bookkeeping commit; nothing is pushed by an agent — publishing
  stays the owner's act.

## 7. Explicit deferrals

- The pre-stabilization backlog (#1–#89, including the ten parked
  tasks): outside phase 4; re-triaged after `hardening` closes.
- Performance, latency, and concurrency beyond the stated same-machine
  cases: the design's P9 exclusion stands.
- The schema-v2 migration corpus (§16): activates "from schema version
  2 on"; v1 ships none.
- A numeric coverage floor: deferred until the merged number exists
  (§4); setting it is the owner's call.
- `go-openapi/testify/v2`: revisited only on a concrete pain point
  (research recommendation 4's own clause).

## 8. Revision history

- Revision 1 (2026-08-10, story S7): initial specification, written
  under PO decision #139's conditional pre-ratification mechanism. The
  round's tier is FULL by story S7's own owner-signed DoD ("Review:
  FULL critic round per the protocol"); that round and its fix-ledger
  are the ratification gate, with the owner's live review deferred to
  pre-push.
- Revision 2 (2026-08-10, epic `hardening`, story S2's close round): a
  **non-normative temporal refresh** of §3's batch listing — #131 is
  marked landed early, having been pulled forward into B1 as the blocker
  of the load door's round-trip refusal. No batch membership, order,
  tier, seam or acceptance clause changed, and the ratified rev-1
  contract stands; the id is annotated rather than deleted so the queue
  still accounts for every task it was written with.
- Revision 3 (2026-09-09, epic `process-review`, story S5's queue
  rulings): the §6 "Review tiers" bullet states the current rule (ADR
  0003, tier by riskiest object class) first, keeping the phase-4
  reviewer-presence definitions as history only. No batch membership,
  order, seam or acceptance clause changed; no tier assignment is renamed.
