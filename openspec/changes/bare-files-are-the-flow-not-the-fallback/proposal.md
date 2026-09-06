# Change: bare files are the flow, not the fallback

Target: `docs/v0-execution-plan.md` and that document only. Five edits:
§2.1 (`docs/v0-execution-plan.md:69-112`) is rewritten so that the
never-executed install clause is gone and the bare-files convention is the
stated one; the §7 division-of-labor row at `:348` has its OpenSpec carrier
and "fallback, retained as exit path" verdict rewritten to name the
bare-files convention as the flow itself; the row at `:354` loses the
`tasks.md` exemption it cites and gains a forward pointer; §10's **D-EP1**
(`:415-417`) is tagged in place as superseded, its original text kept
verbatim; and a new **D-EP15** entry is appended to §10 carrying what
replaces the struck clause. Revision bump: **17 → 18**, the status line
(`docs/v0-execution-plan.md:3`) and the history sentence that ends
"→ this revision." (`:30`) both.

**No code changes. No schema change, no schema-version bump, no dump
migrates, no new verb, no new flag, no `--json` document changes, no
`verify` rule touched.** `internal/`, `cmd/`, `test/`, `Makefile`,
`.github/` and `scripts/` are not edited by this amendment. It edits one
markdown file.

Status: **accepted** · owner ruling on task **#4** ("Revisit the OpenSpec
proposal+delta+tasks.md convention once the tool is installed", `OPEN` at
drafting), user-signed 2026-08-13 and recorded verbatim in that task's
`status_note` (`.selftracked/dump.sql:372`) · review tier **FULL** (plan
§5, D-EP7 — mandatory for anything touching this plan) · **not yet
applied**; the application addendum at the end is reserved and is filled
at landing.

The ruling, quoted in full as the ground of everything below (`selftracked
show '#4'`, run at drafting):

> Owner ruling 2026-08-13: option B - supersede D-EP1's install clause and
> ratify the bare-files convention as the permanent amendment flow (one
> proposal.md per change carrying rationale + inline delta + status +
> ratification; no tasks.md - tracking lives in .selftracked). Grounds,
> measured 2026-08-12: the tool (v1.8.0) refuses all 88 existing proposals
> without per-change schema+skip_specs metadata, blocks tasks.md behind a
> design.md the plan never asked for, renames every directory on archive,
> and its delta-merge core is the specs/ split D-EP3 already excludes; the
> flow ran 88 changes with zero recorded friction. One amendment targeting
> the plan's section 2.1 + section 7 row + a new D-EP; D-EP3's revisit
> trigger stays the reopening path.

The four measurements the ruling cites — the v1.8.0 refusal of all 88
proposals without per-change metadata, the `design.md` gate in front of
`tasks.md`, the rename-on-archive, and the delta-merge core being the
`specs/` split D-EP3 excludes — are **the ruling's own measurements of
2026-08-12** and are quoted here, not re-derived: the tool is not
installed on this machine and re-measuring it is not this amendment's
work. What this proposal measures itself is the state of this repository,
in the Evidence anchor below.

Every line citation in this document is a **drafting-time** one, true
against commit `dcf5957`, working tree clean (`git status --porcelain`
empty); the landing will move some of them, and the landed locations
belong in the application addendum at the end.

## Why

### The clause being superseded was never executed, not once

D-EP1 adopts OpenSpec "per §2.1 (npm tooling + generated commands in the
repo)" (`docs/v0-execution-plan.md:415-417`). None of that half exists.
`command -v openspec` produces no output and exits 1. `openspec/` holds
one entry a person put there — `changes` — and nothing else tracked: no
config file, no `specs/` tree, no generated command directory. There is
no `/opsx:*` command anywhere in a tracked file that is not the research
document that described the tool (the only `opsx` hits outside
`docs/research/` are `docs/v0-execution-plan.md:72`, `:82` and `:355`,
all of them prose *about* the tool).

So D-EP1's parenthetical is not a decision that has drifted. It is a
decision that never took effect at all, and thirteen months of amendments
were written under a convention the plan does not describe.

### The repository has practised bare files 97 times out of 97

`openspec/changes/` holds **97** change directories. Tallying the contents
of every one of them yields a single line — `97 proposal.md` — and the
scan for any directory holding a number of entries other than one returns
nothing. There is no `tasks.md` in this repository. There is no
`design.md`. There is no per-change `specs/` delta directory. The only
`tasks.md` strings under version control are prose: two in the research
document describing other tools' layouts, one in this plan's §2.1, one in
the §7 row, one in the historical bootstrap corpus, and one inside the
tracker dump's copy of task #4's own title.

§2.1 currently calls this "the fallback" —

> Accepted because the exit cost is one directory and the flow degrades
> gracefully to bare-files delta proposals (the research's original
> recommendation) with no data loss.

— and there is nothing to fall back *from*. The contingency is the only
state this repository has ever been in. A document that names the actual
practice as a degradation is a document that misdescribes what a
contributor will find on disk.

### The `tasks.md` exemption is an exemption for a file that does not exist

§2.1 spends a bullet (`:87-93`) building a carve-out: per-change
`tasks.md` checkbox tracking is "the stated exemption to the
tracker-collision principle (§7)", each change's `tasks.md` "holds a
single pointer line to the governing stage/story". §7's own row at `:354`
then cites that exemption as the reason its verdict holds:

> | Project progress tracking | **Ledger → selftracked at S10** | Any adopted backlog tool collides with the product; OpenSpec's per-change `tasks.md` is the stated, confined exemption (§2.1) |

Two sections thus support each other on a file that has never been
written. Worse, the carve-out is the weakest part of the argument it
props up: the tracker-collision principle is *stronger* without it. A
change directory that holds only a proposal collides with selftracked in
no way whatsoever, and the exemption's careful boundary ("anything more
migrates") guards a door into an empty room.

### The ratified convention has no written definition anywhere

`openspec/` carries no README and no convention document — the directory
listing is `changes` and a macOS finder artifact, nothing else. The only
normative description of what belongs in a change directory is §2.1, and
§2.1 describes a layout ("proposal + spec delta", plus the `tasks.md`
bullet) that the 97 directories do not use. An agent reading the plan and
then reading the directory finds two different conventions and no
statement of which one binds.

The ruling fixes exactly this: the four things a `proposal.md` carries —
rationale, inline delta, status, ratification — become the written
contract, in the document that already governs the amendment flow.

### D-EP3's revisit trigger is the reopening path, and it is untouched

The one thing that could reopen this question is a decision to split the
spec into an OpenSpec `specs/` tree, which is D-EP3's subject: "the spec
is NOT split into OpenSpec domain `specs/` in v0; revisit after the first
post-v0 feature epic" (`docs/v0-execution-plan.md:423-424`). The ruling
states that D-EP3's trigger "stays the reopening path", and this
amendment does not touch D-EP3. Ratifying bare files does not close the
door; it names which door.

## What changes

Five numbered deltas plus the revision bump. All six are in
`docs/v0-execution-plan.md`.

### 1. §2.1 — rewritten (`docs/v0-execution-plan.md:69-112`)

**Before** — the section as it stands, lines 69–112, quoted in full:

> ### 2.1 OpenSpec — spec change management
>
> Facts verified 2026-07-18 (research doc, Addendum): `Fission-AI/OpenSpec`
> v1.6.0, MIT, actively developed, generated Claude Code skills + `/opsx:*`
> commands; its brownfield guidance explicitly keeps an existing spec doc
> authoritative and unconverted.
>
> Adopted contract for this repo — and, stated plainly, the **adopted
> surface is a fraction of the tool**: the proposal/review/archive workflow,
> the slash-command ergonomics, and the change-artifact trail. The
> `specs/`-tree delta-merge engine is unused in v0 (D-EP3), and two shipped
> features are deliberately NOT used:
>
> - `/opsx:verify` — a single-pass self-review that emits recommendations;
>   it violates this project's critic constraints (fresh-context,
>   findings-only, no fixes proposed by the reviewer) and does not replace
>   the §5 protocol. It MAY run as a cheap pre-critic smoke check; its
>   output is never a gate.
> - Per-change `tasks.md` checkbox tracking — a change-scoped micro-tracker.
>   Project tracking never lives there (v0: the ledger §6; post-S10: the
>   selftracked tracker itself). Each change's `tasks.md` holds a single
>   pointer line to the governing stage/story. This is the stated exemption
>   to the tracker-collision principle (§7): the collision rule bars
>   *project backlog* tools, and OpenSpec's checklist is confined to one
>   amendment's internals — anything more migrates.
>
> The flow: every deviation discovered during implementation becomes an
> OpenSpec change proposal (`openspec/changes/<name>/` — proposal + spec
> delta) **before the deviating code merges**. A verbal owner approval in a
> working session is not an amendment: the proposal is written first, the
> code lands after — "approved in chat" has the same standing the parent
> project's documented lesson assigns a decision living only in chat: none.
> The owner reviews;
> on acceptance the delta is applied to `docs/v0-spec.md` by hand (revision
> bump, history line), and the change is archived as the durable record. Two
> verification duties attach: the critic pass on an amendment diffs the
> applied spec text against the archived proposal (hand-application is
> itself a "declared done" surface — §8); and the §3 inventory re-walk runs
> on the affected sections.
>
> Maintenance-risk honesty: OpenSpec's contribution history is dominated by
> a single author (Addendum). Accepted because the exit cost is one
> directory and the flow degrades gracefully to bare-files delta proposals
> (the research's original recommendation) with no data loss.

**After** — the replacement text in full:

> ### 2.1 The amendment flow — bare files under `openspec/changes/`
>
> What this project adopted from OpenSpec (`Fission-AI/OpenSpec`, MIT;
> facts verified 2026-07-18 — research doc, Addendum) is the **shape**,
> not the program: proposal → owner review → hand-applied delta →
> archive, one directory per change, the change artifact itself the
> durable record. The tool was never installed here, and D-EP15 settles
> that this is the permanent arrangement rather than a lapse: the
> convention below is the flow, not a degraded substitute for one.
>
> **The convention** (D-EP15). One change is one directory,
> `openspec/changes/<name>/`, holding exactly one file, `proposal.md`.
> That file carries four things and no fifth is required:
>
> - **rationale** — why the deviation exists, with the evidence it rests
>   on, cited to file and line;
> - **inline delta** — the exact text of every edit, before and after, for
>   every document the change touches; the delta lives in the proposal, not
>   in a parallel tree;
> - **status** — accepted or not, applied or not, and the review tier
>   (§5, D-EP7) recorded before the work starts;
> - **ratification** — the owner's ruling, quoted, with its date and where
>   it is recorded.
>
> There is no `tasks.md`, no `design.md`, and no per-change `specs/` delta
> tree. **Project tracking never lives in a change directory**: since S10
> it lives in `.selftracked/`, where an amendment's implementation is a
> story and its acceptance checks are `criteria` rows (§9). This makes the
> tracker-collision principle (§7) unconditional — the amendment flow adds
> no tracker of any kind, and there is no exemption to state.
>
> Two boundaries that predate this convention still bind, and neither
> depends on a tool being present. A single-pass self-review that emits
> recommendations is never a gate here — it violates this project's critic
> constraints (fresh-context, findings-only, no fixes proposed by the
> reviewer) and does not replace the §5 protocol; it may run as a cheap
> pre-critic smoke check and nothing more. And the `specs/`-tree
> delta-merge model is not used: the spec stays one authoritative house-
> style document (D-EP3, whose revisit trigger — after the first post-v0
> feature epic — remains the only path that reopens this).
>
> The flow: every deviation discovered during implementation becomes a
> change proposal (`openspec/changes/<name>/proposal.md`) **before the
> deviating code merges**. A verbal owner approval in a working session is
> not an amendment: the proposal is written first, the code lands after —
> "approved in chat" has the same standing the parent project's documented
> lesson assigns a decision living only in chat: none. The owner reviews;
> on acceptance the delta is applied to its target document by hand
> (revision bump, history line), and the change directory is the durable
> record. Two verification duties attach: the critic pass on an amendment
> diffs the applied text against the proposal (hand-application is itself
> a "declared done" surface — §8); and the §3 inventory re-walk runs on
> the affected sections — post-S10, on the tracker records the inventory
> became (§9).
>
> Maintenance-risk honesty, restated for what is actually carried: there
> is no dependency to maintain and no upstream whose bus factor matters,
> because nothing is installed. The cost moved rather than vanished — the
> discipline this convention describes is enforced by review, not by a
> program, which is §8's kind of residual and is named there.

Notes on what the rewrite preserves, sentence by sentence, so the diff can
be checked rather than trusted:

- the proposal-first rule and its "approved in chat" reasoning — **kept
  verbatim**;
- "the owner reviews; on acceptance the delta is applied … by hand
  (revision bump, history line)" — kept, with "to `docs/v0-spec.md`"
  widened to "to its target document", because this very amendment targets
  the plan and several archived ones targeted the test design and the
  entity-state reference;
- the two verification duties (critic diff of applied text against the
  proposal; §3 inventory re-walk) — **kept**, with the re-walk's post-S10
  form pointed at §9, which already states it;
- the self-review boundary — **kept** as a boundary on a class of review,
  with the tool-specific command name dropped, since no such command
  exists in this repository;
- the `specs/` delta-merge exclusion and its D-EP3 anchor — **kept**;
- "project tracking never lives there" — **kept and strengthened**: it
  now applies to the whole change directory rather than to one file in it;
- the tool-version sentence (`v1.6.0`, generated skills, `/opsx:*`) —
  **dropped**, together with the "adopted surface is a fraction of the
  tool" framing and the "slash-command ergonomics", because all three
  describe an installation that does not exist. The provenance of the
  shape is kept in the first paragraph, with the research citation intact;
- the `tasks.md` bullet in its entirety and the "degrades gracefully to
  bare-files" fallback sentence — **dropped**, as the ruling directs;
- the single-author bus-factor sentence — **replaced** by the honest
  statement that there is no dependency, plus the residual it leaves.

### 2. §7 — the amendment-flow row (`docs/v0-execution-plan.md:348`)

**Before:**

> | Amendment propose/review/merge/archive | **OpenSpec** (adopted surface: §2.1) | Bare-files convention — fallback, retained as exit path |

**After:**

> | Amendment propose/review/merge/archive | **Bare-files convention** (§2.1, D-EP15) | The OpenSpec tool was evaluated and never installed; bare files are the flow, not the fallback |

The row keeps its capability. The carrier changes from the tool to the
convention §2.1 now names directly, and the verdict changes from framing
the convention as a degraded stand-in to stating plainly what D-EP15
settles: there is no tool behind it to fall back from.

### 3. §7 — the tracking row (`docs/v0-execution-plan.md:354`)

**Before:**

> | Project progress tracking | **Ledger → selftracked at S10** | Any adopted backlog tool collides with the product; OpenSpec's per-change `tasks.md` is the stated, confined exemption (§2.1) |

**After:**

> | Project progress tracking | **Ledger → selftracked at S10** | Any adopted backlog tool collides with the product, and the amendment flow is not one: a change directory holds a proposal and nothing else, so there is no exemption to state (§2.1, D-EP15) |

The row keeps its capability, its carrier and its verdict. Only the
justification changes, and it changes from an exemption to the absence of
a need for one.

### 4. §10 — D-EP1 tagged in place (`docs/v0-execution-plan.md:415-417`)

**Before:**

> - **D-EP1 [DECIDED]**: adopt OpenSpec per §2.1 (npm tooling + generated
>   commands in the repo), with the §2.1 usage boundaries and the stated
>   bus-factor/fallback.

**After:**

> - **D-EP1 [SUPERSEDED by D-EP15 — install clause]**: adopt OpenSpec per §2.1 (npm tooling + generated
>   commands in the repo), with the §2.1 usage boundaries and the stated
>   bus-factor/fallback.

The decision's text is kept **byte-identical** below the tag; only the
status marker changes. History is not rewritten — a reader must be able to
see what was decided in 2026-07-18 and what happened to it, which is the
same rule `docs/decisions/README.md:4` states for ADRs ("a reversal is a
NEW ADR that supersedes, never an edit") and `docs/decisions/_template.md:3`
encodes as a status value ("superseded by ADR-NNNN").

There is no existing `[SUPERSEDED]` tag in this plan to copy — a scan of
the whole document for the word finds one hit, at `:433`, and it is prose
inside D-EP4, not a status marker. The bracket form above is therefore new
and is deliberately shaped like the existing markers (`[DECIDED]`,
`[DECIDED, ratified]`, `[RATIFIED by the owner, 2026-07-19]`), with the
scope of the supersession named inside the brackets so that a reader sees
immediately that only the install clause fell.

### 5. §10 — the new D-EP15 entry (appended after `docs/v0-execution-plan.md:494`)

D-EP14 is the highest existing number; a scan of every `D-EP<n>` token in
the plan yields D-EP1 through D-EP14 with no gaps and no reuse, so the
next free number is **15**. The entry is appended at the end of §10,
where D-EP13 currently sits as the last bullet, following the list's
existing habit of chronological append rather than numeric sort (D-EP14
already precedes D-EP13 there).

**After — new text:**

> - **D-EP15 [DECIDED, ratified]** (amendment
>   `bare-files-are-the-flow-not-the-fallback`, 2026-08-13): D-EP1's
>   install clause — "npm tooling + generated commands in the repo" — is
>   **superseded and struck**. It was never executed: no `openspec` binary,
>   no configuration, no generated commands, at any point in the project's
>   history. What D-EP1 adopted besides that clause **stands**: the
>   proposal → review → apply → archive workflow, and the §2.1 usage
>   boundaries. What replaces the struck clause is the convention the
>   repository has practised from its first change directory to its
>   ninety-seventh — one `proposal.md` per change carrying rationale,
>   inline delta, status and ratification; no `tasks.md`, and therefore no
>   per-change tracker and no exemption to §7's collision rule; tracking
>   lives in `.selftracked/`. Ratified on measurements of 2026-08-12: the
>   tool at v1.8.0 refuses every existing proposal without per-change
>   schema and skip-specs metadata, puts `tasks.md` behind a `design.md`
>   this plan never asked for, renames every directory on archive, and is
>   built around the `specs/` delta-merge D-EP3 already excludes — while
>   the bare-files flow had run 88 changes with zero recorded friction.
>   **D-EP3's revisit trigger remains the only path that reopens this**:
>   if the spec is ever split into a `specs/` tree after the first post-v0
>   feature epic, the tooling question returns with it.

### 6. The revision bump and history entry

The plan records its revision in two places, both of which move.

**Before**, the status line (`docs/v0-execution-plan.md:3`):

> Status: **FROZEN at the S10 close (2026-07-24), revision 17** — the

**After:**

> Status: **FROZEN at the S10 close (2026-07-24), revision 18** — the

**Before**, the tail of the revision-history sentence
(`docs/v0-execution-plan.md:27-30`):

> ... → rev 16 → the S9
> open filed `import-guide-reviews-ride-to-s12` (INV-449, INV-450 — two
> migration-guide `review:` rows whose verification reads a document authored at
> S12 — move S9 → S12; no plan DoD prose changes) → this revision.

**After:**

> ... → rev 16 → the S9
> open filed `import-guide-reviews-ride-to-s12` (INV-449, INV-450 — two
> migration-guide `review:` rows whose verification reads a document authored at
> S12 — move S9 → S12; no plan DoD prose changes) → rev 17 → amendment
> `bare-files-are-the-flow-not-the-fallback` (D-EP15: D-EP1's install
> clause superseded and struck; §2.1 rewritten so the bare-files
> convention — one `proposal.md` per change, no `tasks.md` — is the stated
> permanent amendment flow; the §7 amendment-flow row's carrier and the §7
> tracking row's exemption both rewritten) → this revision.

This follows the shape every prior entry uses: `→ rev <n> → amendment
`<change-name>` (<what it decided, in a parenthetical>) → this revision.`
— the same form as `→ rev 12 → amendment `pre-authorized-amendment-cadence`
(D-EP14) → rev 13` at `:19` and the two longer parentheticals at `:22-30`.

## Test obligations

**None in `test/`, and that is a claim this section owes an argument for.**
The change edits one markdown document's prose. It adds no verb, no flag,
no refusal, no `verify` rule, no schema object and no generated artifact,
so there is no behaviour a testscript could assert and no golden file that
moves — `docs/v0-test-design.md` gains no case and §13's counts do not
change.

What the change does owe is gate coverage, and it already has it: the plan
is a tracked `*.md` file, the doc-links gate's file list is
`files=$(git ls-files '*.md')` (`scripts/check-doc-links.sh:37`; the
comment naming the same intent sits at `:3-4`), and
`check-doc-links` is a prerequisite of `gates` (`Makefile:155`). So the
edited document is read by a gate that fails on a broken relative link,
which is the only mechanical failure mode a prose rewrite of this document
has. That gate run is obligation 1 in the Verification section, and the
six greps below it are the assertions specific to this change — they are
run as part of the story's close, recorded in the worklog's `gate` field,
and re-run by the fresh-context reviewer.

The convention this amendment ratifies is **not** made machine-checkable
here: no gate asserts that a change directory holds exactly one file. That
is deliberate and is priced in Consequences accepted, not hidden in this
section.

## What this change does NOT do

- **It does not touch `docs/v0-spec.md`.** The spec contains no normative
  description of the amendment flow: every one of its five matches for
  `openspec|proposal` is either its own drafting history — "written
  proposal-first" (`:90`, `:107`), "the nineteen pending phase-2 amendment
  proposals" (`:156`) — a critic-lens name (`:244`), or the `link` verb's
  contract row (`:1484`). There is nothing there for this amendment to
  correct, and the spec's revision does not move.
- **It does not touch `docs/v0-test-design.md`.** The change adds no
  behaviour, no verb, no flag and no gate, so there is no test case to
  add, retire or renumber; §13's counts are unaffected.
- **It does not touch `docs/v0-entity-state-reference.md`.** That document
  describes entity states and the observations that read them; a
  governance convention for markdown files under `openspec/` produces no
  entity, no state and no observation.
- **It does not touch `.claude/CLAUDE.md`.** Its non-negotiable #1 names
  the path `openspec/changes/<name>/` and requires a proposal there before
  the deviating code merges. It says nothing about the directory's
  internal shape, so it is already true under this convention and stays
  correct unedited.
- **It does not edit §9.** Its steady-state sentence already describes
  exactly what is being ratified — "proposal → owner review → hand-applied
  delta (critic-diffed) → archive. Work tracking lives in selftracked"
  (`docs/v0-execution-plan.md:392-393`) — and already states that "OpenSpec
  change directories archive as usual and never hold work tracking"
  (`:399-400`). It never mentions `tasks.md`. Editing it would be
  restating §2.1 in a second place, which is how two sections come to
  disagree; the forward pointer it already carries to §2.1 is enough.
- **It does not edit §7's `/opsx:verify` row** (`docs/v0-execution-plan.md:355`).
  That row names a command that cannot be run here, which is a real
  inaccuracy — but it is the *stage-gate review* row, not the tracking
  row, the ruling names one §7 row, and §7 belongs to the plan's frozen
  half. It is listed as a fork below rather than fixed silently.
- **It does not delete or rename any change directory**, does not
  retro-fit any of the 97 existing proposals, and does not add a
  `openspec/README.md`. The convention's home is §2.1, where the flow was
  already governed.
- **It does not reopen D-EP3**, does not install anything, and does not
  add a dependency, a script or a gate.
- **It does not close the tracker's task #4.** Moving #4 to its terminal
  status with a `status_note` naming this amendment and the applying
  commit is the applier's step, recorded in the addendum.

## Consequences accepted

- **A convention that was enforced by nothing is now written down, and
  still enforced by nothing.** No gate checks that a change directory
  holds exactly one file, and this amendment does not add one. The
  strongest thing said here is that 97 out of 97 directories already
  comply, which is a measurement of the past. Making it a gate would be a
  different change with a real script and a red fixture behind it, and
  §8's "review-checked" list is where this residual belongs — it is the
  same class as (b), hand-application of an amendment.
- **The plan is edited after it froze.** The plan declares itself FROZEN
  at the S10 close, with "only §2's lifecycle contract remains live"
  (`docs/v0-execution-plan.md:3-7`). §2.1 is squarely inside that live
  half. §7's rows and §10's decision list are not — they are the *record*
  of the §2 contract rather than the contract itself, and they are edited
  here only to keep that record from pointing at a clause that no longer
  exists. This is stated rather than assumed, and it is fork 1 below.
- **D-EP1 stays readable and stays wrong in its parenthetical.** Keeping
  the superseded text verbatim means a reader who stops at D-EP1 reads a
  clause that no longer binds. The tag is the mitigation; a reader who
  reads the whole bullet, tag included, is not misled, and the alternative
  — editing the decision's text — destroys the record of what was decided.
- **The `/opsx:verify` mention at `:355` survives this amendment.** After
  this lands, §2.1 no longer names that command and §7 still does. That is
  an inconsistency introduced by the scope line the ruling drew, kept
  visible here rather than closed by the drafter's own judgment.
- **The two rewrites drop text that was true when written.** The tool
  version, the "fraction of the tool" framing and the bus-factor sentence
  were accurate 2026-07-18 observations. They survive in git history and
  in `docs/research/2026-07-18-spec-to-execution-planning.md`, which is
  where the evidence base belongs; the plan is not their archive.

## Choices this ruling does not pin

Recorded so the applier does not have to re-litigate them, and so a
reviewer can see they were choices.

1. **The supersession tag's exact wording.** `[SUPERSEDED by D-EP15 —
   install clause]` is chosen for shape-consistency with the existing
   markers and to name the scope inline. Alternatives considered:
   `[SUPERSEDED IN PART by D-EP15]`, or a trailing sentence instead of a
   tag. Recommendation: as drafted.
2. **Where the new D-EP entry sits.** Appended at the end of §10, after
   D-EP13. §10 is already non-monotonic (D-EP14 precedes D-EP13), so
   chronological append is the list's actual habit. Recommendation: as
   drafted.
3. **The section heading.** §2.1 is retitled from "OpenSpec — spec change
   management" to "The amendment flow — bare files under
   `openspec/changes/`", because the section no longer describes a tool.
   The heading is not referenced by number-plus-title anywhere else — the
   cross-references in the plan are all bare "§2.1" — so the retitle
   breaks no link. Recommendation: as drafted; retaining the old heading
   is a defensible alternative if the owner prefers the tool's name to
   stay in the table of contents.
4. **How much of §2.1's tool provenance to keep.** As drafted, one
   sentence naming the project, its licence and the research citation.
   Dropping it entirely, or keeping the full 2026-07-18 fact paragraph,
   are both available. Recommendation: as drafted — provenance without
   the install claim.
5. **Whether the layer table at `docs/v0-execution-plan.md:64` should
   change.** It lists "Spec *change management* … — OpenSpec" under
   "Adopted, ready-made". Under D-EP15 the adopted thing is a convention,
   not a ready-made tool. This proposal leaves the row alone (it is in
   §1, outside both the ruling's scope and the live §2), and flags it as
   fork 2.

## Evidence anchor

Measured 2026-08-29 against commit `dcf5957`, working tree clean
(`git status --porcelain` empty). Every command below is read-only. No
`selftracked` write verb ran; task #4 was read with `selftracked show`,
which writes no tracker row and no tracked file, and the same ruling text
was cross-read from the tracked dump as plain text.

The tool is not installed, and there is nothing of it in the repository:

    $ command -v openspec                                   → no output, exit 1
    $ git ls-files openspec/ | sed 's|/.*||' | sort -u
    openspec
    $ git ls-files 'openspec/*' | grep -v '^openspec/changes/'
    (no output — nothing tracked under openspec/ outside changes/:
     no config file, no specs/ tree, no generated command directory)

Every change directory, and what each holds:

    $ ls -d openspec/changes/*/ | wc -l                      → 97
    $ for d in openspec/changes/*/; do ls "$d"; done | sort | uniq -c
      97 proposal.md
    $ for d in openspec/changes/*/; do n=$(ls -A "$d" | wc -l); \
        [ "$n" -ne 1 ] && echo "$d -> $n"; done
    (no output — no directory holds anything but its one proposal)

The same fact from git's side, so it is a statement about the repository
and not about one working tree:

    $ git ls-files 'openspec/changes/*/proposal.md' | wc -l   → 97
    $ git ls-files 'openspec/changes/*' | grep -v '/proposal\.md$'
    (no output, exit 1 — every tracked file under changes/ is a proposal.md)

Ninety-seven directories, ninety-seven files, one filename. The ruling's
count of 88 was its own 2026-08-12 measurement; nine more changes have
landed since, all in the same shape.

Every tracked mention of `tasks.md`, in full:

    $ git grep -n "tasks\.md" -- .
    .selftracked/dump.sql:372                    (task #4's own title and ruling)
    docs/research/2026-07-18-spec-to-execution-planning.md:129   (Spec Kit's layout)
    docs/research/2026-07-18-spec-to-execution-planning.md:130   (Kiro's layout)
    docs/research/2026-07-18-spec-to-execution-planning.md:131   (OpenSpec's layout)
    docs/research/2026-07-18-spec-to-execution-planning.md:455   (same, prose)
    docs/research/2026-07-18-spec-to-execution-planning.md:463   (same, prose)
    docs/v0-bootstrap-corpus.json:43             (the historical task record)
    docs/v0-execution-plan.md:87                 (§2.1 — edited by this change)
    docs/v0-execution-plan.md:89                 (§2.1 — edited by this change)
    docs/v0-execution-plan.md:354                (§7 row — edited by this change)

Only three of the ten are normative, and all three are in the plan. The
research document and the bootstrap corpus are historical records and are
not edited.

Every tracked mention of `npm` outside the research documents:

    $ git grep -n "npm" -- docs/ .claude/ README.md CONTRIBUTING.md AGENTS.md PROMPT.md
    docs/research/2026-07-18-design-forks-evidence.md:43         (a naming-collision note)
    docs/research/2026-07-18-design-forks-evidence.md:47         (same)
    docs/v0-execution-plan.md:415                (D-EP1 — tagged by this change)

Every `opsx` mention outside the research document:

    $ git grep -n "opsx" -- .
    docs/v0-execution-plan.md:72   (§2.1 — dropped by this change)
    docs/v0-execution-plan.md:82   (§2.1 — reworded by this change)
    docs/v0-execution-plan.md:355  (§7's review row — NOT touched; fork 3)
    docs/research/2026-07-18-spec-to-execution-planning.md:131, :433, :454, :456, :461

Files that mention OpenSpec at all:

    $ git grep -ln "OpenSpec" -- .
    .selftracked/dump.sql
    docs/research/2026-07-18-spec-to-execution-planning.md
    docs/v0-bootstrap-corpus.json
    docs/v0-execution-plan.md
    openspec/changes/plan-accounting-scope/proposal.md
    openspec/changes/pre-authorized-amendment-cadence/proposal.md

The last two are archived proposals — durable records of what was decided
then, never rewritten by a later amendment.

The D-EP numbering, and the absence of a supersession precedent:

    $ grep -o "D-EP[0-9]\+" docs/v0-execution-plan.md | sed 's/D-EP//' | sort -n | tail -1
    14
    $ grep -n "SUPERSEDED\|superseded" docs/v0-execution-plan.md
    433:  months and may be superseded by amendments before they are;
    (prose inside D-EP4 — not a status marker)
    $ grep -n "supersede" docs/decisions/README.md docs/decisions/_template.md
    docs/decisions/README.md:4:  once accepted (a reversal is a NEW ADR that supersedes, never an edit).
    docs/decisions/_template.md:3:- **Status:** proposed | accepted | superseded by ADR-NNNN

`docs/decisions/` holds one accepted ADR
(`0001-hostile-clone-filesystem-containment-is-out-of-scope.md`), a README
and a template; none of the three mentions D-EP1 or the amendment flow's
layout, which is why the new decision goes to §10 and not there.

The plan has not been edited since it froze, so this is its first
post-freeze amendment:

    $ git log --format='%h %cI %s' -- docs/v0-execution-plan.md | head -1
    334b1e7 2026-07-23T22:31:31Z Close S10; the tracker tracks its own project now

The plan is inside the doc-links gate's file set, so the gate will read
the edited document: the gate's list is `git ls-files '*.md'`
(`scripts/check-doc-links.sh:3-4` and its `cd`/`git rev-parse` guard at
`:23-31`), and `check-doc-links` is a prerequisite of the `gates` target
(`Makefile:130-131`, `Makefile:154-155`).

    $ wc -l docs/v0-execution-plan.md                        → 494

Files read this pass, in full or at the cited ranges:
`docs/v0-execution-plan.md` (whole file, 494 lines);
`openspec/changes/ci-runs-the-gate-not-a-copy-of-it/proposal.md`
(`:1-100`, `:493-560`, `:629-780` — the house format);
`scripts/check-doc-links.sh` (`:1-31`); `Makefile` (the `.PHONY`/target
lines and `gates` at `:154-155`); `docs/decisions/README.md` (`:4`);
`docs/decisions/_template.md` (`:3`); `.selftracked/dump.sql` (`:372`).

## Verification

The commands whose exit 0 closes the story, in order:

1. `make gates` — exit 0. This is the binding one: the doc-links gate is
   now part of the battery (`Makefile:155`) and its file list is the
   tracked `*.md` set, so it reads the edited plan. A relative link broken
   by the rewrite fails here.
2. `./scripts/check-doc-links.sh` — exit 0, `check-doc-links: all
   relative links resolve`, named separately because it is the one gate
   whose subject this amendment actually changes.
3. `git diff --check` — exit 0 (no trailing whitespace, no conflict
   markers) on the applying commit's diff.
4. The `tasks.md` clause is gone from §2.1, and `npm` and the
   generated-commands wording are gone from the section:

       $ sed -n '/^### 2\.1/,/^### 2\.2/p' docs/v0-execution-plan.md \
           | grep -nE "tasks\.md|npm|generated commands|generated Claude Code|opsx|degrades gracefully"
       (no output, exit 1)

5. The §7 amendment-flow row at `:348` names the bare-files convention as
   carrier and drops the "fallback, retained as exit path" framing:

       $ sed -n '348p' docs/v0-execution-plan.md | grep -c "fallback, retained as exit path"
       0
       $ sed -n '348p' docs/v0-execution-plan.md | grep -c "Bare-files convention"
       1

6. The only surviving normative `tasks.md` reference is gone from §7's
   tracking row too, leaving the historical records untouched:

       $ git grep -n "tasks\.md" -- docs/v0-execution-plan.md
       (no output, exit 1)
       $ git grep -c "tasks\.md" -- docs/research/ docs/v0-bootstrap-corpus.json
       (unchanged from the counts in the Evidence anchor)

7. D-EP1 carries the tag, and its original text is byte-identical:

       $ grep -n "D-EP1 \[SUPERSEDED by D-EP15 — install clause\]" docs/v0-execution-plan.md
       (exactly one hit)
       $ git diff docs/v0-execution-plan.md | grep -A2 "D-EP1 \[SUPERSEDED"
       (shows the tag line changed and the two continuation lines unchanged)

8. D-EP15 exists exactly once as a definition and the numbering has no
   gap:

       $ grep -c "D-EP15 \[DECIDED, ratified\]" docs/v0-execution-plan.md   → 1
       $ grep -o "D-EP[0-9]\+" docs/v0-execution-plan.md | sed 's/D-EP//' \
           | sort -n -u | tr '\n' ' '                                       → 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15

9. The revision moved in both places:

       $ grep -n "revision 18" docs/v0-execution-plan.md                     (the status line)
       $ grep -n "bare-files-are-the-flow-not-the-fallback" docs/v0-execution-plan.md
       (the history entry, plus the D-EP15 bullet — two hits)

10. Nothing else moved: the applying commit's file list is exactly
   `docs/v0-execution-plan.md` plus this proposal, and `.selftracked/`'s
   dump/STATE pair from the tracker writes that close the story
   (`git show --stat <applying commit>`).

Tracker evidence a fresh-context reviewer will look for: task **#4**
moved to its terminal status with a `status_note` naming this amendment
and the applying commit; a worklog row whose `gate` field carries the
exit-0 results of 1–3 above and whose `review` field records the
fresh-context re-run; and `docs/v0-execution-plan.md:3` reading
`revision 18` with the matching history entry.

## Application addendum (2026-08-29)

Recorded at application time, when the proposal's wording met the live
documents. Proposal commit `6155a3c`; applying commit `8491aaa`, whose
file list is `docs/v0-execution-plan.md` — one file, 91 insertions, 49
deletions (`git show --stat 8491aaa`). Every choice this proposal left
unpinned landed as recommended; the line citations below are the
**landed** ones, re-derived from the committed file rather than trusted
from drafting.

1. **Revision 17 → 18**, the status line (`docs/v0-execution-plan.md:3`)
   and the history entry (`:30-35`) both, landed byte-identical to the
   drafted text.
2. **§2.1 landed as drafted**, retitled "The amendment flow — bare files
   under `openspec/changes/`" (`docs/v0-execution-plan.md:74`) — unpinned
   choice 3, taken as recommended. The one-sentence tool-provenance
   mention (`Fission-AI/OpenSpec`, MIT, 2026-07-18) is in the opening
   paragraph (`:76-82`) — unpinned choice 4, also taken as recommended.
   The convention paragraph naming D-EP15 is at `:84-103`; the two
   boundaries that predate the convention (self-review-as-smoke-only, the
   `specs/` delta-merge exclusion) are at `:105-113`; the flow paragraph
   (proposal-first, hand-applied delta, the two verification duties) is
   at `:115-127`; the maintenance-risk paragraph is at `:129-133`.
3. **§7's amendment-flow row landed at `docs/v0-execution-plan.md:371`**,
   naming the Bare-files convention as carrier and dropping the
   "fallback, retained as exit path" framing — `sed -n '371p'` shows 0
   hits for that phrase and 1 for "Bare-files convention".
4. **§7's tracking row landed at `docs/v0-execution-plan.md:375`**, its
   justification rewritten from an exemption to the absence of a need for
   one, byte-identical to the drafted "After" text.
5. **D-EP1 landed tagged in place at `docs/v0-execution-plan.md:436`**,
   `[SUPERSEDED by D-EP15 — install clause]` — byte-identical to the
   drafted tag (unpinned choice 1, taken as recommended); its two
   continuation lines are unmoved.
6. **D-EP15 landed appended at `docs/v0-execution-plan.md:516-536`**,
   after D-EP13 (`:508-515`) and D-EP14 (`:502-507`) — unpinned choice 2,
   taken as recommended: §10 keeps its non-monotonic append habit (D-EP14
   still precedes D-EP13).
7. **The layer table row at `docs/v0-execution-plan.md:69`** ("Spec
   *change management* … — OpenSpec") **landed untouched**, per unpinned
   choice 5 — the proposal's own fork 2, left unresolved by this landing.
8. **§7's `/opsx:verify` row survives at `docs/v0-execution-plan.md:376`**,
   unedited — the inconsistency the proposal named as an accepted
   consequence (fork 3): §2.1 no longer names the command, §7 still does.
9. **No schema change, no schema-version bump, no dump migrates, no new
   verb, no new flag, no `--json` document change.** The applying
   commit's file list is exactly `docs/v0-execution-plan.md`
   (`git show --stat 8491aaa`: one file, 91 insertions, 49 deletions),
   matching the proposal's own scoping; `internal/`, `cmd/`, `test/`,
   `Makefile`, `.github/` and `scripts/` are untouched.

**Verification status.** Checks 3, 5 and 7-10 of "Verification" above
(the §7 row wording, the D-EP1 tag, the D-EP15 count and numbering, the
revision markers, and the file-list check) were re-derived against the
committed file for this addendum and pass as literally specified. Checks
4 and 6 are false positives of their own drafting: both grep for the
literal absence of the string `tasks.md` in and around §2.1, but the
landed text itself now states "There is no `tasks.md`" as the
*substance* of what changed — check 4's own scope
(`### 2.1` to `### 2.2`) catches this once, at `docs/v0-execution-plan.md:98`;
check 6's whole-file sweep catches it four times, at `:33` (the revision
history entry), `:98` (§2.1 itself), and `:526`/`:530` (inside D-EP15,
quoting the ruling's own measurements of the tool's `tasks.md`/`design.md`
gate). Re-run literally, both commands now find a match where the
proposal predicted none; what they actually tested for — no per-change
tracker, no npm/generated-commands claim, no `opsx` command name
surviving as a live instruction — holds, and is what a check reading for
the surviving *normative* use (as opposed to the negating one) would
show. Checks 1-2 (`make gates`, `./scripts/check-doc-links.sh`) and check
9 (`git diff --check` on the applying commit) are recorded as exit 0 in
the applying commit `8491aaa`'s own message and in task #4's
`status_note` ("Independently verified 2026-08-29; make gates exit 0",
`.selftracked/dump.sql:400`); this addendum did not re-run them. Task
**#4** moved to DONE via the bookkeeping commit `caeab0b`, its
`status_note` and event row (`.selftracked/dump.sql:400`, `:1927`) naming
both shas and the critic round's finding ids — `A-1, B-2 MAJOR + A-2
MINOR fixed, leak lens clean`, matching proposal commit `6155a3c`'s own
message.
