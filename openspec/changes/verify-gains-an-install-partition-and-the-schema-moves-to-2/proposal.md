# Change: `verify` gains an `--install` partition and the schema moves to 2

Target: `docs/v0-spec.md` — §5.1's `meta` comment block (`:1863-1876`), §6.1's
exit-class paragraph (`:2354-2357` — four lines, which is delta 4's Before
block), §6.2's `config` row (`:2583`) and `verify`
row (`:2587`), §7's partition prose (`:2741-2743`), R11's row (`:2759`), the
Stage-1 table's tail (after `:2764`) and the red-fixture sentence (`:2766`),
§8.1's header contract (`:2808-2811`), §8.5's step 1 (`:3047-3049`), step 3's
closed key set (`:3060-3064`, `:3086-3089`) and the accepted-residue paragraph
(`:3099-3113`), §8.6's CI bullet (`:3205-3208`) and its closing bullet
(`:3209-3210`), §9's `init`-seeding sentence (`:3257-3262`), §12's salt
sentence (`:3933-3936`), §16's CI bullet (`:4215-4216`), the §5 schema block's
`tasks_inreview_exit_note` trigger (`:2222-2226`), the status line (`:13`,
reading revision **3.130** at drafting) and the revision history's closing line
(`:1522`). **The sibling amendment `the-hook-warns-when-it-is-not-active` lands
first — that order is decided, not open** — so it takes spec revision 3.131 and
test-design 78, and this amendment's bump is **3.131 → 3.132**. Every Before
block below that quotes `docs/v0-spec.md:13` or `:1522` is the **3.130** text as
it stood at drafting; at application both will read **3.131**, and delta 19's
Before block is re-derived against 3.131's closing line rather than trusted
(drafter's note 5). Riders: `docs/v0-test-design.md`
(revision **78** at `:3` once the sibling lands → **79**),
`docs/migration-guide.md` §7 (`:298-311`) and
§9 (`:418-425`), `docs/v0-entity-state-reference.md` (E-META `:2776` and its
schema-v1 clause at `:2854`, E-DB `:3242`, §9's `verify` signature row `:4087`,
§10.2 `:4152`, and R9's two mirrors at `:2812` and `:3067`), and the code —
`internal/schema/ddl.sql`,
`internal/schema/schema.go`, `internal/verify/*`, `internal/verb/dict.go`,
`internal/configdomain/configdomain.go`, `internal/dump/serialize.go`,
`internal/load/{parse,steps,meta,build}.go`, `internal/rules/rules.go`,
`PROMPT.md` and `internal/scaffold/templates/PROMPT.md`, with their tests —
including the `test/e2e/` and `test/mutation/` trees.

**This is a schema-version change: v1 → v2**, and it is the first one. It
bundles four things the owner ruled on together (2026-09-03, epic
`pilot-rework` story **S5**, batched mode) because three of them are only
reachable through a version bump and the fourth is the bump's own reason:

1. **#232** — `verify --install`, R18, R19, R11's partition-dependent
   severity, and six `adopt.*` `meta` keys.
2. **The bump itself** — the v2 key set, the transform `T_1`, DDL(2), the
   `schema_version 2` dump header, and §16's golden old-dump migration corpus,
   which activates here.
3. **#169** — the parked dump-header row-count/checksum, designed as a
   **body digest** and carried by the v2 header grammar.
4. **#261** — the parked `TRIM` edit to `tasks_inreview_exit_note`'s WHEN
   clause, which is schema text and could only ever land inside DDL(2).

## Why

**New `meta` keys are admitted only with a schema version.** `docs/v0-spec.md:3936`
(`grep -n 'only with a schema version'`, run this session) states it for the
salt argument — "§6.2 admits new `meta` keys only with a schema version" — and
`:3087-3089` states it again as the reason the load door's set is closed:
"New keys arrive only with schema versions, which is what makes the set closed
per version." The door enforces it: `internal/load/meta.go:24-30`'s
`metaKeysV1` is a five-key literal (`schema_version`,
`events_archived_through`, `production_globs`, `idle_days`, `prime_cap`) and
`validateMeta` (`:66-81`) refuses any other key **hard**, naming it bounded.
So the six `adopt.*` keys #232's design requires cannot be added under schema
v1 at all: a v1-header dump carrying one is refused by every binary,
including the one that wrote it.

That is the basis-changing finding recorded on the task itself
(`selftracked show 232`, run this session): "BASIS-CHANGING FINDING,
reported to the owner before drafting: new meta keys are admitted only with a
schema version … so this amendment is a schema v1→v2 bump and activates §16's
golden old-dump migration corpus obligation". Story **S5**'s DoD
(`selftracked show epic:pilot-rework/S5`, run this session) carries the
consequence as the contract: "because new meta keys are admitted only with a
schema version, the amendment carries the schema v1→v2 bump with its §8.6
transform and the §16 golden old-dump migration corpus, bundling the deferred
schema items the owner ruled in on 2026-09-03".

**The install gap #232 names is real and is not one an existing rule covers.**
`docs/research/2026-09-03-verify-install-design.md` §1 (read in full this
session) establishes three facts this proposal does not re-argue: the
advisory/red split is a coded literal (`internal/verify/verify.go:35`,
`advisoryRules = map[string]bool{"R10": true, "R11": true, "R13": true,
"R15": true, "R16": true}` — re-read this session), R10 is **not** an
install-class rule, and R11's predicate covers `core.hooksPath` and the two
git hooks only. `verify` therefore exits 0 on a repository where no adoption
stage ever ran, which is exactly the state the plugin proposal's stage 8 needs
a verdict on.

**Two items were parked against "the first §8.6 bump" and this is it.**

- **#169** (`selftracked show 169`, run this session): "UNPARKED
  2026-09-03 by owner ruling: section 8.6 opens with #232's schema v1→v2 bump
  … and the owner ruled the deferred schema items ride that same amendment as
  one bundle (pilot-rework S5)." The park itself is in the spec twice — the
  revision-history entry at `docs/v0-spec.md:404` ("the owner's 2026-08-11
  ruling leaving the hole open and parking a header row-count/checksum on the
  first §8.6 version bump") and §8.5's residue paragraph at `:3110-3113`.
- **#261** (`selftracked show 261`, run this session): the `TRIM` edit
  to `tasks_inreview_exit_note` (`internal/schema/ddl.sql:283`, re-read this
  session — the WHEN clause's third conjunct is `AND NEW.status_note = ''`)
  "is schema text that section 8.5 requires to byte-equal the compiled-in DDL,
  so it was parked against the first section 8.6 bump". The spec's own #172
  history entry says the same (`docs/v0-spec.md:644-649`): "**No schema
  version moves and no dump migrates** — the trigger `tasks_inreview_exit_note`
  keeps its bare-emptiness WHEN clause, its `TRIM` edit being schema text §8.5
  requires to byte-equal the compiled-in DDL, and is parked against the first
  §8.6 bump".

**The machinery the bump needs already exists and has never been used.**
`internal/load/steps.go:47` declares `var Steps = map[int]Step{}` with the
comment "Empty at v0 — schema version 1 is the first there is. Every entry is
written by hand when its successor version is born (§8.6)"; `Step`
(`:37-41`) carries `DDL`, `Tables []TableSpec` and
`Transform func(c *Corpus) error`; `grammarFor` (`:67-75`) resolves the
current version structurally first and the registry second; `parseAndMigrate`
(`internal/load/verb.go:191-206`) already runs an old dump through
`MigrateCorpus`; `migrate.Gate` (`internal/migrate/gate.go:81-109`) already
implements both comparisons and the forward-only refusal. All four were read
this session. **This amendment writes the first `Steps` entry; it does not
build the subsystem.**

## What changes

### A. `verify --install`, R18, R19 (#232)

1. **Two new rules take R18 and R19.** The highest id in the §7 Stage-1 table
   is **R17** (`docs/v0-spec.md:2764`, re-read this session; `grep -c 'R18'
   docs/v0-spec.md` → re-run at application, the design doc records 0). One id
   namespace, no second one: `TestRuleFixtureCoverage` and the advisory-literal
   walker both key on `R<n>` names.
   - **R18** — a recorded **per-repository** `adopt.*` choice is contradicted
     by the working tree. Evidence: the `meta` row plus the one file its value
     names. **Red in full `verify` and in `--install`; not in `--fast`**
     (filesystem-bound, the same reason R2/R3/R5/R11/R13 sit out —
     `docs/v0-spec.md:2704-2706`).
   - **R19** — the adoption record is **incomplete**: a key of the closed
     `adopt.*` set still holds the empty seed. Evidence: the `meta` rows
     alone. **Red in `--install` only** — not run in full `verify`, not in
     `--fast`.
   - **R11** keeps its predicate unchanged and gains a partition-dependent
     severity: advisory in full `verify` (as today), **red in `--install`**,
     and **silent in either partition when `adopt.hooks_mode = none`**.
2. **`--install` is a partition selector, symmetric with `--fast`.** It runs
   Stage 0 with `quick_check` — the pragma `--fast` already uses
   (`internal/verify/verify.go:96-99`, re-read this session) — and, of Stage 1,
   **only R11, R18 and R19**. It runs no data rule, so a green `--install` is
   never a claim about tracker integrity, and the summary line names the
   partition that ran. `--fast --install` together is refused: a **verb-body**
   refusal, exit **1**, code `usage` (§6.1's class rule at
   `docs/v0-spec.md:2354-2357`), naming the two partitions. `--quiet` composes
   unchanged. **The code's own usage string takes the flag too**:
   `internal/verify/verb.go:28` reads `verify [--quiet] [--fast] [--json]`
   (re-read this session) and becomes
   `verify [--quiet] [--fast] [--install] [--json]`. The pre-existing
   spec/code divergence over `--json` — the spec row carries no `--json`, the
   code's string does — is left exactly as it stands: this amendment neither
   widens nor closes it, and delta 6 adds `--install` to the spec row on the
   same footing.
3. **Six `adopt.*` keys, one closed vocabulary each.** The dot is a namespace
   separator this amendment introduces so `config ls` does not present adoption
   facts and tuning knobs as one undifferentiated list; the segment stays flat
   `snake_case`.

   | Key | Closed value vocabulary | R18 predicate |
   |---|---|---|
   | `adopt.binary_channel` | `go_install` · `release_download` · `plugin_carried` · `path_incumbent` | **none** — how a binary was obtained leaves no repository evidence; R18 never fires on it |
   | `adopt.gitignore` | `merged` · `declined` | `merged` ⇒ the tracked `.gitignore` contains the template's anchored entries |
   | `adopt.instruction_host` | `claude_md` · `agents_md` · `claude_rule` · `plugin_only` | each of the first three names one file that must exist and carry the selftracked section |
   | `adopt.sql_denial` | `settings` · `declined` | `settings` ⇒ `.claude/settings.json` parses and its `permissions.deny` array holds `Bash(sqlite3:*)` |
   | `adopt.session_delivery` | `plugin` · `settings_hook` · `none` | `settings_hook` ⇒ that file's `hooks.SessionStart` member exists |
   | `adopt.hooks_mode` | `hooks_path` · `chained` · `none` | **none** — per-clone; its evidence is R11's, and R11 is advisory in full `verify` |

   The empty string `""` is the **seed** `init` writes and means "no choice
   recorded". It is R19's whole subject and is **not settable** through
   `config set` — each key's domain excludes it — mirroring
   `epics.close_sweep`'s empty exemption (`docs/v0-spec.md:2764`): a value the
   machinery writes and no verb can.
4. **The per-repository / per-clone distinction is named once, in §7, and
   cited by both R18 and R11.** `grep -c 'machine-local\|machine local'
   docs/v0-spec.md` returns 1 at application — a revision-history line — and
   per-machine appears ten times, R11's own row included; what the spec has
   never carried is a definition of the pair, which is what delta 7 adds.
   R18's scope is per-repository
   evidence only; the per-clone half is R11's. Without the distinction,
   `adopt.hooks_mode` would put a machine-dependent red into full `verify` and
   into every colleague's fresh checkout.
5. **Plain `verify` gains exactly one thing — R18, red.** No advisory is
   promoted, no rule joins or leaves `--fast`, and the `--fast --quiet`
   pre-commit path is untouched, so **no commit can newly fail**. The
   promotion is safe as a red because its premise is a row the repository
   itself wrote: `verify` never asserts that an installation *should* exist,
   only that a recorded claim is false. A tracker with no recorded choice
   makes no claim and stays green — which is every tracker in existence today,
   the keys not existing yet.
6. **Report format.** `--install` prints **exactly one line per `adopt.*` key**
   in the order the key table of item 3 above fixes (which is the order the
   spec's own §6.2 `config` row will carry after delta 5), carrying the
   strongest verdict that applies —
   `FAIL R19` when unrecorded, else `FAIL R18` when disk contradicts it, else
   `skip` when the recorded value has no disk predicate, else `ok` — followed
   by R11's own per-hook lines, R11 being per-hook rather than per-key. The
   `--json` document gains `"install": bool` beside the existing `"fast"`
   (`internal/verify/verb.go:170`, re-read this session) and an `"ok"` array of
   `{rule, element, detail}` objects alongside `red` and `advisory`, empty as
   `[]`. `mode()` (`internal/verify/verb.go:142`) becomes three-valued.
7. **The severity literal becomes partition-aware rather than being
   hand-written per call site.** `advisoryRules`
   (`internal/verify/verify.go:35`) changes from `map[string]bool` to a map
   from rule name to the **set of partitions in which the rule is advisory**;
   `Report.route` (`:45`) takes the partition; `Run` (`:59`) takes a partition
   value instead of `fast bool`, and `stage0`/`stage1` (`:96`, `:135`) with it.
   R10, R13, R15 and R16 are advisory in every partition; R11 is advisory in
   `full` and `fast` and red in `install`; R18 and R19 are never advisory. The
   two tests that walk that literal are riders below.

### B. Schema v1 → v2

8. **`schema.Version` becomes 2** (`internal/schema/schema.go:28`, re-read
   this session, currently `const Version = 1`), and `stampSQL` (`:40`) with
   it — its `PRAGMA user_version = 1` becomes `= 2`, the literal
   `TestStampMatchesTheConstants` already pins against the constants.
9. **The v2 `meta` key set is eleven keys**: the five of v1
   (`internal/load/meta.go:24-30`) plus the six `adopt.*` keys.
   `internal/load/meta.go` gains `metaKeysV2` and the per-key closed-vocabulary
   domains in `configValueDomains`. **The set is selected by the dump's own
   declared version, and that selector already exists**: `validateMeta` switches
   on the parsed dump's own `Version` (`internal/load/build.go:153`,
   `headerVersion := d.Version`, read this session); `metaKeysV1` and
   `metaKeyList` (`internal/load/meta.go:37`, the sorted clause the refusal
   names) **stay**, and `metaKeysV2` / `metaKeyListV2` join them. The refusal
   names the set of the dump's **declared** version, so a v1 dump's message
   still lists five keys and a v2 dump's lists eleven — a single regenerated
   `metaKeyList` would make a v1 refusal name eleven keys it does not admit.
   `Step` (`internal/load/steps.go:37-41`) carries `DDL`, `Tables` and
   `Transform` and no meta-key field, so the registry is **not** the selector.
10. **`T_1` — the transform `rows(1) → rows(2)`** — does exactly one thing:
    **append the six `adopt.*` rows to the `meta` table at the empty seed, and
    re-sort the table's rows by `key`.** The re-sort is not optional and is
    not cosmetic: §8.6 requires that "transforms must emit rows in serializer
    PK order" (`docs/v0-spec.md:3150`), the serializer's `meta` spec is
    `orderBy: "key"` (`internal/dump/serialize.go:44`, re-read this session),
    and `adopt.binary_channel` sorts **before** `events_archived_through`, so
    a naive append lands six rows in the wrong position and the rebuild is
    wrong in a way no gate catches (`meta` carries no INSERT-firing gate).
    Nothing else is transformed: the trigger change (item 12) is DDL, not
    rows, and it is a `BEFORE UPDATE` trigger, so no existing row is re-judged
    by the rebuild's INSERTs; the header digest (item 14) is the serializer's,
    not a row's.
11. **`Steps[1]` is the first registry entry ever written**
    (`internal/load/steps.go:47`): `DDL` = the frozen v1 DDL text, `Tables` =
    the twelve v1 `TableSpec`s (columns identical to `expectedColumns`,
    `internal/load/parse.go:37-50`, since no table's column list changes),
    `Transform` = `T_1`. The v1 DDL is frozen as a compiled-in string — a
    copy of `internal/schema/ddl.sql` as it stands at application — because
    §8.5 byte-compares an old dump's DDL block against it and a "derive it
    from the current DDL" shortcut would make the gate compare a value against
    itself.
12. **DDL(2) is DDL(1) with two edits and nothing else**: the
    `tasks_inreview_exit_note` WHEN clause's `TRIM` (item 15) and the `meta`
    comment naming the `adopt.*` population. Both are byte changes to
    `internal/schema/ddl.sql`; both are therefore version-gated, which is the
    whole reason #261 was parked.
13. **The dump header reads `schema_version=2`.** `writeHeader`
    (`internal/dump/serialize.go:186-201`, re-read this session) already
    emits the version from the `meta` row, so nothing there changes for the
    version field; what changes is the value, and the tracked
    `.selftracked/dump.sql` header (`head -3`, run this session:
    `-- selftracked dump schema_version=1 tasks=261 artifacts=35`) becomes a
    `schema_version=2` line at the first post-upgrade write.
14. **§16's golden old-dump migration corpus activates**, as a concrete
    tracked artefact and not as a promise (item 18 of the deltas). It is the
    largest single cost this amendment carries and it is the one §16 already
    fixed the price of ("from schema version 2 on, the golden old-dump
    migration corpus (§8.6)", `docs/v0-spec.md:4215-4216`).

### C. The dump-header integrity field (#169)

15. **The v2 header carries `body_sha256=<64 lowercase hex>`: the SHA-256 of
    every byte of the dump after the header line's terminating LF.** The
    field is part of the **v2 header grammar** — a v1 dump carries none and is
    never asked for one, which is precisely why this rides the version bump.
    - **Who writes it**: the serializer. `writeHeader`
      (`internal/dump/serialize.go:186`) can no longer emit the header first,
      since the digest is over what follows; the body is built, digested, and
      the header is prepended. The header field order is fixed:
      `schema_version=`, `tasks=`, `artifacts=`, `body_sha256=`.
    - **Who checks it**: `load`'s parser, in `parsePreamble`
      (`internal/load/parse.go:92-116`), beside the byte-equal DDL gate that
      is §8.5 **step 1**. A mismatch is a hard refusal, `ErrRefused`, exit
      **2** — the class every other §8.5 door refusal already carries
      (`internal/load/parse.go:29-31`: "ErrRefused wraps every parse refusal:
      exit 2 territory (§8.5)"; `classifyRefusal`,
      `internal/load/verb.go:212-218`, maps it to `{"code":"refused"}` at
      status 2). The message names the two digests and the recompute recipe
      `tail -n +2 <dump> | shasum -a 256`.
    - **Which rule**: **none — no `verify` rule changes.** R1's first
      conjunct already compares the regenerated dump to the tracked one **byte
      for byte, header included** (`docs/v0-spec.md:2749`), so a stale or
      wrong digest in the tracked dump is already R1-red; a second rule
      restating it would be a second name for one finding. The digest is a
      property of dump **text**, and `verify` rules read a **database**.
    - **`load --force` does not relax it.** `--force` governs what happens to
      the destination — §8.3's discard floor — and never what the door
      accepts. Relaxing it under `--force` would remove the defence exactly on
      the destructive path, which is the one path where an accidentally
      truncated dump costs everything.
    - **What it closes and what it does not**: §8.5's accepted residue — a
      dropped, internally consistent `task_links` row — is closed against
      **accidental** mutation, together with every other body mutation of any
      shape (a lost merge hunk, a truncated file, a hand-edited literal), and
      is **not** closed against a hostile author, who recomputes the digest
      alongside the dump. That is the exact ceiling the parked ruling already
      stated (`docs/v0-spec.md:3111-3113`).

### D. The IN-REVIEW exit trigger (#261)

16. **`tasks_inreview_exit_note`'s WHEN clause tests `TRIM(NEW.status_note) = ''`**
    instead of `NEW.status_note = ''`, in `internal/schema/ddl.sql:283` and in
    the spec's §5 schema block (`docs/v0-spec.md:2225`). A whitespace-only
    verdict written **off the verb path** is then refused by the schema tooth,
    as an empty one already is. The verb path has refused it since #172
    (`docs/v0-spec.md:2547-2551`), so no verb's behaviour changes; what
    changes is the raw-UPDATE floor.
17. **`TestInReviewExitTriggerStillAdmitsWhitespace` flips**
    (`internal/verb/tasks_test.go:587`, read in full this session). Its middle
    leg — a raw `UPDATE tasks SET status = 'OPEN', status_note = '   '` that
    today must **pass** (`:596-601`) — must now **fail**, and its own failure
    message already anticipates the flip: "If this now refuses, the parked
    TRIM edit landed and the accepted residue must be re-recorded". The
    function is renamed to state what it now asserts and its doc comment
    (`:576-586`) is rewritten from "the residue this amendment accepts as
    OPEN" to the closure. Its third leg — an empty verdict still refused
    (`:605-610`) — is unchanged.

## What does not change

- **The SessionStart hook script is not touched.** Task **#233**'s rewrite —
  plain text, the failure branch printing on stdout and exiting 0 — is named
  in story S5's DoD (`selftracked show epic:pilot-rework/S5`, run this
  session) but is **a separate amendment**, to be drafted after
  `the-hook-warns-when-it-is-not-active` lands. Nothing in this proposal edits
  `internal/scaffold/templates/`'s hook script or the scaffold's session-start
  delivery. The only contact point is the key `adopt.session_delivery`, which
  **records** which delivery an adopter chose; it does not change what any
  delivery does.
- **The plugin proposal's stages are not touched.**
  `openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md:256-260`
  (re-read this session) says stage 8 records "every choice made at stages
  2–7 … as a `meta` row through `config`" and that "`strk verify` reports the
  install partition green"; `:264-266` says "The install rules of `verify`
  and the `meta` keys are the implementing story's to fix within §6.1's
  conventions and §7's rule table." This amendment **supplies** exactly that:
  §4's six keys are the closed key set stage 8 left open, and `--install` is
  the partition it calls green. `:486-493` records #232 as "**depended upon,
  not decided** … Whether the fix is an install-check mode or the promotion of
  specific advisories is #232's call and is deliberately left open; this
  proposal only records that stage 8 needs it." This amendment makes that
  call; it changes no stage, no stage's text and no ordering.
- **R10, R13, R15 and R16 stay advisory in every partition.** The
  partition-dependent severity is R11's alone, and the reason does not
  generalise: R11's own spec text names its false-negative ceiling
  (`docs/v0-spec.md:2794-2798`), which is why it must not fail an ordinary
  run, while `--install` is the partition whose entire question R11 answers,
  asked deliberately by a caller who wants the verdict. R10, R13, R15 and R16
  are about tracker content, not about the installation.
- **R11's predicate is untouched.** Its severity comes from the caller; the
  detection logic, the per-hook message text and the executable-bit clauses
  stay word for word, so the two partitions cannot drift into two descriptions
  of one condition.
- **No verify rule is added for the header digest, and R1 gains no clause.**
  See item 15.
- **`--fast` is unchanged in membership and in behaviour.** R18 is
  filesystem-bound and stays out of it; R19 is `--install`-only. The
  pre-commit path (`verify --fast --quiet`) computes and reports exactly what
  it computes and reports today.
- **No table, column, index or CHECK changes.** DDL(2) differs from DDL(1) in
  one trigger's WHEN clause and one comment block, so `expectedColumns`
  (`internal/load/parse.go:37-50`) is identical for v1 and v2 and `T_1` moves
  no data between tables.
- **`prime`, `STATE.md` and every other reader are unaffected by the new
  rows.** `grep -rn "FROM meta" internal/ --include='*.go' | grep -v _test`
  (run this session) returns **ten** production reads and **every one of them is
  key-specific** — `schema_version` ×2, `events_archived_through` ×**4**
  (`internal/dump/serialize.go:208`, `internal/load/build.go:166`, `:185`,
  `internal/rules/rules.go:405`),
  `idle_days`, `prime_cap`, the `active_verb` delete, and `configLS`'s
  three-key `SELECT`. Nothing enumerates the table, so nothing but `config ls`
  changes shape when six rows arrive.
- **`init`'s printed recipes and its scaffold output are unchanged** beyond
  seeding six more `meta` rows. `init` still cannot know whether the operator
  followed the chaining recipe, which is why all six keys are seeded **empty**
  and `verify --install` on a repository installed the old way reports six
  unrecorded choices and exits 1. That is true, not a false alarm — no staged
  adoption ran there — and it costs nothing, because `--install` is opt-in and
  no gate calls it: the pre-commit hook runs `verify --fast --quiet`
  (`docs/v0-spec.md:2711-2713`) and §16's CI step is `init && verify`
  (`docs/v0-spec.md:4207`), plain.
- **The events-row contract for `config set` is unchanged and needs no R8
  work.** `config set` is events-logged with the key as its entity, and R8
  skips `config` events by event name (`docs/v0-spec.md:2756`, the
  `paths`/`config`/`gate-skip` carve-out), so an `adopt.*` entity — which is
  not a §4 reference — is already outside R8's grammar half.
- **Option "one rule id per install element" (R18…R23) and a second id
  namespace (`I1…I5`) are both declined**, per the design's §8: the first
  hard-codes today's element list into §7 so every future adoption stage costs
  a rule id and a fixture; the second breaks the single Stage-1 table two tests
  key on. Keying the checks off the closed `adopt.*` set puts the element list
  in one table a stage extends, and **that is why only two rule ids are spent
  for six elements**.
- **`--install` is not a superset of full `verify`**, and full `verify` does
  not run R19. A superset would make green ambiguous — integrity or
  installation? — and would break the symmetry with `--fast`, the only
  partition precedent the spec has.

## Delta at application (exact text)

### 1. `docs/v0-spec.md` §5.1 — the `meta` comment block

Before (`docs/v0-spec.md:1867-1876`):

> -- Configuration keys (production_globs 'internal/** cmd/**', idle_days '14',
> -- prime_cap '20'; seeded by `init` — §9) are edited only via `config`. 'active_verb' is
> -- transaction-internal: written
> -- and deleted by `epic close` INSIDE its own transaction (crash ⇒ rollback
> -- removes it), and the serializer additionally excludes the key defensively,
> -- so it can never reach a dump even if a bug leaks it. The INBOUND
> -- direction is guarded too: `load` refuses any meta key outside the
> -- closed schema-v1 set, `active_verb` included (§8.5 item 3, amendment
> -- `load-validates-meta-against-a-closed-key-set`) — outbound exclusion
> -- alone left the key plantable through the load door.

After:

> -- Configuration keys (production_globs 'internal/** cmd/**', idle_days '14',
> -- prime_cap '20'; seeded by `init` — §9) are edited only via `config`. A SECOND
> -- population arrives with schema v2 (amendment
> -- `verify-gains-an-install-partition-and-the-schema-moves-to-2`): the six
> -- adoption-record keys adopt.binary_channel, adopt.gitignore,
> -- adopt.instruction_host, adopt.sql_denial, adopt.session_delivery and
> -- adopt.hooks_mode, each with a closed value vocabulary (§6.2), each seeded
> -- by `init` at the EMPTY string, which means "no choice recorded" and is the
> -- one value `config set` cannot write — §7's R19 is that value's reader. The
> -- prefix is a namespace and not decoration: adoption facts and tuning knobs
> -- have different writers, readers and domains, and `config ls` prints them as
> -- two populations. 'active_verb' is
> -- transaction-internal: written
> -- and deleted by `epic close` INSIDE its own transaction (crash ⇒ rollback
> -- removes it), and the serializer additionally excludes the key defensively,
> -- so it can never reach a dump even if a bug leaks it. The INBOUND
> -- direction is guarded too: `load` refuses any meta key outside the
> -- closed key set OF THE DUMP'S OWN SCHEMA VERSION, `active_verb` included
> -- (§8.5 item 3, amendments `load-validates-meta-against-a-closed-key-set`
> -- and `verify-gains-an-install-partition-and-the-schema-moves-to-2`) —
> -- outbound exclusion alone left the key plantable through the load door.

### 2. `docs/v0-spec.md` §5 — the `tasks_inreview_exit_note` trigger

Before (`docs/v0-spec.md:2222-2226`):

> CREATE TRIGGER tasks_inreview_exit_note BEFORE UPDATE OF status ON tasks
>   WHEN OLD.status='IN-REVIEW'
>    AND NEW.status IN ('OPEN','NEEDS-TRIAGE','DONE','WONT-DO','DUPLICATE')
>    AND NEW.status_note = ''
>   BEGIN SELECT RAISE(ABORT,'leaving IN-REVIEW requires the owner verdict in --note'); END;

After:

> CREATE TRIGGER tasks_inreview_exit_note BEFORE UPDATE OF status ON tasks
>   WHEN OLD.status='IN-REVIEW'
>    AND NEW.status IN ('OPEN','NEEDS-TRIAGE','DONE','WONT-DO','DUPLICATE')
>    AND TRIM(NEW.status_note) = ''
>   BEGIN SELECT RAISE(ABORT,'leaving IN-REVIEW requires the owner verdict in --note'); END;

The identical edit lands in `internal/schema/ddl.sql:283`, whose current third
conjunct is `   AND NEW.status_note = ''` — the two must be byte-identical in
substance because §8.5 compares a dump's DDL block against the compiled-in
file, and the spec block is the human-readable copy of it.

### 3. `docs/v0-spec.md` §5 — the enforcement map's honest-gaps cell

Before (`docs/v0-spec.md:2276`, the whole row):

> | IN-REVIEW exit ⇒ non-empty note | trigger (`tasks_inreview_exit_note`) | driver path + accidental raw UPDATEs. Two honest gaps: weaker than its DONE/WONT-DO CHECK sibling, and non-emptiness only — a raw UPDATE that leaves the stale prior verdict in the column passes (the verb path always rewrites it) |

After:

> | IN-REVIEW exit ⇒ non-empty note | trigger (`tasks_inreview_exit_note`) | driver path + accidental raw UPDATEs. Two honest gaps, **one of which closed at schema v2**: it is weaker than its DONE/WONT-DO CHECK sibling, and a raw UPDATE that leaves the stale prior verdict in the column still passes (the verb path always rewrites it) — but the WHEN clause tests `TRIM(NEW.status_note) = ''` from v2 on (amendment `verify-gains-an-install-partition-and-the-schema-moves-to-2`, task #261; the edit was parked at rev 3.93 because schema text moves only with a schema version), so a whitespace-only verdict written off the verb path is refused exactly as an empty one is |

### 4. `docs/v0-spec.md` §6.1 — the `--fast --install` exit class

Before (`docs/v0-spec.md:2354-2357`):

>   a verb-body refusal exits **1** whatever JSON `code` token it carries, and
>   the token `usage` on such a refusal names the caller's mistake, not the
>   exit class (amendment `usage-names-a-code-not-an-exit-class`). An
>   **external tool** the run shells out to classifies by whether it ran

After:

>   a verb-body refusal exits **1** whatever JSON `code` token it carries, and
>   the token `usage` on such a refusal names the caller's mistake, not the
>   exit class (amendment `usage-names-a-code-not-an-exit-class`). **Two
>   partition selectors given together are that class** (amendment
>   `verify-gains-an-install-partition-and-the-schema-moves-to-2`):
>   `verify --fast --install` names two rule subsets where the verb runs one,
>   and the dispatcher cannot see it — both flags are registered, both parse,
>   and only the verb body knows they are alternatives — so it is a verb-body
>   refusal at exit **1** carrying `usage`, naming the two partitions and not
>   the flag syntax. An
>   **external tool** the run shells out to classifies by whether it ran

### 5. `docs/v0-spec.md` §6.2 — the `config` catalog row

Before (`docs/v0-spec.md:2583`, the row's signature cell and the opening of
its description):

> | `config` | `config ls` · `config set <production_globs\|idle_days\|prime_cap> VALUE` | The sanctioned editor for configuration keys (closed list in schema v1 — new keys arrive only with schema versions; values validated:

After (the same row, its signature widened and a new clause after the
`production_globs` opt-out clause, everything between them unchanged):

> | `config` | `config ls` · `config set <production_globs\|idle_days\|prime_cap\|adopt.binary_channel\|adopt.gitignore\|adopt.instruction_host\|adopt.sql_denial\|adopt.session_delivery\|adopt.hooks_mode> VALUE` | The sanctioned editor for configuration keys (closed list **per schema version** — new keys arrive only with schema versions; values validated:

and, at the end of the same cell, before its closing `|`, Before:

> `production_globs` parseable globs, where an empty or whitespace-only value is a **sanctioned opt-out** — it disables the post-commit untraced-production warning, that key's single consumer, and the silence is then configuration, not a defect; events-logged). System meta keys (§5.1) are not settable here. |

After:

> `production_globs` parseable globs, where an empty or whitespace-only value is a **sanctioned opt-out** — it disables the post-commit untraced-production warning, that key's single consumer, and the silence is then configuration, not a defect; events-logged). System meta keys (§5.1) are not settable here. **Schema v2 adds the six `adopt.*` adoption-record keys** (amendment `verify-gains-an-install-partition-and-the-schema-moves-to-2`), a second closed population with a different writer and reader: `adopt.binary_channel` ∈ {`go_install`, `release_download`, `plugin_carried`, `path_incumbent`}, `adopt.gitignore` ∈ {`merged`, `declined`}, `adopt.instruction_host` ∈ {`claude_md`, `agents_md`, `claude_rule`, `plugin_only`}, `adopt.sql_denial` ∈ {`settings`, `declined`}, `adopt.session_delivery` ∈ {`plugin`, `settings_hook`, `none`}, `adopt.hooks_mode` ∈ {`hooks_path`, `chained`, `none`}. Each is a **closed vocabulary and not a free value**, so a value outside it is the verb-body refusal at exit 1 §6.1 fixes for that class, and each domain **excludes the empty string**: `""` is the seed `init` writes to mean "no choice recorded", the one value the machinery writes and no verb can — the same shape `epics.close_sweep`'s empty exemption has — and §7's R19 is its only reader. `config ls` prints the two populations, configuration keys first, `adopt.*` second, each block sorted by key. |

### 6. `docs/v0-spec.md` §6.2 — the `verify` catalog row

Before (`docs/v0-spec.md:2587`, the whole row):

> | `verify` | `verify [--quiet] [--fast]` | §7. |

After:

> | `verify` | `verify [--quiet] [--fast] [--install]` | §7. `--fast` and `--install` are two **partition selectors** and are alternatives: given together they are a verb-body refusal at exit 1, code `usage` (§6.1), naming the two partitions. |

### 7. `docs/v0-spec.md` §7 — the partition prose

Before (`docs/v0-spec.md:2741-2743`, the paragraph's closing sentences):

> this repository's own such step is §16's. The pre-commit's RED message names
> its partition (§9), so the gate's own voice does not overstate what it
> checked.

After:

> this repository's own such step is §16's. The pre-commit's RED message names
> its partition (§9), so the gate's own voice does not overstate what it
> checked.
>
> **`--install` is the second partition selector** (amendment
> `verify-gains-an-install-partition-and-the-schema-moves-to-2`), symmetric
> with `--fast` and not a superset of anything: it selects a rule subset, and
> the two selectors given together are a verb-body refusal at exit 1, code
> `usage` (§6.2, §6.1). It runs Stage 0 with `quick_check` — the same cheap
> pragma `--fast` uses, since a corrupt container makes every `meta` read
> untrustworthy — and, of Stage 1, **only R11, R18 and R19**. It runs **no
> data rule at all**, so a green `verify --install` is a claim about the
> installation and never about tracker integrity; the summary line names the
> partition that ran, exactly as the other two do. Because one run serves both
> uses — the detection before an adoption's stages and the gate after them —
> this partition prints a line for what it **found** and not only for what
> failed: exactly one line per `adopt.*` key in §6.2's order, carrying the
> strongest verdict that applies (`FAIL R19` when the key is unrecorded, else
> `FAIL R18` when disk contradicts it, else `skip` when the recorded value has
> no repository-side predicate — a declared absence, or a per-clone claim this
> partition cannot see — else `ok`), followed by R11's own per-hook lines, R11
> being per-hook rather than per-key. `--quiet` composes with it unchanged:
> stdout stays byte-empty and the exit code is the whole answer.
>
> **Per-repository and per-clone evidence are two things, and this is where
> the distinction is defined.** A **per-repository** fact is one the tracked
> working tree carries and every clone reproduces — a file's presence, a
> section inside it, an entry in a tracked `.gitignore`. A **per-clone** fact
> is true of one checkout on one machine and false on the next — `core.hooksPath`,
> the files at the effective hook location, whether a harness is installed at
> all. **R18's subject is per-repository evidence only**, which is why it can
> be red in a full `verify` that every colleague runs; **R11's subject is
> per-clone evidence**, which is why it stays advisory there and is red only
> in `--install`, the partition a person asks deliberately about their own
> machine. Making a per-clone fact red in full `verify` would fail every fresh
> checkout before activation and break the adoption sequence the migration
> guide documents.

### 7a. `docs/v0-spec.md` §7 — R9's schema-v1 clause

Numbered `7a` rather than `8`, so the design document's §9 mapping onto deltas
1–21 stays readable; positionally it belongs here, R9's row (`:2757`) sitting
ahead of R11's (`:2759`). **This is a minimal re-scope and introduces no new
semantics**: the archive boundary is still required to be exactly `0`, and D7
still owns the question of opening it. What changes is that the clause and the
message name the versions in which the requirement holds, instead of naming
only v1 and thereby leaving a v2 database judged by a rule whose own text does
not cover it — and printing the wrong version in the finding.

Before (`docs/v0-spec.md:2757`, the clause inside the R9 row):

> `meta.events_archived_through` present, a non-negative integer, and **= 0 in schema v1** — no verb can write it, so any other value is the raw-SQL tamper signature

After:

> `meta.events_archived_through` present, a non-negative integer, and **= 0 in schema v1 and v2** (the archive boundary stays unopened through the v2 bump — amendment `verify-gains-an-install-partition-and-the-schema-moves-to-2`; D7 still owns opening it) — no verb can write it, so any other value is the raw-SQL tamper signature

The same wording change lands in the code and in the reference, all four sites
read this session:

- `internal/rules/rules.go:416` — the printed message
  `` ; must be exactly "0" in schema v1 — any other value is the raw-SQL tamper signature ``
  becomes `` ; must be exactly "0" in schema v1 and v2 — any other value is the raw-SQL tamper signature ``.
- `internal/rules/rules.go:358` — the `r9` doc comment's "and exactly 0 in
  schema v1" becomes "and exactly 0 in schema v1 and v2".
- `internal/rules/rules.go:395` — `boundaryViolation`'s doc comment "R9's
  second clause: in schema v1 the archive boundary must be present" becomes
  "in schema v1 and v2 the archive boundary must be present".
- `docs/v0-entity-state-reference.md:2812` — E-META invariant (b)'s "**= 0 in
  schema v1**" becomes "**= 0 in schema v1 and v2**", and
  `docs/v0-entity-state-reference.md:3067` — "stated and inactive at schema
  v1" becomes "stated and inactive at schema v1 and v2".

### 8. `docs/v0-spec.md` §7 — R11's row

Before (`docs/v0-spec.md:2759`, the row's closing sentence):

> The enforcement landed (amendment `landed-code-clears-its-riders`); the variant table's fifth row exercises it |

After:

> The enforcement landed (amendment `landed-code-clears-its-riders`); the variant table's fifth row exercises it. **R11's severity is partition-dependent, and it is the only rule whose is** (amendment `verify-gains-an-install-partition-and-the-schema-moves-to-2`): **advisory** in full `verify`, exactly as before, because its own detection is documented best-effort with a stated false-negative ceiling and must not fail an ordinary run; **red** in `--install`, the partition whose entire question this rule answers, asked deliberately by a caller who wants the verdict; and **absent from `--fast`**, unchanged. The reason does not generalise to R10, R13, R15 or R16, whose subject is tracker content rather than the installation. **`adopt.hooks_mode = none` silences it in both partitions**: the key records a deliberate decision not to activate git hooks, and a warning about an absence the operator chose and recorded is noise, not a finding — the recorded value is the only thing that can silence it, an unrecorded one (the empty seed) leaving R11 to say what it says today. The predicate above is untouched in every clause, and the per-hook message text is reused verbatim across both partitions so that one condition never acquires two descriptions |

### 9. `docs/v0-spec.md` §7 — two new Stage-1 rows

Appended after the R17 row (`docs/v0-spec.md:2764`), before the blank line at
`:2765`:

> | R18 | A recorded **per-repository** `adopt.*` choice is contradicted by the working tree (amendment `verify-gains-an-install-partition-and-the-schema-moves-to-2`). Evidence: the `meta` row, plus the one file its value names — `adopt.gitignore = merged` ⇒ the tracked `.gitignore` carries the template's anchored entries; `adopt.instruction_host` ⇒ the file its value names exists and carries the selftracked section; `adopt.sql_denial = settings` ⇒ `.claude/settings.json` parses and its `permissions.deny` array holds `Bash(sqlite3:*)`; `adopt.session_delivery = settings_hook` ⇒ that file's `hooks.SessionStart` member exists. **Two keys carry no predicate and R18 never fires on them, stated rather than left to be discovered**: `adopt.binary_channel`, because how a binary was obtained leaves no repository evidence — a lookup from inside the running binary is tautological, and the key exists so the record is complete and the report can print it; and `adopt.hooks_mode`, because its evidence is per-clone and belongs to R11 by the distinction above. Each finding names its repair in the §7 convention: re-run the stage, or record the choice actually made (`config set adopt.<key> …`). **Red in full `verify` and in `--install`; not in `--fast`** — it reads the filesystem, the same reason R2, R3, R5, R11 and R13 sit out of the fast set, so no commit can newly fail on it. It is silent by construction on a tracker that recorded no choice: the empty seed is a claim about nothing, and R18 judges only claims the repository itself made — which is what makes a red here safe, since `verify` never asserts that an installation *should* exist |
> | R19 | The adoption record is **incomplete**: a key of the closed `adopt.*` set still holds the empty seed (amendment `verify-gains-an-install-partition-and-the-schema-moves-to-2`). Evidence: the `meta` rows alone — no filesystem, no git. **Red in `--install` only**: it is not run in full `verify` and is not in `--fast`, because "no adoption stage has run here" is the ordinary state of a repository that installed the tool the plain way, and reporting it outside the partition that asks about installation would make every such tracker permanently red for a true statement nobody asked for. Inside `--install` it is the partition's primary verdict, and it takes precedence over R18 on the same key: an unrecorded choice is reported as unrecorded, never as contradicted. The rule's element list is **the key set and not a rule-id list**, which is the whole reason two ids cover six elements and a later adoption stage costs a key and a predicate rather than a rule and a fixture |

### 10. `docs/v0-spec.md` §7 — the red-fixture sentence

Before (`docs/v0-spec.md:2766`):

> Every rule ships with a red fixture; a gate that cannot fail is decoration.

After:

> Every rule ships with a red fixture; a gate that cannot fail is decoration.
> **R18 and R19 ship theirs per predicate, not per rule** (amendment
> `verify-gains-an-install-partition-and-the-schema-moves-to-2`): R18 takes one
> red fixture per `adopt.*` key that has a disk predicate — four of the six —
> because one fixture for the rule would leave three predicates unproven, and
> R19 takes one per key, its predicate being the same read six times. R11's
> fixture set gains two rows rather than a new fixture: the existing variant
> table run under `--install` (where the same state is red) and one under
> `adopt.hooks_mode = none` (where it is silent).

**This is an insertion mid-paragraph, not an append.** `docs/v0-spec.md:2766`
is followed at `:2767-2768` by "**R17's fixture is built the only way its state
is reachable**: a crafted dump `load`ed into a scratch tracker …" (re-read this
session), so the three sentences above are inserted **between `:2766` and
`:2767`**, and the R17 sentence keeps its place immediately after them.

### 11. `docs/v0-spec.md` §8.1 — the header contract

Before (`docs/v0-spec.md:2808-2811`):

> trailing newline; no banners beyond the **single header comment line**, which
> carries `schema_version` plus the tasks/artifacts id high-water for human
> readers (never events/worklog seq — those change on every verb and would put
> the header into every diff). The header's `schema_version` is normative for

After:

> trailing newline; no banners beyond the **single header comment line**, which
> carries `schema_version` plus the tasks/artifacts id high-water for human
> readers (never events/worklog seq — those change on every verb and would put
> the header into every diff) **and, from schema v2 on, `body_sha256`, a
> lowercase-hex SHA-256 over every byte of the dump after this line's
> terminating LF** (amendment
> `verify-gains-an-install-partition-and-the-schema-moves-to-2`; owner ruling
> 2026-08-11, parked then against the first §8.6 bump and landing with it).
> The field order is fixed — `schema_version`, `tasks`, `artifacts`,
> `body_sha256` — and the digest covers the DDL block and every data line,
> i.e. everything the header does not itself carry; it cannot cover the header,
> which contains it, and the two human-readable high-water fields therefore
> stay outside it, steering nothing (the loader reads only `schema_version`
> from the line). The digest **changes on every write**, and the exception to
> the events/worklog-seq rule above is deliberate: that rule keeps a field out
> of the header when it buys nothing, and this one buys the whole body's
> integrity. It is a **defence against accidental mutation and not against a
> hostile author**, who recomputes it alongside the dump — the ceiling §8.5's
> residue paragraph already stated. A dump repaired by hand — the recovery
> §7's R17 names — is repaired together with its digest:
> `tail -n +2 <dump> | shasum -a 256`. The header's `schema_version` is
> normative for

### 12. `docs/v0-spec.md` §8.5 — step 1

Before (`docs/v0-spec.md:3047-3049`):

> 1. The DDL block must **byte-equal the compiled-in canonical DDL** for the
>    dump's schema version — not "look valid", byte-equal. A tampered trigger
>    or CHECK body is thereby unloadable.

After:

> 1. The DDL block must **byte-equal the compiled-in canonical DDL** for the
>    dump's schema version — not "look valid", byte-equal. A tampered trigger
>    or CHECK body is thereby unloadable. **From schema v2 on, the header's
>    `body_sha256` must equal the SHA-256 of every byte after the header
>    line** (amendment
>    `verify-gains-an-install-partition-and-the-schema-moves-to-2`; §8.1 fixes
>    the field): a mismatch is a hard refusal (exit 2) in this door's own
>    class, naming both digests and the recompute recipe, and it closes the
>    residue below against **accidental** mutation of any shape — a dropped
>    row, a lost merge hunk, a truncated file, a hand-edited literal — while
>    closing nothing against a hostile author, who recomputes it. The field
>    belongs to the **v2 header grammar**: a v1 dump carries none and is never
>    asked for one, which is why the check could only arrive with a version.
>    **`load --force` does not relax it**: `--force` governs what happens to
>    the destination — §8.3's discard floor — never what this door accepts,
>    and relaxing it there would remove the defence on the one path where an
>    accidentally truncated dump costs everything. No `verify` rule is added:
>    R1's first conjunct already compares the regenerated dump to the tracked
>    one byte for byte, header included, so a wrong digest in a tracked dump is
>    already R1-red and a second rule would be a second name for one finding.

### 13. `docs/v0-spec.md` §8.5 — step 3's closed key set

Before (`docs/v0-spec.md:3060-3064`):

>    header (§8.1), or — amendment
>    `load-validates-meta-against-a-closed-key-set` — whose `meta` carries
>    **any key outside the closed schema-v1 set** (`schema_version`,
>    `events_archived_through`, `production_globs`, `idle_days`,
>    `prime_cap`): the grammar whitelist constrains statement *shape*, not

After:

>    header (§8.1), or — amendments
>    `load-validates-meta-against-a-closed-key-set` and
>    `verify-gains-an-install-partition-and-the-schema-moves-to-2` — whose
>    `meta` carries **any key outside the closed key set of the dump's own
>    schema version**: schema v1's five (`schema_version`,
>    `events_archived_through`, `production_globs`, `idle_days`,
>    `prime_cap`) and schema v2's eleven — those five plus
>    `adopt.binary_channel`, `adopt.gitignore`, `adopt.instruction_host`,
>    `adopt.sql_denial`, `adopt.session_delivery` and `adopt.hooks_mode`, each
>    additionally held to its §6.2 closed vocabulary **or the empty seed**,
>    which is a value `config set` cannot write and the door must therefore
>    admit. The set is keyed by version because the door reads old dumps too
>    (§8.6's hydration source), so a v1 dump carrying an `adopt.*` key is
>    refused exactly as it is today: the grammar whitelist constrains statement *shape*, not

Before (`docs/v0-spec.md:3086-3089`):

>    `schema_version` is checked against the header above,
>    `events_archived_through` is bound by the load battery's R9. New
>    keys arrive only with schema versions, which is what makes the set
>    closed per version.

**The last quoted line is quoted to its first sentence only, and this delta
replaces that sentence — not the four lines.** On disk `:3117` reads
`` closed per version. The build then stamps `PRAGMA `` (re-read this
session), continuing into `:3118-3120` (`` user_version`/`application_id`
from the `meta.schema_version` row (the dump carries no PRAGMAs, and a
freshly built DB defaults to 0 — without this stamp the next verb would
spuriously re-migrate a current DB) and ``). That clause and everything after
it is **preserved verbatim** following the insertion.

After:

>    `schema_version` is checked against the header above,
>    `events_archived_through` is bound by the load battery's R9. New
>    keys arrive only with schema versions, which is what makes the set
>    closed per version — and schema v2 is the first exercise of that rule
>    rather than an exception to it (amendment
>    `verify-gains-an-install-partition-and-the-schema-moves-to-2`): the six
>    `adopt.*` keys could not be added under v1, and the version number exists
>    to make the difference, since an older binary meeting a v1-header dump
>    carrying them would hard-refuse with an unknown-key message while a
>    v2 header produces the forward-only "upgrade selftracked" refusal below.

**One further occurrence of the v1-scoped wording is deliberately excluded**:
`docs/v0-spec.md:192` reads "load door validates `meta` against the closed
schema-v1 key set" (re-read this session) and is a **revision-history** line
recording what amendment `load-validates-meta-against-a-closed-key-set` did at
its own revision. History states what was true then, not what is true now, so it
is left byte-for-byte alone — as is every other schema-v1 mention inside the
revision history.

### 14. `docs/v0-spec.md` §8.5 — the accepted-residue paragraph

Before (`docs/v0-spec.md:3109-3113`, the paragraph's closing clause):

> tracked one) and the tracked dump's own git diff, and the hole stays open by
> owner ruling 2026-08-11, a dump-header row-count/checksum being parked as a
> piggyback on the first future §8.6 schema-version bump (it defends only
> against accidental truncation, since a hostile author forges it alongside the
> dump, and alone would cost the whole §8.6 subsystem for a new version).

After:

> tracked one) and the tracked dump's own git diff. **The hole closed at schema
> v2, against accident and not against malice** (amendment
> `verify-gains-an-install-partition-and-the-schema-moves-to-2`, task #169):
> the owner's ruling of 2026-08-11 left it open and parked a dump-header
> row-count/checksum as a piggyback on the first §8.6 version bump, and this is
> that bump. The parked measure landed as the **more general of the two shapes
> the ruling named** — a `body_sha256` digest over the whole body (§8.1, step 1
> above) rather than per-table row counts — because the digest subsumes them
> (a dropped row changes it) and additionally catches every mutation a count
> cannot see: a rewritten literal, a reordered pair of rows, a truncation that
> lands on a line boundary. Its ceiling is unchanged from the ruling's own
> statement: a hostile author recomputes the digest alongside the dump, so this
> defends against accidental truncation and hand-editing only, and the three
> external controls above remain the ones that see a deliberate forgery. A v1
> dump carries no digest and is judged exactly as before, which is what keeps
> §8.6's old-dump hydration source loadable.

### 15. `docs/v0-spec.md` §8.6 — the CI bullet and the closing bullet

Before (`docs/v0-spec.md:3205-3210`):

> - CI: a golden corpus with one dump per historical schema version — load →
>   migrate → full verify → byte-determinism; a commutativity check (migrating
>   via the live DB ≡ via the dump; asserted at `events_archived_through = 0`,
>   the only v0 state — D7 revisits); a refusal fixture for version N+1.
> - v0 ships schema version 1; the machinery above is the *policy* — the first
>   transform is written when version 2 exists.

After:

> - CI: a golden corpus with one dump per historical schema version — load →
>   migrate → full verify → byte-determinism; a commutativity check (migrating
>   via the live DB ≡ via the dump; asserted at `events_archived_through = 0`,
>   the only v0 state — D7 revisits); a refusal fixture for version N+1.
>   **The corpus is a tracked artefact from v2 on and not a described
>   obligation** (amendment
>   `verify-gains-an-install-partition-and-the-schema-moves-to-2`): a frozen
>   v1 dump per historical version, the byte-exact v2 dump each is expected to
>   migrate into, and a header-only dump one version past the binary for the
>   refusal leg. Freezing the **expected output** as well as the input is what
>   makes the byte-determinism clause checkable rather than self-referential —
>   a test that re-serializes and compares against its own re-serialization
>   asserts nothing.
> - **v1 → v2 is the first transform, and `T_1` does one thing**: it appends
>   the six `adopt.*` `meta` rows at the empty seed and **re-sorts the `meta`
>   table's rows by key**, because the serializer orders that table by `key`
>   and `adopt.*` sorts ahead of `events_archived_through` — the PK-order
>   obligation above is not satisfied by appending. DDL(2) differs from DDL(1)
>   in the `tasks_inreview_exit_note` WHEN clause (`TRIM`, task #261) and in
>   the `meta` comment block, both of them schema text that could move only
>   with a version; no table, column, index or CHECK changes, so the loader
>   whitelist's column lists are identical for the two versions and `T_1`
>   moves no data between tables.

### 16. `docs/v0-spec.md` §9 — `init`'s seeding sentence

Before (`docs/v0-spec.md:3257-3262`):

> entries, and seeds the `meta` system rows (`schema_version`,
> `events_archived_through` = `0` — §8.2) **and the three configuration keys
> at their §5.1 defaults** (`production_globs`, `idle_days`, `prime_cap`) —
> so a configuration key is never absent in a database `init` produced, and
> no reader needs a fallback (amendment
> `init-seeds-the-configuration-defaults`).

**Line 3262 is quoted to its first sentence only, and this delta replaces that
sentence — not the six lines.** On disk `:3262` reads
`` `init-seeds-the-configuration-defaults`). A database reaching a verb with ``
(re-read this session), continuing into `:3263-3264` ("a key absent anyway (raw
SQL, a legacy artifact — routes the integrity model already classes as
tampering) meets three stated, deliberately …"). The clause
`A database reaching a verb with …` and everything after it is **preserved
verbatim** following the insertion; applied as a naive six-line block replace
this delta would drop that clause and orphan the two lines below it.

After:

> entries, and seeds the `meta` system rows (`schema_version`,
> `events_archived_through` = `0` — §8.2) **and the three configuration keys
> at their §5.1 defaults** (`production_globs`, `idle_days`, `prime_cap`) —
> so a configuration key is never absent in a database `init` produced, and
> no reader needs a fallback (amendment
> `init-seeds-the-configuration-defaults`) — **and, from schema v2 on, the six
> `adopt.*` keys at the empty seed** (amendment
> `verify-gains-an-install-partition-and-the-schema-moves-to-2`). The seeding
> is not optional and is not a default in the reader's sense: `config set`
> cannot create a row, only update one, so a key `init` did not seed is a key
> no verb can ever write; and the empty value is the honest one, because
> `init` prints the activation recipe and cannot know whether the operator
> followed it. The consequence is stated rather than discovered: `verify
> --install` on a repository installed this way reports six unrecorded choices
> and exits 1, which is true — no staged adoption ran there — and costs
> nothing, `--install` being opt-in and called by no gate.

### 17. `docs/v0-spec.md` §12 — the salt sentence

The passage is a bullet continuation and every line carries a two-space
indent, which the After block preserves. Before (`docs/v0-spec.md:3934-3936`):

>   is serialized into the tracked dump, so a salt stored there would be
>   published beside the digest it salts, and §6.2 admits new `meta` keys
>   only with a schema version.

After:

>   is serialized into the tracked dump, so a salt stored there would be
>   published beside the digest it salts, and §6.2 admits new `meta` keys
>   only with a schema version — a rule schema v2 exercises rather than
>   weakens (amendment
>   `verify-gains-an-install-partition-and-the-schema-moves-to-2`: six keys,
>   one version bump, one transform), and one the salt would still fail on
>   its own terms, since publication and not admission is its objection.

### 18. `docs/v0-spec.md` §16 — the golden corpus obligation

Before (`docs/v0-spec.md:4212-4216`):

>   `go fix -diff` clean + govulncheck (§3.2); a **testscript e2e suite** —
>   each scenario a txtar script running the real binary in a fresh temp dir,
>   git fixtures generated in-script (real objects for hook/divergence/R5
>   tests), golden `cmp` on dumps and JSON, exit codes asserted; from schema
>   version 2 on, the golden old-dump migration corpus (§8.6).

After:

>   `go fix -diff` clean + govulncheck (§3.2); a **testscript e2e suite** —
>   each scenario a txtar script running the real binary in a fresh temp dir,
>   git fixtures generated in-script (real objects for hook/divergence/R5
>   tests), golden `cmp` on dumps and JSON, exit codes asserted; from schema
>   version 2 on, the golden old-dump migration corpus (§8.6) — **which
>   activates with this revision** (amendment
>   `verify-gains-an-install-partition-and-the-schema-moves-to-2`) as three
>   tracked files per historical version: the frozen old dump, the byte-exact
>   dump the migration is expected to produce, and, once, a header-only dump
>   one version past the binary for the forward-only refusal leg. The step
>   asserts, per version: the old dump loads under its own grammar, migrates,
>   passes full `verify`, and re-serializes **byte-equal to the frozen
>   expected dump**; and that migrating via the live DB and via the dump reach
>   the same bytes. It is the largest single cost a schema version carries and
>   is the price §8.6's fossil model was chosen at.

### 19. `docs/v0-spec.md` — status line and revision history

`docs/v0-spec.md:13`: "revision 3.131" → "revision 3.132" — the sibling
`the-hook-warns-when-it-is-not-active` landed first and took 3.131 (drafter's
note 5). The history's closing line, now `docs/v0-spec.md:1550`, reads:

> first adoption round) (rev 3.131) → this revision.

**Only the trailing `this revision.` is replaced; the prefix `first adoption
round) (rev 3.131) → ` stays put.** It becomes:

> (rev 3.131) → `verify` gains an `--install` partition and the schema moves to
> 2 — one amendment for four things, because three of them could reach the
> tree only through a schema version and the fourth is that version's reason.
> **(1) `verify --install`** (task #232): `verify` exited 0 on a repository
> where no adoption stage had ever run, install-class checks being advisory or
> absent — R11 covers git-hook chaining only, nothing covered the
> session-start delivery at all, and R10 was never an install-class rule. The
> fix is a **partition selector symmetric with `--fast`**, not a superset:
> Stage 0's `quick_check` plus R11, **R18** and **R19** and no data rule, so a
> green `--install` is a claim about the installation and never about tracker
> integrity; the two selectors given together are a verb-body refusal at exit
> 1, code `usage`. **R18** is a recorded `adopt.*` choice contradicted by the
> working tree — red in full `verify` too, safe there because its premise is a
> row the repository itself wrote, and silent by construction on a tracker that
> recorded nothing. **R19** is a key still holding the empty seed, red in
> `--install` only. **R11's severity becomes partition-dependent**, advisory in
> full `verify` and red in `--install`, silenced in both by
> `adopt.hooks_mode = none`; its predicate and message text are untouched, so
> one condition never acquires two descriptions. Six `adopt.*` keys carry the
> vocabulary of what a complete install is, which is why **two rule ids cover
> six elements** and a later adoption stage costs a key and a predicate rather
> than a rule and a fixture. §7 also defines, for the first time, the
> **per-repository / per-clone** distinction the two rules split on: R18 judges
> evidence every clone reproduces, R11 judges evidence true of one machine, and
> that is the whole reason one is red in an ordinary run and the other is not.
> **(2) The schema moves to 2**, because new `meta` keys are admitted only with
> a schema version and the load door fail-closes on any key outside the closed
> set — so the six keys were unreachable under v1. `T_1` appends the six rows
> at the empty seed and **re-sorts `meta` by key**, the serializer's own order,
> which a bare append would violate; DDL(2) differs from DDL(1) in one trigger
> and one comment; §16's golden old-dump migration corpus **activates**, as
> tracked frozen dumps plus the byte-exact output each must migrate into. The
> §8.6 machinery was built at v0 and unused since; this revision writes its
> first registry entry rather than building it. **(3) The dump header carries
> `body_sha256`** (task #169), the row-count/checksum the owner parked on
> 2026-08-11 against exactly this bump, landed as the more general of the two
> shapes the ruling named: a digest over the whole body subsumes per-table row
> counts and additionally catches a rewritten literal, a reordered row and a
> boundary-aligned truncation. `load` checks it beside the byte-equal DDL gate,
> a mismatch being that door's own hard refusal at exit 2; `load --force` does
> not relax it, `--force` governing the destination and never the door; no
> `verify` rule is added, R1's first conjunct already comparing the tracked
> dump byte for byte. §8.5's accepted residue — a dropped, internally
> consistent `task_links` row — is closed **against accident and not against
> malice**, which is the ceiling the ruling itself stated. **(4) The
> `tasks_inreview_exit_note` trigger tests `TRIM(NEW.status_note) = ''`** (task
> #261), the edit parked at rev 3.93 because §8.5 requires a dump's DDL block
> to byte-equal the compiled-in DDL and schema text moves only with a version.
> No verb's behaviour changes — the verb path has refused a blank verdict since
> rev 3.93 — the raw-UPDATE floor rises, and the residue test that has kept the
> gap measurable flips from asserting it open to asserting it closed. **What
> did not change**: `--fast`'s membership and behaviour, so no commit can newly
> fail; R11's predicate; every other advisory's severity; any table, column,
> index or CHECK; the SessionStart hook script, whose rewrite (task #233)
> travels its own amendment
> (`verify-gains-an-install-partition-and-the-schema-moves-to-2`, §5.1, §6.1,
> §6.2, §7, §8.1, §8.5, §8.6, §9, §12, §16; tasks **#232**, **#169**, **#261**,
> epic `pilot-rework` story S5)
> (rev 3.132) → this revision.

### 20. `docs/migration-guide.md` §7 — the live install

Before (`docs/migration-guide.md:309-315`):

> Then chain the hooks per the printed recipe (subprocess calls added to
> your existing hooks — never `source`), and confirm your own gate still
> passes end to end. Everything `init` and the chaining touched is left
> for your review as ordinary working-tree changes; commit them when
> satisfied. From here on, state changes go through verbs only — `prime`
> is the session-start read, and the generated `PROMPT.md` carries the
> working contract.

After:

> Then chain the hooks per the printed recipe (subprocess calls added to
> your existing hooks — never `source`), and confirm your own gate still
> passes end to end.
>
> Then record what you chose and check it:
>
> ```sh
> selftracked config set adopt.hooks_mode chained     # or hooks_path, or none
> selftracked config set adopt.instruction_host claude_md
> selftracked config set adopt.binary_channel go_install
> selftracked config set adopt.gitignore merged
> selftracked config set adopt.sql_denial settings
> selftracked config set adopt.session_delivery settings_hook
> selftracked verify --install    # the install partition: 0 violations
> ```
>
> `verify --install` is a **separate partition**, not part of the `verify` you
> ran above: it checks the installation and no tracker data, so a green
> `--install` says nothing about your rows and a green `verify` says nothing
> about your install. Run it **after** chaining, never before — the six
> `adopt.*` keys start empty on a fresh `init`, and an empty key means "no
> choice recorded", which the partition reports as a violation until you record
> one. Each key takes one value from a closed list the refusal prints; there is
> no free-text answer, and no way to write the empty value back. If a later
> refactor removes something you recorded — the settings file replaced, the
> instruction section deleted — plain `verify` goes red on it, because a
> recorded claim that disk contradicts is a defect and not a warning.
> Everything `init` and the chaining touched is left
> for your review as ordinary working-tree changes; commit them when
> satisfied. From here on, state changes go through verbs only — `prime`
> is the session-start read, and the generated `PROMPT.md` carries the
> working contract.

### 21. `docs/migration-guide.md` §9 — the DoD's executable clause

Before (`docs/migration-guide.md:418-425`):

> **What enforces what, plainly.** One thing here is executable and the rest is
> not. Part 5 has you add a runnable criterion naming the audit document's path
> to the adoption epic, so `epic close` refuses while that document is missing —
> that is a command, and it checks **existence only**. Whether the audit was
> honestly conducted, and whether its verdict was right, is a reviewer's
> judgement reading the document and the import story's `gate`/`review` fields.
> Nothing lints this guide, so the rest of this section is discipline you keep,
> not a gate you pass.

After:

> **What enforces what, plainly.** Two things here are executable and the rest
> is not. Part 5 has you add a runnable criterion naming the audit document's
> path to the adoption epic, so `epic close` refuses while that document is
> missing — that is a command, and it checks **existence only**. The second is
> `selftracked verify --install`, added as a runnable criterion on the same
> epic: it exits 0 only when every `adopt.*` choice is recorded and none is
> contradicted on disk, so an adoption that stopped halfway cannot close its
> own epic. It checks the **install**, not the import: it reads no tracker row,
> and a green `--install` beside a green `verify` are two independent
> statements. Whether the audit was
> honestly conducted, and whether its verdict was right, is a reviewer's
> judgement reading the document and the import story's `gate`/`review` fields.
> Nothing lints this guide, so the rest of this section is discipline you keep,
> not a gate you pass.

## Riders — checked rather than assumed

- **`docs/v0-test-design.md`** (revision **77** at `:3` at drafting, re-read
  this session; the sibling `the-hook-warns-when-it-is-not-active` takes **78**,
  so this amendment is **78 → 79**). Every family's next free id was taken from
  `grep -n "^| TC-<F>-" docs/v0-test-design.md | cut -d'|' -f2 | sort -n | tail -1`,
  run this session: `TC-OBS-154`, `TC-META-55`, `TC-HOOKS-57`, `TC-MIG-11`,
  `TC-LOAD-35`, `TC-DB-75`. The `--fast` partition's own cases live under
  `TC-OBS` — a grep for the two `--fast` spellings over
  `docs/v0-test-design.md` (`grep -c -- '--fast' docs/v0-test-design.md`, run
  this session) returns **38** lines, and of the case rows among them `TC-OBS`
  carries **23** — against TC-SKIP 2, TC-PAIR 2, TC-IMP 2, TC-HOOKS 2, TC-SW 1
  and TC-REG 1 — more than every other family put together, which is why
  `--install`'s partition rows go there.
  - **`TC-OBS-155`..`-159`** — the partition: `--install` runs Stage 0's
    `quick_check` plus R11/R18/R19 and no data rule (a corrupt-row instance
    green under `--install`, red under full `verify`); the one-line-per-key
    report in §6.2 order with its four verdict shapes; `--fast --install`
    refused `usage` at exit **1** with nothing on stdout; `--quiet --install`
    byte-empty stdout with the exit code carrying the answer; the `--json`
    document's `"install"` bool, three-valued `mode`, and `"ok"` array empty
    as `[]`.
  - **`TC-META-56`..`-63`** — the six keys: each key's closed vocabulary
    accepted and one out-of-domain value refused at exit 1; the empty string
    refused at `config set` on every one of them; `init` seeding all six
    empty; `config ls` printing the two populations; the load door admitting
    the eleven-key v2 set and refusing a twelfth; the load door refusing an
    `adopt.*` key inside a **v1**-header dump.
  - **`TC-HOOKS-58`, `-59`** — R11 red under `--install` on the same state the
    variant table already drives advisory under full `verify`; R11 silent in
    both partitions when `adopt.hooks_mode = none`, and speaking again when
    the key holds the empty seed.
  - **`TC-MIG-12`..`-15`** — `T_1` against the golden corpus: a frozen v1 dump
    migrates and re-serializes **byte-equal to the frozen expected v2 dump**;
    the six `adopt.*` rows land in `meta`'s **key order** and not appended
    (the row this rider exists for — a naive append passes every gate and
    produces a wrong dump); commutativity (live-DB hydration ≡ dump
    hydration); a header-only `schema_version=3` dump refused
    `needs-newer-binary` at exit 2.
  - **`TC-LOAD-36`..`-38`** — the header digest: a v2 dump whose body was
    mutated by one byte refused at exit 2 with both digests named; a v2 dump
    whose digest is correct loading green; a **v1** dump with no digest field
    loading green under `Steps[1]`'s grammar; and `load --force` refusing the
    mismatched dump exactly as plain `load` does.
  - **`TC-DB-76`** — the trigger: a raw `UPDATE` leaving IN-REVIEW with a
    whitespace-only `status_note` refused by `tasks_inreview_exit_note`, an
    empty one still refused, a real one still admitted.
  - **`TC-REG-34` (`docs/v0-test-design.md:4400`, re-read this session) is
    edited, not added.** Its RESIDUE clause currently reads, verbatim:
    "RESIDUE, asserted as OPEN: `internal/schema/ddl.sql`'s trigger
    `tasks_inreview_exit_note` is NOT edited and still tests bare emptiness, so
    a whitespace-only `status_note` written off the verb path passes it, while
    an EMPTY one is still refused — the `TRIM` edit being schema text §8.5
    requires to byte-equal the compiled-in canonical DDL, parked against the
    first §8.6 schema-version bump, and asserted here so the accepted gap is a
    measured fact this suite would notice being silently closed or widened".
    It becomes: "RESIDUE, CLOSED at schema v2 (amendment
    `verify-gains-an-install-partition-and-the-schema-moves-to-2`, task #261):
    `internal/schema/ddl.sql`'s trigger `tasks_inreview_exit_note` now tests
    `TRIM(NEW.status_note) = ''`, so a whitespace-only `status_note` written
    off the verb path is refused exactly as an EMPTY one is; the edit was schema
    text §8.5 requires to byte-equal the compiled-in canonical DDL and could
    move only with the first §8.6 schema-version bump, which is where it moved.
    This row's own assertion flips with it — the gap it kept measurable is the
    gap that closed, and the case stays here rather than being deleted, so the
    closure is as measured as the gap was." The row keeps its id, class,
    provenance and every other column.
  - **`TC-LOAD-19` (`docs/v0-test-design.md:4269`, re-read this session) is
    re-keyed, not deleted.** Its case column currently reads, verbatim: "dump
    seating a sixth `meta` key `active_verb` → hard refusal naming the key,
    bounded". The v2 set is **eleven** keys — v1's five plus the six `adopt.*`
    — so "a sixth key" is lawful at v2 and the premise moves to a **twelfth**:
    the column becomes "dump seating a twelfth `meta` key `active_verb` → hard
    refusal naming the key, bounded". `active_verb` is outside both closed sets
    and is refused at v2 exactly as at v1; what goes stale is the ordinal, not
    the verdict. The script
    `test/e2e/testdata/TC-LOAD-19-step-4b-refuses-a-sixth-meta-key.txtar` is
    **renamed** to `TC-LOAD-19-step-4b-refuses-a-twelfth-meta-key.txtar`, its
    fixture seats the eleven lawful keys before the offending one, and its
    assertion at `:14` moves to the v2 message text. The row keeps its id,
    class, provenance and every other column.
  - Header revision **78 → 79** with the landing date; §13's counts
    (`docs/v0-test-design.md:4517-4518`, currently **1847 cases**, `contract`
    1621, `char` 176, `regression` 50, and the per-prefix table at
    `:4520-4535`) are recomputed by `scripts/check-test-design.py`, **never by
    hand**.
- **`docs/v0-entity-state-reference.md` — five entries must be re-read at
  application** (R9's two further mirrors, `:2812` and `:3067`, are delta 7a's).
  `grep -n '^## \|^### ' docs/v0-entity-state-reference.md`
  (run this session) locates them.
  - **`:2776` (E-META)** — field 3 states "*Configuration keys*, a closed list
    in schema v1 — `production_globs`, `idle_days`, `prime_cap`" (`:2783-2784`,
    read this session). This becomes **incomplete rather than false**: it must
    name the second population, its closed vocabularies, the empty seed and the
    fact that `config set` cannot write it. Precedent for editing this file in
    place with a `rev 3.132` anchor and no document-revision bump: the two
    amendments of 2026-09-03 did exactly that.
  - **`:2854` (E-META, outside field 3)** — reads "any key outside the closed
    schema-v1 set, or any of the three" (re-read this session), the load door's
    own clause restated. It takes the per-version phrasing of delta 13, and it
    is called out separately because it sits outside the field the bullet above
    covers and is easy to edit field 3 without noticing.
  - **`:4087` (§9, the `verify` verb-signature row)** — the row is **keyed** on
    the signature `verify [--quiet] [--fast]` (re-read this session), which
    delta 6 widens to `verify [--quiet] [--fast] [--install]`. The key is not
    decoration: `grep -c 'verify \[--quiet\] \[--fast\]' docs/v0-test-design.md`
    (run this session) returns **15** case rows citing that exact string in
    their source column, `TC-OBS-44`..`-46` among them
    (`docs/v0-test-design.md:3927-3929`). Leaving the key stale would point
    fifteen cases at a signature no document carries; the row's body must
    additionally state the third partition's rule subset beside the `--fast`
    one it already describes.
  - **`:3242` (E-DB)** — field 1 states the `user_version` stamp and its mirror
    in `meta` (`:3244-3246`, read this session). The version becomes 2, and
    this is the first entry in the document's life where a **historical**
    version exists at all, which its §8.6-facing invariants should say once.
  - **`:4152` (§10.2, `load` — the parser is the security boundary)** — the
    header-digest check and the per-version key set are both this section's
    subject; it must be re-read against deltas 12 and 13 and, if it enumerates
    the door's checks, extended rather than left one check short.
- **The load door's refusal message becomes per-version, and four e2e scripts
  plus four unit-test sites assert its current text.** `internal/load/meta.go:73`
  (re-read this session) emits

  > `%w: meta key %s is outside the closed schema-v1 set (%s)`

  Under v2 that sentence is false — the set named must be the dump's own
  version's — so it becomes

  > `%w: meta key %s is outside the closed schema-v%d set (%s)`

  where `%d` is the dump's **declared** version (`d.Version`, the selector of
  item 9) and the final `%s` is that version's key list: `metaKeyList` for v1
  (the five), `metaKeyListV2` for v2 (the eleven). Everything else about the
  message is unchanged — the dump-supplied key is still echoed through
  `quoteClipped`, bounded, this door being §8.5's stated security boundary.
  The assertions that must move with it, all located this session:
  - `test/e2e/testdata/TC-META-37-load-refuses-a-key-outside-the-closed-set.txtar:2,16`
  - `test/e2e/testdata/TC-META-39-the-refusal-bounds-the-dump-supplied-key.txtar:15`
  - `test/e2e/testdata/TC-META-47-a-planted-active-verb-never-reaches-epic-close.txtar:34`
  - `test/e2e/testdata/TC-LOAD-19-step-4b-refuses-a-sixth-meta-key.txtar:14` —
    renamed and re-keyed to a twelfth key per the `TC-LOAD-19` sub-bullet above.
  - `internal/load/meta_test.go:105-107` — three table rows whose `want` string
    is `meta key "…" is outside the closed schema-v1 set`.
  - `internal/load/fuzz_meta_test.go:11,156` — the fuzz target's doc comment
    ("the closed schema-v1 key set") and `metaSeedFamily`'s "keys outside the
    schema-v1 five", whose seed corpus needs a key outside the **eleven**.
  - `internal/load/export_test.go:10-12` — `MetaKeysV1` and its comment; the
    export gains a `MetaKeysV2` sibling, since the test that pins the closed set
    against what `init` seeds must now pin the v2 set.
  - `internal/load/build.go:150` — `requireMetaRows`'s doc comment, whose part
    (b) reads "the closed schema-v1 key set" and takes the per-version phrasing.
- **`internal/verify/declared_rules_test.go:216`
  (`TestDeclaredAdvisoryParserSeesTheLiteral`) and
  `internal/verify/verify_test.go:1348` (`TestRuleFixtureCoverage`) both walk
  the severity literal and the rule list** (the design doc's §2, its citations
  to be re-derived at application). Changing `advisoryRules`
  (`internal/verify/verify.go:35`) from `map[string]bool` to a
  partition-keyed shape changes what those walkers parse; both must be
  updated in the same change, and `TestRuleFixtureCoverage` additionally gains
  R18 and R19 to its coverage set.
- **Two tests already install a synthetic `Steps[1]`** —
  `internal/load/steps_test.go:27` (`Steps[1] = step`) and
  `internal/migrate/gate_test.go:68` (`load.Steps[1] = v1Step()`), both found
  by `grep -rn 'Steps\[' internal/ --include='*.go'`, run this session. Once
  `Steps[1]` is **real**, a synthetic one installed over it shadows production
  behaviour — **and the damage outlives the test**: both helpers register
  `t.Cleanup(func(){ … delete(Steps, 1) })` (`steps_test.go:28-31`,
  `gate_test.go:69-73`, both re-read this session), so the cleanup does not
  restore the shadowed entry, it **deletes the production one** for the whole
  remainder of the test binary. Every later test in that package then runs
  against a registry with no v1 step, and the failures land nowhere near the
  cause. That consequence is what forces the move to an **unused key** —
  `Steps[2]` with a synthetic v3, the same seam one version up — rather than a
  rewrite in place that keeps installing on key 1: a helper that saves and
  restores the real entry would work, but it is strictly more code for the same
  seam. Leaving them on key 1 as they stand is not an option.
  internal/migrate/gate_test.go moves with it in full, not only its key:
  `syntheticBump`'s `currentVersion` and `verb.GateVersion` literals (`:66-67`)
  become 3, the two fixture headers at `:213` and `:277` become
  `schema_version=2`, the From/To and `user_version` assertions (`:222`,
  `:237` and their siblings) become 2→3, and `v1Step()` (`:76`) becomes the
  v2 step — it derives its DDL from `schema.DDL()`, which is `DDL(2)` after
  this amendment, while the frozen v1 DDL lives only in the production
  `Steps[1]` entry.
- **Every test that pins `schema_version=1` or the five-key seed.**
  `grep -rn 'schema_version\|prime_cap' internal/ | grep _test` (run this
  session) returns, among others: `internal/schema/schema_test.go:241` (the
  seeded `meta` map, which must gain six rows and change `"schema_version"` to
  `"2"`), `internal/dump/serialize_test.go:119`
  (`strings.Contains(before, "schema_version=1")`),
  `internal/schema/gates_test.go:1051-1056` (the `user_version` ↔
  `meta.schema_version` mirror), `internal/load/load_test.go:137,146-147` (a
  test that fabricates a `schema_version=2` header to drive the
  newer-than-binary path — **this one inverts**: v2 is now the binary's own
  version and the fixture must move to 3),
  `internal/load/steps_test.go:196-208,250`, `internal/load/fuzz_test.go:24,29`,
  and `internal/derived/derived_test.go:187`. **The pin also lives outside
  `internal/`**: `test/mutation/mutation_test.go:155,163,171,417` each call
  `replaceOnce(valid, "schema_version=1 ", …)` — the mutation harness's own
  baseline for dropping, forging, corrupting and zero-padding the version field
  (found by `grep -n 'schema_version=1 ' test/mutation/mutation_test.go`, run
  this session). All four must move to `"schema_version=2 "`, or each mutant
  stops mutating the real header and the four mutation cases silently pass on a
  no-op. **Three** txtar scenarios grep the literal header:
  `internal/cli/testdata/dump-verb.txtar:13`
  (`grep 'selftracked dump schema_version=1' .selftracked/dump.sql`),
  `internal/cli/testdata/tasks-create.txtar:39`
  (`grep 'selftracked dump schema_version=1 tasks=4' .selftracked/dump.sql`)
  and `internal/cli/testdata/version-gate.txtar:2,14` — whose `:14` reads
  `exec sed '1s/schema_version=1/schema_version=99/' v1.sql`, the forged
  newer-version header the §8.6 dispatcher gate is driven with, and whose `:2`
  comment reads "The binary compiles schema version 1" (both re-read this
  session). All three must move to `=2`, and `tasks-create.txtar`'s `tasks=4`
  still matches as a
  substring only because `body_sha256` is appended **after** the high-water
  fields, which is why delta 11 fixes that order.
  `internal/dump/header_test.go:20-24,46,57` exercises `headerVersion` with
  headers carrying no digest field; those stay valid, since `headerVersion`
  scans for its own prefix and ignores the rest
  (`internal/load/parse.go:118-129`, read this session), but the **digest
  check** is a second, separate reader and its own cases are the `TC-LOAD`
  rows above.
- **The scaffold golden dump.**
  `internal/scaffold/testdata/golden/.selftracked/dump.sql:1` currently reads
  `-- selftracked dump schema_version=1 tasks=0 artifacts=0` (found by
  `grep -rn 'selftracked dump schema_version' internal/`, run this session).
  It is a byte-golden of `init`'s output and must be regenerated: the version
  becomes 2, the digest field appears, and six `adopt.*` rows join the `meta`
  block **ahead of** `events_archived_through` in key order — the same
  ordering fact `T_1` must honour, here visible as a diff.
- **`scripts/check-installed-copies.sh`** (`ls scripts/`, run this session)
  compares this repository's installed generated documents against the
  templates they ship. `PROMPT.md` is generated and carries §9's conventions,
  and it **does** enumerate the configuration keys — checked, not assumed:
  `PROMPT.md:249` and `internal/scaffold/templates/PROMPT.md:249` both read,
  byte-identically (both re-read this session),

  >   `` - `config ls` · `config set <production_globs|idle_days|prime_cap> VALUE` ``

  and both become

  >   `` - `config ls` · `config set <production_globs|idle_days|prime_cap|adopt.binary_channel|adopt.gitignore|adopt.instruction_host|adopt.sql_denial|adopt.session_delivery|adopt.hooks_mode> VALUE` ``

  — the same widening delta 5 makes to §6.2's `config` row, in the same style
  and the same key order. The two copies **move in one change or the gate
  fails**, `check-installed-copies.sh` comparing them byte for byte.
- **`scripts/check-doc-links.sh`** runs at landing; the deltas above add no
  relative links, and the golden-corpus paths named in delta 18 are described
  rather than linked.
- **ADRs: none is touched.** `ls docs/decisions/` (run this session) returns
  `0001-hostile-clone-filesystem-containment-is-out-of-scope.md`,
  `0002-the-governance-apparatus-is-the-method-not-the-product.md`, `README.md`
  and `_template.md`. Neither accepted ADR concerns `verify`, hooks, install
  completeness, the schema or migration, so **this amendment contradicts no
  accepted ADR** and proposes to supersede none.
- **No reader enumerates `meta`.** `grep -rn "FROM meta" internal/
  --include='*.go' | grep -v _test` (run this session) returns **ten** production
  reads, every one key-specific; only `internal/verb/dict.go:684-685`'s
  three-key `SELECT` changes, and it changes because `config ls` must print
  the new population. `prime` (`internal/verb/prime.go:221`) and `STATE.md`
  therefore need no work, and no `--json` document but `verify`'s changes
  shape.

## Evidence

The `verify --install` design is the one settled in
`docs/research/2026-09-03-verify-install-design.md`, read in full this session
and adopted without modification: §1 (origin, and the three load-bearing
findings — the coded advisory literal, R10 not being install-class, nothing
checking session-start delivery at all), §2 (the seven existing conventions
the design must fit, including the "new `meta` keys only with a schema
version" row that makes this a v2 bump), §3 (R18, R19, R11's partition
severity, and why R11's is the only partition-dependent one), §4 (the six
keys, their vocabularies, the empty seed, and the two honest limits —
`adopt.binary_channel` having no disk predicate and `adopt.hooks_mode` being
per-clone), §5 (the partition, its report format and its exit codes), §6 (the
contradiction promotion in plain `verify`), §7 (the interaction with the
plugin proposal's stage 8 and with today's scaffold), §8 (eight discarded
alternatives, all discarded on an existing convention, an existing rule's own
text, or the standing prefer-the-general-contract principle — the document's
own §8 closes "No fork is left open"), and §9 (the touched sections, turned
into deltas 1–21 **plus 7a** above — 1–19 and 7a the spec's, 20–21 the
guide's). Delta **7a** is not the design document's: R9's "= 0 in schema v1"
clause is a v1-scoped rule text the design did not name, and independent
verification found it.

Its `file:line` citations were **re-derived in this session and not trusted**:
`internal/verify/verify.go:35` (`advisoryRules`), `:45` (`route`), `:59`
(`Run`), `:96-99` (`stage0`'s `quick_check`), `:135` (`stage1`);
`internal/verify/verb.go:28` (the usage string, which reads
`verify [--quiet] [--fast] [--json]` in code against the spec row's
`verify [--quiet] [--fast]`), `:31` (`--fast`'s only declaration), `:68`
(`Status: 1`), `:142` (`mode`), `:170` (the JSON `"fast"` field);
`internal/verb/dict.go:649-656` (`configKeys`), `:684-685` (`configLS`'s
three-key `SELECT`); `internal/schema/schema.go:28` (`const Version = 1`),
`:40` (`stampSQL`), `:162-168` (`seedRows`); `internal/load/meta.go:24-30`
(`metaKeysV1`), `:37` (`metaKeyList`), `:48-54` (`configValueDomains`),
`:66-81` (`validateMeta`, whose refusal text is at `:73`);
`internal/load/build.go:153` (`headerVersion := d.Version`, the per-version
selector), `:150` (the comment naming "the closed schema-v1 key set").

The schema-version half is grounded in the machinery as it stands:
`internal/load/steps.go:26-41` (`TableSpec`, `Step`), `:47` (the empty
`Steps` registry and its "written by hand when its successor version is born"
comment), `:53` (`current`), `:57-75` (`grammar`, `grammarFor`), `:85-93`
(`Corpus` and the PK-order obligation restated in code);
`internal/load/parse.go:33` (`headerPrefix`), `:37-50` (`expectedColumns`),
`:92-116` (`parsePreamble`, the byte-equal DDL gate and the forward-only
refusal at `:102-105`), `:118-129` (`headerVersion`);
`internal/load/verb.go:191-206` (`parseAndMigrate`), `:212-218`
(`classifyRefusal`, exit 2); `internal/migrate/gate.go:81-109` (the two
comparisons and the tracked-dump forward-only refusal), `:113-127`
(`gateDatabase`, the DB-ahead refusal); `internal/dump/serialize.go:44` (the
`meta` table's `orderBy: "key"`), `:186-201` (`writeHeader`).
`docs/v0-spec.md:3192-3203` states the forward-only contract this amendment
relies on for "what happens to a v2 dump under a v1 binary": a hard exit-2
refusal naming the required upgrade, with `prime` surfacing the same condition
non-fatally as `"dump_requires_newer_binary": true`. The code that produces it
is `internal/load/parse.go:103-104` ("dump schema_version=%d requires a newer
binary (this one compiles v%d)") and `internal/migrate/gate.go:87-89` ("the
tracked dump is schema_version=%d but this binary compiles v%d — upgrade
selftracked (§8.6 forward-only)"), both read this session.

The two parked items are grounded in the tracker and in the spec's own
history: `selftracked show 169` and `show 261` (both run this session)
for the owner's 2026-09-03 unparking and bundling ruling;
`docs/v0-spec.md:404` and `:3110-3113` for the 2026-08-11 row-count/checksum
park; `docs/v0-spec.md:644-649` for the `TRIM` park;
`internal/schema/ddl.sql:280-284` for the trigger as it stands; and
`internal/verb/tasks_test.go:576-611` for the residue test whose middle leg
flips.

## Status

Status: **accepted — 2026-09-03** (batched mode: owner rulings of 2026-09-03 — #232 as the schema v1→v2 bump bundling #169 and #261; independent verifier round 1 ACCEPTABLE WITH EDITS, sixteen applied; round 2 after the sibling landed ACCEPTABLE WITH EDITS, six applied and read back) · applied 2026-09-04 (spec 3.132, test-design 79). Application follows as the S5 landing.

Tasks **#232** ("`verify` is insensitive to install completeness —
install-class rules are all advisory"), **#169** ("Piggyback candidate:
dump-header row-count/checksum rides the first schema-version bump") and
**#261** ("Trigger `tasks_inreview_exit_note` refuses whitespace-only
`status_note` (TRIM in the WHEN clause) — rides the schema v2 bump"), all
homed to epic `pilot-rework`, story **S5** · review tier **FULL** (plan §5,
D-EP7).

The owner's rulings this proposal restates rather than reopens, recorded in
English by meaning:

1. **2026-09-03** — #232's options fork is DISSOLVED to shape **gamma/A**: an
   additive `verify --install` detection mode in which install-class checks
   are violations (exit 1), plain `verify` otherwise unchanged **except** that
   a recorded `adopt.*` choice contradicted on disk becomes a violation
   (`selftracked show 232`).
2. **2026-09-03** — the deferred schema items **ride the same amendment as one
   bundle**: #169 and #261 land with #232's v1→v2 bump, under story S5
   (`selftracked show 169`, `show 261`).
3. **2026-08-11** — the §8.5 dropped-row hole stays open and a dump-header
   row-count/checksum is parked on the first §8.6 version bump
   (`docs/v0-spec.md:404`, `:3110-3113`). This proposal is that bump and
   discharges the park.
4. **Standing** — prefer the most general contract over one shaped by a single
   adoption. It is the principle that picks the digest over per-table row
   counts (Drafter's note 1) and the `adopt.*` key set over one rule id per
   install element.

## Drafter's notes

1. **#169's design was a genuine fork and it dissolved on the standing
   generality principle; the alternatives are recorded here rather than taken
   to the owner.** The 2026-08-11 ruling named "a dump-header
   row-count/checksum" without choosing between them, so three shapes were
   available:
   - **(α) A single body digest** — `body_sha256` over everything after the
     header line. **Adopted.**
   - **(β) Per-table row counts** — twelve `<table>=<n>` fields in the header.
     Catches a dropped or added row per table, which is exactly the named
     residue, and is human-readable in a git diff ("three rows disappeared").
     **Discarded**: it is a strict subset of (α)'s coverage — it sees a
     dropped row and not a rewritten literal, a swapped pair of rows, or a
     truncation that happens to remove whole lines from two tables in
     compensating numbers — while costing a twelve-field header line and a
     diff hunk that changes on every write anyway. Worked example: a merge
     resolution that keeps the line count and takes the wrong side of one
     `tasks` row passes (β) and fails (α).
   - **(γ) A single total row count.** **Discarded**: strictly weaker than
     (β), which is itself strictly weaker than (α).
   Cost is not the discriminator — all three are one linear pass over bytes
   already in memory, and SHA-256 is already computed over this exact file for
   the §8.4 sidecar — so the owner's standing principle ("prefer the most
   general contract") decides it without a value trade-off, and the fork is
   reported as dissolved rather than asked.
2. **Three sub-decisions inside #169 were made here and are flagged as
   design, not as restatement**, since the 2026-08-11 ruling fixed the
   contract and not the mechanism.
   - **`load --force` does not relax the check.** The alternative — exempting
     `--force` so a hand-repaired dump loads without a recomputed digest —
     was considered and declined: `--force`'s meaning is §8.3's discard floor,
     a statement about the destination, and the destructive path is the one
     where an accidentally truncated dump costs the most. The cost of the
     strict reading is one documented shell command
     (`tail -n +2 <dump> | shasum -a 256`) on the rare hand-repair path §7's
     R17 names, which is why delta 11 states the recipe in the spec rather
     than leaving it to be worked out.
   - **No `verify` rule is added.** R1's first conjunct already compares the
     regenerated dump to the tracked one byte for byte, header included, so a
     wrong digest is already R1-red; an R20 would be a second name for one
     finding, and §7's rule table would carry a rule that can only fire when
     R1 has already fired.
   - **The digest is a property of the v2 header grammar, not of "dumps".**
     Any other reading makes §8.6's own old-dump hydration source unloadable,
     which would break the golden corpus this same amendment activates.
3. **`T_1`'s re-sort is the item most likely to be got wrong at
   implementation, and it is stated in the delta rather than left to the
   applier.** `meta` is `WITHOUT ROWID` with `key TEXT PRIMARY KEY`, the
   serializer orders it by `key` (`internal/dump/serialize.go:44`), and
   `adopt.binary_channel` sorts before `events_archived_through`. §8.6's
   PK-order obligation exists because a violation aborts the rebuild on an
   INSERT-firing gate — but `meta` has no such gate, so a naive append does
   **not** abort: it produces a database whose next dump differs from the
   golden expected dump for a reason no test would explain. `TC-MIG-13` above
   exists for exactly this row.
4. **The `--fast --install` refusal is a verb-body refusal and the
   discriminator is the layer, not the token.** §6.1's exit-class rule
   (`docs/v0-spec.md:2319-2338`) puts only dispatcher-owned argv guards at
   exit 2; both flags are registered `BoolVar`s that parse cleanly, and only
   the verb body knows they are alternatives, so the refusal is exit 1
   carrying `usage` — the same shape `create --status` given an unknown status
   already has. Delta 4 states it in §6.1 rather than only in §6.2, because
   §6.1 is where the class is defined and a rule stated only at its instance is
   one the next instance does not inherit.
5. **Landing order IS fixed — the sibling lands first — while every Before
   block below is anchored on the tree at drafting** (`git rev-parse HEAD` →
   `22bedfb950189c318418e01f4bc00ed8a0a0fae7`, run this session; spec revision
   3.130 at `docs/v0-spec.md:13`, test-design revision 77 at
   `docs/v0-test-design.md:3`). `openspec/changes/the-hook-warns-when-it-is-not-active/proposal.md:5-6`
   claims spec revision **3.131**, its `:11-12` claims test-design **78**, and
   its own Before block at `docs/v0-spec.md:1522` is the same
   `(rev 3.130) → this revision.` line delta 19 quotes (re-read this session).
   The consequence is stated rather than left to be discovered: **this
   amendment is spec revision 3.132 and test-design revision 79**, its `:13`
   edit reads "revision 3.131" → "revision 3.132", and **delta 19's Before
   block is re-derived at application against 3.131's closing line**, not
   against the 3.130 text quoted there. The same re-derivation applies to every
   other Before block: the applier reads the then-current file rather than
   trusting the text above — in particular the §7 Stage-1 table's tail, where an
   amendment adding a rule ahead of this one would take R18 and push these two
   ids up. The sibling adds **no** §7 rule (`grep -n '§7'` over its proposal,
   run this session, returns two citations of R11 and no rule row), so R18 and
   R19 stand as drafted — a fact to re-check at application, not to assume.
6. **What this proposal deliberately does not carry, so the applier does not
   improvise it.** The SessionStart hook script's rewrite (#233) is named in
   story S5's DoD but travels its own amendment after
   `the-hook-warns-when-it-is-not-active` lands; `adopt.session_delivery`
   records a delivery choice and changes no delivery. The interactive delivery
   experiment (#257) is untouched. The plugin proposal's stages are untouched.
   No adoption verb is added — the choices are recorded through `config set`,
   which is exactly what the plugin proposal's stage 8 already specifies.
