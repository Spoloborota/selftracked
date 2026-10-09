# Change: citations and proposal sizes are gated

Target: `docs/v0-spec.md` §16 (a new step after the settings-fence
step), one citation inside the revision history, and the revision
history itself. Story S9, epic `process-review`; task #309. Line numbers
are of revision 3.154 (`3d079e5`).

## Rationale

1. **Why an amendment.** Each gate step §16 has gained since its first
   draft names the amendment that added it (`docs/v0-spec.md:5057-5058`, `:5145`,
   `:5173-5174`, `:5218`, `:5269`); a new prerequisite of `gates`
   (`Makefile:180`) is a deviation until written there. The finding that
   the citation scope needs no amendment
   (`docs/research/2026-09-24-343-citation-gate-scope.md:234-241`) is
   about `openspec/README.md` and `.claude/CLAUDE.md`, not about §16.
2. **The size half.** The ceiling is "checked by a command" before the
   applying commit (`openspec/README.md:19-23`), and nothing runs that
   command (`docs/research/2026-09-24-309-size-gate-cases.md:50-55`).
   Checking only proposals not yet applied needs no README change and
   dissolves the pre-cap and corrected-in-place cases
   (`docs/research/2026-09-24-309-size-gate-cases.md:258-305`, `:352-363`).
   The class is the one the proposal declares, a declaration
   `.claude/CLAUDE.md:32-33` already requires.
3. **The citation half.** The owner's rulings fix one gate and Go
   comments; the scope is option (i) — living prose and every Go comment
   checked, dated research documents and applied proposals exempt as
   snapshots (`docs/research/2026-09-24-343-citation-gate-scope.md:243-258`;
   `docs/research/2026-09-24-309-size-gate-cases.md:565-581`).
4. **One reading of "applied" serves both halves**: a filled application
   addendum, then the proposal's name in the revision history, then its
   status text, inferred by the gate with no marker and no backfill
   (`docs/research/2026-09-24-309-size-gate-cases.md:135-143`, `:382-402`,
   `:432-438`). A proposal applied in part counts as applied: the owner
   kept `the-tracker-arrives-as-a-plugin` whole above the cap while it is
   applied in stages
   (`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md:29`, `:36`),
   and a gate checking it would stay red on a ruled state.
5. **Resolution.** A citation resolves against the tracked set, as the
   doc-links step reads it (`docs/v0-spec.md:5150-5157`): a citation of
   an untracked path is dead for a clone, and one of a gitignored path is
   a leak class (`.claude/critic-lenses.md:67`). A basename-only form does
   not resolve; the 343 repair list counts it as a defect
   (`docs/research/2026-09-24-343-citation-gate-scope.md:221-233`). Only
   existence and range are checked: whether the line still says what the
   text claims is the citation-accuracy lens of a review
   (`.claude/critic-lenses.md:38-43`). "At HEAD" is read as every step
   reads it, on the work tree `make gates` runs in
   (`docs/research/2026-09-24-343-citation-gate-scope.md:136-142`).
6. **Scope is the enumerated living set of option (i).** `docs/v0-*.md`,
   `docs/decisions/*.md`, the repository-root `README.md`, `PROMPT.md`,
   `STATE.md`, `AGENTS.md` and `CONTRIBUTING.md`, `.claude/**`,
   `openspec/README.md`, `docs/migration-guide.md`, every unapplied
   `openspec/changes/*/proposal.md`, and every `*.go` file's `//`
   comments are checked; `docs/research/` and applied proposals are
   exempt as snapshots
   (`docs/research/2026-09-24-309-size-gate-cases.md:500-503`;
   `docs/research/2026-09-24-343-citation-gate-scope.md:243-248`).
7. **No conflict with the prose non-goal.** §1.1 and §17 keep a prose
   doc-lint out of the tool (`docs/v0-spec.md:1909-1911`, `:5358-5359`),
   and `PROMPT.md:360-364` speaks of the shipped authoring rules; the
   doc-links step already gates this repository's own prose without
   touching either (`docs/v0-spec.md:5169-5172`). The new step says the
   same.
8. **Measured cost at `3d079e5`** (an approximation of the rule below,
   not the gate): outside proposals, 79 citations in scope (68 in
   Markdown, 11 in Go comments), 4 unresolved, all basename-only —
   `docs/v0-entity-state-reference.md:1435`, `:4307`, `:4318` and
   `docs/v0-spec.md:1167` (Edit 2). The unapplied proposals are
   `the-contract-says-when-a-link-is-made` (clean) and
   `the-hook-prints-the-contract-sections`, whose three citations name the
   test file under its pre-rename directory
   (`openspec/changes/the-hook-prints-the-contract-sections/proposal.md:44`,
   `:62`, `:188`; the file is now `cmd/strk/catalog_doc_test.go`) and
   whose 16415 bytes exceed its ceiling, the trim #279 already owes. The
   343 document's 15 counts leading-dot paths its own regex truncated
   (`docs/research/2026-09-24-343-citation-gate-scope.md:102-104`).

### Open point — a proposal no reading classifies

The status phrasings are free text, so some proposal may match none of
the three readings. The drafted text takes option A.

- **A: it is checked, never exempted** (as drafted). An unknown phrasing
  can only make the gate stricter, closing the direction the research
  names as dangerous — a silent false "applied"
  (`docs/research/2026-09-24-309-size-gate-cases.md:397-401`) — and adds
  no obligation on authors, as the research's chosen marker option has
  none (`:384-393`). Cost: an applied proposal caught this way fails on
  size or citations, not on classification, and the fix is the script's
  phrase list.
- **B: it is a named failure.** The message says what is wrong, and the
  standing principle to refuse an ambiguous corpus rather than guess
  (`.claude/CLAUDE.md:62-63`) points this way. Cost: every author must use
  a phrasing the gate knows — a status vocabulary, the marker option the
  research says needs its own `openspec/README.md` amendment
  (`docs/research/2026-09-24-309-size-gate-cases.md:403-420`). Under B,
  Edit 1's sentence "a proposal none of them classifies is checked, never
  exempted, so an unrecognized phrasing can make the step stricter but
  never silence it" becomes "a proposal none of them classifies is a
  named failure".

Recommendation: A — it is fail-closed as well, and B brings in the
vocabulary rule by another route.

## Inline delta

### Edit 1 — §16, the new step (`docs/v0-spec.md:5319-5321`)

Before (rebased 2026-10-09 at HEAD: the schema-fence step now ends the
list):

```
  loads are history. Like the steps above it this judges *this
  repository's* discipline rather than the tool's behaviour.
- Implementation-phase re-verification of research-pass findings before
```

After:

```
  loads are history. Like the steps above it this judges *this
  repository's* discipline rather than the tool's behaviour.
- **Citation-and-size step** (amendment
  `citations-and-proposal-sizes-are-gated`; task **#309**): `make gates`
  fails when a `path:line` citation in a living tracked document or in a
  Go comment does not resolve, or when a proposal not yet applied exceeds
  the ceiling of the class it declares (`openspec/README.md`). It runs
  inside `gates`, this section's standing rule applying here as it does
  above. Three properties are normative. (1) The **scope is the
  enumerated living set, not every tracked file.** The files checked are:
  `docs/v0-*.md`, `docs/decisions/*.md`, the repository-root `README.md`,
  `PROMPT.md`, `STATE.md`, `AGENTS.md` and `CONTRIBUTING.md`,
  `.claude/**`, `openspec/README.md`, `docs/migration-guide.md`, every
  unapplied `openspec/changes/*/proposal.md`, and the `//` comments of
  every tracked `*.go` file. `docs/research/` and every applied proposal
  under `openspec/changes/` are the exempt snapshot classes, named
  because they fall outside this enumerated set by construction, not
  because the scope is otherwise universal: no per-citation allowlist
  exists inside the enumerated classes, so a citation there is checked
  once its file is, and a proposal that becomes applied leaves the check
  with no gate edit. A
  proposal is applied on positive evidence alone, read in this order: an
  `## Application addendum` section holding more than a reserved
  placeholder; its directory name, in backticks, in this document's
  revision history; or its status declaring it applied, in whole or in
  part — a proposal applied in part being past its applying commit, when
  the ceiling binds. The phrasings each reading accepts are stated in the
  script's header; a proposal none of them classifies is checked, never
  exempted, so an unrecognized phrasing can make the step stricter but
  never silence it. A citation is a repository-relative path followed by
  `:N`, `:N-M` or a comma-separated list of these; it resolves when the
  path is a tracked file present in the work tree and every cited line
  lies between 1 and that file's line count, no range ending before it
  starts. A basename alone is not a path. The size half compares the
  proposal's byte count with the ceiling of the class it declares.
  (2) The step **fails closed and states its ceiling.** A root that is
  not a git work tree, a revision-history heading this document does not
  carry exactly once, and an unapplied proposal declaring no class, or
  both, are each a named failure, never a skip. What it does not check is
  named in the script's header and on every run: whether a resolving
  citation still says what the citing text claims, which a review judges
  and a line count cannot; the exact token pattern and the forms it does
  not match; comments in scripts, the `Makefile`, workflow files and Go
  block comments; and whether a light proposal's applying commit touches
  code, a property of a commit and not of a file. (3) A **red fixture
  proves it fails**: on a scratch git work tree it builds under its own
  temporary directory, identity exits 0; a citation past the end of its
  file in a living document, one in a Go comment, a basename-only
  citation, an unapplied proposal one byte over its ceiling and one
  declaring no class each exit non-zero naming the file; and the same
  broken citation under `docs/research/`, in an applied proposal and in
  an untracked file, and an applied proposal over its ceiling, each leave
  the step green — the assertions that pin property (1) rather than
  restate it. The fixture reads and writes no tracked file. Like the
  doc-links step this judges *this repository's* discipline rather than
  the tool's behaviour: it is no doc-lint of an adopter's prose, which
  §1.1 and §17 keep out of v0, and it needs no git history, reading only
  the index and the work tree.
- Implementation-phase re-verification of research-pass findings before
```

### Edit 2 — one citation in the revision history (`docs/v0-spec.md:1167`)

Before:

```
`prime_test.go:279,282`) are unchanged. No code, no cap, no create-time
```

After:

```
`internal/verb/prime_test.go:279,282`) are unchanged. No code, no cap, no create-time
```

### Edit 3 — the revision history (`docs/v0-spec.md:13`, `:1832`)

Before (line 13):

```
Status: **DRAFT, revision 3.154 — for owner review.**
```

After: the same line with the next free revision (`openspec/README.md`,
"Revision number").

Before (the chain's tail, rebased 2026-10-09 at HEAD):

```
(rev 3.209) → this revision.
```

After (N being the next free revision):

```
(rev 3.209) → citations and proposal sizes are gated:
§16 gains a step that fails when a `path:line` citation in living
tracked prose or a Go comment does not resolve, or when an unapplied
proposal exceeds its declared class's ceiling; dated research documents
and applied proposals are exempt as snapshots
(`citations-and-proposal-sizes-are-gated`, §16; task **#309**, epic
`process-review`) (rev 3.210) → this revision.
```

## Status

Drafted 2026-09-25; accepted 2026-09-26 as drafted (see Ratification);
applied 2026-10-09 as spec revision 3.210. Size class: full (a new
gate step is a rule). Review tier under `.claude/critic-lenses.md` §0:
FULL — the change reaches a script and the `Makefile`
(`.claude/critic-lenses.md:19`); the round is story S9's FULL round, and
independent verifiers replaced it in the owner's autonomous run of
2026-10-09 (`docs/research/2026-10-09-309-verifier-review-outcome.md`).

Applying it also touches `Makefile` (a target in `gates`), a new check
script and its fixture under `scripts/`, and the one-time repairs of
rationale 8 outside the spec: three citations in
`docs/v0-entity-state-reference.md`, and three citations plus the trim in
`openspec/changes/the-hook-prints-the-contract-sections/proposal.md`. The
step lands no earlier than this proposal's application: Edit 2's Before
quotes the unresolved token, and this file is exempt only once the
revision history names it. `CONTRIBUTING.md:45-49` summarizes `make
gates` in part and is left as it is.

## Ratification

Owner ruling, 2026-10-09, recorded by meaning: #309 may repair the held
proposal `the-hook-prints-the-contract-sections` mechanically — its
paths and a trim to its ceiling, its meaning unchanged.

Owner ruling, 2026-09-26, recorded by meaning: "S9: option A, the
enumerated list" — a proposal no reading classifies is checked, never
exempted, and the checked set stays the enumerated living set; both
points are settled as drafted, so the text above stands unchanged.

Rulings already given, recorded by meaning: 2026-09-09 — both halves are
built as one `make` gate (#309). 2026-09-13 — the gate also checks
`path:line` citations in `//` comments of Go files (#309). 2026-09-24 —
the citation scope is the option that is better, faster and higher
quality without over-engineering, which the #343 research found to be
option (i) (#343).

Points that were pending at ratification, both settled by the ruling of
2026-09-26:

(a) The open point of the rationale (a proposal whose status no reading
classifies: option A, as drafted, or option B) — see "Open point — a
proposal no reading classifies"
(`openspec/changes/citations-and-proposal-sizes-are-gated/proposal.md:79-104`).

(b) Whether the enumerated set should instead be every tracked Markdown
file minus the two exempt classes: broader, picks up a new document
class without an amendment, adds no citation to check today
(`docs/research/2026-09-24-309-size-gate-cases.md:483-488`).
