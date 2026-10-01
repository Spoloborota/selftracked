# Three risks named after batch B4: validation

**Question.** The session that landed `54145da` (batch B4 of task #344,
`link-and-show-take-a-story-reference` and
`a-story-link-is-read-where-its-siblings-are`) named three architectural
risks outside its scope. On the owner's word of 2026-10-01, three
fresh-context researchers validated them, one per risk, each free to answer
"deliberate" or "drop". The key quotes and figures below were re-checked in
the main session against the cited source. A risk is fixed only if it is
real and the fix is proportionate.

## Risk 1: the link tables are enumerated by hand in several readers

**Verdict: real; fixed proportionately — the existing tripwire now names
the readers.**

- **Where.** Four readers in `internal/verb` name all three link tables,
  each selecting differently, so none is a copy of another:
  - `sideOf` (`internal/verb/artifacts.go:140`) — one mapping for `link`,
    `unlink` and the forward lines of `show` and `epic show`;
  - `liveHomeCount` (`internal/verb/artifacts.go:757`) — filters by role;
  - `activeArtifactPaths` (`internal/verb/stale.go:173`) — filters by the
    owner's status, a different terminal set per kind;
  - `showArtifact` (`internal/verb/tasks_show.go:345`) — a different
    reference spelling per kind.

  R13 (`internal/verify/rules_fs.go:579`) reads task homes alone, as the
  spec says. R17, the dump and the loader carry column lists, not
  selections.
- **Guards.** R17 is guarded by `TestR17ScansEveryTextColumn`
  (`internal/rules/r17_coverage_test.go`), which walks the DDL. A new table
  of any kind trips `golden_objects_test.go`, and a fourth role-carrying
  table trips `TestLinkRolesMatchTheSchema` through `const linkTables = 3`
  (`internal/verb/artifacts_test.go:31`). No guard reaches the selection of
  `stale` or of the reverse lookup: a reader missed there fails silently.
  That has happened once — `story_artifacts` reached those readers only
  through amendment `a-story-link-is-read-where-its-siblings-are`.
- **Likelihood.** Low. No spec section, change proposal or research
  document names a fourth link table; §17's `gc` would add a reader of the
  three by role, not a table.
- **Options weighed.** A Go table of link kinds driving every reader
  (about 60-90 lines) would mostly hold per-kind strings, since the
  selections differ. A behavioural test seeding one row per table (about
  30-60 lines) is worth its cost only when a fourth table or `gc` arrives.
- **Fix taken.** The tripwire that already fires on a fourth table now
  prints the checklist: `linkReaders` in `internal/verb/artifacts_test.go`
  names the five readers, and `TestLinkRolesMatchTheSchema`'s failure
  message lists them. Checked by setting the count to 4: the test failed
  printing the five lines, and passed again at 3.

## Risk 2: a story's `artifacts:` lines in `epic show` differ from the epic's only by position

**Verdict: real and deliberate. Dropped.**

- **The rule.** The spec fixes the form: "in text, one `  artifacts:
  <line>` line per link immediately below that story's `  stories:` line"
  (the `link` row of `docs/v0-spec.md`). Fork 4 of
  `docs/research/2026-10-01-b4-story-link-forks.md` named this cost and
  accepted it, on the precedent of the criterion's `  commits:` line,
  which is tied to its criterion by position alone.
- **Consumers.** None parses `epic show` text: `PROMPT.md`, `plugin/`,
  `.claude/` and `scripts/` have no reader of the `artifacts:` label; only
  tests pin the form.
- **The `--json` arm is unambiguous**: a story's links are the
  `story_artifacts` array, the epic's are `artifacts`.
- **Cost of a change.** Any other form — a deeper indent, a different
  label, a story-id prefix — is a spec amendment plus the same tests. If
  ever wanted, the natural moment is the next amendment that changes
  `epic show`'s text, such as the one task #393 waits for.

## Risk 3: `epic show` runs one artifact query per story

**Verdict: real, below measurement. Dropped.**

- **The pattern.** `storyRows` (`internal/verb/epics.go:468`) runs the
  stories query, then one `artifactLines` query per story; the text and
  the `--json` path each run it once.
- **Scale, measured.** The largest epic of this tracker has 19 stories, and
  the dump holds no `story_artifacts` row (counted from
  `.selftracked/dump.sql` at `54145da`). With a scratch-built binary
  against a scratch load of that dump, ten runs each: `epic show` median
  7.2 ms, `--json` 7.0 ms, against `epic list` at 6.3 ms — at most about
  1 ms for the whole difference, process start included.
- **Budget.** The spec sets none for read verbs; the only time budget is
  the write path's busy timeout.
- **Cost of a fix.** One joined query grouped in Go, about 20 lines, would
  add a second copy of the class → scope → relpath ordering that
  `artifactLines` today keeps in one place — a determinism risk for no
  observable gain.

## Outcome

One risk fixed, in the commit that carries this document; two dropped.
Nothing is filed in the tracker.
