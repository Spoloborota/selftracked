# Change: import dates only from a reachable commit

Target: `docs/v0-spec.md` §6.2 (the `import` row's date ladder and its
verbatim-token clause), §14, plus the revision history; and
`docs/v0-test-design.md` (one new case row and §13's counts). Applying it
also touches `internal/verb/import_dates.go`, `internal/verb/import.go` and
`internal/verb/import_test.go` (see **Status**).

## Rationale

`import`'s date ladder resolves a cited sha by **existence in the object
store**, not by reachability: `authorDate` runs
`git show -s --format=%aI <sha>^{commit}`
(`internal/verb/import_dates.go:221-233`), whose exit status consults the
store and no ref. R5 was amended to require **both** resolution and
reachability (`r5-reachable-not-merely-resolvable`, task **#237**;
`internal/verify/rules_fs.go:264-291`, the walk at `:691-714`), so an
orphaned or rewritten-away commit today dates a worklog row at source `g`
and is reported **red** by `verify` the moment the row lands. The defect is
confirmed with a `git commit-tree` reproduction in
`docs/research/2026-09-06-defect-triage-batch.md:15-38` (task **#247**).

The fix is not code-only. `docs/v0-spec.md:2721` fixes the ladder's step 1
as "the newest **resolvable** cited commit's git **author** date", and after
#237 the spec's own vocabulary makes *resolvable* and *reachable* distinct
terms on purpose: `docs/v0-spec.md:2923` separates "a token that resolves
nowhere" from a "parentless object pointed at by no ref", and
`docs/v0-spec.md:1323-1333` records the amendment that drew the line. An
orphan commit **is** resolvable. Requiring reachability in `authorDate`
therefore narrows a predicate the spec states, which is a deviation from
`docs/v0-spec.md` and travels this flow.

The triage document classes #247 "code-only … does not require new spec
text" on the ground that §6.2 "does not promise reachability"
(`docs/research/2026-09-06-defect-triage-batch.md:40-46`). That reasoning is
inverted: §6.2 does not *promise* reachability because it states the
**weaker** predicate, and tightening a stated predicate is exactly what the
amendment flow governs. The same paragraph already concedes the alternative
("If the owner instead wants the spec to explicitly bind import's predicate
to R5's, that sentence is a light proposal"); this proposal disagrees only
with its size class, because the applying commit touches code and tests.

**Two consequences the owner is asked to accept**, both user-visible:

1. **A row whose only cited commits are unreachable is newly undated by
   git.** It falls to the ladder's step 2 (its explicit date) and, failing
   that, to step 3 — where a row with no explicit date and no `--legacy` is
   **refused `legacy-required`** (`internal/verb/import_dates.go:489-493`)
   at exit 1, having imported at exit 0 before. That is the intended
   behaviour: the alternative is importing a date `verify` immediately calls
   a violation, and §14's DONE-episode rule
   (`docs/v0-spec.md:3773-3774`) already states the refusal for a citation
   git cannot back.
2. **The per-epic import events source map changes for such a row** — the
   §6.2 map records `srcExplicit` or `srcImport` where it recorded `srcGit`.
   Date provenance stays auditable; it now records the source that is
   actually defensible.

**Post-ratification code and test design.** Recorded so the implementation
task does not re-derive it; **not** part of the delta below and not
authorized until ratification.

- `internal/verb/import_dates.go` gains
  `func (im *importer) reachableSet(ctx) map[string]struct{}`, running
  **`git rev-list --all` once per import run** and caching it — R5's
  convention verbatim (`internal/verify/rules_fs.go:691-714`: "all the refs
  in `refs/`, along with `HEAD`" — `refs/remotes` in, reflogs out).
  `merge-base --is-ancestor` (misses tag-only and `refs/remotes`
  reachability) and `for-each-ref --contains` (exits 0 either way, rejected
  with measurements in
  `openspec/changes/r5-reachable-not-merely-resolvable/proposal.md`) are not
  used. Two importer-side constraints: the walk runs from the process
  working directory, without `-C <base>`, exactly as `authorDate` does
  (`:222-223`), or the two disagree under `cd`; and it is computed
  **lazily**, because `internal/verb/git_argv_test.go:154` constructs a bare
  `&importer{}` that must stay usable. A git failure yields an empty set —
  behaviour-preserving outside a repository, and stated in the doc comment.
- **No extra subprocess per citation**: `git show -s --format=%H%n%aI
  <sha>^{commit}` returns the full objectname beside the author date in the
  process already run, and the full objectname is what makes the membership
  test work for an abbreviated citation.
- `authorDate` gains a third outcome — resolved / unreachable / absent — so
  `gitDate` (`:164`) returns `unresolved` and `unreachable` separately and
  `resolveEpisode` prints R5's two messages: the existing one unchanged,
  plus `warning: worklog %s/%s cites %s, which is reachable from no ref;
  stored verbatim (verify reports it as R5)`. Today's single message says
  "resolves to no commit", factually wrong for an unreachable object.
  Bounding already holds — epic and story through `bounded(...)`, the token
  through `shaShape` (7–40 hex, `:41`).
- `internal/verb/import_test.go` gains one unit test beside
  `TestImportGitFirstPriority` (`:154`), reusing `gitRepo(t)` (it `t.Chdir`s,
  which the working-directory convention above requires), `commitAt` and
  `newImporter`, plus an `orphanCommitAt` helper that builds the object with
  `git commit-tree`, points no ref at it and **asserts it absent from `git
  rev-list --all`** before use. Five legs, one per clause of TC-IMP-132; the
  `legacy-required` leg needs its own importer, `newImporter` setting
  `legacy: true`. No e2e case: the behaviour is fully observable at the unit
  seam and the e2e suite has no orphan-commit vehicle. **Fail-before
  control**: on the pre-fix tree the new test must FAIL on the orphan-alone
  leg — a test that passes before the fix pins nothing.
- Gates to re-run after applying: `make build`, `make vet`, `make test`,
  `make lint` (the new `exec.CommandContext` carries the same
  `//nolint:gosec // fixed argv, no shell` comment as the existing sites),
  `make check-test-design`, `make check-doc-links`, `make test-e2e` as a
  regression check; `make gates` is the superset a stage close needs.

## Inline delta

All three `old_string`s below were verified **unique** in `docs/v0-spec.md`
with `grep -F -c`.

### Edit 1 — §6.2, the import row's date ladder

`docs/v0-spec.md:2721`.

Before:

```
(1) the newest resolvable cited commit's git **author** date
```

After:

```
(1) the newest cited commit that both **resolves and is reachable** — R5's own predicate (§7), a commit reachable from at least one ref or from `HEAD` — taken at its git **author** date
```

### Edit 2 — §6.2, same cell, the verbatim-token clause

`docs/v0-spec.md:2721`.

Before:

```
an unresolvable sha-SHAPED token (a typo) is left verbatim instead
```

After:

```
a sha-SHAPED token that does not resolve (a typo) or that resolves to an unreachable object (an orphaned or rewritten-away commit) is left verbatim instead, each named in its own bounded warning — the two repairs differ exactly as R5's two messages differ
```

### Edit 3 — §14, the DONE-episode rule

`docs/v0-spec.md:3773-3774`.

Before:

```
  real git history like any other row. A DONE episode citing no resolvable
  range is therefore refused `legacy-required` exactly as a live one would
```

After:

```
  real git history like any other row. A DONE episode citing no resolvable
  and reachable range is therefore refused `legacy-required` exactly as a live one would
```

### Edit 4 — the revision history

`docs/v0-spec.md:13` and the running paragraph's tail at
`docs/v0-spec.md:1640`. The status line reads
`Status: **DRAFT, revision 3.134 — for owner review.**`; the applier bumps
it by **one** and appends the paragraph below — the number is 3.135 if this
is the next amendment applied, otherwise the next free one, and both places
carry the same number.

Before (the paragraph's tail):

```
`pilot-rework`) (rev 3.134) → this revision.
```

After:

```
`pilot-rework`) (rev 3.134) → import dates only from a reachable commit:
§6.2's date ladder took its step-1 date from the newest **resolvable** cited
commit, a predicate R5 stopped using at rev 3.124
(`r5-reachable-not-merely-resolvable`), so an orphaned or rewritten-away
commit dated a worklog row at source `g` and `verify` reported that same
citation red the moment it landed. Step 1 now takes R5's own predicate —
resolution **and** reachability from a ref or `HEAD` — and a sha-shaped
token that resolves to an unreachable object is left verbatim under its own
warning, distinct from the typo's, mirroring R5's two messages. A row whose
only cited commits are unreachable falls to its explicit date or, failing
that, to the `legacy-required` refusal §14 already states
(`import-dates-only-from-a-reachable-commit`, §6.2, §14; task **#247**,
epic `stabilization`) (rev 3.135) → this revision.
```

The applier replaces `3.135` in both places with the number taken at line
13; `rev 3.124` is the revision that carried
`r5-reachable-not-merely-resolvable` (`docs/v0-spec.md:1340-1342`).

### Edit 5 — `docs/v0-test-design.md`, one new case row

No case covers the import ladder's reachability today (`TC-WLOG-49`–`54`
cover R5's own). One row is added to the `TC-IMP` table after its last row.
The id is **TC-IMP-132**: ids need not be contiguous but must not repeat,
and TC-IMP-131 is reserved by task **#251**, landed 2026-09-06.

```
| TC-IMP-132 | this reference §10.1 / Git-first date priority takes R5's predicate | contract | unit | worklog episode citing a parentless commit built with `git commit-tree` and pointed at by no ref → `import` → the orphan contributes no date: the row falls to its explicit date (`srcExplicit`), a cell mixing the orphan with a reachable commit dates by the reachable one, a range whose end is the orphan dates by its reachable end, the token is stored verbatim under the **reachable-from-no-ref** warning rather than the "resolves to no commit" one, and a row with no other source is refused `legacy-required` | spec:§6.2, §7 R5; #247, #237 |
```

§13's traceability block then changes by exactly these **deltas** — the
literals are whatever the document holds after #251's row lands, and
`scripts/check-test-design.py` recomputes every figure and fails closed on a
mismatch, so they are never hand-counted:

| anchor | delta |
|---|---|
| document revision line and every `As of revision N` | +1, with the apply date |
| total cases | +1 |
| `contract` | +1 |
| `TC-IMP` row of the prefix table | +1 |
| section prefixes, `char`, `regression` | unchanged |

A revision-history paragraph for the new revision is required by that
document's own convention.

## Status

**ACCEPTED 2026-09-06; applied — see the applying commit.** Size class:
**full** — the applying commit touches code and tests, which
`.claude/CLAUDE.md` non-negotiable 1 states is a misclass for a light
proposal.

Review tier under `.claude/critic-lenses.md` §0: **FULL** — the change
touches normative contract text (MEDIUM) and its applying commit touches
code and tests (that row's "code, scripts, hooks"), and the tier follows
the riskiest class, never down. The FULL round was held on 2026-09-09 as
critic round R2 (task **#304**, run 2026-09-09-120806-r2-small-fix-batch);
its outcome is recorded in
`docs/research/2026-09-09-r2-critic-round-outcome.md`.

Applying this proposal touches files beyond the spec text:

- `internal/verb/import.go` — the `importer` struct's cached reachable set.
- `internal/verb/import_dates.go` — the walk, the third outcome, the second
  warning.
- `internal/verb/import_test.go` — `orphanCommitAt` and the new test.
- `docs/v0-test-design.md` — TC-IMP-132, §13's counts, its revision entry.

**Recommendation.** Ratify as written. The rule change makes one predicate
answer to one definition: `import` and R5 are the only two consumers of "is
this citation backed by git", and today they disagree, so the importer
manufactures rows its own `verify` reports red. Consequence 1 — a newly
refused row — is the correct outcome rather than a cost: the refusal it
lands in is the one §14 already states for a DONE episode git cannot back,
`--legacy` is the documented door for exactly that history, and the token is
kept verbatim so nothing is lost. The alternative — leaving the spec at
"resolvable" and the code as it is — preserves a green import whose product
is a red `verify`.

## Ratification

Owner ruling, 2026-09-06, recorded by meaning: "Accepted as recommended — import dates a row only from a commit reachable from the branches; a row whose cited commits are all unreachable falls to the next step of the ladder." Tracker: task #247.
