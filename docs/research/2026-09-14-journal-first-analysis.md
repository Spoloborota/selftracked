# Invocation journal: first analysis (telemetry story S3)

Date: 2026-09-14. Filed on epic **telemetry**, story **S3** ("first
analysis loop"), toward epic criterion 3: a dated document recording the
first analysis over at least one week of real use, with the queries used
and at least one prompt, help or verb change it motivated. Method:
read-only. The journal day files were copied to a scratch directory and
loaded from the copy into a throwaway SQLite database. The views below ran
against that database. No `sqlite3` CLI, nothing opened
`.selftracked/db.sqlite`, no tracker write verb. All counts are **as of
journal snapshot 2026-09-14T20:42:17Z**.

## 1. Scope and data window

- **Records:** 1,044, in five day files (four gzipped, one live).
- **Window:** first `inv.start` 2026-09-07T02:29:55Z, last
  2026-09-14T20:35:57Z. That is seven days and eighteen hours, which meets
  the criterion's "at least one week".
- **Days with records:** five (09-07, 09-08, 09-09, 09-13, 09-14). No
  record exists for 09-10 to 09-12.

| day | caller `claude` | caller `hook` | total |
|---|---|---|---|
| 2026-09-07 | 61 | 50 | 111 |
| 2026-09-08 | 310 | 115 | 425 |
| 2026-09-09 | 192 | 42 | 234 |
| 2026-09-13 | 80 | 26 | 106 |
| 2026-09-14 | 137 | 31 | 168 |

**The honest caveat.** The only real use so far is this repository's own
self-hosting:

- one instance (`inv.inst`) and one build (`inv.build`);
- eight sessions by `(inv.inst, sess.key)`;
- `sess.source` is `env` on all 1,044 records.

Every catalogue threshold that assumes 20 sessions or 200 calls of a verb
cannot be reached in this window. Values below are readings of a small
sample, not threshold crossings.

**Two session units** are reported:

- **session:** `(inv.inst, sess.key)`, ordered by `inv.start` then
  `inv.pid`. `inv.start` has one-second resolution, so ties are ordered by
  pid.
- **part:** a session cut at any gap over 20 minutes between consecutive
  records. This is the loader study's gap backstop.

One session spans five days and seven parts, because a resumed harness
session keeps its key. The eight sessions yield 14 parts.

**Agent behaviour** is read from `caller.kind = 'claude'` minus the
unmarked records described in §4 finding 1. Hook-caller records are
excluded wherever a signature concerns agent behaviour, and each table
says so.

## 2. Load method

**The route.** Python's standard-library `sqlite3` module with JSON1:

- one row per record, keyed on `inv.id` with `INSERT OR IGNORE`;
- the raw JSON line is kept beside the extracted columns;
- two child tables: `flag` (flag names per record) and `argv_key` (the
  flag-shaped tokens of a usage refusal's argv, cut at `=`; argv values
  are never stored);
- a `registry_sub` / `registry_flag` pair parsed from the binary's own
  usage output. That output is `strk <verb> --help` for each of the 29
  verbs the dispatcher's unknown-verb refusal lists, run after the
  snapshot so the calls are not in it.

**For S-25 only,** a `dump_commit` table holds the committer timestamps of
commits touching `.selftracked/dump.sql`, taken from a read-only
`git log`.

**Why not `sqlite-utils`.** The spec defers a built-in loader "until the
record shape has stopped moving (`sqlite-utils` serves meanwhile)"
(`docs/v0-spec.md:5087-5089`). The loader study says "do not build the
loader first … for the first weeks use `sqlite-utils insert --nl
--flatten`"
(`docs/research/2026-09-03-journal-schema-and-loader.md:533-538`). Both
texts are about not committing loader code before the shape settles. A
throwaway standard-library script respects that deferral just as well:
nothing lands under `internal/`, and no loader is committed.

It also covers what `--flatten` cannot. Per the same study's comparison
row (`:521`), `--flatten` does not explode arrays (flags, positionals,
touched ids) into joinable rows, and it builds no registry table for the
dead-verb views. The tool was also not installed.

## 3. The as-built record shape vs the design study's names

The 2026-09-03 study named fields that the writer shipped under other
names, or not at all. A loader written from the study alone matches no
real record.

| design study | as built | note |
|---|---|---|
| `ts_start` (`…-journal-schema-and-loader.md:174`) | `inv.start` | second resolution |
| `dur_ms` | `inv.duration_ms` | |
| `root_base` (`:178`) | `inv.repo` | the basename; the digest is `inv.inst` |
| `cwd_rel`, `dirty` | absent | |
| `pos[]` | `cmd.positionals[]` | |
| `flags` names-only (intended-use study §2.0) | `cmd.flags` object, names **with values** | values allow value-aware bursts (S-08c) |
| `flags_clipped`, `pos_clipped` (`:234`) | absent | |
| `msg` | `result.message` | |
| `touched[{t,id}]` | `result.touched[]`, bare id strings | no entity type |
| top-level `kind` (`:87-88`) | absent | one record shape only |
| top-level `schema` (`:471`) | absent | no schema-version gate possible |
| an `is_help` marker (intended-use study S-15) | absent for verb-level help | §4 finding 2 |

## 4. Findings, ranked by what they suggest

### Finding 1: caller attribution is wrong for two automations

**The unmarked pair.** 234 records carry `caller.kind = 'claude'` but no
agent typed them: 117 `dump` + `state` pairs.

- Each pair has its own parent process (117 distinct `inv.ppid`).
- The two calls of a pair start within one second, `dump` first.
- No pair has a journalled parent.

The pair comes from an automation outside the product that runs both
verbs without exporting `STRK_CALLER=hook`. The writer labels a record
`claude` whenever `CLAUDECODE` is set and `STRK_CALLER` is not
(`internal/telemetry/detect.go:76-84`). The product's own generated git
hooks do export the marker
(`internal/scaffold/templates/hooks/pre-commit:2`,
`internal/scaffold/templates/hooks/post-commit:2`), so their records
carry `caller.kind = 'hook'`. What the pair shows is a gap in the
contract, not in a template: nothing tells a script that runs `strk` on
an agent's behalf to set the marker.

**Its effect on the counts:**

- It is **234 of 355** (65.9%) of all `claude`-labelled write records that
  ran.
- Taken as agent traffic, it drags every session's read/write ratio down.
  Session 2 reads 1.31 reads per write instead of 4.53, and session 3
  reads 0.11 instead of 1.0 (S-30).
- It also manufactures the S-02 hit where the first call of a part is a
  write.

**The SessionStart prime.** The generated `SessionStart` settings hook
runs `strk prime` without the marker
(`internal/scaffold/templates/claude_settings.json:13`; this repository's
copy is `.claude/settings.json:15`). So the session-start `prime` is also
recorded as `claude`.

- Of 28 `claude`-labelled `prime` records, 25 carry no flag and 3 carry
  `--json`.
- The hook's prime and an agent's prime are not separable in the data.

The spec requires the marker only of "both generated hooks", the git hooks
(`docs/v0-spec.md:1703-1705`, `:3928-3933`). That text itself says that
without the marker "every measurement of how a session begins is wrong".
S-01, the catalogue's first signature, is confounded by exactly this.

### Finding 2: verb-level `--help` is not recorded as help

The dispatcher records the `<help>` sentinel only for top-level help
(`internal/cli/dispatch.go:138-140`). A `strk <verb> --help` returns
through the `done` path before flags are recorded
(`internal/cli/dispatch.go:149-163`). The record then looks like a
successful bare call: verb set, exit 0, no flags, no `state`. This was
confirmed on 29 calibration calls made after the snapshot.

**What inference recovers.** Help can be inferred only for verbs whose real
runs always publish `state`. That gives **59** verb-level help calls, plus
**7** top-level ones. It cannot be inferred for `dump`, `verify`, `load`,
`prime`, `state`, `stale`, `ready` or the `telemetry` subverbs, whose real
runs look identical.

**What the recovered calls show.**

- Help, when read, works (S-15): 66 help calls, 21 followed by the same
  verb within 60 s. Of those 21, 17 succeeded, 4 were refused at exit 1,
  and **0** hit a usage error.
- Usage errors come from not reading it. Of 11 dispatcher usage refusals
  on a resolved verb, only **1** was preceded by a help call on that verb
  within 10 minutes (S-16b).
- Help is mostly read in sweeps, not on need. There are 26 minute-buckets
  holding help calls; 7 hold three or more, and one holds 10 (S-15c).

### Finding 3: shape refusals cluster on references, subverbs and verb names

- **Dispatcher usage refusals (exit 2), 21 in total.**
  - 9 are an unknown verb and 1 a missing verb. In 6 of the 9 unknown-verb
    refusals the token was an attempt to reach help or version
    information; two carried a `--help` or `--version` flag token.
  - 2 are `show` with an extra positional (a second reference); the
    binary's text is "`show: unexpected argument …; usage: show <ref>
    [--json]`".
  - 1 is `show` with a guessed `--epic` flag, which the registry defines
    for `list` and `ready` but not `show` (S-17c).
  - 2 are a two-level verb (`story`, `worklog`) called without its
    subverb, neither carrying a flag. The binary's text is "`<verb> needs
    a subverb; one of: …`". One more `story` call named a subverb the
    verb does not have.
- **Verb-body `usage` refusals (exit 1), 8 in total.**
  - 3 are `show` with an invalid reference. All three tokens are
    story-shaped: a bare story id, or a slug and story id without the
    `epic:` prefix.
  - The teaching suffix "an epic is epic:SLUG and a story is
    epic:SLUG/SID" is appended only when the token is slug-shaped
    (`internal/ref/ref.go:110-115`, `internal/textrules/textrules.go:53`).
    It fired for none of them.
  - 3 are fully formed calls, one `story done` and two `worklog add`, each
    carrying its full flag set and refused by the verb body's own checks.
- **Retries (S-14).** Of 21 exit-2 refusals, 6 were retried with the same
  verb within 30 s. The retries resolve as 2 succeeded, 3 hit usage again
  (two of these are unknown-verb followed by unknown-verb) and 1 was
  refused at exit 1. Four of eight sessions had at least one exit-2
  refusal.
- **Health.** `level` ERROR count: 0. No panic and no infrastructure
  failure in the window.

### Finding 4: the loop's start is mostly followed, within the confound

- **S-01.** In 7 of 8 sessions the first agent call is `prime`, and in 10
  of 14 parts. The other 4 parts open on a read (`show` 2, `epic show` 1,
  `telemetry status` 1).
- **S-02, per session.** A tracker write ran before the first
  `claude`-labelled `prime` in 1 of 8 sessions.
- **S-02, per part.** The same holds in 4 of 14 parts, and in 2 of those a
  hook-caller `prime` preceded the write. A part that opens after an idle
  gap inside a continuing conversation is not a new session, so the
  per-session figure is the one the catalogue's rule means.
- **S-03.** No run of three consecutive primes; six runs of two. Primes
  per part: one part had 7, one had 5.

### Finding 5: `show` dominates, and a third of it is a re-read

- 205 agent `show` calls against 32 `list` calls; `show` is the most-called
  verb.
- 63 of 199 successful `show` calls repeat the same reference within
  5 minutes (S-08d; values compared in the database, never printed).
- `list` bursts (S-08): 16 anchor calls in 3 sessions share a flag-name set
  within 5 minutes. With values also required to match, that drops to 6 in
  2 sessions. The design study's names-only version of S-08 overstates
  repetition by roughly 2.7× on this sample.

### Finding 6: the unused surface

**S-18.** 22 registered `(verb, sub)` pairs have no real run in the window:

- `config set`;
- `criteria check`, `criteria edit`;
- `epic close`, `epic create`, `epic dissolve`, `epic pause`;
- `gate skip-mark`;
- `import`, `init`;
- `paths move`, `paths set`;
- `rel rm`;
- `reopen`;
- `story dissolve`;
- `telemetry clear`, `off`, `on`, `path`, `tail`;
- `unlink`, `unpark`.

**Drift rule.** `park` ran 5 times against 18 successful `create` calls
(S-18b). Whether those creates happened mid-story (S-19) is not
computable.

**S-17.** Flags never observed include:

- `verify --install`;
- `stale --quiet` (44 calls);
- `dump --stdout` (161 calls);
- `list --labels`;
- `set-status --dup-of`;
- `create --label`;
- six of `edit`'s flags.

No verb reached the 200-call threshold.

`--json` is set on 113 of 459 agent calls that ran.

## 5. Results per signature

"Agent" means `caller_eff = 'claude'` (hook-caller and unmarked records
excluded).

| id | value (as of snapshot 2026-09-14T20:42:17Z) | reading |
|---|---|---|
| S-01 | first agent call is `prime` in 7/8 sessions, 10/14 parts | confounded: the SessionStart prime is recorded as `claude` (finding 1) |
| S-02 | write before first agent `prime`: 1/8 sessions, 4/14 parts | below "≥2 per 20 sessions" at session level; per-part hits include resumptions |
| S-03 | 0 runs of ≥3; 6 runs of 2 | no signal |
| S-04 | 1 `load`, 0 with `--force`; a prime preceded it | no signal |
| S-05 | not computable | no divergence field is recorded; `state.stale` is the stale-queue count, not divergence |
| S-06 | `state.triage` = 0 on all 727 state-bearing records | self-gated, does not fire |
| S-07 | 0 records over `prime_cap` 20 | does not fire |
| S-08 | 16 anchors / 3 sessions (names); 6 / 2 (names and values) | weak; values sharpen it |
| S-09 | 0 sessions, 0 parts with `list`≥5 and `show`=0 | `show` is well known (205 vs 32 `list`) |
| S-10 | 18 successful `create`, 0 without `--epic` | no signal |
| S-11 | not computable | transcript-only by definition |
| S-12 | 0 `terminal` refusals | no signal |
| S-13 | 0/8 sessions, 0/14 parts end on an exit-1 write | no signal |
| S-14 | 21 exit-2 refusals; 6 same-verb retries ≤30 s (2 ok, 3 usage, 1 exit-1); 4/8 sessions | finding 3 |
| S-15 | 66 help (59 inferred); 21 then same verb ≤60 s: 17 ok, 4 exit-1, 0 usage | help sufficient when read; partial (finding 2) |
| S-16 | usage-error sessions 4, 1 with no help; parts 6, 2 with no help; 1/11 refusals preceded by same-verb help | partial (finding 2) |
| S-17 | see finding 6 | no verb reaches 200 calls |
| S-18 | 22 `(verb, sub)` with no real run | 1 week; `epic close`, `criteria check`, `reopen` are loop-critical but unexercised |
| S-19 | not computable | no in-progress-story field |
| S-20 | partial: `state.in_review` = 0 on all 727 records | the "every story blocked" half is not recorded |
| S-21 | 0 `criteria check` | no signal |
| S-22 | `story done`: 3 ok, 1 exit-1 `usage` (1 help call excluded) | 1 of 4 attempts refused; n too small |
| S-23 | not computable | `verify` R6 state, not the journal |
| S-24 | 1 `epic activate`, 0 `epic close` | 90-day window not elapsed |
| S-25 | 8 write-bearing parts; 7 with a dump commit ≤24 h after the last write; 1 without | the one without is the session still open at snapshot (right-censored) |
| S-26 | 0 `gate` calls | no signal |
| S-27 | not computable | git / transcripts only |
| S-28 | agent `verify` 14 (in 4/14 parts), hook `verify` 43 | agent-initiated verify exists |
| S-29 | not computable | Claude Code denial telemetry only |
| S-30 | reads per tracker write per session: 1.29, 4.53, 1.0, 2.49, 2.22 | the unmarked pairs would shift these by more than 2× (finding 1) |
| W-11 | not computable | git post-commit only |

**Durations.**

- Agent reads average 48.4 ms (max 1,995 ms, a `verify`).
- Agent writes average 9.0 ms (max 30 ms).

## 6. Changes this analysis motivates

Candidates only, none applied. Each needs its own tracker record, and a
change to spec text needs the amendment flow.

1. **Mark the session-start hook, and tell every other automation to
   mark itself.**
   - *Evidence:* finding 1 — 234 of 355 `claude`-labelled write records
     (65.9%) are unmarked regeneration pairs from an automation outside
     the product, and the session-start `prime` is indistinguishable from
     an agent's.
   - *Change:* the generated SessionStart command
     (`internal/scaffold/templates/claude_settings.json:13`, mirrored at
     `.claude/settings.json:15`) exports `STRK_CALLER=hook` before its
     first `strk` call.
   - *Spec:* the "both generated hooks export `STRK_CALLER=hook`" sentence
     (`docs/v0-spec.md:1703-1705`, `:3928-3933`) widens to every generated
     hook, the settings hook included.
   - *Contract:* `PROMPT.md` gains one line saying any script that runs
     `strk` on the agent's behalf exports the marker. There is no such line
     today; the nearest text is the working-loop paragraph at
     `PROMPT.md:47-53`.
   - *Kind:* verb/template change plus a spec amendment. It unblocks S-01,
     S-02 and S-30.
2. **Record verb-level help as help.**
   - *Evidence:* finding 2 — 59 help calls are only inferable, and not
     inferable at all for seven verbs.
   - *Change:* the dispatcher sets `cmd.verb` to the verb and marks the
     record as help (for example `cmd.sub = "<help>"`, or the existing
     `<help>` sentinel with the verb kept) when `resolveSub`,
     `splitPositionals` or `parseFlags` served usage
     (`internal/cli/dispatch.go:149-163`; the sentinel is
     `internal/telemetry/record.go:42-44`).
   - *Spec:* the §6.1 `cmd` group text (`docs/v0-spec.md:2706-2708`) names
     the marker.
   - *Kind:* verb change plus a spec amendment. It makes S-15 and S-16
     exact.
3. **Teach the story reference forms at the reference door.**
   - *Evidence:* finding 3 — all 3 exit-1 invalid-reference refusals were
     story-shaped tokens, and the teaching suffix fired for none.
   - *Change:* `prefixedForms` (`internal/ref/ref.go:110-115`) also appends
     its suffix when the token is a bare story id (`storyIDShape`,
     `internal/textrules/textrules.go:58`) or a slug and story id without
     the prefix.
   - *Kind:* help-text change (refusal wording); no rule change.
4. **Point the unknown-verb refusal at `--help`.**
   - *Evidence:* finding 3 — 6 of 9 unknown-verb refusals were attempts to
     reach help or version information.
   - *Change:* the refusal at `internal/cli/dispatch.go:365` ("unknown verb
     %q; one of: …") appends "; `strk --help` prints usage and
     `strk <verb> --help` a verb's signature".
   - *Kind:* help-text change.
5. **Say "one reference" in `show`'s usage and in the contract.**
   - *Evidence:* finding 3 — 2 exit-2 refusals passed a second reference
     and 1 guessed `--epic`. Separately, 63 of 199 successful `show` calls
     re-read a reference within 5 minutes.
   - *Change:* the usage string `show <ref> [--json]`
     (`internal/verb/tasks.go:307`) and the catalog line "`show <ref>`"
     (`PROMPT.md:217`) state that `show` takes exactly one reference.
   - *Kind:* help-text and prompt change. It is weaker than 1-4: n = 3.

## 7. What this analysis could not see

- **Divergence (S-05)** is not recorded.
- **Per-story in-progress state (S-19)** and the blocked-story half of
  S-20 are not recorded.
- **Conversational authorization (S-11)**, `git commit -n` (S-27), tool
  denials (S-29) and commit-message tracing (W-11) are outside the journal
  by construction.
- **S-23** is `verify` state; **S-24** needs 90 days.
- **Help** on `dump`, `verify`, `load`, `prime`, `state`, `stale`, `ready`
  and the `telemetry` subverbs is invisible until change 2 lands.
- **The SessionStart prime** cannot be told from an agent's until change 1
  lands.
- **Generality:** one instance and eight sessions cannot separate this
  crew's habits from the tool's.

## Appendix A. Loader schema

```sql
CREATE TABLE IF NOT EXISTS inv (
  id TEXT PRIMARY KEY, src_file TEXT, raw TEXT NOT NULL,
  start TEXT, duration_ms INTEGER, inst TEXT, repo TEXT, build TEXT,
  sess_key TEXT, sess_source TEXT, caller TEXT,
  verb TEXT, sub TEXT, flags TEXT, positionals TEXT, argv TEXT,
  exit INTEGER, code TEXT, message TEXT, rows INTEGER, touched TEXT,
  has_state INTEGER, state TEXT, level TEXT);
CREATE TABLE IF NOT EXISTS flag (inv_id TEXT, name TEXT, PRIMARY KEY (inv_id, name));
CREATE TABLE IF NOT EXISTS argv_key (inv_id TEXT, pos INTEGER, key TEXT, PRIMARY KEY (inv_id, pos));
CREATE TABLE IF NOT EXISTS registry_sub (verb TEXT, sub TEXT, usage TEXT, PRIMARY KEY (verb, sub));
CREATE TABLE IF NOT EXISTS registry_flag (verb TEXT, sub TEXT, name TEXT, PRIMARY KEY (verb, sub, name));
CREATE TABLE IF NOT EXISTS meta (k TEXT PRIMARY KEY, v TEXT);
CREATE TABLE IF NOT EXISTS dump_commit (ts TEXT);
```

**Row mapping.** Each record inserts one `inv` row with `INSERT OR IGNORE`.
Then:

- one `flag` row per key of `cmd.flags`;
- one `argv_key` row per `cmd.argv` token starting with `-`, cut at `=`;
- one `registry_sub` row per `usage:` line of `strk <verb> --help`;
- one `registry_flag` row per `--name` in that line;
- one `dump_commit` row per committer timestamp from
  `git log --since=2026-09-06 --format=%cd -- .selftracked/dump.sql`, in
  UTC.

## Appendix B. Views and queries, verbatim

```sql
-- S3 first analysis: views and queries over analysis.sqlite (table inv, one row per journal record).
-- Blocks are separated by a line holding only ';'. A block starting with '-- Q:' is a printed query.

-- v_inv: classification of each record.
--   klass 'meta'  : the dispatcher's sentinels <help> <none> <unknown>
--   klass 'help'  : a verb-level --help. The journal does not mark it: the dispatcher records the verb,
--                   exit 0, no flags and no state (internal/cli/dispatch.go:136-164). It is inferred for
--                   verbs whose successful run always publishes state; dump, verify, load, prime, state,
--                   stale, ready and telemetry subverbs are excluded because their real runs look the same.
--   klass 'read'  : the read partition of .claude/rules/selftracked.md (plus telemetry status/path/tail)
--   klass 'write' : everything else, `state` and `criteria check` included.
--   ran           : 0 for a dispatcher usage refusal (exit 2, code usage) — the verb body never ran.
CREATE VIEW v_inv AS
SELECT i.*,
  CASE
    WHEN verb IN ('<help>','<none>','<unknown>') THEN 'meta'
    WHEN exit = 0 AND has_state = 0 AND flags = '{}'
         AND verb NOT IN ('dump','verify','load','prime','state','stale','ready')
         AND NOT (verb = 'telemetry' AND sub <> '') THEN 'help'
    WHEN verb IN ('list','show','log','prime','ready','stale','verify')
         OR (verb = 'rel' AND sub IN ('tree','cycles'))
         OR (verb = 'epic' AND sub IN ('list','show'))
         OR (verb IN ('paths','config') AND sub = 'ls')
         OR (verb = 'telemetry' AND sub IN ('status','path','tail')) THEN 'read'
    ELSE 'write'
  END AS klass,
  CASE WHEN exit = 2 AND code = 'usage' THEN 0 ELSE 1 END AS ran,
  -- caller_eff: 'unmarked' for a caller=claude dump/state record whose partner (state/dump) shares its
  -- parent pid within 5 s — a scripted regeneration pair that did not set STRK_CALLER, not a typed call.
  CASE WHEN i.caller = 'claude' AND i.verb IN ('dump','state') AND EXISTS (
         SELECT 1 FROM inv p WHERE p.caller = 'claude' AND p.id <> i.id
           AND p.verb = CASE i.verb WHEN 'dump' THEN 'state' ELSE 'dump' END
           AND json_extract(p.raw,'$.inv.ppid') = json_extract(i.raw,'$.inv.ppid')
           AND abs(julianday(p.start) - julianday(i.start)) * 86400 <= 5)
       THEN 'unmarked' ELSE i.caller END AS caller_eff
FROM inv i
;
-- v_seq: sessions keyed on (inv.inst, sess.key), ordered by inv.start then inv.pid (start has one-second
-- resolution). gsid additionally cuts a session at any 20-minute gap between consecutive records.
CREATE VIEW v_seq AS
WITH o AS (
  SELECT v.*, json_extract(raw, '$.inv.pid') AS pid,
         inst || ':' || sess_key AS sid,
         row_number() OVER (PARTITION BY inst, sess_key ORDER BY start, json_extract(raw, '$.inv.pid')) AS seq,
         (julianday(start) - julianday(lag(start) OVER (PARTITION BY inst, sess_key ORDER BY start, json_extract(raw, '$.inv.pid')))) * 1440 AS gap_min
  FROM v_inv v)
SELECT o.*, sid || ':' || sum(CASE WHEN gap_min IS NULL OR gap_min > 20 THEN 1 ELSE 0 END)
          OVER (PARTITION BY sid ORDER BY seq ROWS UNBOUNDED PRECEDING) AS gsid
FROM o
;
-- v_agent: agent-issued records only (caller.kind = 'claude' minus the unmarked regeneration pairs),
-- with their own sequence per session. Note: a SessionStart settings hook that runs `prime` without
-- STRK_CALLER is also recorded as 'claude' and cannot be separated here (see Q: C1).
CREATE VIEW v_agent AS
SELECT s.*, row_number() OVER (PARTITION BY sid ORDER BY seq) AS aseq,
       row_number() OVER (PARTITION BY gsid ORDER BY seq) AS gseq
FROM v_seq s WHERE caller_eff = 'claude'
;
-- Q: C1 caller attribution: recorded caller vs effective caller, and the prime flag shapes under caller=claude
SELECT caller, caller_eff, verb, flags, count(*) AS n FROM v_inv
WHERE caller_eff <> caller OR (caller='claude' AND verb='prime')
GROUP BY 1,2,3,4 ORDER BY n DESC
;
-- Q: C2 unmarked pairs: order, distinct parents, dump commit within 2 min after
SELECT count(*) AS state_in_pairs, count(DISTINCT json_extract(raw,'$.inv.ppid')) AS distinct_parents,
       sum(EXISTS (SELECT 1 FROM dump_commit c WHERE (julianday(c.ts)-julianday(v.start))*86400 BETWEEN 0 AND 120)) AS dump_commit_within_2min
FROM v_inv v WHERE caller_eff='unmarked' AND verb='state'
;
-- Q: C3 share of caller=claude write records that are unmarked pairs
SELECT sum(caller_eff='unmarked') AS unmarked, sum(caller='claude' AND klass='write' AND ran=1) AS claude_labelled_writes FROM v_inv
;
-- Q: A1 data window and population
SELECT (SELECT v FROM meta WHERE k='snapshot_utc') AS snapshot_utc, count(*) AS records,
       min(start) AS first_start, max(start) AS last_start,
       count(DISTINCT substr(start,1,10)) AS days_with_records,
       count(DISTINCT inst) AS instances, count(DISTINCT build) AS builds,
       count(DISTINCT inst||sess_key) AS sessions, sum(sess_source='env') AS sess_source_env
FROM inv
;
-- Q: A2 records per UTC day and caller
SELECT substr(start,1,10) AS day, sum(caller='claude') AS agent, sum(caller='hook') AS hook, count(*) AS total
FROM inv GROUP BY 1 ORDER BY 1
;
-- Q: A3 level and exit/code pairs
SELECT level, exit, code, count(*) AS n FROM inv GROUP BY 1,2,3 ORDER BY n DESC
;
-- Q: A4 sessions: size, span, gap-split parts, hook share
SELECT dense_rank() OVER (ORDER BY min(start)) AS session_no, count(*) AS records,
       sum(caller='claude') AS agent, sum(caller='hook') AS hook,
       min(start) AS first, max(start) AS last, count(DISTINCT gsid) AS parts_20min
FROM v_seq GROUP BY sid ORDER BY first
;
-- Q: A5 per-verb call counts (agent vs hook; help-shaped split out)
SELECT verb, sub, sum(caller='claude' AND klass NOT IN ('help')) AS agent_calls,
       sum(caller='claude' AND klass='help') AS agent_help, sum(caller='hook') AS hook_calls,
       sum(exit<>0) AS nonzero_exit, round(avg(duration_ms),1) AS avg_ms, max(duration_ms) AS max_ms
FROM v_inv GROUP BY 1,2 ORDER BY agent_calls + agent_help + hook_calls DESC, verb, sub
;
-- Q: A6 hook bundle: what the hook caller runs
SELECT verb, sub, count(*) AS n, count(DISTINCT substr(start,1,16)) AS distinct_minutes FROM inv WHERE caller='hook' GROUP BY 1,2 ORDER BY n DESC
;
-- Q: A7 class totals (agent only)
SELECT klass, ran, count(*) AS n FROM v_agent GROUP BY 1,2 ORDER BY 1,2
;
-- Q: S-01 first agent call per session and per 20-min part (hook excluded; hook prime preceding it shown)
SELECT 'session' AS unit, count(*) AS units, sum(verb='prime') AS first_is_prime,
       sum(verb<>'prime') AS first_not_prime,
       sum(verb<>'prime' AND klass='write' AND ran=1) AS first_is_write
FROM v_agent WHERE aseq = 1
UNION ALL
SELECT 'part_20min', count(*), sum(verb='prime'), sum(verb<>'prime'), sum(verb<>'prime' AND klass='write' AND ran=1)
FROM v_agent WHERE gseq = 1
;
-- Q: S-01b first agent call verb/klass distribution (per 20-min part) and whether a hook prime preceded it in the part
SELECT a.verb, a.sub, a.klass, count(*) AS parts,
       sum(EXISTS (SELECT 1 FROM v_seq h WHERE h.gsid=a.gsid AND h.caller='hook' AND h.verb='prime' AND h.seq<a.seq)) AS hook_prime_before
FROM v_agent a WHERE a.gseq = 1 GROUP BY 1,2,3 ORDER BY parts DESC
;
-- Q: S-02 ran write before the first prime (agent writes; first prime by agent / by anyone), per session and part
SELECT unit, count(*) AS units, sum(w_before_agent_prime) AS write_before_first_agent_prime,
       sum(w_before_any_prime) AS write_before_first_any_prime, sum(no_agent_prime) AS no_agent_prime_at_all
FROM (
  SELECT 'session' AS unit, sid AS u,
    EXISTS (SELECT 1 FROM v_agent w WHERE w.sid=s.sid AND w.klass='write' AND w.ran=1
            AND w.seq < coalesce((SELECT min(seq) FROM v_agent p WHERE p.sid=s.sid AND p.verb='prime'), 1e9)) AS w_before_agent_prime,
    EXISTS (SELECT 1 FROM v_agent w WHERE w.sid=s.sid AND w.klass='write' AND w.ran=1
            AND w.seq < coalesce((SELECT min(seq) FROM v_seq p WHERE p.sid=s.sid AND p.verb='prime'), 1e9)) AS w_before_any_prime,
    NOT EXISTS (SELECT 1 FROM v_agent p WHERE p.sid=s.sid AND p.verb='prime') AS no_agent_prime
  FROM (SELECT DISTINCT sid FROM v_agent) s
  UNION ALL
  SELECT 'part_20min', gsid,
    EXISTS (SELECT 1 FROM v_agent w WHERE w.gsid=s.gsid AND w.klass='write' AND w.ran=1
            AND w.seq < coalesce((SELECT min(seq) FROM v_agent p WHERE p.gsid=s.gsid AND p.verb='prime'), 1e9)),
    EXISTS (SELECT 1 FROM v_agent w WHERE w.gsid=s.gsid AND w.klass='write' AND w.ran=1
            AND w.seq < coalesce((SELECT min(seq) FROM v_seq p WHERE p.gsid=s.gsid AND p.verb='prime'), 1e9)),
    NOT EXISTS (SELECT 1 FROM v_agent p WHERE p.gsid=s.gsid AND p.verb='prime')
  FROM (SELECT DISTINCT gsid FROM v_agent) s)
GROUP BY unit
;
-- Q: S-02b which write verbs run before the part's first agent prime (parts with an agent prime only)
SELECT w.verb, w.sub, count(*) AS n
FROM v_agent w
WHERE w.klass='write' AND w.ran=1
  AND w.seq < (SELECT min(seq) FROM v_agent p WHERE p.gsid=w.gsid AND p.verb='prime')
GROUP BY 1,2 ORDER BY n DESC
;
-- Q: S-03 runs of >=3 consecutive agent prime calls (agent sequence, no other agent verb between)
WITH r AS (
  SELECT sid, aseq, verb, aseq - row_number() OVER (PARTITION BY sid, verb ORDER BY aseq) AS grp FROM v_agent)
SELECT count(*) AS runs_ge3, coalesce(max(len),0) AS longest
FROM (SELECT sid, grp, count(*) AS len FROM r WHERE verb='prime' GROUP BY sid, grp HAVING count(*) >= 3)
;
-- Q: S-03b all agent prime run lengths
WITH r AS (
  SELECT sid, aseq, verb, aseq - row_number() OVER (PARTITION BY sid, verb ORDER BY aseq) AS grp FROM v_agent)
SELECT len, count(*) AS runs FROM (SELECT sid, grp, count(*) AS len FROM r WHERE verb='prime' GROUP BY sid, grp) GROUP BY len ORDER BY len
;
-- Q: S-04 load with --force; load calls and whether an agent prime preceded
SELECT count(*) AS load_calls, sum(json_extract(flags,'$.force') IS NOT NULL) AS with_force,
       sum(EXISTS (SELECT 1 FROM v_agent p WHERE p.sid=l.sid AND p.verb='prime' AND p.seq<l.seq)) AS prime_before
FROM v_agent l WHERE verb='load' AND klass<>'help'
;
-- Q: S-06 sessions/parts whose records show state.triage>0, and whether any agent triage verb ran
SELECT count(*) AS parts_with_triage, sum(has_triage_verb) AS with_triage_verb, max(max_triage) AS max_triage
FROM (SELECT gsid, max(json_extract(state,'$.triage')) AS max_triage,
             max(verb IN ('set-status','park','unpark') AND ran=1 AND caller='claude' AND klass='write') AS has_triage_verb
      FROM v_seq GROUP BY gsid HAVING max(json_extract(state,'$.triage')) > 0)
;
-- Q: S-06b triage count distribution over state-bearing records
SELECT json_extract(state,'$.triage') AS triage, count(*) AS records FROM inv WHERE has_state=1 GROUP BY 1 ORDER BY 1
;
-- Q: S-07 records with state.triage above prime_cap (20, config ls, spec default)
SELECT count(*) AS records_over_cap FROM inv WHERE json_extract(state,'$.triage') > 20
;
-- Q: S-08 bursts: >=3 agent list calls with identical flag-name set within 5 minutes
WITH l AS (
  SELECT v.id, v.sid, v.start,
         coalesce((SELECT group_concat(name, ',') FROM (SELECT name FROM flag f WHERE f.inv_id=v.id ORDER BY name)), '') AS fset
  FROM v_agent v WHERE verb='list' AND klass='read')
SELECT count(*) AS anchors_with_ge3, count(DISTINCT sid) AS sessions
FROM l a
WHERE (SELECT count(*) FROM l b WHERE b.sid=a.sid AND b.fset=a.fset
         AND julianday(b.start) BETWEEN julianday(a.start) AND julianday(a.start) + 5.0/1440) >= 3
;
-- Q: S-08c bursts with identical flag names AND values (the as-built journal records values; none printed)
WITH l AS (SELECT v.id, v.sid, v.start, v.flags FROM v_agent v WHERE verb='list' AND klass='read')
SELECT count(*) AS anchors_with_ge3_same_values, count(DISTINCT sid) AS sessions
FROM l a
WHERE (SELECT count(*) FROM l b WHERE b.sid=a.sid AND b.flags=a.flags
         AND julianday(b.start) BETWEEN julianday(a.start) AND julianday(a.start) + 5.0/1440) >= 3
;
-- Q: S-08d show calls repeated on the same positional within 5 minutes (value compared, never printed)
SELECT count(*) AS show_calls, sum(rep) AS repeated_same_ref_within_5min FROM (
  SELECT a.id, EXISTS (SELECT 1 FROM v_agent b WHERE b.sid=a.sid AND b.verb='show' AND b.id<>a.id AND b.positionals=a.positionals
           AND julianday(b.start) BETWEEN julianday(a.start)-5.0/1440 AND julianday(a.start)) AS rep
  FROM v_agent a WHERE a.verb='show' AND a.klass='read' AND a.exit=0)
;
-- Q: S-08b list flag-name sets
WITH l AS (
  SELECT v.id, coalesce((SELECT group_concat(name, ',') FROM (SELECT name FROM flag f WHERE f.inv_id=v.id ORDER BY name)), '') AS fset
  FROM v_agent v WHERE verb='list' AND klass='read')
SELECT fset, count(*) AS n FROM l GROUP BY fset ORDER BY n DESC
;
-- Q: S-09 sessions/parts with list>=5 and show=0 (agent)
SELECT 'session' AS unit, count(*) AS n FROM (SELECT sid FROM v_agent GROUP BY sid HAVING sum(verb='list' AND klass='read')>=5 AND sum(verb='show' AND klass='read')=0)
UNION ALL
SELECT 'part_20min', count(*) FROM (SELECT gsid FROM v_agent GROUP BY gsid HAVING sum(verb='list' AND klass='read')>=5 AND sum(verb='show' AND klass='read')=0)
;
-- Q: S-09b agent list vs show totals
SELECT sum(verb='list' AND klass='read') AS list_calls, sum(verb='show' AND klass='read') AS show_calls FROM v_agent
;
-- Q: S-10 successful create without --epic while the record's own state lists active epics
SELECT count(*) AS creates_ok, sum(json_extract(flags,'$.epic') IS NULL) AS without_epic,
       sum(json_extract(flags,'$.epic') IS NULL AND json_array_length(json_extract(state,'$.epics_active'))>0) AS without_epic_while_active
FROM v_agent WHERE verb='create' AND exit=0 AND klass='write'
;
-- Q: S-12 terminal refusals and following writes
SELECT count(*) AS terminal_refusals FROM inv WHERE code='terminal'
;
-- Q: S-13 sessions/parts whose last agent record is a write refused at exit 1
SELECT 'session' AS unit, count(*) AS units, sum(klass='write' AND exit=1) AS last_is_write_refusal
FROM v_agent a WHERE aseq = (SELECT max(aseq) FROM v_agent b WHERE b.sid=a.sid)
UNION ALL
SELECT 'part_20min', count(*), sum(klass='write' AND exit=1)
FROM v_agent a WHERE gseq = (SELECT max(gseq) FROM v_agent b WHERE b.gsid=a.gsid)
;
-- Q: S-14 dispatcher usage refusals (exit 2) and what the agent did next in the session
SELECT a.verb, a.sub, n.verb AS next_verb, n.sub AS next_sub, n.klass AS next_klass, n.exit AS next_exit,
       CAST(round((julianday(n.start)-julianday(a.start))*86400) AS INT) AS next_after_s,
       (SELECT group_concat(key, ' ') FROM argv_key k WHERE k.inv_id=a.id) AS argv_flag_keys,
       (SELECT group_concat(name, ' ') FROM (SELECT name FROM flag f WHERE f.inv_id=n.id ORDER BY name)) AS next_flag_names
FROM v_agent a LEFT JOIN v_agent n ON n.sid=a.sid AND n.aseq=a.aseq+1
WHERE a.exit=2 AND a.code='usage'
ORDER BY a.start
;
-- Q: S-14b retry chains: usage refusal (exit 2) followed within 30s by the same (verb, sub) — chain summary
WITH u AS (
  SELECT a.id, a.verb, a.sub, a.sid, a.aseq, a.start,
         (SELECT n.exit FROM v_agent n WHERE n.sid=a.sid AND n.aseq=a.aseq+1 AND n.verb=a.verb
            AND (julianday(n.start)-julianday(a.start))*86400 <= 30) AS next_same_exit
  FROM v_agent a WHERE a.exit=2 AND a.code='usage')
SELECT count(*) AS usage2_refusals,
       sum(next_same_exit IS NOT NULL) AS retried_same_verb_within_30s,
       sum(next_same_exit = 0) AS retry_succeeded,
       sum(next_same_exit = 2) AS retry_usage_again,
       count(DISTINCT sid) AS sessions_with_usage2,
       (SELECT count(DISTINCT sid) FROM v_agent) AS sessions
FROM u
;
-- Q: S-15 help-shaped calls followed within 60s by the same verb (non-help), outcome
WITH h AS (SELECT * FROM v_agent WHERE klass IN ('help') OR verb='<help>')
SELECT count(*) AS help_calls,
       sum(nx IS NOT NULL) AS followed_by_same_verb_60s,
       sum(nx = 0) AS then_success, sum(nx = 1) AS then_refusal, sum(nx = 2) AS then_usage
FROM (SELECT h.*, (SELECT n.exit FROM v_agent n WHERE n.sid=h.sid AND n.aseq>h.aseq AND n.verb=h.verb AND n.klass<>'help'
                     AND (julianday(n.start)-julianday(h.start))*86400 <= 60 ORDER BY n.aseq LIMIT 1) AS nx
      FROM h)
;
-- Q: S-15b help-shaped calls by verb and session count
SELECT verb, sub, count(*) AS help_calls, count(DISTINCT gsid) AS parts FROM v_agent WHERE klass='help' OR verb='<help>' GROUP BY 1,2 ORDER BY help_calls DESC
;
-- Q: S-15c help-shaped calls: burst shape (help calls per minute bucket, top buckets)
SELECT count(*) AS minute_buckets, sum(n>=3) AS buckets_ge3, max(n) AS max_in_one_minute, sum(n) AS help_calls
FROM (SELECT substr(start,1,16) AS m, count(*) AS n FROM v_agent WHERE klass='help' OR verb='<help>' GROUP BY m)
;
-- Q: S-16 sessions/parts with a dispatcher usage refusal and zero help-shaped calls
SELECT 'session' AS unit, count(*) AS with_usage2, sum(helps=0) AS no_help
FROM (SELECT sid, sum(exit=2 AND code='usage') AS u, sum(klass='help' OR verb='<help>') AS helps FROM v_agent GROUP BY sid HAVING u>0)
UNION ALL
SELECT 'part_20min', count(*), sum(helps=0)
FROM (SELECT gsid, sum(exit=2 AND code='usage') AS u, sum(klass='help' OR verb='<help>') AS helps FROM v_agent GROUP BY gsid HAVING u>0)
;
-- Q: S-16b usage refusal preceded by a help-shaped call of the same verb within 10 minutes
SELECT count(*) AS usage2, sum(EXISTS (SELECT 1 FROM v_agent h WHERE h.sid=a.sid AND h.aseq<a.aseq AND h.verb=a.verb
        AND h.klass='help' AND (julianday(a.start)-julianday(h.start))*1440 <= 10)) AS help_same_verb_before_10min
FROM v_agent a WHERE exit=2 AND code='usage' AND verb NOT IN ('<unknown>','<none>')
;
-- Q: S-17 registered flags never observed on a record of that (verb, sub), with call counts (json excluded)
SELECT r.verb, r.sub, group_concat(r.name, ' ') AS never_observed,
       (SELECT count(*) FROM v_inv v WHERE v.verb=r.verb AND v.sub=r.sub AND v.klass NOT IN ('help')) AS calls
FROM registry_flag r
WHERE r.name <> 'json'
  AND NOT EXISTS (SELECT 1 FROM flag f JOIN inv i ON i.id=f.inv_id WHERE i.verb=r.verb AND i.sub=r.sub AND f.name=r.name)
GROUP BY r.verb, r.sub ORDER BY r.verb, r.sub
;
-- Q: S-17b observed json flag share (agent, ran, non-help)
SELECT sum(json_extract(flags,'$.json') IS NOT NULL) AS with_json, count(*) AS calls FROM v_agent WHERE klass IN ('read','write') AND ran=1
;
-- Q: S-17c flag names in usage-refusal argv that the registry does not define for that verb
SELECT a.verb, k.key AS argv_key, count(*) AS n,
       EXISTS (SELECT 1 FROM registry_flag r WHERE r.verb=a.verb AND ('--'||r.name = k.key OR '-'||r.name = k.key)) AS registered_for_verb
FROM v_agent a JOIN argv_key k ON k.inv_id=a.id
WHERE a.code='usage'
GROUP BY 1,2 ORDER BY n DESC
;
-- Q: S-18 registered (verb, sub) with zero non-help records (any caller)
SELECT r.verb, r.sub FROM registry_sub r
WHERE NOT EXISTS (SELECT 1 FROM v_inv v WHERE v.verb=r.verb AND v.sub=r.sub AND v.klass IN ('read','write'))
ORDER BY 1,2
;
-- Q: S-18b drift-rule indicators: park and create counts (agent, exit 0, non-help)
SELECT sum(verb='create') AS create_ok, sum(verb='park') AS park_ok, sum(verb='unpark') AS unpark_ok,
       sum(verb='create' AND json_extract(flags,'$.parked') IS NOT NULL) AS create_with_parked_flag
FROM v_agent WHERE exit=0 AND klass='write'
;
-- Q: S-20 proxy: records with state.in_review>0 (the proxy cannot see "every story blocked")
SELECT sum(json_extract(state,'$.in_review')>0) AS in_review_gt0, sum(has_state) AS state_records FROM inv
;
-- Q: S-21 criteria check calls
SELECT count(*) AS criteria_check FROM inv WHERE verb='criteria' AND sub='check'
;
-- Q: S-22 story done outcomes
SELECT exit, code, klass, count(*) AS n FROM v_agent WHERE verb='story' AND sub IN ('done') GROUP BY 1,2,3
;
-- Q: S-22b all story subverbs outcomes (non-help)
SELECT sub, exit, code, count(*) AS n FROM v_agent WHERE verb='story' AND klass<>'help' GROUP BY 1,2,3 ORDER BY 1,2
;
-- Q: S-24 epic activate / close
SELECT sum(sub='activate' AND exit=0) AS activate_ok, sum(sub='close' AND exit=0) AS close_ok FROM inv WHERE verb='epic'
;
-- Q: S-25 per 20-min part: last agent write and the first dump.sql commit after it
WITH lw AS (SELECT gsid, max(start) AS last_write FROM v_agent WHERE klass='write' AND ran=1 AND exit=0 GROUP BY gsid)
SELECT count(*) AS write_parts,
       sum(nc IS NOT NULL AND (julianday(nc)-julianday(last_write))*24 <= 24) AS commit_within_24h,
       sum(nc IS NULL) AS no_commit_since,
       (SELECT max(ts) FROM dump_commit) AS last_dump_commit
FROM (SELECT lw.*, (SELECT min(ts) FROM dump_commit c WHERE c.ts >= lw.last_write) AS nc FROM lw)
;
-- Q: S-25b the write parts with no dump commit after their last write
WITH lw AS (SELECT gsid, max(start) AS last_write FROM v_agent WHERE klass='write' AND ran=1 AND exit=0 GROUP BY gsid)
SELECT last_write FROM lw WHERE NOT EXISTS (SELECT 1 FROM dump_commit c WHERE c.ts >= lw.last_write) ORDER BY 1
;
-- Q: S-26 gate skip-mark
SELECT count(*) AS gate_calls FROM inv WHERE verb='gate'
;
-- Q: S-28 verify calls by caller, and parts with an agent verify
SELECT sum(caller='claude') AS agent_verify, sum(caller='hook') AS hook_verify,
       (SELECT count(DISTINCT gsid) FROM v_agent WHERE verb='verify') AS parts_with_agent_verify,
       (SELECT count(DISTINCT gsid) FROM v_agent) AS parts
FROM inv WHERE verb='verify'
;
-- Q: S-30 read/write ratio per session (agent, ran, non-help/meta)
SELECT dense_rank() OVER (ORDER BY min(start)) AS session_no, sum(klass='read') AS reads, sum(klass='write') AS writes,
       round(1.0*sum(klass='read')/nullif(sum(klass='write'),0),2) AS read_per_write,
       sum(klass='write' AND verb IN ('state','dump')) AS state_or_dump_writes
FROM v_agent WHERE ran=1 AND klass IN ('read','write') GROUP BY sid ORDER BY min(start)
;
-- Q: S-30b same ratio with state/dump excluded (they are regeneration, not tracker rows)
SELECT dense_rank() OVER (ORDER BY min(start)) AS session_no, sum(klass='read') AS reads,
       sum(klass='write' AND verb NOT IN ('state','dump')) AS tracker_writes,
       round(1.0*sum(klass='read')/nullif(sum(klass='write' AND verb NOT IN ('state','dump')),0),2) AS read_per_tracker_write
FROM v_agent WHERE ran=1 AND klass IN ('read','write') GROUP BY sid ORDER BY min(start)
;
-- Q: X1 refusal codes by verb (all callers)
SELECT verb, sub, exit, code, count(*) AS n FROM inv WHERE exit<>0 GROUP BY 1,2,3,4 ORDER BY n DESC, verb
;
-- Q: X2 refusal messages normalized (quoted tokens -> <q>, numbers -> N); for manual fixed-text check
SELECT verb, exit, code, msg_shape, count(*) AS n FROM (
  SELECT verb, exit, code, message AS msg_shape FROM inv WHERE exit<>0)
GROUP BY 1,2,3,4 ORDER BY n DESC
;
-- Q: X3 agent state/dump calls: how often the agent runs the regenerating verbs by hand
SELECT verb, count(*) AS n, count(DISTINCT gsid) AS parts FROM v_agent WHERE verb IN ('state','dump') GROUP BY verb
;
-- Q: X4 agent state immediately paired with dump (within 5 s, either order)
SELECT count(*) AS state_calls,
       sum(EXISTS (SELECT 1 FROM v_agent d WHERE d.sid=s.sid AND d.verb='dump' AND abs(julianday(d.start)-julianday(s.start))*86400 <= 5)) AS with_dump_within_5s
FROM v_agent s WHERE verb='state'
;
-- Q: X5 durations: agent read vs write, median-free summary
SELECT klass, count(*) AS n, round(avg(duration_ms),1) AS avg_ms, max(duration_ms) AS max_ms FROM v_agent WHERE ran=1 GROUP BY klass
;
-- Q: X6 prime calls per 20-min part (agent)
SELECT primes, count(*) AS parts FROM (SELECT gsid, sum(verb='prime') AS primes FROM v_agent GROUP BY gsid) GROUP BY primes ORDER BY primes
;
```
