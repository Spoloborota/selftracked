<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# Design draft 2: staged, interactive adoption (TUI-ready) and the binary channel

Date: 2026-09-03. Status: DRAFT for owner discussion, written in READ-ONLY mode. Supersedes the "plugin bundles four binaries" assumption of design draft 1 (docs/research/2026-09-02-plugin-install-design-draft.md); everything else there stands. Sources: 2026-09-03-install-variation-survey.md, 2026-09-03-binary-install-channels.md, 2026-09-03-short-name-strk.md, 2026-09-03-cli-conventions-audit.md, 2026-09-03-usage-telemetry-precedents.md (all in this folder), task #234.

## Principles (owner, 2026-09-03)
- Interactive by design: the user chooses at every stage; only mechanical copying into `.selftracked/` is automatic. The field agrees: no surveyed agent tracker silently writes shared files without asking (Backlog.md interactive and Taskmaster ask-then-write; Beads auto-writes with opt-out; MCP-based tools never write).
- Only the standard Claude Code layouts are pre-designed; anything else falls to a "manual" choice with printed instructions.
- The binary is obtained from a transparent source (tagged release with visible build), not shipped blind.
- `strk` is the invocation name everywhere; `selftracked` names the project.

## Stage model

Each stage = detection → choices (with a recommended default) → action → record. The record of every choice goes to a small JSON under `${CLAUDE_PLUGIN_DATA}` (per-user, survives plugin updates) and, for repo-level choices, into the path dictionary (`paths set`) so `verify` can check them later (#232).

### Stage 0 — Detect
Read-only probes, printed as a summary before any question:
- binary: `command -v strk selftracked`; Go toolchain (`go version`), Homebrew, mise/asdf; writable PATH dirs among `~/.local/bin`, `/usr/local/bin`, `/opt/homebrew/bin`, `$(go env GOPATH)/bin`.
- instruction hosts: `CLAUDE.md`, `.claude/CLAUDE.md`, `AGENTS.md`, `.claude/rules/`, `.cursor/rules`, `.github/copilot-instructions.md`, `GEMINI.md`.
- settings: `.claude/settings.json` present? `hooks.SessionStart` present? `permissions` present?
- git hooks: `core.hooksPath`, `.husky/`, `lefthook.yml`, `.pre-commit-config.yaml`, executable `.git/hooks/pre-commit`.
- collisions: `.selftracked/`, `STATE.md`, `docs/`, `work/`.

### Stage 1 — Binary (skipped when `strk` is already on PATH at a compatible version)
Choices, ordered by provenance strength; the recommended one depends on Stage 0:
1. `go install github.com/Spoloborota/selftracked/cmd/strk@vX.Y.Z` — when a Go toolchain ≥ go.mod exists. Free proxy+sumdb verification; lands in `$GOPATH/bin` (warn if not on PATH). Requires a tag (#226) and a `cmd/strk` main (see §Short name).
2. Verified release download — `curl` the tagged archive for `$(uname -s)-$(uname -m)`, `sha256sum -c checksums.txt`, and `gh attestation verify` when `gh` exists; place into a chosen PATH dir (default `~/.local/bin`); macOS: clear quarantine; ensure exec bit. Requires a goreleaser release with checksums and attestation.
3. Homebrew tap — `brew install Spoloborota/tap/strk`; convenience over channel 2.
4. Manual — print the exact commands and the expected sha256; re-run detection afterwards.
5. Plugin-carried binary — optional later variant, off by default (not bundling keeps the plugin small and avoids blind binaries).
Record: channel, version, path.

### Stage 2 — Repository state (automatic, the only non-interactive stage)
`strk init` writes ONLY `.selftracked/` (db, dump.sql, hooks/, STATE.md, salt) and prints nothing into the root (#234 stage 1). `.gitignore` section: proposed as a diff, applied on confirmation (it is a shared file).

### Stage 3 — Layout (path dictionary)
Choice: keep everything under `.selftracked/` (recommended for repos with their own docs system) or map roots via `paths set` (docs, research, decisions, work). Default answers derive from Stage 0 (`docs/` exists and is tracked → offer it).

### Stage 4 — Instructions injection
Detected hosts decide the menu. Options:
- A. Append a 5-line section to the existing root `CLAUDE.md` (in the wild root CLAUDE.md outnumbers `.claude/CLAUDE.md` roughly 45:1 by GitHub code-search counts, approximate).
- B. Write `AGENTS.md` (or append to it) and add `@AGENTS.md` to CLAUDE.md — the documented import pattern, already common; keeps other harnesses covered.
- C. Write `.claude/rules/strk.md` (always-loaded short rule) — for projects that already use rules/.
- D. Nothing in the repo: rely on the plugin's SessionStart hook (per-session text) and the plugin skill only. Weakest: vanishes when the plugin is disabled.
Each option shows the exact text and diff before writing. PROMPT.md is never written into the repo any more; it ships inside the plugin skill's references and the injected text names it.

### Stage 5 — Claude Code settings
- SessionStart hook: not needed in the repo when the plugin is installed (plugin hooks.json carries it). If the user wants a plugin-free setup, offer to add the hook to `.claude/settings.json` (plain-text output, per #233's root cause).
- `permissions.deny Bash(sqlite3:*)`: plugins cannot ship permissions; offer to merge into `.claude/settings.json` (create if absent, merge if present) — fixes #230's failure mode.
- `enabledPlugins`/`extraKnownMarketplaces` at project scope so teammates get the install prompt.

### Stage 6 — Git hooks
Detection decides:
- no hook manager: offer `git config core.hooksPath .selftracked/hooks` (per clone; remind on every session start while unset — #231).
- husky/lefthook/pre-commit present: offer a one-line chain into the existing manager's config (a `strk gate` invocation) and print it; never rewrite their files silently.
- existing `.git/hooks/pre-commit`: offer the chaining recipe `init` prints today.
Hook scripts must find the binary from a terminal, not only from Claude Code's Bash: they `command -v strk` on the shell PATH — Stage 1 guarantees that when channels 1–4 were used; the plugin-carried variant (5) needs a symlink into a PATH dir, which is why it is off by default.

### Stage 7 — Verify and record
`strk verify` with install-class rules promoted from advisory to reported (#232); print the summary of choices; bookkeeping commit offered.

## Short name `strk` (2026-09-03-short-name-strk.md)
- Already DECIDED (spec §6.1 D3) and already built: `Makefile` `binaries` target produces `bin/strk` as a second build of `cmd/selftracked`; collision check clean (Homebrew, Debian, AUR, PyPI, crates.io, Docker Hub; only a tiny npm library `strk`, not a CLI; no Starknet tool installs a `strk` executable).
- Gaps to close (write mode): usage/version strings hardcode "selftracked" (`internal/cli/dispatch.go:328`, `internal/version/version.go:9`); hooks `command -v selftracked`; README `go install` line; scaffold templates and docs spell `selftracked <verb>`. `go install` names the binary after the `cmd/<dir>` directory → a `cmd/strk` main (or renaming the directory and keeping `cmd/selftracked` as a thin alias) is needed for channel 1. Skill invocation `/selftracked:strk` = plugin `selftracked` + skill dir `strk`.
- Recommendation: option A — `strk` is the primary build target and the only name in invocations; `selftracked` remains as an alias binary/symlink for one release cycle, then documentation-only.

## CLI conventions (2026-09-03-cli-conventions-audit.md) — a task for write mode
Top findings for an agent exploring with `--help`: root help lists 28 bare names without descriptions (F1); `help` word not accepted (F2); no `--version` and `internal/version` is dead code (F3); flags never described beyond the synopsis, no examples (F4); placeholders SLUG/SID/<ref> unexplained (F5); four spellings of the free-text reason flag (F6); `link archive` has no own help (F7); help never points to PROMPT.md/spec (F8); read/write distinction invisible in help (F9). All touch `internal/cli/cli.go` (Sub/Verb need description/example/mutates fields) and `internal/cli/dispatch.go` print sites; F6 touches per-verb files. Spec §6.1 governs conventions → amendment.

## Usage telemetry (2026-09-03-usage-telemetry-precedents.md) — a task outside this epic
Model: Go toolchain telemetry (local counters on by default, upload never automatic; here: export-only). Store outside the tracked dump (XDG state dir), closed-vocabulary fields only (verb, flag names, error codes, rule ids, durations, OS/arch), HMAC with `.selftracked/instance.salt` for any id, honour `DO_NOT_TRACK`. Verb family `strk telemetry status|on|off|show|export|clear`. Hook points exist: `internal/cli/dispatch.go:63` (single dispatcher), `internal/cli/exitmap.go:32` (error classes). `events` table is not a substitute (mutation-only, prose in `detail`). Panic recovery does not exist in `cmd/selftracked/main.go` → new scope.

## Open questions for the owner
Q1. Plugin-carried binary as an option at all (kept off by default) or dropped entirely?
Q2. `cmd/strk` as the module's main package (breaking `go install .../cmd/selftracked` paths) or keep both mains?
Q3. Does the TUI live in the Go binary (`strk adopt`, Bubble Tea) or in the plugin skill (agent-driven prompts through Claude Code's AskUserQuestion)? The skill route needs no new dependency and matches "install driven by prose"; the Go route works without Claude Code.
Q4. Telemetry: local-on-by-default with export-only, or opt-in entirely?

## Q1-Q4 after dedicated research (2026-09-03, main-loop adjudication of q1..q4-*.md)

Q1 (plugin-carried binary) — DISSOLVED as a default: never bundle by default (git-history growth ≈48 MB/version, weakest provenance: a marketplace install verifies only the git commit, not how the binary was built; Anthropic's own patterns are PATH-prerequisite or fetch-into-CLAUDE_PLUGIN_DATA; LFS is fetched by marketplace clones so it does not help). Residual scope call: ship only the fail-open shim now (bin/strk → PATH → CLAUDE_PLUGIN_DATA/bin → print install instruction, exit 0); an `archive`-sourced opt-in variant can be added later without redesign. Recommendation: shim only, defer.

Q2 (cmd layout) — main-loop correction of the subagent: the Makefile builds two binaries from ONE main (`cmd/selftracked`); `go install` therefore yields only `selftracked` today, so nothing "already delivers" strk on that channel. Options: A rename dir (churn in Makefile/README/spec/CI), B add `cmd/strk` second main after hoisting run() into an exported entrypoint (small), C strk only via installers, D argv[0]-aware usage/version (independent, always do). Recommendation: B + D; spec §6.1 wording flips to "invocation name strk; selftracked = same binary under the full name" → amendment (the owner's direction already implies it).

Q3 (where the interaction lives) — α (Go TUI with huh/bubbletea) RULED OUT: Claude Code's Bash has no TTY, `claude -p` has no question UI, 27 transitive deps against the project's no-new-dependency practice. Residual: β skill-only vs γ skill + thin non-TUI prompt loop over a JSON detect/plan/apply API. Recommendation: γ — the JSON API is needed for the skill anyway; the prompt loop is cheap and matches Beads/Backlog.md/Taskmaster's shape (interactive + fully non-interactive flags); it keeps non-Claude-Code harnesses (Codex, Cursor, CI) adoptable.

Q4 (telemetry default) — (ii) full opt-in is dominated by (i). Residual (i) vs (iii): Go's opt-in upload drew ~100 unprompted users and ~1800 after prompting, so export-only under-delivers cross-project data; but an endpoint brings the reputational/maintenance cost every opt-out tool has paid (Fedora proposal withdrawn; Go reversed to opt-in upload). Recommendation: ship (i) now (local counters on, DO_NOT_TRACK honoured, export verb); decide (iii) separately when an endpoint design exists.

### Owner rulings 2026-09-03 on Q1/Q2
- Q1: do NOT carry the binary in the plugin; the install stage obtains it (go install / verified release / brew / manual). The plugin keeps only the fail-open shim `bin/strk`.
- Q2: option A. No backward compatibility at this stage (Owner ruling (by meaning): "we don't need backward compatibility, we need a short-form binary name"). Rename `cmd/selftracked` → `cmd/strk`; one binary, one name; Makefile drops `bin/selftracked`; spec §6.1 wording becomes "Binary `strk`; `selftracked` is the project name" via amendment. Project-name uses stay: module path, `.selftracked/`, plugin name, `SELFTRACKED_*` env (open: rename env to `STRK_*`?).
- Q3: option β, clarified. The dialogue lives in the plugin skill (agent asks through Claude Code's question UI); the mechanical stages are verbs of the binary (`strk adopt detect --json`, `strk adopt apply <choice>`), which is the "automated part" the owner named, not an extra layer. No terminal prompt loop, no TUI framework; a non-Claude-Code path can be added later over the same verbs if ever needed.
- Q4: option (i) — local counters on by default, nothing ever transmitted automatically, `strk telemetry status|on|off|show|export|clear`, `DO_NOT_TRACK` honoured, storage outside the tracked dump, closed-vocabulary fields only. An upload leg is a separate future decision, not part of this task.
- Q3 amended (owner, 2026-09-03): NO `adopt detect/apply` verbs — the agent conducts the stages and edits adopter-owned files with the harness's own tools; the binary contributes only `init` (narrowed to creating the instance: schema, meta seed, path dictionary, dump, STATE.md, hooks, clone guard — verified in internal/scaffold/scaffold.go, it is not a copy), `paths set`, `config` (records the choices in meta) and `verify`'s install partition (#232) as detection and closing gate. `init` stays (it creates a database, nothing to copy); renaming it is open (e.g. `strk new`).
- Naming (owner, 2026-09-03): the verb stays `init` — the recognised word for "create an empty instance here" (git/npm/terraform/cargo init); no backward-compatibility baggage; a rename would only add rider edits. `strk new` rejected.

## Round-4 forks, main-loop adjudication (2026-09-03)
Dissolved by facts or prior rulings (adopted as recommended): release D1 brews (casks drop Linux), D3 version check not auto-commit (rule 6: CI never pushes), D4 rehearsal rc tag, D5 attest archives only, D6 SSH-sign tags (repo already signs commits); plugin-texts D3 working-loop skill stays model-invocable, D4 extend the closed config key list with adopt.* keys in the plugin amendment (verified: dict.go:719, load/meta.go:27 — only option that works), D5 keep install id selftracked@selftracked; help D3 help-only fix for link archive now (structural change parked), D4 the --reason/--resolution → --why rename is its own amendment+story, D5 --note stays distinct (two roles).
Surviving for the owner: R-D2 brew at v0.1.0 or deferred (rec. defer: the only standing secret); P-D1 session hook in untracked repos silent / always / startup-only (rec. silent; proposal delta 8 must follow); P-D2 hook prints rule+state every session vs state only (rec. rule+state); H-D1 `hint` key in the error JSON (rec. yes, bounded ≤120 B, omitempty, rule in §6.1); H-D2 bare `strk` prints help exit 0 instead of refusing (rec. yes).
