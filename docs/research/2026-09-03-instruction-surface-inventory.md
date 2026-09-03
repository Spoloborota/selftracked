<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# Findings: the instruction surface an AI agent sees in an adopted repo

Date (UTC, `date -u`): 2026-09-02 20:40:37

Scope: by which channels does an agent working in an adopting repository
learn how to use `selftracked`, and what each channel contains. Builds on
`docs/research/2026-09-01-plugin-distribution-feasibility.md` (what `init`
writes) — this document does not repeat that inventory, only cites it where
relevant. Does not propose a plugin design.

Verified in this repo: this repo's own `PROMPT.md`, `AGENTS.md`,
`.claude/rules/selftracked.md`, `.claude/skills/selftracked/SKILL.md` are
byte-identical to the `internal/scaffold/templates/*` sources (`diff`, exit
0) — selftracked is self-hosted and has not hand-edited these. So "template"
and "this repo's copy" are the same content everywhere except `.claude/settings.json`
(this repo's copy has two extra deny entries and a `Stop` hook the scaffold
template does not write — see channel 8) and `STATE.md`/`PROMPT.md`'s literal
byte sizes (generated content is the same shape, current data differs).

---

## 1. `PROMPT.md`

- **Template**: `internal/scaffold/templates/PROMPT.md`, 401 lines / 20730 bytes
  (`wc -l -c`, verified). This repo's generated copy: identical, 401 lines /
  20730 bytes (`ls -la PROMPT.md`: `20730 Aug 29 22:09`).
- **staticFiles wiring**: `internal/scaffold/scaffold.go:69`
  `{"templates/PROMPT.md", promptTarget}`, `promptTarget = "PROMPT.md"` at
  `internal/scaffold/scaffold.go:40` (cited in the init inventory).
- **Contents (headings, `grep -n '^#' internal/scaffold/templates/PROMPT.md`)**:
  ```
  1:# selftracked — agent instructions
  8:## Running the tool
  45:## The working loop
  66:### Reconciling dump divergence (§8.4)
  131:## Where new work goes
  157:## Sync (§8.4)
  168:## The rule (§11.2)
  194:## Verbs
  259:## Status vocabulary
  277:## When a verb refuses because the epic is closed
  312:## The language of what you write
  344:## Durable-doc authoring rules
  382:## Conventions
  391:## Privacy & publication
  ```
  This is the full verb catalog, the state-changes-only-through-verbs rule
  (mirrors channel 4), the divergence-reconciliation procedure, the
  new-work classification rule, the closed-epic refusal-route catalog, the
  authoring-language default, and durable-doc rules (anchored numbers,
  dated filenames — spec §9 lines 3192-3204). It is the single most
  comprehensive channel.
- **Who reads it and when** (spec, `docs/v0-spec.md:3148-3150`):
  PROMPT.md carries three "operating sections, each answering a question a
  fresh agent otherwise pays for in its first hour" (amendment
  `contract-answers-the-first-hour`) — i.e., read once, early in a session,
  on-demand rather than auto-injected (nothing auto-loads all 401 lines;
  SKILL.md and AGENTS.md both point at it by reference instead of quoting
  it). Spec `docs/v0-spec.md:3102-3103`: `init` creates "PROMPT.md" among
  the generated docs, content "specified in the implementation plan" (not
  the spec text itself for the byte-for-byte contents — the template file
  is the source of truth).
- **Repo-specific or generic**: entirely **generic** — no repo paths, no
  state numbers, no instance identity. Confirmed by the byte-identical diff
  above between the shipped template and this long-lived repo's own copy.
- **Duplicated by**: `.claude/rules/selftracked.md` (channel 4) restates the
  verbs-only rule (a strict subset, ~14 lines vs PROMPT.md's `## The rule
  (§11.2)` section); `AGENTS.md` (channel 2) is an even shorter pointer that
  says "See PROMPT.md" explicitly; `SKILL.md` (channel 3) restates the
  working-loop steps in imperative numbered form, again pointing back at
  PROMPT.md's named subsections by title (e.g. "Where new work goes",
  "When a verb refuses because the epic is closed").

## 2. `AGENTS.md`

- **Template**: `internal/scaffold/templates/AGENTS.md`, 15 lines / 621
  bytes (`wc -l -c`, verified). This repo's copy: identical, 621 bytes.
- **Full content** (verified, quoted verbatim):
  ```
  # AGENTS.md

  This repository tracks its own work with **selftracked**. Whatever harness
  you run under:

  - **Read the state first.** Run `selftracked prime --json` at the start of a
    session for the current epics, ready work, blocked questions, and totals.
    `STATE.md` is the human-readable projection.
  - **Change state only through verbs.** Never touch `.selftracked/db.sqlite`
    or hand-edit `.selftracked/dump.sql`. See `PROMPT.md` for the full rule
    and the verb catalog.
  - **Never answer product-owner questions.** Raise them (`story block
    --reason`, an IN-REVIEW task) instead.

  Full instructions: `PROMPT.md`.
  ```
- **Purpose** (spec, `docs/v0-spec.md:3102-3103`): explicitly "a short
  harness-agnostic pointer: the verbs, the rule, `prime`; content specified
  in the implementation plan" — i.e. AGENTS.md's job by design is to be the
  minimal cross-harness entry point (it doesn't assume Claude Code / hooks
  / skills exist), deferring everything to PROMPT.md.
- **When read**: `AGENTS.md` is a de facto convention some coding agents
  auto-read at session start (not specific to Claude Code — no hook or
  settings.json wiring points at it; nothing in `.claude/settings.json`
  references it). Within this repo's own Claude Code setup it is not
  auto-injected — only `prime --json` via the SessionStart hook is.
- **Repo-specific or generic**: generic, verified identical between
  template and this repo's file.
- **Duplicated by**: fully redundant with the top of `.claude/rules/selftracked.md`
  and with PROMPT.md's "Running the tool"/"The rule" sections — same three
  bullets in miniature (prime first, verbs-only, never answer PO
  questions).

## 3. `.claude/skills/selftracked/SKILL.md`

- **Template**: `internal/scaffold/templates/claude_skill.md`, 96 lines /
  5704 bytes (`wc -l -c`, verified). This repo's copy: byte-identical
  (`diff`, exit 0).
- **Frontmatter** (verified, lines 1-4 of the template):
  ```yaml
  ---
  name: selftracked-loop
  description: The selftracked working loop — how to prime, refine the backlog, pick and execute a story, and close out a session. Invoke at the start of any work session on a selftracked repo.
  ---
  ```
  This is the exact trigger text the Claude Code skill-matcher sees; it is
  what makes the skill self-inject at session start via natural-language
  match on "start of any work session on a selftracked repo" (this session's
  own transcript shows the `selftracked` skill firing under exactly this
  description, listed among available skills).
- **Content shape**: six numbered steps (`prime` → divergence check →
  backlog refinement → pick → execute → epic-end close → session-end
  bookkeeping commit), plus a "Drift rule" section and a "When the product
  owner is absent" section. It is the fullest procedural restatement of the
  spec's §11.3 "Skill" contract (`docs/v0-spec.md:3825-3849`, verified read)
  — the spec text and the SKILL.md content match almost clause-for-clause
  (divergence-is-a-decision-not-a-command, backlog refinement trigger
  `totals.triage > 0`, the pick rule keyed on `epics_active[]`/`stories.next`,
  the new-work classification, the bookkeeping-commit closer).
- **References**: explicitly names `PROMPT.md` (for "Where new work goes")
  and cites `.selftracked/dump.sql`/`STATE.md`/verb names throughout; does
  not quote PROMPT.md, it points at named subsections by title.
- **Repo-specific or generic**: generic — no repo state, only verb/field
  names from the stable JSON contract (§11.1).
- **Duplicated by**: this is the fullest working-loop text; `.claude/rules/selftracked.md`
  duplicates only its "verbs-only" clause; `PROMPT.md`'s `## The working
  loop` section (spec-cited at lines 45-130 of the template, not quoted
  here in full) covers much of the same ground from the generated-doc side
  — SKILL.md is the imperative/procedural rendering, PROMPT.md is the
  reference/rule rendering of the same underlying loop (spec §11.3 is
  explicit that the skill "points at the generated contract's two branches"
  rather than restating them for the divergence case).

## 4. `.claude/rules/selftracked.md`

- **Template**: `internal/scaffold/templates/claude_rule.md`, per the init
  inventory, 1611 bytes; this repo's copy is byte-identical (`diff`, exit
  0) and matches this project's own `.claude/rules/selftracked.md` used to
  govern this very session (quoted in the system prompt above).
- **Full content** (verified against `internal/scaffold/templates/claude_rule.md`,
  quoted verbatim):
  ```markdown
  # selftracked: state changes only through verbs

  This repository's work is tracked in `.selftracked/`. Obey these rules:

  - **Never** run `sqlite3` against `.selftracked/db.sqlite`, and **never**
    hand-edit `.selftracked/dump.sql` or `STATE.md`. All state changes go
    through `selftracked` verbs (see `PROMPT.md`). Raw reads are allowed but
    the read verbs (`list`, `show`, `log`, `prime`) are cheaper.
  - **Two verbs read like readers and are not.** `criteria check` is a WRITE
    verb: on a non-terminal epic it records each runnable criterion's
    evidence and an events row, and its tail regenerates the tracked
    `.selftracked/dump.sql` and `STATE.md`; only on a terminal epic is it
    report-only and records nothing. `state` changes no tracker row but
    rewrites the tracked `STATE.md`. The verbs that write neither a tracker
    row nor a tracked file are `list`, `show`, `log`, `prime`, `ready`,
    `stale`, `verify`, `rel tree`, `rel cycles`, `epic list`, `epic show`,
    `paths ls` and `config ls` — a read-only mandate means those.
  - **Never answer a product-owner decision yourself.** Move the question
    task to `IN-REVIEW` and `story block --reason` the affected story; the
    owner answers.
  ```
- **Mechanism**: a `.claude/rules/*.md` file is a Claude Code "rule" —
  auto-loaded into every session's system context for this repo (verified
  functionally: this exact text appears verbatim in this session's own
  system-reminder block under "Contents of
  `.claude/rules/selftracked.md`
  (project instructions, checked into the codebase)"). Unlike SKILL.md
  (trigger-matched) and PROMPT.md (read on demand), this is **unconditional,
  every session, no invocation needed**.
- **Repo-specific or generic**: generic.
- **Duplicated by**: the "never sqlite3 / never hand-edit" clause is
  restated in AGENTS.md, SKILL.md step 1's opening framing, and PROMPT.md's
  `## The rule (§11.2)` section; the "never answer PO decisions" clause is
  restated in AGENTS.md and SKILL.md's "When the product owner is absent"
  section. This is the **only** channel that spells out the "two verbs
  read like readers and are not" (`criteria check`, `state`) nuance and the
  explicit read-only-verb list — that content exists nowhere else verbatim.

## 5. SessionStart hook (`.claude/settings.json`) and `prime` output

- **Hook command** (template, `internal/scaffold/templates/claude_settings.json`,
  per the init inventory; this repo's own `.claude/settings.json` carries
  a near-identical but not identical command string — see divergence note
  below):
  ```sh
  sh -c 'selftracked prime --json 2>/dev/null || { selftracked load >/dev/null 2>&1 && selftracked prime --json; } || echo "{\"error\":\"selftracked state unavailable\",\"hint\":\"run selftracked load (if load refuses a newer dump, upgrade selftracked); see .selftracked/dump.sql\"}"'
  ```
  Spec-normative copy at `docs/v0-spec.md:3520-3522` (§11.1), matches the
  template. **This repo's actual `.claude/settings.json` hint text differs**
  from both (verified by reading the file directly): `"install selftracked
  (go install ./cmd/selftracked) and run selftracked load; see
  .selftracked/dump.sql"` — a locally hand-tuned hint, not the scaffold
  template's wording. This repo's settings.json also carries two extra
  `deny` entries (`Bash(git push:*)`, `Bash(git push)` — not in the scaffold
  template's deny list of just `Bash(sqlite3:*)`) and an additional `Stop`
  hook (`python3 .claude/hooks/assertion_check.py`) that the generic
  template does not write at all. These are repo-specific customizations
  layered on top of what `init` scaffolds, not part of the generic channel.
- **Three branches** (spec `docs/v0-spec.md:3525-3538`, verified read):
  healthy `prime --json` (common case); `load` then `prime --json` (fresh
  clone / missing DB); static error JSON (unreadable/irreconcilable state,
  or a dump requiring a newer binary than the fallback `load` can bootstrap).
- **`prime` (text mode)** — verified by running `bin/selftracked prime` in
  this repo: 1402 bytes total, a compact per-epic digest (goal line +
  `(unmet criteria: N)` + `→ next: SID [STATUS]`) followed by one summary
  line (`sprint goals: 1 · ready: 14 · triage: 11 · in review: 2 · stale: 0
  · parked: 8`). This is the **human digest**, explicitly "outside this
  stable contract" (spec `docs/v0-spec.md:3587`).
- **`prime --json`** — verified by running `bin/selftracked prime --json`
  in this repo: 2163 bytes, one JSON object. Top-level fields present in
  this repo's actual output: `instance`, `epics_active[]` (with nested
  `stories{done,in_progress,planned,ready[],blocked[],next}`,
  `criteria_unmet`), `epics_paused[]`, `epics_backlog[]`, `ready[]`,
  `triage[]`, `in_review[]`, `stale[]`, `sprint_goals[]`, `notices[]`,
  `totals{}`, `dump_divergence`, `dump_requires_newer_binary`. This is the
  **stable contract** (spec `docs/v0-spec.md:3540-3610`, verified read) —
  field-by-field normative definitions, ordering guarantees, and the
  explicit bound "Note/verdict/reason/DoD text never rides in `prime`" so
  the payload stays O(active) not O(history) (D15).
- **When read**: JSON form fires automatically every session (SessionStart
  hook, unconditional); text form is what a human or an agent gets by
  running `prime` manually mid-session (e.g. SKILL.md step 1 tells the
  agent to run `selftracked prime --json` explicitly, not to rely solely on
  the hook's auto-fired copy — the hook's payload lands in session-start
  context, but the loop re-invokes it as a live check).
- **Repo-specific**: entirely — this is the one channel that is **never**
  generic; it's a live snapshot of this repo's own tracker state (epic
  names, goals, counts, story ids).
- **Duplicated by**: `STATE.md` (channel 6) is a derived, git-tracked
  projection of the same underlying data (see channel 6); SKILL.md
  describes *how* to interpret the JSON fields but carries no data itself.

## 6. `STATE.md`

- **Regenerated by**: `selftracked state` verb (also regenerated as part of
  `criteria check`'s tail per `.claude/rules/selftracked.md`'s "two verbs
  read like readers" bullet, and by the pre-commit hook — see channel 7).
- **This repo's current file** (`STATE.md`, verified read, 29 lines / 3825
  bytes): four sections — `# Project state` (one-line generation notice:
  "Generated by `selftracked state`; do not hand-edit (the pre-commit hook
  regenerates it)."), `## Active epics` (goal text + story counts per
  active epic, mirrors `prime`'s `epics_active[]`), `## Task queue` (open /
  in review / needs triage counts, mirrors `prime`'s `totals{}`), `##
  Recent activity` (a dated worklog/events tail — the one thing `prime`
  explicitly excludes per spec `docs/v0-spec.md:3607-3610`, "Note/verdict/
  reason/DoD text never rides in `prime`... that exclusion is part of what
  keeps `prime` output O(active), never O(history)").
- **Relation to `prime`**: STATE.md is git-tracked (committed, reviewable
  in diffs, survives outside a live Claude Code session), `prime --json`
  is not persisted anywhere — it's process output only, consumed live by
  the SessionStart hook or a manual invocation. STATE.md is described in
  AGENTS.md as "the human-readable projection" of the same state `prime`
  reports. STATE.md additionally carries the Recent-activity history tail
  that `prime` deliberately omits — the two channels are complementary,
  not fully redundant.
- **Repo-specific**: entirely (like `prime`, this is live tracker data, not
  generic prose).
- **Bounding**: spec `docs/v0-spec.md:3612-3619` (verified read, same
  clause governing `prime`): every rendered value in STATE.md, "including
  its Recent-activity section," is clipped at the same bounds as `prime`'s
  JSON (1024 runes for prose-class values, §4's identifier bounds for
  ids/slugs).

## 7. Tracked git hooks: `.selftracked/hooks/pre-commit` / `post-commit`

- **Templates**: `internal/scaffold/templates/hooks/pre-commit` (2003
  bytes) and `hooks/post-commit` (2898 bytes), per the init inventory
  sizes; content read directly from the template files in this pass.
- **`pre-commit`** (verified full read): a POSIX sh script that (1) no-ops
  with a warning if the `selftracked` binary isn't on PATH; (2) honors
  `SELFTRACKED_SKIP=1` as a recorded one-time bypass via `selftracked gate
  skip-mark`; (3) runs `selftracked verify --fast --quiet` and fails the
  commit (exit 1) on RED or on a non-zero/non-one return code (treated as
  "did not complete", also non-bypassable); (4) checks `selftracked prime
  --json` for `"dump_divergence":true` and refuses the commit with a
  message naming both recovery directions (`load --force` vs `dump` +
  `verify`) if so; (5) on success, regenerates `selftracked dump` and
  `selftracked state`, `git add`s both, and runs `selftracked stale --since
  HEAD` (non-fatal, `|| true`). This is the channel that actually
  **enforces** the "state only through verbs" rule at commit time — every
  other channel (rules.md, AGENTS.md, SKILL.md, PROMPT.md) is advisory
  prose an agent could ignore; this hook is the one that can block a
  commit.
- **`post-commit`** (verified full read): warn-only (spec-documented in
  its own header comment: "A post-commit cannot fail a commit... every
  path exits 0"). Two checks: (a) INV-434 "untraced production commit" —
  if the commit touches a path matching `meta.production_globs` and the
  commit message names neither `#NN` nor a known epic slug, print a
  yellow warning; (b) INV-435 "bypassed pre-commit signature" — if the
  committed `.selftracked/dump.sql` blob's sha256 doesn't match the
  `.selftracked/dump.hash` sidecar, warn that `git commit -n` skipped the
  hook chain and left a stale dump.
- **Activation is not automatic** — confirmed via the prior init inventory
  (`internal/scaffold/activate.go`): `init` only **prints advice** (either
  the takeover command `git config core.hooksPath .selftracked/hooks` on a
  clean repo, or a chaining recipe into an existing `.git/hooks/pre-commit`
  / `post-commit` when incumbent hooks exist), plus the trust note
  "(repo-tracked hooks execute on your machine — enable only on repos you
  trust.)" The owner/adopter must run the command themselves; nothing in
  the Claude Code layer (rules/skill/settings.json) re-issues or enforces
  that activation — it is a one-time git-config step outside the
  instruction-surface channels this document inventories.
- **Repo-specific or generic**: the **scripts themselves** are generic
  (identical for every adopter, gitignored-adjacent but actually tracked —
  spec `docs/v0-spec.md:3072`: `hooks/  # tracked — generated git hooks`).
  What they *read* (`production_globs`, epic slugs, dump state) is
  repo-specific, but the logic is not.
- **Duplicated by**: nothing else in the instruction surface enforces
  anything — every other channel is read/prose-only. The hooks are the
  unique enforcement channel.

## 8. Permissions / deny entries in scaffolded `.claude/settings.json`

- **Template** (per init inventory, full JSON quoted there): `permissions.deny`
  = `["Bash(sqlite3:*)"]` only. Combined with the SessionStart hook block
  under `hooks.SessionStart`.
- **This repo's actual file** (verified direct read, quoted above in
  channel 5) carries three deny entries — `Bash(sqlite3:*)`,
  `Bash(git push:*)`, `Bash(git push)` — and an added `Stop` hook running
  `.claude/hooks/assertion_check.py`. The two extra `git push` denies and
  the `Stop` hook are **not** part of the generic scaffold template; they
  are this repository's own local hardening (mirrors this project's
  CLAUDE.md non-negotiable #6, "commit freely, never push"), layered on
  after `init` ran. A plugin/skill design should treat only the
  `Bash(sqlite3:*)` deny as the generic, template-sourced entry.
- **Purpose of the generic deny**: blocks the one command class that would
  let an agent bypass every other channel's "never touch the DB directly"
  rule at the tool-permission layer, rather than relying solely on prose
  (rules.md) or a git-time gate (pre-commit hook) — a third, earlier line
  of enforcement.
- **Repo-specific or generic**: the `Bash(sqlite3:*)` deny + SessionStart
  hook block are generic; the extra deny entries and Stop hook seen in
  this repo are local additions, not scaffold output.

## 9. Spec §9/§11 normative statements

Grep results (`docs/v0-spec.md`, verified):

- `docs/v0-spec.md:3075`: repo-layout diagram lists `PROMPT.md            #
  agent instruction generated by init`.
- `docs/v0-spec.md:3102-3104`: `init creates ... PROMPT.md, STATE.md,
  AGENTS.md (a short harness-agnostic pointer: the verbs, the rule,
  `prime`; content specified in the implementation plan), `.claude/`
  files (§11), hooks, and `.gitignore` entries`.
- `docs/v0-spec.md:3148-3191`: PROMPT.md's three "operating sections"
  (Running the tool / When a verb refuses because the epic is closed / The
  language of what you write), each justified as "a question a fresh agent
  otherwise pays for in its first hour."
- `docs/v0-spec.md:3192-3204`: PROMPT.md's three "durable-doc authoring
  rules," explicitly labeled "authoring guidance in a generated instruction
  file, not gated conventions" — i.e. normative in prose only, not
  mechanically enforced (doc-lint for prose is a stated v0 non-goal, §1.1).
- `docs/v0-spec.md:1464-1465`: WIP=1-per-epic and backlog-refinement are
  explicitly called "the skill's job" — the spec assigns cross-epic
  discipline and the triage loop to the skill channel specifically, not to
  PROMPT.md or the rule.
- `docs/v0-spec.md:1475-1476`: architecture diagram — "Claude Code
  integration (thin): SessionStart prime hook · git pre/post-commit hooks
  · rule (verbs-only) · skill" — the spec's own four-channel taxonomy,
  explicitly labeled "thin."
- `docs/v0-spec.md:3516-3849` (§11 "Claude Code integration layer (v0)"):
  three subsections — 11.1 SessionStart hook + `prime` contract (channel
  5), 11.2 Rule (channel 4), 11.3 Skill (channel 3) — AGENTS.md and the
  git hooks are *not* given their own §11 subsection; they're covered
  under §9 (repo layout/init) instead. This is the spec's own channel
  boundary: §11 is specifically the three Claude-Code-native channels
  (hook, rule, skill), while PROMPT.md/AGENTS.md/hooks are treated as
  init-time scaffolding under §9.
- No `docs/v0-spec.md` hits for `"SKILL"` as a literal filename outside
  the two lines already cited (`1148`, `4042`) — the spec discusses the
  skill's *behavior* (§11.3) far more than the file `SKILL.md` by name;
  `4042` is a path-enumeration line listing
  `.claude/skills/selftracked/SKILL.md`, `.claude/rules/selftracked.md`
  among files a step names (not independently read in this pass — flagged
  UNVERIFIED for its surrounding context, since only the grep line was
  seen, not the full paragraph).

---

## Generic vs repository-specific split

**Identical for every adopter (candidate to live inside a plugin, not
copied per repo)**:

- `PROMPT.md` template body (20730 bytes) — confirmed byte-identical to
  this long-lived repo's own copy; no repo state inside it.
- `AGENTS.md` template body (621 bytes) — same confirmation.
- `.claude/skills/selftracked/SKILL.md` template body (5704 bytes) —
  same confirmation; frontmatter `name`/`description` (the trigger text)
  is also generic.
- `.claude/rules/selftracked.md` template body (1611 bytes) — same
  confirmation.
- The **generic** part of `.claude/settings.json`: the SessionStart hook
  command shape (`prime --json` / fallback `load` / static error JSON)
  and the `Bash(sqlite3:*)` deny entry.
- Both git hook **scripts** (`.selftracked/hooks/pre-commit`,
  `post-commit`) — the logic is identical for every adopter; only the
  data they read at run time (`production_globs`, epic slugs, dump
  contents) is repo-specific.
- The `core.hooksPath` activation **advice text** printed by `init`
  (takeover command / chaining recipe / trust note) — generic wording,
  though the act of running it is a one-time per-repo step.

**Must be per repository (cannot be plugin-generic content)**:

- `prime` output, both text and `--json` — live snapshot of this repo's
  own epics, stories, counts, instance id.
- `STATE.md` — derived, git-tracked projection of the same live data,
  regenerated by verbs/hooks, never templated.
- The `.selftracked/` database, dump, salt, and hash sidecar — per-repo
  state by construction (spec `docs/v0-spec.md:3066-3071`).
- This repo's own settings.json customizations beyond the scaffold
  (extra `git push` denies, the `Stop` assertion-check hook) — local
  hardening layered after `init`, not generic template output; a plugin
  design should not assume these travel with every adopter.
- Whatever `core.hooksPath` value is actually configured (or an
  incumbent-hook chaining edit) — a real git-config/file mutation `init`
  only advises, never performs, so it is per-repo state regardless of how
  generic the advice text is.

## Cross-channel duplication map

- "State only through verbs / never sqlite3 / never hand-edit dump.sql" —
  stated in AGENTS.md, `.claude/rules/selftracked.md`, SKILL.md (implicitly,
  step 1's framing), and PROMPT.md's `## The rule (§11.2)` section: **four**
  channels carry this one rule in overlapping wording.
  `.claude/rules/selftracked.md` is the only one of the four that also
  states the "two verbs read like readers and are not" nuance and the
  explicit read-only-verb list.
- "Never answer a product-owner decision" — AGENTS.md, `.claude/rules/selftracked.md`,
  SKILL.md's "When the product owner is absent" section: **three** channels.
- The working-loop procedure (prime → triage → pick → execute → close →
  bookkeeping commit) — SKILL.md (imperative, full detail) and PROMPT.md's
  `## The working loop` section (reference form) both carry it; spec §11.3
  is the third (normative) copy, matching SKILL.md almost clause-for-clause.
- `prime`'s live data — duplicated between the JSON contract (channel 5,
  ephemeral, process output) and STATE.md (channel 6, git-tracked,
  persistent projection minus history, plus a Recent-activity tail
  `prime` deliberately excludes).
