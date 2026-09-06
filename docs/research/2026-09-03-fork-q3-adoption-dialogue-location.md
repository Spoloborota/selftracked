<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# Q3: where does the staged, interactive adoption flow's interaction live?

Date (`date -u`): 2026-09-03. Status: research, READ-ONLY. Answers Q3 from
`2026-09-03-plugin-install-stages-and-rulings.md` ("Open questions for the owner"). Builds on
`2026-09-03-install-variation-survey.md` and `2026-09-03-plugin-replaces-init-mechanics.md`, both
read in full for this pass. No proposal beyond the verdict below; the
decision stays the owner's.

## 1. Claude Code facts

**AskUserQuestion exists and needs no permission prompt.** `tools-reference`
(fetched 2026-09-03): full built-in tool list includes `AskUserQuestion —
"Asks multiple-choice questions to gather requirements or clarify
ambiguity. Questions stay open until you answer them by default."` Listed
alongside `Skill`, `Agent`, `Bash`, etc. — not flagged as unavailable to
skills. Skills run inside the same tool-call loop as the invoking session,
so any skill (including a plugin skill) can call it exactly as the main
agent would; nothing in `skills.md`'s `allowed-tools`/frontmatter section
(fetched 2026-09-03) names an exclusion for it.

**AskUserQuestion is explicitly *denied* under `dontAsk` permission mode** —
the mode `headless.md` names for "locked-down CI runs": *"`dontAsk`: Claude
Code denies anything not in your `permissions.allow` rules or the read-only
command set... `AskUserQuestion`, connector tools your organization set to
`ask`, and MCP tools marked `requiresUserInteraction` are denied even when
an allow rule matches."* (`code.claude.com/docs/en/headless`, fetched
2026-09-03). This is the closest the docs come to a direct statement on
question-UI availability in unattended contexts: the mode built for
unattended/CI runs turns it off by policy, which only makes sense if the
tool is otherwise reachable there — i.e. it is a deliberate feature gate,
not a structural absence.

**`claude -p` (headless) has no documented question UI of its own.** The
`headless.md` page (fetched in full, 2026-09-03) covers `--output-format`,
`--allowedTools`, permission modes, streaming, session resume, background
tasks, SIGTERM handling — no mention of `AskUserQuestion`, prompts, or any
interactive fallback. The default starting permission mode for `-p` is
**Manual** on every plan (quoted above); the page never states what Manual
does with an `AskUserQuestion` call when nothing is watching stdin, which is
exactly the CI/script/git-hook shape a Go binary's own hook-driven verify
step runs under. Absence of a documented answer is itself the fact that
matters here: nothing in Claude's own docs promises a question surfaces
when the invoking process is not a live terminal.

**The Bash tool has no TTY.** Not found stated on the fetched
`tools-reference` page itself, but corroborated by a cluster of open
`anthropics/claude-code` GitHub issues, cited by title/number (fetched via
WebSearch, 2026-09-03): #30555 "Allow user stdin passthrough for
interactive Bash commands", #26353 "Interactive TTY mode for bash commands
— enable real-time stdin/keyboard input", #9881 "Add Interactive Shell
Support to the Bash Tool via Pseudo-Terminal (PTY)", #13598 "Hang: spurious
/dev/tty reader". Search-result synopses of these (not independently
re-quoted verbatim by us) converge on: "there is no interactive TTY or
stdin access... can't run vim, less, password prompts, or any command that
waits for input on stdin" and "the recommended approach [is] to avoid
hanging on interactive commands" by piping input instead. This is the
`?`-marked layer (search synopsis, not a doc-page quote), but the pattern
across four independent open issues plus the docs' own recommendation to
pipe instead of prompt is consistent and not contradicted anywhere in the
official docs.

**No official plugin demonstrates a Go-binary-driven interactive TUI setup
flow.** The one Anthropic-authored plugin found with a "setup" character —
`security-guidance` — is agent-driven prose, not a binary TUI: it "injects
security reminders into Claude's awareness... intercepting file write and
edit operations", installs with `/plugin install security-guidance@...`,
and "runs automatically with nothing to invoke and no separate command to
remember" (WebSearch synopsis of `code.claude.com/docs/en/security-guidance`
and the plugin's own repo page, fetched 2026-09-03). No `/harness:init`
plugin was found in this pass — flagged NOT FOUND rather than asserting it
doesn't exist. The one concrete precedent (Q4 of
`2026-09-03-plugin-replaces-init-mechanics.md`, already established in this repo's own
prior research) is a **user/model-invoked skill going through ordinary
Read/Write/Bash tool-permission prompts** — i.e. option (β)'s shape, not a
binary TUI.

## 2. Go TUI cost

**`go.mod`/`go.sum` fact-check (this repo, verified 2026-09-03):** the
module's direct `require` block is exactly `github.com/rogpeppe/go-internal`,
`github.com/stretchr/testify`, `modernc.org/sqlite`, `pgregory.net/rapid` —
confirmed by reading `go.mod`. `charm.land/lipgloss/v2`,
`charmbracelet/ultraviolet`, `charmbracelet/x/{ansi,term,termios,windows}`,
and `charmbracelet/colorprofile` already appear in `go.sum`, but only in the
second, `// indirect` block, and that block is pulled in by the `tool`
directive for `golangci-lint`/`govulncheck` (dev tooling), not by the
runtime binary — `go.mod:6-13` lists the `tool (...)` block immediately
above the `require` block with these two tools, and none of the charm
packages are direct requires. So the runtime binary today ships zero
charmbracelet code; a `strk adopt` TUI would be the *first* runtime use of
that dependency family, not an extension of one already linked in.

**huh's transitive footprint (pkg.go.dev, fetched 2026-09-03):** the
`github.com/charmbracelet/huh` package page reports **27 imports** and
**1,280 importers** — huh itself pulls in bubbletea, bubbles, and lipgloss
as its documented direct dependencies ("a layer above Bubble Tea"). 27
imported packages is the transitive footprint a `strk adopt` TUI would add
to `go.sum` and to the linked binary, on top of the sqlite/testify/rapid
set already there. Binary-size numbers from blog posts/issues were not
found in this pass (flagged NOT FOUND, not asserted absent) — pkg.go.dev
does not surface a compiled-size metric, and no independent measurement
was located; this sub-claim stays open rather than guessed.

**Cross-platform terminal quirks**: not independently verified this pass
(no blog/issue reviewed for this specific claim) — `?`, carried forward
from general TUI-library knowledge only, not cited to a source. Flag as
NOT VERIFIED rather than asserted.

**Does the spec forbid new dependencies?** `grep -n "dependency" docs/v0-spec.md`
(run 2026-09-03) returns no blanket prohibition — the closest hits are
`docs/v0-spec.md:1451` ("no new dependency, and `encoding/json/v2`..." — a
narrow note about the JSON decoder choice, unrelated to TUI) and
`docs/v0-spec.md:1569-1585,1726-1727` (the SQLite driver pin: `modernc.org/sqlite`
≥ v1.48.2, pinned alongside `modernc.org/libc`) plus
`docs/v0-spec.md:4356-4357` (a licensing-compatibility note for the modernc
stack, BSD-3 vs Apache-2.0). None of these is a spec clause banning new Go
dependencies generally. The "no new dependency" phrase recurs as a
**project convention signalled in recent amendment commit messages**, not a
spec rule: `git log` shows it in commit `cfd54ee` ("Apply amendment
corpus-json-refuses-duplicate-keys... no new dependency..."), describing
that specific amendment's design choice, not a standing constraint on all
future work. So: no spec-level blocker exists today, but the project's
own recent practice treats "adds no new dependency" as a design point worth
calling out and preferring when avoidable — directionally against pulling
in a 27-package TUI stack for a CLI whose primary caller (per this epic's
own framing) is an agent, not a human at a terminal.

## 3. Comparable trackers' init pattern

- **Beads (`bd init`)**: WebSearch-sourced (not independently fetched
  verbatim) — `bd init --quiet` gives "no prompts and auto-installs hooks",
  and `--defaults`/`--agent-instructions` "continue to provide fully
  non-interactive setups"; `init` also takes `--backlog-dir <path>` and
  `--config-location <folder|root>` for scripted configuration. Pattern:
  interactive-by-default binary with a full non-interactive flag surface.
- **Backlog.md (`backlog init`)**: WebSearch-sourced — an advanced-settings
  prompt defaults to "No", which "finishes init immediately"; choosing
  "Yes" enters an advanced wizard (interactive Definition-of-Done editing:
  add/remove/reorder/clear). Same shape: a short interactive prompt with a
  no-friction default exit, deeper interactivity opt-in only.
- **Taskmaster (`task-master init`)**: WebSearch-sourced — "prompts you for
  project details", including an "interactive model setup where you can
  select your preferred AI models"; also documents `--rules
  cursor,windsurf,vscode` as a flag-driven variant. A `--yes`/non-interactive
  flag was referenced as plausible in search summaries but not confirmed by
  a direct doc quote in this pass — flagged NOT VERIFIED for the exact flag
  name; the general prompts-plus-flags shape is corroborated by the same
  search results as Beads and Backlog.md.
- **`gh auth login` / `gh repo create`** were not independently re-fetched
  this pass; this document does not add new evidence for them beyond the
  well-known pattern already named in the assignment (prompts by default,
  `--yes`/flag equivalents for scripting) — flagged as carried from general
  knowledge, not re-verified here (`?`).

**Industry pattern, as evidenced by the three tools actually checked**:
interactive prompts as the human-facing default, with a complete
non-interactive/flag-driven surface underneath for scripting and CI. None
of the three ships its interactive layer as a *separate* binary UI toolkit
pulling in a large TUI dependency tree merely to ask a handful of
setup questions — Beads and Taskmaster's prompts are plain stdin
question/answer loops (line-based), not a full-screen TUI framework. This
is closer to option (γ)'s "thin prompt loop" than to a Bubble Tea build.

## 4. Agent ergonomics

An agent-driven flow needs: machine-readable detection (`--json`) and
idempotent, re-runnable apply steps with diff-preview — both are properties
of the **binary's stage API**, independent of where the human-facing
question lives. A human-driven TUI needs a TTY, which the Bash tool
structurally does not provide inside a Claude Code session (§1) and which
does not exist at all when the binary itself is invoked from `claude -p`,
a git hook, or CI. Cross-referencing against the epic's own established
fact (design draft's framing, and this repo's `PROMPT.md`/`selftracked`
convention of `strk` verbs being called by agents as the default caller):
the **primary caller is an agent operating inside Claude Code**, and the
**owner's principle is "the user chooses at every stage"** (quoted in
`2026-09-03-plugin-install-stages-and-rulings.md` "Principles").

- **(α) Go-binary TUI** satisfies "works without Claude Code" but not
  "primary caller is an agent" — a TUI is precisely the shape Claude
  cannot drive (no TTY in Bash; §1), so an agent-run adoption flow could
  not use its own binary's interactive path at all; it would need a
  separate non-interactive mode anyway, duplicating (γ)'s API surface
  while also carrying the huh/bubbletea dependency weight (§2).
- **(β) plugin-skill-only** satisfies "primary caller is an agent" and
  "user chooses at every stage" (AskUserQuestion, §1) with zero new Go
  dependencies, but only functions inside Claude Code — a user on Codex,
  Cursor, or a bare terminal gets nothing.
- **(γ) both** — a JSON-in/JSON-out stage API (`detect`/`plan`/`apply`)
  in the binary, with the skill as one front-end and a thin non-interactive-
  by-default prompt loop as a second — is the only option that satisfies
  *both* named requirements simultaneously, and matches the pattern all
  three comparable trackers actually use (§3): interactive convenience
  layer plus scriptable core, not one traded for the other.

**What the plugin-only route (β) loses**: every user on a harness other
than Claude Code — Codex, Cursor, a bare terminal, CI without Claude Code
installed. `2026-09-03-install-variation-survey.md` A3 already documents that
`AGENTS.md` is the cross-harness convention Claude Code itself defers to
(`@AGENTS.md` import) and that competing harnesses (Cursor, Copilot,
Windsurf, Gemini CLI) have their own always-on-rule files with no shared
mechanism — so a plugin-only adoption flow leaves every one of those
harnesses' users with no interactive adoption path at all, only the
generic printed-instructions fallback the design draft already reserves
for "manual" (Stage 4, option D's stated weakness: "vanishes when the
plugin is disabled"). This is a real, named loss, not a hypothetical one.

## 5. Effort estimate

**Existing shape** (verified 2026-09-03, `grep -n "^func " internal/scaffold/{scaffold,activate}.go`):
`scaffold.go` has 16 functions (`writeScaffold`, `guardExisting`,
`buildOrRefresh`, `writeHooks`, `exists`, `makeDirs`, `buildDatabase`,
`refreshDatabase`, `writeDerived`, `wrapDerived`, `seedPathDictionary`,
`writeStatic`, `preservedNotice`, `settingsRecipe`, `mergeGitignore`,
`gitignoreAdditions`, `writeAt`, plus two error-type `Error()` methods);
`activate.go` has 6 (`hookActivation`, `gitDefaultHooksDir`,
`takeoverAdvice`, `chainingRecipe`, `hasIncumbentHook`, `gitHooksPath`).
This is the shape a `detect`/`plan`/`apply` stage API would extend, not
replace — `guardExisting`, `hasIncumbentHook`, `gitignoreAdditions` are
already detection-shaped (read state, return a decision), and
`chainingRecipe`/`takeoverAdvice`/`settingsRecipe`/`preservedNotice` already
return printable recipes rather than acting — i.e. roughly half of
`scaffold.go`'s existing functions are already "detect, describe, let the
caller decide" in shape, which is the same shape stages 0–1 and 3–6 of the
design draft need.

**Rough sizing per option**, counting the design draft's own 8 stages
(0–7) and the choices enumerated per stage there:
- **(α)**: `internal/adopt` (stage orchestration) + a Bubble Tea/huh view
  layer (new package, likely `internal/adopttui` or similar) + `cmd/strk`
  wiring for `strk adopt`. Largest option: new dependency intake (NOTICE
  update per `docs/v0-spec.md:4356-4357`'s own precedent for the sqlite
  stack), a full interactive-forms UI for ~8 stages × 2-5 choices each,
  plus still needing a non-interactive variant for agent/CI callers (β/γ's
  API), so effort is a superset of (γ)'s binary-side work plus the UI
  layer.
- **(β)**: no `internal/adopt` package at all in the traditional sense —
  the binary needs only enough non-interactive surface for the mechanical
  steps the design draft already calls out per stage (e.g. `strk paths
  set`, `strk verify`, a `strk init` variant), most of which already exist
  or are thin extensions of `internal/scaffold`; the staging/choice logic
  moves into the plugin skill's prose and `references/`. Smallest Go-side
  footprint; the cost shifts to skill-authoring effort (8 stages of
  prompts, defaults, and AskUserQuestion option sets) which is outside
  `internal/`.
- **(γ)**: `internal/adopt` (or extending `internal/scaffold`) with
  `detect`/`plan`/`apply` subcommands per stage, JSON-in/JSON-out,
  idempotent apply — this is (β)'s binary-side floor plus the JSON
  contract; the skill front-end is unchanged from (β); the thin prompt
  loop front-end is a small additional `cmd/strk adopt` entry point that
  calls the same `detect`/`plan`/`apply` functions in a line-based
  loop (no TUI framework) rather than a Bubble Tea build — closer in size
  to (β)'s Go-side cost than to (α)'s.

## Does the question dissolve?

**No — it is a genuine trade-off, but research narrows it sharply.** Option
(α) is not merely more expensive than (γ); it is *strictly dominated* for
this project's stated primary-caller fact: everything (α) can do that (γ)
cannot is "work without Claude Code from a human at a terminal", and (γ)'s
thin prompt-loop front-end already covers that case without pulling in the
huh/bubbletea dependency tree (27 transitive packages, first-ever runtime
use of the charm stack, contrary to the project's own recent-practice
preference for no new dependencies — §2) or building a UI Claude itself
structurally cannot drive (§1, §4). So (α) as a *replacement* for the
skill-driven flow does not survive scrutiny. What remains open is genuinely
the owner's call:

**(β) vs (γ)** — both satisfy the agent-driven, AskUserQuestion-based,
zero-charm-dependency requirements identically on the Claude-Code path; they
differ only in whether a human without Claude Code (Codex/Cursor/bare
terminal user, or a CI script that isn't `claude -p`) gets a first-class
interactive path (γ) or is routed to the design draft's already-planned
"manual" fallback with printed instructions (β). This is a real
product-scope decision — how much non-Claude-Code adoption UX to support —
not a technical fork with a forced answer.

## Remaining trade-off (for the owner)

- **(β) plugin-skill-only**: less binary-side work now (extends
  `internal/scaffold` incrementally, per stage, as each stage's mechanical
  step is needed); zero standalone non-Claude-Code adoption path — those
  users get the design draft's Stage 4 option D fallback (`findings-install-
  variation.md` A4 already flags this as "weakest... vanishes when the
  plugin is disabled" for the *instructions* case; the same applies to the
  *adoption flow* itself if (β) is chosen).
- **(γ) both**: modest additional binary-side cost (a JSON contract layer
  on top of what (β) already needs) buys a real non-Claude-Code adoption
  path via a thin, non-TUI prompt loop — no huh/bubbletea, so it does not
  reopen the dependency question §2 raises against (α). This is the option
  that matches the three comparable trackers actually surveyed (§3): all
  three ship exactly this shape (interactive convenience + non-interactive
  core), none ships a separate heavyweight TUI toolkit for setup prompts.

Recommendation for the owner's consideration, not a ruling: (γ) is the
option that does not trade away either named requirement ("interactive by
design" and "primary caller is an agent") and imposes the smallest
additional dependency/UI-framework risk relative to (β) alone; (α) is
ruled out on the evidence above unless the owner independently values a
Go-native TUI for reasons outside this epic's stated facts.
