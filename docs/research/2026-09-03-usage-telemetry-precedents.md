<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# Research: usage telemetry for `selftracked`

Generated: 2026-09-03T07:56:31Z (`date -u`)
Scope: research only, read-only against the repository. No code, schema, or
tracker changes proposed here — this is input to a future amendment/story.

---

## 1. Precedents

### Go toolchain telemetry (closest precedent for an OSS CLI) [checked]
Sources: go.dev/doc/telemetry, go.dev/blog/gotelemetry,
golang/go discussion #58409, pkg.go.dev/golang.org/x/telemetry.

- **Storage:** local counter files under
  `os.UserConfigDir()/go/telemetry/local`, one file per
  `[program]@[version]-[goversion]-[GOOS]-[GOARCH]-[YYYY-MM-DD].v1.count`,
  written via memory-mapped I/O for crash-safe concurrent increments.
- **Aggregation:** "Approximately once per week, counter data is aggregated
  into reports named `<date>.json`... summing all counts grouped by program
  identifiers." Weekly bucketing is explicitly the privacy mechanism: "there
  is no way to reconstruct any kind of fine-grained trace of user behavior."
- **Modes:** `go telemetry local` (default — collect, never upload), `on`
  (collect + may upload an *approved* subset), `off` (collect nothing).
  Reversed from the original 2023 opt-out proposal after public backlash
  (Cox, cited by The Register/devclass) to opt-in in Go 1.23.
- **Upload gate:** only counters listed in a public upload config
  (telemetry.go.dev/config), derived from a public chart config
  (telemetry.go.dev/charts) reviewed via proposal — what may leave the
  machine is enumerated in the open, not decided at runtime by the binary.
- **Content:** counters and stack traces of *toolchain function names and
  line numbers only* — "They don't include any information about user
  inputs, such as the names or contents of a user's source code."
- **Public output:** approved, aggregated counts are charted at
  telemetry.go.dev.

This is the strongest structural fit for `selftracked`: local-first,
counter-based, no payload beyond counts, explicit allowlist of what may ever
leave the machine, and a CLI verb family (`go telemetry <mode>`) rather than
a config file.

### Homebrew analytics [checked]
Source: docs.brew.sh/Analytics.

- **Collects:** command + option *names* (values stripped); one randomly
  sampled config variable per common command, recorded as
  set/default/non-default; formula/cask/tap names; CI vs. dev-mode; CPU
  arch/OS; Homebrew version; install-requested-vs-dependency; build-error
  events *without* logs or exception text.
- **Explicitly excludes:** user identifiers, IP addresses, per-user history.
- **Storage:** InfluxDB (previously Google Analytics), 365-day retention.
- **Default:** opt-out. `HOMEBREW_NO_ANALYTICS=1` disables;
  `HOMEBREW_ANALYTICS_DEBUG=1` prints the payload for one command instead of
  sending it (a transparency/debug switch, same idea as `gh`'s log mode).

### `gh` CLI telemetry [checked] — NOT absent, contradicts the research
brief's working assumption; recently added
Sources: docs.github.com/en/github-cli/github-cli/github-cli-telemetry,
GitHub changelog 2026-04-22.

- As of `gh` v2.91.0 (2026-04), telemetry is **on by default** ("pseudonymous
  usage telemetry... Users participate automatically unless they opt out").
- **Fields:** `agent`, `architecture`, `ci`, `device_id`, `github_actions`,
  `invocation_id`, `is_tty`, `os`, `timestamp`, `version`, `command`,
  `flags`, plus agent/skill-specific fields (`skill_names`, `skill_owner`,
  `skill_repo`, `skill_host_type`, `repo_visibility`, `agent_hosts`,
  `upstream_source`) — i.e. it explicitly instruments *agentic* callers, not
  just humans.
- **Opt-out:** `GH_TELEMETRY=false`, or the generic `DO_NOT_TRACK=true`
  (falsy values `0`, `false`, `disabled`, empty string also honored), or
  `gh config set telemetry disabled`. Env var wins over config.
- **Transparency mode:** `GH_TELEMETRY=log` / `gh config set telemetry log`
  prints the JSON payload to stderr instead of sending it — worth copying.
- Not collected against GitHub Enterprise Server targets/auth.
- Most directly relevant precedent for "the caller is usually an AI agent,
  not a human": GitHub's own CLI now tracks agent/skill identity fields for
  that reason.

### Next.js / Vercel CLI telemetry (Nuxt/Astro/Gatsby follow similar shape) [checked]
Sources: nextjs.org/telemetry, telemetry.nextjs.org.

- Opt-out, anonymous. Collects invoked command class (`next build`/`dev`/
  `export`, not full argv), general config shape, and an anonymized machine
  identifier (random, not tied to identity) per Vercel's docs.
- Opt-out: `npx next telemetry disable` or `NEXT_TELEMETRY_DISABLED=1`;
  `next telemetry status` reports current state — worth mirroring as a verb.
- Community pushback exists: vercel/next.js#59686 argues telemetry-by-default
  in a dev tool is a privacy problem even when anonymous — relevant if
  `selftracked` ever considers opt-out.

### `dotnet` CLI telemetry [checked]
Source: learn.microsoft.com/en-us/dotnet/core/tools/telemetry.

- Opt-out by default for Microsoft-distributed SDKs;
  `DOTNET_CLI_TELEMETRY_OPTOUT=1|true` disables (settable before install to
  cover the installer's own single telemetry entry too).
- "Doesn't collect personal data... doesn't scan your code... doesn't
  extract project-level data... anonymous and doesn't include command-line
  arguments." Verb/command identity yes, argument *values* no — same
  "names not values" boundary as Homebrew's option-name stripping.

### Docker [checked] — fragmented across products, no single CLI-wide
convention
Sources: docker-agent telemetry docs, docker/cli#3553.

- Docker Agent: on by default, opt-out via `TELEMETRY_ENABLED=false`.
  Docker Sandboxes: `SBX_NO_TELEMETRY`. Plain `docker` CLI itself: no
  built-in telemetry as of the linked issue — a feature request, not a
  shipped mechanism; `consoledonottrack.com` support was proposed there too.
  UNVERIFIED whether `docker` CLI has since shipped it — search found no
  confirmation either way for the base CLI.

### Cargo / Rust — deliberately none [checked]
Source: internals.rust-lang.org thread "No telemetry in the Rust compiler".

> "rustc should never have the capability to make network connections" —
> the rationale is that dev-tool network access is itself the risk, not
> just what's in the payload; users' machines are "entirely under the
> users' control." The thread's proposed alternative is local-only counters
> plus **manual, explicit submission** (no automatic phone-home at all) —
> a stronger bar than Go's opt-in-upload model. Relevant precedent for
> keeping upload, if ever added, as an explicit separate act (`export`, not
> background transmission).

### Scarf.sh [checked]
Sources: docs.scarf.sh/package-analytics, about.scarf.sh.

- A hosted analytics-as-a-service pattern (mostly for package
  downloads/installs, via redirecting install URLs through a gateway or an
  SDK call). "Scarf will never silently report analytics for someone that
  hasn't explicitly given permission." IP addresses are looked up for
  geo/org metadata then discarded, not stored. **Not directly applicable**
  to `selftracked`: it assumes a hosted collection backend and a
  network-reachable install/run path, which contradicts local-first; listed
  for completeness since the owner asked for the landscape.

### `consoledonottrack.com` / `DO_NOT_TRACK` convention [checked]
Sources: donottrack.sh, gatsbyjs/gatsby#19528.

- A single unofficial but widely-adopted convention: `DO_NOT_TRACK` set to
  any non-empty, non-"0" value suppresses all telemetry in a compliant
  tool. Adopted by `gh` (confirmed above), Gatsby, syncthing, dbt-core,
  cited in `npm/feedback` discussions. **Directly reusable**: `selftracked`
  can honor `DO_NOT_TRACK` for free, on top of (or instead of) a bespoke
  `SELFTRACKED_NO_TELEMETRY` variable — costs one `os.Getenv` check.

### OpenTelemetry — not a fit, and why [reasoned, not deep-fetched]
OpenTelemetry (OTel) is a distributed-tracing/metrics wire protocol and SDK
ecosystem built for exporting spans/metrics to a collector (Jaeger,
Prometheus, a SaaS backend) over gRPC/HTTP, typically for *service*
observability. Wrong tool here because: (a) it assumes a reachable
collector endpoint — the "nothing phones home silently" requirement is
orthogonal to what OTel is built to do; (b) it pulls in a nontrivial
dependency graph (protobuf, gRPC or OTLP/HTTP client, SDK exporters) for a
single-binary CLI that currently embeds only `modernc.org/sqlite`
(internal/schema/schema.go:19 — confirmed the only external runtime
dependency read in this pass); (c) the unit of interest here is "count of
verb X over weeks," which is exactly what Go's own hand-rolled counter-file
design already solves more simply than a tracing SDK would. Recommendation:
do not adopt OTel; the Go telemetry counter-file model is the right level
of complexity.

---

## 2. What is worth collecting for `selftracked`

Basis: `bin/selftracked --help` [checked] (`verbs: config create criteria
dump edit epic gate import init link list load log park paths prime ready
rel reopen set-status show stale state story unlink unpark verify worklog`)
and `PROMPT.md:194-259` [checked] (full verb+flag catalogue). The caller is
normally an AI agent (the project's own CLAUDE.md/selftracked skill drive
agent sessions), which changes what's worth measuring relative to a
human-facing CLI:

| Signal | Why it matters for an agent-driven tool | Cheap/expensive | Safe/sensitive |
|---|---|---|---|
| Per-verb + per-subcommand counts (`story done`, `criteria check`, …) | Base usage shape; which of the closed verb set (§1 catalogue) actually gets exercised — a verb never invoked across many projects is a candidate to simplify or is undocumented | cheap (one counter increment in the dispatcher) | safe (verb names are the closed public vocabulary, no content) |
| Per-flag counts, keyed to verb | Distinguishes `story done --gate` vs without; flag adoption informs which flags are load-bearing vs vestigial | cheap | safe (flag *names* only, never values — mirrors Homebrew/dotnet's names-not-values line) |
| Verb sequences / bigrams (what follows `prime`) | Agents follow the documented "working loop" (PROMPT.md:45) or diverge; a bigram distribution shows whether the taught loop is actually what agents do | moderate (needs a short rolling window per session, e.g. last N verbs in a session-scoped counter key) | safe if only verb *names* are chained, never args |
| `--help` invocations per verb | An agent invoking `--help` mid-session is a documentation-adequacy signal | cheap | safe |
| Error class counts, split "usage error" (exit 2 parse/arity) vs. "refusal" (exit-1 constraint family, internal/cli/exitmap.go:32 `classify`) vs. "infra" (exit 2, sqlite corrupt/busy/etc.) | A `usage` exit means the agent guessed wrong syntax — direct doc-quality signal per the owner's framing; refusal-class errors show which guardrails agents actually hit | cheap (exit code + `CodedError.Code` string already exist, internal/cli/exitmap.go:32-50) | safe — `CodedError.Code` is a short fixed vocabulary (e.g. "constraint", "busy", "corrupt"), not free text; the *message* must NOT be captured raw (see §4) |
| Latency per verb (p50/p95) | SQLite-backed CLI; the spec reasons about DB growth costs (R12 quadratic-without-index note, internal/schema/ddl.sql:208-210) — real latency samples would validate or refute those assumptions at scale | cheap (wrap the `runSub` call, internal/cli/dispatch.go:96-102) | safe (a duration has no content) |
| DB size / row counts / dump size | Answers "does this scale past pilot size" without reading any row content | cheap | safe if only counts, not slugs/titles |
| `verify` rule hits (which rule numbers fire) | Rule IDs (R1, R8, R12, …) are a closed enumerated set already named in spec/DDL comments — firing-rate shows which guardrails matter in practice | cheap | safe (rule IDs are code, not content) |
| `dump_divergence` occurrences (§8.4 in PROMPT.md) | How often agents hit dump/DB desync — a documented failure mode (PROMPT.md:66 "Reconciling dump divergence") | cheap | safe |
| `SELFTRACKED_SKIP` bypass count | Confirmed real: internal/verb/gate.go:18,128,130 implement this env-var bypass for the pre-commit gate. Counting that it fired shows how often the safety gate is routed around | cheap | safe (boolean count only) |
| Git-hook invocation vs. direct CLI call | Detectable: the scaffolded pre-commit hook script (internal/scaffold package, referenced by internal/scaffold/hookscript_test.go) calls the binary during a commit; it could set a caller-identifying env var (e.g. `SELFTRACKED_CALLER=hook`) before invoking, the way `CLAUDECODE=1` marks a Claude Code subprocess — **not currently implemented**; would need to be added to the hook script as part of this future work | cheap once added | safe (one enum value) |
| Caller identity: agent vs. human | Confirmed env var: `CLAUDECODE=1` is set by Claude Code in every subprocess it spawns (official docs, fetched code.claude.com/docs/en/env-vars). Also documented on the same page: `DISABLE_TELEMETRY` and `DISABLE_ERROR_REPORTING` — Claude Code already ships the exact opt-out convention this research is scoping, directly reusable as a naming precedent. `isatty(stdout)` (golang.org/x/term.IsTerminal) requires no new env var and distinguishes interactive/human from piped/agent-or-script use generically | cheap | safe (a boolean/enum, no identity) |
| Session id correlation | UNVERIFIED / not available: the fetched Claude Code docs page does NOT list a documented, stable `CLAUDE_SESSION_ID` (or similar) env var exposed to subprocesses; third-party trackers describe it as "internal/hidden," citing open feature requests (anthropics/claude-code#47018, #25642) asking for exactly this to be exposed, unresolved as of the fetch. Do not design around a `CLAUDE_SESSION_ID` env var existing. A locally-generated per-invocation-batch id is the only reliable substitute today, and even that only correlates within one machine's local counters, never leaves it | moderate | must stay local-only, never uploaded as a raw id (see §3) |
| OS / arch / Go version | Standard `runtime.GOOS`, `runtime.GOARCH`, `runtime.Version()` — matches every precedent surveyed | cheap | safe |

Not worth collecting given the closed-verb, small-crew, local-first design:
per-user identity, any argument *value* (title/note/slug text — see §3),
timing-correlated-with-content traces, IP/network info (no network
transport exists today), full argv.

---

## 3. Privacy design

### What must never be recorded
Per the project's own privacy line (PROMPT.md:391, "Privacy & publication...
`dump.sql` and `STATE.md` publish task titles, notes, PO decisions...") the
tracker already treats titles/notes/goals/DoD text as sensitive-enough-to-
flag-for-publication; telemetry must hold itself to at least that bar, and
stricter, since it would leave the single repository:
- Task/story/epic **titles, notes, goals, DoD, criteria text** — exactly
  the "language of what you write" content PROMPT.md:312 walls off.
- **Paths** — absolute paths, `paths ls`/`paths set` roots, filenames.
- **Slugs** — an epic slug is often a project-identifying string chosen by
  the owner; never capture it, only that "an epic-scoped verb ran."
- **Repo/project names**, hostnames, usernames, machine names.
- Raw **error messages** (`err.Error()` as emitted by internal/cli/dispatch.go:47)
  — these interpolate caller-supplied tokens (see the `clip`/`tokenClip`
  machinery, internal/cli/dispatch.go:11-29, built specifically because
  refusals echo caller argv back) — only the fixed `CodedError.Code` string
  and the exit-code class may be counted, not the message.

### Anonymization techniques
- **Per-install random salt, hashed identifiers.** The repository already
  has this primitive: `.selftracked/instance.salt` [checked via `ls -la
  .selftracked/`: present, 65 bytes, mode -rw-------, alongside db.sqlite/
  dump.sql/dump.hash]. UNVERIFIED what it is currently used for (would need
  to grep `instance.salt` reads in internal/, out of scope for this pass) —
  but it establishes a per-install secret-random-value convention to reuse
  rather than invent: any telemetry identifier should be
  `HMAC(salt, fixed-label)`, never the salt itself, never a machine id.
- **Bucketing** — Go's "weekly aggregation" is itself a bucketing
  anonymization technique: counts by ISO week, never by timestamp, remove
  the ability to reconstruct a session-level trace from the numbers alone.
- **k-anonymity / suppression at export time** — when a local counter set is
  exported for pasting into an issue, any bucket with a count below a small
  threshold (e.g. <3) across the whole local history could be suppressed or
  rounded, so a rare verb combination unique to one project doesn't
  fingerprint it. Worth specifying in a future design, not mechanically
  required if nothing is ever uploaded automatically.

### Where to store locally — and the dump-tracking conflict
Two candidate locations, with a real structural conflict the owner should
weigh explicitly:

1. **Inside `.selftracked/`, tracked via the dump.** Rejected as the
   default: `.selftracked/dump.sql` is the deterministic, git-tracked,
   hash-verified surface (`.selftracked/dump.hash` confirmed present) the
   whole tool is built around staying byte-identical between commits
   (internal/schema/schema.go comments: "the serializer emits into every
   dump and the loader compares a dump against byte for byte"). Telemetry
   counters change on every single command, including read verbs — if they
   lived in a table the dump serializes, **every command would dirty the
   tracked dump**, defeating the divergence-check model and turning
   `verify`'s divergence check (PROMPT.md:66, "Reconciling dump divergence
   §8.4") into permanent noise. A hard conflict, not a style preference —
   flagged per the task's explicit instruction.
2. **A separate, non-tracked location** — either a sibling file inside
   `.selftracked/` excluded from the dump/serializer (parallel to how
   db.sqlite, dump.hash, and instance.salt already sit alongside the
   tracked dump.sql without being serialized into it — all confirmed via
   `ls -la`; only dump.sql/STATE.md are named as the tracked pair per
   .claude/rules/selftracked.md's bookkeeping-commit instruction), or a
   per-user XDG path matching Go telemetry's own model
   (`os.UserConfigDir()`, or `$XDG_STATE_HOME`/`~/.local/state/selftracked/`
   for operational/ephemeral state rather than config). The per-user XDG
   path has the added benefit of aggregating counters across every
   selftracked-adopting project on one machine, closer to what "how is the
   tracker used in other projects" (the owner's framing) actually wants to
   learn, rather than one isolated per-repo count. Recommendation for the
   future design to weigh: **XDG per-user state dir**, not `.selftracked/`,
   precisely to keep it out of the dump's byte-identity contract and to get
   cross-project aggregation for free.

### Opt-in vs. opt-out, and `DO_NOT_TRACK`
- 2026 practice is split, trending toward transparent opt-out with a
  universal escape hatch honored, not opt-in: `gh` (opt-out, recently
  added, controversial per The Register's headline "GitHub CLI begins
  collecting client-side user telemetry"), Homebrew (opt-out), dotnet
  (opt-out), Next.js (opt-out). Go is the outlier at opt-in for *upload*
  specifically because Google walked back an opt-out proposal after public
  backlash (§1) — but even Go's opt-in is only for the upload leg; local
  counter collection happens regardless of mode (`local` is the default,
  not `off`).
- Given this project's own stated non-negotiable ("nothing may phone home
  silently") and its local-first posture throughout .claude/CLAUDE.md and
  PROMPT.md, the Go-telemetry shape is the right analog: local collection
  can default on (it never leaves the machine), any export/upload path
  must default off and be an explicit act, and `DO_NOT_TRACK` (any
  non-empty, non-"0" value, per the donottrack.sh convention already
  adopted by `gh`) should be honored to disable even local collection, at
  zero implementation cost.
- Claude Code's own `DISABLE_TELEMETRY` env var (confirmed on
  code.claude.com/docs/en/env-vars) is a naming precedent worth following
  for a selftracked-specific override, e.g. `SELFTRACKED_NO_TELEMETRY`,
  layered under the generic `DO_NOT_TRACK`.

### A `selftracked telemetry` verb family, modelled on `go telemetry`
Candidate shape (naming only — this is research, not a proposal to
implement): `telemetry status` (current mode + counts since last export),
`telemetry on|off` (toggles *local* collection only — there is no upload
leg to gate separately unless one is built later), `telemetry show` (print
current local counters, analogous to `GH_TELEMETRY=log`'s transparency
mode), `telemetry export --file F` (write the redacted aggregate — verb/
flag/error-class counts, bucketed, salted where an id is needed — as JSON
the user can paste into an issue, never transmitted by the tool itself),
`telemetry clear` (wipe local counters). Mirrors `go telemetry`'s verb
shape and `gh`'s log-mode transparency, adapted to "never transmits
automatically." Whether this becomes a new top-level verb (extending the
closed catalogue in cmd/selftracked/main.go:32-38's registration list) or a
`config` sub-surface is a design choice for the future story, not settled
here.

---

## 4. Error reporting

- **What to capture on a non-usage error:** the fixed `CodedError.Code`
  string (confirmed enum-like short strings from internal/cli/exitmap.go:32-50:
  "constraint", "busy", "corrupt", "sqlite", "error", plus whatever codes
  `CodedError` instances carry elsewhere — not exhaustively enumerated
  here), the numeric exit status (exitRefusal vs exitInfra, same file), the
  verb+subcommand name, the **names** of flags passed (never values,
  matching Homebrew/dotnet), Go version, runtime.GOOS/GOARCH. A raw panic's
  stack trace should be captured only as function names + line numbers
  within the selftracked binary itself (mirrors Go telemetry's own
  stack-counter privacy line, §1) — never argument values interpolated
  into the panic message, and never a stack frame's local-variable dump.
- **Redaction mechanism:** the dispatcher already has a bounding primitive
  to build on — `clip`/`tokenClip` at internal/cli/dispatch.go:11-29 exists
  precisely because "a refusal that echoes an unbounded token pours the
  caller's own flood into the diagnostic another agent reads." An error
  report going into telemetry needs the same discipline applied harder: not
  bounded-but-included, but excluded entirely for anything outside the
  fixed code/flag-name/verb-name vocabulary.
- **"Report this" UX:** the natural fit is the `telemetry export` verb
  sketched in §3 — a redacted JSON blob (recent error-class counts + fixed
  identifying fields above) the agent or human can paste directly into a
  GitHub issue, no separate error-specific command needed; bundling error
  data into the same export as usage counts keeps the surface to one verb
  family rather than two.
- **Panics specifically:** there is currently no panic recovery visible in
  the full 49-line `run()` body read at cmd/selftracked/main.go:22-49 —
  `recover()` is the natural single interception point to add there;
  adding one is itself new scope for the future story, not present today.
  UNVERIFIED beyond that read whether any deeper call path recovers panics
  — would need a repo-wide grep for `recover()`, not run in this pass since
  it's implementation, not research.

---

## 5. Existing hooks in the code

- **Central dispatcher — the natural counter-increment point.** Every
  invocation passes through one function, confirmed by reading it in full:
  internal/cli/dispatch.go:63, `func dispatch(r *Registry, e *Env, args
  []string) error`, which resolves the verb (resolveVerb), subcommand
  (resolveSub), positionals, and flags, runs the version gate
  (`versionGate(e, verb.Name)`, ~line 85), then calls `runSub` at line 96,
  which calls `sub.Run(e, pos, fs)` at internal/cli/dispatch.go:102. A
  counter increment keyed on (verb.Name, sub.Name) fits cleanly right
  before or after that `sub.Run` call — it already has the fully-resolved
  verb/sub identity and the flag set (`fs *flag.FlagSet`, from which flag
  *names* — via `fs.Visit`, not values — are cheaply enumerable). The outer
  `cli.Run` (internal/cli/dispatch.go:39-53) is the second candidate point
  — it already classifies every returned error into an exit code via
  `classify(err)` (internal/cli/exitmap.go:32), exactly the error-class
  signal §2 wants, with no new classification logic needed.
- **main.go's `run()`** (cmd/selftracked/main.go:22-49, read in full) is one
  frame above `cli.Run` and registers the closed verb catalogue (`catalog
  := append(base, verb.Verbs()...)`, lines 32-35) — this is where
  OS/arch/Go-version-level context (not per-invocation) would be gathered
  once, and where a panic-recovery wrapper would sit if added, since it is
  the outermost frame before `os.Exit`.
- **Does the `events` table already record verb executions? Partially, and
  only mutations — confirmed by reading the DDL directly**
  (internal/schema/ddl.sql:196-227): `events` is an append-only audit table
  with columns `seq, at, entity, event, detail`, where `event` is
  constrained by a CHECK to a closed set of mutation kinds only:
  `'create','edit','set-status','reopen','park','unpark','rel','link',
  'unlink','archive','unarchive','story','worklog','criteria','epic',
  'paths','config','import','gate-skip'`. This is a write-audit trail, not
  a verb-invocation log: it has **no rows for read verbs** — `prime`,
  `list`, `show`, `log`, `ready`, `stale`, `verify`, `rel tree`,
  `rel cycles`, `epic list`, `epic show`, `paths ls`, `config ls` never
  reach it (matches the exact same read-verb list .claude/rules/selftracked.md
  enumerates) — and it carries no flag names, no latency, no error/exit-code
  information, and its `detail` column is explicitly documented
  (ddl.sql:212-226) to hold *bounded human-readable prose* (status notes,
  block/unblock reasons, edited-field diffs) — i.e. `detail` is exactly the
  kind of content §3 says telemetry must never capture, so `events` cannot
  be reused as-is; a naive "derive telemetry from events" approach would
  either under-count (missing every read verb, which are most of what an
  exploring agent runs) or over-expose (surfacing `detail` prose) unless a
  new, disjoint counter store is built instead. **Conclusion: `events` is
  not a viable derived source for verb-usage telemetry as it stands** — it
  answers "what changed and why," telemetry needs "what ran, how often, how
  it failed," and those are different tables with different retention/
  privacy needs. A future design could still cross-reference the
  mutation-kind subset of telemetry counts against `events` counts as an
  internal consistency check, but that is a nice-to-have, not a reason to
  skip building the counter store.

---

## Proposed metric catalogue

| Metric | Question answered | Source of truth | Sensitivity | Cost |
|---|---|---|---|---|
| Per-verb/subcommand invocation count | Which of the closed verb set actually gets used | New counter at `dispatch()`, internal/cli/dispatch.go:63 | Safe | Cheap |
| Per-flag-name count, keyed by verb | Which flags are load-bearing vs. dead | New counter, flag names via `fs.Visit` in dispatch.go | Safe | Cheap |
| Verb-sequence bigrams within a session | Does the agent follow the documented working loop (PROMPT.md:45) | New counter, session-scoped state | Safe (verb names only) | Moderate |
| `--help` invocations per verb | Doc-adequacy signal (agent had to ask) | `isHelpToken` path, dispatch.go:60-61 | Safe | Cheap |
| Error-class counts (usage/refusal/infra, by CodedError.Code) | Which failures agents actually hit; usage errors = doc gaps | `classify()`, internal/cli/exitmap.go:32 | Safe (fixed code vocabulary only, never err.Error()) | Cheap |
| Latency per verb (p50/p95) | Validates spec's own scaling assumptions (R12 index rationale, ddl.sql:208) | Wrap `runSub`, internal/cli/dispatch.go:96 | Safe | Cheap |
| DB size / row counts / dump size | Real-world scale vs. pilot assumptions | Existing dump/verify machinery, counts only | Safe if counts-only | Cheap |
| `verify` rule-hit counts (R1, R8, R12, …) | Which guardrails fire in practice vs. never | internal/verify package | Safe (rule IDs are code) | Cheap |
| `dump_divergence` occurrences | Frequency of the documented §8.4 friction point | Divergence check run per write verb (dispatch.go:85 region) | Safe | Cheap |
| `SELFTRACKED_SKIP` bypass count | How often the commit gate is routed around | internal/verb/gate.go:18,128-130 | Safe (boolean count) | Cheap |
| Hook vs. direct-call ratio | How much traffic is git-hook-driven | Needs new SELFTRACKED_CALLER env var set by the scaffolded hook script (internal/scaffold) — not implemented today | Safe (enum) | Cheap once added |
| Agent vs. human caller | Usage split for the tool's actual primary audience | CLAUDECODE env var (confirmed, code.claude.com/docs/en/env-vars) + isatty(stdout) fallback | Safe (boolean) | Cheap |
| OS / arch / Go version | Platform support prioritization | runtime.GOOS/GOARCH/Version() | Safe | Cheap |
| Redacted panic/error report bundle | "Report this" UX for bug reports | New capture at main.go outer frame (cmd/selftracked/main.go:22) — no recovery present today | Sensitive unless strictly redacted per §4 | Moderate (needs redaction discipline built first) |
| Session-correlation id | Whether a burst of counts belongs to one agent run | No reliable env var exists (CLAUDE_SESSION_ID unconfirmed/unexposed, §2); would need a locally-generated, never-uploaded id | Sensitive if ever exported raw — must stay local-only | Moderate |

## Design constraints

1. **Local collection may default on; nothing may transmit automatically** —
   matches the owner's stated non-negotiable and the Go-telemetry precedent
   (local vs. upload are separate switches; only local defaults on).
2. **Telemetry storage must not live inside the git-tracked
   `.selftracked/dump.sql`** — every command would dirty the deterministic
   dump and defeat the divergence-detection model (§3); use a sibling
   untracked file under `.selftracked/` or, preferably, an XDG per-user
   state directory for cross-project aggregation.
3. **Only fixed, closed-vocabulary fields are ever captured**: verb names,
   subcommand names, flag *names*, CodedError.Code strings, rule IDs, exit
   codes, counts, durations, OS/arch/version. Never: titles, notes, goals,
   DoD, criteria text, slugs, paths, raw error messages, repo/project names,
   usernames.
4. **Honor `DO_NOT_TRACK`** (any non-empty, non-"0" value) at zero marginal
   cost, per the widely-adopted convention already used by `gh`;
   additionally offer a SELFTRACKED_NO_TELEMETRY-style override, naming
   modelled on Claude Code's own DISABLE_TELEMETRY.
5. **Any identifier requires the existing per-install salt**
   (.selftracked/instance.salt, confirmed present) via HMAC, never a raw
   machine id, raw session id, or the salt itself.
6. **Export, not upload, is the default reporting path**: a `telemetry
   export`-style verb producing redacted JSON for manual pasting into an
   issue is sufficient to meet "a user can report [errors]" without building
   any network transmission at all — this alone may satisfy the owner's
   stated goal without ever needing an opt-in upload leg.
7. **The `events` table is not a substitute data source** — it is a
   mutation-only audit trail with prose in `detail`; a disjoint counter
   store is required (§5).
8. **A panic-recovery point does not currently exist** in `run()`
   (cmd/selftracked/main.go:22-49) — adding one is itself new scope for
   whichever future story implements this, not a pre-existing hook to reuse.
