# selftracked — the agent contract

This is the selftracked reference, carried by the plugin's working-loop
skill and identical for every adopter; it is no longer generated into a
repository. The repository tracks its work in a local SQLite database, dumped
deterministically to `.selftracked/dump.sql` (the one tracked, reviewed,
synced surface) and projected to `STATE.md`. You interact with it through a
fixed set of verbs — never by touching the database or the dump directly.

## Running the tool

The binary is `strk` — the single executable, and the only name every
command in this file uses. It is expected on `PATH`, installed once per
machine at the exact version the plugin pins (the adoption skill's binary
stage, `/selftracked:init-tracker`, installs it), and never carried by the
plugin itself.

selftracked v0 targets POSIX environments: its hooks are POSIX `sh`
and its gate suite is exercised by CI on Linux and macOS, while on
Windows the hooks run under Git-for-Windows' `sh` and CI covers only
the dump's byte-determinism there — a stated limitation (spec §9); the
plugin's own hooks and scripts are not supported on Windows at all.

When it is not on `PATH`, two invocations still work. Each is given
here **as a shape, never as a literal path**, because this file ships
identically to every adopter, so a path from one machine is wrong on every
other — and selftracked's own verbs never write hostnames, usernames, or
absolute paths into a file the repository tracks:

- **A repo-local build output** — a `strk` that a build inside this
  repository wrote, called by its path relative to the repository root.
  It exists only where the repository builds selftracked from source.
- **An absolute install path** — the binary wherever it was installed,
  called in full. Type it at the call site: it names one machine, so it
  belongs in neither this file, nor a commit message, nor a tracker row.

One line settles which of the two cases you are in, and it replaces
probing the environment (the plugin's session hook already ran it for you
at session start, through the plugin's fail-open shim):

```sh
strk prime
```

`prime` either **answers** — it is the session-start read — or **names
its refusal**: a binary that is not on `PATH` is the shell saying
`command not found`, a tracker that is not in the working directory is
`not-found` naming the root it did find instead, and a schema this
binary cannot serve is the version gate saying so. Read what came back
and act on it; do not go looking for the database.

Any script or hook that runs `strk` on an agent's behalf sets
`STRK_CALLER=hook` before its first call — `STRK_CALLER=hook; export
STRK_CALLER` at its head — so the invocation journal (spec §6.1) records
that traffic as `hook` and not as the agent's.

## The working loop

**Every session starts from `prime`** — the session-start hook has already
printed its state into the session, so re-run it only after a write, in a
subagent (which gets no hook output), or when you need its `--json`
fields. It is the session-start read: active
epics with their unmet criteria, sprint goals (every IN-PROGRESS story),
and the ready / triage / in-review / stale / parked queues. If it reports
dump divergence, stop and reconcile before any write — the subsection
below says how, and which recovery is right is a **decision, not a
command**. Work then goes through verbs; commits reference tasks by
`#NN` and/or the epic slug in the message.

**End every session that wrote the tracker with a bookkeeping commit**, so
the dump refreshed by your last write reaches git (a session that wrote
nothing owes none) — and stage the pair explicitly:

```sh
git add .selftracked/dump.sql .selftracked/STATE.md && git commit -m "Bookkeeping: ..."
```

(`STATE.md` at the root instead where the layout stage put it.)

The explicit `git add` matters: the pre-commit hook refreshes and stages
the pair itself, but when the index started empty, git refuses the commit
anyway — hook-staged content alone does not count.

### Reconciling dump divergence (§8.4)

Divergence means the tracked `.selftracked/dump.sql` and the local
database no longer agree. It has **two directions**, and they call for
opposite, irreversible moves: **taking the wrong branch is total loss in
exactly one of them**, because `load --force` on a good database destroys
every local write that never reached a commit. Decide first; write
nothing until you have.

**The test** needs no new surface — it is git, plus a read verb that is
safe while diverged:

```sh
git log -1 --stat -- .selftracked/dump.sql   # did another commit move it?
git status --short .selftracked/dump.sql     # or did this working tree?
strk prime                            # what does the database hold?
```

The rule you apply to those facts: **the good side is the one holding
work that exists nowhere else.**

**When `prime` reports `safe_load`, the test is already answered**: every
row of the database is in the commit that ref names, so `strk load
--force` loses nothing. Run it and carry on. Where `load` would refuse the
tracked dump as it stands, the digest and the refusals say so: repair the
file first, then run it.

**The tracked dump is the good side** — a `git pull` brought another
machine's newer state and the local database is stale. `load --force`
replaces the local database with the tracked dump (it prints what it
discards first); then re-apply any unsynced local writes through verbs
and re-run `prime`:

```sh
strk load --force
```

**The local database is the good side** — the working-tree dump was
clobbered by a checkout, a merge resolution or a hand edit, while the
database holds writes that never reached git. Keep the database and
re-derive the tracked dump from it; any rows a pull brought into the
dump are reverted:

```sh
strk dump
strk verify   # R1 red? run the `state` it names, verify again
```

`verify` may report `FAIL R1: STATE.md does not match the database (stale
projection); run strk state`. That is part of this procedure, not
a new failure — but it fires only when the clobber took `STATE.md` with
it, as a whole-tree checkout or a merge resolution does. When only
`.selftracked/dump.sql` was restored, `STATE.md` is still in step with
the database: `dump` alone clears the divergence and `verify` exits 0
with no R1. When R1 does fire, run the `state` the message names — that
message, not a scripted call, is the authority for the repair — then
`verify` again. Commit only once `verify` is green, so the commit
carries a current `STATE.md`. The commit is not optional: until it
lands, the divergence is unresolved on the git side.

```sh
git add .selftracked/dump.sql .selftracked/STATE.md && git commit -m "Bookkeeping: ..."
```

(`STATE.md` at the root instead where the layout stage put it.)

**Both sides hold unique work** — that is the two-writer accident §8.4
calls out below, and neither branch is safe: `load --force` discards this
machine's writes and `dump` overwrites the other machine's. Stop here and
reconcile the two histories deliberately.

Plain `load` only builds a missing database; with an existing one it
refuses.

## Where new work goes

Work that is not already in the backlog is classified **before the first
write**, never guessed at:

- Work that advances an **ACTIVE epic's goal** is a **story** under that
  epic. Opening one is a **scope change**: the owner authorizes it, and an
  implementing agent never authorizes its own. An owner's request in the
  conversation is that authorization; stop to ask only about work you
  start yourself.
- Work that does **not** advance an active epic's goal — a defect, a
  question, a follow-up, anything standalone — is a **task**
  (`create --title …`), homed to an epic with `--epic` only when it
  genuinely belongs to one.
- Work matching **no existing task, story or epic** becomes a `create`,
  said out loud before the first write, rather than worked off-book.
  `prime` names the epic-scoped case — an active epic with no story that
  can receive work — as a `no-workable-story` notice; the rest
  is your own judgement, unenforced, until the v0.1 interactive protocol.

"Advances the epic's goal" is a judgement, and a wrong call is cheap to
correct (`edit --epic` / `--detach`). The rule exists to stop the *silent*
guess, not to remove the judgement. Like the durable-doc rules below, it is
guidance in this reference: no verb refuses on it. That is a statement
about the tool, not permission — unenforced is not optional, and where the
rule says the choice is the owner's, an agent's own classification is what
raises the question, never what settles it.

## Sync (§8.4)

Git is the only sync channel: `.selftracked/dump.sql` and the generated docs
travel through commits, and nothing else does. If this repo also lives under
a file-sync service (Dropbox, iCloud, a synced Drive), **exclude
`.selftracked/db.sqlite*`, `.selftracked/dump.hash` and
`.selftracked/journal/` from it** — they are per-machine, and syncing them
races two machines' databases and manufactures conflict copies. True two-writer accidents surface as textual conflicts in
`dump.sql` or duplicate-key `load` failures — loud by construction, never a
silent automatic merge (no merge driver ships).

A squash or rebase merge rewrites the commits a branch's worklog cites,
and full `verify` (R5) then reports them as reachable from no ref. Where
the repository merges that way, record `story done` after the merge,
citing the commit on the main line. A citation orphaned anyway is
repaired with a correction row whose own commits supersede it: `worklog
add SLUG --story SID --state DONE --corrects N --commits <sha on main>`.

## The rule (§11.2)

**State changes only through verbs.** Never run `sqlite3` against
`.selftracked/db.sqlite`, never hand-edit `dump.sql`. Write invariants are
enforced by the schema and detected by `verify`; raw *reads* are not
technically prevented, but every read verb is cheaper than the SQL it would
replace, so there is no reason to reach past them. The adoption's settings
stage offers a deny-list entry for `sqlite3` against the instance in
`.claude/settings.json` — a convention backstop, not a hard boundary (a
determined caller can still read, which is why the honest mitigation is that
the read verbs are the easier path).

**PO (product-owner) decisions are never answered by an agent.** When a
choice belongs to the owner, raise it: move the question task to
`IN-REVIEW` with `--story SID` naming the story it blocks, and `story block
--reason` the affected story naming that task's `#NN` in the reason. `story block
--reason` is the tool for *any* blocker, not only owner questions. One
waiting question then shows in three status surfaces the verbs keep in step
— the IN-REVIEW task, the story at `BLOCKED`, and its `BLOCKED-ON-OWNER`
worklog episode. That is one waiting state in three vocabularies by design,
not drift.

The literal token `PO:` (English, fixed for greppability) prefixes an owner
decision wherever one is recorded. It is deliberately locale-fixed: a
non-English crew adapts the literal in its prompt config once, never per
use, so a single `grep PO:` always finds every owner ruling.

## Verbs

Every verb accepts `--json` for machine-readable output. `strk help` lists
the verbs with a marker on each one that writes; `strk help <verb> [<sub>]`
(or `--help`) prints its page — signature, flags, examples — and `strk help
refs` the argument glossary. A refusal's `hint`, when present, is the
command to run next. Wherever a signature says `<ref>`, the grammar is: `NN`
or `#NN` for a task, `epic:SLUG` for an epic, `epic:SLUG/SID` for a story.
Wherever one says `SLUG` — a positional or `--epic` — the bare slug and the
`epic:SLUG` form are the same argument: a leading `epic:` is stripped once,
so the token every epic verb PRINTS is a token every slug door takes. The
tolerance is one-directional: a `<ref>` door does not take a bare slug.
The catalog, with signatures:

- **Tasks:**
  - `create --title T [--status OPEN|IN-REVIEW|NEEDS-TRIAGE (default
    NEEDS-TRIAGE)] [--note N] [--epic SLUG] [--story SID] [--label]
    [--home CLASS[@SCOPE]:RELPATH] [--depends <id>]... [--relates
    <id>]...` — `--depends`/`--relates` write `rel add <new> depends|relates
    <id>` in the same write, repeatable; `--story` attributes the task to a
    story of its epic and needs that epic; write the attribution here,
    never as `S<n>` in the title or note. `--home` links the new task to
    an existing artifact with role `home` in the same write, refusing the
    whole `create` on any refusal `link` would raise. R13 asks for a home
    only on a task with **no** epic; an epic-scoped task's narrative lives
    in its epic's trail.
  - `edit <ref> [--title T] [--note N] [--append-note N] [--goal G]
    [--dod D] [--epic SLUG|--detach]
    [--story SID]` — `--detach` clears the story with the epic, and
    `--epic` alone on a task carrying a story is refused: move the pair
    with `--epic SLUG --story SID`;
    `--note` REPLACES the stored note; `--append-note` appends to it after
    a ` --- ` separator. The two are mutually exclusive.
  - `set-status <id> <STATUS> [--note N] [--dup-of <id>]` — targets are the
    task statuses below; every `set-status` call REWRITES the status
    note, so pass `--note` (a note `set-status` or `reopen` wrote
    survives verbatim in the events trail; one `create` or `edit` wrote
    keeps only a 40-rune prefix there, the full text in the dump's git
    history).
    When a task turns out to restate an OLDER open task, say so
    at the moment of discovery — `set-status <newer> DUPLICATE --dup-of
    <older>`, never a note reading `same as #N`. The canonical is
    always the older task; `reopen` clears the status and the link.
  - `reopen <id> --why TEXT` · `park <id> --why TEXT` · `unpark <id>`
    — a wait on another task is a `depends` edge, not a park.
  - `ready [--epic SLUG]` · `show <ref>` (exactly one reference) ·
    `list [--status S] [--epic SLUG] [--story SID] [--parked] [--labels]`
- **Relations & artifacts:**
  - `rel add <id> <depends|relates|supersedes> <id> [--note N]` ·
    `rel rm <id> <type> <id>` · `rel tree <id>` · `rel cycles` — the
    type says which fact is recorded. `depends` is ORDERING: the first
    id cannot start until the second closes, and `v_ready` honours it,
    so ordering between tasks is this edge and never `after #NNN` prose
    in a note. It reads as "blocked by": a parent task `depends` on each
    of its sub-tasks, so it stays off ready until they all close; there
    is no `blocks` type (the reverse of `depends`) and no `parent` type.
    `relates` is context with no ordering. `supersedes`
    means the newer task replaces the older one's intent; the older is
    then closed `WONT-DO` or `DONE` in the same pass.
  - `link <id|epic:SLUG|epic:SLUG/SID> <class[@scope]:relpath> --role R
    [--note N]` ·
    `link archive <artifact-ref> [--force]` ·
    `link unarchive <artifact-ref>` ·
    `unlink <id|epic:SLUG|epic:SLUG/SID> <class[@scope]:relpath>` — a
    story's inputs and outputs are links on the story (`epic:SLUG/SID`):
    inputs `grounding`/`origin-research`/`evidence`, outputs
    `output`/`report`/`adr`, never prose in its DoD
- **Epics & stories:**
  - `epic create SLUG --goal G` · `epic activate SLUG` ·
    `epic pause SLUG --why TEXT` · `epic dissolve SLUG --why TEXT` ·
    `epic show SLUG` · `epic list [--active]` · `epic close SLUG`
  - `story add SLUG --title T` · `story ready SLUG SID` ·
    `story start SLUG SID` · `story block SLUG SID --reason TEXT` ·
    `story unblock SLUG SID --resolution TEXT` ·
    `story done SLUG SID --commits RANGE --gate G [--review R]` ·
    `story dissolve SLUG SID --why TEXT` · `story show SLUG SID`; every
    story verb but `add` also takes the story as one token,
    `epic:SLUG/SID`, in place of the pair
  - `worklog add SLUG --story SID|V-N --state ST [--corrects N]
    [--commits] [--gate] [--review] [--note]`
  - `criteria add SLUG --text|--criterion T` ·
    `criteria met SLUG SEQ --evidence E [--commits RANGE]` ·
    `criteria check SLUG` ·
    `criteria edit SLUG SEQ --text|--criterion T` (corrects one stored
    criterion in place at the same `seq` and clears its `met`/`evidence`:
    an attestation attests a wording, so the correction is re-checked or
    re-attested afterwards. The row itself is undeletable.) ·
    `criteria approve SLUG SEQ --text|--criterion T` (a runnable `$ …`
    criterion runs on this machine only once this machine approved its
    exact text; `add` and `edit` approve what they store, and this door
    approves one that arrived by `load`, `import` or a teammate's commit —
    T typed again byte for byte, as `epic show` prints it. `check` refuses
    `unapproved` before anything runs, and close lists the unapproved as
    blockers. It writes no tracker row and works on a terminal epic; never
    put it on a permission allow list — the dialog is where a human sees
    the command.)
- **Paths & config:**
  - `paths ls` · `paths set CLASS[@SCOPE] ROOT [--ephemeral] [--note N]`
    (`set` on a CLASS[@SCOPE] that already has a row re-roots that row in
    place — the upsert; `move` is the one that can carry the files. `set`
    registers the row and does **not** create the directory: it warns on
    stderr when the root is missing, and `verify` reports it until the
    directory exists — create it and put a tracked file in it, or a clone
    arrives without it.) ·
    `paths move CLASS[@SCOPE] NEWROOT [--with-files]`
  - `config ls` · `config set <production_globs|idle_days|prime_cap|adopt.binary_channel|adopt.gitignore|adopt.instruction_host|adopt.sql_denial|adopt.session_delivery|adopt.hooks_mode|tracker_branch> VALUE`
    (while `tracker_branch` names a branch, every write verb refuses
    `wrong-branch` on any other branch or a detached `HEAD`; the key
    itself is settable anywhere, and `""` turns the guard off)
- **Maintenance & state:** `prime` (the session-start read) ·
  `verify [--quiet] [--fast] [--install]` · `log <ref> [--limit N]` ·
  `stale [--since REF] [--quiet]` · `dump [--stdout]` · `load [--force]` ·
  `migrate` (the one verb that migrates an older schema and re-dumps;
  every other verb refuses `needs-migration` naming it — commit the dump
  it rewrites on its own) ·
  `state` ·
  `gate skip-mark` · `import --file F [--format md-table|json] [--legacy]`
  · `telemetry status` · `telemetry on` · `telemetry off` ·
  `telemetry path` · `telemetry clear` ·
  `telemetry tail [--since REF] [--verb V] [--limit N]` (prints other
  invocations' typed values, refused ones included) · `init [--force]` ·
  `uninstall [--dry-run]` (the per-clone step of leaving: unsets this
  clone's `core.hooksPath` only when it names `.selftracked/hooks`, lists
  what a commit still has to remove; the dry run changes nothing).

Configuration lives in `meta` rows edited only through `config`; there is
no config file.

## Status vocabulary

- **Tasks:** `OPEN` (workable; `parked` marks deferred-but-open) ·
  `IN-REVIEW` (awaiting the product owner, including tasks that ARE
  questions) · `NEEDS-TRIAGE` (the default on create; `prime` surfaces
  the triage queue) · `DONE` (note = what closed it) · `WONT-DO` (note =
  the reopen trigger) · `DUPLICATE` (requires `--dup-of` naming the
  canonical, which must be an OLDER task — a duplicate never points
  forward; when to reach for it is on the `set-status` line above) · `LABEL` (reserved marker; no lifecycle). Transitions are
  matrix-checked: terminal→OPEN is `reopen`'s job, any transition clears
  `parked`, and any exit from `IN-REVIEW` requires `--note` carrying the
  owner's verdict.
- **Stories:** `PLANNED` → `READY` → `IN-PROGRESS` → `DONE`, plus
  `BLOCKED` (`story block`/`unblock`) and `DISSOLVED`. One `IN-PROGRESS`
  story per epic. `story unblock` adds no worklog row, so a `READY` story
  whose last worklog row is `BLOCKED-ON-OWNER` is not blocked: the status
  is the current state, the worklog is history.
- **Epics:** `BACKLOG` → `ACTIVE` → `CLOSED`, plus `PAUSED` and
  `DISSOLVED`.

## When a verb refuses because the epic is closed

An epic that is `CLOSED` or `DISSOLVED` is **terminal**, and a terminal
epic refuses every write that would re-open one of the conditions it was
closed on: `criteria add`, `criteria met`, `criteria edit`, `story add`,
every story
transition, `create --epic`, `edit --epic`, `reopen` of a task homed
there, and `edit` of the epic's goal or of a story's fields. Each of
them refuses with `{"code":"terminal"}`, exit 1. That refusal is the
design and not an obstacle to route around; you meet it most often right
after an `import`, when terminal epics arrive in bulk.

What stays open after a close is a **closed list** — deliberately
unnumbered, because it has grown twice already:

- **`V-n` rows** — `worklog add SLUG --story V-N …`, post-close
  validation on a `CLOSED` epic. This is where post-close work goes.
- **`--corrects` correction rows** — `worklog add … --corrects N`, the
  append-only correction of an earlier row, on any story.
- **Artifact links** — `link` on an `epic:` target: a retrospective
  attached to a closed epic breaks no condition.
- **`edit --detach`** — un-homing a task. It removes a violation rather
  than creating one, and it is the repair the `reopen` refusal names.
- **`story dissolve SLUG SID --why …` of a non-terminal story, on a
  `CLOSED` epic only.** `DISSOLVED` is the one story target that
  *satisfies* a close condition instead of breaking it, so like `edit
  --detach` it removes a violation. The restriction is the asymmetry
  worth remembering: a `DISSOLVED` epic never passed a close gate, so it
  holds no claim to restore and this carve-out does not reach it. By the
  same reasoning it does not reach an epic that arrived `CLOSED` through
  `import` either — the gate it never passed is this tracker's own.

And the route that is not a route: **there is no `epic reopen`, ever.**
A goal that revives becomes a new epic; the closed one keeps its record.

## The language of what you write

Tracker content — titles, notes, epic goals, story DoD, artifact-link
notes, worklog notes, resolutions, criteria text — is written in
**one language, chosen once per repository**, and **English is the
default this contract ships with**. The reasons are properties of this
artifact, not general advocacy:

- `dump.sql` is published and permanent: it carries every title, note
  and verdict into git, where append-only history makes them permanent
  and redaction tooling is deferred.
- The `PO:` token above is already locale-fixed for greppability, so a
  half-and-half tracker splits its own greppability — the marker stays
  findable while the ruling beside it stops being so.
- A reader of a published dump should not need a second language to
  follow one repository end to end.

Note what those reasons do and do not carry: the first and the third
argue for *one* language, whichever it is, and only the second — the
locale-fixed `PO:` token — argues for English in particular. So English
is the default because a literal this tool already ships in English is
the thing a second language would split, and for no reason beyond that.

This is a **default, not a prohibition**. A crew that chooses another
language records that choice in its own project memory and applies it
uniformly; what a mixed tracker costs is what the three reasons
describe, and it is paid whether the mixture was chosen or drifted into.
It is ungated by construction: no verb refuses a non-English title and
none is proposed, because a text-language check is not mechanically
sound — identifiers, quoted output and proper nouns all defeat it. As
with the durable-doc rules below, unenforced is not optional.

## Durable-doc authoring rules

`STATE.md` and the database are generated surfaces. When you write durable
prose (READMEs, ADRs, research docs, reports — under the class roots the
path dictionary names, `strk paths ls`), three rules keep it from
drifting. Honest status first: these are **authoring guidance in this
reference, not gated conventions**. Prose files are a stated v0
non-goal for machine checking; rule 2's validator is deferred; the
project's executable-gates principle governs database state, not doc
authoring. Guidance is what a disciplined crew follows anyway:

1. **Prose never duplicates DB-enumerable state** (counts, id or status
   lists) — cite the verb (`list`, `show`, `log`) or `STATE.md` instead.
   Every prose copy of an enumerable list drifts silently the day the
   enumeration changes.
2. **A DB-derived number that must live in a durable doc is anchored** `as
   of dump <sha12>` — the first 12 hex of the SHA-256 of the last
   **committed** dump:
   `git show HEAD:.selftracked/dump.sql | shasum -a 256`, then truncate to
   12 hex. Anchor the committed blob, not the working-tree file:
   mid-session the tree holds a dump state that may never reach a commit,
   and an anchor to it is unverifiable forever (the deferred validator
   checks against committed history). Freshness corollary: a number derived
   from THIS session's writes has no committed epoch yet — state trails git
   by one commit — so commit first, anchor after; anchoring it to HEAD's
   dump cites an epoch that cannot contain it. The gitignored divergence
   sidecar (`.selftracked/dump.hash`) is NOT a shortcut for this digest: it
   tracks the working-tree dump and during any session with pending writes
   is routinely one commit ahead of HEAD (and fresh clones have none; a
   crash window can leave a stale one). A bare date is too coarse an anchor
   the day the DB changes twice. Honesty note: the anchor pins the *epoch*,
   not the arithmetic — a wrong number beside a fresh hash still needs
   review to catch.
3. **Event dates and date-bearing filenames come from the system clock**
   (`date`), never from the session narrative — the verbs already enforce
   this for database rows, but agents also *name* dated files (research
   docs, reports), and a wrong date baked into a filename is permanent:
   filenames are identifiers, and renaming breaks every recorded reference.

## Conventions

- **CHANGELOG:** keep a human-facing `CHANGELOG.md` in the
  [Keep a Changelog](https://keepachangelog.com/) format if the project
  ships releases — distinct from the tracker's own history.
- **Repo maintenance:** run `git repack` periodically. A rewritten,
  multi-MB `dump.sql` leaves one full blob per commit between repacks, so a
  busy tracker's `.git` grows until repacked.

## Privacy & publication

`dump.sql` and `STATE.md` publish task titles, notes, PO decisions, and
worklog text — including `events.detail` payloads (verdicts, resolutions,
and `edit` old/new-value prefixes that accumulate append-only across every
historical edit) and user-authored fields (criteria commands,
`epic_criteria.commits`'s `legacy:` text, artifact-link notes, DoD)
that may contain local paths if written carelessly —
whenever the repo is public. Append-only history plus git make this
permanent; redaction tooling is deferred. Review `git diff --staged` before
pushing a sensitive repo. selftracked's own verbs never write hostnames,
usernames, or absolute paths.
