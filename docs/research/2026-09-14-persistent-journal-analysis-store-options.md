# Options: a permanent, un-versioned analysis store for the invocation journal

Date: 2026-09-14.
Scope: read-only options research. No code, no tracker record, no
amendment filed, no git mutation. Answers a proposal to keep ALL
invocation-journal data permanently in a local SQLite database, never
versioned by git, accumulated by a manual import run over time, for
large-scale later analysis. Decides nothing; lays out facts and their
consequences for four questions (retention, location, import mechanism,
schema shape).

---

## 1. Retention today, and what it implies for an import cadence

The journal writer (`internal/telemetry/storage.go`) enforces three bounds,
none of them the analysis store's concern but all of them the reason an
import must exist at all:

- **Per-day hard cap:** `fileCapBytes = 8 << 20` — 8 MiB
  (`internal/telemetry/storage.go:46`). Past it, `oversize` makes the
  writer **drop** the record for the rest of that day rather than append
  (`storage.go:132-135`, called from `write` at `storage.go:82-84`). This
  is a silent, unrecoverable loss with no representation in the journal
  itself — a day that hit the cap looks identical to a quiet day except for
  its lower count.
- **Age-based prune:** `retentionDays = 180` (`storage.go:50`). `prune`
  removes any day file (plain or gzipped) whose date is older than `now -
  180 days`, at most once per UTC day via a stamp file
  (`storage.go:190-211`).
- **`telemetry clear`:** deletes every file `DataFiles()` lists
  (`internal/verb/telemetry.go:165-183`, calling `telemetry.DataFiles()` at
  `:169` and `telemetry.Remove` at `:178`). This is an **operator-invoked**
  full wipe, not a scheduled one — nothing in the codebase calls it
  automatically.

**Measured load, for scale:** the first analysis over this repository's
own week of use counted 1,044 records across 5 active days, i.e. roughly
100-400 records/day and (from the loader schema study's per-record size
estimates, `docs/research/2026-09-03-journal-schema-and-loader.md:390-407`)
well under 1 MiB/day — nowhere near the 8 MiB per-day cap
(`docs/research/2026-09-14-journal-first-analysis.md:16-24`). At this
repository's actual usage rate the 8 MiB cap is not the binding constraint;
the 180-day age prune is.

**So: an import must run at least once inside every 180-day window to
avoid losing pruned days**, and more frequently only if usage volume ever
approaches the 8 MiB/day cap (unlikely at this project's observed rate,
but the proposal states "large-scale analysis" as the goal, so a
monthly or weekly cadence is the safer working assumption regardless of
the hard floor). Nothing in the codebase enforces or schedules an import;
"manual" is consistent with what exists today — there is no hook, no
cron, no verb that fires on its own.

**One further fact for Q2/Q3 below:** `DataFiles()` — the function both
`telemetry clear` and the prune's file listing rely on — matches only
files whose name parses as `anyDay` (a `YYYY-MM-DD.jsonl` or
`YYYY-MM-DD.jsonl.gz` name, `storage.go:225-231`) or the literal prune
stamp name (`storage.go:279`, compared at `:280`). A file with any other
name in `.selftracked/journal/` — for example an analysis database — is
**not** enumerated by `DataFiles()` and is therefore **not** touched by
`telemetry clear` or by `prune`, both of which only ever call functions
gated on that same list (`prune` at `storage.go:201-210` walks
`os.ReadDir` directly with the same `anyDay` filter, not `DataFiles`, but
the filter is identical in effect). The spec's own inventory of the
directory's contents already anticipates this: the anchored `.gitignore`
pattern for `/.selftracked/journal/` is said to cover "the daily files,
their gzipped predecessors, the prune stamp **and any analysis database
placed there**" (`docs/v0-spec.md:3661-3665`) — confirming an analysis
database is an anticipated occupant of that directory, gitignored by the
same directory-level pattern, but not itself part of the prune/clear
inventory.

---

## 2. Where the database should live

Three candidates, each checked against: git exposure, file-sync
exposure, `telemetry clear`/prune exposure, and multi-repository analysis
ability.

### (a) `.selftracked/journal/analysis.sqlite` (inside the repo, gitignored)

- **Git exposure:** none. The anchored directory pattern
  `/.selftracked/journal/` in the generated `.gitignore`
  (`internal/scaffold/testdata/golden/.gitignore:9-14`, mirrored in the
  live repo's own `.gitignore:33`) covers any file placed in that
  directory regardless of name, and the spec text above confirms the
  authors intended exactly this file to land there. The loader study's
  own default path for the analysis database is exactly this location:
  "upserts into an analysis database (default
  `.selftracked/journal/analysis.sqlite`, also untracked)"
  (`docs/research/2026-09-03-journal-schema-and-loader.md:454-455`).
- **`telemetry clear`/prune exposure:** as established in §1, **not**
  touched — `DataFiles()`'s `anyDay`/stamp-name filter excludes a file
  named `analysis.sqlite`. This is a real property of the current code,
  not an assumption: an owner clearing the raw journal after an incident
  or for space would keep the accumulated analysis history intact unless
  they separately delete the file.
- **File-sync exposure:** this is the risk the proposal singles
  out, and it is real and documented, not merely folklore. SQLite's own
  "How To Corrupt An SQLite Database File" page and its networked-filesystem
  page discuss the general hazard class (exclusive-lock semantics assumed
  by SQLite that a syncing layer does not understand); practitioner
  reports are more direct: Zotero's own forum documents that "Dropbox can
  corrupt the database file even without conflicts... it's not safe to
  copy database files which are currently open in some process" and that
  "Dropbox isn't a good place for a database because the only conflict
  resolution mechanism is at the file level" — the same file-level,
  lock-blind mechanism any file-sync client uses. A live SQLite
  file (WAL or rollback-journal mode both write auxiliary files beside the
  main one, each an extra file the syncer can pick up mid-write) under a
  folder a sync client watches is a documented corruption/conflict-copy
  risk class, independent of which specific sync vendor is involved
  (sources below). Because `.selftracked/journal/` sits inside the
  repository directory, the file inherits whatever sync layer watches the
  checkout, automatically and silently — there is no code-level opt-out
  short of moving the file. The tracker's own database sits in the same
  tree and carries the same exposure, so the risk is a property of where
  a checkout lives rather than of this one file.
- **Multi-repo analysis:** none — one file per tracker, one tracker per
  repository (§9 of the spec lays out `<repo>/.selftracked/` as strictly
  per-repository).

### (b) `work/local/` inside the repo

- **Git exposure:** none — `/work/local/` is a repo-tracked ignore
  pattern (`.gitignore:5`), and the routing convention is stated
  explicitly in this project's `.claude/CLAUDE.md:74`, which sends
  "anything private" to `work/local/`.
- **File-sync exposure:** identical to (a) — still inside the
  same file-synced repository tree, so the same live-write corruption
  class applies. Moving the file from `.selftracked/journal/` to
  `work/local/` changes nothing about sync exposure; it only changes
  which gitignore line covers it and slightly changes the "is this
  journal-adjacent or general-purpose-private" framing.
- **`telemetry clear`/prune exposure:** none by construction — `prune` and
  `DataFiles()` only ever read `Dir()` (`.selftracked/journal/`,
  `storage.go:56`), never `work/local/`. This is a strictly stronger
  isolation guarantee than (a): the file is physically outside the
  directory those functions enumerate, not merely outside their name
  filter.
- **Multi-repo analysis:** none — still one `work/local/` per repository
  checkout.

### (c) A machine-wide location outside every repository

- **Git exposure:** none, trivially — it is not inside any repository's
  working tree, so no `.gitignore` pattern is even needed.
- **File-sync exposure:** depends entirely on where "outside the
  repo" resolves to. If it is a directory the repositories' own file-sync
  client does **not** cover (e.g., a location under the machine's
  non-synced home hierarchy), the corruption class in (a)/(b) does not
  apply at all — this is the only one of the three candidates that can
  fully avoid it, and only if deliberately placed outside any synced
  tree.
- **`telemetry clear`/prune exposure:** none — those functions operate
  exclusively inside one repository's `.selftracked/journal/`
  (`storage.go:56`, `Dir()` is always `instanceDirName/journalDirName`
  relative to the process's working directory); a machine-wide path is
  categorically outside their reach.
- **Multi-repo analysis:** the only candidate that supports it. The
  per-invocation `inv` group's `repo` field is a **per-tracker** 12-hex
  digest ("instance digest" — `docs/research/2026-09-03-journal-schema-and-loader.md:174-180`,
  as-built name `inv.inst` per
  `docs/research/2026-09-14-journal-first-analysis.md:97`), created lazily
  on a tracker's first `prime` and empty before that
  (`docs/research/2026-09-03-journal-schema-and-loader.md:181-188`). A
  single database keyed on `(inv.inst, inv.id)` can hold rows from many
  repositories' journals without collision, exactly as the proposal's Q2
  phrasing anticipates ("keyed by inv.inst"). Note the loader study also
  flags a companion field, `root_base`/`inv.repo` in the as-built naming
  (the repo's basename) — described there as "the one field that carries
  a project name" (`docs/research/2026-09-03-journal-schema-and-loader.md:176`)
  — so a machine-wide store consolidating several repositories' journals
  concentrates several project names' worth of invocation data (flag
  values, refusal messages, etc. — already present per-repository today)
  into one file. That is not new exposure relative to what each
  repository's own journal already records, but it is a concentration
  a single-repo store does not create.

### Summary of §2's factual findings

- (a) and (b) share the file-sync corruption exposure identically — moving
  from `.selftracked/journal/` to `work/local/` buys nothing on that axis.
- (a) is not swept by `telemetry clear`/prune only because of the current
  filename-matching implementation detail in `DataFiles()`/`anyDay`, not
  because of any documented contract — a future change to that filter
  (e.g. "clear everything in the directory") would silently start
  deleting it. (b) does not depend on that implementation detail at all:
  it is physically outside the swept directory.
- (c) is the only candidate that can be placed outside the file-sync
  scope and the only one that supports cross-repository analysis, which
  is explicitly named in the proposal's own phrasing ("keyed by
  inv.inst").

---

## 3. How the import should be implemented

### (i) A local script outside the product

This is not hypothetical — it is exactly what the first analysis already
did, run against this journal on 2026-09-14. The load method section
of `docs/research/2026-09-14-journal-first-analysis.md:59-85` documents:
Python stdlib `sqlite3` with JSON1, one row per record keyed on `inv.id`
with `INSERT OR IGNORE`, the raw JSON line kept beside extracted columns,
two child tables (`flag`, `argv_key`) for the multi-valued fields, and a
`registry_sub`/`registry_flag` pair parsed from the binary's own
`--help` output captured after the snapshot. Its own justification for
not using the built-in-loader path or committing anything: "nothing lands
under `internal/`, and no loader is committed"
(`2026-09-14-journal-first-analysis.md:82`) — i.e., this reading of the
§17 deferral (below) is already the one the project has acted on once.

- **Cost:** low — no amendment, no critic round, no spec change. A script
  is either untracked entirely (lives under `work/local/` or a
  machine-wide location, per §2) or, if the owner wants it durable and
  reviewable, a tracked-but-inert script committed as ordinary tooling
  (not a verb, not part of the binary's dispatch table, so it carries none
  of the spec's verb-surface obligations). Either placement is a choice
  the proposal has not yet made; both are consistent with "no spec
  deviation" as long as the script never becomes something `strk`
  dispatches to.
- **What it locks in:** very little. Because it keeps the raw JSON line
  beside the extracted columns (as the first analysis did,
  `2026-09-14-journal-first-analysis.md:62`), a record-shape change does
  not lose data — only the extracted-column mapping for that record needs
  a rerun, and the raw line is present to re-derive it from. The `INSERT
  OR IGNORE` idempotency on `inv.id` (matching the loader study's own
  recommended PK, `docs/research/2026-09-03-journal-schema-and-loader.md:456-460`)
  means re-running the import over already-imported files is a no-op, so
  cadence mistakes (running it twice, running it over overlapping day
  files) are self-correcting.
- **What breaks when the record shape changes:** almost nothing, precisely
  because of the raw-JSON-kept-alongside pattern. Tasks #321 and #322 (see
  §4 below) would add fields (a caller marker, a help marker) that an
  already-loaded raw line simply lacks; the extracted columns for old rows
  stay `NULL`/absent for the new fields, and a re-parse of the stored raw
  JSON (not a re-read of the original `.jsonl` files, which may by then be
  pruned) can backfill them without re-importing anything from the
  journal itself.

### (ii) The built-in `strk telemetry load` verb from the loader study

The spec explicitly defers this: "a built-in journal loader, until the
record shape has stopped moving (`sqlite-utils` serves meanwhile)"
(`docs/v0-spec.md:5087-5089`). The loader study's own recommendation
matches the spec's deferral and goes further, naming a concrete decision
(J-4): "do not build the loader first" (`docs/research/2026-09-03-journal-schema-and-loader.md:533`)
and, restated as decision J-4, "(β) ship the
journal alone, use `sqlite-utils` for the first weeks, build the loader
once the record shape has stopped moving... Revisit after roughly one month
of real journal" (`docs/research/2026-09-03-journal-schema-and-loader.md:871-880`).
As of this document it has been roughly one week since the journal's
first record (the first analysis's data window starts 2026-09-07,
`2026-09-14-journal-first-analysis.md:15`) and the record shape is
already confirmed unstable: §3 of that analysis is a table of every field
name the loader study designed against that the as-built writer either
renamed or never shipped at all
(`2026-09-14-journal-first-analysis.md:90-109`), and §6 of the same
document proposes two more shape changes (#321, #322) not yet applied.

- **Cost:** an openspec change proposal superseding the §17/§5087-5089
  deferral (this repository's non-negotiable 1, `.claude/CLAUDE.md`),
  code under `internal/`, and — per this repository's rule that a review
  tier follows the riskiest object class touched
  (`docs/decisions/0003-the-review-tier-follows-the-riskiest-object.md`,
  cited by name in `.claude/CLAUDE.md`'s non-negotiable 5) — a critic
  round.
- **What it locks in:** a committed schema and a committed verb surface —
  exactly the two things both the spec and the loader study say are
  premature while the record shape is still moving. The proposal's own
  premise (accumulate now, analyze later, while shape is still settling
  per #321/#322) is the same situation the loader study's J-4 recommendation
  was written for, and its "revisit after roughly one month" marker has
  not yet been reached.
- **What breaks when the shape changes:** a committed loader with a fixed
  column mapping would need its own migration/ALTER logic for every field
  rename or addition, each one a code change under `internal/`, hence its
  own review tier — a materially higher recurring cost than re-parsing a
  kept raw JSON line under (i).

### (iii) Automatic import (e.g. a hook) vs manual

- The proposal states "manual import run" explicitly, so this is
  reported rather than argued for. One fact worth surfacing: nothing in
  the codebase currently fires anything from the journal on its own
  schedule — `write()`'s own housekeeping (`closeFinishedDays`, `prune`)
  runs opportunistically on the next invocation that touches the journal,
  never on a timer or hook (`internal/telemetry/storage.go:74-84`). An
  automatic import via the generated pre-commit/post-commit hooks would be
  the first thing in this journal subsystem that runs on a schedule
  external to an invocation, and — per this repository's own conventions
  — any change to what the generated hooks do is spec-governed text
  (the spec quotes the hook lines verbatim, per the loader study's J-5
  finding, `docs/research/2026-09-03-journal-schema-and-loader.md:883-891`),
  so automating it is not free even under approach (i): it would still
  need the same amendment weight as (ii), just for the trigger rather than
  the loader's code. A manual run avoids that entirely.

---

## 4. Schema shape: raw JSON plus thin extraction, vs the loader study's normalized schema

Both exist as concrete artifacts already:

- **Loader study's normalized schema** (design-time, never built):
  `docs/research/2026-09-03-journal-schema-and-loader.md:481-517` (the DDL
  sketch referenced from §4) — a schema built around field names
  (`ts_start`, `dur_ms`, `root_base`, `pos[]`, a top-level `kind` and
  `schema` version) that §3 of the first-analysis document shows the
  as-built writer does not use for roughly half of them
  (`2026-09-14-journal-first-analysis.md:90-109`).
- **Raw-plus-thin-extraction schema** (already run once, against real
  data): Appendix A of the first analysis
  (`2026-09-14-journal-first-analysis.md:397-410`) — an `inv` table with a
  `raw TEXT NOT NULL` column holding the untouched JSON line alongside
  extracted scalar columns, plus normalized child tables only for the
  fields that are genuinely multi-valued (`flag`, `argv_key`) and a
  `registry_sub`/`registry_flag` pair captured from the binary's live
  `--help` output rather than assumed from a design document.

**What the record-shape instability implies, concretely:**

- The as-built record has **no schema-version field** at all
  (`2026-09-14-journal-first-analysis.md:107`: "top-level `schema`
  (`:471`) | absent | no schema-version gate possible"). The loader
  study's normalized-schema design assumed one would exist and used it for
  its idempotent-skip/forward-compatibility logic
  (`docs/research/2026-09-03-journal-schema-and-loader.md:471-479`). A
  normalized loader built today would have to guess record versions by
  field presence/absence rather than reading an explicit version — the
  raw-JSON approach sidesteps this because it does not need to classify a
  record's shape at load time at all, only at query time.
- Two shape changes are proposed but not applied (#321: caller marker so
  the SessionStart hook's own `prime` stops reading as agent traffic; #322:
  a verb-level `--help` marker) — both confirmed open in the tracker
  (`strk list`, checked this pass: "#321 ... [OPEN]", "#322 ... [OPEN]").
  Either lands as a normal record-shape change under §6.1, not a schema
  migration in the tracker's own sense — nothing about them requires
  touching already-journalled data. A raw-JSON-plus-extraction store
  absorbs this for free (old rows just lack the new derived column until
  re-parsed from their kept raw line); a fully normalized schema with
  fixed columns needs an `ALTER TABLE` and a backfill pass keyed to when
  the writer started emitting the new field — knowledge the raw-JSON
  approach does not need to track at all.
- The zero-code alternative already evaluated by the loader study,
  `sqlite-utils insert --nl --flatten --pk inv_id --alter`, sits between
  the two: its `--alter` flag absorbs new columns automatically like the
  raw-JSON approach, but — per the same study's own comparison table —
  "cannot flatten arrays... so every flag query becomes `json_each`. No
  registry table" (`docs/research/2026-09-03-journal-schema-and-loader.md:521`).
  This is a candidate for question 3 as much as question 4 (it is a
  zero-code import tool, not a schema design), but it is worth naming here
  because it is the one option already explicitly weighed against both
  raw-JSON and full normalization in project evidence, and the first
  analysis chose neither it nor a fully normalized schema, landing
  instead on the same raw-plus-thin-extraction shape this section
  recommends by precedent.

---

## Options side by side

| Axis | (a) `.selftracked/journal/` | (b) `work/local/` | (c) machine-wide, outside any repo |
|---|---|---|---|
| Git exposure | none (anchored `.gitignore`, `docs/v0-spec.md:3661-3665`) | none (`.gitignore:5`) | none (outside any working tree) |
| File-sync corruption exposure | yes — inside the synced repo tree; live-write DB in a synced folder is a documented risk class (see §2 sources) | yes — same tree, same exposure | avoidable — only if placed outside any synced directory |
| `telemetry clear`/prune exposure | not swept today, but only because `DataFiles()`'s name filter happens to exclude it (`internal/telemetry/storage.go:268-284`) — an implementation detail, not a contract | not swept — physically outside the directory those functions enumerate (`storage.go:56`) | not swept — outside the repository entirely |
| Multi-repository analysis | no — one file per tracker | no — one file per repo checkout | yes — `inv.inst` already provides a collision-free key (`docs/research/2026-09-03-journal-schema-and-loader.md:174-180`) |

| Axis | (i) local script, raw+thin extraction | (ii) built-in `strk telemetry load` | (iii) automatic (hook-driven) import |
|---|---|---|---|
| Spec/process cost | none — no amendment, no critic round | openspec amendment superseding `docs/v0-spec.md:5087-5089`, code, critic round | same weight as (ii) for the trigger, on top of whichever loader it drives |
| What it locks in | almost nothing — raw JSON preserved, idempotent by `inv.id` | a committed schema and verb surface the spec/loader study both say is premature | a scheduled side-effect inside spec-governed hook text |
| Robustness to #321/#322-style shape change | absorbs for free (re-parse the kept raw line) | needs `ALTER TABLE` + backfill logic, each a code change | inherits whichever loader it drives |
| Precedent in this project | yes — this is what the first analysis already built and ran (`docs/research/2026-09-14-journal-first-analysis.md:59-85`) | no — explicitly deferred twice (spec §17, loader study J-4) | no |

---

## What survives as an owner decision

Most of the sub-questions dissolve under the evidence above: retention
cadence is answered by the 180-day/8 MiB figures (§1); `telemetry
clear`/prune exposure is answered by reading `DataFiles()` (§1, §2);
approach (ii) is foreclosed by the spec's own explicit deferral plus the
loader study's own J-4 recommendation, neither superseded by anything
found in this pass, so it is not a live option absent a decision to
override that deferral; automatic import (iii) is foreclosed by the same
hook-text-is-spec-governed rule that already forced an amendment for a
smaller hook change (loader study finding J-5). Schema shape likewise
resolves by precedent: (i)'s raw-plus-thin-extraction approach is not a
proposal but a description of what has already been run once against real
data.

Two genuine trade-offs remain, both value/risk calls this document does
not make:

1. **Location: inside the repository tree (a/b) vs a machine-wide path
   outside it (c).** The trade is concrete: (a)/(b) are simpler (already
   in a place the owner and any automation are already looking, e.g. by
   habit or by an existing `strk paths` entry) but carry the file-sync
   live-write risk described in §2 with no code-level mitigation — the
   only mitigation is not putting a live-written file there at all.
   (c) removes that risk (if genuinely placed outside a synced
   directory) and is the only option that supports the cross-repository
   analysis the proposal's own phrasing anticipates ("keyed by
   inv.inst"), but it requires deciding and remembering a new,
   non-repository-relative path, and it is the one location this document
   was told not to name a specific machine path for — so the decision
   includes choosing that path, not merely the category.
2. **Where the import script itself lives, if the owner wants it kept
   at all: untracked (e.g. under `work/local/`, invisible to any other
   session or collaborator) vs tracked as ordinary tooling (reviewable,
   reproducible, but a committed artifact that must then be kept in step
   with record-shape changes like #321/#322, even though — per §3 — the
   raw-JSON approach means that keeping-in-step is optional rather than
   required for correctness).** This is a durability/reviewability
   trade-off with no forcing fact found in this pass either way.

Sources for the file-sync/Dropbox-sync SQLite risk claim in §2 (WebSearch,
this pass): https://sqlite.org/howtocorrupt.html ,
https://sqlite.org/useovernet.html ,
https://forums.zotero.org/discussion/66980/dropbox-a-prompt-for-a-solution .

## Owner ruling

2026-09-14: no permanent analysis store is built now, and no import
script is kept. The journal's 180-day retention is judged enough to run
a manual import and an analysis whenever one is needed. Both surviving
decisions above are therefore withdrawn rather than answered, and the
built-in loader stays deferred as `docs/v0-spec.md:5087-5089` states.
