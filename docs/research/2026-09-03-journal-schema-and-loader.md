<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# Design study: the `strk` journal — record shape, bounds, and the SQLite loader

Generated: 2026-09-03T09:41Z (`date -u`)
Scope: read-only design study. No code, no tracker record, no amendment
filed, no git mutation.

Builds on and does **not** restate:
`docs/research/2026-09-03-instrumentation-design.md`
(§1 record shape, §2 session key, §3 storage, §4 report),
`docs/research/2026-09-03-intended-use-signatures.md`
(the S-01..S-30 / W-11 catalogue at its end — the analyses this journal
must support), and
`docs/research/2026-09-03-telemetry-two-tiers-and-rulings.md`
(the owner's rulings at its end). Where this document departs from those,
it says so.

Taken as **given** (owner, 2026-09-03): a full structured JSON journal
written by the binary on every action; logger = stdlib `log/slog` with a
JSON handler, no new dependency; storage `.selftracked/journal/`,
untracked; levels error/warn/info only; the owner is the only consumer for
a long time, so project data (flag values, names, refusal messages) MAY be
in the journal, but never the instance salt and never secret-bearing env;
the journal stays bounded and analysable by an agent; a loader
post-processes it into a separate SQLite database; whole-log export at
will. The anonymised aggregate layer is a later step.

Provenance marks: `✓` = a command was run or a file opened in this pass and
its output is in the thread; `?` = from a document or prior context, not
re-verified here.

---

## 1. One wide event per invocation, not many log lines

### The pattern and why it fits

Stripe's canonical-log-line write-up states the case against reassembly
directly: multiple log lines "require collating data across traces at query
time, which is slower and demands complex syntax", while a single canonical
line "keeps related information colocated"
(https://stripe.com/blog/canonical-log-lines, fetched this pass ✓).
Honeycomb's framing is the same shape one tier up — when a request is ready
to exit, ship it as **one arbitrarily wide structured event**, and
"compared to logging — where event details are scattered across multiple
log lines — there is no guesswork as to whether events are temporally or
actually correlated because all the information came from the same data
blob" (https://www.honeycomb.io/blog/structured-events-basis-observability,
via search this pass ✓; the practitioner's write-up
https://jeremymorrell.dev/blog/a-practitioners-guide-to-wide-events/ is the
same doctrine at length).

Two properties of **this** program make the fit unusually tight:

1. **The process IS the unit of work.** A `strk` invocation is a
   short-lived process with exactly one dispatch (`internal/cli/dispatch.go:64`
   ✓), one sub-run (`runSub`, `dispatch.go:97` ✓) and one exit
   (`cli.Run` returns the code to `run()` at `cmd/selftracked/main.go:49`,
   `main()` at `:19` ✓). There is no request-in-flight to lose: the wide
   event's "close" is the process's own return. A web service's hard part —
   getting the canonical line out on every path including panics — here
   reduces to one `defer` in `run()`.
2. **Every question in the signature catalogue is ordinal within a
   session.** S-01 (`prime` not first), S-02 (write before first `prime`),
   S-14 (usage error → retry with different flags within 30s), S-15
   (`--help` then the verb), S-13 (session's last row is a failed write) —
   all of them are "what came immediately before/after **this
   invocation**" ?. That is `LAG`/`LEAD` over a table with **one row per
   invocation**. A multi-line log makes that a self-join on a correlation
   id before the analysis can even begin — and the analyst is an LLM, for
   whom the reassembly step is where the errors come from.

**Recommendation: one INFO `verb_end` record per invocation, carrying
everything.** Plus:

- **WARN/ERROR records replace the INFO record, they do not accompany it.**
  A refusal is still one invocation and still one row; it is the same wide
  event at a higher level. Emitting both an INFO close and a separate ERROR
  line doubles the rows and forces the loader to de-duplicate.
- **Mid-run records are the rare exception**, at most a handful per
  invocation, and they carry the **same `inv.id`** so they join back to
  their close. The list is closed and short: `migration` (the version gate
  escalated and migrated — `docs/v0-spec.md` §8.6/§11.1 ?), `gate_skip`
  (the `skip-pending` marker was converted), `divergence` (the §8.4
  divergent state was observed), `panic` (recovered, before the close).
  Nothing else. Everything a normal run does belongs on the close record.
- **`kind` is the discriminator, not `msg`.** `msg` is slog's human string;
  `kind` is the machine's. Both are present; the loader reads `kind`.

### What warn vs error mean here, from `exitmap.go`

The three-way exit contract is already in the code and is the only
authority: `exitRefusal = 1`, `exitInfra = 2`
(`internal/cli/exitmap.go:18-19` ✓), and the comment above it names the
split — "1 refusal (understood and correctly denied) · 2 environment or
infrastructure (busy, corrupt, usage)"
(`internal/cli/exitmap.go:9-12` ✓). The mapper's fallback is deliberate:
"an error nobody classified is infrastructure — an unexplained failure must
not masquerade as a clean refusal" (`exitmap.go:15-16` ✓).

Exit 2, however, mixes two very different things — a **caller** defect
(`usage`, a mistyped flag) and a **machine** defect (`busy`, `corrupt`).
For the journal's levels those must not share a bucket, because the owner's
first filter will be "show me everything that is not routine", and a
mistyped flag is a prompt problem while a corrupt database is an incident.

| level | when | codes (the in-tree vocabulary ?, plus `exitmap.go:40-49` ✓) | why |
|---|---|---|---|
| `INFO` | `exit == 0` | `""`, `help` | the routine case, including every `--help` |
| `WARN` | `exit == 1`, **and** `exit == 2` with a caller-authored cause | refusals: `refused`, `constraint`, `exists`, `not-found`, `verify`, `terminal`, `clone`, `git`, `version-gate`; caller errors: `usage` | the tool worked; the **caller** asked for something it could not have. These are the rows every "help gap / prompt gap" signature reads (S-12, S-13, S-14, S-16, S-22) |
| `ERROR` | `exit == 2` with an environment or unexplained cause | `busy`, `corrupt`, `sqlite`, `migration-interrupted`, `error`, `panic` | the machine or the tool failed. Nothing about agent behaviour; an incident feed |

Two rules keep this honest:

- **`level` is derived, never authoritative.** The loader and every query
  read `result.exit` + `result.code`. `level` exists so a human `grep '"level":"ERROR"'`
  works and so slog's own filtering is available; if the mapping table ever
  disagrees with `exitmap.go`, the codes win. State this in the amendment,
  or someone will later "fix" a level and silently change an analysis.
- **The handler's minimum level is INFO** and never configurable downward:
  there is no DEBUG tier and no `-v`. `slog.LevelDebug = -4`,
  `LevelInfo = 0`, `LevelWarn = 4`, `LevelError = 8`
  (https://pkg.go.dev/log/slog, fetched ✓); the journal simply never emits
  below 0. A debug tier is exactly the thing that would blow the size
  budget in §3 and is the deferral to name explicitly.

### The two paths that need care

- **`--help` is INFO with `code:"help"`**, `exit:0`, and `cmd.verb` set to
  whatever was resolved before help fired — three separate exits, all
  `done=true` with a nil error (`printTopUsage` / `printVerbUsage` /
  `printSubUsage` in `dispatch.go` ?). This is the single most valuable
  field for S-15 and it is free.
- **Panic.** There is no `recover()` in the dispatcher or `main` ?. The
  close must survive one: a `defer` in `run()` (`cmd/selftracked/main.go:25`
  ✓) that recovers, emits an ERROR `panic` record and the close, re-prints
  the runtime trace to stderr (removing it would be a diagnosability
  regression) and returns 2. The record carries module-prefixed
  `file:line` frames only — never argument values.

**Argument for the alternative, and why it loses.** Multi-line logging
would let the journal narrate *inside* a verb (each SQL statement, each
file write). That is a debugging tool, not an analysis corpus: it multiplies
rows by 10-50×, none of the extra rows answer a catalogue signature, and it
is the shape that makes an LLM analyst reassemble state. If a verb's
internals ever need tracing, that is a `--trace` flag writing a **separate**
file, not the journal.

---

## 2. The record schema

Rendered by `slog.NewJSONHandler`, whose default envelope keys are `time`,
`level`, `msg` (https://pkg.go.dev/log/slog ✓); `slog.Group("inv", …)`
renders as a nested object `"inv":{…}` ✓. Built-in handlers "acquire a lock
before calling io.Writer.Write to ensure that exactly one Record is written
at a time in its entirety" ✓ — that gives intra-process atomicity; the
cross-process guarantee is still `O_APPEND` + one `Write`, as the prior
study established ?.

Nesting is exactly **two levels** (envelope → group → scalar), with three
declared exceptions that are arrays of flat objects (`cmd.pos`,
`result.touched`, `inv.frames`). No group is ever conditionally re-shaped:
a field is present with a zero value or the whole group is absent, never
"sometimes a string, sometimes an object" (§5).

Legend: **idx** = the loader creates an index on this column.

### `inv` — the invocation itself

| field | type / bound | cost at dispatch time | why (signature) | idx |
|---|---|---|---|---|
| `id` | 26-char ULID (or 16-hex random) | `crypto/rand` once at entry, ~1 µs | the join key for mid-run records; the loader's idempotency PK (§4) | PK |
| `ts_start` | RFC3339 ms UTC | `time.Now().UTC()` at `run()` entry, `cmd/selftracked/main.go:25` ✓ | ordering; gap sessionization | idx |
| `dur_ms` | int | one `time.Since` at close | latency p50/p95 per verb | |
| `pid` / `ppid` | int | `os.Getpid` / `os.Getppid`, syscall-free on darwin/linux | session fallback (§2 of the prior study ?); disambiguating concurrent runs | |
| `repo` | 12 hex, or `""` | `instance.Digest`, `internal/instance/instance.go:62` ✓ — **must use a read-only variant**, see the gotcha below | separates two trackers on one machine; the field the later anonymised layer already ratified (§11.1 ?) | idx |
| `root_base` | ≤64 runes: `filepath.Base` of the repo root | one string op | makes the journal readable without a lookup table ("which project was this") — **and is the one field that carries a project name; see Decision J-1** | |
| `bin` | ≤64 runes | `runtime/debug.ReadBuildInfo()` `vcs.revision` + `vcs.modified` — no version constant and no `-ldflags -X` exists today ? | "did this behaviour change at that build"; every before/after comparison | idx |
| `os` / `arch` | short literals | `runtime.GOOS` / `GOARCH`, compile-time | cross-machine slicing later | |

**The gotcha, restated because it is load-bearing:** `instance.Digest`
**creates** the salt on first use (`ensureSalt`, `internal/instance/instance.go:122`
✓, `saltBytes = 32` at `:31` ✓), and `prime` is the only verb the spec
permits to do that — "the identity is computed only once the tracker in the
working directory answered — creating the salt on first use is §6.1's one
read-verb exception, scoped to prime alone" (`internal/verb/prime.go:213-216`
✓). If the journal writer calls `Digest`, **every verb becomes a
salt-creating verb**. The writer needs `instance.DigestIfSalted` (returns
`ok=false` when the salt file is absent) and records `repo:""` until the
tracker's first `prime`. This must be named in the amendment.

**`cwd` — decided: do not record the absolute path.** `root_base` +
`repo` give everything an analysis needs; an absolute path carries
`$HOME` and the machine's username into a file the owner intends to be
exportable whole. Record `inv.cwd_rel` only when the process's working
directory is *below* the repo root (a subdirectory run — a state §9 says
finds no tracker ?), as a repo-relative string capped at 120 runes;
otherwise `"."`.

### `sess` — session correlation

| field | type | cost | why | idx |
|---|---|---|---|---|
| `key` | 12 hex, or `""` | `CLAUDE_CODE_SESSION_ID` → HMAC-SHA256 under the instance salt, truncated; else `CLAUDE_PID` + date; else `""` ? | **every ordinal signature**. Without it there is no "session" | idx |
| `src` | `env` \| `pid` \| `none` | free | the degradation histogram — when Claude Code drops the undocumented var, this is how the owner finds out instead of inferring ? | |

Unchanged from the prior study's three-tier design ?, with one note: the
owner is now the only consumer, so the HMAC is **not** required for
privacy any more — but keep it, because it costs one hash and it is what
lets the same journal feed the later anonymised layer without a format
change. Report-time 20-minute gap sessionization stays the always-present
backstop and lives in the loader's views (§4), not in the writer.

### `caller` — who invoked it

| field | type | cost | why | idx |
|---|---|---|---|---|
| `kind` | `hook` \| `claude` \| `tty` \| `other` | env reads + `isatty(stdout)` | **the single most important slicer.** The pre-commit hook runs five verbs per commit (`internal/scaffold/templates/hooks/pre-commit` ✓: `verify --fast --quiet` :9, `prime --json` :15, `dump` :19, `state` :20, `stale --since HEAD` :24) — without this field the hook's own `prime` poisons S-01 outright | idx |
| `claudecode` | bool | `os.Getenv("CLAUDECODE") != ""` | the raw input to `kind`, kept so a `kind` bug is diagnosable | |
| `marker` | `""` \| `hook` | `SELFTRACKED_CALLER` | the explicit half; requires prefixing the five hook lines, which is a spec edit because the hook text is quoted verbatim in §9 ? | |

Precedence: `marker` > `claudecode` > tty > other.

### `cmd` — what was asked for

| field | type / bound | cost | why | idx |
|---|---|---|---|---|
| `verb` | registered name, or `<unknown>` / `<none>` / `<help>` | already resolved, `resolveVerb` `dispatch.go:249` ✓ | everything | idx |
| `sub` | registered name or `""` | `resolveSub` ? | S-18, S-21, S-22 | idx |
| `argc` | int | `len(args)` | cheap sanity | |
| `pos[]` | ≤8 entries, each ≤120 runes | `splitPositionals`, `dispatch.go:292` ✓ | **new capability vs the anonymised design**: `story done pilot-rework S1` now names the story. S-19, S-24 and every "which entity" question become answerable | |
| `flags{}` | object name→string, ≤24 keys, each **value ≤200 runes**, whole group ≤1 KiB | `fs.Visit` over the parsed `*flag.FlagSet` from `parseFlags`, `dispatch.go:232` ✓ | S-04, S-08, S-14, S-17. Values are what the owner asked for: `--gate 'make check'`, `--status READY` | name idx |
| `flags_clipped` / `pos_clipped` | bool | free | so an analysis knows a value is truncated rather than short | |
| `argv[]` | **only when `code=="usage"` or `verb=="<unknown>"`**; each token clipped by the existing `clip` (`internal/cli/dispatch.go:24` ✓) at `tokenClip = 40` (`dispatch.go:20` ✓) | the tokens are already in hand | this is the fix for the prior study's stated loss ("the binary can only ever say a wrong token was typed, never which" ?). With the owner as the only consumer that loss is unnecessary — and S-14's "which flag did it guess" is the highest-value prompt-improvement signal in the catalogue | |

**Decided: no unconditional raw argv.** It duplicates `verb`/`sub`/`pos`/`flags`
byte for byte, roughly doubles the record (measured: adding a full argv
array to the sample below took it from 907 B to ~1.1 KB), and it is the one
field that can carry an unbounded blob (`create --note "$(cat file)"`).
The conditional form above gives the only case where argv is not redundant.

**Bounds rationale.** The repo already fixes 40 runes as the argv tier for
*refusal echoes* (`tokenClip`, `dispatch.go:20` ✓, and §11.1's render bound
?). 40 is right for a message a human reads inside an error; it is wrong
for the journal, where a `--note` or a `--gate` truncated at 40 loses the
thing being studied. 200 runes is the recommendation: it holds every
realistic `--gate` command and `--title`, and 24 × 200 = 4.8 KB worst case
is why the 1 KiB group cap exists on top (clip the longest values first,
set `flags_clipped`).

### `result` — what happened

| field | type / bound | cost | why | idx |
|---|---|---|---|---|
| `exit` | 0 \| 1 \| 2 | the return of `cli.Run` ✓ | the authoritative outcome | idx |
| `code` | closed vocabulary, ≤32 runes | `CodedError.Code`, or `classify()`'s second return, `exitmap.go:32` ✓ | S-12, S-13, S-22; the level mapping | idx |
| `msg` | ≤300 runes, rune-clipped | `CodedError.Message` — the field that interpolates caller argv, deliberately never read by the anonymised design ? | **the owner's "needed X, ran Y, got Z" half.** "story done: criteria unmet (2 of 5)" is the sentence a prompt fix is written from | |
| `rows` | int, `-1` = not reported | per-verb; only where the verb already knows | breadth; "was this a big list or a small one" without logging the list | |
| `touched[]` | ≤16 entries of `{t,id}`, `t` in `task`\|`story`\|`epic`\|`criterion`\|`path`\|`link`\|`artifact`, `id` ≤80 runes | **needs plumbing**: the verb must report it | the entity-level joins: "which story kept failing", "which epic absorbs the traffic". Nothing in the catalogue *requires* it, several signatures sharpen with it | idx on `id` |

`touched` is the only field that needs new code inside the verbs. Ship v1
with it filled by the handful of verbs that already know the id they
created or changed (`create`, `story add`, `epic activate`, `set-status`,
`park`), `[]` elsewhere; widen later. Do **not** block the journal on it.

### `state` — the small snapshot, and what it must not include

The owner asked for a snapshot of the moment. The cost question is real,
and the answer is: **the cheap half only, and not on every invocation.**

What `prime` actually does to produce its totals (`buildPrime`,
`internal/verb/prime.go:199-207` ✓) is seven fill steps, and two of them
are expensive:

- `fillStale` shells out to **git**: `gitChanged` runs
  `exec.CommandContext(ctx, "git", "diff", "--name-only", "HEAD")`
  (`internal/verb/stale.go:95-108` ✓). A process spawn per invocation, on
  the pre-commit critical path, five times per commit.
- `fillDivergence` → `divergenceReport` reads the tracked dump and the
  sidecar, and **on a hash mismatch regenerates the whole dump in memory**
  — `dump.Serialize(ctx, tx)` inside a read transaction
  (`internal/verb/prime.go:600` ✓, the 16-statement pass named at `:592-596`
  ✓). The tracked dump here is 791,578 B ✓ (`ls -la .selftracked/` this pass).

So: **`state` excludes `dump_divergence` and `stale`.** Both are named in
the amendment as deliberate omissions, with the reason, so nobody adds them
later "for completeness". `prime`'s own record still carries them, because
`prime` computed them anyway — as `state.divergence` and `state.stale`,
present only when `state.src == "prime"`.

What stays is cheap: six `COUNT(*)`-shaped reads over indexed columns
(`fillTaskLists` at `prime.go:407-428` ✓ — `ready`, `triage`, `in_review`,
plus the `parked` count at `:428`), the ACTIVE epic slugs
(`fillActiveEpics`, `prime.go:233` ✓), `schema_version` from `meta`, and
`os.Stat` on `db.sqlite`.

| field | type | cost | why | idx |
|---|---|---|---|---|
| `src` | `verb` \| `prime` \| `none` | free | says which of the three shapes below this record carries — the "no nested variability" rule (§5) | |
| `ready` `triage` `in_review` `parked` | int | one indexed COUNT each, on a connection the verb already holds | S-06, S-07, S-20; "was the frontier empty when it gave up" | |
| `epics_active[]` | ≤8 slugs, each ≤64 runes | one indexed scan ✓ | S-10 (`create` without `--epic` while epics are active) | |
| `schema_version` | int | one `meta` read | migration correlation | |
| `db_bytes` | int | one `os.Stat` | growth over time, free | |
| `divergence` / `stale` | bool / int | **only when `src=="prime"`** | S-05, S-25 | |

**When it is filled.** Opportunistically, at close, from the connection the
verb already opened — never by opening a database the verb did not need
(`--help`, an unknown verb, `init` on an empty directory). Concretely:
`src="prime"` for `prime`; `src="verb"` for any verb that ran a write or a
read against the DB; `src="none"` otherwise, and then the whole `state`
group is **absent**, not zero-filled.

**A cheaper variant worth considering (Decision J-3):** fill `state` only
on write verbs and `prime`. Writes are the minority — this repo's dump
holds 1,119 `events` rows total ✓ and a peak of 164 in one day ✓, against
~800 invocations on a peak day (§3) — so the state block would ride on
roughly a fifth of the records and the average record drops from 811 B to
about 600 B.

### `env` — names and presence, never values

A closed allowlist of **names**, each a boolean. No value is ever recorded,
including from variables whose value looks harmless: the rule is checkable
by a test only if it has no exceptions.

`CI`, `CLAUDECODE`, `CLAUDE_CODE_ENTRYPOINT`, `CLAUDE_CODE_CHILD_SESSION`,
`SELFTRACKED_SKIP`, `SELFTRACKED_CALLER`, `SELFTRACKED_WRITE_ROOTS`,
`DO_NOT_TRACK`, `NO_COLOR`, `GIT_DIR`, `GIT_INDEX_FILE`, `TERM`.

Rendered as `"env":{"CI":false,"CLAUDECODE":true,…}` — 12 booleans, ~150 B.
Cost: 12 `os.Getenv` calls, free.

Explicitly never recorded, at any level: the contents of
`.selftracked/instance.salt` (`instance.go:31` ✓ — 32 random bytes, and the
HMAC key for `sess`); the whole environment; any variable not on the list;
and any variable's **value** even if on the list —
`SELFTRACKED_WRITE_ROOTS` holds absolute paths ? and is the clearest case.
The test that enforces this is a walk over the marshalled record asserting
that the `env` group's leaves are all booleans and its keys are a subset of
the compile-time list.

---

## 3. Size and bloat control, with measured numbers

### Bytes per record — measured, not estimated ✓

Sample records were written and measured this pass (`wc -c`, trailing
newline included):

| shape | bytes |
|---|---|
| full wide event: refusal, 2 positionals, 2 flags, message, `touched`, `state`, `env` | **907** |
| routine hook close (`dump`, no flags, no positionals, `state` + `env`) | **774** |
| the same with the `state` group omitted | **536** |
| 500-record varied corpus (15 verbs, mixed exits/codes/durations) | 405,495 B → **811 B/record average** ✓ |

Compression: `gzip -9` over that 500-record corpus → 21,612 B ✓, i.e.
**43 B/record, a 18.8× ratio** — JSONL of near-identical keys is close to
ideal gzip input.

### Invocations per day — from this repo's own history ✓

Two independent, additive sources:

**(a) The pre-commit hook.** Exactly **5 invocations per commit**
(`internal/scaffold/templates/hooks/pre-commit` ✓, lines 9/15/19/20/24).
Commits in the last 30 days: **407** ✓ (`git log --since='30 days ago' --oneline | wc -l`),
distributed across 11 active days, peak **127 commits on 2026-08-29** ✓.
So peak hook traffic = 127 × 5 = **635 invocations/day**.

**(b) Agent-issued invocations**, counted from this machine's Claude Code
transcripts for this project (11 files ✓), parsing `assistant` records'
`tool_use` blocks for `Bash` and counting `selftracked `/`/strk ` tokens in
the command string ✓:

```
2026-08-09 158   2026-08-10 260   2026-08-11 126   2026-08-13 114
2026-08-29 154   2026-08-30  65   2026-08-31 140   2026-09-01  89
```
Total 1,422 over 15 active days ✓; peak **260/day**. This is a **lower
bound** — it counts main-loop Bash calls only, and a single command string
may chain more verbs than the token count catches.

**Combined peak day:** 2026-08-29 → 635 + 154 = **789**; 2026-08-10 →
415 + 260 = **675**. Round to **800 invocations on a peak day**, ~300 on an
ordinary working day, 0 on ~half the days of a month.

### The sizing table

| scenario | inv/day | B/inv | raw/day | raw/30d | gz/30d |
|---|---|---|---|---|---|
| peak day, full `state` on every record | 800 | 811 | 634 KiB | — | — |
| peak day, `state` on writes only (J-3) | 800 | ~600 | 469 KiB | — | — |
| realistic month (15 active days @ 300, 3 peak @ 800) | — | 811 | — | **5.5 MB** | **295 KB** |
| worst month (30 days @ 800) | 800 | 811 | 634 KiB | **19.5 MB** | **1.0 MB** |
| one year, realistic | — | — | — | **~66 MB** | **~3.5 MB** |

For an agent's context budget the number that matters is not the month but
the **window**: a single day at peak is 634 KiB of JSONL ≈ 160k tokens —
already past a comfortable single read. So the journal is **never read
whole by an agent**; it is read through the SQLite loader (§4) or through
`telemetry tail --since` (§5). Size control is therefore about disk and
about export, not about readability.

### Rotation, retention, compression

- **Daily files, `.selftracked/journal/YYYY-MM-DD.jsonl`** (UTC date). Not
  size-based: a rename-based rotation races with concurrent appenders (the
  hook's five verbs and an agent's verb can overlap), a new *name* each day
  cannot. The prior study reached the same conclusion ?.
- **Per-file hard cap 16 MiB.** Past it the writer stops appending for that
  day and writes one final `{"kind":"journal_truncated"}` marker. 16 MiB is
  ~20,000 records — 25× the measured peak day, so it only ever fires on a
  runaway loop, which is exactly what it is for.
- **Retention 180 days**, pruned at most once per day, guarded by the mtime
  of a `.pruned` stamp file so the prune never runs more than once on the
  pre-commit path.
- **gzip closed files.** On the first write of a new day, gzip yesterday's
  file to `YYYY-MM-DD.jsonl.gz` (18.8× measured ✓) and delete the plain
  one. Never touch today's file. The loader and `tail` read both.
- **No `fsync`, ever** — not per record, not per process. Advisory data; a
  crash losing the last records changes no conclusion; an `fsync` per
  invocation would put five disk flushes inside every commit. Say this in
  the amendment so it is not "fixed" later.
- **Fail-open.** Every journal failure (read-only FS, full disk, EACCES,
  marshal error) is swallowed; the verb's exit code and output never
  change. Health is a question you ask now — `telemetry status` probes with
  a zero-length `O_APPEND` open — not a number you read out of the broken
  thing.

### What is never logged, with the measured reason ✓

| never | measured size | log instead |
|---|---|---|
| a verb's stdout, ever | `selftracked list --json` = **33,524 B** ✓ | `result.rows` (an int) and `touched[]` (≤16 ids) |
| `prime`'s own JSON output | **2,114 B** ✓ | the `state` group's scalars (~180 B) |
| `STATE.md` content | **3,460 B** ✓ | nothing; `state` verb records `rows:-1` |
| `dump.sql` content or any diff of it | **791,578 B** ✓ | `state.db_bytes`, `state.divergence` |
| the whole environment | unbounded, secret-bearing | the 12-name presence allowlist |
| stack traces with arguments | unbounded | module-prefixed `file:line` frames only |

The rule stated once, so it generalises: **the journal logs the shape of an
output, never the output.** A count, a set of ids, a boolean — anything
whose size is bounded by the schema rather than by the data.

---

## 4. The loader into SQLite

### `strk telemetry load [--db PATH] [--since DATE] [--all]`

Reads `.selftracked/journal/*.jsonl{,.gz}`, upserts into an analysis
database (default `.selftracked/journal/analysis.sqlite`, also untracked),
and prints a one-line summary: files read, records inserted, records
skipped as already-present, lines malformed.

**Idempotency: by `inv.id`, not by file offset.** `invocations.inv_id` is
the primary key and every insert is `INSERT … ON CONFLICT(inv_id) DO
NOTHING`. A re-run over the same files is a no-op regardless of how the
file was truncated, gzipped, copied or re-ordered. File offsets are kept
*as an optimisation only*, in a `sources` table (`path`, `size`, `mtime`,
`bytes_read`): a file whose size and mtime are unchanged is skipped
entirely, and a file that grew is read from `bytes_read`. If any of that is
wrong the PK still saves the load — the offset is a speed-up, never the
correctness argument. (This is the failure mode that bites offset-only
loaders: gzipping a closed file changes its size and the loader either
re-reads or, worse, resumes at a byte offset into a different encoding.)

**Schema versioning.** Every record carries a top-level `"schema": N` int.
The loader knows `N_max`; a record with `schema > N_max` is counted and
skipped with a named reason (never dropped silently), and the summary line
says "K records need a newer binary" — the same forward-only posture §8.6
already takes for the dump ?. `analysis_meta(key,value)` in the loaded DB
records the loader version and the highest schema seen.

**Malformed lines** (a torn append, an NFS interleave) are counted and
reported, never fatal.

### The DDL

Normalised because the two multi-valued fields (`flags`, `touched`) are
what every interesting query filters on, and because an LLM writes a
`JOIN` far more reliably than it writes SQLite JSON-path expressions.

See the "SQLite DDL sketch" at the end of this document.

### The views that implement the signature catalogue

Sessionization is a **view**, not a writer concern: `v_sessions` re-cuts
`(repo, sess_key)` groups at any gap over 20 minutes, so a session id that
outlived a real break is split, and records with `sess_key=''` degrade to
pure time-windowing ?. Every signature view builds on `v_seq`, which
numbers invocations within a cut session — that one window function is the
whole ordinal machinery.

| view | signature | rule |
|---|---|---|
| `v_prime_first` | S-01 | per session (excluding `caller='hook'`), whether `seq=1` has `verb='prime'` |
| `v_write_before_prime` | S-02 | a write verb at `seq` below the first `prime` |
| `v_help_then_verb` | S-15 | `code='help'` for verb V, then a non-help V within 60 s |
| `v_usage_retry` | S-14 | maximal runs of same-verb rows where all but the last have `code='usage'`, ≤30 s apart, with the flag-set delta |
| `v_refusal_uncorrected` | S-13, S-22 | `exit=1` with no later success of the same `(verb,sub)` in the session |
| `v_dead_verbs` | S-18 | the compile-time registry catalogue (`Registry.Names()` ?) LEFT JOINed against observed verbs — a never-used verb is **named**, not merely absent |
| `v_read_write_ratio` | S-30 | counts per session against the compile-time write set |
| `v_flag_coverage` | S-17 | registered flags per verb minus observed flag names |
| `v_latency` | — | p50/p95 of `dur_ms` per `(verb,sub)` |
| `v_sess_health` | prior §2 failure mode (i) | histogram of `sess_src` — this is how the owner learns the undocumented env var vanished, rather than inferring it |

`v_dead_verbs` and `v_flag_coverage` need the registry, which only the
binary knows. The loader writes it: on every load it inserts the current
catalogue into `registry_verbs` / `registry_flags`, stamped with
`inv.bin`. That is the one thing the built-in loader can do and no external
tool can.

### The zero-code alternatives, honestly compared

| tool | command | what it gives today | where it stops |
|---|---|---|---|
| `sqlite-utils` | `sqlite-utils insert j.db invocations day.jsonl --nl --flatten --pk inv_id --alter` | Everything, immediately, with no code. `--nl` reads newline-delimited JSON ✓; `--flatten` turns nested objects into `inv_ts_start`-style columns ✓; `--alter` adds columns as the schema drifts ✓; `--pk` gives the idempotency ✓ (https://sqlite-utils.datasette.io/en/stable/cli.html, fetched ✓) | `--flatten` cannot flatten **arrays** — `flags`, `pos`, `touched` land as JSON text columns, so every flag query becomes `json_each`. No registry table, so no `v_dead_verbs`. No gz handling. No schema-version gate. |
| DuckDB | `SELECT * FROM read_json_auto('journal/*.jsonl')` | Zero-install-in-repo, reads globs and newline-delimited JSON (`read_ndjson` is the dedicated alias), infers nested objects as STRUCTs so `inv.dur_ms` is queryable as a path (https://duckdb.org/docs/current/data/json/loading_json.html, fetched ✓). Best *ad-hoc* tool of the three | A separate engine the project does not depend on; results live nowhere; type inference across a schema bump is a silent surprise; no registry join |
| `jq` | `jq -r 'select(.result.exit==1) \| [.cmd.verb,.result.code] \| @tsv'` | Instant one-off answers, always available | No joins, no window functions — every ordinal signature (which is most of them) is out of reach |

**Where the built-in loader earns its place — three things, and only
three:** (1) the **registry snapshot**, without which "dead verbs" and
"unused flags" cannot be computed at all; (2) the **schema-version gate**
plus named skip counts, so a journal written by a newer binary degrades
loudly; (3) **array normalisation** into `flags`/`touched`/`pos`, which is
the difference between `WHERE f.name='epic'` and a `json_each` subquery in
every query an LLM writes.

**Recommendation: do not build the loader first.** Ship the journal, and
for the first weeks use `sqlite-utils insert --nl --flatten` — it is one
command, it exists, and it will surface schema problems while they are
still cheap to fix. Build `telemetry load` once the record shape has
stopped moving, and make its first version literally the `sqlite-utils`
schema plus the three items above.

---

## 5. Analysability by an agent

What actually makes an LLM's analysis correct, in rough order of impact:

1. **One record per line, and every record the same top-level shape.** No
   pretty-printing, no multi-line values. `head -1` is a complete, valid
   example of the format — this alone lets an agent write a correct query
   from a 900-byte read instead of a 600 KB one.
2. **`kind` and `schema` on every record, always.** The agent never has to
   infer a record's type from which fields are present. `kind` is a closed
   set of five values (`verb_end`, `migration`, `gate_skip`, `divergence`,
   `panic`).
3. **No conditional re-shaping.** A group is present with zero values or
   absent entirely; a field never changes type. The single place this rule
   is tested is `state`, whose three shapes are disambiguated by
   `state.src` rather than by "check whether `divergence` is there" (§2).
4. **Stable, boring field names, and never a rename.** A field that stops
   being filled keeps its name and goes to its zero value; a field whose
   *meaning* changes gets a new name and a `schema` bump. Renaming a field
   silently invalidates every saved query and every past analysis.
5. **RFC3339 UTC with milliseconds, everywhere, including `ts_start`.**
   Lexicographic sort = chronological sort; SQLite's date functions accept
   it; no timezone reasoning.
6. **Bounded strings, with an explicit `*_clipped` flag.** An agent that
   sees `flags_clipped:true` knows not to conclude anything from the value's
   tail. Silent truncation produces confident wrong answers.
7. **Numbers as numbers.** `dur_ms:37`, not `"37ms"`. Booleans as booleans.
8. **A companion `README.md` inside `.selftracked/journal/`**, written by
   the binary, holding the current schema's field table and the canned
   queries below. The corpus documents itself in the directory the agent is
   already looking at.

`strk telemetry tail [--since DUR|DATE] [--level warn] [--verb V] [--json]`
covers the quick look without the loader: decode, filter, print one aligned
line per record. `--since 2h` is the shape an agent reaches for first.

### The eight queries an agent runs first

```sql
-- 1. Shape of the corpus: how much, over what window, from whom.
SELECT date(ts_start) d, caller_kind, count(*) n, sum(exit<>0) bad
  FROM invocations GROUP BY 1,2 ORDER BY 1 DESC LIMIT 30;

-- 2. What is failing, and how: the whole outcome surface in one table.
SELECT verb, coalesce(sub,'') sub, exit, code, count(*) n
  FROM invocations WHERE exit<>0 GROUP BY 1,2,3,4 ORDER BY n DESC LIMIT 40;

-- 3. Usage-error chains: the agent guessed syntax (S-14).
SELECT verb, sub, count(*) chains, avg(chain_len) avg_len,
       sum(fixed) fixed, sum(NOT fixed) abandoned
  FROM v_usage_retry GROUP BY 1,2 ORDER BY chains DESC;

-- 4. Did the loop start with prime (S-01)?
SELECT count(*) sessions, sum(primed_first) ok,
       round(100.0*sum(primed_first)/count(*),1) pct FROM v_prime_first;

-- 5. Refusals nobody corrected (S-13/S-22) — with the message, which is
--    the sentence a prompt fix gets written from.
SELECT verb, sub, code, msg, count(*) n
  FROM v_refusal_uncorrected GROUP BY 1,2,3,4 ORDER BY n DESC LIMIT 25;

-- 6. Dead surface (S-18, S-17): what shipped and was never used.
SELECT verb, sub, 'never invoked' why FROM v_dead_verbs
UNION ALL SELECT verb, flag, 'flag never set' FROM v_flag_coverage;

-- 7. The full session transcript for one interesting session.
SELECT seq, time(ts_start), verb, sub, exit, code,
       (SELECT group_concat(name||'='||value,' ') FROM flags f
         WHERE f.inv_id=i.inv_id) fl
  FROM v_seq i WHERE session_id = :sid ORDER BY seq;

-- 8. Is session correlation still working, or did the env var vanish?
SELECT date(ts_start) d, sess_src, count(*) FROM invocations
 GROUP BY 1,2 ORDER BY 1 DESC LIMIT 21;
```

Query 7 is the one to optimise for: the owner's stated goal is mini-cases
("needed X, ran Y, got Z"), and a legible session transcript is what turns
a statistic back into a case.

---

## 6. Spec and amendment touch points

All line numbers verified in this pass ✓ against `docs/v0-spec.md` and the
named sources.

| where | line ✓ | what changes |
|---|---|---|
| §6. CLI / §6.1 Conventions | `docs/v0-spec.md:2253` (`## 6. CLI`), `:2255` (`### 6.1 Conventions`) | Register the **`telemetry`** verb family (`load`, `tail`, `status`, `off`/`on`). The name is free: the live registry is `config create criteria dump edit epic gate import init link list load log park paths prime ready rel reopen set-status show stale state story unlink unpark verify worklog` ✓ (`./bin/selftracked` with no args). Also state the journal's fail-open rule (a journal failure never changes a verb's exit code) and the `DO_NOT_TRACK` / `STRK_NO_JOURNAL` off switches. |
| §6.1 exit contract | `internal/cli/exitmap.go:9-19` ✓ is the code; the prose sits at §6.1 | If the warn/error mapping is written into the spec, it must be written as **derived from** exit+code, with `exitmap.go` as the authority — not as a second, independently-editable table. |
| §6.2 Verb catalog | `:2461` ✓ | One row for `telemetry`, and a note that `list`/`show`/`log`/`prime` remain read-only despite the journal write (the journal is not a tracker row and not a tracked file — the read-only mandate in `.claude/rules/selftracked.md` names exactly the verbs that write "neither a tracker row nor a tracked file" ?, and this must be said explicitly or the rule reads as broken). |
| §9 Repository layout | `:3186-3189` ✓ — the tree already lists `db.sqlite`, `dump.hash`, `skip-pending`, `instance.salt` as gitignored | Add `journal/    # gitignored — invocation journal (JSONL, rotated daily)` and `journal/analysis.sqlite`. |
| §9 gitignore requirement | `:3198-3206` ✓ — "The generated `.gitignore` is **required to cover every staging pattern**, not to catch some by prefix accident" | Add `/.selftracked/journal/` to `internal/scaffold/templates/gitignore` ✓ (currently 18 lines, ending `/STATE.md.tmp-*` at :18). One anchored directory pattern covers the `.jsonl`, `.gz`, `.pruned` stamp and `analysis.sqlite`; the spec's own "explicitly, not by prefix accident" doctrine argues for listing `analysis.sqlite*` too, since it has `-wal`/`-shm` siblings. Merged by `mergeGitignore`, `internal/scaffold/scaffold.go:378-410` ✓, which appends only lines not already present (`gitignoreAdditions`, `:412-414` ✓) — so an existing adopter's `.gitignore` gains the line on the next `init`, and a repo initialised before the amendment does **not**. That gap needs a stated remedy (a `verify` advisory, or an `init --repair` note). |
| §9 hook text | the pre-commit template is quoted verbatim in the spec ? and lives at `internal/scaffold/templates/hooks/pre-commit` ✓ | Prefixing the five calls with `SELFTRACKED_CALLER=hook` is a spec edit. Without it `caller.kind` cannot distinguish the hook's own `prime` from the agent's, and S-01 is poisoned (the hook alone contributes 635 invocations on a peak day ✓). |
| §11.1 salt exception | `internal/verb/prime.go:213-216` ✓ ("creating the salt on first use is §6.1's one read-verb exception, scoped to prime alone"); `instance.Digest` at `internal/instance/instance.go:62` ✓, `ensureSalt` at `:122` ✓ | The journal writer must use a **read-only** digest variant and record `repo:""` when the salt is absent. Otherwise every verb becomes a salt-creating verb and a stated spec sentence becomes false. |
| §14 Privacy & publication | `:4113` ✓ | Today §14 says "selftracked's own verbs never write hostnames, usernames, or absolute paths" ✓ (`:4126-4127`). The journal is untracked and never enters `dump.sql`, so §14's subject matter is untouched — but the sentence is a promise about the *verbs*, and a journal that recorded `cwd` absolutely would break it in spirit. The §2 decision (`root_base` + hashed `repo`, no absolute cwd) keeps it true; §14 should gain one paragraph saying the journal exists, is untracked, contains project data, and is the owner's to export. |
| §17 Explicit deferrals | `:4408` ✓ — the list opens with "MCP server (v0.1) · `search`/FTS5 · **`stats`** · `events archive` · `gc` …" ✓ | `stats` is deferred and `telemetry` is not `stats`: one is a report over tracker rows, the other over invocations. Say so, or the next reader reasonably concludes the deferral was violated. Add to §17 the parts genuinely deferred here: the anonymised aggregate export, `telemetry report` with the signature catalogue, and a DEBUG/trace tier. |

Two things that need **no** spec change, verified in the prior study and
worth restating so they are not re-litigated: no new `verify` rule is
needed (nothing in the rules enumerates directory contents — R2/R3 stat
only the roots `path_dictionary` rows name, R11 looks for exactly two file
names, and the dump serializer does no `ReadDir` ?); and an untracked
sibling under `.selftracked/` trips no existing rule ?.

---

## The proposed record, annotated

```jsonc
{
  "time":  "2026-09-03T09:41:35.418Z",   // slog envelope: close time, RFC3339 ms UTC
  "level": "WARN",                        // DERIVED from result.exit+code; never authoritative
  "msg":   "story done refused",          // human string; machines read `kind`
  "schema": 1,                            // bumped on any meaning change; loader gate
  "kind":  "verb_end",                    // verb_end | migration | gate_skip | divergence | panic

  "inv": {
    "id":       "01J9Z4K7QW8N3M5XQ2VB7T",  // ULID; loader PK; joins mid-run records
    "ts_start": "2026-09-03T09:41:35.381Z",
    "dur_ms":   37,
    "pid":      41203, "ppid": 23180,
    "repo":     "9f3a1c02be77",            // instance digest, READ-ONLY variant; "" before first prime
    "root_base":"selftracked",             // basename only — never the absolute path
    "cwd_rel":  ".",                       // "." unless run from a subdirectory
    "bin":      "9c1f2ab", "dirty": false, // debug.ReadBuildInfo vcs.revision / vcs.modified
    "os":       "darwin", "arch": "arm64"
  },

  "sess":   { "key": "c41d8e7b2a90", "src": "env" },   // src: env|pid|none
  "caller": { "kind": "claude", "claudecode": true, "marker": "", "tty": false },

  "cmd": {
    "verb": "story", "sub": "done", "argc": 4,
    "pos":   ["pilot-rework", "S1"],                    // <=8, each <=120 runes
    "flags": { "gate": "make check", "json": "true" },  // <=24 keys, value <=200 runes, group <=1KiB
    "flags_clipped": false, "pos_clipped": false
    // "argv": [...] appears ONLY when code=="usage" or verb=="<unknown>", tokens clipped to 40
  },

  "result": {
    "exit": 1, "code": "refused",
    "msg":  "story done: criteria unmet (2 of 5)",      // <=300 runes, rune-clipped
    "rows": 0,
    "touched": [ { "t": "story", "id": "pilot-rework/S1" } ]   // <=16 entries
  },

  "state": {                                 // ABSENT when src would be "none"
    "src": "verb",                           // verb | prime  (divergence/stale only when "prime")
    "ready": 7, "triage": 2, "in_review": 1, "parked": 13,
    "epics_active": ["pilot-rework", "plugin-distribution"],
    "schema_version": 11, "db_bytes": 905216
  },

  "env": { "CI": false, "CLAUDECODE": true, "SELFTRACKED_SKIP": false,
           "SELFTRACKED_CALLER": false, "DO_NOT_TRACK": false, "NO_COLOR": false }
  // names + presence ONLY. No value, ever. Never the salt. Never the whole environment.
}
```
Measured at **907 B** as one line ✓; the routine hook close is 774 B ✓.

## SQLite DDL sketch

```sql
PRAGMA journal_mode = WAL;

CREATE TABLE IF NOT EXISTS analysis_meta (key TEXT PRIMARY KEY, value TEXT);

CREATE TABLE IF NOT EXISTS sources (          -- incremental-load optimisation only
  path TEXT PRIMARY KEY, size INTEGER, mtime INTEGER,
  bytes_read INTEGER, loaded_at TEXT);

CREATE TABLE IF NOT EXISTS invocations (
  inv_id      TEXT PRIMARY KEY,               -- idempotency; ON CONFLICT DO NOTHING
  schema_ver  INTEGER NOT NULL,
  ts_start    TEXT NOT NULL,                  -- RFC3339 ms UTC; sorts chronologically
  ts_end      TEXT NOT NULL,
  dur_ms      INTEGER,
  level       TEXT, kind TEXT,
  pid INTEGER, ppid INTEGER,
  repo TEXT, root_base TEXT, cwd_rel TEXT,
  bin TEXT, dirty INTEGER, os TEXT, arch TEXT,
  sess_key TEXT, sess_src TEXT,
  caller_kind TEXT, caller_claudecode INTEGER, caller_marker TEXT, caller_tty INTEGER,
  verb TEXT NOT NULL, sub TEXT, argc INTEGER,
  pos_clipped INTEGER, flags_clipped INTEGER,
  exit INTEGER NOT NULL, code TEXT, msg TEXT, rows_affected INTEGER,
  state_src TEXT, st_ready INTEGER, st_triage INTEGER, st_in_review INTEGER,
  st_parked INTEGER, st_schema_version INTEGER, st_db_bytes INTEGER,
  st_divergence INTEGER, st_stale INTEGER,
  raw JSON                                    -- the original line, for fields not yet columnised
);
CREATE INDEX IF NOT EXISTS ix_inv_ts     ON invocations(ts_start);
CREATE INDEX IF NOT EXISTS ix_inv_sess   ON invocations(repo, sess_key, ts_start);
CREATE INDEX IF NOT EXISTS ix_inv_verb   ON invocations(verb, sub);
CREATE INDEX IF NOT EXISTS ix_inv_exit   ON invocations(exit, code);
CREATE INDEX IF NOT EXISTS ix_inv_caller ON invocations(caller_kind);
CREATE INDEX IF NOT EXISTS ix_inv_bin    ON invocations(bin);

CREATE TABLE IF NOT EXISTS flags (
  inv_id TEXT NOT NULL REFERENCES invocations(inv_id) ON DELETE CASCADE,
  name TEXT NOT NULL, value TEXT,
  PRIMARY KEY (inv_id, name)) WITHOUT ROWID;
CREATE INDEX IF NOT EXISTS ix_flags_name ON flags(name, value);

CREATE TABLE IF NOT EXISTS positionals (
  inv_id TEXT NOT NULL REFERENCES invocations(inv_id) ON DELETE CASCADE,
  idx INTEGER NOT NULL, value TEXT,
  PRIMARY KEY (inv_id, idx)) WITHOUT ROWID;

CREATE TABLE IF NOT EXISTS touched (
  inv_id TEXT NOT NULL REFERENCES invocations(inv_id) ON DELETE CASCADE,
  entity_type TEXT NOT NULL, entity_id TEXT NOT NULL,
  PRIMARY KEY (inv_id, entity_type, entity_id)) WITHOUT ROWID;
CREATE INDEX IF NOT EXISTS ix_touched_id ON touched(entity_type, entity_id);

CREATE TABLE IF NOT EXISTS epics_active (      -- state.epics_active[], one row per slug
  inv_id TEXT NOT NULL REFERENCES invocations(inv_id) ON DELETE CASCADE,
  slug TEXT NOT NULL, PRIMARY KEY (inv_id, slug)) WITHOUT ROWID;

CREATE TABLE IF NOT EXISTS events (            -- mid-run records: same inv_id, kind<>'verb_end'
  event_id TEXT PRIMARY KEY, inv_id TEXT, ts TEXT,
  level TEXT, kind TEXT, code TEXT, msg TEXT, detail JSON);
CREATE INDEX IF NOT EXISTS ix_events_inv ON events(inv_id);

-- Registry snapshot: the one thing only the binary knows. Powers v_dead_verbs.
CREATE TABLE IF NOT EXISTS registry_verbs (bin TEXT, verb TEXT, sub TEXT,
  PRIMARY KEY (bin, verb, sub)) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS registry_flags (bin TEXT, verb TEXT, sub TEXT, flag TEXT,
  PRIMARY KEY (bin, verb, sub, flag)) WITHOUT ROWID;

-- Sessionization lives here, not in the writer: re-cut at any gap > 20 min.
CREATE VIEW v_seq AS
WITH b AS (
  SELECT *, CASE WHEN (julianday(ts_start) -
       julianday(LAG(ts_start) OVER w)) * 1440.0 > 20.0
       OR LAG(ts_start) OVER w IS NULL THEN 1 ELSE 0 END AS is_new
  FROM invocations
  WINDOW w AS (PARTITION BY repo, sess_key ORDER BY ts_start))
SELECT *, repo || ':' || sess_key || ':' ||
       SUM(is_new) OVER (PARTITION BY repo, sess_key ORDER BY ts_start) AS session_id,
       ROW_NUMBER() OVER (PARTITION BY repo, sess_key,
         SUM(is_new) OVER (PARTITION BY repo, sess_key ORDER BY ts_start)
         ORDER BY ts_start) AS seq
FROM b;

CREATE VIEW v_prime_first AS
SELECT session_id, MAX(verb='prime' AND seq=1) AS primed_first, COUNT(*) n
FROM (SELECT session_id, verb,
        ROW_NUMBER() OVER (PARTITION BY session_id ORDER BY ts_start) seq
      FROM v_seq WHERE caller_kind <> 'hook')
GROUP BY session_id;

-- v_write_before_prime, v_usage_retry, v_help_then_verb, v_refusal_uncorrected,
-- v_dead_verbs, v_flag_coverage, v_read_write_ratio, v_latency, v_sess_health
-- follow the same pattern over v_seq; the table in section 4 gives each rule.
```

## Sizing table (measured ✓)

| quantity | value | source |
|---|---|---|
| full wide event (refusal, flags, state, env) | **907 B** | sample written + `wc -c` ✓ |
| routine hook close | **774 B** | same ✓ |
| same without the `state` group | **536 B** | same ✓ |
| 500-record varied corpus, mean | **811 B/record** | 405,495 B / 500 ✓ |
| gzip -9 of that corpus | **43 B/record (18.8×)** | 21,612 B ✓ |
| pre-commit hook invocations per commit | **5** | hook template lines 9/15/19/20/24 ✓ |
| commits, last 30 days / peak day | **407 / 127** | `git log --since='30 days ago'` ✓ |
| agent invocations, peak day / 15-day total | **260 / 1,422** | transcript `tool_use` parse ✓ |
| **peak day, all sources** | **~800 invocations = 634 KiB** | 127×5 + 154 ✓ |
| realistic month | **5.5 MB raw / 295 KB gz** | 15×300 + 3×800 |
| worst month (30 peak days) | **19.5 MB raw / 1.0 MB gz** | 800×30×811 |
| one year, realistic | **~66 MB raw / ~3.5 MB gz** | 12 × above |
| what is NOT logged: `list --json` output | 33,524 B ✓ | one invocation would be 41× a whole record |
| what is NOT logged: `dump.sql` | 791,578 B ✓ | `ls -la .selftracked/` ✓ |

---

## Decisions for the owner

Only genuine forks are listed; everything the research settled is stated
above as a recommendation without a question attached.

**J-1. Does the journal name the project?**
`inv.root_base` records the repository directory's basename
(`"selftracked"`), and `cmd.pos`/`cmd.flags` record epic slugs, story ids,
titles and `--note` text. The owner has ruled project data is allowed. The
fork is narrower: the **pilot** work in this repo is under a
confidentiality rule that keeps identifying vocabulary out of anything
shareable ?, and "whole-log export at will" is exactly the act that would
carry it out. Options: (α) record `root_base` and values as designed —
maximum analytical value, and the owner redacts before any export; (β)
record `root_base` only for repos on an allowlist, `""` otherwise;
(γ) never record `root_base`, keep only the hashed `repo` digest.
**Recommendation: (α), with a `telemetry export --redact` that drops
`root_base`, `pos`, `flags` values and `msg` in one flag.** The redaction
belongs at the export door, not at the write door, because a value not
written can never be recovered and the owner is the only reader until
export. But the export door must exist before the first export, not after.

**J-2. Is `argv` recorded on usage errors?**
The anonymised design deliberately refused to record the mistyped token,
accepting that "the binary can only ever say a wrong token was typed, never
which" ?. With the owner as sole consumer that loss buys nothing, and S-14
("did the agent guess syntax") is the highest-value prompt-improvement
signal in the catalogue. Options: (α) record `cmd.argv` clipped to 40
runes/token whenever `code=="usage"` or the verb is unknown; (β) never.
**Recommendation: (α).** It is bounded (a usage error is rare — it is by
definition the case where the structured fields are empty), it reuses the
existing `clip` at `internal/cli/dispatch.go:24` ✓, and it is the one thing
the journal can capture that no later anonymised layer ever will.

**J-3. Is the `state` snapshot on every invocation, or only on writes?**
Measured cost of the cheap half is a handful of indexed `COUNT(*)` reads on
a connection the verb already holds; the expensive half (`git diff` at
`internal/verb/stale.go:108` ✓ and a full in-memory `dump.Serialize` at
`internal/verb/prime.go:600` ✓ over a 791 KB dump ✓) is excluded either
way. Options: (α) `state` on every DB-touching invocation — 811 B/record,
634 KiB on a peak day, and every record self-describing; (β) `state` on
write verbs and `prime` only — ~600 B/record, 469 KiB/day, but a read-only
session's records carry no state at all, so "what did the frontier look
like when it gave up" needs a join to the nearest earlier write.
**Recommendation: (α).** The saving is 26% of a quantity already small
(5.5 MB/month), and (β) buys it by removing exactly the context that makes
a single record interpretable on its own — which is the property §5 says
matters most for an LLM analyst.

**J-4. Build `telemetry load`, or start with `sqlite-utils`?**
`sqlite-utils insert --nl --flatten --pk inv_id --alter` gives a queryable
database today with zero code ✓; it cannot normalise the three arrays, has
no registry table (so no "dead verbs"), and has no schema-version gate.
Options: (α) build the loader as part of the journal story; (β) ship the
journal alone, use `sqlite-utils` for the first weeks, build the loader
once the record shape has stopped moving.
**Recommendation: (β).** The record shape is the risky part and the loader
is downstream of it; a loader built against a schema that then changes is
rework, while `sqlite-utils --alter` absorbs schema drift for free. Revisit
after roughly one month of real journal.

**J-5. Does the pre-commit hook mark itself?**
Prefixing the five hook lines with `SELFTRACKED_CALLER=hook` costs one word
per line but edits text the spec quotes verbatim ?, so it needs an
amendment. Without it, the hook's 635 invocations on a peak day ✓ —
including its own `prime` at line 15 of the template ✓ — are
indistinguishable from agent traffic, and S-01 ("did the session start with
prime") reports a number that is simply wrong.
**Recommendation: do it, in the same amendment.** A correlation this
cheap to get right is not worth measuring wrong; and an amendment is being
written for §9 anyway (the gitignore line), so the marginal cost is one
paragraph. Note the migration gap: repositories initialised before the
amendment keep the old hook and the old `.gitignore`
(`mergeGitignore` only appends missing lines, `internal/scaffold/scaffold.go:378-414`
✓), so the amendment must name the repair route for existing trackers —
this repository being the first one affected.
