<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# Research: dev-tool analytics practice — measuring whether `strk` is used AS DESIGNED

Generated: 2026-09-03T08:47:04Z (`date -u`)
Scope: research only; read-only against the repository. Companion to
`2026-09-03-usage-telemetry-precedents.md` (precedents: Go telemetry, Homebrew, `gh`,
Next.js, dotnet; metric catalogue) and `2026-09-03-fork-q4-telemetry-default.md` — those are
NOT repeated here. This document answers a different question: not *what may
be collected and how*, but *what analysis turns collected signal into an
answer to "does the agent understand the tool"*.

Provenance convention: every claim below is either backed by a URL fetched in
this pass (marked with the source inline) or explicitly marked UNVERIFIED.

---

## 1. Product-analytics vocabulary, applied to a developer CLI

### 1.1 Activation / time-to-first-value (TTFV)

Amplitude's definition (amplitude.com/explore/analytics/time-to-value):
time-to-value "measures the elapsed time between when a user signs up and
when they experience meaningful benefit from your product", and the
distinction that matters here is completion vs. value:

> "A user who creates a project has activated, but a user who sees how that
> project solves their workflow has reached value — the first metric just
> measures completion, but the second one predicts retention."

**CLI translation.** "Signup" = first `strk` invocation in a repo (or `strk
init`). "Value" = the first *completed intended loop* — e.g. `prime` → pick a
story → `worklog` → `story done` with a gate recorded. TTFV is then measured
in *invocations and wall-clock minutes from first command to first completed
loop*, per repo, and the drop-off between the two is the activation funnel.
This is measurable entirely from a local invocation log; it needs no server.

### 1.2 Funnels and drop-off

PostHog (posthog.com/docs/product-analytics/funnels) frames funnels as: "For
every flow in your product, more people will start it than complete it
successfully", used to "understand where people are getting stuck during your
flow". For a single-owner CLI the *unit of the funnel is a session, not a
user* — the question is "of N agent sessions that ran `prime`, how many
reached `story done`?", and each stage that loses sessions is a candidate
prompt/doc defect.

### 1.3 Retention curves and cohorts by version

Standard retention (does a repo keep using the tool in week N after adoption)
is largely *meaningless at n≈1 owner* — see §5. What IS meaningful is the
**version cohort**: compare the same funnel/error rates for invocations
before and after a spec revision or PROMPT.md change. Every precedent
surveyed captures a version field for exactly this reason (`gh` sends
`version`; Go telemetry's counter filename embeds `[program]@[version]` —
both established in `2026-09-03-usage-telemetry-precedents.md`), and it is the only
cohorting axis a one-owner tool actually has.

### 1.4 "Aha moment"

UNVERIFIED as a formally defined term in the sources fetched (PostHog's funnel
page does not define it; Amplitude's TTFV page uses "reached value" instead).
Treat "aha moment" as informal vocabulary; use TTFV/activation, which are
defined.

### 1.5 Error-rate and rage-click equivalents for a CLI

Fullstory's frustration-signal taxonomy (help.fullstory.com, "Rage Clicks,
Error Clicks, Dead Clicks, and Thrashed Cursor") splits three distinct things
worth translating literally:

- **Rage click** — "clicking or tapping multiple times, rapidly, in the same
  area"; "a behavioral signal that tells you the user is stuck". *CLI
  equivalent:* **retry-after-error** — the same verb re-invoked within a
  short window after a non-zero exit, with a mutated flag set. Two or three
  in a row is the CLI's rage click.
- **Dead click** — a tap on a non-interactive element that does nothing.
  *CLI equivalent:* a command that exits 0 but changes no state and produces
  no output the agent then uses — e.g. a `list` with a filter that matches
  nothing, immediately followed by a differently-filtered `list`.
- **Error click** — a tap that triggers an error or a 404. *CLI equivalent:*
  the usage-error exit class (unknown flag, bad arity) — the purest
  documentation-gap signal.

The cited practical threshold — "any element with a rage click rate above
3–5% of sessions warrants investigation" (parallelhq/Fullstory-derived
guidance, secondary source) — is a web heuristic and should NOT be imported
as a number; it is cited only to show that a per-session rate, not an
absolute count, is the shape of the metric.

- **Help-after-error** is the CLI's own signal with no web analogue: `strk X
  --help` (or `strk help X`) invoked immediately *after* `strk X` failed
  means the written help did not pre-empt the mistake. This is the single
  highest-signal event for "is the command understandable".

### 1.6 Path analysis / sessionization

PostHog offers "Explore user paths" alongside funnels. For a CLI, a
**session** must be constructed (there is no login): the practical
definitions are (a) a bounded idle-gap heuristic over the local invocation
log, or (b) — far better for this project — an externally supplied session
id. Claude Code supplies one: hook payloads carry `session_id` (§2.3), which
sessionizes agent traffic exactly, with no heuristic.

### 1.7 What DORA and SPACE do and do not contribute

SPACE (Forsgren et al., 2021; five dimensions: Satisfaction and well-being,
Performance, Activity, Communication and collaboration, Efficiency and flow —
per getdx.com/blog/space-metrics and red-gate.com's summary) contributes one
usable idea and one warning:

- **Usable:** "performance should be evaluated based on outcomes rather than
  output" — i.e. count *completed intended loops*, not *invocations*. A
  spike in `strk list` calls is Activity, not Performance.
- **Warning:** SPACE is explicitly a multi-dimensional framework because
  single-dimension productivity measurement misleads; Forsgren's framing is
  that "measuring productivity by lines of code or speed can be misleading".
  The analogous trap here is treating verb-invocation counts as adoption.

**DORA does not apply.** Its four keys (deployment frequency, lead time,
change failure rate, MTTR) measure a *delivery pipeline's* throughput and
stability, not a tool's comprehensibility. There is no deploy in `strk`.
Cited here only to close the question the brief asked.

### 1.8 CLI usability research

The closest peer-reviewed work found is "Do Cloud Developers Prefer CLIs or
Web Consoles? CLIs Mostly, Though It Varies by Task" (arXiv 2209.07365),
which surveyed 60 cloud developers (IBM Hybrid Cloud research plus Kubernetes
`sig-cli` and `sig-usability`) plus a moderated 4-participant user study,
varying experience level, task type (CRUD / debugging / monitoring) and tool
modality. **UNVERIFIED beyond the abstract-level summary** — the full-text
findings were not fetched in this pass. Its transferable design lesson is
methodological, not statistical: *usability of a CLI is task-type dependent*,
so any "is `strk` understood" question should be asked per task class
(create/refine vs. execute vs. inspect), not tool-wide.

CNCF's own published material found in this pass is market-survey work
(adoption, demand for DX tooling), not CLI-usability instrumentation — not
useful here.

### 1.9 VS Code and JetBrains: what a mature client-side telemetry design defines

**VS Code** (code.visualstudio.com/docs/configure/telemetry) defines three
*categories*, not a flat event stream — crash reports, error telemetry
(unexpected errors that don't crash), and usage data — surfaced to the user
as a single `telemetry.telemetryLevel` ladder (`all` / `error` / `crash` /
`off`). Two mechanisms are directly worth copying:

- `Developer: Show Telemetry` — an output channel that shows event details
  as they are sent.
- `code --telemetry` — "running `code --telemetry > telemetry.json && code
  telemetry.json` will create a `telemetry.json` file in your current working
  directory and then open it in VS Code."

That second one is the *self-inspection report command* this project already
sketched as `telemetry export` in the companion research — VS Code confirms
the pattern is standard, not novel. The three-category split (crash / error /
usage) is a better privacy ladder than a single on/off switch, because the
owner's actual question ("is it understood?") lives almost entirely in the
*error* category, which is the cheapest and least sensitive tier.

**JetBrains FUS**: the design points confirmed are (a) collectors declare a
**data scheme** and may implement **custom validation rules**, registered
declaratively (`<statistics.counterUsagesCollector groupId="ID"
version="1"/>` in `plugin.xml`), (b) values failing validation are replaced
by **placeholders** rather than dropped or sent raw, and (c) events are
written to a **local file inspectable from the IDE system directory** before
any sharing. Sources: JetBrains Rider "Data Sharing" help page and
`FUCounterUsageLogger` in `JetBrains/intellij-community`.
The transferable design rule: **a telemetry event has a declared, versioned
schema, and anything not matching the schema becomes a placeholder** — which
is a stronger guarantee than "we only capture names, not values", because it
is enforced mechanically rather than by author discipline. UNVERIFIED: the
detailed FUS validation-rule taxonomy (enum/regexp/util rules) was not
fetched; only its existence is confirmed.

---

## 2. Analytics for AGENT-FACING tools (the genuinely new part)

### 2.1 Anthropic's own guidance: evaluate the tool, read the transcripts

anthropic.com/engineering/writing-tools-for-agents is the primary source and
it says two things that reshape this whole research:

1. **The metrics to collect around a tool are not usage counts.**
   > "we recommend collecting other metrics like the total runtime of
   > individual tool calls and tasks, the total number of tool calls, the
   > total token consumption, and tool errors."
2. **The primary instrument is transcript reading, not aggregation.**
   > "Observe where your agents get stumped or confused. Read through your
   > evaluation agents' reasoning and feedback (or CoT) to identify rough
   > edges."
   and, crucially,
   > "what agents omit in their feedback and responses can often be more
   > important than what they include."

It also states that tool *descriptions* are the highest-leverage surface —
"Even small refinements to tool descriptions can yield dramatic
improvements" (demonstrated on SWE-bench Verified) — with the authoring
heuristic "how you would describe your tool to a new hire" and "make it
explicit". For `strk`, "tool description" maps onto **`PROMPT.md`, the
`selftracked` skill text, and each verb's `--help`** — those are the three
artifacts the analytics must be able to indict.

### 2.2 Tool-call correctness metrics as the eval ecosystem defines them

- **promptfoo** (promptfoo.dev/docs/configuration/expected-outputs/) ships
  deterministic tool assertions: `is-valid-openai-function-call` (schema
  validity of the emitted call) and **`tool-call-f1`**, which "computes the
  F1 score comparing the set of tools called by the LLM against an expected
  set of tools", precision = "Of the tools called, how many were correct?",
  recall = "Of the expected tools, how many were called?", unordered set
  comparison, threshold default 1.0. It also has `finish-reason` assertions
  including a `tool_calls` reason.
  **Why this matters for `strk`:** `tool-call-f1`'s *recall* term is exactly
  the owner's "does the agent invent workarounds because it did not discover
  an existing flag" question, formalised — a low-recall run is one where the
  correct verb existed and was not reached.
- **MCP/tool-eval practice** (futureagi.com, glama.ai, DeepEval MCP docs,
  MCP-Bench arXiv 2508.20453 — all secondary/vendor sources, treat as
  practice-not-standard): the metric decomposition that recurs across them is
  **tool-call success rate split into (i) `function_name_match` — did it pick
  the right tool from the catalogue, (ii) `parameter_validation` — does the
  call pass JSON-schema validation, (iii) runtime success within a latency
  budget**. Vendor guidance quotes an "argument schema compliance should
  exceed 98%" target; that number is **UNVERIFIED as an industry standard**
  and should not be adopted as a threshold — the *decomposition* is the
  transferable part, the number is marketing.
- **LangSmith / Langfuse / Braintrust per-tool dashboards:** UNVERIFIED. The
  Langfuse page fetched (agent graphs) is visualization-only and explicitly
  "does not discuss metrics like tool call counts, error rates, latency per
  tool"; the LangSmith deep-link redirected and was not re-fetched. Do not
  cite these three for a specific metric list without a further pass.

### 2.3 Can the OWNER see how the agent calls `strk` without instrumenting the binary? — YES, two ways

This is the highest-value finding in this document.

**(a) Claude Code's OpenTelemetry export** (code.claude.com/docs/en/monitoring-usage).
Enabled by `CLAUDE_CODE_ENABLE_TELEMETRY=1` plus exporter selection; **the
exporters include `console`** (`OTEL_METRICS_EXPORTER=console`,
`OTEL_LOGS_EXPORTER=console`), so **no collector server is required** — this
can be a purely local stream. The event that answers the owner's question is
`claude_code.tool_result`, whose documented attributes are:

> `event.name`, `event.timestamp`, `event.sequence`, `tool_name`,
> `tool_use_id`, `success` ("true"/"false"), `duration_ms`, `error_type`
> (e.g. "Error:ENOENT", "ShellError"), `error` (gated by
> `OTEL_LOG_TOOL_DETAILS=1`), `decision_type`, `decision_source`,
> `tool_input_size_bytes`, `tool_result_size_bytes`, `mcp_server_scope`,
> `tool_parameters` (gated), `tool_input` (JSON-serialized tool arguments,
> truncated at ~4K; gated by `OTEL_LOG_TOOL_DETAILS=1`)

Companion events: `claude_code.tool_decision` (`tool_name`, `tool_use_id`,
`decision` = "accept"/"reject", `tool_source` = "builtin"/"mcp"/
"sdk_host_builtin_mcp", `source` = "config"/"hook"/"user_permanent"/
"user_temporary"/"user_abort"/"user_reject"), `claude_code.user_prompt`,
`claude_code.assistant_response`, `claude_code.api_request` /
`api_error` / `api_refusal`, `claude_code.permission_mode_changed`,
`claude_code.mcp_server_connection`.
Metrics (not events): `claude_code.session.count`, `.lines_of_code.count`,
`.pull_request.count`, `.commit.count`, `.cost.usage`, `.token.usage`,
`.code_edit_tool.decision`, `.active_time.total`.

**Correlation is documented and is what makes this analyzable:**
`prompt.id` (UUID v4) "links all events produced from a single user prompt" —
one `user_prompt`, zero or more `api_request`/`api_error`, zero or more
`tool_decision`/`tool_result`; `message.uuid` correlates to the persisted
transcript; `client_request_id` matches request to response across retries.
Standard attributes on every event include `session.id`, `app.version`,
`terminal.type`, `workspace.host_paths`.

**The catch, and it is decisive:** `strk` is invoked through the generic
`Bash` tool, so `tool_name` is `"Bash"` — the *verb actually run* lives only
in `tool_input`/`tool_parameters`, which are gated behind
`OTEL_LOG_TOOL_DETAILS=1`. That flag is documented as including "tool
parameters, names, **Bash commands**, skill names, MCP server/tool names".
So: **success/failure/duration per Bash call is available with zero content
exposure; identifying WHICH `strk` verb ran requires enabling
`OTEL_LOG_TOOL_DETAILS=1`, which also exposes every other Bash command's full
text**, including ones touching private paths. Also note `workspace.host_paths`
is a standard attribute on all events. For a local-only console/file export in
the owner's own repos this is acceptable; it must never point at a shared
collector. Privacy controls confirmed present: `OTEL_LOG_USER_PROMPTS`,
`OTEL_LOG_ASSISTANT_RESPONSES`, `OTEL_LOG_TOOL_DETAILS`,
`OTEL_LOG_TOOL_CONTENT`, `OTEL_LOG_RAW_API_BODIES`,
`CLAUDE_CODE_OTEL_CONTENT_MAX_LENGTH` (default 61440), and the
`OTEL_METRICS_INCLUDE_*` cardinality switches.

**(b) Claude Code hooks — the cheaper, sharper instrument**
(code.claude.com/docs/en/hooks). Hook events include `PreToolUse`,
`PostToolUse`, **`PostToolUseFailure`**, `PermissionRequest`,
`PermissionDenied`. Every hook payload carries `session_id`, `prompt_id`,
`transcript_path`, `cwd`, `permission_mode`, `hook_event_name`; tool events
add `tool_name`, `tool_input`, `tool_use_id`, and (`PostToolUse` /
`PostToolUseFailure`) `tool_response`. The documented example payload for a
`PreToolUse` on Bash contains `tool_input.command` verbatim.

A `PostToolUse` hook matched on `Bash`, filtering for commands beginning
`strk `, writes one JSONL line per invocation with: timestamp, `session_id`,
`prompt_id`, `cwd`, the argv, and the exit/`tool_response`. That is a
complete, owner-local event log — **no change to the `strk` binary at all**,
and `session_id`/`prompt_id` give free, exact sessionization (§1.6) and free
correlation back to the transcript via `transcript_path`. The separate
`PostToolUseFailure` event makes the error funnel a first-class stream rather
than something parsed out of stderr.

This is strictly better than in-binary telemetry for the owner's stated
question, because it captures the *agent-side* context (which prompt, which
session, what the agent did next) that the binary can never see. The binary
counter store answers "which verbs run"; the hook log answers "what the agent
was trying to do when it ran them".

---

## 3. "Used as intended": intended path vs. observed path

### 3.1 Conformance checking is the exact formalism for the owner's question

Process mining supplies the vocabulary (decisions.com/blog/what-is-conformance-checking,
formerly processmaker.com; corroborated by arXiv 2209.09712 and 2508.00738):

> Conformance checking: "A method of comparing the execution of a business
> process against a predefined set of conditions, such as a business process
> model or reference model."

- **Event log** — records of actual execution; events are grouped into
  **cases**, and all events of a case form a **trace**.
- **Fitness** — "the proportion of behavior in the event log possible
  according to the model"; expressed 0–1.
- The four de-facto quality dimensions are **fitness, precision,
  generalization, simplicity**.
- Stated purpose, verbatim-adjacent: conformance checking "identifies
  deviations between expected ('should-be') and actual ('as-is') process
  behavior, **detects workarounds** and inefficiencies".

**This is the owner's question stated in an established field's terms.**
`PROMPT.md`'s documented working loop IS the reference model; the hook JSONL
is the event log; a Claude Code `session_id` is the case id; the sequence of
`strk` verbs in that session is the trace; and "does the agent use the tool
as designed" is **trace fitness against the documented loop**.

Note the two-sided reading, which the four dimensions make explicit and which
is easy to get wrong: **low fitness can mean the agent is deviating, or it
can mean the documented model is wrong.** Precision (the model allowing
behavior never observed) is the complementary metric and is what identifies
**dead features** — a modelled path with zero traces.

### 3.2 Is there a lightweight CLI-scale version?

No off-the-shelf one was found; full process-mining tooling (alignment-based
conformance, Petri nets, PM4Py/Entropia) is disproportionate here. **What is
proportionate at CLI scale** — and is a straightforward reduction of the same
idea — is:

1. Write the intended loop as an ordered/partially-ordered list of verb
   classes (the model).
2. Per session, extract the verb sequence (the trace).
3. Compute a **token-level replay fitness**: fraction of observed verbs that
   the model permits at that point, plus counts of *skipped* model steps
   (model moves without a log move) and *inserted* verbs (log moves without a
   model move).
4. Report the top inserted-verb patterns — those are the **workarounds**.

Step 3 is a few dozen lines over the JSONL; it does not need a process-mining
library. UNVERIFIED: no published "conformance checking for CLI usage"
precedent was found in this pass — this is an application of the formalism,
not a citation of prior art.

### 3.3 Detecting workarounds and dark features

Three orthogonal detectors, each cheap:

- **Dead features = zero-count flags/verbs.** Homebrew's deprecation policy
  makes this operational and quotable (docs.brew.sh/Deprecating-Disabling-and-Removing):
  a formula qualifies for deprecation when "the formula has zero installs in
  the last 90 days"; a cask when "the cask has zero installs in the last 90
  days"; and for code/public APIs, when "the feature has zero or negligible
  usage based on analytics or repository search". Note the last clause: **the
  criterion is analytics OR repository search** — a fallback that matters at
  n≈1, where zero counts are weak evidence (§5).
- **Workarounds = high-frequency verb bigrams the model does not contain**,
  per §3.2 — e.g. the agent chaining two `list` calls plus a manual filter
  where a single documented flag exists. This is the signal the owner named,
  and it is the one that requires sequences, not counts.
- **Documentation gaps = failed lookups.** Doc-analytics practice treats
  zero-result searches as the highest-signal gap: they "highlight immediate
  content gaps", "sometimes called zero-result or failed searches, and
  they're the most honest feedback you'll ever get" (helpdocs.io/learn/no-result-searches;
  corroborated by document360's search-analytics docs and Supernova's
  design-system-docs post). The recommended triage is volume-first — "knock
  out high-volume content gaps first... wording mismatches are often even
  faster to fix" — and one source describes automating it via a threshold
  ("50 or more occurrences in a seven-day window") feeding a gap queue.
  **CLI equivalents of a zero-result search:** (i) `unknown flag` / unknown
  subcommand errors — the agent searched the CLI's own vocabulary and missed;
  (ii) `--help` invocations, especially help-after-error (§1.5); (iii)
  invocations of a *plausible but nonexistent* verb — the name the agent
  expected is a documentation naming defect, and is directly analogous to a
  "wording mismatch". Capturing the *rejected token* (verb/flag name only,
  never values) turns this into a ranked list of names the agent expected to
  exist.

---

## 4. Feedback loops that actually close

### 4.1 Precedents where usage data changed the tool

- **`gh` CLI** states the loop explicitly (github.blog changelog 2026-04-22):
  > "As adoption of GitHub CLI grows, we need visibility into how you use
  > features in practice. We use this data to prioritize work and confirm
  > whether features meet real user needs."
  and the changelog's stated response to low adoption of a new subcommand is
  to reconsider **its discoverability or design** — i.e. the fix for "nobody
  uses it" is treated as a docs/UX defect first, not a removal.
  Transparency mechanism: "In logging mode, GitHub CLI prints the JSON
  payload (that it would normally send) to stderr. This lets you inspect
  every field before deciding whether to keep telemetry enabled."
- **.NET SDK** (devblogs.microsoft.com "What we've learned from .NET Core SDK
  Telemetry): concrete shipped changes —
  > "We made the following changes in .NET Core 2.0 based on this data: .NET
  > Core 2.0 ships with a single Linux build, making it easier to use .NET
  > Core on Linux."
  Removing the macOS OpenSSL dependency used telemetry as *secondary*
  evidence to user feedback. The per-OS command split (Windows → `build`,
  Linux → `run`, macOS → `restore`) was read as different *usage intents* per
  platform. And, importantly for scoping:
  > "There are gaps in the data that limit our understanding — we would like
  > to know if the SDK is running in a container, for example."
  They responded by adding container detection **and command duration**. The
  lesson: the first telemetry design is always under-specified; expect a
  second round once the first fails to answer a question.
- **Homebrew** — §3.3; analytics is written into the deprecation *policy*,
  which is the strongest form of a closed loop: the metric has a documented
  consequence before it is measured.
- **Go / gopls** — the closed loop is bug-shaped rather than UX-shaped: the
  `gopls/bug` stack counter records "impossible" conditions instead of
  crashing, and uploaded stacks led to reported-and-fixed bugs; `crash/crash`
  found two bugs at the v0.15.0 release; `gopls/client:vscode` /
  `:neovim` / `:eglot` counters record which editor started a session
  (go.dev/blog/gotelemetry, tip.golang.org x/telemetry README). The
  transferable idea is **the counter-for-an-impossible-state**: instrument
  the branches you believe are unreachable, because they are the ones whose
  occurrence changes a design.

### 4.2 A/B-style evaluation of the prompt/skill text — this exists and is first-party

code.claude.com/docs/en/skills, §"Evaluate and iterate on a skill", states
the core distinction the owner needs:

> "Seeing a skill trigger tells you Claude found it, not that it did what you
> intended. To know a skill is working, measure two things separately:
> whether Claude invokes it on the prompts it should, and whether the output
> matches what you expect when it does."

and the method:

> "Collect a few realistic prompts, run each one in a fresh session with the
> skill available and again with it disabled, and compare the results. A
> fresh session matters because leftover context from authoring the skill
> will mask gaps in the written instructions."

The `skill-creator` plugin (`/plugin install skill-creator@claude-plugins-official`)
automates it, and the documented loop is quoted verbatim:

> * **Test cases**: stores prompts, input files, and expected behavior in
>   `evals/evals.json` inside the skill directory
> * **Isolated runs**: spawns a subagent per test case so each run starts
>   with a clean context, and records token count and duration
> * **Grading**: checks each assertion against the output and writes pass or
>   fail with evidence to `grading.json`
> * **Benchmark**: aggregates pass rate, time, and tokens for with-skill
>   versus without-skill into `benchmark.json`
> * **Version comparison**: runs a blind A/B between two versions of the
>   skill so you can confirm an edit is an improvement before committing it
> * **Description tuning**: generates should-trigger and should-not-trigger
>   prompts, measures the hit rate, and proposes description edits when the
>   skill activates on the wrong requests

**This is directly usable for `strk`'s own `selftracked` skill and for
`PROMPT.md`-driven behavior**: the with/without-skill baseline is the only
mechanism found in this whole research pass that produces a *causal* answer
("did this doc edit help") rather than a correlational one, and the "fresh
session" caveat is precisely the authoring blind spot this project keeps
hitting.

**UNVERIFIED:** a first-party `claude plugin eval` *command* — three candidate
doc URLs (`/docs/en/plugin-eval`, `/docs/en/plugin-evals`) returned 404 in
this pass, and a domain-restricted search surfaced no such page. The
first-party mechanism confirmed is the `skill-creator` plugin loop above,
documented on the skills page; third-party "PluginEval" frameworks found in
search are community projects, not Anthropic's. Do not plan around a
first-party `claude plugin eval` without re-checking. The eval file format is
documented off-site at agentskills.io/skill-creation/evaluating-skills (not
fetched — UNVERIFIED content).

### 4.3 The shape of the loop for `strk`

Observation (hook log / OTel) → a ranked defect list (unknown-flag names,
help-after-error verbs, inserted-verb workarounds, zero-count flags) → a
change to exactly one artifact (`PROMPT.md`, the skill text, a verb's
`--help`, or a default) → an eval that re-runs the same realistic prompts
with old vs. new text (§4.2) → confirm the defect's rate dropped in the next
cohort (§1.3). Only the eval step gives causality; the rest gives targets.

---

## 5. Constraints of a single-owner, local-first tool at n≈1

**What n≈1 breaks.** Retention curves, conversion-rate significance testing,
cohort comparison across users, funnel benchmarks, and any "3–5% of sessions"
style threshold (§1.5) all assume a population. With one owner and a handful
of projects there is no population; a zero count means "I did not need it
this month", not "nobody needs it". Homebrew's own policy anticipates this by
allowing "analytics **or repository search**" as evidence (§3.3) — i.e. when
counts are thin, corroborate with a second, non-statistical source.

**What works at n≈1 — and it is not a downgrade.** The unit of analysis
shifts from the user to the **session**, and one owner across a few projects
still generates hundreds of sessions and thousands of invocations. That is
ample for:

- per-session funnels and fitness (§3.1) — session-level n, not user-level n;
- zero-count *dead flag* detection, read as a prompt for a qualitative check
  rather than as a verdict;
- ranked lists (top unknown-flag names, top inserted-verb bigrams) — ranking
  is robust where a rate estimate is not;
- before/after version cohorts on the same owner (§1.3), which control for
  the biggest confound (the user) by construction.

**Qualitative session replay beats statistics here**, and this is Anthropic's
own stated method, not a concession: "Observe where your agents get stumped
or confused. Read through your evaluation agents' reasoning and feedback (or
CoT)... what agents omit... can often be more important than what they
include" (§2.1). The hook payload's `transcript_path` field makes this
mechanically easy: the quantitative log's job is only to *point at which
sessions to read*, e.g. "the five sessions with the lowest fitness" or "every
session containing an unknown-flag error". That is a triage index, not an
analytics product.

**Minimal viable architecture, no server.**
1. A `PostToolUse` (+ `PostToolUseFailure`) hook writing one JSONL line per
   `strk` invocation to a gitignored local path — argv, exit, duration,
   `session_id`, `prompt_id`, `cwd`, `transcript_path`. Zero binary changes.
2. A `strk` report subcommand (or a plain script) that reads the JSONL and
   prints: verb/flag counts, error classes, help-after-error pairs,
   unknown-flag names, session fitness against the documented loop, and the
   triage index of sessions to read by hand. Precedent for the shape:
   `code --telemetry > telemetry.json` (§1.9) and `GH_TELEMETRY=log` (§4.1).
3. A **cadence**, not a dashboard: a scheduled self-review (monthly, or per
   spec revision) that reads the report, reads the 3–5 worst sessions in
   full, and produces at most a handful of doc/CLI changes. At this scale the
   bottleneck is the owner's reading time, so the report must rank, not
   enumerate.
4. Only if step 2's questions outgrow the JSONL: add the in-binary counter
   store from `2026-09-03-usage-telemetry-precedents.md`. The dotnet precedent (§4.1)
   predicts a second round is needed; it does not justify starting there.

---

## What transfers to `strk`

Bounded list. Each row: the metric/method, the question it answers, and the
source that justifies it.

| # | Metric / method | Question it answers | Justifying source |
|---|---|---|---|
| 1 | **Hook-based JSONL invocation log** (`PostToolUse` + `PostToolUseFailure` on `Bash`, filtered to `strk `), capturing argv, exit, duration, `session_id`, `prompt_id`, `cwd`, `transcript_path` | Everything below — and it requires **zero changes to the binary** | code.claude.com/docs/en/hooks (documented payload fields incl. `tool_input.command`, `tool_response`, `session_id`, `prompt_id`, `transcript_path`) |
| 2 | **Session fitness** of the observed verb trace against `PROMPT.md`'s documented loop; report skipped model steps and inserted verbs | "Is the tool used as designed?" — stated in the established terms of conformance checking | Process-mining conformance checking: fitness = "the proportion of behavior in the event log possible according to the model"; purpose includes detecting "workarounds" (decisions.com/blog/what-is-conformance-checking; arXiv 2209.09712) |
| 3 | **Top inserted-verb bigrams** not permitted by the model | "Does the agent invent workarounds?" — the owner's exact question | Same as #2 (conformance "workarounds"); shape corroborated by promptfoo's `tool-call-f1` recall term ("Of the expected tools, how many were called?") |
| 4 | **Unknown-flag / unknown-verb error counts, ranked by the rejected token name** | "Which names does the agent expect to exist?" = documentation naming defects | Doc-analytics zero-result-search practice: failed searches "highlight immediate content gaps... the most honest feedback you'll ever get" (helpdocs.io); "wording mismatches are often even faster to fix" |
| 5 | **Help-after-error rate** per verb (`--help` invoked right after that verb failed) | "Is this command understandable without trial and error?" | CLI analogue of Fullstory's rage/error-click frustration signals (help.fullstory.com); no direct CLI citation — application, not prior art |
| 6 | **Retry-after-error** (same verb re-run within a session with a mutated flag set), and the retry depth | "Where does the agent get stuck?" | Fullstory rage-click definition: repeated rapid interaction as "a behavioral signal that tells you the user is stuck" |
| 7 | **Activation funnel per repo**: first invocation → first completed intended loop, in invocations and minutes | "How long until the agent gets value out of `strk` in a new repo?" | Amplitude TTFV ("elapsed time between... sign up and... meaningful benefit"); PostHog funnels ("understand where people are getting stuck") |
| 8 | **Zero-count verbs and flags over a fixed window**, treated as a prompt for qualitative review, not a verdict | "Which features are dead?" | Homebrew deprecation policy: "zero installs in the last 90 days"; for code, "zero or negligible usage based on analytics **or repository search**" |
| 9 | **Error-class split: usage / refusal / infra**, and a VS Code-style crash / error / usage tier | "Is this a doc defect, a guardrail working, or a bug?" — and it is the cheapest, least sensitive tier to collect | VS Code's three telemetry categories and `telemetry.telemetryLevel` ladder (code.visualstudio.com/docs/configure/telemetry) |
| 10 | **Version cohort** on every record; compare rates before/after a spec or `PROMPT.md` revision | "Did the change help?" (correlational) | `gh` sends `version`; Go telemetry buckets by `[program]@[version]`; standard across all precedents |
| 11 | **Counters on believed-unreachable branches** ("impossible state" counters) | "Which of my design assumptions are false?" | gopls `gopls/bug` and `crash/crash` counters; uploaded stacks led to fixes (go.dev/blog/gotelemetry) |
| 12 | **A local report command** printing ranked findings + a triage index of the 3–5 sessions to read in full | "What do I do on review day?" — ranking, because owner reading time is the bottleneck at n≈1 | `code --telemetry > telemetry.json` (VS Code); `GH_TELEMETRY=log` prints the payload to stderr (github.blog changelog) |
| 13 | **Qualitative transcript reading of the worst-fitness sessions**, following `transcript_path` | "Why did the agent do that?" — the only method that explains, rather than counts | Anthropic: "Observe where your agents get stumped or confused... what agents omit... can often be more important than what they include" (anthropic.com/engineering/writing-tools-for-agents) |
| 14 | **With/without and old/new A-B eval of the skill + `PROMPT.md` text** via `skill-creator` (`evals/evals.json`, per-case subagent, `grading.json`, `benchmark.json`, blind version comparison, description tuning) | "Did this doc edit actually improve behavior?" — the only **causal** instrument found | code.claude.com/docs/en/skills, "Evaluate and iterate on a skill" |
| 15 | **Per-tool-call metric set around the eval**: runtime per call and per task, number of calls, token consumption, tool errors | "Is the tool cheap and reliable for the agent to use?" | Anthropic, verbatim recommendation (§2.1) |
| 16 | **Claude Code OTel `console`/file export** as a *supplementary* stream when call-level success/duration/`error_type` is wanted without a hook | "How many Bash calls fail, how long do they take?" — plus `prompt.id` correlation across a whole prompt | code.claude.com/docs/en/monitoring-usage (`claude_code.tool_result` attributes; `console` exporter; `prompt.id` correlation) |
| 17 | **Declared, versioned event schema with placeholder substitution** for anything failing validation | "How do I guarantee no free text leaks?" — mechanically, not by author discipline | JetBrains FUS: collectors declare a data scheme with custom validation rules; unrecordable data is replaced by placeholders |
| 18 | **Outcome over output**: count completed intended loops, never raw invocations, as the headline number | "Is it working?" without fooling myself with Activity | SPACE: "performance should be evaluated based on outcomes rather than output" (Forsgren et al., 2021) |

---

## What does not transfer, and why

1. **DORA's four keys.** They measure a delivery pipeline (deploy frequency,
   lead time, change failure rate, MTTR). `strk` has no deploy and no
   incident stream; nothing maps. Considered and rejected.
2. **SPACE as a measurement program.** Its Satisfaction/Communication
   dimensions require surveys of a team; there is one owner and one agent.
   Only its outcome-over-output principle transfers (row 18).
3. **Retention curves and user cohorts.** Both assume a user population.
   n≈1. Version cohorts (row 10) are the only cohorting axis available.
4. **Statistical significance on rates, and imported thresholds.** The web
   heuristics found — "3–5% of sessions" for rage clicks, "50+ occurrences
   in 7 days" for a doc gap, ">98% schema compliance" for tool arguments —
   are population-scale numbers from vendor sources, two of them explicitly
   UNVERIFIED as standards. Import the *shape* (a per-session rate, a ranked
   queue), never the number.
5. **Full process-mining tooling** (Petri-net alignment, PM4Py/Entropia,
   precision/generalization/simplicity as computed measures). The formalism
   transfers; the machinery is disproportionate to a verb-sequence trace that
   a few dozen lines of script can replay. See §3.2.
6. **Hosted product-analytics platforms** (Amplitude/Mixpanel/PostHog as
   products). Their *vocabulary* transfers — funnel, drop-off, activation,
   TTFV, path analysis — but every one of them assumes an event pipeline to a
   server, which contradicts local-first. Vocabulary yes, platform no.
   (Scarf.sh was already rejected on the same grounds in the companion
   research.)
7. **`OTEL_LOG_TOOL_DETAILS=1` as a default.** It is the only way OTel reveals
   *which* `strk` verb ran (since `tool_name` is just `"Bash"`), but it
   exposes the full text of every Bash command the agent runs, and
   `workspace.host_paths` rides on every event regardless. Acceptable only for
   a local console/file export in the owner's own repos, never toward a shared
   collector — and the hook approach (row 1) gets the same data with a
   `strk `-prefix filter, which is strictly narrower. Prefer the hook.
8. **`claude_code.*` product metrics** (`lines_of_code.count`,
   `pull_request.count`, `commit.count`, `cost.usage`). They measure the
   agent's coding output, not `strk` comprehension. Off-question.
9. **LangSmith / Langfuse / Braintrust per-tool dashboards as a citable
   metric list.** UNVERIFIED in this pass — the one Langfuse page fetched is
   visualization-only and explicitly disclaims metrics; the LangSmith link
   redirected. Also, all three are hosted trace backends, so even if their
   metric lists were confirmed, only the list would transfer, not the tool.
10. **A first-party `claude plugin eval` command.** Not confirmed to exist —
    two doc URLs 404'd and a domain-restricted search found no page.
    `skill-creator` (row 14) is the confirmed first-party mechanism. Do not
    plan around the former without re-checking.
11. **Deriving any of this from the `events` table.** Already settled in the
    companion research (§5 there): it is a mutation-only audit trail with
    prose in `detail`; it sees no read verbs, no errors, no sequences. Every
    signal in the table above needs read verbs, failures, or ordering.
