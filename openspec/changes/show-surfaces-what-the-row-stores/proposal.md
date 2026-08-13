# Change: `show` surfaces what the row stores

Target: `docs/v0-spec.md` §6.2's `show` row (`docs/v0-spec.md:1371`), which
states the artifact lookups in both directions and, for a story, the
episodes — and is silent on four columns the schema fills and no reader
prints. Code at application time: `internal/verb/tasks.go` — `scanTask`'s
SELECT (`internal/verb/tasks.go:136-154`), `showTask`'s two render arms
(`:308-342`), and `showStory`'s SELECT and two render arms (`:429-478`).
Riders at application time: `docs/v0-test-design.md` §8.2 (heading
`docs/v0-test-design.md:2846`, the `show` rows `:2857-2861`), which gains
the new `TC-OBS` rows and recomputes §13's counts by script;
`docs/v0-entity-state-reference.md` §9's `show <ref>` row
(`docs/v0-entity-state-reference.md:3406`), whose "what it exposes" cell
enumerates the surface, and §9.1's reading rule that DoD text is "fetched
per entity via `show`/`log`" (`:3432`), which this landing makes true.

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql` or to the spec's §5 DDL block.** No new verb, no
new flag, no new query on either arm — both halves are columns added to a
SELECT that already runs. **No write door changes**: not `set-status
--dup-of`, not `edit --dod/--consumes/--produces`, not `import`. Revision
bump: the next free number at application time (3.85 is current at
drafting, `docs/v0-spec.md:13`).

Status: **accepted** · two owner rulings, user-signed 2026-08-13 and
recorded verbatim in each task's `status_note` — **#30** (`show` does not
surface a DUPLICATE task's canonical; the ruling takes shape (a)) and
**#42** (`show` on a story omits `dod`/`consumes`/`produces`) — the owner
directing in both that they be bundled as **one read-surface amendment** ·
both raised 2026-07-25 (`events` rows 126 and 142, read from the tracked
dump) · review tier FULL (plan §5, D-EP7 — mandatory for anything touching
the spec) · **applied rev 3.86 spec-side** (§6.2's `show` row) on
2026-08-13, with `docs/v0-entity-state-reference.md` rev 17 and
`docs/v0-test-design.md` rev 30 riding along; **code applied 2026-08-13** —
the `dup_of` column on the task arm, the three story columns on the story
arm, both render modes, and the eight test shapes below. The ruling for #42
states the code lands after ratification, and it landed in the same pass.

Every line citation in the body is a **drafting-time** one, true against
commit `baa54d0`; this landing moved some of them, and the landed locations
are named in the two application addenda at the end.

## Why

The two halves are one shape, and it is the shape amendment
`show-verbs-print-linked-artifacts` (task #18) was written for: a fact the
write side guards, that the read side cannot see. That proposal's sentence
applies here without alteration — "the write half is guarded three ways.
The read half did not exist" — and it settled the same question the same
way: amend §6.2's `show` row first, land the code after.

### The DUPLICATE half (#30)

`tasks.dup_of` is the one fact the DUPLICATE status exists to record, and
the schema makes it mandatory: `CHECK ((status = 'DUPLICATE') = (dup_of IS
NOT NULL))` (`internal/schema/ddl.sql:80`). Three more gates guard the
write, each at its own layer: **no self-reference**, a schema CHECK
(`:82`); **no chain**, refused by `set-status` and re-checked by R7, which
the DDL states in a comment rather than in a constraint (`:85-86`); and a
**backward-only target** so the dump rebuilds, a verb-body refusal
(`internal/verb/tasks.go:888-899`). R7 then cross-checks the column against
the `duplicates` link one-to-one (`internal/rules/rules.go:121-154`).

No reader prints it. `scanTask`'s SELECT is `id, title, status,
status_note, parked, COALESCE(epic, '')`
(`internal/verb/tasks.go:142-144`) — the column is not in it, so neither
render arm can carry it (`:321-325` for `--json`, `:327-337` for text).
Across every non-test Go file the only statements naming `dup_of` are the
serializer's column list (`internal/dump/serialize.go:61`), the load
parser's (`internal/load/parse.go:42`), the write doors in
`internal/verb/tasks.go` and `internal/verb/import_insert.go`, and R7.
`rel tree` renders the relationship, but from the **link table** — its
query is the generic `SELECT type, '#' || to_task, note FROM task_links`
(`internal/verb/relations.go:283`) — so it reads the other member of the
pair R7 compares. The tracked dump is the only place the column itself is
legible.

That is the ruling's stated ground for shape (a): a `show` that reads
`tasks.dup_of` directly is an **independent second reader** beside `rel
tree`, and the two would visibly disagree if the invariant R7 watches were
ever broken by a raw write. It also costs nothing — one more column in a
SELECT already issued.

### The story half (#42)

`dod`, `consumes` and `produces` are three columns of `stories`
(`internal/schema/ddl.sql:118-119`), written by `edit
--dod/--consumes/--produces` and by `import`. `showStory` selects `title,
status` (`internal/verb/tasks.go:431-432`); `epic show`'s stories section
selects `id || ' [' || status || '] ' || title`
(`internal/verb/epics.go:310`). Across every non-test Go file the only
`SELECT` naming the three columns is `editStory`'s — a **write** verb
(`internal/verb/tasks.go:1360-1362`).

The events trail is not a substitute. The `edit` event records `dod:
old→new` with **both operands clipped at 40 runes** (`bounded`,
`internal/verb/tasks.go:1072`, `:1088-1094`) — deliberately, because
"events carry pointers, not archives" (`:1067-1071`). Measured against
this repository's own tracked dump: **32 of 53 story rows carry a
non-empty `dod`, and all 32 are longer than 40 characters** (max 2082), so
for every real DoD in the tracker the `log` rendering is a stub and the
dump is the sole readback. `consumes` is non-empty on 26 rows,
`produces` on 27.

The specification already assumes otherwise. §11.1 excludes DoD text from
`prime` precisely because it is fetchable elsewhere — "Note/verdict/
reason/DoD text never rides in `prime` (**fetched per entity via
`show`/`log`**)" (`docs/v0-spec.md:2399-2400`), restated as a reading rule
in the reference (`docs/v0-entity-state-reference.md:3432`). Neither route
delivers: `show` omits the field and `log` clips it. This amendment is
what makes §11.1's stated remedy true rather than nominal.

The field is also governance-load-bearing since S10: the execution plan
transfers the §3 re-walk duty to an amendment's applier "as part of the
same story's DoD" (`docs/v0-execution-plan.md:395-396`). A field that
decides when a story may close is one the tracker that owns it cannot
print.

## What changes

### §6.2 — the `show` row states what a task and a story carry

The row today names the artifact lookups in both directions and ends
"stories show episodes". Proposed wording, appended to that cell:

> A task in status **DUPLICATE** also names its canonical, in text and
> `--json`; a task that is not a duplicate prints no such field and carries
> no such key (amendment `show-surfaces-what-the-row-stores`). It is read
> from `tasks.dup_of` directly, so `show` is a **second, independent
> reader** of the column beside `rel tree`'s reading of the `duplicates`
> link R7 pairs it with. A **story** reference also prints `dod`,
> `consumes` and `produces` **when non-empty**, in text and `--json`, an
> empty field printing no line and carrying no key: §11.1 already names
> `show` as where DoD text is fetched per entity, the `edit` event clips
> both operands at 40 runes (§5.9), and no other reader prints these
> columns at all, so without this the tracked dump is their only readback.
> None of the four is clipped — §11.1's render bound governs the channels
> that render **automatically and in aggregate** (`prime`, `STATE.md`, and
> every message quoting a stored value), whereas `show` renders one entity
> on explicit request and is where §11.1 says DoD text is fetched per
> entity.

### The output contract — text

**Task arm.** The headline gains one inline token, `dup-of:#NN`, in the
same position and form the two existing qualifier tokens occupy —
`epic:SLUG` and `parked:REASON` (`internal/verb/tasks.go:327-333`).
Proposed placement: after the epic token, before `parked`:

    #2 the duplicate [DUPLICATE] dup-of:#1
      note: dup of #1

The relative order of `dup-of` and `parked` is **unobservable**: `CHECK
(parked = '' OR status IN ('OPEN','NEEDS-TRIAGE'))`
(`internal/schema/ddl.sql:83`) makes a parked DUPLICATE impossible, so the
two tokens can never appear together. It is stated for the code's reader,
not for the output's.

**Story arm.** Three indented lines between the headline and the episode
list, in the schema's own column order, each in the `  LABEL: VALUE` form
`showTask` uses for the note (`internal/verb/tasks.go:335`) and `epic
show` for its sections (`internal/verb/epics.go:353`):

    epic:demo/S1 [PLANNED] the first story
      dod: $ go test ./... && make gates
      consumes: docs/v0-spec.md §6.2
      produces: internal/verb/tasks.go show branch
      1 2026-08-13 IN-PROGRESS  started

**Above** the episodes, not below: the episode list grows without bound
over a story's life, and a field printed after it walks off the screen at
exactly the age when the story is worth reading. An absent field prints no
line at all — three empty fields render today's output byte-for-byte.

### The output contract — JSON

**Field names.** `dup_of`, `dod`, `consumes`, `produces` — the columns'
own spellings. Each is already the spelling on every other door: the
serializer's column list (`internal/dump/serialize.go:61`), the load
parser's (`internal/load/parse.go:42`), and the import corpus's fields on
both readers (`internal/verb/import.go:137-139`, `:148`;
`internal/verb/import_mdtable.go:438-439`). One name per fact, across the
whole surface.

**The `dup_of` value is the `"#NN"` ref string, not the integer.** This is
not a choice: §4 states "JSON output always renders tasks as `\"#14\"`"
(`docs/v0-spec.md:731`), restated as a reading rule
(`docs/v0-entity-state-reference.md:3433`), and `show`'s own `ref` key
already carries that form (measured below). The import corpus's integer
`dup_of` is an **input** field and does not govern output.

**Absent, not empty.** The ruling says "absent for non-duplicates" and
"when non-empty". That shape is a **design choice**, stated as one: it
sits well with §6.1's "**mirror the verb's text output**"
(`docs/v0-spec.md:1216`) — the text prints no line, so the document carries
no key — but §6.1 does not *derive* it, because on a literal reading of
that clause `showTask`'s existing document already diverges (the three
always-present empty keys declared below), and the omitempty precedents
that do support the shape live in other structs. The choice is the
ruling's wording, made consistent with those precedents and despite the
local divergence, not a consequence read out of §6.1. §6.1's neighbouring
clause — "empty collections as empty arrays, never `null`" (`:1218`) —
does **not** reach these four: it governs collections, and all four are
scalars. The precedent is already in these
files: `taskRow`'s `omitempty` on `note`/`parked`/`epic`
(`internal/verb/tasks.go:130-132`), which `list` emits; `logEvent.Detail`
(`internal/verb/relations.go:427`); and the episode struct's
`commits`/`note` (`internal/verb/tasks.go:451-452`).

**One local divergence, declared.** `showTask`'s document today carries
`note`, `parked` and `epic` as **always-present** keys even when empty —
the map is built literally (`internal/verb/tasks.go:321-325`) and bypasses
`taskRow`'s tags, measured below. `dup_of` joins that map as a
**conditional** key, which is what the ruling requires. The three existing
always-present keys are **not** changed here; making them conditional
would be a change to a shipped shape with its own consumers and is not
this amendment's subject.

Proposed documents:

    show '#2' --json  → {"artifacts":[],"dup_of":"#1","epic":"","note":"dup of #1",
                         "parked":"","ref":"#2","status":"DUPLICATE","title":"the duplicate"}
    show '#1' --json  → (no dup_of key)
    show 'epic:demo/S1' --json
                      → {"consumes":"…","dod":"…","epic":"demo","episodes":[],
                         "produces":"…","status":"PLANNED","story":"S1","title":"…"}

### The render bound: these fields do not clip

Three grounds, in descending weight.

**First, §11.1 promises this surface by name.** Its exclusion of DoD text
from `prime` is a redirection, not a deletion: the text "never rides in
`prime` (fetched per entity via `show`/`log`)"
(`docs/v0-spec.md:2399-2400`). A clipping `show` would leave that promise
as nominal as it is today — the redirect names two routes, and a clipped
`show` beside a 40-rune `log` would send the reader to no complete route
at all. This amendment exists to make the sentence true; clipping would
make it true in name only.

**Second, `show` is a pull surface, not a pushed one.** §11.1's bound sits
on three sinks and names them: `prime` (payload and digest), the generated
`STATE.md` including its Recent-activity section, and every message
quoting a stored value (`docs/v0-spec.md:2404-2406`). What those three
share is not that they render stored values — it is that they render them
**automatically and in aggregate**: `prime` fires unasked at session start
across every active entity, `STATE.md` regenerates on every write. `show`
renders **one** entity, only when a reader types its ref, and reading that
entity's stored value is the whole of the command's purpose. It is none of
the three sinks, and that is a distinction the section draws, not an
omission it left.

**Third, §11.1's two reasons are engaged, not elided.** The section says
the bound sits on the sink "for two reasons that are separately
sufficient": (a) "§4's identifier bound alone is measurably insufficient —
a lawful 18-rune slug carrying a 500 KB `goal` floods the same channel,
and `epics_active[]` is uncapped by §2"; (b) "only a sink bound covers the
values §8.5 seated that no write door ever saw"
(`docs/v0-spec.md:2415-2420`). **Both are true of these fields, and both
are conceded**: no write door bounds their length, and `load` seats values
no door ever saw — the mechanics are stated as an accepted consequence
below rather than argued away. What they establish is why the **aggregate**
channels clip: there, one lawful row's unbounded prose floods a payload
every session pays for, and its author may never see it. Neither reason
reaches a surface where the flood is one entity wide, lands on the stdout
of the reader who asked for it, and stops when that reader stops asking.

Offered as a supporting analogy and not as a citation of this surface:
§11.1's own cost paragraph already leaves a read verb unbounded on the
same logic — "a goal past 1024 runes reaches the session truncated, and
its full text is one `epic show` away" (`docs/v0-spec.md:2423-2424`). That
sentence names `epic show`, whose headline prints an epic's `goal`
(`printEpicHeadline`, `internal/verb/tasks.go:379-381`) — not the two arms
this amendment touches. It shows the pattern is already in the
specification; it does not state the rule for `show`.

Which tier **would** apply if `show` were a sink, stated so the applier
does not have to reason it out: `dod`, `consumes` and `produces` are
**prose-class** — free text by authoring role, not §4 identifiers — so
1024 runes (`docs/v0-spec.md:2407-2408`). `dup_of` is in **no** tier: it
is an int64 foreign key rendered as a `#NN` token whose length is the id's,
and no bound is applicable to it at all.

The measured cost of the wrong answer, against this repository's tracked
dump: 6 of the 32 non-empty DoDs exceed 1024 characters (max 2082), so a
prose-class clip would truncate 6 of the 32 values the change exists to
make readable — while `consumes` (max 301) and `produces` (max 322) would
never reach the bound, making it pure risk with no benefit on two of the
three fields.

It is also what the verb already does with its neighbours: `showTask`
prints `status_note` unclipped (`internal/verb/tasks.go:334-336`) and
`printEpicHeadline` prints `goal` unclipped (`:379-381`). Clipping three
new fields on a verb that clips none of its existing ones would be a new
asymmetry, not a consistency.

## Test obligations

Rows land in `docs/v0-test-design.md` §8.2 (`docs/v0-test-design.md:2846`),
where the `show` cases live. `TC-OBS-112` is the next free id at drafting
(the maximum is `TC-OBS-111`); §1's rule is one row per case, so each shape
is its own row, and §13's counts are recomputed by
`scripts/check-test-design.py`, **never by hand**.

1. **The DUPLICATE prints its canonical**, text and `--json`, the JSON
   value being the `"#NN"` string form §4 fixes and not the integer.
2. **The negative control**: a task in any non-DUPLICATE status → no
   `dup-of` token in text, **no `dup_of` key** in `--json`. Without it the
   suite cannot tell a correct conditional from an unconditional one.
3. **The field disappears on `reopen`**: `reopen` clears `dup_of`
   (`internal/verb/tasks.go:959`), so the following `show` loses the token
   and the key. Its absence is as contractual as its presence, and this is
   the only path that produces it.
4. **A story with all three fields** → three lines in the stated order and
   three keys, text and `--json`.
5. **A story with one field only** — the live shape (32 rows carry `dod`,
   26 `consumes`, 27 `produces`, so rows exist with one and not another) →
   exactly one line and exactly one key; the other two **absent**, not
   present-and-empty.
6. **A story with none** — what a bare `story add` writes (measured) → no
   lines, no keys, and the episodes still render. This is the row that
   proves the change is byte-invisible on the common path.
7. **The value is not clipped**: a `dod` longer than 1024 runes → `show`
   emits it whole in both modes. Assert on the full length, never on a
   prefix, and assert the absence of the `…` marker §11.1's clip appends.
   This is the row that pins §11.1's non-application to this surface.
8. **Placement**: with episodes present, the three field lines precede the
   episode lines.
9. **Existing rows that must stay green and are NOT rewritten**:
   `TC-OBS-13`–`TC-OBS-17` (`docs/v0-test-design.md:2857-2861`), the
   `show` artifact and reverse-lookup cases. `TC-OBS-15` (`:2859`, "story
   ref → `show` lists its episodes") is the closest neighbour and must pass
   unchanged: the episodes still render, the new lines ride above them.
10. **Vehicle.** The #42 ruling names one e2e case. The precedent's own
    fixture is `test/e2e/testdata/TC-REG-16-show-epic-lists-its-artifacts.txtar`;
    the new files sit beside it, named for their lead `TC-OBS` ids. Whether
    the two halves share one file is unpinned (see below).

## What this change does NOT do

- **It does not touch `epic show`'s stories section**, which keeps printing
  `S1 [PLANNED] title` (`internal/verb/epics.go:310`). A listing names
  entities; the detail lives on `show <ref>` — the split `epic show`
  already keeps for its criteria and worklog sections.
- **It does not touch `list` or `ready`.** A DUPLICATE is visible there by
  status; its canonical is not, and the ruling scopes to `show`.
- **It adds no reverse direction.** `show` on a **canonical** task does not
  list the duplicates pointing at it. That is the shape the ruling did not
  take: it costs a second query on **every** `show <task>`, for an
  unbounded list `rel tree` already renders in both directions (measured
  below, inbound included).
- **It does not touch `prime` or `STATE.md`**, and does not relax §11.1's
  exclusion of DoD text from `prime` (`docs/v0-spec.md:2399-2400`). It
  makes that exclusion's stated remedy real; it does not widen the payload.
- **It does not touch `rel tree`, R7, or `task_links`**
  (`internal/rules/rules.go:121-154`). The new reader is a second,
  independent reader of `tasks.dup_of` — it is not a check, does not
  compare the two sources, and does not refuse on a disagreement. R7
  remains the detector.
- **It does not close the forward-pointing `dup_of` question.** The
  backward-only rule is a verb-body refusal
  (`internal/verb/tasks.go:888-899`); the schema's CHECKs cover only
  self-reference and the status pairing, so whether a forward-pointing row
  can be seated through `load` is untested — this round tested the missing
  target (refused by the foreign key) and the self-reference (refused by
  the CHECK), not that case. It is a data-integrity question for R7's
  neighbourhood, not a rendering one: `show` prints an opaque `#NN` token
  and performs no lookup, so its output is the same either way.
- **It does not touch `bounded`, `editPrefix`, or §11.1.** The `edit`
  event keeps clipping its operands at 40 runes
  (`internal/verb/tasks.go:1072`); the trail keeps carrying pointers. This
  change gives the pointer a destination.
- **It changes no refusal, no exit code and no JSON error shape.** `show`
  keeps exit 0 and its `not-found` refusals unchanged.
- **It does not change the generated agent contract.** The catalog states
  `show <ref>` bare with no field list
  (`internal/scaffold/templates/PROMPT.md:206`), so nothing there goes
  stale — checked, not assumed. No golden scaffold fixture regenerates.
- **No schema change and no schema-version bump.**

## Consequences accepted

- `show <task>` gains one column in a SELECT that already runs; `show
  epic:SLUG/SID` gains three. **No new query on either arm** — which is
  what disqualified the reverse direction and is worth stating as the cost
  actually paid.
- A `show epic:SLUG/SID` on a story with a 2082-character DoD prints 2082
  characters. That is the point of the change, and it is the posture `show
  <id>` already keeps for a task note.
- **The 2082 is measured, not enforced: `show` becomes an unbounded flood
  channel on request.** No length bound on `dod`, `consumes` or `produces`
  exists at any layer — not in the DDL (`TEXT NOT NULL DEFAULT ''`, no
  length `CHECK`, `internal/schema/ddl.sql:118-119`), not in `validateText`
  (UTF-8 and control-rune checks only, `internal/verb/pipeline.go:463-483`),
  and not in R17, which scans every column for §8.1's two rules — UTF-8
  validity and the control set — and sets a bound only on the columns §4
  gives one (`internal/rules/r17.go:30-34`); the three story columns carry
  no `ident` and therefore no length rule (`:94-101`). Prose is unbounded
  by design. Three doors seat it: `edit`, where the value is an argv token
  and the only ceiling is the platform's `ARG_MAX` (a 500,000-character
  `--dod` was accepted exit 0 in the round that reviewed this proposal);
  `import`, which reads a corpus file with no size ceiling at all
  (recorded as task **#187**, "import has no size bound: a corpus source
  can be read until memory exhaustion"); and `load`, whose parser applies
  no text-rule or length validation at all — it references `textrules`
  nowhere. After this amendment such a value reaches `show`'s stdout
  **whole**. Accepted on the pull-surface grounds
  above — one entity, on explicit request, into the terminal of the reader
  who asked — and bounded in blast radius by the fact that the aggregate
  channels stay clipped: §11.1's bound on `prime`, `STATE.md` and quoted
  values is untouched. The separate axis — payload size by row **count**
  rather than by value length — is task **#191**'s family and is not
  addressed here either.
- **Terminal-injection exposure: the new fields join `show`'s existing raw
  text render.** No render path in `internal/verb` escapes what it prints —
  `textrules.Escape` (`internal/textrules/textrules.go:146`) has no caller
  anywhere under `internal/verb` — its production callers are R17's
  finding renderer (via `Quote`, `internal/rules/r17.go:207,238`), never a
  `show` render path — so a control byte seated in a stored value
  reaches the terminal verbatim. This is today's behaviour for `note`,
  `title`, `status_note` and `goal`; the three story fields join it with
  larger, `load`-seedable prose. The window is post-`load`, pre-`verify`:
  R17 flags such a value, but `show` cannot — `internal/verb/tasks.go`
  does not import `internal/rules` at all, so neither render arm consults
  it. **This proposal does not patch escaping into the fields it adds** —
  escaping the three new prose fields inside a read-surface amendment would
  fork the text-render convention mid-class, leaving `note`, `title`,
  `status_note` and `goal` raw in the same output. (`dup_of` is outside
  the class: an int64 rendered as `#NN` carries no byte an author chose.)
  The defect is class-wide and is recorded as tracker task **#198**
  ("show's text mode renders stored prose raw: control bytes reach the
  terminal unescaped (class-wide, demonstrated)"), which is where the fix
  belongs — for all seven columns at once. The two modes are
  **asymmetric** until it lands: `--json` rides `encoding/json` via
  `cli.EmitJSON` (`internal/cli/cli.go:169-177`), which escapes the byte;
  text mode does not.
- A consumer parsing `show --json` against a **strict key set** (Go's
  `DisallowUnknownFields`, a JSON-schema validator) breaks the first time a
  new key appears. §6.1 does not freeze per-verb key sets — "the per-verb
  shapes are deliberately NOT enumerated here"
  (`docs/v0-spec.md:1220-1221`) — and the #18 precedent added `artifacts`
  to these same two documents under the same rule. Stated rather than
  absorbed.
- **Publication: nothing new is exposed, and the §14 warning is not
  weakened.** §14 already names `dod`, `consumes` and `produces` among the
  user-authored structured fields that "may contain local paths if written
  carelessly" and are published by `dump.sql`/`STATE.md` when the
  repository is public (`docs/v0-spec.md:2689-2692`); `dup_of` is a dump
  column (`internal/dump/serialize.go:61`). This moves values already
  permanent in git onto a local stdout — the disclosure surface is
  unchanged, and the operator now meets a carelessly written path one verb
  **earlier** than the dump diff, which is where noticing it helps.
- A future `redact` (deferred, §17 — `docs/v0-spec.md:2693`) gains three
  more render paths to consider. Named so it is not rediscovered.
- Two shipped outputs change shape for callers who assert on them: `show`
  on a DUPLICATE and `show` on a story with any of the three fields set.
  Any harness pinning today's exact lines is edited by this landing rather
  than left to fail.

## Choices this ruling does not pin

Listed so the applier does not read a drafting decision as a ruled one.
Each carries this proposal's recommendation; all are cheap to overturn
before the code lands.

1. **The text token's spelling on the task arm** — `dup-of:#1`
   (recommended: it is the form the ruling's "shape (a)" names, and the
   hyphen matches the `--dup-of` flag the reader types next) versus
   `dup_of:#1` (the column's spelling). The **JSON key is not this
   choice**: it is `dup_of` either way, so every door keeps one name.
2. **The token's position in the headline** — after `epic:SLUG`, before
   `parked` (recommended). Unobservable in practice, per the CHECK cited
   above; this only fixes the code's reading order.
3. **Whether the canonical's TITLE rides beside the ref**
   (`dup-of:#1 canonical one`). Recommended: **no**. It costs a second read
   of `tasks` on a path the change otherwise leaves query-free, and the ref
   is what the reader pastes into the next command.
4. **The three labels and their order** — `dod`, `consumes`, `produces`,
   labelled with their own names, in the schema's column order
   (recommended).
5. **Above or below the episodes** — above (recommended), for the reason
   in "What changes".
6. **Which predicate the task arm implements** — `dup_of IS NOT NULL`
   (recommended) rather than `status = 'DUPLICATE'`. The CHECK at
   `internal/schema/ddl.sql:80` makes the two conditions one, so they can
   only disagree on a row no verb wrote; testing the column means `show`
   reports the fact R7 watches rather than the status that is supposed to
   accompany it.
7. **The new `TC-OBS` ids.** `TC-OBS-112` onward at drafting; the applier
   takes the next free ids at application time and lets the script recount.
8. **One e2e file or two.** The ruling names "one e2e case" for the story
   half and gives the DUPLICATE half no vehicle. Recommended: **one file
   per half** — they need different fixtures (a second task plus a
   `set-status` for one; an epic, a story and an `edit` for the other), and
   a single file would interleave two unrelated setups.
9. **Whether `docs/v0-entity-state-reference.md` §9's `show <ref>` row is
   rewritten or appended to.** Recommended: appended — the existing cell's
   link-direction sentence stays true and this is an addition to what the
   surface exposes, not a correction of it.

## Evidence anchor

Measured 2026-08-13 against a binary built from this working tree at commit
`baa54d0`, in a throwaway tracker in a scratch directory outside this
repository. **No command in this transcript ran against this repository's
own `.selftracked/`**; the counts come from a read-only copy of the tracked
`dump.sql` loaded into a separate in-memory database.

Premise 1 — the DUPLICATE's canonical is invisible:

    $ selftracked create --title 'canonical one'   → #1
    $ selftracked create --title 'the duplicate'   → #2
    $ selftracked set-status 2 DUPLICATE --note 'dup of #1' --dup-of 1
    #2 NEEDS-TRIAGE -> DUPLICATE
    $ selftracked show '#2'
    #2 the duplicate [DUPLICATE]
      note: dup of #1
    $ selftracked show '#2' --json
    {"artifacts":[],"epic":"","note":"dup of #1","parked":"","ref":"#2",
     "status":"DUPLICATE","title":"the duplicate"}
    $ selftracked rel tree '#2'
    #2 duplicates #1
    $ selftracked rel tree '#1'
    #1 duplicates (inbound) #2

Neither arm carries the canonical; `rel tree` is the only verb that renders
the relationship, and it renders it from the link table. The `--json`
transcript is also the measurement behind "one local divergence, declared":
`epic`, `note` and `parked` are present as empty strings.

Premise 2 — a story's three fields are invisible:

    $ selftracked edit epic:demo/S1 --dod '$ go test ./... && make gates' \
        --consumes 'docs/v0-spec.md §6.2' --produces 'internal/verb/tasks.go show branch'
    epic:demo/S1 edited
    $ selftracked show epic:demo/S1
    epic:demo/S1 [PLANNED] the first story
    $ selftracked show epic:demo/S1 --json
    {"epic":"demo","episodes":[],"status":"PLANNED","story":"S1","title":"the first story"}
    $ selftracked epic show demo
    epic:demo [BACKLOG] a demo epic
      stories: S1 [PLANNED] the first story

And the trail is a stub once a real DoD is written — the second edit below
carries a 76-character value:

    $ selftracked log epic:demo/S1 --limit 1
    7 … edit dod: $ go test ./... && make gates→$ go test ./... && make gates && scripts…

Both premises reproduce. The bare `story add` control (`S2`, no edit) shows
the three fields are absent by default, so the change is invisible on it:

    $ selftracked show epic:demo/S2 --json
    {"epic":"demo","episodes":[],"status":"PLANNED","story":"S2","title":"second story"}

Counts from the tracked dump (`.selftracked/dump.sql` at commit `baa54d0`,
copied to a scratch directory and loaded into an in-memory database):

    stories 53 · dod non-empty 32 · consumes non-empty 26 · produces non-empty 27
    dod longer than 40 chars: 32 of 32 · longer than 1024: 6 · max 2082
    max consumes 301 · max produces 322 · neither exceeds 1024
    tasks with status DUPLICATE: 0 · dup_of non-null: 0

The last line is worth stating plainly: this repository's own tracker holds
**no** duplicate today, so the DUPLICATE half is a contract gap rather than
a live blind spot here — it is the story half that is degraded now, on 32
rows.

Code read this pass: `internal/verb/tasks.go` — `scanTask` (`:136-154`),
`showTask` (`:308-342`), `showStory` (`:429-478`), `taskRow`'s tags
(`:126-134`), `bounded`/`editPrefix` (`:1067-1094`), `editStory`'s SELECT
(`:1360-1362`), `reopen`'s clearing UPDATE (`:959`), `refuseForwardDupOf`
(`:888-899`); `internal/verb/epics.go` — `epicShowFull`'s sections
(`:307-355`); `internal/verb/relations.go` — `logVerb` (`:359-411`),
`logEvent` (`:423-428`), the `rel tree` query (`:283`);
`internal/rules/rules.go` — `r7` (`:121-154`); `internal/schema/ddl.sql` —
`tasks` (`:69-94`), `stories` (`:112-124`); `internal/dump/serialize.go`
(`:61`); `internal/load/parse.go` (`:42`); `internal/verb/import.go`
(`:137-139`, `:148`); `internal/verb/import_mdtable.go` (`:438-439`);
`internal/scaffold/templates/PROMPT.md` (`:200-207`).

## Application addendum (2026-08-13, spec-side application)

Recorded at application time, when the proposal's wording met the live
documents. Every judgment call the proposal did not pin is declared here.

1. **Revision 3.85 → 3.86**, the status line (`docs/v0-spec.md:13`) and the
   history entry (`:492`) both. The entry states the premise — four columns
   the schema fills with no reader, `rel tree` reading the link and not the
   column, the three story fields selected outside the tests only by the
   verb that writes them — what §6.2 now says on both halves, why none of
   the four clips, and the cost actually paid: no schema change, no new
   verb, no new flag, no new query on either arm.
2. **§6.2's wording landed verbatim, appended to the `show` cell**
   (`docs/v0-spec.md:1390`), after the `show-verbs-print-linked-artifacts`
   sentence the row already ends on. The proposal's markdown emphasis was
   kept as `**…**` rather than rendered as CAPS: §6.2's cells use `**…**`
   throughout, unlike §5.2's DDL comment block, where the sibling amendment
   had to capitalise.
3. **One sentence was ADDED beyond the proposal's quoted wording: the
   landed spellings** (same line, final sentence). The proposal fixes the
   output contract in its own body but leaves the spellings to the applier
   as unpinned choices 1, 2, 4 and 5 — and nothing else in the specification
   would then state them, while the neighbouring artifact clause in the same
   cell does state its render form (`class[@scope]:relpath (role)`). The
   sentence names the four: the `dup-of:#NN` token and its slot, the three
   `  LABEL: VALUE` lines in schema column order above the episodes, the
   four JSON key spellings, and `dup_of`'s `"#NN"` string value. It adds
   precision to the ruling, it does not change it; declared here because it
   is an addition to normative text the ruling did not quote.
4. **§11.1 is untouched** — not its bound, not its sink list, not its
   exclusion of DoD text from `prime` — as the proposal excludes. §5, §5.9,
   §6.1, §14 and §17 are untouched too, and so is `internal/schema/ddl.sql`.
5. **`docs/v0-entity-state-reference.md` rev 16 → 17, three places, and no
   entry opens or closes.** The `show <ref>` row of §9 (`:3420`) gains the
   four fields in its "what it exposes" cell — **appended**, unpinned
   choice 9 taken as recommended, the existing link-direction sentence
   staying true — and the "Ordering / caps" cell of the same row gains the
   two facts that belong there: the field lines ride above the episodes,
   and none of the four clips. §9.1's reading rule that this text is
   "fetched per entity via `show`/`log`" (`:3446`) records that the redirect
   only now delivers. The revision note is at `:302`. No `SS-n`/`T-n` id is
   added, removed or renumbered: this amendment answers no open question of
   that document's own, unlike the sibling that closed `SS-16`.
6. **`docs/v0-test-design.md` rev 29 → 30, eight rows added
   (`TC-OBS-112`–`TC-OBS-119`, `:2881`–`:2888`), none rewritten and none
   reclassified.** Eight rather than the proposal's ten obligations because
   obligation 9 asks that five existing rows stay green and NOT be
   rewritten — which is an instruction to the applier, not a case — and
   obligation 10 is the vehicle. Every other obligation is one row, §1's
   rule being one row per case. The rows sit immediately after `TC-OBS-17`,
   where the `show` cases live, and take the next free ids as unpinned
   choice 7 directs. §13's counts were recomputed by
   `scripts/check-test-design.py`, never by hand: 1681 cases, `TC-OBS`
   111 → 119, `contract` 1465 → 1473; `char` and `regression` unmoved. The
   revision-history entry is at `:387`.
7. **The generated agent contract was checked and deliberately not
   edited.** `internal/scaffold/templates/PROMPT.md:206` states `show
   <ref>` bare with no field list, and so do the two installed copies
   (`PROMPT.md:206`, `internal/scaffold/testdata/golden/PROMPT.md:206`) —
   grepped, not assumed. Nothing there goes stale and no golden fixture
   regenerates.

## Application addendum, code side (2026-08-13)

Each item is an implementation judgment the proposal did not pin.

1. **The task half is one column on the existing SELECT and one field on
   `taskRow`.** `scanTask`'s statement gains `dup_of`
   (`internal/verb/tasks.go:148-149`) and the field is **unexported**,
   `dupOf sql.NullInt64` (`:137`), alongside `renderID`: `taskRow`'s json
   tags are not the door this value leaves by — `show` builds its document
   literally and `list` has its own item struct (`:713`) — so an exported
   field with a tag would have implied a shape neither verb emits.
   `list`, `ready` and every other `scanTask` caller are unaffected: the
   scan target is new, the projection they read is not.
2. **Unpinned choices 1, 2, 3 and 6 taken as recommended.** The text token
   is `dup-of:#NN` (`:350-351`), placed after the epic token and before
   `parked`; no canonical title rides beside the ref; and the predicate is
   `t.dupOf.Valid` — the column, not `status = 'DUPLICATE'`. The comment at
   `:344-349` states the order fact for the code's reader, the two tokens
   being unable to co-occur.
3. **The JSON key is conditional on a map built literally** (`:326-337`).
   `dup_of` is added after the map literal rather than inside it, which is
   the only shape that yields absence; the three always-present empty keys
   `note`, `parked` and `epic` are **not** touched, as the proposal
   requires. The value is `ref.TaskRef(...)`, the `"#NN"` string.
4. **The story half's three fields go through one helper, `storyFields`
   (`:536`), returning `[][2]string`** — label and value, in the schema's
   column order, non-empty only. One filtered list drives both arms
   (`:466-482`), so the text lines and the JSON keys cannot drift into two
   different notions of "empty". The labels are plain string literals and
   not derived from the `--dod`/`--consumes`/`--produces` flag constants:
   the column name is what both the label and the key are, and deriving one
   spelling from another by slicing off `--` would have been a pun rather
   than a link.
5. **`showStory`'s episode drain was extracted to `storyEpisodes`
   (`:506`) and its local `episode` type raised to package scope as
   `storyEpisode` (`:493`).** This is a measured gate failure, not a
   preference: with the three fields inline `showStory` reached cyclomatic
   complexity 11 against the `cyclop` ceiling of 10 (`golangci-lint`,
   `internal/verb/tasks.go:451`). The extraction is behaviour-preserving —
   same query, same order, same empty-slice-never-nil posture — and the
   §6.1 comment that explains the posture moved with the code.
6. **The values are echoed UNCLIPPED and UNESCAPED**, as the proposal's
   render-bound section and its terminal-injection consequence both state.
   `internal/textrules` gains no caller here; task **#198** stays the home
   of the class-wide escaping fix, and patching escaping into three fields
   would have forked the text-render convention mid-class.
7. **Unpinned choice 8 taken as recommended: one e2e file per half.**
   `test/e2e/testdata/TC-OBS-112-show-names-a-duplicates-canonical.txtar`
   carries obligations 1–3 and
   `test/e2e/testdata/TC-OBS-115-show-prints-a-storys-stored-fields.txtar`
   carries 4–8; each is named for its lead id and lists the rest in its
   header. They need different fixtures — a second task and a `set-status`
   for one, an epic, four stories and three `edit`s for the other — and a
   single file would have interleaved two unrelated setups.
8. **One testscript command was added to the e2e harness: `repeat <envvar>
   <count> <unit>`** (`test/e2e/e2e_test.go:402`, registered at `:166`).
   Obligation 7 needs a `--dod` past 1024 runes, and a script line carrying
   1200 literal characters is what `metaline -repeat N` already exists to
   avoid on the dump side. The value travels through the environment
   because testscript expands an unquoted argument without resplitting it,
   so the whole repetition lands in one argv element. The no-clip
   assertions pin the **full** length rather than a prefix —
   `x{600}x{600}` under `^`/`$` anchors, Go's regexp capping a single
   repeat count at 1000 — and assert the absence of `textrules.ClipMark`.
9. **Obligation 9 was checked and its premise corrected.** `TC-OBS-13`–
   `TC-OBS-17` carry no implementation of their own — a grep for those ids
   across `internal/`, `test/` and every `.txtar` returns nothing but the
   new scenario's own prose mention, this being a phase-3 design whose
   phase-4 implementation is partial. What DOES assert today's `show`
   behaviour was re-run rather than assumed and is green: the task arm in
   `internal/cli/testdata/tasks-read.txtar:5-11`, the story arm in
   `test/e2e/testdata/TC-REG-03-story-titles-are-editable.txtar:27,38,54,62`
   and `test/e2e/testdata/commits-shape-is-gated-at-both-doors.txtar:62`,
   the epic arm in
   `test/e2e/testdata/TC-REG-16-show-epic-lists-its-artifacts.txtar`, the
   `--json` shape sweep in `test/jsonsweep/jsonsweep_test.go:71`, and the
   empty-episodes posture in `test/surface/surface_test.go:255-264`. None
   was edited: the byte-invisibility of the change on a story with no
   fields set and a task that is not a duplicate is what let them stand,
   and that invisibility is itself pinned by `TC-OBS-113` and `TC-OBS-117`.
10. **No schema change, no schema-version bump, no dump migrates**;
    `internal/schema/ddl.sql`, `internal/rules/rules.go`,
    `internal/verb/relations.go` and `internal/verb/epics.go` are
    untouched. The changed code is `internal/verb/tasks.go` and the e2e
    harness. `make gates` exits 0.
