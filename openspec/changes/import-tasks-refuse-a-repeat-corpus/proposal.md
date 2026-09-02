# Change: a repeat corpus is refused, and `dup_of`'s corpus rule is written down

Target: `docs/v0-spec.md` §7's **R8** row (`:2604`), §6.2's `import` catalog cell (`:2433`),
§10.1's importer-obligations bullet (the `worklog-exists` clause at `:3398-3404`), the status
line (`:13`) and the revision history's closing line (`:1370`). Revision bump: **revision
next** at application time (3.125 is current at drafting, `:13`) — "next" because two sibling
S2 amendments land in the same batch. Riders: `docs/v0-test-design.md` (`TC-IMP-116`,
`TC-IMP-117`, `TC-IMP-120`; revision 72 at drafting, `:3`), `docs/migration-guide.md` §7.1
(`:277-286`), and the code — `internal/verb/import.go`, `internal/verb/import_insert.go`,
`internal/rules/rules.go`, with their tests. **No new table, no DDL change, no schema-version
bump**: the fingerprint is an `events` row.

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
importer writes has a collision door — `epic-exists`, `story-exists`, `worklog-exists`
(`docs/v0-spec.md:3398-3404`) — and tasks have none, so a byte-identical corpus imported twice
inserts every task twice at exit 0 (reproduced live, research §1).

**The second half is refuted.** `validateDupTarget` resolves `dup_of` with `SELECT status FROM
tasks WHERE id = ?` (`internal/verb/import_insert.go:985`) against an **absolute,
already-present** id, and its comment says why: "a corpus author cannot know a batch
AUTOINCREMENT id, so it points at an already-present task" (`:978-979`). On a re-run both
duplicate rows link to the same *correct* canonical, which `task_links`' primary key
`(from_task, to_task, type)` (`docs/v0-spec.md:1856`) makes a legal shape R7 stays green on.
The defect is the missing guard, in full — and the rule the code relies on lives only in that
comment: the spec's `dup_of` prose is the live door's (`:1829-1832`).

## What changes

1. **The corpus is fingerprinted.** After `readCorpus` returns
   (`internal/verb/import.go:271-274` — so after the `timeout` refusal at `:233-237`, the
   `too-large` at `:248-251` and the UTF-8 one at `:252-255`), the corpus bytes **as read** are
   hashed with SHA-256, rendered as 64 lowercase hex digits.
2. **The registry is the `events` table, not a new one.** The token
   `corpus:<64 lowercase hex>` is the entity; the event name is the importer's existing
   `import`, already in the `event` CHECK list (`internal/schema/ddl.sql:201-204`), and
   `events_entity` (`:207`) is the index the equality lookup rides. `detail` is
   `<format> corpus <bounded basename>` — e.g. `json corpus tasks.json`: the format token
   (`md-table` or `json`) is a two-value vocabulary a reader needs to reproduce the import, and
   the **basename** is bounded at 40 runes (`bounded`, `internal/verb/tasks.go:1426`) because a
   path carries a home directory into a published dump. Deliberately **not** the counts line —
   it grows with every future corpus section, and the counts are derivable from the rows.
3. **The check and the record share the import's transaction.** The lookup — `SELECT at FROM
   events WHERE entity = ? AND event = 'import'` — is the first statement inside `im.insert`
   (`internal/verb/import_insert.go:390-395`), ahead of `insertPaths` and every other INSERT;
   the recording `Event` is **prepended** to the slice `insert` returns (`:410`), which
   `mutateInTx` writes inside the same transaction as the per-task (`:969-970`) and per-epic
   (`:1106-1109`) import rows (`internal/verb/pipeline.go:239-252`). Atomic both ways: a
   refused corpus records nothing, a committed one is recorded exactly once.
4. **A repeat is refused** `{"code":"corpus-already-imported"}`, exit 1, the whole batch
   rejected before any row is written — the `worklog-exists` shape exactly. Every importer
   refusal exits 1 and is distinguished only by its `code` (`refuse`,
   `internal/verb/tasks.go:117-119`; `refusal = 1`, `internal/verb/pipeline.go:36`), so this
   token adds a name, not a status; the message names the bounded basename and the earlier
   `at`. **No `--force` flag.**
5. **§7's R8 gains a fourth carve-out, and this is the amendment's one rule change.** R8 is
   "every `events.entity` resolves (grammar + existence)", skipping `paths`/`config`/`gate-skip`
   **by event type** (`docs/v0-spec.md:2604`; `internal/rules/rules.go:164-165`). A `corpus:`
   token *parses* — `ref.Parse` reads any `HEAD:REST` as an artifact reference
   (`internal/ref/ref.go:88-95,136-139`) — then **fails existence**, `refExists` querying
   `artifacts WHERE class='corpus' AND scope='' AND relpath=<hex>` (`internal/rules/rules.go:212-214`). Without the
   carve-out every tracker that imported once goes red **and its dump stops loading**: R8 is in
   `DBOnly` (`:25-33`), which `load` runs at `internal/load/build.go:231`.
6. **`dup_of`'s corpus rule becomes spec prose**, unchanged in substance: in a corpus it names
   a task **already present**, never a position in the same batch.

## What does not change

- **The schema.** `schema.Version` stays **1** (`internal/schema/schema.go:28`) — no table, no
  column, no CHECK, no index — so §8.6's version machinery (DDL(k), loader whitelist(k), the
  transform `T_k`, the per-version golden corpus) is **not** exercised here.
- **`internal/schema/ddl.sql` is not touched, comments included.** §8.5 requires a dump's DDL
  block to byte-equal the compiled-in canonical DDL — "not 'look valid', byte-equal"
  (`docs/v0-spec.md:2895-2896`) — and the dump carries that file's comments verbatim
  (`.selftracked/dump.sql:198` against `internal/schema/ddl.sql:197`), so editing even the §5.9
  comment would break every committed dump. The carve-out's normative home is §7's R8 row; the
  code comment moving with it is `internal/rules/rules.go:160-163`.
- **The dump.** `events` is already the serializer's last table
  (`internal/dump/serialize.go:88-92`) and `load`'s column whitelist already lists it
  (`internal/load/parse.go:49`), so the row rides the existing grammar — no serializer change,
  no new table name for the loader to learn.
- **R12 and R17.** R12 matches events entities `'#' || t.id` and `'epic:' || e.slug`
  (`internal/rules/rules.go:340,364,386`), neither of which a `corpus:` token satisfies, so no
  terminal task, epic or story is silently excused. R17 carries **no** `ident:` check for
  `events.entity` (`docs/v0-spec.md:772`, `:875`), so the token meets only its UTF-8 and
  control-character predicates, which 64 hex digits pass.
- **The trail readers.** `log` resolves its reference against the owning table before reading
  `events` (`internal/verb/relations.go:402`; `docs/v0-spec.md:882-891`), so `log corpus:<hex>`
  takes the shipped `not-found` at exit 1, and no reader iterates the trail resolving entities.
  §11.1's renderer escapes `entity` (`docs/v0-spec.md:774-775`); hex has nothing to escape.
- **`dup_of`'s resolution** stays a raw, absolute, already-present task id
  (`internal/verb/import_insert.go:983-997`); option D — redefining it as a corpus position —
  is **not** adopted. **Delta rounds** are unaffected: different bytes, different hash, so
  §7.1's sanctioned children-only repeat (`docs/migration-guide.md:277-286`) still lands.
- **No new verb, flag or exit code**, and no rule beyond R8's carve-out. A corpus refused for
  emptiness (`internal/verb/import.go:283-285`) or by `validate` (`:286-288`) never reaches the
  transaction, so it is never recorded and never later refused as a repeat.
- **The limit, stated rather than glossed: byte-identical repeats only.** A corpus reformatted
  by one character still lands; option B (a per-task natural key) protects no corpus lacking one.

## Delta at application (exact text)

### 1. `docs/v0-spec.md` §7 — the R8 row

Before (`docs/v0-spec.md:2604`, the whole row):

> | R8 | Every `events.entity` resolves (grammar + existence) — except `paths`/`config`/`gate-skip` events, instance-scoped by design: their entity is the affected token verbatim (or, for `gate-skip`, a fixed instance token), skipped by event type |

After:

> | R8 | Every `events.entity` resolves (grammar + existence) — except `paths`/`config`/`gate-skip` events, instance-scoped by design: their entity is the affected token verbatim (or, for `gate-skip`, a fixed instance token), skipped by event type. **One further exception is scoped by event type *and* token** (amendment `import-tasks-refuse-a-repeat-corpus`): an `import` event whose entity is the corpus fingerprint `corpus:<64 lowercase hex>` names no entity and is exempt from the existence half — the token is the SHA-256 of a corpus's bytes, and §6.2's `import` row makes it the re-import guard's key. The exemption is **narrow on purpose and is a shape check, not a skip**: the entity must match that grammar exactly — `corpus:` followed by exactly 64 characters of `[0-9a-f]` — and an `import` event whose entity merely *starts* `corpus:` without matching it is judged as any other reference and is red. Qualifying on the event type keeps the importer's own rows in scope, since a task row's `#NN` and an epic row's `epic:SLUG` are §4 references R8 must still resolve, and it keeps a genuine artifact of class `corpus` in scope too, no artifact ever receiving an `import` event. **R8's placement is unchanged**: red, in `DBOnly`, so `load` applies the same exemption and a dump carrying a fingerprint row still rebuilds |

### 2. `docs/v0-spec.md` §6.2 — the `import` cell

Appended at the end of the cell (`docs/v0-spec.md:2433`). Before, the cell's closing sentence:

> A comment that opens and closes on **one line** is that one line's block, and a heading or a row written on it is not hidden by it: the reader's heading grammar requires the line to begin with `## ` and its row grammar a leading `\|`, so `<!-- ## tasks -->` is read as neither and keeps the refusal it already meets. |

After (the same sentence, then the new clause, the cell's closing `|` moving to the end):

> A comment that opens and closes on **one line** is that one line's block, and a heading or a row written on it is not hidden by it: the reader's heading grammar requires the line to begin with `## ` and its row grammar a leading `\|`, so `<!-- ## tasks -->` is read as neither and keeps the refusal it already meets. **A corpus this instance has already imported is refused** (amendment `import-tasks-refuse-a-repeat-corpus`): the corpus bytes as read are hashed with SHA-256, and a corpus whose fingerprint already carries an `import` events row under the entity `corpus:<64 lowercase hex>` is refused — `{"code":"corpus-already-imported"}`, exit 1, the whole batch rejected before any row is written — the message naming the recorded base name (**bounded**, §11.1) and the `at` of the earlier import. `tasks[]` is why the door is needed: every other entity the importer writes has a collision door (`epic-exists`, `story-exists`, `worklog-exists`) while a task row has no natural key and no uniqueness constraint (§5.5), so a corpus run twice inserted every task twice at exit 0. The registry is the **append-only trail and not a new table**: one `import` events row is appended per committed corpus, ahead of the per-task and per-epic import rows and in the same transaction as the check, its `detail` carrying the corpus format and its bounded base name — so a refused batch records nothing, a committed one is recorded exactly once, and the guard rides into every clone through the dump that already serializes `events`. §7's R8 carries the matching exemption, the fingerprint naming no entity. The bar is **byte identity, and the clause claims nothing more**: a corpus edited by one character re-asserts the same tasks under a different hash and still lands — which is also what keeps §10's sanctioned delta round working, a second pass over a moved corpus differing in bytes by construction. There is **no override flag**: a corpus that should land is a different corpus, and an override would restore the silent duplication this door exists to end. |

### 3. `docs/v0-spec.md` §10.1 — the importer-obligations bullet

Immediately after the entity-level idempotence clause (`:3398-3404`). Before, `:3404-3405`:

>   second time could never be withdrawn; rows
>   "slated as a future increment" map to epic homing, not to `park`; source

After:

>   second time could never be withdrawn; **the corpus as a whole carries the same
>   guard** (amendment `import-tasks-refuse-a-repeat-corpus`) — its SHA-256 is recorded
>   as one `import` events row under the entity `corpus:<64 lowercase hex>`, inside the
>   import's own transaction, and a corpus whose bytes were imported before is refused
>   `{"code":"corpus-already-imported"}` at exit 1 before any row is written, a task row
>   having no natural key to collide on, so that a repeat duplicated every task it
>   declared, silently, at exit 0; **in a corpus, `dup_of` names a task that is already
>   present** — never a position in the same batch, a corpus author being unable to
>   predict an AUTOINCREMENT id the insert has not yet assigned — so one resolving to no
>   task, or to a task itself DUPLICATE, is refused `dup-target` before the insert; rows
>   "slated as a future increment" map to epic homing, not to `park`; source

### 4. `docs/v0-spec.md` — status line and revision history

`docs/v0-spec.md:13`: "revision 3.125" → the next revision. The history's closing line
(`docs/v0-spec.md:1370`) becomes, in the established shape (`<prev>` = the revision followed):

> (rev \<prev\>) → a repeat corpus is refused, and `dup_of`'s corpus rule is written down:
> every entity the importer writes had a collision door — `epic-exists`, `story-exists`,
> `worklog-exists` — except tasks, which carry no natural key and no uniqueness constraint, so
> a corpus run twice inserted every task it declared a second time at exit 0, with nothing red
> anywhere. The corpus is now **fingerprinted**: its bytes as read are hashed with SHA-256 and
> the digest is recorded as **one `import` events row** whose entity is
> `corpus:<64 lowercase hex>` and whose detail carries the corpus format and its bounded base
> name, appended in the import's own transaction ahead of the per-task and per-epic rows; a
> fingerprint already present refuses the batch — `{"code":"corpus-already-imported"}`, exit 1
> — before any row is written, check and record being atomic so a refused corpus records
> nothing. **The registry is the trail, not a new table**: the schema is untouched, no version
> moves, §8.6's machinery is not exercised, and the guard reaches every clone because `events`
> is already serialized — the alternative, a typed `import_log` table, was refused as a first
> schema migration disproportionate to a double-run guard. §7's **R8** carries the one rule
> change it costs: an `import` event whose entity matches the fingerprint grammar exactly is
> exempt from the existence half, the token naming no entity — narrow on purpose, since R8 is
> in `DBOnly` and would otherwise make every post-import dump unloadable, and since the
> importer's own `#NN` and `epic:SLUG` rows must stay in scope. The bar is **byte identity and
> nothing more**: a corpus edited by one character still lands, which is what keeps §10's
> sanctioned delta round working, and there is no override flag. The reported second half of
> the defect is **refuted rather than fixed**: `dup_of` resolves against a raw, absolute,
> already-present task id and targets the correct canonical even across an accidental re-run,
> so the field is unchanged and only its rule moves, out of a code comment into §10.1: in a
> corpus it names a task already present and never a position in the same batch, a corpus
> author being unable to predict an AUTOINCREMENT id the insert has not yet assigned. No schema
> change, no schema-version bump, no new verb, no new flag, no exit-code change, no dump
> grammar change (`import-tasks-refuse-a-repeat-corpus`, §6.2, §7, §10.1; task **#239**, from
> the 2026-08-31 import-verification round)
> (rev \<next\>) → this revision.

## Riders — checked rather than assumed

- **`docs/v0-test-design.md`** (revision 72 at drafting, `:3`; highest id `TC-IMP-115` at
  `:4095`). Three `TC-IMP` rows under a new behavior heading `Re-importing the same corpus`,
  per the `Re-declaring an epic` precedent (`:4035`). The ids are **116, 117 and 120** — the
  siblings already claim 118 (`openspec/changes/worklog-mixed-increments-shape-is-refused/proposal.md:194`)
  and 119 (`openspec/changes/corpus-json-refuses-duplicate-keys/proposal.md:154`).

> | TC-IMP-116 | this reference §10.1 / Re-importing the same corpus | contract | cli | a corpus with a `tasks[]` row imported twice, byte-identical → second `import` → `{"code":"corpus-already-imported"}`, exit 1, the message naming the bounded base name and the earlier import's `at`; the tracker holds exactly one task row and exactly one `corpus:` events row | spec:§6.2, §7; #239 |
> | TC-IMP-117 | this reference §10.1 / Re-importing the same corpus | contract | cli | the delta round stays green: a second corpus differing in bytes (a further children-only round under the same epic) → `import` → exit 0, its rows inserted, and a second `import` events row present under a **different** `corpus:` entity; the guard is byte identity and not logical similarity | spec:§6.2, §10; #239 |
> | TC-IMP-120 | this reference §7 / R8's fingerprint exemption | contract | cli | a tracker holding a `corpus:` events row stays green: `verify` (full and `--fast`) reports no R8 finding, and its dump round-trips through `load`, which runs `DBOnly`; the negative half in the same case: an `import` events row whose entity is `corpus:` plus a non-hex or wrong-length tail is **red** under R8 | spec:§7, §8.5; #239 |

  Header revision 72 → next with the landing date; §13's counts are recomputed by
  `scripts/check-test-design.py`, never by hand.
- **`docs/v0-entity-state-reference.md`: no change** — the fingerprint holds no entity.
- **`docs/migration-guide.md` §7.1** (`:277-286`) gains one sentence: the repeat it sanctions
  is a **delta** round, and a re-run of an unmodified corpus file is now refused
  `corpus-already-imported`. **`scripts/check-doc-links.sh`** runs at landing; no links added.

## Evidence

The design is the one adopted in `docs/research/2026-09-02-importer-defect-batch-options.md`:
**§1** (code path re-derived; the two live reproductions — the double insert, and the
cross-batch `dup_of` case that refutes the mis-link framing), **§1.1** (the spec's silence),
**§1.2 A–D** (the adopted option and the three rejections), **§4** (token vocabulary, exit 1).

## Status

Status: **accepted by the owner, 2026-09-02; applied 2026-09-02** — applied in the commit that
cites #239; its hash is recorded here by the bookkeeping commit that follows it · task **#239**
("Importer: task inserts have no collision guard on re-import, and dup_of resolves as a raw
task id"), homed to epic `pilot-rework` (story S2) · review tier **FULL** (plan §5, D-EP7)

The owner's ruling of 2026-09-02, recorded here in English by meaning: **option A is adopted**
— a corpus-fingerprint guard and the new refusal token `corpus-already-imported` — and `dup_of`
keeps its raw-id resolution, its corpus-time rule promoted from the code comment into spec
prose. The story S2 DoD clause "dup_of resolved per corpus position not raw id" is **withdrawn
by the owner**: the research refuted the mis-link claim, and a positional `dup_of` would remove
a case the design supports on purpose. Where a corpus is ambiguous, the owner chose
refusal-and-ask-the-author over guessing. The owner ruled a second time the same day, on the
storage the first draft had chosen: the fingerprint lives in the **`events` table, not in a new
`import_log` table**, a first schema migration being disproportionate to a double-run guard;
§8.6's version machinery is to be exercised first by a change that genuinely needs it.

## Drafter's notes

1. **The registry is a naming convention, not a typed table** — this is the honest residue of
   the events design and the thing a future reader must know. `corpus:<hex>` is a token in an
   append-only trail: nothing but §7's R8 clause and §6.2's prose says what the prefix means,
   no foreign key relates it to anything, and the SQL that finds it is an equality on
   `events.entity` (indexed, `internal/schema/ddl.sql:207`). Three consequences: the namespace
   is now shared — §4 references, three instance-scoped token families and this one — so every
   future rule reading the column must be told about it, the R8 clause being the first such
   payment and not the last; the trail is append-only, so a fingerprint recorded in error is
   withdrawable only through §8.5's `load --force` door; and the row is invisible to `log` and
   `show`, which resolve a reference first (`internal/verb/relations.go:402`), leaving the
   tracked dump its only readback — the trade for adding no reader and no verb.
2. **Why the fingerprint could not ride in an existing row's `detail`.** A paths-only corpus is
   a legal green import (`internal/verb/import.go:313-316`) and produces **no** events rows at
   all — `insert` composes its slice from task and epic events only
   (`internal/verb/import_insert.go:402-410`) — so a detail-borne hash would leave that corpus
   unguarded, behind a string match rather than an indexed equality.
3. **Landing order.** The three S2 amendments land in sequence; the applier assigns 3.126 /
   3.127 / 3.128 in landing order, replaces `<prev>`/`<next>` with the actual numbers, and
   assigns the test-design revisions contiguously. The `TC-IMP` ids above are deconflicted
   against both siblings, but the applier re-checks the then-current highest. The §6.2 delta is
   an **append**: if a sibling lands first, the anchor is that sibling's final sentence.

## Application addendum (2026-09-02)

Applied 2026-09-02 — 6 files edited and 3 added: `docs/v0-spec.md`,
`docs/v0-test-design.md`, `docs/migration-guide.md`, `internal/verb/import.go`,
`internal/verb/import_insert.go`, `internal/rules/rules.go`, plus the new
`internal/verb/import_repeat_test.go`, `internal/rules/r8_corpus_fingerprint_test.go`
and `internal/load/r8_corpus_fingerprint_test.go`, and this proposal. The
citations below are the **landed** ones, re-derived from the edited files.

1. **Spec: revision 3.126.** This amendment landed **first** of the three S2
   siblings, so it took the first free number and its history entry follows
   rev 3.125. `docs/v0-spec.md:13` reads "DRAFT, revision 3.126 — for owner
   review."; the history entry opens at `:1370` (`(rev 3.125) → a repeat corpus
   is refused…`) and the history's closing line "(rev 3.126) → this revision."
   is at `:1403`. The §6.2 `import` cell is the single table line at `:2466`,
   its new clause appended after the one-line-HTML-comment sentence exactly as
   the delta specified — no sibling had landed, so the anchor was the drafted
   one. The rewritten R8 row is the single table line at `:2637`. §10.1's two
   new clauses run `:3437-3446`: the corpus-wide guard opens at `:3437` and the
   `dup_of` corpus-time rule at `:3443`, both inside the existing
   importer-obligations bullet and ahead of the "slated as a future increment"
   clause the delta named as the anchor. `docs/v0-entity-state-reference.md` was
   checked and needs none — the fingerprint holds no entity.
2. **Guide: the sanctioned repeat is a delta round.** `docs/migration-guide.md:286-290`
   now closes §7.1's first paragraph with the sentence the rider asked for: the
   repeat the section sanctions is a delta round, and an unmodified corpus file
   re-run is refused `corpus-already-imported`. No link was added;
   `scripts/check-doc-links.sh` ran at landing.
3. **Test-design: revision 73.** `docs/v0-test-design.md:3` reads "Revision 73,
   2026-09-02."; the revision-73 paragraph opens at `:1206`; rows `TC-IMP-116`,
   `TC-IMP-117` and `TC-IMP-120` landed at `:4120-4122`, appended to the TC-IMP
   table after `TC-IMP-115` (`:4119`). The **gap is deliberate and is stated in
   the revision paragraph**: `TC-IMP-118` and `TC-IMP-119` stay reserved for the
   two siblings, which land after this one. §13's figures, recomputed by
   `scripts/check-test-design.py` and never by hand, read **1829 cases** /
   `contract` 1603 at `:4408-4409` and `TC-IMP | 118` at `:4423`.
4. **Code.** The fingerprint is `corpusFingerprint`
   (`internal/verb/import.go:38`, SHA-256 → 64 lowercase hex digits) and the
   entity's prefix is `corpusEntityPrefix` (`:32`). `runImport` takes the
   fingerprint on the bytes `readCorpus` returned (`:306`) and seats it, with
   the corpus's `filepath.Base` and the reader's format token, on the importer
   (`:324`). The guard is `guardRepeatCorpus`
   (`internal/verb/import_insert.go:433`), called as the **first statement** of
   `im.insert` (`:393`) ahead of `insertPaths`; its refusal is at `:443` and its
   returned `Event` is **prepended** to the slice `insert` hands `mutateInTx`
   (`:416`), so check and record share the import's own transaction. R8's
   exemption is `isCorpusFingerprint` (`internal/rules/rules.go:172`) applied at
   `:213`, qualified by the event name; `r8`'s query gained the `event` column
   for it and nothing else changed in the rule. `internal/schema/ddl.sql` was
   **not touched**, comments included, and `schema.Version` stays 1.
5. **Two shapes decided at application, both inside the accepted design.**
   (a) The proposal's `SELECT at FROM events WHERE entity = ? AND event =
   'import'` is issued verbatim, on the transaction's own handle rather than the
   database's, so the check reads the same snapshot the INSERTs will write into.
   (b) The refusal's message quotes the base name through `bounded` (§11.1's
   argv tier, the rule every corpus-supplied value in an importer refusal
   already rides) and the earlier `at` **whole**, that value being a stored
   canonical timestamp the tracker itself wrote and not corpus-supplied text.
6. **Tests.** New file `internal/verb/import_repeat_test.go`:
   `TestImportRefusesAByteIdenticalRepeat` (`:23`, TC-IMP-116 — the refusal, its
   `code`, exit 1, the two message operands, and the two assertions the exit
   code cannot make: one task row and one fingerprint row after the refused
   batch), `TestImportAdmitsACorpusWithDifferentBytes` (`:63`, TC-IMP-117 — two
   corpora, two tasks, two distinct `corpus:` entities, and the `detail`'s
   format-plus-base-name shape) and
   `TestCorpusFingerprintIsSixtyFourLowercaseHexDigits` (`:94`, the token's own
   grammar). New file `internal/rules/r8_corpus_fingerprint_test.go`:
   `TestR8CorpusFingerprintExemption` (`:52`, TC-IMP-120's rule half) — one
   green case and **six red** ones, covering both halves of the qualifier: the
   same token on a `create` event, 63 digits, 65 digits, an uppercase digit, a
   non-hex character, and an `import` event naming a task that does not exist.
   New file `internal/load/r8_corpus_fingerprint_test.go`:
   `TestCorpusFingerprintRowRebuilds` (`:18`, TC-IMP-120's load half — a dump
   carrying a fingerprint row goes through `load.Parse`/`load.Build`, which runs
   `DBOnly`, and re-dumps byte-identical with the entity intact).
   **Both new rule tests were measured red against the un-exempted rule**: with
   the carve-out disabled they fail with `entity "corpus:0123…" does not exist`,
   the load one as `Build: dump refused: R8: …`, which is the unloadable-dump
   failure the exemption exists to prevent.
7. **No existing test changed.** The full suite passed unmodified both before
   and after the guard landed: no fixture in the tree re-imports a
   byte-identical corpus, and no assertion counts the events rows an import
   writes, so the prepended fingerprint row broke nothing.
8. **Post-verification fixes, same landing.** The independent verifier found
   two test-design rows overstating their tests: TC-IMP-117's fixture wording
   now names the fixture built (one further `tasks[]` row), and TC-IMP-120's
   `--fast` claim is now exercised — `internal/cli/testdata/import.txtar` runs
   `verify --fast` after the import (line 37, re-derived). The guard SQL binds
   `evImport` instead of a literal (`internal/verb/import_insert.go:437`).

**Gates at landing.** `go build ./...` exit 0; `go vet ./...` exit 0;
`go test ./...` exit 0; `make lint` exit 0 (0 issues); `make gates` exit 0 —
which includes `scripts/check-test-design.py` (1829 cases) and
`scripts/check-doc-links.sh`; `bash scripts/check-doc-links.sh` exit 0 ("all
relative links resolve"); `./bin/selftracked verify` exit 0, reporting
`verify full: 0 violation(s), 20 advisory`.

**Verification.** A FULL-tier critic round is owed at landing per plan §5 /
D-EP7; the evidence belongs on the tracker's story S2 of epic `pilot-rework`.
