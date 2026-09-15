# S7 "journal record shape v2" — options for six record-shape items

Date: 2026-09-15. Epic `telemetry`, story S7. Scope: six items batched
under `docs/research/2026-09-14-journal-logging-problems.md` §5 option B
("Record shape v2") — a shape version field, the caller marker (#321),
the help marker (#322), a read/write marker covering `load`, typed
touched ids, and a bound on `cmd.argv` (#328). This document turns
already-gathered evidence into one options record an amendment can be
written from; it proposes no amendment text and settles no question
itself. Every `file:line` citation below was read at the current HEAD
(`ff507e5`) at the time of writing.

---

## 1. Shape version field

### What the journal does today

`internal/telemetry/record.go:82` declares `Record` with no version
field of any kind. `attrs()` (`internal/telemetry/record.go:175`) emits
exactly seven `slog` groups — `inv`, `sess`, `caller`, `cmd`, `result`,
`state` (omitted without a connection), `env` — and no top-level
`schema` key. `internal/telemetry/telemetry_test.go:85-101`
(`TestRecordCarriesTheSevenGroups`) enumerates the only admitted
top-level keys as those seven plus `slog`'s own `time`, `level`, `msg`;
an eighth key fails this test today.

### What the spec says today

`docs/v0-spec.md:2770-2789` names the seven groups by name and states no
version field and no eighth top-level key anywhere in that passage. The
only occurrence of the word "schema" in §6.1's span is `docs/v0-spec.md:2783`,
"active epic slugs, schema version, database size" — the tracker
database's own schema version, carried inside the `state` group, a
different fact from a record-shape version.

### Why it is a problem

`docs/research/2026-09-14-journal-logging-problems.md` §3 item 1 records
that no journal record carries a shape version and that the shape has
already changed once (2026-09-07) and would change again with #321 and
#322. `docs/research/2026-09-14-journal-first-analysis.md` §3 confirms
the as-built record shipped without the top-level `schema` the original
loader design wanted, and names the consequence as "no schema-version
gate possible."

### Options

**(A) A top-level `schema` int** (e.g. `schema: 1`), as a new field on
`Record` and a new `slog.Int` emitted in `attrs()`. Consequence:
`internal/telemetry/telemetry_test.go:94`'s `known` map must admit
`"schema"` or the test fails — this is the one test certain to need
editing. No on-disk migration is needed: the journal is gitignored,
per-machine, and pruned by age (`docs/v0-spec.md:2799`), so unversioned
records age out rather than needing conversion. The original loader
design (`docs/research/2026-09-03-journal-schema-and-loader.md:471-476`)
explicitly wanted this shape: "Every record carries a top-level
`"schema": N` int. The loader knows `N_max`; a record with `schema >
N_max` is counted and skipped with a named reason." No J-numbered
ruling in that document (J-1 through J-5, `docs/research/2026-09-03-journal-schema-and-loader.md:827-889`)
covers the version field — it is design-study prose, never ratified.

**(B) Nest the version inside an existing group** (e.g. `inv.schema`
alongside the fields `internal/telemetry/record.go:82-101` already lists
under `inv`). Consequence: avoids touching the seven-top-level-key test's
`known` map, but keeps §6.1's "seven groups" framing literal at the cost
of contradicting the 2026-09-03 design's explicit top-level framing, and
is a harder target for a line-oriented `jq '.schema'` probe than a
top-level key.

Nothing downstream is broken either way: `internal/telemetry/tail.go`'s
`verbOf` is the only place production code parses a record's shape, and
it reads only `cmd.verb` through an anonymous struct that ignores
unrecognised keys — a version field, top-level or nested, costs `tail`
nothing. No committed Go loader exists yet; the deferral
(`docs/v0-spec.md:5176-5182`) says a built-in loader waits "until the
record shape has stopped moving (`sqlite-utils` serves meanwhile)."

### Verdict

OPEN (main loop): the field's name and placement, ruled here — a
top-level scalar carrying a name that cannot be read as the database's
schema version. The design study recommends a top-level `"schema": N`
int on every record (`docs/research/2026-09-03-journal-schema-and-loader.md:471`,
`:550`), but, as noted above, it is a design study and recommends rather
than forces — no J-numbered ruling covers it. The decisive fact is a
collision the study did not foresee: the record already carries a field
called `schema_version`, and it means the database's schema version, not
the record's shape (`internal/telemetry/record.go:76` declares
`SchemaVersion int` in the `state` group; `internal/telemetry/record.go:276`
emits it as `slog.Int("schema_version", …)`). A record-shape field named
`schema` would therefore sit beside a field of a different meaning under
almost the same name — so the field takes a name that cannot collide
with `schema_version`, placed where that collision risk is smallest.

---

## 2. Caller marker (#321)

### What the journal does today

The generated SessionStart hook command
(`internal/scaffold/templates/claude_settings.json:13`, a single `sh -c
'...'` string) exports no `STRK_CALLER` anywhere in the file. This
repository's own root `.claude/settings.json:15` carries the identical
gap (no `STRK_CALLER` assignment in the file: `grep -n STRK_CALLER
.claude/settings.json` — no match). `callerKind()`
(`internal/telemetry/detect.go:76-89`) resolves `STRK_CALLER=hook` first,
then `CLAUDECODE != ""` → `"claude"`, then a character-device stdout →
`"tty"`, else `"other"`. A SessionStart invocation runs under Claude
Code, so it resolves to `"claude"` — indistinguishable from an
agent-issued command. By contrast, the generated `pre-commit` hook does
export the marker on the line right after its shebang
(`docs/v0-spec.md:3982`, mirrored in the actual template output), and the
spec states the same for `post-commit`.

### What the spec says today

Two near-duplicate sentences: `docs/v0-spec.md:1703-1705` — "and both
generated hooks export `STRK_CALLER=hook`, without which the gate's five
verbs per commit are indistinguishable from a session's" — and
`docs/v0-spec.md:4022-4027` — "Both generated hooks export
`STRK_CALLER=hook` before their first call, so §6.1's journal can tell
the gate's own invocations from a session's ... the pre-commit alone
runs five verbs per commit, including a `prime`, and without the marker
every measurement of how a session begins is wrong by that traffic."
Both name only the two git hooks under `.selftracked/hooks/`. The
SessionStart hook in `.claude/settings.json` is a third, distinct
generated artifact that neither sentence mentions — the spec is silent
about it, not prohibitive. `PROMPT.md` carries no mention of
`STRK_CALLER` anywhere (`grep -n STRK_CALLER PROMPT.md
internal/scaffold/templates/PROMPT.md` — no matches); the working-loop
paragraph at `PROMPT.md:47-53` ("Start every session with `prime`" ...)
says nothing about a caller marker for automation run on an agent's
behalf.

### Why it is a problem

`docs/research/2026-09-14-journal-first-analysis.md` §4 finding 1
documents 234 of 355 (65.9%) `claude`-labelled write records in its
sampled window as an unmarked `dump`+`state` regeneration pair from an
automation outside the product, and separately notes the SessionStart
`prime` itself is recorded as `claude` and indistinguishable from an
agent's. It names S-01, S-02 and S-30 as the catalogue signatures this
confounds, and proposes exporting `STRK_CALLER=hook` from the
SessionStart command plus a `PROMPT.md` line telling any script that
runs `strk` on an agent's behalf to set the marker.

### Options

**Option 1 — export the marker from the SessionStart command itself**,
plus a `PROMPT.md` contract line for other automations (what the
analysis document already proposes). Consequence: closes the gap for
the dominant unmarked source (the SessionStart `prime` and any hook-run
verb it chains); every existing adopter's already-installed
`.claude/settings.json` is not auto-upgraded by a fresh `init` (an
`init` run never rewrites an existing settings.json), so the fix reaches
only fresh installs unless a separate migration path is designed. It
needs a new assertion in `internal/scaffold/content_test.go`'s
`TestGeneratedContentAssertions` (today's `STRK_CALLER` assertions cover
only the two git hooks) and a regenerated
`internal/scaffold/testdata/golden/.claude/settings.json`.

**Option 2 — a `PROMPT.md` contract line only**, leaving the
SessionStart template unmarked. Consequence: near-zero code cost, but
leaves the single highest-volume unmarked source (the SessionStart
`prime`, generated code no operator chooses to run) unfixed, since a
contract line cannot make a generated artifact export a variable it does
not export; nothing enforces it (no test, no fixture change).

### Verdict

OPEN (main loop): whether the SessionStart command's export uses an
inline env-prefix suited to one `sh -c '...'` line, or the "assignment
on the line after the shebang" convention the scaffold test already
enforces for the multi-line git hooks — the direction itself (mark the
SessionStart hook, and add the `PROMPT.md` line) is not a value
trade-off: option 2 alone leaves the confound the evidence names
unfixed, and no ADR or ruling stands against widening the marker, so
only the export's exact syntax is left to settle.

---

## 3. Help marker (#322)

### What the journal does today

`dispatch()` (`internal/cli/dispatch.go:149-187`) fills the record as
resolution proceeds: `rec.Verb = verb.Name` at line 161, `rec.Sub =
sub.Name` at line 166. Three distinct sites can serve a help page and
return early with `done=true, err=nil`, each stopping `dispatch` at a
different point:

1. `resolveSub` (`internal/cli/dispatch.go:505-526`): a two-level verb's
   `-h`/`--help`/`help` in the subverb slot writes the subverb index page
   and returns `sub=nil, done=true, err=nil` (lines 510-513) — `rec.Sub`
   is never set.
2. `splitPositionals` (`internal/cli/dispatch.go:532-550`): a help token
   in positional position returns `done=true, err=nil` (lines 541-543) —
   `rec.Verb` and `rec.Sub` are already set, but `rec.Positionals` is
   never set.
3. `parseFlags` (`internal/cli/dispatch.go:352-376`): `-h`/`--help`
   reaching the stdlib flag parser becomes `flag.ErrHelp` and returns
   `done=true, err=nil` (lines 355-357), or a help token among leftover
   args after `fs.Parse` is caught the same way (lines 368-370) — here
   `rec.Verb`, `rec.Sub` and `rec.Positionals` are already set, but
   `rec.Flags` is never set.

In every case `dispatch`'s caller returns `err == nil`, so the record
looks exactly like an ordinary successful bare-verb call: exit 0, no
flags, no help marker. The `HelpVerb` sentinel
(`internal/telemetry/record.go:42-44`, `"<help>"`) is set only inside
`resolveVerb`'s own branch (`internal/cli/dispatch.go:152`) for a
top-level `strk help` / `-h` / `--help` / `version` / `--version` token —
never for a help token served after a verb or subverb resolved.

### What the spec says today

`docs/v0-spec.md:2779-2781` names `cmd`'s field list — "verb, subverb,
positionals, flag names with their values, and `argv` only when the code
is `usage` or the verb is unknown" — with no mention of a help marker at
all. The dispatch package's own doc comment
(`internal/cli/dispatch.go:144-148`) states the intended rule most
precisely: "A help or version token in the verb slot ... is recorded as
`<help>` ... a help token served after a verb or subverb is recorded
under that verb." The code below that comment does not implement the
second half: a help token served after a verb is recorded as a plain
successful call under that verb, not marked as help at all.

### Why it is a problem

`docs/research/2026-09-14-journal-first-analysis.md` §4 finding 2
reports that verb-level `--help` is recorded exactly like a successful
bare call, that help can be inferred only for verbs whose real runs
always publish `state`, and names `dump`, `verify`, `load`, `prime`,
`state`, `stale`, `ready` and the `telemetry` subverbs as verbs whose
help is invisible even to that inference. §7 of the same document lists
this as one of what the analysis could not see until the fix lands.

### Options

**Option 1 — add a marker that keeps the verb** (e.g. `rec.Help bool`,
or the existing `<help>` sentinel value on a distinct field, set at each
early-return site). Consequence: preserves which verb's help was
requested, matching the doc comment's own stated target and the
catalogue's S-15/S-16 signatures, which need to know which verb's help
was read. Every `done=true, err=nil` return in the current dispatcher is
already, by construction, a served help page (`resolveVerb`'s own
`done=true` path always carries a non-nil `err` for the no-verb case),
so the marking predicate can live in one place — `dispatch`'s own return
path — rather than being threaded through three call sites.

**Option 2 — widen the `<help>` sentinel to cover verb/subverb-level
help too**, overwriting `rec.Verb` at each early-return. Consequence:
loses which verb's help was requested — the exact information #322's own
finding says is missing for seven verbs — collapsing it into one
undifferentiated bucket regresses rather than fixes the gap.

### Verdict

FORCED: the dispatch package's own already-committed doc comment
(`internal/cli/dispatch.go:144-148`) states that "a help token served
after a verb or subverb is recorded under that verb," which forecloses
option 2's collapse of the verb name, and the S-15/S-16 catalogue
signatures need exactly the information option 2 would destroy.

---

## 4. A read/write marker that covers `load`

### What the journal does today

No general "did this invocation write" field exists.
`internal/telemetry/record.go:82-101`'s `Record` struct has no such
field; the closest proxies are `Rows` (an int, `RowsAbsent` sentinel)
and `Touched` (an id list, omitted when empty). The one thing that looks
like a write marker, `cli.Help.Writes`
(`internal/cli/cli.go:117-128`, `WritesYes`/`WritesNo`), is a static,
per-sub, registration-time declaration used only to render the help
page's "writes: yes/no" line — it is never read by `internal/telemetry`
and never reaches the journal record. `load`'s sub declares
`Writes: cli.WritesYes, What: "the local database, rebuilt from the
tracked dump"` (`internal/load/verb.go:53-54`).

What `load` actually does (`internal/load/verb.go:81-135`): it always
rebuilds `db.sqlite` from the tracked dump (an unconditional local
write, `internal/load/verb.go:111-115`), then calls `convert(ctx)` =
`ConvertSkipMarker` (`internal/verb/gate.go:104-141`), which is a no-op
when no gate-skip marker is pending and otherwise opens `db.sqlite`
again and commits one `gate-skip` events row through `mutateInTx`
(`internal/verb/pipeline.go:236-263`). `mutateInTx`'s commit path calls
`publishTouched(events)` (`internal/verb/pipeline.go:265`,
`internal/verb/telemetry.go:331-349`), which calls
`telemetry.PublishTouched(ids)` only when `len(ids) > 0` — so `load`'s
`result.touched` is populated only on the conditional marker-conversion
branch, never on a plain rebuild. `publishSnapshot` (the `state` group,
`internal/verb/telemetry.go:287`) is called only from `Write()`
(`internal/verb/pipeline.go:212`); `load`'s own `ConvertSkipMarker` call
goes through `mutateInTx` directly, bypassing `Write()` entirely, so
`load` never publishes a `state` group at all. Net effect: a `load`
invocation is structurally indistinguishable from a pure reader, even
though it always rewrites `db.sqlite` on disk.

`criteria check` shows the identical static-vs-actual shape: its help
declares `Writes: cli.WritesYes` (`internal/verb/help_criteria.go:39-42`)
but its own note states "On a CLOSED or DISSOLVED epic the commands
still run and nothing is recorded" — matching the `errReportOnly`
short-circuit in `internal/verb/pipeline.go:186-197`, which returns
before `publishSnapshot` is ever reached.

### What the spec says today

`docs/v0-spec.md:2781-2782` declares `result` as "exit, code, message,
row count, touched entity ids" — no wrote/read marker named anywhere in
§6.1. `.claude/rules/selftracked.md:9-17` is the closest normative
read/write taxonomy today: it names `criteria check` and `state` as the
two verbs that "read like readers and are not," and separately
enumerates the verbs that write "neither a tracker row nor a tracked
file" (`list`, `show`, `log`, `prime`, `ready`, `stale`, `verify`, `rel
tree`, `rel cycles`, `epic list`, `epic show`, `paths ls`, `config ls`).
`load` is named in neither list.

### Why it is a problem

`docs/research/2026-09-14-journal-logging-problems.md` §3 item 2 states
that every signature needing "was this a write" derives it today from
the read-verb list in `.claude/rules/selftracked.md` — a second,
hand-kept home of a fact the code already knows — and that `load`
mutates the database through neither `Write` nor `Read`, so the marker
is not free to thread. `docs/research/2026-09-03-intended-use-signatures.md:482-491`
(signature S-21, predating both tracker tasks) already specifies the
field the design intended: "an outcome field saying whether the run
wrote (the terminal/non-terminal distinction is known inside the verb)"
— a per-invocation actual-occurrence signal, not a static per-sub
declaration, named specifically because `criteria check` "reads like a
reader and writes."

### Options

**Option 1 — a boolean tied to actual committed history** (events
committed this invocation), matching S-21's "wrote-flag outcome" and
naturally available at the existing `mutateInTx` commit site
(`internal/verb/pipeline.go:236-263`). Consequence for `load`:
`wrote=false` on an ordinary rebuild-only `load` (no marker pending,
`ConvertSkipMarker` returns before ever calling `mutateInTx`),
`wrote=true` only when a gate-skip marker converts — treating the
always-happening `db.sqlite` rebuild as not a "write" for journal
purposes, since it reconstructs local state from what the tracked dump
already states rather than adding a new tracker fact. `errReportOnly`
(`internal/verb/pipeline.go:186-197`) short-circuits before commit, so
it correctly never sets `wrote=true` for a report-only `criteria check`
run either.

**Option 2 — surface the existing static `cli.Help.Writes` declaration**
into the journal directly (`sub.Help.Writes == cli.WritesYes`, already
resolved at dispatch time, no new publish channel). Consequence for
`load`: always `wrote=true`, identical on every invocation regardless of
whether a marker converted — reproducing for `load` the exact
known-inadequate signal `criteria check`'s own help text already admits
overclaiming ("nothing is recorded" on a terminal epic despite
`Writes: cli.WritesYes`).

### Verdict

OPEN (main loop): what "wrote" means for load, ruled here — the record
carries the two axes the project's own rule text already uses, not one
boolean. `.claude/rules/selftracked.md:13-14` distinguishes writing a
tracker row from writing a tracked file, and lists the verbs that do
neither. A single boolean cannot express `load`, which rebuilds the
local database on every run (a tracked-file write, always true) and
records a tracker row only when it converts a pending skip marker (true
only on that branch). The ruling: the record carries one field per axis
— a rebuilt-`db.sqlite` flag and a recorded-tracker-row flag — so `load`
is truthful on both, matching the two axes `.claude/rules/selftracked.md:13-14`
already distinguishes rather than collapsing them into the single
field S-21 asked for.

---

## 5. Typed touched ids

### What the journal does today

`internal/telemetry/record.go:100` declares `Touched []string`;
`resultGroup()` (`internal/telemetry/record.go:245-256`) emits it as a
bare string array, only when non-empty, no type tag.
`internal/verb/telemetry.go:331-349` (`publishTouched`) builds the id
list from committed `Event.Entity` strings, deduplicated.
`internal/verb/pipeline.go`'s `Event{Entity, Event, Detail}` has `Entity`
as a bare string with no type field. Six distinct classes of `Entity`
string are produced today, verified by reading each producer:

1. Tasks: `ref.TaskRef(id)` → `"#NN"` (`internal/ref/ref.go:192-195`).
2. Epics: `epicPrefix + slug` → `"epic:SLUG"`
   (`internal/verb/tasks.go:48` defines `epicPrefix = "epic:"`).
3. Stories: `storyEntity(slug, sid)` → `"epic:SLUG/SID"`
   (`internal/verb/stories.go:114`).
4. Path-dictionary tokens, unprefixed: `dictToken(class, scope)` → `class`
   or `class@scope` (`internal/verb/dict.go:174-178`).
5. Config keys, unprefixed, the key verbatim
   (`internal/verb/dict.go:806-811`, a deliberate carve-out per task #106).
6. The literal marker `"skip-pending"`
   (`internal/skipmarker/skipmarker.go:27`, used at
   `internal/verb/gate.go:95`) — a gate-skip marker, not a task/epic/
   story/artifact entity.

An artifact link/unlink event's `Entity` is the task or epic it targets,
not the artifact's own id (`internal/verb/artifacts.go:274`) — artifacts
are not their own touched-id producer at all.

### What the spec says today

`docs/v0-spec.md:2781-2782`: `result` carries "touched entity ids" —
untyped, matching the as-built shape exactly. No type vocabulary is
named anywhere in §6.1.

### Why it is a problem

`docs/research/2026-09-14-journal-logging-problems.md` §3 item 3 names
the same five (task/epic/story/dict-token/config-key) producers listed
above and the collision risk: "Epic slugs have no shape check, so a
config key and a slug can be string-identical."
`docs/research/2026-09-14-journal-first-analysis.md` §3 records that the
original design study named `touched[{t,id}]` — an array of typed
objects — and that the as-built shape shipped bare id strings with "no
entity type," a dropped intent rather than a ratified simplification.
`publishTouched`'s own doc comment
(`internal/verb/telemetry.go:331-335`) argues the untyped choice was
deliberate at implementation time: "the ids are already in §4 spelling
there, so the journal gains the entity join without a second vocabulary
for it" — evidence the current shape was a stance, not an oversight,
which this item now proposes to reverse.

### Options

**(A) A structural type field** (`Touched []TouchedID{Type, ID string}`,
or a parallel classification at the `publishTouched` boundary).
Consequence: every `Event{Entity: ...}` call site is a candidate for
classification, or the classification can be centralised inside
`publishTouched` by pattern-matching existing prefixes (`#` → task,
`epic:.../...` → story, `epic:...` → epic); dict tokens, config keys and
the `skip-pending` marker still need an explicit classification decision
either way, since none maps cleanly onto task/epic/story/artifact. No
committed test asserts `touched`'s element shape today, so a new test
would need authoring regardless of which option is chosen.

**(B) A prefix convention on the existing string** (e.g. `"task:#42"`).
Consequence: smaller code change (`Touched []string` unchanged,
`resultGroup` untouched), but a reader must parse a compound string
rather than read a typed field before it can join — the opposite of the
loader design's own stated reason for normalising array fields into
child tables in the first place
(`docs/research/2026-09-03-journal-schema-and-loader.md:484-485`: "an
LLM writes a JOIN far more reliably than a JSON-path expression").

### Verdict

OPEN (main loop): the two classes the design study's vocabulary does not
name, ruled here — a config key gets its own type, the skip marker is
not an entity. The study fixes a closed vocabulary for the entry type,
`t` in `task|story|epic|criterion|path|link|artifact`
(`docs/research/2026-09-03-journal-schema-and-loader.md:260`), while the
code today produces classes beyond it, among them a configuration key and
the pending-skip marker. The field exists for entity-level joins (same
source): a configuration key is a row of the tracker's own meta table and
takes its own type in the vocabulary; the pending-skip marker is a file
flag, not a tracker entity, and stays out of `touched` entirely.

---

## 6. A bound on `cmd.argv` (#328)

### What the journal does today

`internal/cli/dispatch.go:68` (`rec.Argv = args`) stores the whole,
unclipped argv slice at the very start of `Run`, before any
classification. `cmdGroup()` (`internal/telemetry/record.go:227-238`)
is the serialization gate: it appends `slog.Any("argv", nonNil(r.Argv))`
only when `r.Code == CodeUsage || r.Verb == UnknownVerb` — implementing
the conditional-inclusion half correctly — but nothing between the
assignment and the serialization ever clips a token. A per-token clip
already exists in the same package:
`internal/cli/dispatch.go:26-36` (`tokenClip = 40`, `func clip(s
string) string`, rune-safe, "…"-suffixed), used at the refusal-message
echo sites the dispatcher's other functions construct — never applied to
`rec.Argv`. `internal/cli/argv_clip_test.go`
(`TestDispatcherClipsEveryArgvEcho`) proves the clip is wired for four
named refusal-message echo sites; it does not cover `rec.Argv`,
confirming the journal path is a distinct, unclipped route.

### What the spec says today

`docs/v0-spec.md:2779-2781`: `cmd` carries "verb, subverb, positionals,
flag names with their values, and `argv` only when the code is `usage`
or the verb is unknown" — the conditional-inclusion rule only, no bound,
no clip, no length limit anywhere in that sentence or its surrounding
paragraph. The two existing bounded-text precedents in that same span —
the hint bound (`docs/v0-spec.md:2600-2604`, at most 120 bytes) and the
message render bound (`docs/v0-spec.md:2611-2613`, pointing at §11.1) —
both bound derived, printed text, not the stored `argv` array; neither
covers `cmd.argv`.

### Why it is a problem

`docs/research/2026-09-03-journal-schema-and-loader.md:844-854`
("**J-2. Is `argv` recorded on usage errors?**") records the design
study's recommendation: "Options: (α) record `cmd.argv` clipped to 40
runes/token whenever `code=="usage"` or the verb is unknown; (β) never.
Recommendation: (α)... it reuses the existing `clip` at
`internal/cli/dispatch.go:24`."
`openspec/changes/the-binary-keeps-a-journal-of-every-invocation/proposal.md:26-29`
ratifies it: "The five forks were accepted as recommended … **J-2** `argv`
on usage errors and unknown verbs." The code as shipped implements J-2's
conditional-inclusion half but never calls `clip` on `rec.Argv`.
`docs/research/2026-09-14-journal-logging-problems.md` §4 item 2
independently reaches the same finding eleven days later: "There is none
on recorded flags, positionals or argv. The only clip is used for
refusal-message text... A refused invocation with a huge value is
recorded whole."

### Options

**(α) Apply the existing `clip` to each `rec.Argv` token**, either at
the source (`internal/cli/dispatch.go:68`) or at serialization
(`internal/telemetry/record.go:234`). Consequence: trivial, reuses the
already-accepted J-2 recommendation; `internal/telemetry` does not
currently import `internal/cli`, so cloning `clip`/`tokenClip` locally
(as `internal/cli/dispatch.go`'s own comment already explains for why
its constant is declared rather than imported from `internal/verb`)
avoids inverting the package graph. `internal/telemetry/telemetry_test.go`'s
`TestArgvRidesOnlyShapeViolations` (starting line 173) currently asserts
only argv's presence, not its per-token length, and would need a sibling
assertion.

**(β) Never record argv.** This is J-2's rejected alternative, not a
live option: the recorded recommendation was (α), and neither
`docs/research/2026-09-14-journal-logging-problems.md` nor task #328
reopens J-2 itself — both treat the missing clip as a defect against an
already-accepted ruling, not as a reason to revisit it.

### Verdict

FORCED: task #328's missing clip is exactly J-2's already-accepted
recommendation (recommended at
`docs/research/2026-09-03-journal-schema-and-loader.md:844-854`, ratified
at `openspec/changes/the-binary-keeps-a-journal-of-every-invocation/proposal.md:26-29`),
which the code today implements only the conditional-inclusion half of
and has never implemented the clip half of — this completes an existing
ruling rather than opening a new one; only where in the call path to
apply `clip` is left as an implementation detail.

---

## Summary

| # | Item | Verdict |
|---|---|---|
| 1 | Shape version field | OPEN (main loop): the field's name and placement, ruled here — a top-level scalar carrying a name that cannot be read as the database's schema version |
| 2 | Caller marker (#321) | OPEN (main loop): SessionStart export syntax; the fix's direction is not a value trade-off |
| 3 | Help marker (#322) | FORCED: the dispatch package's own doc comment forecloses collapsing the verb name |
| 4 | Read/write marker for `load` | OPEN (main loop): what "wrote" means for load, ruled here — the record carries the two axes the project's own rule text already uses, not one boolean |
| 5 | Typed touched ids | OPEN (main loop): the two classes the design study's vocabulary does not name, ruled here — a config key gets its own type, the skip marker is not an entity |
| 6 | Argv bound (#328) | FORCED: completes owner ruling J-2's unimplemented clip half |
