# B1 fork: does `show epic:SLUG` print criterion lines and the commits line?

Date: 2026-09-30 (clock date of the session). Research only; no decision taken.

## Question

Spec §6.2's `criteria` row says "`epic show` and `show epic:SLUG` print `  commits: <value>` under the
criterion line when the column is non-empty" (docs/v0-spec.md:3116). The code's `show epic:SLUG`
prints no criterion line. Batch B1 (task #344) has three ways to go: (A) make `show epic:SLUG` print
criteria (+ commits), (B) correct the spec sentence by a change proposal, code unchanged, (C) something else.

## Evidence

1. Code: `showEpic` (internal/verb/tasks_show.go:175-203) emits the header, `created_at` and the
   artifact lines only; its JSON document has keys epic, goal, status, created_at, artifacts. No
   criteria query. `epic show` has the criteria section (internal/verb/epics.go:329, 407-414, 456-460).
2. The spec never says `show epic:SLUG` prints criteria. Its §6.2 `show` row enumerates, for an epic,
   `created_at` and the forward artifact lookup only (docs/v0-spec.md:3106; "An **epic** reference also
   prints `created_at`"). Line 3115 (the `epic` row) says `show epic:SLUG` renders `created_at` in the
   same two forms, "the two verbs sharing one header reader" — the sharing is of the header reader,
   not of the sections. Line 757 likewise says `show epic:SLUG` "inherits" `created_at`/its key only.
   The sections (`worklog`, `stories`) are described as `epic show`'s own (line 3115 tail).
3. Origin of the wrong sentence: commit 118652f ("criteria carry their commits - the spec text") added it.
   The proposal's Edit 4 text is at openspec/changes/criteria-carry-their-commits/proposal.md:139 and
   the obligations bullet at :279-282 reads "`show epic:SLUG` shares this reader". It is a
   mis-generalisation of the header-reader sharing made by commit dc4e86c (the-idle-anchor-has-a-reader),
   where the shared function was `epicHeader`, which never touched criteria.
4. History of the code: `git log -L175,203:internal/verb/tasks_show.go` shows only the file split
   (655b466) and the created_at/artifacts additions; `show epic:SLUG` has never printed criteria.
5. Nobody raised it in review: docs/research/2026-09-16-r5-critic-round-outcome.md has no mention of
   `show epic:SLUG` and commits (grep hits are unrelated "criterion" prose). The finding was first
   recorded in docs/research/2026-09-30-b1-schema-v3-verification.md:21, which also notes the #344
   note does not list it.
6. Working tree pins B's behaviour: internal/cli/testdata/criteria-commits.txtar:46-51
   (`show epic:demo` -> `! stdout 'criteria:'`, `! stdout 'commits:'`) and TC-EPIC-179
   (docs/v0-test-design.md:1813, "`show epic:SLUG` prints no criterion line, so no commits line
   either"). Both are uncommitted edits; they assert the code reading, which contradicts the spec
   sentence today — a visible spec/test disagreement.
7. Process rules: a spec deviation needs a proposal before the deviating code merges
   (.claude/CLAUDE.md non-negotiable 1). Size classes: light <= 4096 bytes, wording change altering no
   rule; "a light proposal whose applying commit touches code or tests was misclassed: redo as full"
   (openspec/README.md, "Size class"). Before text must be re-found at HEAD before review and apply
   (openspec/README.md, "Before text").

## Option A — code makes `show epic:SLUG` print criteria

Consequences: `showEpic` gains the criteria section in text and a new `criteria` key in `--json`
(and `print` ordering relative to artifacts to be chosen; the spec fixes none). That widens the
`show` contract beyond what §6.2's `show` row (line 3106) enumerates, so the code would deviate from
the spec in a *different* place than the sentence it is meant to satisfy: the `show` row and the
`epic show` row state no such section for `show epic:SLUG`. Honouring the one wrong sentence would
therefore itself need an amendment to the `show` row (full class: new output, new JSON key, test-design
rows, TASKS for every reader pinned by TC-REG-16-style fixtures). Files: tasks_show.go, reuse of
`criterionRows` (epics.go:436), criteria-commits.txtar (flip lines 46-51), TC-EPIC-179 (flip its
tail), plus new negative/positive cases and help text. Also changes the output of an existing
verb for every user, unrelated to the schema-version-3 change B1 exists to land.
It does fit "prefer the most general contract" superficially (two verbs, one rendering), but the
spec's own shape (line 3115: `epic show` has sections, `show epic:SLUG` is the header + artifacts form)
is deliberate; nothing in the evidence shows a reader who needs criteria from `show epic:SLUG`.

## Option B — spec correction, code unchanged

Consequences: edit one sentence at docs/v0-spec.md:3116 to name only `epic show` (or add "`show
epic:SLUG` prints no criterion line, so no commits line"). The wording change alters no rule the
code implements; it removes an obligation no code or ADR ever met. Code, criteria-commits.txtar and
TC-EPIC-179 are already consistent with the corrected text; TC-EPIC-179's last clause then cites a
spec sentence that says it. Procedure cost: a proposal under openspec/changes/<name>/ with the four
parts; the amendment criteria-carry-their-commits is itself accepted/applied-in-part, so the correction
can be a new light proposal (before/after of one sentence) — but it must be applied in a commit that
touches no code or tests, else it is misclassed (README "Size class"); otherwise full class. Note also
the Code-obligations bullet at proposal.md:279-282 is unapplied text in a proposal, not a normative
file; the proposal can remain as history (the correcting proposal supersedes that sentence).
Does not contradict any ADR: grep of docs/decisions for `show epic:SLUG` returned nothing.

## Option C — anything else

The spec elsewhere already pre-answers the question (evidence 2): §6.2 lines 3106/3115/757 define
what `show epic:SLUG` prints (header, created_at, artifacts) and call the sharing "one header
reader". So C adds no new option; the one extra point is that B's proposal should also record that
the obligations bullet's premise ("shares this reader") was wrong, so a later reader of the
amendment is not misled.

## Verdict

DISSOLVES. One option is forced by a fact: the sentence's premise is wrong. The spec's own
`show`/`epic` rows, read together, already state that `show epic:SLUG` shares only the header reader;
the sentence at :3116 contradicts those rows and the code, and history (evidence 3-4) shows the
contradiction was introduced by a mis-generalisation in one amendment, not by an owner decision to
widen `show epic:SLUG`. Option A would be a new feature needing its own amendment, not the
fulfilment of the existing text. No value trade-off is involved (A is not requested anywhere).

Recommendation: B. Draft a proposal (size class chosen by where it is applied: light if the spec
edit is its own commit touching no code/tests; otherwise full), quote the one-sentence before/after,
have the applier re-find the Before text at HEAD, and land it before the B1 migrating commit or in
the same sequence as the amendment flow requires (proposal first, code after; code here already
matches, so nothing deviating merges). Keep criteria-commits.txtar:46-51 and TC-EPIC-179 as they are.
Leave A as a separate future feature only if an owner asks for criteria in `show epic:SLUG`.

## Not verified

- Whether the owner has ever ruled verbally on `show epic:SLUG` output (conversation rulings not
  searched; tracker notes of #344/#292 not read beyond the verification document's line 21).
- Whether docs/v0-entity-state-reference.md or docs/migration-guide.md repeat the sentence (not grepped).
- Exact byte count of a candidate light proposal.
- Whether any other spec place (e.g. help text in internal/verb/help_criteria.go, uncommitted) repeats the claim.
- No tests run (gates forbidden).

Noticed, out of scope: the `criteria-carry-their-commits` proposal's other code-obligation line
numbers (e.g. epics.go:328-329) are stale against the present tree; the proposal's Before text
should be re-found at HEAD before any further application step.
