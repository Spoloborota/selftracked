<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# Findings: install-time variation inventory, for the interactive-STAGES adoption design

Date (UTC, `date -u`): 2026-09-03 07:53:36 (research start); document assembled same session.

Scope: two tasks per the assignment. TASK A enumerates, per installable item, what varies
between adopting projects, the plausible variants, and the on-disk signal that distinguishes
them — input to designing interactive STAGES (a future TUI) where the user chooses placement.
TASK B grounds the inventory in evidence from the wild: public GitHub repositories (via `gh
search code` / GitHub code-search API), official Claude Code docs, and how comparable
CLI-backed dev tools (Beads, Backlog.md, Taskmaster AI, Aider, MCP trackers, Graphite) inject
instructions. No design proposals beyond listing variants, per the assignment.

Builds on (read first, not repeated here): `docs/research/2026-09-02-plugin-install-design-draft.md`
(the plugin-layout draft this document is meant to sharpen) and
`docs/research/2026-09-03-instruction-surface-inventory.md` §"Generic vs repository-specific
split" (which channels are byte-identical across adopters today).

**Method caveat (applies to every count in TASK B.1–B.2):** GitHub's code-search REST API
(`gh api search/code`, which backs `gh search code`) returns a `total_count` that GitHub's own
docs describe as an approximation over a partial, eventually-consistent index; only the first
1000 matching items are ever retrievable, and a `filename:X filename:Y` query is **not** a
same-repository co-occurrence test — code search matches one file at a time, so two `filename:`
clauses OR rather than AND within a single result. Every count below is marked with the exact
query used so the method is auditable; none should be read as an exact population count, only
as an order-of-magnitude / relative-frequency signal.

---

## TASK A — the variation inventory

### A1. The binary (`selftracked`)

**What varies**: which directories are on the adopter's shell `PATH`; whether a Go toolchain,
Homebrew, or a version manager (mise/asdf) is present; whether the adopter wants the binary
reachable from a plain terminal (not just inside Claude Code) for the git hooks (channel A6) to
find it via `command -v selftracked`.

**Plausible variants** (this machine's own `$PATH`, verified via `echo $PATH`, 2026-09-03,
this repository session — cited as **one concrete example**, not a
universal survey):
- `~/go/bin` (`go env GOPATH`/bin) — present when `go install ./cmd/selftracked` was used;
  verified this machine: `go env GOPATH` → `~/go`, and `~/go/bin` is on `$PATH`.
- `/opt/homebrew/bin` (Apple Silicon Homebrew) or `/usr/local/bin` (Intel Homebrew / manual
  install) — verified this machine: `brew --prefix` → `/opt/homebrew`, `/opt/homebrew/bin` on
  `$PATH`.
- `~/.local/bin` — a common convention for user-local binaries with no package manager; verified
  present (twice, deduplicated) on this machine's `$PATH`.
- mise/asdf shims (`~/.local/share/mise/shims`, `~/.asdf/shims`) — **not present on this
  machine** (`which mise asdf` → both absent, verified); a variant that exists elsewhere but has
  no local evidence here.
- The Claude Code plugin cache path (`~/.claude/plugins/cache/...`, per the design draft) is
  **not** on a shell's `$PATH** at all — this is the F2 fork already named in the design draft:
  a plugin-installed binary is reachable inside Claude Code tool calls but invisible to
  `command -v selftracked` from an interactive terminal or from git hooks that run outside
  Claude Code.

**Signal on disk that distinguishes variants**: `command -v selftracked` (resolves via
whatever `$PATH` the invoking shell has — the git-hook shell is not guaranteed to be the same
shell/profile as an interactive terminal); presence of `go.mod`/`go.sum` or a `.go-version` in
the repo (signals a Go toolchain is expected in this project); presence of `Brewfile` or
`brew` in the repo's setup scripts; presence of `.mise.toml`/`.tool-versions` (signals mise/asdf
governs this repo's tool versions, so a plugin-shipped binary bypassing it may surprise the
user).

### A2. PROMPT.md-class reference text (currently `PROMPT.md` at repo root, 20730 bytes,
generic — confirmed byte-identical to the scaffold template by
`2026-09-03-instruction-surface-inventory.md` §1)

**What varies**: whether the adopting repo already has a root-level long-form doc convention
(a `docs/` tree, a `CONTRIBUTING.md`, a `docs/AGENT.md`) that a new 20 KB file would either fit
into or collide with; whether the harness in use even reads a root-level markdown file
automatically, on demand, or never.

**Plausible variants**:
- Root file (`./PROMPT.md`) — today's behavior; competes for root-directory attention with
  README.md, CONTRIBUTING.md, LICENSE.
- Under `docs/` (`docs/selftracked/PROMPT.md` or similar) — fits repos that already push
  everything long-form into `docs/`.
- Inside the plugin, referenced by `${CLAUDE_PLUGIN_ROOT}` (the design draft's post-cutover
  plan) — removes it from the adopting repo's own tree entirely; per B4 below, this is the
  **only** mechanism a plugin can use to ship prose that loads into context (a plugin-root
  `CLAUDE.md` is explicitly not loaded — see B4), so "generic reference text lives in the
  plugin, read via a skill" is not merely a design choice but the only channel a plugin has for
  this class of content.
- As a `.claude/skills/*/references/PROMPT.md` (skill-attached reference file, loaded only when
  the skill body is read) — the design draft's actual plan (`skills/selftracked/references/PROMPT.md`).

**Signal on disk**: presence of a `docs/` directory with existing long-form docs (favors
`docs/`-nested placement over root); presence of an existing root `AGENTS.md`/`CONTRIBUTING.md`
naming convention; whether `.claude/skills/` already exists (signals Claude-Code-first tooling
already present, so a skill-attached reference is idiomatic).

### A3. The short always-on rule (currently `.claude/rules/selftracked.md`, 1611 bytes,
auto-loaded every session per `2026-09-03-instruction-surface-inventory.md` §4)

**What varies**: whether `.claude/rules/` exists at all in the target repo (a Claude-Code-only
mechanism, documented — see B4 — as loaded "at launch with the same priority as
`.claude/CLAUDE.md`"); whether the repo already uses `.cursorrules`/`.cursor/rules/`,
`.windsurfrules`, `.clinerules`, or `.github/copilot-instructions.md` for the equivalent
always-on-rule role under a different harness; whether the repo has a root `CLAUDE.md` versus
`.claude/CLAUDE.md` as the merge target if the rule is folded into prose instead of shipped as
its own file.

**Host candidates enumerated in the assignment, with B4 grounding**:
- Root `CLAUDE.md` or `.claude/CLAUDE.md` — both are documented, equal-precedence project-scope
  locations (`code.claude.com/docs/en/memory`, "Choose where to put CLAUDE.md files": *"A
  project CLAUDE.md can be stored in either `./CLAUDE.md` or `./.claude/CLAUDE.md`"*).
- `CLAUDE.local.md` — documented as the **gitignored personal** variant, explicitly not the
  target for a tool's shared rule (same page: *"For private per-project preferences that
  shouldn't be checked into version control"*).
- `AGENTS.md` (+ `@import` syntax) — documented as the **cross-harness** convention Claude Code
  does not read directly: *"Claude Code reads `CLAUDE.md`, not `AGENTS.md`. If your repository
  already uses `AGENTS.md` for other coding agents, create a `CLAUDE.md` that imports it..."*
  (same page, §"AGENTS.md"). This directly names the two sub-variants: `@AGENTS.md` import line
  in `CLAUDE.md`, or a symlink `CLAUDE.md -> AGENTS.md` (documented, with the caveat that the
  symlink form needs Administrator/Developer Mode on Windows).
- `.claude/rules/*.md` — documented, path-scoped-or-unconditional, generic multi-file
  organization mechanism (same page, §"Organize rules with `.claude/rules/`"); supports
  symlinks for sharing a rule across projects.
- `.cursorrules` / `.cursor/rules/` — a competing tool's equivalent; per B4, Claude Code's
  `/init` **reads and incorporates** these (*"Running `/init` reads Cursor rules, in
  `.cursor/rules/` or `.cursorrules`, and Copilot rules, in `.github/copilot-instructions.md`,
  and incorporates the relevant parts into the generated `CLAUDE.md`"*), so their presence
  signals prior investment worth preserving/merging rather than overwriting.
- `.github/copilot-instructions.md` — same treatment (`/init` reads and folds in).
- `GEMINI.md` — a competing per-harness file (Gemini CLI's equivalent); with
  `CLAUDE_CODE_NEW_INIT=1`, Claude Code's `/init` also reads `AGENTS.md`, `.devin/rules/`,
  `.windsurf/rules/`/`.windsurfrules`, and `.clinerules` (same doc page, same paragraph).

**Signal on disk that distinguishes variants**: `ls CLAUDE.md .claude/CLAUDE.md CLAUDE.local.md
AGENTS.md .cursorrules .cursor/rules .github/copilot-instructions.md GEMINI.md .windsurfrules
.clinerules .devin/rules 2>/dev/null` — a one-shot existence probe that classifies the adopter
into "has none" (write fresh), "has AGENTS.md only" (offer the documented `@AGENTS.md` import
pattern), "has a competing harness's rule file only" (offer `/init`-style folding or a
side-by-side rule), or "has both CLAUDE.md and AGENTS.md" (needs a merge decision, not a
fresh write).

### A4. The working-loop skill (`.claude/skills/selftracked/SKILL.md`)

**What varies**: little — per B4, `.claude/skills/` is a Claude-Code-native, single-purpose
directory with no real competing convention across harnesses (Cursor/Copilot/Windsurf don't
have an equivalent auto-discovered, trigger-matched skill file as of this research). The
variation is almost entirely **plugin vs. repo-local**: today the skill is scaffolded into the
adopting repo's own `.claude/skills/selftracked/`; the design draft's plugin plan ships it
inside the plugin instead (`plugin/skills/selftracked/SKILL.md`), which per B4's plugin-docs
finding is in fact the *only* Claude-Code-documented channel a plugin has for shipping
persistent, auto-discovered instruction text (*"Plugins contribute context through skills,
agents, and hooks rather than CLAUDE.md. To ship instructions that load into Claude's context,
put them in a skill."* — `code.claude.com/docs/en/plugins-reference`, as fetched 2026-09-03).

**Signal on disk**: existence of `.claude/skills/` (any subdirectory) signals whether the
adopter already has skill-based tooling; a name collision check (`ls .claude/skills/`) is the
only real per-adopter variant to detect — whether another skill already claims the name
`selftracked` or a colliding trigger description.

### A5. SessionStart hook (`.claude/settings.json` → `hooks.SessionStart`)

**What varies**: whether `.claude/settings.json` exists at all; whether it already has a
`SessionStart` hook (single or array of hook blocks — the schema allows multiple hook objects
per event, each with its own `matcher`/`hooks[]`); what an existing hook does (so a second one
must be additive, not replacing); whether the project uses `$CLAUDE_PROJECT_DIR`-relative
script paths or inline shell.

**Real-world shapes found (B2, verified by fetching raw files)**:
- `ruby-git/ruby-git` — a single `SessionStart` hook running an external script with a 900s
  timeout: `"$CLAUDE_PROJECT_DIR/.github/hooks/run-bin-setup-once.sh"`.
- `simonw/simonwillisonblog` — `SessionStart` with `"matcher": ""` and **two** inline hook
  commands, remote-environment-gated (`$CLAUDE_CODE_REMOTE`), doing Python venv setup and
  starting Postgres — shows a hook block used for environment bootstrap, not just prose
  injection.
- `samply/blaze` — separate `SessionStart` (calls `.claude/hooks/session-start.sh`) **and**
  `PreToolUse` (matcher `Bash`, calls `.claude/hooks/pre-commit.sh`) in the same file, alongside
  a `permissions.allow` list and an `attribution` block — shows a settings.json carrying several
  unrelated hook types together, the shape a plugin-adjacent addition must not clobber.
- `DataDog/saluki` — the closest analog to selftracked's own hook: a `SessionStart` hook whose
  command *prints a JSON `hookSpecificOutput.additionalContext` string* telling the agent to
  read `AGENTS.md` first (`"Before doing any work in this session, read AGENTS.md."`), with a
  `statusMessage` for UI feedback — evidence that "SessionStart hook prints a pointer to a doc
  file" (rather than dumping full content) is an established pattern elsewhere, not unique to
  selftracked's `prime`-output design.

Counts (method caveat above applies): `"SessionStart" filename:settings.json` → 12960
(`gh api search/code`, 2026-09-03); `"PreToolUse" filename:settings.json` → 19712 (same date);
plain `filename:settings.json path:.claude` → 59648 (same date) — i.e. PreToolUse hooks are
indexed roughly 1.5x as often as SessionStart hooks in this search snapshot, so SessionStart
is a real but minority use of the hooks system relative to PreToolUse.

**Signal on disk**: `jq '.hooks.SessionStart' .claude/settings.json` — empty/absent (safe to
add a fresh block), present-as-single-object (must convert to/append into an array), or
present-as-array (append one more entry). Whether the file has a `"$schema"` key
(`ruby-git` example does: `"https://json.schemastore.org/claude-code-settings.json"`) is a
weak signal of how carefully-maintained the file is.

### A6. `permissions.deny` (`.claude/settings.json` → `permissions.deny`)

**What varies**: whether `permissions` exists; whether `allow`/`deny` arrays exist and are
non-empty; naming-pattern conventions already in use (`Bash(x:*)` vs `Bash(x)` vs `Read(path)`).

**Real shapes found (B2)**: `artsy/metaphysics` — `deny: ["Read(.env)", "Read(.env.shared)",
"Bash(hokusai:*)", "Bash(aws:*)"]`, `allow: []`; `samply/blaze` — `allow` populated with
`Bash(make …)` entries, no `deny` key at all; `jackfranklin/dotfiles` — a long `allow` list (14
entries) covering read-only git/gh commands and repo-scoped paths, plus an empty
`enabledPlugins: {}`; `brianlovin/agent-config` — `allow: ["Bash(gh:*)", "Bash(git:*)"]`,
`deny: []`, and a populated `enabledPlugins` object (see A5/B2 below) alongside
`extraKnownMarketplaces`. So: some adopters use `allow`-only, some `deny`-only, some both empty,
and the `Bash(sqlite3:*)`-style single-command deny selftracked needs is a small, additive
entry in whichever array shape already exists — never a file to write fresh in a repo that
already has *any* `.claude/settings.json`.

**Confirmed via B4 (plugins-reference)**: *"Plugins cannot ship permissions or settings entries
directly."* This is a hard constraint, not a design choice — it forces the deny entry to be a
per-repo, stage-time merge regardless of what else changes (matches the design draft's F-notes
and Q2).

**Signal on disk**: `jq '.permissions' .claude/settings.json` — absent (create fresh),
`deny`-array present (append), `deny` key absent but `allow` present (add a `deny` key
alongside), or `permissions` absent even though `hooks` is present (partial file, needs a
merge at a different key than A5's).

### A7. Git hooks + activation (`.selftracked/hooks/{pre-commit,post-commit}` +
`core.hooksPath`)

**What varies**: whether the repo already delegates `core.hooksPath` to something else, has a
live `.git/hooks/pre-commit` (the vanilla per-clone, non-tracked location), or uses a
higher-level hook manager that itself owns hook installation.

**Competing tooling enumerated in the assignment, with counts (B, method caveat applies)**:
- husky — installs via `.husky/` directory + a `prepare` script in `package.json`; count for
  `path:.husky filename:pre-commit` → 53120 (`gh api search/code`, 2026-09-03).
- lefthook — single `lefthook.yml` manifest; count for `filename:lefthook.yml` → 15616.
- pre-commit (Python) — `.pre-commit-config.yaml`; count for `filename:.pre-commit-config.yaml`
  → 229376 — the largest of the three sampled, i.e. the Python `pre-commit` framework's config
  file is the most commonly indexed of the three git-hook-manager conventions sampled.
- simple-git-hooks — not separately counted (uses a `simple-git-hooks` key inside
  `package.json`, not a distinctive filename suitable for a `filename:` search — flagged
  UNVERIFIED for a count; the tool exists per its own npm/GitHub listing, not independently
  re-verified in this pass).
- An existing `core.hooksPath` already set to something else, or a live
  `.git/hooks/pre-commit` with content — these are **not filename-searchable** on GitHub (the
  first is repo git-config, not a tracked file at all; `.git/` is never committed) — this
  variant can only be detected locally, never surveyed on GitHub. Flagged UNVERIFIED for any
  population estimate; the detection method is necessarily local (`git config core.hooksPath`,
  `test -x .git/hooks/pre-commit`), matching what
  `internal/scaffold/activate.go` already does per `2026-09-03-instruction-surface-inventory.md` §7 (prints
  a takeover command on a clean repo vs. a chaining recipe when incumbent hooks exist).

**Signal on disk**: `git config --get core.hooksPath` (empty = default `.git/hooks`, set = some
other manager already owns hook dispatch); `test -f .husky/pre-commit`,
`test -f .pre-commit-config.yaml`, `test -f lefthook.yml`; `test -x .git/hooks/pre-commit`
(non-symlink, real script content = an incumbent hook selftracked's own tracked-hooks
`core.hooksPath` takeover would silently disable unless chained).

### A8. `STATE.md`

**What varies**: nothing about *placement* — per `2026-09-03-instruction-surface-inventory.md` §6 this is
entirely per-repo live data, always regenerated by the `state` verb into a fixed path. The only
variable is **whether it lives inside `.selftracked/` or at repo root** — the design draft (§
adoption stage 2, "STATE.md may stay inside `.selftracked/`") names this as an open placement
choice for interactive STAGES, not a today-variant; today it is always root-level per the
scaffold.

**Signal on disk**: N/A for detecting an existing convention (nothing else plausibly produces a
file named exactly `STATE.md`); the only real signal is whether the adopter's own root already
has a same-named file for something unrelated (a collision check, `test -f STATE.md`, before
any placement decision).

### A9. `.selftracked/` db/dump

**What varies**: nothing placement-wise (a fixed, single, non-negotiable location per the spec,
`docs/v0-spec.md:3066-3071` per the prior instruction-surface findings) — not a real variation
axis for the STAGES design; listed here only because the assignment names it as an installable
item. The only real per-adopter variant is whether `.selftracked/` as a name collides with an
existing directory (unlikely but a one-shot `test -d .selftracked` collision check is still the
correct signal).

### A10. `.gitignore` section

**What varies**: whether `.gitignore` exists at all; whether it already has a section for a
similar tool (e.g. an existing `.aider*` or `.taskmaster/` ignore block, signaling the adopter
already tolerates a per-tool `.gitignore` section convention); whether the project uses a
generated/managed `.gitignore` (e.g. via `gitignore.io` templates, or a monorepo tool that
regenerates it) that a naive append would fight with.

**Signal on disk**: `grep -q selftracked .gitignore` (already has a section — don't duplicate);
`tail -5 .gitignore` / a "managed by X, do not edit" header comment (signals a generated file a
plain append would corrupt on next regeneration).

### A11. `docs/**` and `work/**` README templates

**What varies**: whether `docs/` and/or `work/` already exist with an established internal
structure (a monorepo's `docs/` might be per-package; a `work/` directory might already be
claimed by something else — e.g. a build tool's scratch directory) — the highest-collision-risk
item in the whole inventory precisely because these are the most generic, most commonly
pre-existing directory names of anything on the list.

**Signal on disk**: `test -d docs`, `test -d work`, and if either exists, whether it is
git-tracked with content already (a fresh empty `work/` created by, say, a build tool and
`.gitignore`d is a very different collision than a git-tracked `docs/` full of an existing
documentation system) — `git ls-files docs/ | head` / `git ls-files work/ | head` distinguishes
"exists but empty/untracked" from "exists and already owned by something else."

---

## TASK B — evidence from the wild

### B1. CLAUDE.md / AGENTS.md placement and coexistence frequency

All counts via `gh api -X GET search/code -f q='<query>'` (2026-09-03; **method caveat above
applies to every number in this subsection** — GitHub code search totals are approximate,
capped at 1000 retrievable results, and not exact population counts):

| query | total_count |
|---|---|
| `filename:CLAUDE.md` | 772096 |
| `filename:CLAUDE.md path:.claude` (i.e. `.claude/CLAUDE.md`) | 17152 |
| `filename:AGENTS.md` | 880640 |
| `"@AGENTS.md" filename:CLAUDE.md` (the documented import pattern, literally present inside a CLAUDE.md) | 40064 |
| `path:.claude/rules extension:md` | 68096 |
| `filename:.cursorrules` | 33152 |
| `filename:copilot-instructions.md` | 162816 |
| `filename:GEMINI.md` | 68864 |
| `filename:.windsurfrules` | 4360 |

Reading these (relative order only, not absolute magnitudes, per the method caveat):
- Root `CLAUDE.md` (772096) dwarfs `.claude/CLAUDE.md` (17152) by roughly 45:1 in this
  index snapshot — root placement is overwhelmingly the observed convention, even though
  both are documented as equal-precedence (B4). This is a strong signal for the STAGES design:
  defaulting a fresh-adopter merge target to root `CLAUDE.md` over `.claude/CLAUDE.md` matches
  the wild, not just the spec's own repo-layout diagram.
- `AGENTS.md` (880640) is indexed slightly *more* than `CLAUDE.md` (772096) — AGENTS.md is not
  a niche convention; it is at least as common as CLAUDE.md by this measure, consistent with
  it being the harness-agnostic file per the assignment's framing and per this repo's own
  design (`2026-09-03-instruction-surface-inventory.md` §2).
- The literal `@AGENTS.md`-inside-`CLAUDE.md` import string appears in 40064 indexed files —
  a real, non-trivial fraction of the CLAUDE.md population (order of 5%, treating the two
  counts as roughly comparable-scale, which the method caveat says not to over-trust) — i.e.
  the exact pattern B4's official docs recommend is already an observed convention in the
  wild, not just a documented possibility.
- **A same-repo CLAUDE.md+AGENTS.md coexistence count could not be obtained**: GitHub code
  search's `filename:` clauses do not AND across a single repository (each hit is one file); a
  query combining both filenames is not a valid coexistence test and was excluded from the
  table above after producing an internally inconsistent number in an earlier pass of this
  research (larger than either individual filename count, which is impossible for a true
  intersection) — this specific method failure is recorded so it is not silently reused.
  **UNVERIFIED**: exact coexistence rate; the `@AGENTS.md`-inside-CLAUDE.md count above is the
  closest reliable proxy this method can produce.
- `.claude/rules/` (68096) is in the same order of magnitude as `GEMINI.md` (68864) and well
  above `.windsurfrules` (4360) — a real, established convention, not a rarely-used corner of
  the product, though far smaller than root `CLAUDE.md`/`AGENTS.md` themselves.

### B2. Real `.claude/settings.json` contents

Eight concrete, URL-cited examples (raw files fetched 2026-09-03; see A5/A6 above for the
per-item analysis these ground):

1. `ruby-git/ruby-git` — https://github.com/ruby-git/ruby-git/blob/bfc4d8a2b82000906d1a398c69125fcfdc22c276/.claude/settings.json
   — `SessionStart` only, external script + 900s timeout.
2. `carlrannaberg/claudekit` — https://github.com/carlrannaberg/claudekit/blob/f22a4f9030520394bf1a517b46ad7585badf5130/.claude/settings.json
   — `PreToolUse` (file-guard) + six `PostToolUse` hooks (typecheck/lint/test/comment-check/
   codebase-map, all matcher `Write|Edit|MultiEdit`), no `SessionStart` at all — shows a
   settings.json that is *entirely* post-edit-gate-shaped, the opposite emphasis from
   selftracked's SessionStart-centric design.
3. `simonw/simonwillisonblog` — https://github.com/simonw/simonwillisonblog/blob/3138a8b480ba1c7b14ac96cd4ea463d808a97a63/.claude/settings.json
   — `SessionStart` with two remote-only bootstrap commands, plus a top-level `env` key
   (`DATABASE_URL`).
4. `samply/blaze` — https://github.com/samply/blaze/blob/962fc01938b0d53f7f4d762f57d7f3bfca16c5b3/.claude/settings.json
   — `permissions.allow` (make targets) + `SessionStart` + `PreToolUse` (Bash matcher, a
   pre-commit script) + an `attribution` block (`commit`, `pr`, `sessionUrl`).
5. `DataDog/saluki` — https://github.com/DataDog/saluki/blob/1b7b400c7309969d94e9612756a1443bed140c3e/.claude/settings.json
   — `SessionStart` hook that emits `hookSpecificOutput.additionalContext` JSON pointing the
   agent at `AGENTS.md`, with a `statusMessage`. Directly analogous to selftracked's own
   `prime --json` SessionStart pattern (a hook that surfaces a pointer/summary rather than a
   full document).
6. `jackfranklin/dotfiles` — https://github.com/jackfranklin/dotfiles/blob/a16ec499e98d0fbae9f595285bba4988f1b6362a/claude/settings.json
   — `permissions.allow` (14 entries, mostly read-only git/gh + a personal-tooling skill
   runner) + empty `enabledPlugins: {}` (a user-scope dotfiles template, not project-scope).
7. `brianlovin/agent-config` — https://github.com/brianlovin/agent-config/blob/1a9819ebf3fee811150fc76cbe177ea4e5f747ff/settings.json
   — `permissions.allow`/`deny`, `model: "opus[1m]"`, `enabledMcpjsonServers`, `statusLine`,
   a populated `enabledPlugins` object (6 plugins from two marketplaces:
   `claude-plugins-official` and a personal `compound-engineering-plugin`),
   `extraKnownMarketplaces` (2 entries with `source: {source: "github", repo: ...}` shape),
   `alwaysThinkingEnabled`, `skipDangerousModePermissionPrompt` — the fullest example found of
   the exact `enabledPlugins`/`extraKnownMarketplaces` shape the design draft's adoption
   step 2 (`/plugin install … --scope project`) would write.
8. `artsy/metaphysics` — https://github.com/artsy/metaphysics/blob/d5357e536c0652806e20810b5c7f05eb33eb955b/.claude/settings.json
   — `permissions.deny` only (`Read(.env)`, `Read(.env.shared)`, `Bash(hokusai:*)`,
   `Bash(aws:*)`), `allow: []` — the closest real-world shape to selftracked's own
   `Bash(sqlite3:*)`-only deny entry.

Hook-event popularity counts (same method caveat): `"SessionStart" filename:settings.json` →
12960; `"PreToolUse" filename:settings.json` → 19712; `"enabledPlugins" filename:settings.json`
→ 19232 (all `gh api search/code`, 2026-09-03).

### B3. How comparable CLI-backed trackers inject instructions

(Full detail gathered by a delegated research pass, sources re-stated here with the citations
that pass verified; not independently re-fetched in this document.)

- **Beads (`bd`)**, github.com/steveyegge/beads — `bd init` **auto-writes** (creates or
  updates) `AGENTS.md` at project root by default; separate `bd setup claude`/`bd setup codex`
  subcommands install harness-specific integrations. Opt-out via `--skip-agents`/`--stealth`
  flags, not opt-in. Source: `github.com/steveyegge/beads/blob/main/README.md`,
  `AGENT_INSTRUCTIONS.md`.
- **Backlog.md**, github.com/MrLesk/Backlog.md — writes `AGENTS.md` by default; a separate
  `backlog agents --update-instructions` command extends the write to `CLAUDE.md`, `AGENTS.md`,
  `GEMINI.md`, and `.github/copilot-instructions.md` together. Interactive `init` **asks** how
  to connect AI tools; non-interactive/scripted `init` auto-writes without asking. Merges into
  existing `AGENTS.md` content rather than overwriting. Source:
  `github.com/MrLesk/Backlog.md/blob/main/CLI-INSTRUCTIONS.md`.
- **Taskmaster AI** (`claude-task-master`), github.com/eyaltoledano/claude-task-master —
  `task-master init` **prompts interactively** for project/profile details, then writes
  dedicated per-IDE rule files (e.g. `.cursor/rules/dev_workflow.mdc`,
  `.cursor/rules/taskmaster.mdc`) plus a `.taskmaster/` working directory. Whether it also
  touches CLAUDE.md/AGENTS.md was **UNVERIFIED** by the research pass (not stated in the
  fetched docs). Source: `github.com/eyaltoledano/claude-task-master/blob/main/docs/tutorial.md`.
- **Aider** `CONVENTIONS.md` — never auto-written; entirely user-authored and loaded only via
  explicit opt-in (`/read`, `--read`, or a `read:` entry in `.aider.conf.yml`). Source:
  `aider.chat/docs/usage/conventions.html`.
- **Atlassian MCP server** (Jira/Confluence), github.com/atlassian/atlassian-mcp-server — does
  not auto-write project files; only *suggests* a copy-paste snippet the user manually adds to
  their own `AGENTS.md` to reduce discovery tool calls. No file-write behavior of its own.
- **Linear MCP** — no evidence of file-injection found; relies on MCP tool-schema descriptions
  alone (**UNVERIFIED** beyond "no evidence found").
- **Graphite (`gt`)/GT MCP** — no evidence of automatic instruction-file writes; Graphite's own
  docs/blog show *users* manually adding gt-stacking guidance to their own CLAUDE.md, not the
  tool doing it. Source: `graphite.com/docs/gt-mcp`, `graphite.com/blog/how-i-got-claude-to-write-better-code`.

**Pattern**: the field splits into auto-write-with-opt-out (Beads, Backlog.md
non-interactive), ask-then-write (Backlog.md interactive, Taskmaster), and never-write
(Aider, the two MCP-based trackers, Graphite). None of the surveyed tools default silently to
"write and never ask" for a *shared* file the way selftracked's current `init` does for
PROMPT.md/AGENTS.md/rules (per `2026-09-01-plugin-distribution-feasibility.md`, not re-verified in this pass) —
the interactive-STAGES direction the owner wants matches the ask-then-write half of the
observed field, not the silent-auto-write half.

### B4. Official Claude Code docs — memory-file precedence, imports, AGENTS.md, plugin limits

All quotes fetched 2026-09-03 from `code.claude.com/docs/en/memory` (redirected from
`docs.claude.com/en/docs/claude-code/memory`, 301) and `code.claude.com/docs/en/plugins-reference`.

**Precedence/location table** (memory page, §"Choose where to put CLAUDE.md files", listed
"from broadest scope to most specific, so a project instruction appears in context after a user
instruction"):

| Scope | Location | Shared with |
|---|---|---|
| Managed policy | `/Library/Application Support/ClaudeCode/CLAUDE.md` (macOS) / `/etc/claude-code/CLAUDE.md` (Linux/WSL) / `C:\Program Files\ClaudeCode\CLAUDE.md` (Windows) | All users in org |
| User instructions | `~/.claude/CLAUDE.md` | Just you, all projects |
| Project instructions | `./CLAUDE.md` or `./.claude/CLAUDE.md` | Team via source control |
| Local instructions | `./CLAUDE.local.md` | Just you, this project (gitignored) |

Load order across the directory tree: *"content is ordered from the filesystem root down to
your working directory... instructions closer to where you launched Claude are read last"*;
within a directory, `CLAUDE.local.md` is appended after `CLAUDE.md`.

**`@import` syntax**: *"CLAUDE.md files can import additional files using `@path/to/import`
syntax. Imported files are expanded and loaded into context at launch... Both relative and
absolute paths are allowed... Imported files can recursively import other files, with a
maximum depth of four hops."* Code-span/fenced-block text is not parsed as an import (backtick
`` `@README` `` stays literal). An import resolving **outside** the working directory triggers
a one-time approval dialog in a project-level file (not for user-scope `~/.claude/CLAUDE.md`/
`~/.claude/rules/`, which are trusted as personal config).

**AGENTS.md, verbatim**: *"Claude Code reads `CLAUDE.md`, not `AGENTS.md`. If your repository
already uses `AGENTS.md` for other coding agents, create a `CLAUDE.md` that imports it so both
tools read the same instructions without duplicating them. You can also add Claude-specific
instructions below the import."* Example given:
```
@AGENTS.md

## Claude Code
Use plan mode for changes under `src/billing/`.
```
A symlink (`ln -s AGENTS.md CLAUDE.md`) is offered as the no-extra-content alternative (needs
elevated privileges on Windows). `/init` (and, with `CLAUDE_CODE_NEW_INIT=1`, more broadly)
reads competing-harness rule files (`.cursor/rules/`/`.cursorrules`,
`.github/copilot-instructions.md`, and — under the new-init flag — `AGENTS.md`,
`.devin/rules/`, `.windsurf/rules/`/`.windsurfrules`, `.clinerules`) and folds relevant parts
into the generated `CLAUDE.md`. `/import` (Claude Code ≥2.1.213) does a one-time append of
another agent's instruction files into the matching `CLAUDE.md`.

**`.claude/rules/`**: *"Rules without `paths` frontmatter are loaded at launch with the same
priority as `.claude/CLAUDE.md`."* Supports symlinks (including a directory symlink) for
sharing rules across projects, and path-scoped conditional loading via YAML frontmatter
(`paths: [...]`, glob syntax, bounded to a shared 1000-pattern/4 MiB expansion budget).
User-level rules (`~/.claude/rules/`) load before project rules.

**Plugin limits, verbatim (plugins-reference)**: *"A `CLAUDE.md` file at the plugin root is not
loaded as project context. Plugins contribute context through skills, agents, and hooks rather
than CLAUDE.md. To ship instructions that load into Claude's context, put them in a skill."*
And on settings: *"Plugins cannot ship permissions or settings entries directly"* — the only
plugin-configurable per-user input is a declared `userConfig` schema (`string`/`number`/
`boolean`/`directory`/`file`), stored under `pluginConfigs` in the user's own `settings.json`,
which the plugin prompts for at enable time rather than writing itself. This directly confirms
two load-bearing claims already made informally in the design draft: F3 ("the skill is the
only plugin-shipped, persistent, auto-discovered instruction carrier... rules cannot be
shipped") and the Q2 premise behind adoption stage 3 ("plugins cannot ship permissions").

**Settings precedence** (`code.claude.com/docs/en/settings`, fetched 2026-09-03, highest first):
managed settings (`managed-settings.json`/MDM/console) → `claude --settings` (CLI, session) →
`.claude/settings.local.json` (project-local, personal) → `.claude/settings.json` (shared
project) → `~/.claude/settings.json` (user, all projects). This is the precedence order any
stage-3 merge (permissions deny, SessionStart hook) must reconcile against: a value already set
at `.claude/settings.local.json` for an adopter would out-rank whatever a stage-3 write puts
into the shared `.claude/settings.json`.

---

## Summary table: variation axis → detection signal (cross-reference)

| Item | Primary variation axis | One-shot detection command |
|---|---|---|
| binary | PATH member, toolchain present | `command -v selftracked`; `which go brew mise asdf` |
| PROMPT.md-class text | root vs. `docs/` vs. plugin-shipped | `test -d docs`; plugin channel is fixed by B4's finding (skill-only) |
| short rule | which host file already exists | `ls CLAUDE.md .claude/CLAUDE.md AGENTS.md .claude/rules .cursorrules .cursor/rules .github/copilot-instructions.md GEMINI.md .windsurfrules .clinerules 2>/dev/null` |
| skill | name collision | `ls .claude/skills/` |
| SessionStart hook | existing hook shape | `jq '.hooks.SessionStart' .claude/settings.json` |
| deny entry | existing permissions shape | `jq '.permissions' .claude/settings.json` |
| git hooks + activation | incumbent hook manager | `git config --get core.hooksPath`; `test -f .husky/pre-commit .pre-commit-config.yaml lefthook.yml`; `test -x .git/hooks/pre-commit` |
| STATE.md | root collision only | `test -f STATE.md` |
| db/dump | dir-name collision only | `test -d .selftracked` |
| .gitignore section | existing section / managed file | `grep -q selftracked .gitignore`; check for a "generated" header |
| docs/work templates | pre-existing, possibly-owned dirs | `test -d docs work`; `git ls-files docs/ work/ \| head` |

