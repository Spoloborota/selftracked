# Change: a repeat corpus is refused, and `dup_of`'s corpus rule is written down

Target: `docs/v0-spec.md` §5's data-model DDL — a new `-- 5.10 import_log` block inside the
DDL fence that closes at `docs/v0-spec.md:2028`, after §5.9's `events` comment (`:2027`) —
plus §6.2's `import` catalog cell (`:2433`), §10.1's importer-obligations bullet (heading at
`:3369`, the `worklog-exists` clause at `:3398-3404`), the status line (`:13`) and the
revision history's closing line (`:1370`). Revision bump: **revision next** at application
time (3.125 is current at drafting) — "next" because two sibling S2 amendments land in the
same batch. Riders: `docs/v0-test-design.md` (`TC-IMP-116`, `TC-IMP-117`; revision 72 at
drafting, `:3`), `docs/migration-guide.md` §7.1 (`:277-286`), and the code —
`internal/verb/import.go`, `internal/schema/ddl.sql`, `internal/dump/serialize.go` and §8.6's
version machinery, with their tests.

**This amendment changes the canonical DDL and therefore carries the project's first
schema-version bump** (item 5 below) — the one part of the ruled design whose full cost may
not have been in front of the owner.

## Why

Task **#239**'s create event, in the tracked trail at `.selftracked/dump.sql:1845`, states the
finding from the 2026-08-31 import-verification round:

> Importer: task inserts have no collision guard on re-import, and dup_of resolves as a raw
> task id; note: Latent defect, import-verification 2026-08-31 (code read:
> internal/verb/import_insert.go:956-961, :985 — line numbers as reported, re-derive before
> fixing). A corpus whose paths/epics/stories do not collide re-imports every task silently at
> exit 0, and dup_of — resolved against raw ids rather than corpus positions — would mis-link
> the second batch's duplicates onto the first batch's canonicals; R7 checks symmetry, not
> identity.

**The first half is confirmed.** `insertTasks` runs one `INSERT INTO tasks (...) RETURNING id`
per corpus row with no pre-check for an already-present equivalent
(`internal/verb/import_insert.go:955-961`, re-opened this session), and `tasks.title` carries
no uniqueness constraint of any kind (`docs/v0-spec.md:1813-1828`). Every other entity the
importer writes has a collision door — `epic-exists` (`internal/verb/import_insert.go:483`),
`story-exists` (`:746`), `worklog-exists` (`:1039`, spec text at `docs/v0-spec.md:3398-3404`)
— and tasks have none, so a byte-identical corpus imported twice inserts every task twice at
exit 0 (reproduced live, research §1).

**The second half is refuted.** `validateDupTarget` resolves `dup_of` with `SELECT status FROM
tasks WHERE id = ?` (`internal/verb/import_insert.go:985`) against an **absolute,
already-present** id, and its comment says why: "a corpus author cannot know a batch
AUTOINCREMENT id, so it points at an already-present task" (`:977-982`). On a re-run both
duplicate rows link to the same *correct* canonical, which `task_links`' primary key
`(from_task, to_task, type)` (`docs/v0-spec.md:1856`) makes a legal shape R7 stays green on.
The defect is the missing guard, in full — and the rule the code relies on lives only in that
comment: the spec's `dup_of` prose is the live door's (`:1829-1832`).

## What changes

1. **The corpus is fingerprinted.** After `readCorpus` returns
   (`internal/verb/import.go:271-274` — so after the `timeout` refusal at `:233-237`, the
   `too-large` refusal at `:248-251` and the UTF-8 refusal at `:252-255`), the corpus bytes
   **as read** are hashed with SHA-256.
2. **`import_log` records every committed import, in the import's own transaction.** New table
   `import_log(sha256 TEXT PRIMARY KEY, file TEXT NOT NULL, imported_at TEXT NOT NULL)`. The
   collision check is the first statement inside the write transaction
   (`internal/verb/import.go:302-304`), ahead of every INSERT, and the recording row is
   written in that same transaction — atomic, so a refused corpus writes nothing. `file` is
   the **basename**, bounded (`bounded`, `internal/verb/tasks.go:1426`): a path is not stored,
   the dump being published and a path carrying a home directory.
3. **A repeat is refused.** A hash already present is refused
   `{"code":"corpus-already-imported"}`, exit 1, the whole batch rejected before any row is
   written — the `worklog-exists` shape exactly. Every importer refusal exits 1 and is
   distinguished only by its `code` (`refuse`, `internal/verb/tasks.go:117-119`; `refusal =
   1`, `internal/verb/pipeline.go:36`), so this token adds a name, not a status; the message
   names the recorded basename and the earlier `imported_at`. **No `--force` flag.**
4. **`dup_of`'s corpus rule becomes spec prose**, unchanged in substance: in a corpus it names
   a task **already present**, never a position in the same batch.
5. **The schema version moves to 2, and this is the amendment that moves it.** §8.5's load
   gate requires a dump's DDL block to **byte-equal the compiled-in canonical DDL** for that
   dump's version — "not 'look valid', byte-equal" (`docs/v0-spec.md:2895-2896`) — and an
   unknown table is a hard exit-2 refusal (`:2902`), so a new table cannot ride under version
   1: every already-committed dump would stop loading. §8.6 states what version 2 costs —
   canonical DDL(k), loader whitelist(k) and a row transform `T_k: rows(k) → rows(k+1)` per
   historical version (`:2972-2974`) — against v0's position that "the first transform is
   written when version 2 exists" (`:3057-3058`). `T_1` is trivial, but DDL(1)+DDL(2),
   whitelist(2) and the golden-corpus fixture are real work this authorises. The contrasting
   precedent: `one-name-for-the-criterion-field` states "the dump's DDL is byte-equal before
   and after (§8.5), so no dump migrates and no schema version moves" (`:2427`) — a change
   with no DDL delta; this is not.
6. **The dump gains the table.** The serializer walks an explicit fixed table list
   (`internal/dump/serialize.go:43-93`; `events` last, §8.1 at `docs/v0-spec.md:2666-2667`),
   so a table absent from it is not serialized at all. `import_log` is **added** immediately
   before `events`, `ORDER BY sha256` (its full PK): the dump is what a clone rebuilds from,
   and a guard a `load` reset would bind only the machine that imported. Determinism holds —
   one line per import, ordered by the PK; the cost is a basename and a UTC timestamp per
   import round in the tracked dump.

## What does not change

- **`dup_of`'s resolution** stays a raw, absolute, already-present task id
  (`internal/verb/import_insert.go:983-997`); option D of the research — redefining it as a
  corpus position — is **not** adopted: it would remove the one case the field exists for and
  would not stop the duplication. **Delta rounds** are likewise unaffected — different bytes,
  different hash, so §7.1's sanctioned children-only repeat
  (`docs/migration-guide.md:277-286`) still lands.
- **No new verb, flag, exit code or `verify` rule** — no rule reads `import_log`, and R7 keeps
  its subject. A corpus refused for emptiness (`internal/verb/import.go:283-285`) or by
  `validate` (`:286-288`) never reaches the transaction, so it is never recorded and never
  later refused as a repeat.
- **The limit, stated rather than glossed: byte-identical repeats only.** A corpus reformatted
  by one character still lands; option B (an opt-in per-task natural key) was rejected because
  it protects no corpus that declares none.

## Delta at application (exact text)

### 1. `docs/v0-spec.md` §5 — the new table

Inserted inside the data-model DDL fence, after §5.9's closing comment line
(`docs/v0-spec.md:2027`) and before the fence at `docs/v0-spec.md:2028`. Before:

> ```
> -- this is what makes the trail, not the column, the ratification record.
> ```
> ```

After:

> ```
> -- this is what makes the trail, not the column, the ratification record.
>
> -- 5.10 import_log: one row per corpus `import` actually committed (amendment
> -- `import-tasks-refuse-a-repeat-corpus`). The key is the SHA-256 of the corpus
> -- BYTES AS READ; `file` is its base name, bounded (never the path — the dump is
> -- published and a path carries a home directory); `imported_at` is the import
> -- moment. The row is written in the import's own transaction, and a hash already
> -- present refuses the whole batch before any row is written. Bookkeeping, not an
> -- entity: no verb and no `verify` rule reads it, and it carries no append-only
> -- trigger — a wrong row is repaired through the §8.5 `load --force` door. It IS
> -- serialized (§8.1, before `events`, ORDER BY sha256), a guard a `load` reset
> -- otherwise binding only the machine that imported.
> CREATE TABLE import_log (
>   sha256 TEXT PRIMARY KEY,
>   file TEXT NOT NULL,
>   imported_at TEXT NOT NULL
> ) STRICT, WITHOUT ROWID;
> ```

### 2. `docs/v0-spec.md` §6.2 — the `import` cell

Appended at the end of the cell (`docs/v0-spec.md:2433`). Before, the cell's closing sentence:

> A comment that opens and closes on **one line** is that one line's block, and a heading or a row written on it is not hidden by it: the reader's heading grammar requires the line to begin with `## ` and its row grammar a leading `\|`, so `<!-- ## tasks -->` is read as neither and keeps the refusal it already meets. |

After (the same sentence, then the new clause, the cell's closing `|` moving to the end):

> A comment that opens and closes on **one line** is that one line's block, and a heading or a row written on it is not hidden by it: the reader's heading grammar requires the line to begin with `## ` and its row grammar a leading `\|`, so `<!-- ## tasks -->` is read as neither and keeps the refusal it already meets. **A corpus this instance has already imported is refused** (amendment `import-tasks-refuse-a-repeat-corpus`): the corpus bytes as read are hashed with SHA-256, and a hash already recorded in `import_log` (§5.10) is refused — `{"code":"corpus-already-imported"}`, exit 1, the whole batch rejected before any row is written — the message naming the recorded base name (**bounded**, §11.1) and the moment of the earlier import. `tasks[]` is why the door is needed: every other entity the importer writes has a collision door (`epic-exists`, `story-exists`, `worklog-exists`) while a task row has no natural key and no uniqueness constraint (§5.5), so a corpus run twice inserted every task twice at exit 0. The check and the record share the import's own transaction, so a refused batch records nothing and a committed one is recorded exactly once. The bar is **byte identity, and the clause claims nothing more**: a corpus edited by one character re-asserts the same tasks under a different hash and still lands — which is also what keeps §10's sanctioned delta round working, a second pass over a moved corpus differing in bytes by construction. There is **no override flag**: a corpus that should land is a different corpus, and an override would restore the silent duplication this door exists to end. |

### 3. `docs/v0-spec.md` §10.1 — the importer-obligations bullet

The insertion point is the clause that states the importer's one entity-level idempotence
guard (`docs/v0-spec.md:3398-3404`), immediately after it. Before, the two lines the insertion
sits between (`:3404-3405`):

>   second time could never be withdrawn; rows
>   "slated as a future increment" map to epic homing, not to `park`; source

After:

>   second time could never be withdrawn; **the corpus as a whole carries the same
>   guard** (amendment `import-tasks-refuse-a-repeat-corpus`) — its SHA-256 is recorded
>   in `import_log` (§5.10) inside the import's own transaction, and a corpus whose
>   bytes were imported before is refused `{"code":"corpus-already-imported"}` at exit
>   1 before any row is written, a task row having no natural key to collide on, so
>   that a repeat duplicated every task it declared, silently, at exit 0; **in a
>   corpus, `dup_of` names a task that is already present** — never a position in the
>   same batch, a corpus author being unable to predict an AUTOINCREMENT id the insert
>   has not yet assigned — so one resolving to no task, or to a task itself DUPLICATE,
>   is refused `dup-target` before the insert; rows
>   "slated as a future increment" map to epic homing, not to `park`; source

### 4. `docs/v0-spec.md` — status line and revision history

`docs/v0-spec.md:13`: "revision 3.125" → the next revision. The history's closing line
(`docs/v0-spec.md:1370`) becomes, in the established shape (`<prev>` being the revision this
one follows):

> (rev \<prev\>) → a repeat corpus is refused, and `dup_of`'s corpus rule is written down:
> every entity the importer writes had a collision door —
> `epic-exists`, `story-exists`, `worklog-exists` — except tasks, which carry no
> natural key and no uniqueness constraint, so a corpus run twice inserted every task it
> declared a second time at exit 0, with nothing red anywhere. The corpus is now
> **fingerprinted**: its bytes as read are hashed with SHA-256, recorded with the corpus's
> base name and the import moment in the new `import_log` table (§5.10) inside the import's
> own transaction, and a hash already present refuses the batch —
> `{"code":"corpus-already-imported"}`, exit 1 — before any row is written, check
> and record being atomic so a refused corpus records nothing. The bar is **byte identity and
> the clause claims nothing more**: a corpus edited by one character still lands, which is
> also what keeps §10's sanctioned delta round working, and there is no override flag. The
> reported second half of the defect is **refuted rather than fixed**: `dup_of` resolves
> against a raw, absolute, already-present task id and targets the correct canonical even
> across an accidental re-run, so the field is unchanged and only its rule moves, out of a
> code comment into §10.1: in a corpus it names a task already present and never a position in
> the same batch, a corpus author being unable to predict an AUTOINCREMENT id the insert has
> not yet assigned. The new table is serialized (§8.1, before `events`, ORDER BY its primary
> key), a guard a
> `load` reset would otherwise bind only to the machine that imported. This is the first
> change to the canonical DDL and therefore the first **schema version bump** — §8.5's
> byte-equal DDL gate makes it unavoidable — so §8.6's machinery (DDL(k), whitelist(k), the
> transform, the golden corpus per version) is exercised for the first time, with a transform
> that adds no rows. No new verb, no new flag, no exit-code change, no
> `verify` rule (`import-tasks-refuse-a-repeat-corpus`, §5, §6.2, §10.1; task **#239**,
> from the 2026-08-31 import-verification round)
> (rev \<next\>) → this revision.

## Riders — checked rather than assumed

- **`docs/v0-test-design.md`** (revision 72 at drafting, `:3`; highest id `TC-IMP-115` at
  `:4095`). Two `TC-IMP` rows under a new behavior heading `Re-importing the same corpus`, per
  the `Re-declaring an epic` precedent (`:4035-4036`):

> | TC-IMP-116 | this reference §10.1 / Re-importing the same corpus | contract | cli | a corpus with a `tasks[]` row imported twice, byte-identical → second `import` → `{"code":"corpus-already-imported"}`, exit 1, the message naming the recorded base name and the earlier import moment; the tracker holds exactly one task row and no second `import_log` row | spec:§6.2, §5.10; #239 |
> | TC-IMP-117 | this reference §10.1 / Re-importing the same corpus | contract | cli | the delta round stays green: a second corpus differing in bytes (a further children-only round under the same epic) → `import` → exit 0, its rows inserted, a second `import_log` row recorded; the guard is byte identity and not logical similarity | spec:§6.2, §10; #239 |

  Header revision 72 → next with the landing date; §13's counts are recomputed by
  `scripts/check-test-design.py`, never by hand.
- **`docs/v0-entity-state-reference.md`: no change** — checked: `import_log` holds no entity,
  and no entity moves between states.
- **`docs/migration-guide.md` §7.1** (`:277-286`) gains one sentence: the repeat it sanctions
  is a **delta** round, and a re-run of an unmodified corpus file is now refused
  `corpus-already-imported` — without it the guide describes a repeat the door no longer
  accepts. **`scripts/check-doc-links.sh`** runs at landing; these deltas add no links.

## Evidence

The design is the one adopted in `docs/research/2026-09-02-importer-defect-batch-options.md`:
**§1** (code path re-derived; the two live reproductions — the double insert, and the
cross-batch `dup_of` case that refutes the mis-link framing), **§1.1** (the spec's silence),
**§1.2 A–D** (the adopted option and the three rejections), **§4** (the token vocabulary and
exit 1).

## Status

Status: **drafted 2026-09-02; design ruled by the owner 2026-09-02 (option A of the options
research); proposal text not yet accepted** · task **#239** ("Importer: task inserts have no
collision guard on re-import, and dup_of resolves as a raw task id"), homed to epic
`pilot-rework` (story S2) · review tier **FULL** (plan §5, D-EP7)

The owner's ruling of 2026-09-02, recorded here in English by meaning: **option A is adopted**
— a corpus-fingerprint guard, a new `import_log` table and the new refusal token
`corpus-already-imported` — and `dup_of` keeps its raw-id resolution, its corpus-time rule
promoted from the code comment into spec prose. The story S2 DoD clause "dup_of resolved per
corpus position not raw id" is **withdrawn by the owner**: the research refuted the mis-link
claim, and a positional `dup_of` would remove a case the design supports on purpose. Where a
corpus is ambiguous, the owner chose refusal-and-ask-the-author over guessing.

## Drafter's notes

1. **The schema-version bump is the fork worth the owner's attention** (item 5): option A was
   ruled as "a corpus-fingerprint guard", and what it costs is version 2 and the whole of
   §8.6's machinery. If that price is refused, a table-free shape exists and is **not**
   proposed here: the hash could ride in the existing `import` events rows' detail — no DDL
   and no version move, at the cost of a bookkeeping fact living as trail text behind a
   string-matching guard.
2. **Landing order.** The three S2 amendments land in sequence; the applier assigns 3.126 /
   3.127 / 3.128 in landing order, replaces `<prev>`/`<next>` with the actual numbers, and
   assigns the test-design revisions and `TC-IMP` ids contiguously from the then-current
   highest. The §6.2 delta is an **append**, so if a sibling lands first the anchor is that
   sibling's final sentence.
