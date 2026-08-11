# selftracked v0 — residue register and remediation spec

Status: **DRAFT, revision 1** — for the critic round, then the coordinating
agent's refute-by-default adjudication, then the owner's ratification of the
two classes critic-protocol rule 6 reserves to him (an accepted deviation
from the spec or the plan; any privacy- or security-class finding). No item
in this document has been implemented. It exists because implementing a
finding at the moment it is found spreads unreviewed decisions across a run;
the owner's instruction of 2026-08-11 is that findings are collected here
first, critiqued as a set, and implemented only afterwards. Tracker record:
task **#167**, epic `hardening`. The tasks schema carries no story column,
so the task is not placed under a story; per the task's own note this
document is input to story **S9** (consolidation and close audit, review
tier FULL).

Scope: everything discovered during the `hardening` run (stories S1–S8,
2026-08-10 → 2026-08-11) that is **neither landed nor explicitly accepted**.
A finding fixed inside its own landing, or accepted with a recorded reason,
is not repeated here — those live in the tracker's DONE notes and in the
stories' `review` fields.

Out of scope, deliberately: the findings of the pre-publication disclosure
audit. They map this project's own exposure surface and stay in the local
untracked digest the owner reads before publishing; §6 records only the
**process** conclusions that bear on the repository's own gates.

## How to read an item

Each item carries: what was found, the **evidence** (a command or a
`file:line` verified when this document was written), why it matters, its
**class**, and a **proposed disposition** — a proposal, not a decision.

Classes: **code** (a defect in shipped behaviour) · **spec** (a sentence the
documents owe) · **process** (a rule or gate that failed to prevent
something) · **owner** (a judgment reserved to the owner) · **residue** (a
gap that may be accepted as stated rather than closed).

The critic round's job is to refute these, not to polish them. An item that
survives refutation is implemented; an item that does not is struck with its
reason recorded here.

---

## 1. Two verbs read like readers and are not

**Found.** An implementer running S8-B ran `criteria check` believing it a
read verb; it appended an events row, which its tail carried into the
tracked dump and `STATE.md`. The S8 close reviewer, working under an
explicitly read-only mandate, ran the property suite's red-proof toggle and
wrote a `rapid` failure artifact into the tracked tree. Two agents, two
different read-only mandates, one day.

**Evidence.** `internal/verb/criteria.go:310` returns an `Event` from
`criteriaCheck`'s write closure on a non-terminal epic (on a terminal epic
the same function returns `errReportOnly` and records nothing — the
report-only carve-out is stated in **R16's rule row under §7**,
`docs/v0-spec.md:1395`, and in the spec's revision preamble at
`docs/v0-spec.md:71-72`; §6.4's body does not state it).
`internal/verb/state_verb.go:32` — `stateRun` mutates no tracker
row but rewrites the tracked `STATE.md`. Neither fact appears in
`.claude/rules/selftracked.md`, whose only statement on the subject is that
"the read verbs (`list`, `show`, `log`, `prime`) are cheaper" — a sentence
about cost, not about safety.

**Why it matters.** A critic that mutates the artifact under review has
destroyed the property the review exists to establish, and neither agent
noticed until after the fact. The rule file is the one document every fresh
agent reads.

**Class:** process. **Proposed disposition:** state the trap in
`internal/scaffold/templates/claude_rule.md` and copy it to the installed
`.claude/rules/selftracked.md` (the drift gate `scripts/check-installed-copies.sh`
guards the pair, so the template is the side that changes). The sentence
names the two verbs, says what each writes, and lists the verbs that touch
nothing. Source-file citations do not belong in the template — an adopter
installs the binary, not this source tree.

**Open question for the critic:** is a rule sentence sufficient, or should
the read-only contract be mechanical — e.g. a `--dry-run` on `criteria
check`, or an environment flag a critic sets that makes every write verb
refuse? A rule that depends on being read has already failed twice.

**Adjudicated default (the question stays open, the item does not).** The
rule sentence **is** the disposition and lands now, on its own. The
mechanical-enforcement option is routed as a **separate tracker task for the
owner's triage**, and its non-resolution does not block the rule sentence:
an unanswered "should this also be mechanical?" is not a reason to leave the
two verbs undocumented for another run.

## 2. The property suite writes its failure artifacts into the tracked tree

**Found.** `SELFTRACKED_PROP_REDPROOF=1 go test ./test/prop` produces a
`rapid` failure file under `test/prop/testdata/rapid/`. Nothing ignores it.

**Evidence.** `git check-ignore -v test/prop/testdata/rapid/TestX-20260811.fail`
→ no output, exit 1 (not ignored). The toggle is documented as a permanent
part of the suite at `test/prop/prop_test.go:134-149`.

**Why it matters.** The documented way to demonstrate the suite can fail
leaves an untracked artifact in a repository whose working tree is expected
to be clean, and `rapid`'s replay mechanism (TC-SW-21) depends on that file
existing — so it cannot simply be deleted by the test.

**Class:** process. **Proposed disposition:** the **`.gitignore` route**,
**decided at adjudication** — this is a technical implementation detail, not
a judgment reserved to the owner, and it is settled here rather than routed:
`.gitignore` ignores rapid's failure-artifact path under `test/prop/`
(`test/prop/testdata/rapid/`). That satisfies TC-SW-21, whose contract is
that a persisted failure replays — the file keeps existing and rapid keeps
finding it; only git stops seeing it. Directing the artifact elsewhere is
not taken. `test/prop/prop_test.go`'s red-proof documentation says where the
file lands and that it is ignored rather than tracked.

**Done when.** `SELFTRACKED_PROP_REDPROOF=1 go test ./test/prop` is re-run,
`git status --porcelain` then reports no untracked artifact, and
`git check-ignore -v` on the produced path exits 0.

## 3. A stale in-code comment contradicts what landed

**Found.** `internal/verify/verify_test.go:1310` describes the rule-fixture
population as "Stage 0's fk plus every Stage-1 rule except R14, deferred to
S8c". R14 landed: the same file at `:92` says the assertion "(the folded
R14, S8c) now asserts STATE.md byte-equals its render."

**Evidence.** Both lines read when this document was written; they
contradict each other inside one file.

**Why it matters.** Small, but it is the class this project has been burned
by: a comment that describes an earlier world, read later as current fact.

**Class:** code (comment). **Proposed disposition:** correct `:1310` to
describe the landed state.

**Done when.** `grep -n "deferred to S8c" internal/verify/verify_test.go`
returns nothing — the stale phrase is gone — and the corrected comment at
that site agrees with the landed state described at
`internal/verify/verify_test.go:92`.

## 4. `NOTICE` omits test-only dependencies, one of them weak-copyleft

**Found.** S8-A added `pgregory.net/rapid v1.3.0` (MPL-2.0) — the first
weak-copyleft library in the test path. `NOTICE` does not list it, and does
not list the two test-only libraries that predate it.

**Evidence.** `go.mod:16` (`pgregory.net/rapid v1.3.0`), `go.mod:13-14`
(`github.com/rogpeppe/go-internal`, `github.com/stretchr/testify`). `NOTICE`
read in full (26 lines): it lists build-time tools (golangci-lint GPL-3.0,
govulncheck) and runtime dependencies linked into the binary (the four
`modernc.org` libraries), and no test-only library. `scripts/check-pins.sh`
grepped for a licence clause: none — nothing gates this.

**Why it matters.** `NOTICE` already carries a build-time GPL tool *with a
stated reason*, which sets the precedent that non-linked tooling is listed
when the licence warrants a note. rapid is unmodified and not linked into
the released binary, so the omission is defensible — but it is currently
implicit, and the next test-only dependency inherits the same silence.

**Class:** owner **and** process — the split item 7 already demonstrates.
Owner for the licensing-content judgment, which stays reserved to him;
process for the ungated check: no script and no gate would catch a future
test-only dependency missing from `NOTICE` (`scripts/check-pins.sh` carries
no licence clause — "nothing gates this", above), which is this document's
own definition of a process defect. **Proposed disposition:** the owner
decides between listing test-only dependencies in `NOTICE` under their own
heading with the not-linked reason stated, and stating once — in `NOTICE`
itself — that test-only dependencies are deliberately not listed and why.
Either closes the silence; the coordinating agent should not pick for the
owner, because the choice is about what this project asserts publicly about
its licensing.

**Done when — the prose-only case, stated rather than left implicit.** No
command confirms this item: nothing reads `NOTICE`, so there is no gate to
exit 0. Done is a **human re-read** of `NOTICE` against `go.mod`'s test-only
dependency list — the owner's chosen wording present, and every test-only
module in `go.mod` either listed under it or covered by the blanket sentence.
The check becomes mechanical only if the process half above is closed by a
gate; until then this item is confirmed by reading, and says so.

## 5. The dump's accepted mutation class owes a spec sentence

**Found.** S8-A's mutation battery classifies 31 byte-level mutations of a
valid dump. One — deleting a whole, internally consistent `task_links` row —
is **accepted** by the load door and produces a different database. It is
pinned as an explicit third expectation kind so a future widening shows as a
diff, and the argument for accepting it is that §8.5's parser validates
grammar and §7's DB-only rules validate internal consistency, so neither has
an external truth against which a removed-but-consistent row is missing; the
controls that do see it are §8.4's sidecar, R1's first check, and the
tracked dump's own git diff.

**Evidence.** The class table in `test/mutation/mutation_test.go`; the
argument is recorded in the S8-A landing commit and in the test's own
comment, and nowhere in `docs/v0-spec.md`.

**Why it matters.** The load door's perimeter is a security boundary the
spec describes at length. A stated boundary with an unstated hole is the
shape this project's own §8.5 exists to avoid.

**Class:** spec. **Proposed disposition:** one sentence in §8.5 naming the
residue and its three watchers, through the amendment flow. Whether the hole
should instead be *closed* is a separate question the critic round should
put: a row-count or checksum in the dump header would close it — and a new
dump-header field is a **schema-version change**, which in this project means
the entire §8.6 versioned-rebuild subsystem for the new version
(`docs/v0-spec.md:1655`): a compiled-in canonical DDL for it, a loader
whitelist for it, a pure-Go row transform `T_k`, and the migration-gate work
around them — the read-verb escalation out of `query_only`, the EXCLUSIVE
lock, the re-run of the Stage-0 and §8.5 load battery over the rebuilt file,
and the atomic rename. That is one of the largest single obligations the spec
defines; it is the cost of closing the hole, not a caveat trailing a one-line
fix.

**Adjudicated default (precedence between the two halves).** (a) The §8.5
sentence proceeds **unconditionally**, through the amendment flow, whatever
answer (b) receives and whenever it receives it: a stated boundary with an
unstated hole is wrong to leave standing even for a hole that is later
closed, and the sentence costs nothing that closing would waste. (b) —
closing the hole — is a **separate question reserved to the owner**, because
it re-scopes a §8.5 security boundary (and, per the paragraph above, buys a
§8.6 rebuild); its being open does **not** block (a).

## 6. The pre-publication audit run did not close, and its evidence is unconfirmed

**Found.** A pre-publication disclosure audit of the unpushed range was run
on 2026-08-10/11 with the owner's private tooling. Its independent
confirmation stage did not complete, so the run's evidence is **not
machine-confirmed** — and any statement this repository makes about having
been audited before publication must carry that qualifier.

**Evidence.** None inside this tree. The audit's artifacts live outside this
repository by policy, and nothing here can confirm or refute the run's
outcome. This item's factual base is therefore declared **unverifiable from
this repository**; the register states that provenance plainly rather than
pretending to the `file:line` standard the other items meet.

**Why it matters, precisely.** No finding of that audit is machine-confirmed;
its results rest on the reporting units' own word. A publication decision
taken on that basis is taken without the independent check the audit existed
to provide.

**Class:** process, with a security-and-publication dimension: the question
it raises is whether this repository is published on the strength of an
audit whose evidence is not machine-confirmed. **Per critic-protocol rule 6
this item escalates to the owner** — that publication decision is the
owner's alone, and this register routes the question upward rather than
presupposing the owner already knows it is open.

**Proposed disposition:** none inside this repository — the audit tooling is
the owner's and lives outside this tree. What belongs here is the standing
consequence: **any statement this repository makes about having been audited
before publication must name the run's confirmation status**, or it
overstates. The rule's proposed home is `CONTRIBUTING.md`'s publication
paragraph — the "publishing is a deliberate, separate act" sentence at
`CONTRIBUTING.md:47` — and its adoption is the owner's to ratify, alongside
the rule-6 escalation above. If the owner wants the run closed rather than
caveated, that is a fresh run of the owner's own tooling — work that is not
this repository's.

## 7. Four of the epic's stories carry no definition of done

**Found.** Stories **S6, S7, S8 and S9** of epic `hardening` have an empty
`dod` field; **S1–S5 each carry substantial DoD text** and are not part of
this gap. The universal form of the claim — *every* story S1–S9 — was
inherited verbatim from task **#166**'s note and repeated here without a
dump read of its own; this register corrects both the note and the item.
The emptiness is also not confined to `dod`: S6–S9's `consumes` and
`produces` are empty in the same rows, where S1–S5 populate all three.
The phase-4 spec obliges the opposite: stories are created with DoDs derived
from its §2, and "the DoD text of each story is owner-visible in the tracker
before its work starts, per the standing rule that the implementing agent
never edits its own stage's scope."

**Evidence.** The story rows read from the tracked dump
(`.selftracked/dump.sql:544-552`, one row per story): the `dod`, `consumes`
and `produces` columns are empty for **S6, S7, S8 and S9**, and all three
are non-empty for S1–S5. Task **#166**, filed 2026-08-11, carries the
original reproduction, which read only S7, S8 and S9 and generalized from
them to "every story (S1..S9)" — the false universal claim this item
inherited.

**Why it matters.** Three DONE stories — **S6, S7 and S8** — were
implemented and closed against the spec's §2/§3 text rather than against a
tracker-visible DoD, and **S9** (PLANNED) has none yet; the other five DONE
stories closed against DoDs recorded in the tracker. The *gate* held
— every close carries gate and review evidence — but the property the rule
protects (scope fixed and visible before the implementer starts) did not.

**Class:** process, with an owner half. **Proposed disposition:** two
separable halves, and the critic round should keep them separate. (a)
Backfill the record for the four stories that lack it. For the **three
closed stories S6–S8** this is documentation after the fact. **S9's own DoD
must not be written by S9's implementer**: the **orchestrating (coordinating)
agent** writes it, derives it from the phase-4 spec §2 story-table row for
S9, and records it in the tracker **before S9's implementation begins** —
writer, source and timing all fixed here so the bar names an alternate hand
rather than leaving a vacancy. (b) Decide whether the spec sentence should be
amended to describe what this epic actually did — that half is the owner's
and must not be self-resolved.

The item also carries the question neither #166 nor its first draft asked:
**when and why did the recording practice stop after S5** — a deliberate
change made at S6 or silent drift? It is routed with the same disposition as
the halves above rather than filed as its own item, and (b) cannot be
answered honestly without it.

## 8. Whitespace-only values pass the non-empty check on most flags

**Found.** B6-L7B screened `--reason` and `--resolution` for whitespace-only
values, as its task scoped. The wider class was left: `--why`, `--title`,
`--goal`, `--evidence` and `--commits` still accept a value that is non-empty
by `len()` and empty in meaning. The class is defined mechanically, not by
example: **every free-text flag value read through the verbs' flag doors and
checked today by a bare `== ""` rather than by `strings.TrimSpace(…) == ""`**,
enumerated by grepping those flag-reading sites under `internal/verb/`. The
enumeration rule is itself the scope definition, so completeness is checkable
by re-running the same grep rather than by trusting a hand-written list.

**Evidence.** Task **#163**, filed 2026-08-10, carries the enumeration
instruction; the sites themselves are to be enumerated from the code by
whoever implements it, not from that note.

**Class:** code. **Proposed disposition:** one shared trimmed-non-empty
predicate applied at the flag-reading doors, with the site list derived from
the code. The critic round should ask whether any door legitimately wants a
whitespace-only value — the expected answer was no, and an expected answer is
exactly the kind a critic should try to break.

**The expectation breaks once, and the break bounds the class.** The spec
already sanctions a whitespace-only value: `docs/v0-spec.md:1242`, the
`config` verb row, states that an empty or whitespace-only `production_globs`
is a **sanctioned opt-out** — it disables the post-commit untraced-production
warning, that key's single consumer, and the silence is then configuration,
not a defect. That value reaches the binary as a positional VALUE of `config
set`, not through a `flag.Parse` flag, so it lies outside this item, whose
class is hereby bounded to the **flag-reading doors** (`flag.Parse`-based
flags) and does not extend to positional operands. The trimmed predicate must
therefore not be carried over to `production_globs`.

## 9. The git-argv sweep's remainder

**Found.** Task **#164** commissioned a sweep of every git subprocess site
against ADR-0001's widened class 1. S8-B executed it: thirteen sites
classified, five carrying a non-composed element, every one already
defended, three defenses given tests they lacked. The task is still open
because the sweep also **corrected its own commissioning note** — the note
claimed a `--` terminator at a site where there is none and must be none,
because git reads a pathspec after `--` and the argument there is a
revision.

**Evidence.** `docs/research/2026-08-11-git-argv-sweep.md` carries the table
and the correction; the three new controls live in
`internal/verb/git_argv_test.go`.

**A second remainder from the same sweep: its F4.** The paragraphs above
carry only the sweep's **F1** (the corrected commissioning note). Its **F4**
is open too: `pathroot.Bound` does not refuse an option-shaped
(leading-dash) root, **by design**. `internal/pathroot/pathroot.go:74`
refuses four shapes — absolute, escaping, the bare `.`, and
backslash-bearing — and a leading dash is none of them, so a stored root
**can** begin with `-`, which makes site 5's `--` terminator load-bearing
rather than defensive luxury. The alternative — refuse leading-dash roots at
the door — would be a change to spec §5.2 and travels the amendment flow,
not the fix flow. It is therefore carried as its **own open
amendment-flow question**: the owner decides whether to pursue it, and this
register cannot close it. Evidence: F4 of
`docs/research/2026-08-11-git-argv-sweep.md`.

**Class:** residue. **Proposed disposition:** close #164 against the landed
sweep, and decide whether the "`--` defends paths; revisions are defended by
shape or refusal" rule earned by that correction deserves a sentence in
ADR-0001 beside the class-1 text it qualifies. If it does, the route is named
and is not a bare edit: `docs/decisions/README.md:3` holds an accepted ADR
"immutable once accepted (a reversal is a NEW ADR that supersedes, never an
edit)". That sentence targets **reversals**; a clarifying addition to an
accepted ADR has a sanctioned precedent — commit `3235a0d` edited accepted
ADR-0001 in place under the owner-ratified amendment
`stale-since-guard-is-stated`. So any ADR-0001 sentence travels as an
owner-ratified amendment under `openspec/changes/` (the `3235a0d`
precedent); were it a reversal rather than a clarification, it would travel
as a new superseding ADR instead. Never as an edit made outside either
route.

## 10. A commit message misstates a count it can no longer correct

**No action — already recorded.** This item is resolved as it stands: the
correction is recorded verbatim in story **S8**'s worklog `review` field, so
this document's own scope rule — "a finding … accepted with a recorded reason
is not repeated here" — excludes it. It survives in the register only because
it was drafted before that rule was applied to it. Its number and heading are
kept because other items cite item numbers and renumbering would break those
citations. **An implementer should skip this item**; what follows is the
record, not a work order.

**Found.** The S8-A landing commit message says the property suite declares
"23 legal + 14 illegal action kinds". The code declares 24 and 16.

**Evidence.** The S8 close reviewer extracted and deduplicated every `case`
label in `applyLegal` and `applyIllegal` and reported 24 and 16; the
discrepancy exists only in the commit message, which no source comment or
design row repeats.

**Class:** residue. **Disposition: resolved — no action** (as stated in this
item's opening; the line below is the recorded reason, not a pending choice).
Accepted as stated. Correcting it means rewriting a commit, and this project has already learned what a
history rewrite costs — it invalidates signatures and the tracker's own
commit citations. The correction is recorded in story S8's `review` field,
which is where a reader of the tracker meets it.

---

## What this document does not claim

It does not claim to be complete. It was assembled from one run's reviews
and reports by an agent that participated in that run, which is the weakest
possible provenance for a completeness claim — the critic round should treat
"what is missing" as its first question, not its last.

That same participation is a constraint, not only a caveat. This register is
S9's de facto work list, so the agent that drafted and adjudicated it must
not implement the surviving items unmediated — non-negotiable #4 governs
this document itself, not merely the definition-of-done sub-case item 7
describes. The named mediation is the critic round's ledger discipline plus
the owner's ratification of the two reserved classes.

Three specific places to look: the four INFO findings the audit's own units
filed but no ledger row cites; the parked task list, which was **not** re-read against the
epic's current state since S5 — its security-adjacent members are tasks
**#71**, **#72** and **#73** (the unbounded identifier, story-id and slug
length classes, measured at up to ~200 KB of refusal output pushed into the
session-start channel), and the phase-4 spec §7 already routes every parked
pre-hardening task to post-close re-triage, which is where those three go;
this register records the gap rather than implying the check happened; and
the eight closed stories' `review` fields, whose findings were fixed at close: the paired today-truth rows for
the three decision-gated cases — #113, the SS-16 half of #118, and #119 —
were never independently re-walked after their rulings landed, and that
re-walk rides S9's close audit.

Nor does it claim the epic is at its gate. Epic `hardening`'s criteria 2–5
currently stand unmet, with empty evidence cells in the tracker; recording
their evidence via a programmatic recount is S9's own remaining work, not a
lost obligation.
