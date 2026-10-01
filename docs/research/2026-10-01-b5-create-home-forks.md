# B5 forks: where `create --home` refuses, what it admits and what it prints

Date: 2026-10-01 (clock date of the session). Batch B5 of task #344 applies
the code half of `openspec/changes/r13-watches-the-standalone-task/proposal.md`
(pack member 7): R13 narrows to the task with no epic, and `create` gains
`--home`. Its Code obligations were re-derived at HEAD 6730dc3 before any
code; this document records what that found, the three questions the
proposal and the spec leave to a choice, and the attack an independent
agent made on each recommendation (section "Attacks"). Every `path:line`
below reads the tree at 6730dc3, before B5's own edits moved the code.

## The premises, re-derived

| Premise in Code obligations | At HEAD |
|---|---|
| `r13` at `internal/verify/rules_fs.go:579-591` | holds: the function is at `:579-592`, its query at `:580-585`, the message at `:590` |
| `create` lives in `internal/verb/tasks.go` | **drifted**: the verb is `createVerb` in `internal/verb/tasks_create.go:15-76` |
| `artifactRef` + `refuseArtifactGlyphs` as `linkArtifact` uses them at `internal/verb/artifacts.go:200-222` | **drifted**: `artifactRef` is at `:187-199`, `refuseArtifactGlyphs` at `:246-261`, `linkArtifact` calls them at `:268-274` |
| `insertLink(ctx, tx, target, art, "home")` at `internal/verb/artifacts.go:249-295` | **half true**: the function is at `:326-346` and since `link-carries-a-note` it takes a sixth argument, the link note |
| the refusals are `insertLink`'s own | **half true**: three of the refusals the spec names for `--home` are raised above `insertLink`, by `linkArtifact` before its transaction opens — the control-character and grammar refusals of `artifactRef` and the glyph refusal (`:268-274`). The glyph refusal is one the `create` row names outright (docs/v0-spec.md:3118, "a glyph the projection escapes"), so calling `insertLink` alone would not deliver it |
| `strk verify` drops from 32 advisories to 13 | **re-measured**: 50 OPEN tasks, 50 R13 advisories, 13 of them on a task with no epic (as of dump 1eb257bfc4de). The proposal's two figures, 33 at its rationale and 32 at its gate line, are two earlier dumps, not a contradiction; the standalone count is 13 at all three |

Two restatements of the rule the proposal does not name follow the
predicate: `r13Query` in `internal/verb/import_links_artifacts_test.go:23-27`
("R13's own SQL, restated") and the `r13` line of `linkReaders` in
`internal/verb/artifacts_test.go:43`.

The missing sixth argument dissolves without a choice: the `create` row
makes the flag "exactly `link <new id> <ref> --role home`"
(docs/v0-spec.md:3118), a call that carries no `--note`, and the `link` row
says omitting the note stores `''` (docs/v0-spec.md:3127). `create`'s own
`--note` is the status note and reaches the `create` event, not the link.

## Fork 1 — where do `--home`'s shape refusals sit among `create`'s own?

**Facts.** `link` raises its refusals in two groups: the argv-shape ones
before its transaction (reference grammar and bounds, glyphs;
`internal/verb/artifacts.go:268-274`), the row-reading ones inside it
(unregistered class, containment, missing file, then role, absent side,
existing pair; `:326-346`, `:464-501`). `create` has the same two groups:
`createTarget` screens every flag before the transaction
(`internal/verb/tasks_create.go:35`, `:133-151`), and the terminal-epic and
missing-story refusals run inside it (`:44`, `:51`). The spec fixes `link`'s
refusals "in the same order" for `--home` and is silent on how the two
verbs' refusals interleave when one call is wrong twice.

**Options.**

- (a) Shape first, rows second: `--home` is parsed and glyph-screened
  right after `createTarget`, before the transaction; `insertLink` runs
  after the task INSERT. A call with a malformed `--home` and a terminal
  `--epic` answers `usage` for the flag.
- (b) Strictly "create, then link": every `--home` refusal, the shape ones
  included, is raised inside the transaction after the task INSERT. The
  same call answers the terminal-epic refusal.
- (c) `--home` first of all, before `createTarget`.

**Recommendation: (a).** It keeps both verbs' existing rule — a malformed
argv is refused before the instance is opened (`Write` runs the version
gate, the instance lookup and the divergence check before the mutation,
`internal/verb/pipeline.go:156-186`), which is also where `link` itself
refuses a malformed reference. `link`'s own relative order is intact under
(a) and (b) alike; (c) puts a flag the spec calls optional ahead of the
required `--title`. Nothing lands under any option: the refusal aborts the
one transaction or precedes it.

## Fork 2 — which `create` calls may carry `--home`?

**Facts.** The spec names no restriction: `--home` "is optional and changes
nothing for a caller who omits it", and it "exists for the class R13 still
watches — a task with no epic" (docs/v0-spec.md:3118). `link` admits any
task row as a target: `linkEntity` checks existence only
(`internal/verb/artifacts.go:409-419`). R13 reads OPEN tasks alone.

**Options.**

- (a) No restriction: `--home` is admitted with `--epic`, with any
  `--status` the verb can produce and with `--label`.
- (b) Refuse `--home` with `--epic`, the flag existing for the standalone
  task.
- (c) Refuse `--home` with `--label`, a LABEL row being a marker R13 never
  reads.

**Recommendation: (a).** The flag is defined as `link` run inside
`create`, and `link` would accept each of those rows a moment later; a
refusal here would make the one-step door narrower than the two-step door
it is "exactly". "Exists for" states a motive, not a domain. An
epic-scoped task may hold a home (R13 simply does not ask for one), and a
task detached later is then already homed.

## Fork 3 — what does `create --home` print?

**Facts.** The row opens "Prints `#NN` (RETURNING)" (docs/v0-spec.md:3118);
`--json` prints `{"ref":"#NN"}` (`internal/verb/tasks_create.go:68-71`).
`link` prints `linked <target> <artifact> (<role>)`, and in `--json` a
document with `target`, `artifact`, `role` and `action`
(`internal/verb/artifacts.go:300-308`).

**Options.**

- (a) Unchanged: `#NN` alone, `{"ref":"#NN"}` alone.
- (b) A second text line `linked #NN <artifact> (home)` and extra JSON
  keys.

**Recommendation: (a).** The row's first sentence is the output contract
and the amendment did not touch it; a caller that reads the new id from
stdout keeps a one-line answer. The link is observable where every link
is: `show #NN` and the `link` events row the transaction writes.

## Dissolved without a choice

- **`--home ""`** is the absent flag: §6.1's flag-presence convention makes
  the empty string the absent-flag sentinel (docs/v0-spec.md:181), and the
  `link` row applies it to a value flag verbatim. A whitespace-only value
  is not a reference and takes `artifactRef`'s `usage` refusal.
- **The refusal texts** stay `link`'s, naming the value as
  `class[@scope]:relpath`: the spec asks for "the same refusals", and the
  Code obligations forbid re-implementing them.
- **The R13 message** is the proposal's exact string, `standalone OPEN task
  #%v has no home link`; the spec does not fix the wording.
- **Unit and e2e.** The proposal asks for both. B3 recorded an e2e-only
  reading for a pure rendering change; here the predicate has a unit
  harness beside it (`internal/verify/verify_test.go`) and the transaction
  claim ("no task row lands") is cheapest to assert against the database,
  so both levels are written.

## Attacks

Each recommendation was handed to a separate fresh-context agent with the
instruction to refute it and to look for a better option; the facts each
returned were re-read at their sources before being recorded here.

- **Fork 1 — (a) survives.** No sentence of the spec orders argv-shape
  refusals against row-reading ones, or a verb's own against a composed
  door's; the one "same order" clause is relative to `link`'s own list,
  which (a) leaves intact. Only (a) makes `create --home` and `link` answer
  the same malformed value identically in a directory with no instance.
  `import` is a counter-precedent of sorts — it raises its artifact-shape
  refusal inside the transaction (`internal/verb/import_insert.go:1403-1411`)
  — but it is a batch loader with no argv to screen. Atomicity holds:
  `mutateInTx` rolls back on any error the mutation returns, before a
  single events row is written (`internal/verb/pipeline.go:241-250`). The
  attack named one consequence the option text left implicit, now stated:
  under (a) a bad `--status` beside a bad `--home` answers for `--status`.
- **Fork 2 — (a) survives.** `task_artifacts` carries no trigger or CHECK
  on the task's epic or status (`internal/schema/ddl.sql:186-195`), so
  `link --role home` admits every row (a) admits. No reader breaks: R13
  reads OPEN rows only, and the live-home guard is role-keyed. The
  refusals of flag combinations found elsewhere are of contradictory or
  unsatisfiable ones (`--label` with `--status`); none refuses a merely
  pointless one, and (b) or (c) would shape the flag around R13 alone.
- **Fork 3 — (a) survives.** §6.1 makes a `--json` document's keys "mirror
  the verb's text output" (docs/v0-spec.md:2743), which rules out a mixed
  answer; every optional flag that writes a second row today
  (`set-status --dup-of`, `create --story`, `link --note`) leaves its
  effect out of both forms; `internal/cli/testdata/tasks-create.txtar:9`
  pins `{"ref":"#3"}`.

No fork survived to the owner: each has one option left standing.

## Found while coding

`create`'s usage string takes the placeholder as the spec's row spells it,
`CLASS[@SCOPE]:RELPATH`, and `strk help refs` must define every
placeholder a signature uses (TC-HELP-08,
`TestCatalogGlossaryDefinesEveryPlaceholder`). The glossary entry that
defines `<class[@scope]:relpath>` gains the upper-case spelling as a third
term (`internal/cli/help.go`); the proposal's Code obligations do not name
it.

## Verification

An independent fresh-context verifier checked the uncommitted batch against
the proposal, the spec and the three choices above: PASS with four minor
findings, no critical or major one. Its eight deterministic checks passed —
among them the three PROMPT.md copies identical and equal to Edit 5, the
test-design deltas exactly +4 cases, +4 `contract`, `TC-TASK` +3 and
`TC-ALINK` +1, the three new tests failing on the tree before the change,
and `verify` on this repository at 13 advisories, every one R13's.

The findings, adjudicated: two comments that restated R13 as never reading
`tasks.epic` were reworded as the past state they describe
(`internal/verb/import_insert.go`, `internal/verb/import_links_artifacts_test.go`);
the file drift and the glossary term are the ones recorded above; the
entity-state reference's R13 sentences, which lack the no-epic qualifier,
are left as they are — that document has not been carried through any
member of the schema-version-3 pack and is named to the owner as a risk
outside this batch.
