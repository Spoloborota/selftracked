# Change: the importer writes an `import` events row per story and per path-dictionary row

Target: `docs/v0-spec.md` §6.2's `import` catalog cell (`:2522`, the single very
long table row), §10.1's importer-obligations bullet (`:3458` and its
sub-bullets), §7's R8 row (`:2693`), the status line (`:13`, currently
revision 3.128) and the revision history's closing line (`:1459`). Revision
bump: **3.129** — this amendment lands first of the two siblings drafted from
`docs/research/2026-09-03-import-contract-options.md`; #242 follows it and
takes 3.130. Riders: `docs/v0-test-design.md` (revision 75 at drafting, `:3`,
→ 76; new rows `TC-IMP-121`–`TC-IMP-123`, the highest id at drafting being
`TC-IMP-120` at `:4165`), `docs/migration-guide.md` §5 (`:206-207`), and the
code — `internal/verb/import_insert.go`, `internal/rules/rules.go`, with their
tests. **No schema change, no new table, no new refusal token, no new flag.**

## Why

Task **#238**'s creation note (`selftracked log 238`, worklog seq 1016,
2026-08-31) reports the empirical trigger: a real rehearsal import left "89
events rows in the dump against 199 imported entities (stories, worklog rows
and path rows get none)". `docs/migration-guide.md:206-207` states, as §5's
closing sentence: "Every imported entity still gets its events row, so the
audit trail stays whole." — a universal claim the spec never makes and no
writer, live or import, implements.

The spec's own promise is narrower than the guide's sentence, and the
research (`docs/research/2026-09-03-import-contract-options.md` §1.1–§1.3,
re-derived in this session) confirms exactly which of the five kinds the
importer covers:

- **Tasks — one row per corpus row, unconditionally.** `insertTasks` appends
  `Event{Entity: ref.TaskRef(id), Event: evImport, Detail: "import %s
  (date:%s)"}` inside the row loop, gated on nothing
  (`internal/verb/import_insert.go:1013-1016`).
- **Epics — one aggregate row, gated on three conditions.** `epicEvents`
  (`internal/verb/import_insert.go:1125-1155`) emits one row per slug that is
  terminal, received worklog rows, or owns a terminal explicit story — the
  union of the three (doc comment `:1109-1123`).
- **Stories — never their own row**, confirmed by reading
  `insertExplicitStories` (`internal/verb/import_insert.go:781-810`) and
  `materializeStories` (`:835-877`) in full: both write only to the `stories`
  table; neither returns or appends an `Event`. A non-terminal, declared
  `stories[]` row with no worklog episodes, under an epic that is not itself
  terminal and receives no worklog rows, gets zero events rows, ever — a
  real, reachable corpus shape, not a hypothetical.
- **Worklog rows — never their own row, and structurally cannot have one.**
  The §4 reference grammar (`internal/ref/ref.go:20-24`) has no production for
  a worklog row; live `worklog add` folds a worklog write into its epic or
  story's entity the same way import does
  (`internal/verb/worklog.go:78-82`). This is not a gap this amendment closes
  — see "What does not change".
- **Path rows — never any row.** `insertPaths`
  (`internal/verb/import_insert.go:457-490`) has no `Event` return path at
  all — confirmed by reading the full function body, which returns only
  `error`. Live `paths set`/`move` write one `Event{Entity: dictToken(class,
  scope), Event: evPaths, …}` per call (`internal/verb/dict.go:345-349,
  521-525`) for the identical `path_dictionary` row; import's write of that
  same row is the one clean, unambiguous asymmetry in the whole survey.

No `verify` rule anywhere enforces "every entity gets an events row" as a
general contract: R8 (`internal/rules/rules.go:185-239`) is a
referential-integrity check on rows that already exist, with no opinion on an
entity that lacks one; R12 (`:337-430`) flags exactly three named terminal
shapes, out of scope for a non-terminal story, a worklog row, or a path row
by construction. The guide's sentence is not merely imprecise about degree —
the invariant it states does not exist as a checked contract for any writer.

**The owner ruled by generality** (2026-09-03, recorded here by meaning, not
verbatim): among the research's three options — A (write the missing
per-story and per-path rows), B (narrow the guide's sentence to what the
importer does today, no code change), C (close only the path asymmetry,
leave the non-terminal-story gap as a documented residue) — **option A of
§1.6** is adopted, on the principle that the most general contract available
is preferred over one shaped by fitting a single pilot's corpus. A closes
both real gaps; B and C were declined because each leaves an entity kind that
gets an `import` events row by no code reason other than that nobody wrote
the four lines.

## What changes

1. **Every declared or materialized story gets its own `import` events row.**
   `insertExplicitStories` and `materializeStories`
   (`internal/verb/import_insert.go:781-810`, `:835-877`) each change their
   return type from `error` to `([]Event, error)`, appending
   `Event{Entity: storyEntity(s.Epic, s.ID), Event: evImport, Detail:
   fmt.Sprintf("import %s", status)}` — using `storyEntity`
   (`internal/verb/stories.go:111`, the §4 form `epic:SLUG/SID`, the same
   function live `story add`/`story start` already call) — immediately after
   each row's `INSERT` succeeds, using the `status` variable each function
   already computes for the row (the corpus-declared status in the explicit
   door, the worklog-derived one in the materializing door). A story that
   already exists in the instance (the explicit door's `story-exists`
   refusal; the materializing door's silent `continue` on a partial
   migration) gets no new row for this import, matching the live verb's own
   rule that an events row records a write, not a fact.
   `insertStories` (`:764-773`) collects both slices and returns their
   concatenation, sorted by `Entity` (`sort.Slice`) for a deterministic
   corpus-independent order — "slug/sid order", since `storyEntity` renders
   `epic:SLUG/SID` and a lexical sort on that string sorts by epic slug first
   and story id second.
2. **Every imported path-dictionary row gets its own `import` events row.**
   `insertPaths` (`internal/verb/import_insert.go:457-490`) changes its
   return type from `error` to `([]Event, error)`, appending
   `Event{Entity: dictToken(p.Class, p.Scope), Event: evImport, Detail:
   fmt.Sprintf("import %s -> %s", dictToken(p.Class, p.Scope), root)}` after
   each row's `INSERT` succeeds — `dictToken` (`internal/verb/dict.go:172-177`)
   being the row's own token, the same one live `paths set`/`move` address in
   `events` every time. The detail adapts live `paths set`'s `setDetail`
   (`internal/verb/dict.go:412-417`) "set TOKEN -> ROOT" shape for a fresh
   set (import's `insertPaths` already refuses `path-exists` on a collision,
   so there is never a prior root to name, unlike `setDetail`'s "was" case).
   The returned slice is sorted by `Entity` before it reaches `insert`, for
   the same corpus-independent-order reason as the story rows —
   "dictToken order".
3. **`insert`'s assembly gains the two new slices, in a fixed position.**
   `im.insert` (`internal/verb/import_insert.go:390-418`) currently builds
   `events := append([]Event{corpusEvent}, taskEvents...)` then appends
   `epicEvents(...)`. The new call sites — `pathEvents, err :=
   im.insertPaths(...)` and `storyEvents, err := im.insertStories(...)` —
   already sit in that function in path-then-epic-then-story-then-task call
   order (`:397, :400, :403, :406`); their **returned events** are
   assembled in the fixed order **`[corpusEvent, taskEvents…, storyEvents…
   (sorted), pathEvents… (sorted), epicEvents…]`** — after the fingerprint
   row and before the epic aggregate, so a reader of the trail sees every
   entity-level row (task, story, path) before the one row that folds
   worklog provenance in. This is a documentation-and-code convention, not a
   rule any `verify` check reads.
4. **§7's R8 gains a second, narrower exemption for the path token.** A
   story's new entity, `epic:SLUG/SID`, is an ordinary §4 reference and
   `refExists` already resolves it against the `stories` table
   (`internal/rules/rules.go:249-250`) — **no code change is needed for the
   story half**, and this is the one place the research's "R8 needs no
   change" framing (§1.6) holds. **The path half is different, and the
   research's framing does not hold for it**: `dictToken(class, scope)`
   renders `CLASS` or `CLASS@SCOPE` — no colon — and `ref.Parse`
   (`internal/ref/ref.go:80-89`) requires a colon for every kind but the
   task form (`strings.Cut(s, ":")`, `:83-85`); a bare `dictToken` output is
   not a §4 reference and does not parse. R8's existing carve-out for `paths`
   events (`internal/rules/rules.go:187-194`) exempts the row **by event
   name** — its `WHERE event NOT IN ('paths', 'config', 'gate-skip')`
   (`:192-194`) — and a new row under event `import` is not in that excluded
   set, so without a further change every path row this amendment writes
   would flip R8 red the moment it lands, and `load`'s `DBOnly` pass
   (`internal/load/build.go:231`) would refuse the very dump the amendment
   produces. **The fix**: in `r8`'s parse-failure branch
   (`internal/rules/rules.go:216-223`), an `import` event whose entity fails
   `ref.Parse` is tried once more as a path-dictionary token — split on `@`
   (dictToken's own separator; no `@` means the whole string is the class,
   scope `""`) — and checked for existence directly against
   `path_dictionary(class, scope)` with a new one-line query, the same shape
   `pathExists` (`internal/verb/import_insert.go:494-...`) already runs at
   write time. A match is resolved and the row is green; no match falls
   through to today's "does not parse" violation, so a genuinely malformed
   `import`-event entity is still caught. This differs from the
   corpus-fingerprint exemption's own design (`:172-183`, a **shape check
   only**, no existence lookup, because the fingerprint names no entity) —
   the path token names a real row, so its exemption performs the real
   existence check R8 promises everywhere else, rather than a blanket skip.
   **Accepted residue, stated rather than hidden**: a path class that is a
   bare positive integer (`path_dictionary.class`/`.scope` carry no shape or
   length rule — `internal/verb/import_insert.go:459-462`'s own comment) is
   ambiguous with the task grammar's bare-digit form (`internal/ref/ref.go:
   118-123`) and is resolved as a task reference before the new fallback is
   ever reached, exactly the way R12's task half already accepts a narrower,
   named residue rather than an unreachable literal reading. No corpus in
   this repository's own history uses a numeric path class.
5. **R12 needs no change, confirmed by reading its full SQL.** R12's
   DISSOLVED-story clause (`internal/rules/rules.go:414-424`) matches only
   `ev.entity = 'epic:' || s.epic AND ev.event = 'import'` — the **epic's**
   aggregate row, never a story-shaped entity — so the new
   `epic:SLUG/SID`-entity rows this amendment adds are invisible to that
   query and change nothing about which stories R12 flags. The task half
   (`:373-386`) and the epic half (`:388-401`) never look at story or path
   entities at all.

## What does not change

- **Worklog rows stay uncovered, and this is a structural fact, not a
  residue this amendment leaves behind.** §1.5 of the research restates why:
  the §4 grammar has no worklog production, so neither the live verb nor
  import can mint one; the epic-level aggregate's source map remains the
  only trail a worklog row gets. This amendment cannot make the guide's old
  literal sentence true for worklog rows, and does not attempt to.
- **The epic aggregate row's own gating (`epicEvents`,
  `internal/verb/import_insert.go:1125-1155`) is untouched** — same three
  conditions, same union, same detail (the source map). A stories-only
  legacy corpus with no worklog rows still gets the epic row it needs for
  R12's DISSOLVED-story half, independent of the new per-story rows this
  amendment adds alongside it.
- **R12's story half stays exactly as landed**: a new per-story `import` row
  is a **third, R12-unused** sufficient condition for nothing — R12 was not
  asked to accept it, and this amendment does not propose widening R12's
  query to read it. The two doors it already accepts (the story's own
  terminal worklog row, or the epic's aggregate row) stand unchanged.
- **No schema change, no schema-version bump, no new verb, no new flag, no
  new refusal token, no exit-code change.** The two new writes are
  ordinary, unconditional `Event` appends into the same transaction
  `mutateInTx` already commits (`internal/verb/pipeline.go:239-252`); nothing
  about a corpus's acceptance or refusal changes.
- **The corpus-fingerprint guard is unaffected.** `guardRepeatCorpus`
  (`internal/verb/import_insert.go:433-456`) matches only entities of the
  `corpus:` shape together with the `import` event
  (`internal/rules/rules.go:213`); the new story and path entities are
  invisible to it, exactly as the research's §1.7 already found for the
  general case of additive events rows under this transaction.
- **`dictToken`'s own semantics, and `paths set`/`move`'s existing `paths`
  events, are untouched.** This amendment adds a **second** writer of an
  events row over the same token (event name `import` instead of `paths`),
  it does not rename or reinterpret the token itself.

## Delta at application (exact text)

### 1. `docs/v0-spec.md` §6.2 — the `import` cell

Appended at the end of the cell (`docs/v0-spec.md:2522`, the single very long
table row). Before, the cell's closing sentence:

> The check belongs to the **JSON reader**, not above the reader selection: a repeated key is a JSON construct the md-table reader has no concept of, the mirror of the code-block rule's placement inside the md-table reader. Its cost is one extra linear pass over bytes already read, inside a door already bounded at 64 MiB and at 30 seconds of idle read. |

After (the same sentence, then the new clause, the cell's closing `|` moving
to the end):

> The check belongs to the **JSON reader**, not above the reader selection: a repeated key is a JSON construct the md-table reader has no concept of, the mirror of the code-block rule's placement inside the md-table reader. Its cost is one extra linear pass over bytes already read, inside a door already bounded at 64 MiB and at 30 seconds of idle read. **Every declared or materialized story, and every imported path-dictionary row, gets its own `import` events row** (amendment `import-events-cover-stories-and-paths`): the per-story row's entity is `epic:SLUG/SID` (`storyEntity`'s own §4 form, the one `story add`/`story start` write for a live transition) and its detail is `import <status>`, the status being the one the row was written with — corpus-declared for an explicit `stories[]` row, worklog-derived for a materialized one; the per-path row's entity is the row's own `dictToken` (`CLASS` or `CLASS@SCOPE`, the identical token live `paths set`/`move` already address in `events`) and its detail is `import <token> -> <root>`. Neither row is conditional on anything: a story or a path row that is written at all gets its events row, mirroring the unconditional per-task row above and closing the two gaps a rehearsal import surfaced (89 events rows against 199 imported entities). Both slices are sorted before they reach the returned batch — stories by their `epic:SLUG/SID` entity, paths by their `dictToken` entity — so the trail's order does not depend on corpus authoring order. **§7's R8 carries a matching second exemption, narrower than the corpus-fingerprint one**: an `import` event whose entity fails the §4 grammar is tried once more as a path-dictionary token (split on `@`) and judged by existence against `path_dictionary(class, scope)` directly, since that token was never a §4 reference to begin with — a story's new entity needs no such exemption, it already resolves through the ordinary story-existence check. **A worklog row still gets no row of its own**: the §4 grammar has no production for one, live `worklog add` folds it into its epic or story's entity exactly as import already does, and this clause does not change that. |

### 2. `docs/v0-spec.md` §10.1 — the importer-obligations bullet

Immediately after the split-then-refuse worklog clause, before the story
materialization clause. Before (`docs/v0-spec.md:3458-3462`):

> - **Importer obligations** (enforced by the schema, so stated plainly):
>   worklog rows append in ascending per-epic order; ledger rows that bundle
>   several increments are split, and **a row that carries increments and its
>   own top-level `commits` or `gate` is refused** rather than split (amendment
>   `worklog-mixed-increments-shape-is-refused`, §6.2) — the splitter reads a
>   bundling row's cells from its increments alone, so the row's own cells were
>   silently dropped, and which of the two an author meant is not the
>   importer's to guess; a story row is materialized for every S-id
>   the worklog references (`V-` rows are exempt by definition) **in the

After:

> - **Importer obligations** (enforced by the schema, so stated plainly):
>   worklog rows append in ascending per-epic order; ledger rows that bundle
>   several increments are split, and **a row that carries increments and its
>   own top-level `commits` or `gate` is refused** rather than split (amendment
>   `worklog-mixed-increments-shape-is-refused`, §6.2) — the splitter reads a
>   bundling row's cells from its increments alone, so the row's own cells were
>   silently dropped, and which of the two an author meant is not the
>   importer's to guess; **every story the importer writes — declared or
>   materialized — and every path-dictionary row it writes get their own
>   `import` events row** (amendment `import-events-cover-stories-and-paths`,
>   §6.2) — a story's entity is its own §4 form `epic:SLUG/SID`, a path row's
>   is its `dictToken`, and neither write is conditional on the epic's own
>   terminal/worklog/terminal-story status, unlike the aggregate row below;
>   a story row is materialized for every S-id
>   the worklog references (`V-` rows are exempt by definition) **in the

### 3. `docs/v0-spec.md` §7 — the R8 row

Before (`docs/v0-spec.md:2693`, the whole row):

> | R8 | Every `events.entity` resolves (grammar + existence) — except `paths`/`config`/`gate-skip` events, instance-scoped by design: their entity is the affected token verbatim (or, for `gate-skip`, a fixed instance token), skipped by event type. **One further exception is scoped by event type *and* token** (amendment `import-tasks-refuse-a-repeat-corpus`): an `import` event whose entity is the corpus fingerprint `corpus:<64 lowercase hex>` names no entity and is exempt from the existence half — the token is the SHA-256 of a corpus's bytes, and §6.2's `import` row makes it the re-import guard's key. The exemption is **narrow on purpose and is a shape check, not a skip**: the entity must match that grammar exactly — `corpus:` followed by exactly 64 characters of `[0-9a-f]` — and an `import` event whose entity merely *starts* `corpus:` without matching it is judged as any other reference and is red. Qualifying on the event type keeps the importer's own rows in scope, since a task row's `#NN` and an epic row's `epic:SLUG` are §4 references R8 must still resolve, and it keeps a genuine artifact of class `corpus` in scope too, no artifact ever receiving an `import` event. **R8's placement is unchanged**: red, in `DBOnly`, so `load` applies the same exemption and a dump carrying a fingerprint row still rebuilds |

After:

> | R8 | Every `events.entity` resolves (grammar + existence) — except `paths`/`config`/`gate-skip` events, instance-scoped by design: their entity is the affected token verbatim (or, for `gate-skip`, a fixed instance token), skipped by event type. **One further exception is scoped by event type *and* token** (amendment `import-tasks-refuse-a-repeat-corpus`): an `import` event whose entity is the corpus fingerprint `corpus:<64 lowercase hex>` names no entity and is exempt from the existence half — the token is the SHA-256 of a corpus's bytes, and §6.2's `import` row makes it the re-import guard's key. The exemption is **narrow on purpose and is a shape check, not a skip**: the entity must match that grammar exactly — `corpus:` followed by exactly 64 characters of `[0-9a-f]` — and an `import` event whose entity merely *starts* `corpus:` without matching it is judged as any other reference and is red. Qualifying on the event type keeps the importer's own rows in scope, since a task row's `#NN` and an epic row's `epic:SLUG` are §4 references R8 must still resolve, and it keeps a genuine artifact of class `corpus` in scope too, no artifact ever receiving an `import` event. **R8's placement is unchanged**: red, in `DBOnly`, so `load` applies the same exemption and a dump carrying a fingerprint row still rebuilds. **A third exemption covers the path-dictionary token** (amendment `import-events-cover-stories-and-paths`), needed once import began writing one `import` row per imported path-dictionary row: `dictToken`'s own form (`CLASS` or `CLASS@SCOPE`) carries no colon and is not a §4 reference at all — `paths`/`config`/`gate-skip` events already skip this token by event name, but the new row's event is `import`, outside that skip. An `import` event whose entity fails the §4 grammar is tried once more as a path-dictionary token, split on `@`, and resolved by **existence against `path_dictionary(class, scope)` directly** — unlike the fingerprint exemption, this one performs the existence check R8 promises, because the token names a real row and not a guard key; an entity that resolves to neither a §4 reference nor a live path-dictionary row is still red. A story's own new entity, `epic:SLUG/SID`, needs no exemption at all — it is an ordinary §4 reference and resolves through the existing story-existence check |

### 4. `docs/v0-spec.md` — status line and revision history

`docs/v0-spec.md:13`: "revision 3.128" → "revision 3.129". The history's
closing line (`docs/v0-spec.md:1459`):

> (rev 3.128) → this revision.

becomes:

> (rev 3.128) → the importer writes an `import` events row per story and per
> path-dictionary row: a rehearsal import left 89 events rows against 199
> imported entities, because the importer wrote one row per task
> unconditionally and one aggregate row per epic that was terminal, received
> worklog rows, or received a terminal story, but **never** a row for a
> story as its own entity or for a path-dictionary row, while
> `docs/migration-guide.md` claimed, wrongly, that "every imported entity
> still gets its events row." The owner ruled by generality: the most
> general contract closes both gaps rather than fitting the one corpus that
> surfaced them, so **every declared or materialized story now gets one
> `import` events row** under its own §4 entity `epic:SLUG/SID`, and **every
> imported path-dictionary row now gets one** under its own `dictToken`.
> Neither write is conditional, unlike the epic's aggregate row, which is
> unchanged. A worklog row still gets none — the §4 grammar has no
> production for one, a structural fact and not a residue this amendment
> leaves behind, and live `worklog add` already folds a worklog write into
> its epic or story's entity the same way import does. **§7's R8 gains one
> further exemption**, narrower and stricter than the corpus-fingerprint one
> it sits beside: a path-dictionary token carries no colon and is not a §4
> reference, so an `import` event naming one is tried against
> `path_dictionary(class, scope)` directly rather than through `ref.Parse`,
> and this exemption checks real existence rather than skipping it, because
> the token names a real row. A story's own new entity needs no exemption —
> it already resolves as an ordinary reference. **R12 needs no change**: its
> DISSOLVED-story clause matches only the epic's aggregate row, never a
> story-shaped entity, so the new per-story rows are invisible to it. No
> schema change, no new verb, no new flag, no new refusal token, no
> exit-code change (`import-events-cover-stories-and-paths`, §6.2, §7,
> §10.1; task **#238**, from the 2026-08-31 import-verification round)
> (rev 3.129) → this revision.

### 5. `docs/migration-guide.md` §5

Before (`docs/migration-guide.md:206-207`):

> Every imported entity still gets its events row, so the audit trail
> stays whole. Synthesized timestamps carry the import's wall clock:

After:

> Every imported task gets its own events row, unconditionally, and so does
> every declared or materialized story and every imported path-dictionary row
> (amendment `import-events-cover-stories-and-paths`). Each epic that is
> terminal, received worklog rows, or received a terminal story gets one
> further, aggregate row carrying the per-worklog-row provenance. A worklog
> row has no events identity of its own — no reference grammar exists for
> one — and live `worklog add` folds it into its epic or story's row the same
> way import does; this is a structural property of the reference grammar,
> not a gap in the audit trail. Synthesized timestamps carry the import's wall clock:

## Riders — checked rather than assumed

- **`docs/v0-test-design.md`** (revision 75 at drafting, `:3`; highest id
  `TC-IMP-120` at `:4165`). Three rows under a new behavior heading `Every
  story and every path row gets an import events row`:

> | TC-IMP-121 | this reference §10.1 / Every story and every path row gets an import events row | contract | cli | a JSON corpus whose `stories[]` declares a **non-terminal, worklog-less** story (`PLANNED`, say) under an epic that is itself non-terminal and receives no worklog rows → `import` → exit 0, and the tracker holds exactly one `import` events row under entity `epic:SLUG/SID`, detail `import PLANNED`; a second leg materializes a story purely from the worklog (no `stories[]` row) and asserts the same shape with the worklog-derived status | spec:§6.2, §10.1; #238 |
> | TC-IMP-122 | this reference §10.1 / Every story and every path row gets an import events row | contract | cli | a JSON corpus's `paths[]` row → `import` → exit 0, and the tracker holds exactly one `import` events row under entity `dictToken(class, scope)`, detail `import <token> -> <root>`; `verify` (full and `--fast`) reports no R8 finding and the dump round-trips through `load` | spec:§6.2, §7, §10.1; #238 |
> | TC-IMP-123 | this reference §10.1 / Every story and every path row gets an import events row | contract | cli | a worklog row still gets no events row of its own: after a corpus with tasks, a story, a path row and worklog rows imports, the ordered list of `events` entities is exactly the fingerprint, the tasks, the stories, the path tokens and the qualifying epics — no worklog-shaped entity — and the DB-only rules (R8 included) stay green; `TC-IMP-31`'s and `TC-IMP-116`'s fixtures run unmodified under the same gate | spec:§6.2, §7, §10.1; #238 |

  Header revision 75 → 76 with the landing date; §13's counts are
  recomputed by `scripts/check-test-design.py`, never by hand.
- **`docs/v0-entity-state-reference.md`: checked, no change needed for this
  amendment specifically.** The entries that describe the importer's overall
  events coverage (`:4111`, the `import` catalog row's SS references; `:4244`,
  `SS-18`) describe `task_links`/`artifact` creation, a question orthogonal
  to whether a story or a path row gets an events row — neither entry claims
  anything about story or path events coverage. `#242`'s rider list below
  covers the entries this amendment does not touch.
- **`scripts/check-doc-links.sh`** runs at landing; this delta adds no
  relative links.
- **The "five sections" / "exactly five" wording is unaffected.** `grep -rn
  "five sections\|exactly five" docs/ internal/ PROMPT.md` (run this session)
  hits `docs/migration-guide.md:158`, `docs/v0-entity-state-reference.md:2365,
  4111, 4244`, and `docs/v0-test-design.md:2412` — every hit describes the
  corpus's **section** count (`paths`, `epics`, `stories`, `tasks`,
  `worklog`) or which link/artifact tables import can populate, neither of
  which this amendment changes: it adds events rows for entities the corpus
  already carries, not a sixth section or a new writable table. `#242`'s
  proposal is the one that must re-check `:4111`, `:4244` and `:2412`, since
  it is the one that gives the JSON reader a new way to write
  `task_artifacts`/`task_links`.
- **`grep -rn "Every imported entity" docs/ internal/ PROMPT.md`** (run this
  session) hits exactly `docs/migration-guide.md:206` (corrected by this
  amendment's Delta item 5) and
  `docs/research/2026-09-03-import-contract-options.md:20` (a quotation
  inside the research document itself, which this amendment does not edit).

## Evidence

The design is the one adopted in
`docs/research/2026-09-03-import-contract-options.md` §1 in full: §1.1–§1.3
(the guide's overclaim and the per-kind survey, re-derived in this session),
§1.4 (no `verify` rule enforces the general invariant), §1.5 (why a worklog
row is structurally exempt), §1.6 (the three options and their trade-offs;
option A adopted), §1.7 (no interaction with the corpus-fingerprint guard).
This session additionally found and corrected §1.6's own claim that "R8 needs
no change" for path rows — re-derived against `internal/rules/rules.go` and
`internal/ref/ref.go`, `dictToken`'s no-colon form does not parse as a §4
reference, so the path half needs the new, narrower R8 exemption item 4
above specifies; the research's reasoning holds unmodified for the story
half.

## Status

Status: **accepted by the owner, 2026-09-03 (text accepted together with
`corpus-tasks-carry-links-and-artifacts`; ruled in principle the same day by
generality); applied 2026-09-03** — **applied in commit `cbbfa4e`** · task **#238** ("89 events rows in
the dump against 199 imported entities (stories, worklog rows and path rows
get none)"), homed to epic `pilot-rework` (story S3) · review tier **FULL**
(plan §5, D-EP7)

The owner's ruling of 2026-09-03, recorded here in English by meaning:
**option A of §1.6 is adopted** — the importer writes the missing per-story
and per-path `import` events rows — on the stated principle "prefer the most
general contract over one shaped by a single pilot." Option B (narrow the
guide's sentence to today's behavior, no code change) and option C (close
only the path asymmetry, document the story residue) were both available and
both declined, since either would leave an entity kind uncovered by no
reason other than that the importer had not yet been made to cover it.

## Drafter's notes

1. **The R8 fix is new relative to the cited research.** §1.6's "without
   touching R8" reasoning is correct for the story half (a §4 reference that
   now resolves because the row exists) and incorrect for the path half (the
   token was never a §4 reference to begin with, and the existing carve-out
   exempts it only by event name, which the new `import`-event row does not
   share). This proposal's item 4 and the R8 delta above are this session's
   correction, not a restatement of the research; the owner has ruled on the
   *contract* (option A), not on this specific mechanism, which is new
   normative and code text this amendment introduces to make option A
   actually land green.
2. **Detail-string adaptation, stated rather than silently chosen.** The
   brief that produced this proposal asked for detail forms "mirroring the
   task row's `import <status> (date:<source>)` convention." Neither a story
   row nor a path row carries a date/source concept of its own (`stories`
   has no timestamp column; `path_dictionary` has no date column either), so
   the mirroring is of the **verb prefix and status/token content**, not the
   literal template: stories get `import <status>`, paths get `import
   <token> -> <root>` (adapting live `paths set`'s own `setDetail` "set
   TOKEN -> ROOT" shape for a first set, since import never overwrites an
   existing path row). This is a judgment call the owner can overturn in one
   word; the code and the test rows change together if so.
3. **Scope check against #242.** This amendment and its sibling both touch
   §6.2's `import` cell by appending at its end; #242 lands second and its
   own Before block (in that sibling proposal) is written to anchor after
   this amendment's appended clause, not after the pre-#238 text.

## Application addendum (2026-09-03)

Applied 2026-09-03 — 6 files edited and 3 added: `docs/v0-spec.md`,
`docs/migration-guide.md`, `docs/v0-test-design.md`,
`internal/verb/import_insert.go`, `internal/rules/rules.go`,
`internal/verb/import_test.go` (two call-site updates and one assertion,
item 6), plus `internal/verb/fuzz_pathroot_test.go`'s one call site, and the
new `internal/verb/import_events_cover_test.go`,
`internal/rules/r8_path_token_test.go` and
`internal/load/r8_path_token_test.go`, and this proposal. The citations below
are the **landed** ones, re-derived from the edited files.

1. **Spec: revision 3.129.** `docs/v0-spec.md:13` reads "DRAFT, revision
   3.129 — for owner review."; the history entry opens at `:1459` (`(rev
   3.128) → the importer writes an `import` events row per story and per…`)
   and the history's closing line "(rev 3.129) → this revision." is at
   `:1488`. The §6.2 `import` cell is the single table line at `:2551`, its
   new clause appended after the duplicate-key sentence exactly as the delta
   specified — no sibling had landed, so the anchor was the drafted one. The
   rewritten R8 row is the single table line at `:2722`. §10.1's new clause
   opens at `:3494`, inside the existing importer-obligations bullet and
   ahead of the story-materialization clause the delta named as the anchor.
   Every Before block matched the file verbatim; none had to be improvised.
2. **Guide: §5's closing sentence.** `docs/migration-guide.md:206-214` now
   carries the corrected sentence: per-task, per-story and per-path rows
   unconditional, the epic aggregate separate, and the worklog row's absence
   stated as a property of the reference grammar. No link was added;
   `scripts/check-doc-links.sh` ran at landing and passed.
3. **Test-design: revision 76.** `docs/v0-test-design.md:3` reads "Revision
   76, 2026-09-03."; the revision-76 paragraph opens at `:1271`; rows
   `TC-IMP-121`, `TC-IMP-122` and `TC-IMP-123` landed at `:4191-4193`,
   appended to the TC-IMP table after `TC-IMP-120` (`:4190`), verbatim from
   the rider. §13's figures, recomputed by `scripts/check-test-design.py` and
   never by hand, read **1834 cases** / `contract` 1608 at `:4479-4480` and
   `TC-IMP | 123` at `:4494`.
4. **Code — the importer.** `insertPaths`
   (`internal/verb/import_insert.go:480`) returns `([]Event, error)` and
   appends `Event{Entity: dictToken(class, scope), Event: evImport, Detail:
   "import <token> -> <root>"}` after each successful INSERT, using the
   **bounded** root `boundRoot` returned and not the corpus's raw one, then
   sorts by entity. `insertExplicitStories` (`:838`) and `materializeStories`
   (`:904`) each return `([]Event, error)` and append `Event{Entity:
   storyEntity(...), Event: evImport, Detail: "import <status>"}` after their
   own INSERT, using the `status` variable each already computed;
   `insertStories` (`:805`) concatenates the two and sorts by entity.
   `im.insert` (`:391`) takes both slices from the call sites that were
   already there and assembles `[corpusEvent, taskEvents…, storyEvents…,
   pathEvents…, epicEvents…]` at `:425-428`, so every row lands in the one
   transaction `mutateInTx` commits. `epicEvents`, `insertTasks`,
   `guardRepeatCorpus` and `internal/schema/ddl.sql` were **not touched**,
   and `schema.Version` stays 1.
5. **Code — R8.** The new exemption is `importNamesAPathToken`
   (`internal/rules/rules.go:275`), which qualifies on the event name and
   delegates to `pathTokenExists` (`:288`) — a single `SELECT 1 FROM
   path_dictionary WHERE class = ? AND scope = ?` after `strings.Cut(entity,
   "@")`, the token's own separator. It is reached only from the
   `ref.Parse` failure branch, now inside `r8Judge` (`:222`), the per-row
   verdict `r8` (`:186`) calls at `:206`. The corpus-fingerprint exemption
   (`:230`) and the `WHERE event NOT IN ('paths', 'config', 'gate-skip')`
   skip (`:194`) are unchanged, and R12 was not touched.
6. **Tests.** New `internal/verb/import_events_cover_test.go`:
   `TestImportWritesAnEventsRowPerStory` (`:58`, TC-IMP-121 — the declared
   non-terminal story under a bare epic, the worklog-materialized story with
   its derived status, and a third leg pinning that a story already in the
   instance records nothing), `TestImportWritesAnEventsRowPerPathRow`
   (`:135`, TC-IMP-122 — both token shapes, `CLASS@SCOPE` and the scope-less
   `CLASS`, with their details) and `TestImportWritesNoEventsRowPerWorklogRow`
   (`:164`, TC-IMP-123 — a corpus of one of every kind, asserting the WHOLE
   ordered entity list of the batch's `import` rows and the epic aggregate's
   unchanged source map). New `internal/rules/r8_path_token_test.go`:
   `TestR8PathTokenExemption` (`:59`, nine cases — two green tokens naming
   live rows, four red ones covering a missing row, a wrong scope and a
   non-`import` event, the `paths`-event skip and the fingerprint exemption
   both re-pinned, and a malformed `import` entity still red) and
   `TestR8NumericPathClassResolvesAsATask` (`:120`, the stated numeric-class
   residue, pinned rather than left to be rediscovered). New
   `internal/load/r8_path_token_test.go`:
   `TestPathTokenImportRowRebuilds` (`:18`, the `load` half — a dump carrying
   both token shapes rebuilds byte-identically through `DBOnly`).
   `internal/cli/testdata/import.txtar` needed **no change** and now covers
   the new R8 exemption end to end: its corpus carries a `paths[]` row and two
   `stories[]` rows, and it runs `selftracked verify` both full and `--fast`.
7. **Existing assertions updated — one, and it is a query and not a count.**
   `internal/verb/import_test.go:653`'s INV-446 assertion ("want 3 epic import
   events") counted `entity LIKE 'epic:%'`, which a story's new
   `epic:SLUG/SID` entity also matches; it went from 6 back to 3 by narrowing
   the query with `AND entity NOT LIKE '%/%'` rather than by restating the
   number, because the assertion's subject is the EPIC aggregate rows and
   conflating the two counts would have lost that. **Judgment call.** The
   same file's `:1645` assertion (`0` epic rows for a bare epic) needed no
   change — its corpus carries no story. Two call sites changed shape only:
   `internal/verb/import_test.go:1926, :1939` and
   `internal/verb/fuzz_pathroot_test.go:276`. `queryString`
   (`internal/verb/import_test.go:120`) gained `args ...any` so a test can
   bind a token; every existing caller is unaffected.
8. **Riders.** Applied: the test-design rows and revision (item 3), the guide
   sentence (item 2). Declined, with the reason: `scripts/check-doc-links.sh`
   — no relative link added, and the gate passed. The "five sections" /
   "exactly five" sweep — re-run at application, every hit still describes the
   corpus's section count or which link/artifact tables import can populate,
   neither of which changed. `grep -rn "Every imported entity"` — re-run at
   application, the only remaining hit is
   `docs/research/2026-09-03-import-contract-options.md:20`, a quotation
   inside the research document, which this amendment does not edit.
9. **Two things decided at application, both flagged.** (a) **Judgment
   call:** the sort is `slices.SortFunc` with `strings.Compare`, not the
   proposal's `sort.Slice` — the same total order on `Entity`, in the idiom
   `internal/verb` already uses (`prime.go:545`) and the one `make lint`
   accepts. (b) **Judgment call:** `docs/v0-entity-state-reference.md:4111`
   was re-read at application and left unchanged, as the rider says — but the
   rider's stated reason does not hold for the whole cell. Its R12 column ends
   "plus the `import` events rows the importer must write, now one **per
   imported task** and one per **epic** that is terminal, received worklog
   rows, or received terminal story rows (rev 3.53; …)", which is an
   enumeration of the importer's events rows, not a `task_links`/`artifact`
   claim. It is rev-anchored and non-exclusive — both obligations it names
   still hold — so it is now **incomplete rather than false**, and correcting
   it is scope this amendment's Delta does not carry. Surfaced here for the
   owner rather than edited silently.
10. **Gates.** `make lint` → exit 0 ("0 issues."). `make gates` → exit 0
    (build, vet, test, lint, fix-check, vuln, check-pins, check-copies,
    check-hook-fence, check-doc-links, check-test-design — "OK: 1834 cases,
    28 prefixes … by class: char=176, contract=1608, regression=50" — test-e2e
    and binaries). `./bin/selftracked verify` → exit 0, **0 violation(s), 19
    advisory**, identical to the pre-change baseline taken in the same
    session; the tracked instance holds no imported path or story rows, so
    the change is additive to future imports and moves nothing here.
11. **Post-verification fixes (2026-09-03).** An independent verification of
    the landing raised four findings, all adjudicated as fixes and applied
    here. **F1 — R8's path-token fallback split on the first `@` only.** The
    import door applies no shape rule to a path class (`insertPaths`,
    `internal/verb/import_insert.go:480`), so a corpus may supply a class
    that itself contains `@`; `dictToken("a@b", "")` is `"a@b"`, and the
    single leftmost `strings.Cut` read it as class `a` / scope `b`, found no
    row, and flagged the importer's own events row — `verify` red and `load`
    refusing the very dump the import had just written. **Decision: every
    split point is now tried** — the scope-less reading first, then each `@`
    as the boundary, left to right — and the token resolves if ANY of them
    names a live row (`pathTokenSplits`, `internal/rules/rules.go:293`;
    `pathTokenExists`, `:313`). This adds **no new refusal**: a token whose
    every reading names nothing is still red, pinned by
    `internal/rules/r8_path_token_test.go:94`. The **spec text is unchanged**
    — §7's R8 row says "split on `@`" and fixes no position, so which split
    is implementation, not contract. New cases:
    `internal/rules/r8_path_token_test.go:89` (a class containing `@`), `:90`
    and `:91` (the leftmost and rightmost boundaries of `a@b@c`), `:94` (no
    split resolves), and the importer half at
    `internal/verb/import_events_cover_test.go:140` and `:151`, whose
    `assertDBGreen` is the end-to-end pin. `internal/load/r8_path_token_test.go`
    carries no case table and needed no mirror. **Residue, recorded and not
    fixed here:** a class containing `@` is addressable by no live `paths`
    verb token — `classScope` (`internal/verb/dict.go:84`) cuts on the first
    `@`, so `paths set a@b …` names class `a` scope `b`. Such a row can be
    imported and now verifies, but only `import` can create it and no verb can
    name it afterwards. Whether the import door should refuse a class
    containing `@` instead is a contract question this fix does not answer.
    **F2 — the entity-state reference's events-obligations cell**
    (`docs/v0-entity-state-reference.md:4127`) said "Three" and enumerated
    (1)–(3); it now says "Five" and carries clauses (4) per story and (5) per
    path-dictionary row, rev-anchored to 3.129. This is the correction item
    9(b) flagged for the owner rather than making silently. **F3 — R12's
    `import` comment** (`internal/rules/rules.go:437`) named only the task and
    epic rows; it now names the story and path rows too, and attributes the
    detail map to the epic row specifically. **F4 — `TC-IMP-123`'s
    description** promised a pin the landed test does not perform: it drives
    its own corpus and asserts the whole ordered entity list, rather than
    re-running `TC-IMP-31`'s and `TC-IMP-116`'s fixtures and diffing their
    `verify` output. **The row text was changed at application to describe the
    landed pin** (`docs/v0-test-design.md:4193`), and the same wording was
    mirrored into this proposal's Delta block (`:334`) so the two agree —
    precedent: `worklog-mixed-increments-shape-is-refused`'s TC-IMP-118 note.
    The row keeps its id, class and every other column. Gates after all four:
    `make lint` exit 0 ("0 issues."), `make gates` exit 0 (1834 cases,
    contract 1608, `TC-IMP | 123` — unchanged, no row added or removed),
    `./bin/selftracked verify` exit 0, **0 violation(s), 19 advisory**.
