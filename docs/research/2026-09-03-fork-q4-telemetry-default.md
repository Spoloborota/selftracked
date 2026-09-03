<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# Research: Q4 — telemetry DEFAULT for `strk`

Generated: 2026-09-03 (`date`)
Scope: research only, read-only against the repository. Builds on
`docs/research/2026-09-03-usage-telemetry-precedents.md` (Precedents §1,
Design constraints) without repeating its content. No proposal, no code, no
tracker change.

Options under evaluation, as framed by the question:
- **(i)** local counters ON by default, transmission never automatic, export
  by explicit verb only — "Go-toolchain model minus the upload leg."
- **(ii)** fully opt-in — nothing recorded until `strk telemetry on`.
- **(iii)** local ON + opt-in upload to an owner-run collection endpoint —
  "full Go model."

---

## 1. Norms and rules

### `DO_NOT_TRACK` / consoledonottrack.com convention [checked, via donottrack.sh — consoledonottrack.com itself resolved to an unrelated pet-care page on fetch, treat as a dead/squatted domain, not a source]
- Core ask, quoted from the fetched page: tools must "disable all tracking"
  when `DO_NOT_TRACK=1` is set, honored "alongside your existing opt-out
  mechanisms," covering "Ad tracking," "Usage reporting," "Telemetry,"
  "Crash reporting," or any "Non-essential-to-functionality requests to the
  creator of the software or third-party."
- Its own recommended best practice, quoted: **"Consider making telemetry
  opt-in rather than opt-out."** This is the convention's own stated
  preference, not just a floor — it does not merely ask for an escape hatch,
  it names opt-in as the better default.
- Read against the three options: `DO_NOT_TRACK` support is a zero-cost
  add-on to *any* of (i)/(ii)/(iii) (already flagged as such in the base
  findings). The convention's own preference-ranking favors (ii) over (i)
  for anything that leaves the machine, but (i) has no "transmission" for
  `DO_NOT_TRACK` to gate in the first place — the convention's concern
  (silent reporting to the tool's creator) doesn't apply to a counter that
  never leaves disk. So the convention argues against (iii)'s upload-by-
  default framing and is silent/inapplicable to (i)'s local-only leg.

### Go telemetry opt-in resolution [checked]
Source: go.dev/blog/gotelemetry [checked, fetched], corroborated by
devclass.com 2024-08-14 [checked, search] and research.swtch.com/telemetry-
opt-in (Cox's own account, found via search, not separately fetched — cite
as secondary).

> "many users raised concerns in a lengthy public discussion, and the design
> was ultimately changed to require explicit user consent for remote
> uploading." (go.dev/blog/gotelemetry, as fetched)

- devclass.com headline captures the outcome precisely: "Go 1.23 released
  with telemetry uploaded to Google – but opt-in after developer feedback."
- Cox's own posts (secondary, via search) frame the tension directly: an
  opt-in-only regime "ensures low adoption" and reduces data value "to the
  point it would be of little value" — the Go team's own argument for why
  they *wanted* opt-out — but they reversed after backlash anyway. This is
  the load-bearing precedent for Q4: the team that most wanted opt-out
  data quality still capitulated to opt-in for the leg that leaves the
  machine, while keeping *local* collection on by default (`go telemetry
  local` is the shipped default, per the base findings §1) — i.e. the
  final shape Go landed on IS (i)+optional-(iii), matching almost exactly
  what this question's option (i) already assumes as its floor and (iii)
  as the extension.

### Adoption/yield numbers for the opt-in upload leg [checked, go.dev/blog/gotelemetry fetched directly]
- gopls upload-enabled users, October 2023: "around 100 users."
- After VS Code Go started *prompting* users (not just offering the option):
  "the prompt has rolled out to 5% of VS Code Go users, and the telemetry
  sample has grown to around 1800 weekly participants."
- Search-derived (secondary, not independently fetched against primary
  text — mark UNVERIFIED as exact figures) target/expectation numbers: the
  Go team said they'd be "happy" with 10% opt-in and "thrilled" with 20%,
  and estimated roughly 16,000 participants would be needed for
  statistically significant measurements at their desired granularity.
- Reading: even Go's straight *opt-in* rate without a prompt was near-zero
  in absolute terms (~100 users out of a userbase in the hundreds of
  thousands+); a UI *prompt* was necessary to reach even ~1800. This is the
  single most important number for Q4 — see §3.

### Homebrew [reused from base findings, not re-fetched this pass]
Base findings already establish: opt-out default, InfluxDB/formerly GA
backend, 365-day retention, `HOMEBREW_NO_ANALYTICS=1` to disable. No new
fetch needed here; not directly relevant to the "voluntary export" framing
since Homebrew's collection is automatic-by-default, not export-based.

### GDPR/ePrivacy angle for purely local, never-transmitted counters
- GDPR's own definition (Art. 4(1), gdpr-info.eu, found via search — not
  independently fetched this pass, standard well-established text):
  "personal data" means information "relating to an identified or
  identifiable natural person." Recital 26 explicitly excludes "anonymous
  information... which does not relate to an identified or identifiable
  natural person" from the Regulation's principles entirely.
- On whether local-only, non-transmitted counters constitute "processing"
  reachable by GDPR at all: **UNVERIFIED beyond a general, secondary
  characterization** — a ScienceDirect abstract on device-manufacturer
  controllership (found via search, not fetched in full — paywalled)
  states "the current understanding of 'controllership' in the GDPR
  typically excludes device manufacturers from this role where processing
  of personal data occurs locally only, i.e. on the device without any
  access to the data by the manufacturer," while immediately qualifying
  that manufacturers "may often have sufficient influence on the
  processing to be deemed 'controllers'" even for on-device-only data —
  i.e. the academic literature itself treats this as unsettled/context-
  dependent, not a clean exemption. **Mark this whole sub-point UNVERIFIED
  / opinion-grade**, not a settled legal conclusion — it would need an
  actual GDPR lawyer's read for this project's specific shape (a CLI whose
  vendor never receives the data at all, unlike a device manufacturer who
  designed the local processing and could reach it via updates).
- Independent of controllership: `strk`'s own counters, per the base
  findings' closed-vocabulary constraint (verb/flag names, exit-code
  classes, durations, OS/arch), do not "relate to an identified or
  identifiable natural person" on their face — there is no name, no email,
  no stable cross-session ID unless a salted HMAC identifier is
  deliberately added (base findings §3, `instance.salt`). If no such ID is
  ever exported, the data plausibly never becomes personal data under
  Recital 26 even setting controllership aside. This narrower point is a
  reasoned inference from the definition text itself, not from case law —
  still mark UNVERIFIED as applied law, not as reading of the primary text.
- Practical bottom line for Q4: whichever option is chosen, GDPR risk is a
  function of what ever crosses the wire, not of what sits in a local
  file. (i) and (ii) present effectively zero GDPR surface by design
  (nothing transmitted). (iii) reopens the question the moment upload is
  opted in — the export/upload payload is exactly where the base
  findings' redaction discipline (§4, closed vocabulary) becomes the
  actual compliance boundary, not the local storage.

### Debian "phoning home" policy [checked via search, not a single canonical policy document — synthesized from Debian Wiki PrivacyIssues + HN discussion of Debian's general posture]
- No single formal "telemetry policy" document was located as a discrete,
  citable page (UNVERIFIED that one exists as a standalone policy distinct
  from general practice) — what's confirmed: Debian's practical norm is to
  **patch out** phone-home/telemetry behavior in packaged software when it
  connects to external services by default (examples surfaced: `cura`,
  `azure-cli`'s default "anonymous" telemetry, `glances`' public-IP
  lookups). The Debian Wiki's `PrivacyIssues` page exists specifically to
  track such cases across the distro.
- Reading for Q4: Debian's norm targets exactly (iii)'s upload leg when it
  is default-on or silent, not local-only counters. A `strk` build that
  ships with (i) (local only, no network code path at all in the default
  binary) is the shape least likely to draw a Debian patch; (iii) is the
  shape most likely to, *unless* the upload leg is opt-in and clearly
  disableable — which is exactly the qualification the Go team converged
  on after backlash (§1 above).

### Fedora 2023 telemetry proposal outcome [checked, fedoraproject.org/wiki/Changes/Telemetry fetched directly]
- Quoted status line from the wiki page as fetched: **"This change proposal
  was withdrawn and has been obsoleted by a newer version (Changes/
  Metrics)."**
- Search-derived context (secondary, corroborating, not independently
  fetched in full) on why: the original design had the telemetry toggle in
  `gnome-initial-setup` default to "on," and backlash was severe enough
  that "the toggle switch... [received] approximately as much feedback as
  all other aspects of the change proposal combined"; users called the
  opt-out-by-default toggle placement a "dark pattern." The proposal owner
  then floated a "suggested opt-in" compromise before the proposal was
  ultimately withdrawn outright (per the wiki's own status line).
- Reading for Q4: this is the sharpest cautionary precedent found for
  *any* opt-out-by-default toggle presented to a human during a setup
  flow — directly relevant if `strk`'s adoption flow (a first-run prompt)
  were to default a visible toggle to "on." It is less directly a verdict
  on (i), since (i) has no user-facing toggle at all in its baseline form
  (nothing to opt out of because nothing transmits) — but it is a strong
  argument against ever defaulting an *upload* toggle to on, reinforcing
  the Go outcome.

---

## 2. The agent-caller twist

### Who consents, and where
The tool's own base findings already establish the mechanism: the caller is
normally an AI agent, and Claude Code sets `CLAUDECODE=1` in every
subprocess (confirmed in base findings §2, code.claude.com/docs/en/env-vars).
An agent cannot meaningfully consent on a human's behalf to a policy that
governs the human's repository. Two candidate consent points:

- **Adoption flow** (a question with a default, asked once when a repo
  first sets up `strk`) — the natural point, because it is the one moment
  a human (not the agent) is plausibly present and driving the interaction
  (`strk init` or equivalent, run by the owner setting up the project, not
  by an agent mid-session). This matches how the base findings frame the
  `telemetry` verb family as adoption-adjacent tooling.
- **First run** — weaker, because "first run" in this project's actual
  usage pattern is very likely to *be* an agent's first invocation inside
  a Claude Code session, not a human sitting at a prompt to answer a
  yes/no. A first-run interactive prompt is also exactly the Fedora
  anti-pattern (§1) if it defaults to "on" and the caller (an agent) can't
  meaningfully read and decide on a toggle the way a human would.

Given the tool's actual caller profile, **the adoption flow is the only
consent point that reliably has a human present**; a first-run prompt
answered by an agent is not consent, it is a default silently accepted by
a party that cannot dissent.

### How other agent-facing tools handle it
- **`gh` CLI** [checked, docs.github.com/en/github-cli/github-cli/github-
  cli-telemetry fetched directly]: telemetry is **on by default**
  ("pseudonymous usage telemetry... command invocation" events: command,
  flags, OS, arch, version; agent/skill context adds `skill_names`,
  `skill_owner`, `skill_repo`, per the base findings' fuller field list).
  Opt-out via `GH_TELEMETRY=false`, `DO_NOT_TRACK=true` (env wins over
  config), or `gh config set telemetry disabled`. This is `gh`'s answer to
  "who consents when the caller may be an agent": nobody consents up
  front, an omnipresent kill-switch exists, and the tool explicitly
  instruments *agent identity* (not just command names) as a first-class
  field precisely because agentic callers are now common — a design
  choice that assumes network egress is already normal for `gh` (it talks
  to github.com anyway), which does not hold for `strk`.
- **Claude Code itself** [checked via search of multiple GitHub issues +
  gist, not a single fetched canonical doc page — treat field-level
  detail as UNVERIFIED against primary docs, the overall shape as
  corroborated by multiple independent sources]: `DISABLE_TELEMETRY`
  disables telemetry specifically, with a documented side effect: it also
  stops fetching remote feature-gate config, so disabling telemetry
  changes other runtime defaults — a coupling worth avoiding in `strk`'s
  own design. `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC` is the broader
  kill-switch, described as minimizing "all non-essential network traffic
  and background services in a single setting" — bundling telemetry with
  auto-update, error reporting, `/feedback`, release-notes fetches, and
  availability checks. Multiple open GitHub issues (#53899, #58383,
  #73320) document that this bundling causes unwanted side effects
  (blocking security updates, blocking unrelated features) — a concrete,
  citable cautionary example of over-bundling a kill-switch: **`strk`'s
  own telemetry opt-out should not be wired to disable unrelated
  functionality**, learned directly from Claude Code's own issue tracker,
  not just precedent-by-analogy.

---

## 3. Value vs. default — does (i) actually yield the owner's goal?

The owner's stated goal (per the base findings' framing) is "which verbs
are used across projects" — i.e., aggregate, cross-repository usage
shape. Test each option against that goal, not against privacy purity
alone:

- **(ii) fully opt-in, nothing recorded by default:** yields essentially
  zero data for the owner's cross-project question unless every adopting
  repo owner separately runs `strk telemetry on`. No precedent surveyed
  shows a bare opt-in-to-collect (not even to upload) regime succeeding at
  scale; Go's own experience is opt-in specifically for *upload*, with
  local *collection* on by default — nobody in the precedent set runs a
  design where local collection itself defaults off and still gets
  meaningful data.
- **(i) local ON by default, export is a manual, explicit act:** collection
  itself is comprehensive (every install accumulates real counters), but
  the owner's question spans *projects* — data that only ever exists on
  each contributor's own disk, never voluntarily exported, tells the owner
  nothing unless someone pastes an export into an issue. Go's own numbers
  are the direct evidence here: even with local collection on by default
  for a userbase of hundreds of thousands, only ~100 users had opted in to
  the (separate, opt-in) *upload* leg by October 2023, rising to ~1800
  only after the tool started **actively prompting** users in VS Code —
  an order of magnitude below the ~16,000 the team judged necessary for
  statistically meaningful measurement. Applied to `strk`: if "export and
  paste into an issue" is the only path from local counters to the
  owner's eyes, and nothing prompts for it, the realistic voluntary-export
  rate is low-to-negligible — Go's number is the closest available data
  point and it was a low single-digit percent of the *opt-in-to-upload*
  population, itself already a subset of a much larger installed base,
  with **no prompting**, and even *with* prompting stayed roughly two
  orders of magnitude below what they wanted for solid inference. `strk`'s
  userbase is orders of magnitude smaller (a small-crew, per-repository
  tool, not a mass-market toolchain) — a design that requires the same
  manual, unprompted step should be expected to yield even less in
  absolute count, though the *relative* rate among a small, engaged crew
  of owner-adjacent projects could plausibly be higher than Go's general
  public — this is a reasoned extrapolation, not directly evidenced, mark
  as inference.
- **(iii) local ON + opt-in upload to an owner-run endpoint:** is the only
  option of the three that gives the owner data *without* relying on each
  contributor remembering to manually export-and-paste — the collection
  step ("opt in once, then it just happens") removes the recurring
  friction that Go's own numbers show suppresses participation. This is
  the direct, evidenced argument for (iii) over (i) if the actual goal is
  "an aggregate answer across many projects with reasonably low effort,"
  as opposed to "an audit trail available on request." It also reopens a
  concrete cost (§4 below: someone runs and maintains the endpoint), and a
  reputational one (see the options table).

**The honest yield ranking for the owner's stated goal, in order:**
(iii) > (i) > (ii), and the gap between (i) and (iii) is not small — it is
the exact gap Go's own team observed and is why they still keep an
opt-in *upload* mechanism at all rather than relying on manual export.

---

## 4. Storage location consequences, per option, in THIS project

This section reconfirms and extends the base findings' §3 storage analysis
(`.selftracked/dump.sql` byte-identity conflict, XDG recommendation) with
the specific grep the question asks for.

### Grep for "hooks", "salt", "instance" in internal/verify and internal/dump [checked]
Ran `grep -rn -i -E "hooks|salt|instance" internal/verify internal/dump`.
Findings:
- **"salt" — zero hits** in either package. No verify rule or dump
  serializer references `instance.salt` at all; whatever uses the salt
  (unconfirmed, out of this grep's scope) is elsewhere.
- **"instance" — hits are structural, not file-enumerating**:
  `internal/dump/verb.go:22` and `internal/verify/verify.go:26` both
  define `instanceDir = ".selftracked"` as a directory-name constant, not
  a file allowlist. `internal/verify/verb.go:44,52` call into an
  `internal/instance` package for a not-found error path. None of these
  read or enumerate the directory's file *contents* against a closed
  list.
- **"hooks" — the only rule that inspects files inside `.selftracked/` by
  name is R11** (`internal/verify/r11.go`), and it is scoped narrowly: it
  checks only `.selftracked/hooks/pre-commit` and
  `.selftracked/hooks/post-commit` — whether git's effective hooks
  directory (`core.hooksPath`, or the default `.git/hooks`) chains those
  two specific files (`internal/verify/r11.go:14` "hookNames are the two
  hooks §9 chains," `r11.go:69-79`). R11 does not enumerate or validate
  the full contents of `.selftracked/` — it looks for exactly two named
  files inside a `hooks/` subdirectory and nothing else.
- **Conclusion for the storage question:** no rule in `internal/verify` or
  `internal/dump` enumerates or flags "any file present under
  `.selftracked/` that it doesn't recognize." A new, untracked telemetry
  file placed as a sibling inside `.selftracked/` (option (i)'s
  in-place-but-untracked variant, distinct from the base findings'
  preferred XDG location) would not trip R11 (wrong subdirectory,
  `hooks/` only) or any dump-serialization rule (the dump serializer only
  emits DB-table content, per the base findings' schema.go citation, not
  a directory listing). This *confirms* the base findings' own read: the
  dump-divergence conflict is specific to putting counters **inside the
  serialized DB/dump**, not to placing an extra untracked file next to
  `dump.sql`. It does not change the base findings' recommendation
  (prefer XDG per-user state dir for cross-project aggregation) — it only
  confirms that the alternative in-repo-but-untracked placement is at
  least not mechanically flagged by existing verify rules, i.e. both
  non-dump storage choices are equally safe from `verify`'s perspective,
  the XDG choice is preferred for the *aggregation* reason already given,
  not because the in-repo option is unsafe.

### Interaction with the git pre-commit hook's timing
The base findings already confirm the hook script invokes the `strk`
binary during commit (internal/scaffold package). A counter write on every
hook-invoked verb call means:
- **For any option (i/ii/iii):** if collection is on, the pre-commit hook's
  invocation of `strk gate` (or whichever verb the hook calls) would itself
  increment a counter and, if XDG-located, write to a path outside the
  repository entirely — this has **zero interaction with commit timing or
  atomicity**, since it's a write to an unrelated file on a different
  filesystem location than anything git stages. No rule found (per the
  grep above) treats an XDG write as relevant to the commit at all.
- **If instead placed inside `.selftracked/` as an untracked sibling**
  (the alternative this section was asked to check): same conclusion — an
  untracked file is invisible to `git commit` regardless of when it's
  written, so there is no ordering hazard with the commit itself.
- **The one real timing consideration, independent of storage location:**
  a counter write inside the hook-invoked call path adds I/O to the
  pre-commit critical path (every commit blocks briefly on it). This is a
  latency cost, not a correctness one, and applies equally to (i)/(ii)-
  when-on/(iii)-when-on; it is absent entirely under (ii)'s default-off
  state or when `DO_NOT_TRACK`/an equivalent is set. Not evidenced with a
  measured number in this pass — flagged as a design consideration, not
  quantified.

---

## 5. Export JSON shape and its redaction check

Reuses the base findings' closed-vocabulary constraint (Design constraint
3) directly; this section only restates what an export needs to satisfy
the owner's stated questions, plus the check that should gate it.

### Must contain (to answer "which verbs are used across projects")
- Verb + subcommand histogram (counts per (verb, sub) pair).
- Flag-name histogram, keyed by verb (names only, per base findings §2/§4).
- Error-code-class histogram (`CodedError.Code` fixed strings + exit-code
  class, per base findings §4, never `err.Error()`).
- `strk` version, Go version, OS/arch (`runtime.GOOS/GOARCH/Version()`).
- Time window covered by the export (start/end timestamps of the counting
  period, bucketed — e.g. by week, mirroring Go's own weekly-aggregation
  privacy mechanism per base findings §1).
- Optionally, per base findings §3's anonymization section: a salted HMAC
  install identifier, only if cross-export correlation is a deliberate
  design goal — and even then, k-anonymity suppression (base findings §3,
  "any bucket with a count below a small threshold... suppressed or
  rounded") applied at export time so a rare verb combination doesn't
  fingerprint one project.

### Must NOT contain
Direct restatement of base findings §3's list, because this is exactly
where an export could leak if built carelessly: task/story/epic titles,
notes, goals, DoD, criteria text; absolute paths, `paths ls`/`paths set`
roots, filenames; slugs; repo/project names, hostnames, usernames, machine
names; raw error messages (`err.Error()`); any argument *value* (only
verb/flag *names* survive); a session-correlation id that could be
uploaded raw (base findings' explicit warning — local-only is fine, never
exported raw).

### Proposed redaction check
A test asserting the export function's output, when walked field-by-field
(e.g. by unmarshalling into `map[string]any` and recursively walking every
key), contains **only** keys drawn from a closed, hardcoded allowlist
(`verb`, `sub`, `flag_names[]`, `error_code`, `exit_class`, `count`,
`version`, `go_version`, `os`, `arch`, `week_start`, `week_end`, and
optionally `install_id_hmac`) — any key outside that set fails the test.
This mirrors the base findings' description of the `clip`/`tokenClip`
discipline (internal/cli/dispatch.go:11-29) generalized from "bound what's
included" to "assert nothing exists outside the vocabulary" — a stronger,
allowlist-based check rather than a denylist of known-bad fields, which is
the right shape here because a denylist only catches leaks someone already
thought of, while an allowlist catches every leak by construction
(anything not explicitly permitted fails closed). This is a design
recommendation for whichever future story implements the `telemetry
export` verb — not implemented, not proposed as code here.

---

## Options table

| | (i) local ON, no upload leg | (ii) fully opt-in (nothing by default) | (iii) local ON + opt-in upload |
|---|---|---|---|
| **Norm compliance** (DO_NOT_TRACK, Debian, Fedora precedent) | Full: nothing to opt out of at the point that matters (no transmission); DO_NOT_TRACK still worth honoring for the local leg at zero cost | Full, and closest to the consoledonottrack.com convention's own stated preference ("consider making telemetry opt-in") | Compliant only if the upload leg mirrors Go's post-backlash design exactly (opt-in, not opt-out, with a clear kill-switch) — the shape Fedora's withdrawn proposal and Debian's patch-out norm both argue against getting wrong |
| **Consent point** | Adoption flow, informational only ("local counters are on; nothing leaves your machine") — low stakes because there's nothing to consent to leaving | Adoption flow or later, genuine opt-in decision, but as shown in §3 realistically means most projects never turn it on | Two consent points needed: adoption flow (local collection) + a second explicit act (upload), matching Go's two-tier `local`/`on` modes — more surface to explain, but each act is honest about what it does |
| **Data yield for the owner's cross-project goal** | Low-to-negligible in practice (§3): depends on manual export+paste, which Go's own numbers show is a low-single-digit-percent behavior even in a much larger, more mature ecosystem | Near zero: most projects never opt in to collection at all | Highest: removes the recurring manual-export friction that suppresses (i)'s yield; the only option structurally capable of the owner's stated goal without relying on voluntary manual action per project |
| **Implementation cost** | Lowest of the three that collect anything: counter store + dispatcher hook + export verb (base findings §5); no network code at all | Lowest overall (same as (i) minus needing collection on by default — arguably even simpler, since nothing runs until explicitly turned on), but the "telemetry on" verb still needs building | Highest: everything in (i), plus an upload transport, plus **an endpoint the owner runs and maintains** (out of `strk`'s own scope — infra, uptime, its own privacy/security posture, its own redaction guarantee on receipt) |
| **Risk to local-first reputation** | Lowest: matches the project's own stated non-negotiable ("nothing may phone home silently," base findings §3) exactly, no network path exists to misuse or be criticized for | Lowest, arguably tied with (i) — the most conservative option, hardest to criticize on privacy grounds, but see the Design constraint 6 framing: base findings already argue an export-only model may fully satisfy the "report an error" use case, so (ii)'s conservatism buys little beyond (i)'s | Highest exposure: an owner-run collection endpoint is exactly the shape that drew Homebrew, Next.js, and `gh` public criticism when done opt-out (§1, base findings), and even opt-in versions (Go) took public backlash before landing there — `strk` would inherit that risk profile the moment the endpoint exists, regardless of default |

---

## Does the question dissolve?

**No — this is a genuine, owner-level trade-off, not a forced or dissolved
choice.** The research narrows it but does not answer it:

- (ii) is dominated by (i) on every axis except a marginal norm-compliance
  purity gain that's hard to distinguish in practice (§1's own convention
  text treats "opt-in" as a *preference*, not a hard requirement, and (i)'s
  local-only shape already satisfies the convention's actual concern —
  silent transmission — since nothing transmits). Given that base findings'
  Design constraint 6 already argues export alone may satisfy the "report
  an error" goal, (ii) does not clearly buy anything (i) doesn't already
  provide, while costing real data yield. **(ii) is very likely off the
  table on the evidence gathered**, though this is a judgment call, not a
  proof — a stricter reading of the convention's "consider opt-in"
  language could still favor (ii) on principle grounds (Cargo's rustc
  precedent, base findings §1, goes further still — no network capability
  at all, which is closer to (ii)/(i) in spirit than to (iii)).
- The real fork is **(i) vs. (iii)**, and it is squarely a value trade-off
  between the owner's stated goal (real cross-project usage data, which
  §3's evidence says (i) alone likely under-delivers on) and the
  project's stated non-negotiable plus its exposure to the exact public
  criticism pattern every opt-out or endpoint-having tool in the
  precedent set has drawn. That decision is the owner's, not something
  this research can resolve — it turns on how much the owner actually
  wants the aggregate data now versus how much weight to give the
  reputational and maintenance cost of running collection infrastructure
  for a currently small, per-repository tool.

## Remaining trade-off, stated plainly

If the owner's goal is best served by (iii)'s data yield, the honest
opening position (mirroring Go's own final shape and Cargo's stated
caution about dev-tool network access as itself a risk) is: **ship (i)
first, unconditionally** — it is strictly cheaper, carries the least
reputational risk, and is a superset every other option needs anyway —
**and treat (iii)'s upload leg as a separate, later decision**, made only
once there is a concrete owner-run endpoint design (who operates it, its
own retention/security posture, its own redaction guarantee on receipt)
to evaluate on its own merits, rather than deciding the upload leg's
existence today as part of Q4's default question. This mirrors exactly
how Go itself phased the two decisions and is the one place in this
research where precedent converges cleanly rather than merely informing a
value call.
