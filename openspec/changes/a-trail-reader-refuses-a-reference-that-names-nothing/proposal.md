# Change: a trail reader refuses a reference that names nothing — `log <ref>` and `rel tree <id>` refuse `not-found`

Target: `docs/v0-spec.md` §6.2's `log` row (`docs/v0-spec.md:1825`, whose whole
description today is the four words "Events for one entity.") and its `rel` row
(`docs/v0-spec.md:1811`, which states the cycle and `relates` rules and says
nothing about the reference `rel tree` takes). Both rows gain a not-found
clause: a reference whose entity does not exist in its own owning table is
refused `not-found` at exit 1, the token §6.1 already carries and five doors
already print, rather than answered with an empty trail — or an empty edge
list — at exit 0. Revision bump: the **next free number at application time**
(3.101 is current at drafting, `docs/v0-spec.md:13`) — a sibling amendment is
in flight against the same document and may take the next number first, so the
applier assigns it and does not inherit a number written here.

Code and files at application time:

- `internal/verb/relations.go` — a call to a new shared helper inside
  `logVerb`'s `Read` closure (`internal/verb/relations.go:384`), placed after
  `ref.Parse` (`:379`) and `canonicalEntity` (`:383`) and **before** the events
  query the function builds at `:385-392`; and a second call inside `relTree`'s
  `Read` closure (`internal/verb/relations.go:290`), after `taskID` (`:286`)
  and before the edge query at `:294-302`.
- `internal/verb/tasks.go` — the helper itself, `refuseUnknownRef`, sited
  beside the existence checks it dispatches to: `scanTask` (`:155-173`),
  `epicHeader` (`:413-424`) and its existence-only sibling `checkEpicFilter`
  (`:750-764`), `showStory`'s inline lookup (`:487-496`) and `showArtifact`'s
  (`:583-592`).
- `docs/v0-spec.md:1825` and `docs/v0-spec.md:1811` — the two rows' new
  clauses.
- `test/surface/surface_test.go` — the regression home of this class; `log` is
  exercised there today at `test/surface/surface_test.go:660` and `:672`, with
  a valid ref both times.

Riders at application time: `docs/v0-test-design.md` (Revision 46 at drafting,
`docs/v0-test-design.md:3`) — regression rows in §10 (heading
`docs/v0-test-design.md:3500`; `TC-REG-36` is the last one at `:3581`, and
`TC-REG-32` at `:3577` — #22's `--epic` existence row — is this pair's shape
precedent), and one sentence in §13's `regression`-provenance paragraph
(`docs/v0-test-design.md:3707-3721`), which enumerates the rows filed outside
the two audits and must name #182 and #211 among them. §13's counts are
recomputed by `scripts/check-test-design.py`, **never by hand**; they read
**1721 cases across 28 section prefixes — `contract` 1507, `char` 178,
`regression` 36, no `pending` row left** at drafting
(`docs/v0-test-design.md:3675-3676`, `TC-REG`'s own 36 at `:3693`). A
"Revision N records …" paragraph is required, in the shape the document uses
at `docs/v0-test-design.md:559`, `:575`, `:591` and `:612`.
`docs/v0-entity-state-reference.md` (Revision 27 at drafting,
`docs/v0-entity-state-reference.md:3`) — §9's `log <ref> [--limit N]` row
(`:3641`) and its `rel tree <id>` / `rel cycles` row (`:3653`) gain one clause
each, and a "**Revision N** applies …" paragraph joins the run that ends at
`docs/v0-entity-state-reference.md:437`. Every revision number in this proposal
is deliberately written as **next**: sibling amendments are being applied
against all three documents concurrently, and a number written at drafting is a
number that lands wrong.

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql` or to the spec's §5 DDL block.** No new verb, no new
flag, no new positional, no change to any verb's arity or usage string —
`log <ref> [--limit N] [--json]` (`internal/verb/relations.go:376`) and
`rel tree <id>` (`docs/v0-spec.md:1811`) are byte-identical after this change,
so no installed copy of `PROMPT.md` moves. **No new refusal token**:
`not-found` is already shipped at the five sites listed above, and this change
extends an existing refusal's reach exactly as
`every-door-takes-the-form-the-tool-prints` did for `--epic`. **No input that
returns a row today changes its output.**

Status: **proposed** · carries two tracker records, both OPEN at drafting and
both read this session with `selftracked show --json` (a read verb; nothing
written):

- **#182** — "log accepts any ref silently: unknown task or epic returns 0
  rows, exit 0", whose note reads: "`internal/verb/relations.go:371-374`
  queries events WHERE entity = ? with no existence test for any ref kind: `log
  epic:ghost` and `log '#9999'` are both silent exit 0. Split from #22 (whose
  ruling covers `list --epic` and `ready --epic`): log is a trail reader,
  weaker member, separable. Same not-found direction as the #94/#98
  precedents."
- **#211** — "rel tree accepts an unknown task ref silently: 0 rows, exit 0,
  the same existence gap log has (#182)", filed 2026-08-29, whose note reads:
  "Triaged on creation: sibling of #182, rides its amendment (pile 4, P5)."
  It closes with this amendment and not separately.

Review tier FULL (plan §5, D-EP7 — mandatory for anything touching the spec).

Every line citation in this body is a **drafting-time** one, true against commit
`a4a042810ef8` (`git rev-parse --short=12 HEAD`, 2026-08-29). Because sibling
amendments are mid-application against `internal/verb/dict.go`, `docs/v0-spec.md`,
`docs/v0-test-design.md` and `docs/v0-entity-state-reference.md`, every citation
above was re-derived from the **committed** files (`git show HEAD:<path>`) and
not from the working tree.

## Why

### The parse is a spelling check, and it is the only check there is

`logVerb` (`internal/verb/relations.go:371-424`) has exactly one gate on its
positional: `ref.Parse` at `:379`, whose failure becomes a `usage` refusal at
`:381`. What follows is `canonicalEntity` (`:383`, defined at `:471-483`), a
pure renderer with one branch per §4 kind and no database access at all, and
then the events query at `:385`. Nothing between the parse and the query asks
whether the entity the caller named exists. `ref.Parse`
(`internal/ref/ref.go:81`) accepts all four kinds — Task, Epic, Story, Artifact
(`internal/ref/ref.go:21-22`, `:156`, `:161`) — so all four reach the query
unverified, and the query is an equality test on `events.entity`, which returns
no rows for a token no writer ever stored.

Measured at drafting on a throwaway tracker, `--json` on every call:

    $ selftracked log '#9999'          {"entity":"#9999","events":[]}            [exit 0]
    $ selftracked log epic:ghost       {"entity":"epic:ghost","events":[]}       [exit 0]
    $ selftracked log epic:demo/S1     {"entity":"epic:demo/S1","events":[]}     [exit 0]
    $ selftracked log doc:foo.md       {"entity":"doc:foo.md","events":[]}       [exit 0]
    $ selftracked rel tree '#9999'     {"edges":[],"ref":"#9999"}                [exit 0]

and, on the same instance, at the same moment, for the same three non-existent
entities:

    $ selftracked show '#9999'         {"error":{"code":"not-found","message":"no task #9999"}}                 [exit 1]
    $ selftracked show epic:demo/S1    {"error":{"code":"not-found","message":"no story S1 in epic \"demo\""}}  [exit 1]
    $ selftracked show doc:foo.md      {"error":{"code":"not-found","message":"no artifact doc:foo.md"}}        [exit 1]

Two verbs, one reference, two answers. `show` and `log` are the pair a reader
uses in sequence — what is this, then what happened to it — and the second half
of that pair cannot tell a typo from a quiet history. That is the same defect
`#22` removed at `list --epic` and `ready --epic`, in a repository that has now
written the rule into `docs/v0-spec.md:1805` and `:1806` in the same words: "an
empty listing at exit 0 is indistinguishable from 'this epic has no tasks' — a
real and common state".

### `rel tree` has the identical gap, and its own write-side sibling already holds the rule

`relTree` (`internal/verb/relations.go:285-329`) resolves its positional with
`taskID` (`internal/verb/tasks.go:1657-1663`), which is `ref.Parse` plus a kind
test and refuses `usage` — `"%q is not a task id"` — on anything that is not a
task reference. It never touches the database. The edge query at `:294-302`
then reads `task_links` directly, and an id no task carries has no rows in that
table either, so the verb prints nothing at exit 0. Meanwhile `rel add`'s own
precheck already existence-checks both endpoints through `scanTask`
(`internal/verb/relations.go:145`, `:149`) — the write side of the same file
holds the rule the read side lacks. `rel tree` is therefore not a second defect
to be argued separately; it is the same missing step, in the same file, in the
verb next door, and it is tracked by **#211**.

### The check the repository has already chosen, five times

Every existence check in this codebase reads the **owning table** and turns
`sql.ErrNoRows` into a `not-found` refusal:

- **task** — `scanTask` (`internal/verb/tasks.go:155-173`), refusing
  `"no task %s"` at `:165`;
- **epic** — `epicHeader` (`:413-424`), refusing `"no epic %q"` at `:418`, and
  the existence-only `checkEpicFilter` (`:750-764`), refusing the same message
  at `:757` off `SELECT 1 FROM epics WHERE slug = ?`;
- **story** — `showStory` (`:487-496`), refusing `"no story %s in epic %q"` at
  `:493`;
- **artifact** — `showArtifact` (`:583-592`), refusing `"no artifact %s"` at
  `:589`.

`show`'s four-way `switch r.Kind` (`internal/verb/tasks.go:309-319`) is the
dispatcher that already routes a parsed ref to the right one of those four.
This change adds no sixth kind of check and no new message vocabulary; it
routes two more doors through the dispatcher that already exists.

### Existence is not an events count, and the difference is stated in the spec

The tempting cheap check — "does `events` hold a row for this entity?" — is
**wrong**, and `docs/v0-spec.md:1820` is why. The `import` row states that the
per-epic import events row is written for "each epic that is terminal, received
worklog rows, or received terminal story rows". An epic that is none of those
three legitimately exists with **zero** events. Constructed and measured at
drafting: a JSON corpus carrying one `BACKLOG` epic and nothing else imported
clean (`{"epics":1,"file":"c.json","paths":0,"stories":0,"tasks":0,"worklog":0}`,
exit 0), `show epic:ghosttown` answered at exit 0 with the epic's row, and
`log epic:ghosttown` printed `{"entity":"epic:ghosttown","events":[]}` at exit 0
— an existing epic whose trail is empty, which is exactly the answer that must
survive this change. A count-based check would refuse it. The four precedents
above all read the owning table and none reads `events`; this change follows
them.

## What changes

### 1. One helper, per-kind dispatch inside it

A new function in `internal/verb`, beside the four checks it calls, switching on
`r.Kind` exactly as `show` does at `internal/verb/tasks.go:309-319`:

    // refuseUnknownRef refuses a reference whose entity does not exist, with
    // the message show prints for that kind (tasks #182, #211). It reads the
    // OWNING TABLE and never the events trail: a non-terminal, worklog-less
    // imported epic legitimately carries zero events (spec §6.2, the import
    // row), so an events count would refuse a live entity.
    func refuseUnknownRef(ctx context.Context, db *sql.DB, r ref.Ref) error {
        switch r.Kind {
        case ref.Task:
            _, err := scanTask(ctx, db, r.Task)
            return err
        case ref.Epic:
            return checkEpicFilter(ctx, db, r.Epic)
        case ref.Story:
            return storyExists(ctx, db, r)
        case ref.Artifact:
            return artifactExists(ctx, db, r)
        }
        return nil
    }

    // storyExists and artifactExists are the existence-only reads extracted
    // from showStory (internal/verb/tasks.go:489-493) and showArtifact
    // (:585-589) without behaviour change: same query, same refusal message.
    func storyExists(ctx context.Context, db *sql.DB, r ref.Ref) error {
        var title, status, dod, consumes, produces string
        err := db.QueryRowContext(ctx,
            `SELECT title, status, dod, consumes, produces FROM stories WHERE epic = ? AND id = ?`,
            r.Epic, r.Story).Scan(&title, &status, &dod, &consumes, &produces)
        if errors.Is(err, sql.ErrNoRows) {
            return refuse("not-found", "no story %s in epic %q", bounded(r.Story), bounded(r.Epic))
        }
        return err
    }

    func artifactExists(ctx context.Context, db *sql.DB, r ref.Ref) error {
        var id int64
        err := db.QueryRowContext(ctx,
            `SELECT id FROM artifacts WHERE class = ? AND scope = ? AND relpath = ?`,
            r.Class, r.Scope, r.Rel).Scan(&id)
        if errors.Is(err, sql.ErrNoRows) {
            return refuse("not-found", "no artifact %s", bounded(pos0(r)))
        }
        return err
    }

The task and epic arms reuse the shipped functions verbatim. The story and
artifact arms are existence-only extracts of the reads already inlined in
`showStory` (`internal/verb/tasks.go:489-493`) and `showArtifact` (`:585-589`)
— `SELECT 1 FROM stories WHERE epic = ? AND id = ?` and `SELECT 1 FROM
artifacts WHERE class = ? AND scope = ? AND relpath = ?` — refusing the same
two messages those functions print, so the caller sees the same string from
`log` that `show` gives them. Whether those two arms land as new
existence-only helpers or as calls into refactored versions of the two `show`
bodies is left unpinned below; what is pinned is the **message**, which must
match `show`'s byte for byte.

Every message keeps its `bounded` clip (`internal/verb/tasks.go:1269`) exactly
where the shipped call sites already apply it — the epic slug, the story id,
the artifact token rendered by `pos0` (`:633`) — because these are
caller-supplied tokens reaching a refusal. The task arm carries no bound and
needs none: `ref.TaskRef(id)` renders an `int64` the parser already validated.

### 2. The two call sites, and the kind set each passes

- **`log`** passes **all four kinds**. The call goes inside the `Read` closure
  (`internal/verb/relations.go:384`), immediately before the query built at
  `:385`, because the check needs the handle `Read` opens. `ref.Parse` and
  `canonicalEntity` are untouched and still run first, so a **malformed**
  reference keeps its `usage` refusal at `:381` and never reaches the database
  — measured at drafting: `log 'stab/S1'` → `{"error":{"code":"usage",
  "message":"invalid reference: \"stab/S1\""}}`, exit 1, unchanged by this
  change.
- **`rel tree`** passes **task refs only**. `taskID`
  (`internal/verb/tasks.go:1657-1663`) is unchanged and keeps refusing a
  non-task token `usage`; the new call sits inside `relTree`'s `Read` closure
  (`internal/verb/relations.go:290`) on the `ref.Ref{Kind: ref.Task}` that id
  denotes, before the edge query at `:294`. The other two `rel` subs are not
  touched: `rel add` already checks both endpoints
  (`internal/verb/relations.go:145`, `:149`), and `rel cycles` takes no
  reference at all.

Ordering is therefore contractual and stated the same way at both doors:
**syntax first, existence second**. A token that is neither a valid reference
nor an existing entity takes the `usage` refusal, not the `not-found` one.

### 3. The four invocations, stated

    $ selftracked log '#9999'
    {"error":{"code":"not-found","message":"no task #9999"}}                  [exit 1]
    $ selftracked log epic:ghost
    {"error":{"code":"not-found","message":"no epic \"ghost\""}}              [exit 1]
    $ selftracked rel tree '#9999'
    {"error":{"code":"not-found","message":"no task #9999"}}                  [exit 1]
    $ selftracked log epic:ghosttown            # exists, zero events
    {"entity":"epic:ghosttown","events":[]}                                   [exit 0]

Under `--json` the document is §6.1's error shape; without it the same message
goes to stderr and stdout stays empty, which is what `refuse`
(`internal/verb/tasks.go:117`) already produces for every refusal in this file.
The exit code follows from the class — §6.1's convention
(`docs/v0-spec.md:1569-1571`) puts a refusal at **1** — and is not chosen
separately.

### 4. The spec rows

`docs/v0-spec.md:1825`, the `log` row, whose description is today "Events for
one entity.", gains, in the row's existing voice:

> **An unknown reference is refused** (this amendment): the verb resolves the
> reference against its own owning table — `tasks`, `epics`, `stories`,
> `artifacts` — before it reads the trail, and refuses the already-shipped
> `not-found` at exit 1 with nothing on stdout, the message `show` prints for
> that kind. An **empty trail at exit 0 is reserved for an entity that exists
> and has no events**, which is a real state: an imported epic that is not
> terminal, took no worklog rows and took no terminal story rows carries no
> per-epic events row at all (the `import` row above). The check is
> **existence, never a count** — an events-count test would refuse exactly that
> epic. Syntax is still checked first, so a malformed reference keeps its
> `usage` refusal and never opens the database.

`docs/v0-spec.md:1811`, the `rel` row, gains the same rule for its one
reference-taking sub:

> **`rel tree` refuses an id no task carries** (this amendment): the same
> `not-found` at exit 1, the message `show` prints for a task, checked after
> the id's syntax and before the link query — the rule `rel add` already
> applies to both of its endpoints. An empty tree at exit 0 stays the answer
> for a task that exists and has no edges.

§6.1's existing `not-found` definition is **cited, not restated**: the exit-code
convention at `docs/v0-spec.md:1569-1571` already places a refusal at exit 1,
and no closed list of `code` tokens exists in §6.1 to extend.

### 5. Riders

- **`docs/v0-test-design.md`** — one `regression` row per adjudicated defect
  task in §10 (`docs/v0-test-design.md:3500`), on the derivation §13 states for
  that section: **#182**'s row for `log` and **#211**'s for `rel tree`, taking
  the next two free `TC-REG` ids after `TC-REG-36` (`:3581`) at application
  time. §13's provenance paragraph (`:3707-3721`) gains #182 and #211 beside
  #163, #43, #22, #31, #172, #173 and #38 as rows filed outside the two audits.
  Counts recomputed by `scripts/check-test-design.py`. A "Revision N records …"
  paragraph is written in the shape of `docs/v0-test-design.md:612`.
- **`docs/v0-entity-state-reference.md`** — §9's `log` row (`:3641`), whose
  "Reading rules" cell today names only the `events_entity` filter, `SS-48` and
  `SS-41`, gains the clause that an unknown reference is refused `not-found`
  and that an empty trail means an existing entity; §9's `rel tree` /
  `rel cycles` row (`:3653`) gains the same for `rel tree`'s id. A
  "**Revision N** applies …" paragraph joins the run ending at `:437`.

## Test obligations

1. **`log` refuses an unknown reference of every kind it accepts.** Four cases
   — `log '#9999'`, `log epic:ghost`, `log epic:<existing>/S99`,
   `log doc:no-such.md` — each exit 1, code `not-found`, stdout **empty**, and
   the message **byte-identical to what `show` prints for the same reference**
   on the same fixture. Asserted on the message and not only on the code: two
   doors answering one reference with two different strings is the shape this
   change exists to remove, and a code-only assertion would not see it.
2. **Under `--json` and under text.** The refusal is asserted in both arms, per
   §6.1: the JSON error document on stdout under `--json`, and the message on
   stderr with stdout byte-empty without it.
3. **The zero-events positive control — the case a count-based check would
   break.** A constructed fixture: import a minimal corpus carrying one
   non-terminal epic, no worklog rows and no terminal stories, so no per-epic
   import events row is written (`docs/v0-spec.md:1820`); then
   `log epic:<that slug>` → **exit 0**, an empty trail, `{"events":[]}` under
   `--json` and never `null`. This is the obligation that pins existence-not-count
   and it must be a fixture, not a live-tracker observation: measured at
   drafting, every epic created through `epic create` gets a `create` event
   immediately, so no live instance exhibits the case.
4. **`rel tree` refuses an id no task carries**, and its own positive control.
   `rel tree '#9999'` → exit 1, `not-found`, the task message; `rel tree` on an
   **existing** task with no edges → exit 0 and an empty tree, which
   `TC-TLINK-42` (`docs/v0-test-design.md:1764`) already states and which must
   stay green unchanged.
5. **Syntax still precedes existence, at both doors.** `log 'stab/S1'` (not a
   valid reference) keeps its `usage` refusal with the parser's own message, and
   `rel tree epic:demo` keeps `taskID`'s `usage` refusal
   (`internal/verb/tasks.go:1660`) — neither becomes `not-found`, and neither
   opens the database.
6. **Existing valid-ref behaviour is byte-identical.** `log '#1'` on a task
   with events, `log epic:<existing>` on an epic with events, and `rel tree` on
   a task with edges return exactly what they return today — the calls
   `test/surface/surface_test.go:660` and `:672`,
   `test/jsonsweep/jsonsweep_test.go:78` and `:83`, and
   `internal/cli/testdata/rel.txtar:20` and `:23` already make. None of those
   rows is rewritten.
7. **`--limit` is unaffected.** `log <unknown> --limit 1` takes the same
   `not-found` refusal — the check precedes the query the flag reshapes
   (`internal/verb/relations.go:387-391`) — and `log <existing> --limit N`
   returns what it returns today.
8. **Nothing was written.** Both refusals happen inside a `Read`, so no
   `events` row, no dump regeneration and no `STATE.md` touch: asserted against
   the tracked pair after each refusal, the way `TC-REG-02`'s RowsAffected
   sweep asserts it for the other `not-found` doors.
9. **Bounding.** An over-long epic slug, story id and artifact token in a
   refused reference are clipped by `bounded`
   (`internal/verb/tasks.go:1269`) exactly as `show`'s refusals clip them —
   asserted so the new door does not become the one place a caller-supplied
   token reaches a message unbounded.
10. **Existing rows that must stay green and are NOT rewritten:**
    `TC-EVENT-44`/`-45`/`-46` (`docs/v0-test-design.md:2138-2140`),
    `TC-OBS-24`…`-28` (`:3139-3143`), `TC-OBS-32`…`-34` (`:3147-3149`),
    `TC-TLINK-42`/`-43`/`-44` (`:1764-1766`) and `TC-REG-32` (`:3577`) — all of
    which exercise valid references or the ordering silences, and none of which
    shares a clause with this change.

## What this change does NOT do

- **It does not touch `show`.** `show`'s four-way dispatch
  (`internal/verb/tasks.go:309-319`) and its four messages are the shape this
  change borrows; nothing in them moves. If the story and artifact arms are
  extracted into existence-only helpers, `show`'s observable output is
  unchanged and is asserted so.
- **It does not touch `rel add`, `rel rm` or `rel cycles`.** `rel add` already
  existence-checks both endpoints (`internal/verb/relations.go:145`, `:149`);
  `rel cycles` takes no reference.
- **It does not add a `code` token.** `not-found` is already shipped at five
  sites, and §6.1 holds no closed token list to extend
  (`docs/v0-spec.md:1542` onward).
- **It does not change `--limit`, the JSON keys, or any ordering.** `log`'s
  document stays `{"entity":…,"events":[…]}`
  (`internal/verb/relations.go:415`) and `rel tree`'s stays
  `{"ref":…,"edges":[…]}` (`:322`); `SS-48`'s ordering silence
  (`docs/v0-entity-state-reference.md:3842`) is untouched and stays open for
  both verbs.
- **It does not check existence against `events`.** Stated here as a
  prohibition and not only as a design note, because it is the one plausible
  cheaper implementation and it is wrong for the reason §"Why" measures.
- **It does not sweep the rest of the codebase for the same pattern.** Whether
  a third door outside `internal/verb/relations.go` reads a caller-supplied
  reference without an existence check was not established; this change carries
  #182 and #211 and files nothing else.

## Consequences accepted

- **A scripted `log <unknown>` or `rel tree <unknown>` that today exits 0 will
  exit 1.** Both print nothing today, so no consumer of their output loses
  data — but a caller testing the exit code changes behaviour. This is the same
  price #22 and #31 already paid on `list` and `ready`.
- **Two reads where there was one.** `log` and `rel tree` each pay one
  existence query before their real query. This is the cost `docs/v0-spec.md:1805`
  already states for `--epic` — "the check costs a second query… because an
  epic's domain lives in the database" — and it is paid once per invocation.
- **A helper with four arms, three of which have exactly one caller today.**
  The alternative is four inline checks at two call sites, which is where the
  divergence between `show`'s messages and `log`'s would start.
- **`rel tree` closes a task filed on the day this amendment was drafted.**
  #211 was triaged onto this change rather than queued, which means its
  obligations are discharged by this proposal's own DoD and not by a separate
  review.

## Choices this ruling does not pin

1. **Whether `storyExists`/`artifactExists` stay as their own duplicated-query
   helpers or `showStory`/`showArtifact` are refactored to call them, removing
   the duplication.** Drafted as duplicated existence-only reads beside the
   two `show` bodies, mirroring the `epicHeader` / `checkEpicFilter` pair the
   repository already carries (`internal/verb/tasks.go:413-424` and
   `:750-764`) — a full-row read whose columns nobody uses is the weaker
   option — but a refactor that leaves one query per kind, shared by both
   callers, is equally faithful to the ruling. What is pinned is the message.
2. **Which file the helper lives in.** Drafted into `internal/verb/tasks.go`,
   beside the four checks it dispatches to and beside `checkEpicFilter`, rather
   than into `internal/verb/relations.go` beside its two callers.
3. **Whether the helper takes `ref.Ref` or the already-canonicalised entity
   string.** Drafted as `ref.Ref`, because the per-kind dispatch needs the
   parsed fields (`r.Epic`, `r.Story`, `r.Class`, `r.Scope`, `r.Rel`) that
   `canonicalEntity` (`internal/verb/relations.go:471-483`) has already
   flattened into one token by the time it returns.
4. **Where the regression assertions live.** Drafted into
   `test/surface/surface_test.go`, the home of this class since #98; a txtar
   script under `internal/cli/testdata/` would also hold them, and `rel.txtar`
   (`internal/cli/testdata/rel.txtar:20`, `:23`) already owns `rel tree`'s
   valid-ref pair.
5. **Whether the two spec rows state the rule twice or once with a
   cross-reference.** Drafted twice, in each row's own voice, matching how
   `docs/v0-spec.md:1805` and `:1806` each carry the full `--epic` paragraph
   rather than one pointing at the other.

## Forks for the owner

**Fork 1 — the test-design rows land as `TC-REG-…`, not under the per-verb
families the brief's numbering rule points at.** The direction to number after
"the highest existing id of the family that today holds `log` / `rel` cases"
does not resolve: `log`'s existing cases are spread across **six** prefixes —
`TC-EPIC-144`, `TC-WLOG-47`, `TC-TASK-190`/`-191`, `TC-EVENT-44`…`-46`
(`docs/v0-test-design.md:2138-2140`), `TC-OBS-24`…`-28` (`:3139-3143`) and
`TC-DISP-10`/`-15` — with no single family owning the verb, and `rel tree`'s
sit under `TC-TLINK` (`:1764-1766`) and `TC-OBS-32`…`-34` (`:3147-3149`) with
**no `TC-REL` prefix existing at all** (§13's prefix table,
`docs/v0-test-design.md:3678-3693`, is a closed list of 28 prefixes and holds
none). §13's own derivation settles it the other way: the `regression` rows
"trace to #93–#98 and #101–#123, one row per task, plus seven filed outside the
two audits" (`docs/v0-test-design.md:3707-3708`), and #182 and #211 are exactly
that — adjudicated defect tasks filed outside both audits, the same footing as
#22 (`TC-REG-32`, `:3577`) and #31 (`TC-REG-33`, `:3578`). The conservative
branch drafted above is therefore two `regression` rows in §10 plus the §13
provenance sentence, with **no new prefix and no per-verb family extended**.
The owner may still direct otherwise; adding a `TC-REL` prefix would be a
change to §13's structure and is named here rather than taken silently.

**Fork 2 — one regression row per task, or one row covering both verbs.**
Drafted as two rows, because §13's derivation is explicitly "one row per task"
and both #182 and #211 are separately tracked records that must each show a
row. The alternative — a single row naming both tasks, the shape `TC-REG-31`/
`TC-REG-32` did **not** take even though one amendment carried #43 and #22
together — would keep the two verbs' assertions in one place at the cost of
leaving one task without a traceable row. Named because it changes what a
fresh-context reviewer looks for when closing #211.

**Fork 3 — `rel tree`'s refusal message is `show`'s task message verbatim, not
a `rel`-specific one.** Drafted as `"no task #NN"`, identical to what `show`
and `rel add` already print. An alternative would name the verb's own subject
("`rel tree`: no task #NN"). The conservative branch is the shared message: one
reference, one string, from every door that resolves it — which is the whole
premise of this change. Named because the repository has once before ruled on a
refusal's teaching shape as a question separate from its existence
(`every-door-takes-the-form-the-tool-prints`).

**Fork 4 — whether the spec should state this as a class rule rather than two
row clauses.** A sentence in §6.1 ("a verb that resolves a caller-supplied
reference refuses `not-found` before it reads, and reserves an empty answer at
exit 0 for an entity that exists") would cover both rows, would have pre-empted
#182 and #211 both, and would bind the next reference-taking reader written.
The conservative branch, drafted, states the rule in the two rows the two tasks
name — a class rule in §6.1 would bind doors this change has not audited, and
"What this change does NOT do" records that no such sweep was run. Named
because the class rule is the cheaper end state if the owner intends the sweep.

## Evidence anchor

- Tracker records **#182** and **#211**, read at drafting via
  `selftracked show '#182' --json` and `selftracked show '#211' --json` (read
  verbs; nothing written), both OPEN. **#22**'s DONE note, read the same way,
  whose last sentence is verbatim: "log's unchecked-ref silence remains #182."
- The observed behaviour, on a throwaway tracker built at drafting and removed
  after: `log '#9999'`, `log epic:ghost`, `log epic:demo/S1`, `log doc:foo.md`
  and `rel tree '#9999'` each exit **0** with an empty collection, while
  `show` on the same three non-existent entities exits **1** with
  `not-found`; and the constructed zero-events fixture — a JSON corpus of one
  `BACKLOG` epic, imported at exit 0, whose `log epic:ghosttown` prints
  `{"entity":"epic:ghosttown","events":[]}` at exit 0.
- The code: `internal/verb/relations.go:371-424` (`logVerb`), `:285-329`
  (`relTree`), `:471-483` (`canonicalEntity`), `:145`/`:149` (`rel add`'s
  endpoint checks); `internal/verb/tasks.go:155-173` (`scanTask`), `:309-319`
  (`show`'s dispatch), `:413-424` (`epicHeader`), `:487-496` (`showStory`),
  `:583-592` (`showArtifact`), `:633` (`pos0`), `:750-764`
  (`checkEpicFilter`), `:117` (`refuse`), `:1269` (`bounded`), `:1657-1663`
  (`taskID`); `internal/ref/ref.go:81` (`Parse`), `:21-22` (the kinds).
- The spec: `docs/v0-spec.md:1825` (the `log` row), `:1811` (the `rel` row),
  `:1805`/`:1806` (#22's landed `--epic` refusal, this change's precedent),
  `:1820` (the per-epic import events rule — why existence is not a count),
  `:1569-1571` (§6.1's exit-code convention), `:1542` (§6.1's heading), `:1730`
  (§6.2's heading), `:13` (the revision line).
- The test design: `docs/v0-test-design.md:3` (revision), `:3500` (§10),
  `:3577`/`:3578` (`TC-REG-32`, `TC-REG-33` — the shape precedents), `:3581`
  (`TC-REG-36`, the last row), `:3675-3676` and `:3678-3693` (§13's counts and
  prefix table), `:3707-3721` (the `regression` provenance paragraph),
  `:1764-1766`, `:2138-2140`, `:3139-3143`, `:3147-3149` (the existing `log`
  and `rel tree` rows that stay green).
- The entity reference: `docs/v0-entity-state-reference.md:3` (revision),
  `:3641` (§9's `log` row), `:3653` (§9's `rel tree` row), `:3842` (`SS-48`,
  the ordering silence this change does not close), `:437` (the last revision
  paragraph).
- The tests that exercise these verbs with valid references only:
  `test/surface/surface_test.go:660`, `:672`;
  `test/jsonsweep/jsonsweep_test.go:78`, `:83`;
  `internal/cli/testdata/rel.txtar:20`, `:23`.

## Verification

The commands whose exit 0 closes the story, in order:

1. `go build ./...` — exit 0.
2. `go test ./internal/verb/` — exit 0, the new tests named in the output.
3. `go test ./internal/cli/... ./test/surface/... ./test/jsonsweep/...` — exit
   0, the existing valid-ref rows unchanged.
4. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt` —
   exit 0, its recomputed §13 counts quoted in the addendum.
5. `make gates` — exit 0.
6. The manual transcript, recorded in the addendum with its exit codes: the
   three live repros that exit **0** silently today —
   `selftracked log '#9999'`, `selftracked log epic:ghost`,
   `selftracked rel tree '#9999'` — each now exit **1** with the `not-found`
   document, their messages matching `selftracked show` on the same
   references; plus the two answers that must not move,
   `log <existing entity with events>` and `rel tree <existing task with no
   edges>`, both exit 0; plus the constructed zero-events epic,
   `log epic:<imported non-terminal epic>` → exit 0, empty trail.

Tracker evidence a fresh-context reviewer will look for: tasks **#182** and
**#211** both moved to their terminal status with `status_note`s naming this
amendment and the applying commit; a worklog row whose `gate` field carries the
exit-0 results of 1–5 above and whose `review` field records the fresh-context
re-run; and the revision lines of `docs/v0-spec.md:13`,
`docs/v0-test-design.md:3` and `docs/v0-entity-state-reference.md:3` each
reading one revision higher than whatever they hold when this lands, with the
matching history and "Revision N records / applies" paragraphs.

## Application addendum (2026-08-29)

Recorded at application time, when the proposal's wording met the live
documents. Proposal commit `0863e57`; applying commit `a024936`, whose file
list is `docs/v0-entity-state-reference.md`, `docs/v0-spec.md`,
`docs/v0-test-design.md`, `internal/verb/relations.go`,
`internal/verb/tasks.go`, and the two new txtars
`test/e2e/testdata/TC-REG-38-log-refuses-a-reference-that-names-nothing.txtar`
and `test/e2e/testdata/TC-REG-39-rel-tree-refuses-an-id-no-task-carries.txtar`
— seven files, 355 insertions, 14 deletions (`git show --stat a024936`). The
line citations below are the **landed** ones, re-derived from the committed
files rather than trusted from drafting.

1. **The helper landed as drafted, `refuseUnknownRef`**
   (`internal/verb/tasks.go:648-661`), switching on `r.Kind` exactly as
   `show`'s own dispatcher does and reading the owning table, never the
   events trail: `scanTask` for a task, `checkEpicFilter` for an epic, and
   two new existence-only reads for the two kinds `show` did not already
   expose a bare check for — `storyRefExists` (`:666-677`) and
   `artifactRefExists` (`:682-694`) — each a one-column `SELECT 1` matched to
   the message its `show` sibling prints. Both new readers are called from
   `relTree` (`internal/verb/relations.go:295`, before the edge query) and
   `logVerb` (`:397`, before the events query), each site's own comment
   stating the ordering: syntax first (the caller's `ref.Parse` / `taskID`,
   already run), existence second, the query whose emptiness means
   something third.
2. **One deviation from the drafted naming.** The proposal's unpinned choice
   1 left `storyExists`/`artifactExists` as candidate names for the two new
   readers; the landed names are `storyRefExists`/`artifactRefExists`
   because `storyExists` already exists as an unrelated helper in
   `internal/verb/import_insert.go:776`, used by the import path's own
   duplicate-detection — reusing the shorter name would have shadowed or
   collided with it. `artifactRefExists` follows suit for the pair to read
   as one family. The duplicated-query shape itself (over a refactor sharing
   one query per kind with `showStory`/`showArtifact`) landed as drafted,
   the weaker option unpinned choice 1 named.
3. **`docs/v0-spec.md` revision 3.104 → 3.105**, the status line
   (`docs/v0-spec.md:13`) and the history entry (`:882-899`) both. The `log`
   row (`:1915`) gains the existence sentence naming the four owning
   tables and the zero-events import case; the `rel` row (`:1901`) gains
   the `rel tree` sentence naming `rel add`'s endpoint check as the rule's
   write-side precedent. Both sentences land as drafted, in each row's own
   voice per unpinned choice 5 — no cross-reference between them.
4. **`docs/v0-test-design.md` revision 49 → 50.** `TC-REG-38`
   (`:3660`, `#182`) and `TC-REG-39` (`:3661`, `#211`) land under §10 as two
   `regression` rows — Fork 2 resolved on the conservative branch, one row
   per task, matching `TC-REG-32`/`TC-REG-33`'s shape and not the shared-row
   alternative — numbered `-38`/`-39` because `-37` was already `#188`'s
   landed row. Both assert the message against `show`'s own answer for the
   same reference, not only the `not-found` code, and `TC-REG-38` carries
   the zero-events positive control naming why the check reads the owning
   table and never a count. §13's revision-50 paragraph (`:668-681`) records
   the amendment and names the eight existing rows (`TC-EVENT-44`…`-46`,
   `TC-OBS-24`…`-28`/`-32`…`-34`, `TC-TLINK-42`…`-44`, `TC-REG-03`,
   `TC-REG-32`) that exercise valid references and stay green unchanged.
   §13's counts, recomputed by `scripts/check-test-design.py`: **1729
   cases** across 28 section prefixes — `contract` 1512, `char` 178,
   `regression` 39, no `pending` row left (`:3755-3756`), and the
   provenance paragraph now names "ten filed outside the two audits"
   (`:3788`), #182 and #211 the last two.
5. **`docs/v0-entity-state-reference.md` revision 30 → 31.** The `log` row
   (`:3727`) and the `rel tree` / `rel cycles` row (`:3739`) each gain the
   existence clause on **Reading rules**, not on any card's `Invariants` —
   `verify` re-checks nothing new here, the rule binds a door, not a stored
   row — per the revision-31 paragraph (`:499-516`). `SS-48`, the ordering
   silence both rows already cited, is named as staying open; no `SS-n`/`T-n`
   id is added, removed or renumbered, and no card, state or invariant
   moves.
6. **The two txtars landed as drafted**, each pinning the shape Fork 3
   settled: `TC-REG-38`'s script asserts all four kinds' refusal messages
   byte-for-byte against `show`'s own answer on the same fixture (including
   `no epic \"ghost\"`, `no story S99 in epic \"demo\"`, `no artifact
   adr:no-such.md`), the zero-events imported epic (`ghost.json`, one
   `BACKLOG` epic with no stories and no worklog), the 40-rune bounding
   check on the epic slug and artifact token, and the tracked-pair
   byte-identity after every refusal. `TC-REG-39`'s script asserts the same
   shape for `rel tree` against both `show` and `rel add`'s own endpoint
   message, plus the untouched `rel cycles` and the two positive controls —
   an edge-carrying task and an existing task with none. The fixture links
   `#1` to `adr:real.md` rather than an unregistered class because `link`
   refuses a class it has not registered (§6.2), so `adr`, already the
   class the repository's own ADR corpus uses, stands in for "some real
   artifact class" throughout both scripts.
7. **Fork 1 resolved on the conservative branch**: the two rows land as
   `TC-REG-…` in §10, no new `TC-REL` prefix and no per-verb family
   extended — `log`'s existing cases stay spread across the six prefixes
   named in the fork, `rel tree`'s stay under `TC-TLINK`/`TC-OBS`, and
   §13's prefix table (28 entries) is unchanged.
8. **Fork 2 resolved on the conservative branch**: one row per task
   (`TC-REG-38` for #182, `TC-REG-39` for #211), not one row naming both —
   see item 4.
9. **Fork 3 resolved on the conservative branch**: `rel tree`'s refusal is
   `show`'s task message verbatim, `"no task #NN"`, asserted against both
   `show` and `rel add` in `TC-REG-39`'s script rather than a `rel
   tree`-specific wording.
10. **Fork 4 resolved on the conservative branch**: the spec states the
    rule as two row clauses (item 3 above), not a §6.1 class rule — no
    sweep of other reference-taking readers was run, and none is claimed.
11. **No schema change, no schema-version bump, no dump migrates, no new
    verb, no new flag, no arity or usage-string change, no new refusal
    token.** The diff touches no file under `internal/schema/`; the two
    call sites (`internal/verb/relations.go:295`, `:397`) are each a single
    guard clause ahead of an unchanged query, and the events/edge queries
    themselves are byte-identical before and after, matching the proposal's
    own scoping.
12. **One deviation from the drafted verification plan.** The proposal's
    "Choices this ruling does not pin" left open whether an over-long story
    id needed its own bounding leg in `TC-REG-38`; it does not, because
    `ref.Parse` refuses an over-long story id `usage` before the reference
    ever reaches `refuseUnknownRef`, the same ordering rule item 3's
    "syntax precedes existence" states — so bounding is asserted only on
    the epic slug and the artifact token, the two tokens that can be
    syntactically valid and still name nothing. No prior test pinned the
    silent exit 0 either kind carried, so no existing case was rewritten
    when these two landed — both `TC-REG-38` and `TC-REG-39` are additions.

**Verification status.** Every post-condition in "Verification" above was
re-run at application time and passed: `go build ./...`; `go test
./internal/verb/... ./internal/cli/... ./test/surface/...
./test/jsonsweep/...`, the new `TC-REG-38`/`TC-REG-39` txtars named in the
output; `python3 scripts/check-test-design.py --manifest
test/expected-fail.txt`, exit 0, the recomputed §13 counts above (1729
cases, regression 39); `scripts/check-doc-links.sh`, exit 0; `make gates`,
exit 0; and the manual transcript — `selftracked log '#9999'`,
`selftracked log epic:ghost` and `selftracked rel tree '#9999'` each now
exit 1 with `not-found`, their messages matching `selftracked show` on the
same references; `log` on an entity with events and `rel tree` on an
existing edge-less task both stay exit 0 unchanged; and the constructed
zero-events imported epic's `log epic:ghosttown` still exits 0 with
`{"entity":"epic:ghosttown","events":[]}`. All re-run by a fresh-context
reviewer, not carried forward from drafting. Independently verified. Tasks
**#182** and **#211** moved to DONE via the bookkeeping commit `079b051`
("Bookkeeping: #182 and #211 DONE — a trail reader refuses a reference that
names nothing (independently verified)"); both tasks' notes are
byte-identical and read: "Landed via
a-trail-reader-refuses-a-reference-that-names-nothing (proposal 0863e57,
applied; spec 3.105, test-design rev 50, entity-ref rev 31). log and rel
tree now refuse not-found exit 1 on a reference the owning table does not
hold, through one helper switching on kind like show (existence-only reads,
never an events count — a zero-events imported epic still prints empty at
exit 0, pinned by TC-REG-38). Fresh reviewer re-ran go test,
check-test-design.py, check-doc-links.sh, make gates — all exit 0 — and the
live repros. Deviations recorded: helpers named
storyRefExists/artifactRefExists (storyExists already existed in
import_insert.go); no prior test pinned the silent exit 0."
