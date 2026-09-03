<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# Design draft 3: the actual texts the plugin carries

Date (UTC): 2026-09-03T10:29:40Z. Status: DRAFT for owner review, written in
READ-ONLY mode (no repository file was created or changed except this one).
These are the *files themselves*, ready to be lifted into `plugin/` by an
implementing story — not a description of them.

Sources read for this draft:
`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md` (deltas 4, 7, 8, 9),
`2026-09-03-plugin-install-stages-and-rulings.md` (stages 0–7 and the owner rulings at its end),
`2026-09-03-install-variation-survey.md` (Task A probes, B1 placement counts, B3 field
practice), `2026-09-03-instruction-surface-inventory.md` §1/§4,
`2026-09-03-binary-install-channels.md` §6 (the `claude-code-harness` shim
precedent and `${CLAUDE_PLUGIN_DATA}` semantics),
`docs/research/2026-09-01-plugin-distribution-feasibility.md` §5 (the #233 root
cause), `internal/scaffold/templates/{claude_skill.md,claude_rule.md,AGENTS.md,claude_settings.json,PROMPT.md}`,
`internal/scaffold/activate.go` (the chaining recipe, quoted verbatim below),
and the Claude Code docs for
[skills](https://code.claude.com/docs/en/skills),
[hooks](https://code.claude.com/docs/en/hooks) and
[plugins-reference](https://code.claude.com/docs/en/plugins-reference)
(fetched 2026-09-03).

Naming convention obeyed throughout: **`strk`** is the invocation;
**`selftracked`** is only the project, the plugin, the `.selftracked/`
directory and the Go module path.

---

## Facts this draft stands on (each verified in this pass)

- **`${CLAUDE_PLUGIN_ROOT}` and `${CLAUDE_PLUGIN_DATA}` are substituted in a
  plugin skill's markdown content and in its `allowed-tools` Bash rules**
  (skills doc, "Available string substitutions"); in hooks they are
  substituted anywhere in the command *and* exported to the spawned process as
  the environment variables `CLAUDE_PROJECT_DIR`, `CLAUDE_PLUGIN_ROOT`,
  `CLAUDE_PLUGIN_DATA` (hooks doc).
- **SessionStart matcher values**: `startup`, `resume`, `clear`, `compact`,
  `fork` (hooks doc, matcher-patterns table).
- **SessionStart stdout**: "Claude Code adds plain-text stdout as context that
  Claude can see and act on"; stdout that *starts with `{` and ends with `}`*
  is parsed as the hook-output protocol and undefined keys are dropped. This is
  the measured root cause of **#233** (feasibility §5: the debug log's
  `Hook JSON output had unrecognized keys (ignored): instance, epics_active, …`,
  identical from a plugin hook and from a repo's own `.claude/settings.json`
  hook on 2.1.252). **Therefore every byte the hook prints must be plain text
  and must never begin with `{`.**
- **Plugin skill invocation name**: `plugin/skills/<dir>/SKILL.md` →
  `/<plugin>:<dir>`, and a frontmatter `name` replaces the *last segment*
  (skills doc, "How a skill gets its command name"). So `name: strk` under
  `plugin/skills/strk/` gives `/selftracked:strk`, and `name: adopt` gives
  `/selftracked:adopt`.
- **Supporting-file convention**: the skills doc's own example is a `SKILL.md`
  plus sibling `reference.md` / `examples.md` and a `scripts/` subdirectory,
  referenced from the body by relative markdown link, with the tip "Keep
  `SKILL.md` under 500 lines. Move detailed reference material to separate
  files." A `references/` **subdirectory is not the doc's literal example** —
  it is a common convention (this machine's own bundled skills use it) and is
  chosen here for a 20 KB file; the doc sanctions the shape, not the name.
- **Plugins cannot ship permissions or settings entries** (plugins-reference) —
  which is why `permissions.deny` stays an adoption stage.
- **`config set` today accepts a CLOSED list of three keys**:
  `internal/verb/dict.go:719` — `"%q is not a configuration key; the closed
  list: idle_days, prime_cap, production_globs"`. **The four `adopt.*` keys
  proposed below do not exist and cannot be written by today's binary.** See
  "Decisions for the owner", D4.
- **`claude-code-harness` shim precedent** (findings-binary-install-channels
  §6, quoted there from the fetched file): "On missing binary: emit diagnostic
  on stderr, exit 0 with EMPTY stdout so CC hooks treat it as 'no decision'
  (proceed normally)", with the message template
  `claude-code-harness: no binary for %s-%s at %s (command %s skipped).` The
  rationale quoted: "we don't know which hook/command is being called and
  emitting the wrong schema breaks the hook protocol."

---

## 1. Manifests

### 1a. `plugin/.claude-plugin/plugin.json`

```json
{
  "name": "selftracked",
  "displayName": "selftracked",
  "version": "0.1.0",
  "description": "Local-first work tracking for AI-agent crews: a SQLite tracker with a fixed verb set, a git-tracked deterministic dump, and the working loop its agents follow. Carries the session brief, the working-loop skill and a guided adoption skill; the `strk` binary is installed separately.",
  "author": {
    "name": "Spoloborota",
    "url": "https://github.com/Spoloborota"
  },
  "homepage": "https://github.com/Spoloborota/selftracked",
  "repository": "https://github.com/Spoloborota/selftracked",
  "license": "MIT",
  "keywords": ["tracker", "backlog", "agents", "sqlite", "local-first"],
  "hooks": "./hooks/hooks.json"
}
```

Notes.
- `skills` is omitted deliberately: `plugin/skills/` is the default location,
  and naming it buys nothing while adding a path that can rot.
- `version` must be bumped on every release whose binary contract moves — a
  cached marketplace install is not refreshed otherwise (proposal delta 11's
  CI gate).
- `license` is **UNVERIFIED against the repository**: this draft did not read a
  `LICENSE` file. The implementing story must copy whatever the repository
  actually declares, or drop the key.

### 1b. root `.claude-plugin/marketplace.json`

```json
{
  "name": "selftracked",
  "owner": "Spoloborota",
  "plugins": [
    {
      "source": "./plugin",
      "name": "selftracked",
      "description": "Local-first work tracking for AI-agent crews. Adds /selftracked:adopt to set a repository up and /selftracked:strk for the working loop, and prints the tracker's state into every session."
    }
  ]
}
```

The `"./relative-path"` source form for a plugin living in the same repository
is the documented single-repo marketplace shape (plugins-reference §2).

---

## 2. `plugin/bin/strk` — the fail-open shim

```sh
#!/bin/sh
# strk shim, shipped inside the selftracked Claude Code plugin.
#
# Purpose: let everything in the plugin call `strk` by one path, whether the
# real binary is on PATH, was fetched into the plugin's persistent data
# directory, or is not installed at all. It NEVER fails the caller: a missing
# binary prints one diagnostic line on stderr and exits 0 with empty stdout,
# the shape the claude-code-harness precedent adopted for exactly this reason
# ("we don't know which hook/command is being called and emitting the wrong
# schema breaks the hook protocol").
#
# It is reachable only by full path: ${CLAUDE_PLUGIN_ROOT}/bin is not on PATH,
# and neither is ${CLAUDE_PLUGIN_DATA} ("${CLAUDE_PLUGIN_DATA} is not
# automatically added to the shell PATH", plugins-reference).

set -u

# Resolve this script's own real path, so a `strk` on PATH that IS this shim
# (someone symlinked it into ~/.local/bin) cannot be re-entered forever.
self=$0
case $self in
  */*) ;;
  *) self=./$self ;;
esac
self_dir=$(CDPATH= cd -- "${self%/*}" && pwd -P) || self_dir=
self_real=$self_dir/${self##*/}

resolve_real() {
  # $1: a candidate path. Echoes its physical path when it is an executable
  # file that is not this shim; otherwise echoes nothing.
  [ -n "${1:-}" ] || return 1
  [ -f "$1" ] && [ -x "$1" ] || return 1
  d=$(CDPATH= cd -- "$(dirname -- "$1")" && pwd -P) || return 1
  p=$d/$(basename -- "$1")
  [ "$p" != "$self_real" ] || return 1
  printf '%s\n' "$p"
}

# 1. A real strk on PATH.
cand=$(command -v strk 2>/dev/null) || cand=
real=$(resolve_real "$cand") || real=

# 2. A strk fetched into the plugin's persistent data directory.
if [ -z "$real" ]; then
  data=${CLAUDE_PLUGIN_DATA:-${STRK_PLUGIN_DATA:-}}
  if [ -z "$data" ] && [ -n "${HOME:-}" ]; then
    # Documented layout: ~/.claude/plugins/data/{id}/, id = plugin@marketplace
    # with non-[a-zA-Z0-9_-] replaced by '-'.
    data=$HOME/.claude/plugins/data/selftracked-selftracked
  fi
  real=$(resolve_real "$data/bin/strk") || real=
fi

# 3. Nothing resolved: fail open.
if [ -z "$real" ]; then
  printf '%s\n' \
    'selftracked: no strk binary found on PATH or in the plugin data directory; run /selftracked:adopt (stage 1, "Binary") to install one. Command skipped.' >&2
  exit 0
fi

exec "$real" "$@"
```

Behaviour contract, for the CI gate proposal delta 11 asks for:
`sh plugin/bin/strk --version` with an empty `PATH` and no data directory
exits **0**, prints **nothing** on stdout, and prints exactly one line on
stderr naming `/selftracked:adopt`.

**Exec bit.** Findings record that plugin deployment has stripped exec bits, so
nothing may depend on `plugin/bin/strk` being executable. Two mitigations, both
applied:

1. Every plugin-internal caller invokes it through the interpreter —
   `sh "${CLAUDE_PLUGIN_ROOT}/bin/strk" …` — never as a bare path. The same
   holds for `hooks.json`, which invokes
   `sh "${CLAUDE_PLUGIN_ROOT}/scripts/session-start.sh"`.
2. The adoption skill, if it ever links the shim into a PATH directory, does
   `chmod +x` at that moment (a copy the adopter owns, not a plugin file).

A `chmod` inside the plugin directory is deliberately *not* attempted: the
plugin root is replaced on every update, so the bit would have to be re-set
every time and a read-only install would fail.

---

## 3. The session hook

### 3a. `plugin/hooks/hooks.json`

```json
{
  "description": "Prints the selftracked session brief: the standing rule plus the tracker's current state.",
  "hooks": {
    "SessionStart": [
      {
        "matcher": "startup|resume|clear|compact",
        "hooks": [
          {
            "type": "command",
            "command": "sh \"${CLAUDE_PLUGIN_ROOT}/scripts/session-start.sh\"",
            "timeout": 20
          }
        ]
      }
    ]
  }
}
```

`fork` is excluded on purpose: a forked subagent inherits the parent's context
and does not need the brief a second time. (The doc lists `fork` among the
matcher values; leaving it out is a choice, not an omission.)

### 3b. `plugin/scripts/session-start.sh`

```sh
#!/bin/sh
# SessionStart hook for the selftracked plugin.
#
# EVERY byte this prints is plain text. Claude Code parses a hook's stdout as
# the hook-output protocol when it starts with '{' and ends with '}', drops the
# keys that protocol does not define, and delivers nothing — which is exactly
# what `prime --json` did (task #233; measured in the plugin AND in a plain
# .claude/settings.json control run on 2.1.252). So: never --json here, and
# never let the first character be '{'.
#
# Exits 0 in every branch. A tracker problem is a message to the agent, never
# a failed hook.

set -u

STRK="sh \"${CLAUDE_PLUGIN_ROOT:-}/bin/strk\""
strk() { sh "${CLAUDE_PLUGIN_ROOT:-.}/bin/strk" "$@"; }

# --- Untracked repository -------------------------------------------------
if [ ! -d .selftracked ]; then
  # Silent by design. This plugin is normally installed at user scope and
  # fires in EVERY repository; a per-session line in projects that will never
  # be tracked is noise, and /selftracked:adopt is discoverable from the slash
  # menu. See "Decisions for the owner", D1 — the owner may prefer the line.
  exit 0
fi

# --- Binary missing -------------------------------------------------------
if ! strk --version >/dev/null 2>&1; then
  echo "selftracked: this repository is tracked (.selftracked/ is present) but no strk binary resolves. Run /selftracked:adopt and take stage 1 (Binary) to install one; the tracker's state is unavailable until then."
  exit 0
fi

# --- The standing rule ----------------------------------------------------
cat <<'RULE'
selftracked — how state changes in this repository:
- All tracker state changes go through strk verbs. Never run sqlite3 against .selftracked/db.sqlite, and never hand-edit .selftracked/dump.sql or STATE.md.
- Two verbs read like readers and are not: `criteria check` writes evidence and an events row on a non-terminal epic, and `state` rewrites the tracked STATE.md. The verbs that write nothing are list, show, log, prime, ready, stale, verify, rel tree, rel cycles, epic list, epic show, paths ls, config ls.
- Never answer a product-owner decision yourself: move the question task to IN-REVIEW and `strk story block --reason …`.
- End every session with a bookkeeping commit so the refreshed dump reaches git: `git add .selftracked/dump.sql STATE.md && git commit`.
- The full working loop is /selftracked:strk; the full reference is that skill's PROMPT.md.
RULE

# --- The state ------------------------------------------------------------
echo
if ! strk prime 2>/dev/null; then
  if strk load >/dev/null 2>&1 && strk prime 2>/dev/null; then
    :
  else
    echo "selftracked: the tracker state could not be read. Run \`strk load\` (if load refuses a newer dump, upgrade strk), then \`strk prime\`; .selftracked/dump.sql is the tracked source of truth."
  fi
fi

# --- Activation reminder (#231) -------------------------------------------
if [ -z "$(git config --get core.hooksPath 2>/dev/null)" ]; then
  echo
  echo "selftracked: the repository's git hooks are not active in this clone (core.hooksPath is unset). The pre-commit gate and the dump refresh are NOT running. Activate with \`git config core.hooksPath .selftracked/hooks\`, or, if this repo already has hooks of its own, run /selftracked:adopt stage 6 for the chaining recipe. (Repo-tracked hooks execute on your machine — enable only on repos you trust.)"
fi

exit 0
```

Two notes the implementing story must keep:

- The `#231` reminder is deliberately unconditional-while-unset rather than
  once-per-clone: there is no per-clone state the plugin may write, and an
  inactive gate is exactly the failure that stays invisible.
- The reminder fires even when `core.hooksPath` is set to *another* manager's
  directory — which is correct, because in that case selftracked's hooks are
  chained rather than pointed at, and the reminder's text sends the reader to
  stage 6 for that case. A refinement (suppress when
  `.selftracked/hooks/pre-commit` is reachable from the incumbent hook) is
  possible but needs to read the adopter's hook file; not done here.
- `STRK` is assigned and unused in the draft above; drop it in the real file.

---

## 4. `plugin/skills/strk/SKILL.md` — the working loop

Frontmatter first, then the body. The body is today's
`internal/scaffold/templates/claude_skill.md` with `selftracked` → `strk` at
every invocation site and every reference to a repository-local `PROMPT.md`
repointed into the plugin. Nothing repo-path-specific remains.

```markdown
---
name: strk
description: The selftracked working loop — how to prime, refine the backlog, pick and execute a story, and close out a session. Invoke at the start of any work session on a repository tracked by selftracked (one with a .selftracked/ directory).
---

# The selftracked working loop

The reference this loop points at is
`references/PROMPT.md` (linked in the shipped skill as `${CLAUDE_PLUGIN_ROOT}/skills/strk/references/PROMPT.md`) —
the full verb catalog, the divergence procedure, the new-work classification
rule and the closed-epic refusal routes. Read the section named, not the whole
file.

1. **`prime`.** Run `strk prime --json`. If it reports
   `dump_divergence: true`, **stop and reconcile first** — do not write
   over a diverged tracker. Which side is authoritative is a **decision,
   not a command**: divergence has two directions, they call for
   opposite and irreversible moves, and **the wrong branch is total loss
   in exactly one of them**. Decide before writing anything:
   - **The test.** `git log -1 --stat -- .selftracked/dump.sql` and `git
     status --short .selftracked/dump.sql` say whether the tracked dump
     moved because another commit arrived or because this working tree
     changed it; `prime` is read-only and safe while diverged, so it can
     also be asked what the database holds. The rule: **the good side is
     the one holding work that exists nowhere else.**
   - **Tracked dump is the good side** (a pull brought another machine's
     newer state, the local database is stale): `strk load --force`
     replaces the local database with the tracked dump (it prints what it
     discards first); re-apply any unsynced local writes through verbs,
     then re-prime.
   - **Local database is the good side** (the working-tree dump was
     clobbered by a checkout, a merge resolution or a hand edit, while
     the database holds writes that never reached git): discard nothing
     — `strk dump`, then `strk verify`. A `FAIL R1: STATE.md does not
     match the database (stale projection); run selftracked state` is
     part of the procedure, not a new failure: run the `state` its
     message names and verify again. Then the bookkeeping commit (`git
     add .selftracked/dump.sql STATE.md && git commit`), without which
     the divergence is unresolved on the git side.
   - **Both sides hold unique work**: the two-writer accident PROMPT.md
     names. Neither branch is safe — stop and reconcile deliberately.

   Plain `load` refuses when a database already exists.
2. **Backlog refinement** when `totals.triage > 0`: triage each
   NEEDS-TRIAGE task to `OPEN`, `IN-REVIEW`, park it, or `WONT-DO`. The
   `triage[]` list is capped (`prime_cap`), so when the queue is larger,
   re-`prime` between passes until `totals.triage` reaches 0.
3. **Pick** by consulting `epics_active[]` first: when it is non-empty, the
   pick is each active epic's `stories.next` — the one story the tracker
   will let you work on. An IN-PROGRESS one is a sprint goal, so finish it
   or choose explicitly, never silently; multiple entries mean the same.
   Only with **no** active epic, or when every active epic reports
   `no-workable-story`, does the pick come from the task queue `ready[]`.
   The two `ready` lists are different things: top-level **`ready[]` is the
   task queue** (OPEN tasks, capped at `prime_cap`), while
   `epics_active[].stories.ready[]` is a **story** list under one epic. A
   top-level `"ready":[]` is not a statement that there is nothing to do.
   **Work that did not come from `ready[]`** — an owner's request, a defect
   found mid-task, a follow-up, which is how most work arrives — is
   classified before any write by PROMPT.md's "Where new work goes": work
   advancing an ACTIVE epic's goal is a **story** under it, and that branch
   **stops for the owner**, because opening a story is a scope change an
   implementing agent never authorizes for itself; anything else is a
   **task**. Work matching no existing task, story or epic is named out
   loud first — `prime`'s `no-workable-story` notice names the epic-scoped
   case. This branch is for work you are **taking up now**; work you merely
   *notice* while a story is in progress is the drift rule below.
   **Work touching an epic `prime` reports as neither active nor paused**
   may be homed to a terminal one (`CLOSED` or `DISSOLVED`), whose writes
   refuse with `{"code":"terminal"}`, exit 1. Do not re-shape the write
   until you have read PROMPT.md's "When a verb refuses because the epic
   is closed": it holds the closed list of what stays open after a close,
   and that list has one home.
4. **Execute:** `strk story start` → do the work → commit with `#NN` and/or
   the epic slug in the message → `strk story done --commits … --gate …`.
5. **At epic end:** `strk epic close` (it runs the criteria, sweeps the
   stories, and stamps the close in one transaction).
6. **End every session with a bookkeeping commit** — the dump refreshed by
   your last write must reach git, or the next `verify` reports a dirty
   dump. Stage explicitly (`git add .selftracked/dump.sql STATE.md && git
   commit`): a commit whose only content is what the pre-commit hook
   stages is refused by git when the index started empty.

## Drift rule

A new idea **discovered while a story is in progress** is **`create` +
park, one command** — capture it, do not pivot to it, whatever its size.
Work you are taking up now, with no story holding it, is step 3's
classification instead: the two answer different questions, and this one
answers only "something surfaced mid-story".

## When the product owner is absent

If every remaining story is blocked and `in_review` is non-empty:

- **Stop.** Do not pivot to out-of-scope work, and never answer the PO
  questions yourself.
- Ensure each open question is an `IN-REVIEW` task, so it surfaces in every
  future `prime`.
- If an in-progress story is what blocks, `strk story block --reason` it to
  free the WIP slot.

## When `strk` is not on PATH

Every command above also runs as
`sh "${CLAUDE_PLUGIN_ROOT}/bin/strk" <verb> …`. If that prints the
"no strk binary found" line, run `/selftracked:adopt` and take stage 1.

## Additional resources

- The full reference — verb catalog, status vocabulary, closed-epic refusal
  routes, durable-doc authoring rules:
  `references/PROMPT.md` (linked in the shipped skill as `${CLAUDE_PLUGIN_ROOT}/skills/strk/references/PROMPT.md`)
- Setting a new repository up, or repairing an adoption:
  `/selftracked:adopt`
```

### What changes inside `PROMPT.md` when it moves into the plugin

`internal/scaffold/templates/PROMPT.md` is 401 lines / 20730 bytes and is
*generic already* (findings-instruction-surface §1: byte-identical to this
repository's own generated copy). It is not reproduced here. The edits it needs
as `plugin/skills/strk/references/PROMPT.md`, section by section
(line numbers from `grep -n '^#'` on the template, verified this pass):

1. **`## Running the tool` (line 8) — the largest edit.** Today it opens "The
   binary is `selftracked`; `strk` is the same binary under its short name,
   and every command in this file works under either." Under the owner's Q2
   ruling (rename `cmd/selftracked` → `cmd/strk`, one binary, one name) that
   sentence inverts: **"The binary is `strk`. `selftracked` is the project."**
   The two fallback shapes ("a repo-local build output `./bin/selftracked`",
   "an absolute install path") lose the first — a plugin-installed adopter has
   no checkout of selftracked to build — and gain a third: `sh
   "${CLAUDE_PLUGIN_ROOT}/bin/strk"`, the shim. The paragraph explaining why
   literal paths are never written ("this file is written by a verb — `init`")
   becomes false and must go: the file is no longer generated into the
   adopter's tree at all. The `selftracked prime` example becomes `strk prime`.
2. **Every remaining `selftracked <verb>` invocation → `strk <verb>`.** They
   occur throughout `## The working loop` (45), `### Reconciling dump
   divergence` (66), `## Sync` (157) and `## Verbs` (194). Mechanical, but the
   diff is large; the drift gate (§16) must be the check, not a reader.
3. **`## The rule (§11.2)` (line 168)** — the sentence "The generated
   `.claude/settings.json` carries a deny-list entry for `sqlite3`" is no
   longer true by construction: a plugin cannot ship settings, and the entry is
   now an *offered* stage-5 merge. Reword to "the adoption skill offers a
   deny-list entry for `sqlite3` in `.claude/settings.json` — a convention
   backstop, not a hard boundary."
4. **`## Conventions` (382) / `## Durable-doc authoring rules` (344)** — these
   reference the scaffolded `docs/**` and `work/**` roots. With stage 3 making
   the layout a *choice* (default: everything under `.selftracked/`), the text
   must speak of "the class roots the path dictionary names (`strk paths ls`)"
   instead of naming `docs/research/` outright.
5. **Anything naming `PROMPT.md`'s own location** must not assume a repository
   root copy. A reader arrives via the skill; the file names itself as "the
   selftracked reference, carried by the plugin".

No other section is affected: the verb catalog, status vocabulary, closed-epic
routes and privacy sections are already location-free.

---

## 5. `plugin/skills/adopt/SKILL.md` — guided adoption

```markdown
---
name: adopt
description: Set this repository up to be tracked by selftracked, or repair a partial setup — a guided pass through the eight adoption stages, asking before every write to a file you own.
argument-hint: "[stage-number]"
disable-model-invocation: true
---

# Adopt this repository into selftracked

You are conducting an interactive adoption. The user decides at every stage;
you probe, present, ask, show a diff, and only then write.

## Standing guardrails — these override anything below

- **Never write, create or modify a file the adopter owns without showing the
  exact final text or a diff first, and getting an explicit yes.** Adopter-owned
  means everything except `.selftracked/`, which `strk init` alone writes.
- **Never run `git push`, and never propose a workflow whose next step is one.**
  Committing is fine when offered and accepted; publishing is the owner's act.
- **Stop on any refusal.** A "no" ends that stage; do not re-ask, do not work
  around it, and do not silently skip to a different mechanism. Record it and
  move to the next stage.
- **Never invent a stage, a file or a key.** If a probe's answer is not covered
  below, say so and ask.
- Report at the end: every stage, what was chosen, what was written, what was
  declined.

Invoke `strk` as `strk` when it is on PATH; otherwise as
`sh "${CLAUDE_PLUGIN_ROOT}/bin/strk"`. The shim never fails a caller: if it
prints "no strk binary found", stage 1 has not been completed.

If the user passed a stage number as an argument, jump to that stage and run
from there. Otherwise start at stage 0.

---

## Stage 0 — Detect

Run these probes read-only, in one batch, and print a compact summary before
asking anything. Nothing is written at this stage.

```sh
# binary and the channels available to obtain it
command -v strk selftracked; go version 2>/dev/null; command -v brew mise asdf gh
go env GOPATH 2>/dev/null
echo "$PATH" | tr ':' '\n' | grep -E '(\.local/bin|/usr/local/bin|/opt/homebrew/bin|go/bin)$'

# instruction hosts
ls CLAUDE.md .claude/CLAUDE.md CLAUDE.local.md AGENTS.md .cursorrules .cursor/rules \
   .github/copilot-instructions.md GEMINI.md .windsurfrules .clinerules 2>/dev/null
ls .claude/rules/ .claude/skills/ 2>/dev/null

# Claude Code settings
test -f .claude/settings.json && jq '{hooks: .hooks.SessionStart, permissions: .permissions, enabledPlugins: .enabledPlugins}' .claude/settings.json

# git hooks
git config --get core.hooksPath
test -x .git/hooks/pre-commit && echo "incumbent .git/hooks/pre-commit"
ls .husky/pre-commit lefthook.yml .pre-commit-config.yaml 2>/dev/null

# collisions the adoption would cause
ls -d .selftracked STATE.md docs work 2>/dev/null
test -f .gitignore && grep -n selftracked .gitignore

# already adopted?
strk verify 2>&1 | tail -20
```

Summarise in at most fifteen lines: binary present or not and which channels
exist; which instruction hosts exist; whether `.claude/settings.json` exists and
what it already carries; which git-hook manager is in charge; which collisions
exist. Then say which stages you intend to run and which you will skip, and
confirm before continuing.

---

## Stage 1 — Binary

Skip when `strk --version` already answers with a version this plugin supports;
say so and move on.

**Ask** (through the question UI), with the option recommended by stage 0 first:

> How should `strk` be installed on this machine?

| Option | Recommend when | Why (one line) |
|---|---|---|
| `go install` | `go version` answered | The Go module proxy and checksum database verify the source at a tag for free — the strongest provenance available without extra tooling. |
| Verified release archive | no Go toolchain; `curl` and `shasum` exist | Fetches a published binary and checks it against the release's own checksums (and its build attestation when `gh` is present). |
| Homebrew tap | `brew` answered and the user prefers brew-managed tools | Upgrades and uninstalls come with the package manager the machine already uses. |
| Manual | anything else, or the user wants to inspect first | Prints the commands and the expected checksum; nothing runs unattended. |

Placeholders in the blocks below: `VERSION` (a released tag, e.g. `v0.1.0`),
`OS` = `$(uname -s | tr '[:upper:]' '[:lower:]')`, `ARCH` = `$(uname -m)`.
Substitute them before showing the command; never run a command with an
unresolved placeholder.

**A. `go install`**

```sh
go install github.com/Spoloborota/selftracked/cmd/strk@VERSION
# where it landed, and whether that directory is on PATH:
GOBIN=$(go env GOBIN); [ -n "$GOBIN" ] || GOBIN=$(go env GOPATH)/bin
echo "$GOBIN"; case ":$PATH:" in *":$GOBIN:"*) echo "on PATH";; *) echo "NOT on PATH";; esac
```

**B. Verified release archive** (default destination `~/.local/bin`)

```sh
VERSION=VERSION; OS=$(uname -s | tr '[:upper:]' '[:lower:]'); ARCH=$(uname -m)
BASE=https://github.com/Spoloborota/selftracked/releases/download/$VERSION
mkdir -p ~/.local/bin && cd "$(mktemp -d)"
curl -fsSLO "$BASE/strk_${VERSION}_${OS}_${ARCH}.tar.gz"
curl -fsSLO "$BASE/checksums.txt"
shasum -a 256 -c checksums.txt --ignore-missing   # sha256sum -c on Linux
command -v gh >/dev/null && gh attestation verify "strk_${VERSION}_${OS}_${ARCH}.tar.gz" \
  --repo Spoloborota/selftracked
tar -xzf "strk_${VERSION}_${OS}_${ARCH}.tar.gz" strk
install -m 0755 strk ~/.local/bin/strk
[ "$OS" = darwin ] && xattr -d com.apple.quarantine ~/.local/bin/strk 2>/dev/null
case ":$PATH:" in *":$HOME/.local/bin:"*) echo "on PATH";; *) echo "NOT on PATH — add it to your shell profile";; esac
```

**C. Homebrew tap**

```sh
brew install Spoloborota/tap/strk
```

**D. Manual** — print B's commands without running them, plus the release
page URL, and tell the user to re-run `/selftracked:adopt 1` afterwards.

**PATH check, always.** After any channel, run `command -v strk` in a *login*
shell shape (`sh -lc 'command -v strk'`) as well as the current one: the git
hooks run outside Claude Code and resolve `strk` through the terminal's PATH,
not this session's. If the login shell cannot find it, say so explicitly and
name the profile line the user must add — do not edit a shell profile yourself.

**Record:** `strk config set adopt.binary_channel <go-install|release|brew|manual>`

---

## Stage 2 — Repository state

The only stage that writes without asking, because everything it writes is in
selftracked's own namespace:

```sh
strk init
```

`init` creates the instance and nothing else: the schema, the meta seed, the
path dictionary, the deterministic dump, `STATE.md`, the hook scripts under
`.selftracked/hooks/`, and the clone guard. It writes no instruction file into
the repository root.

Then the `.gitignore` section — that file is the adopter's, so **propose it as
a diff and apply only on a yes**. If `grep -q selftracked .gitignore` already
matches, skip silently. If `.gitignore` carries a "managed / generated — do not
edit" header, do not append: say so and let the user place it.

**Record:** nothing (the instance's existence is its own record).

---

## Stage 3 — Layout

**Ask:**

> Where should selftracked's documentation classes live?

| Option | Recommend when | Why |
|---|---|---|
| Everything under `.selftracked/` (default) | the repo already has its own `docs/` system, or `docs/`/`work/` exist and are tracked | One directory to add, nothing to collide with, nothing to explain to the repo's existing contributors. |
| Map class roots into the repo (`docs/`, `work/`) | the repo has no documentation convention yet | Research, decisions and reports end up where a human reader already looks. |

Apply with `strk paths set` per class; show the exact commands before running
them, and re-print `strk paths ls` afterwards.

**Record:** `strk config set adopt.layout <contained|mapped>`

---

## Stage 4 — Instructions

This is where a repository's agents learn the rule. **Ask**, defaulting from
stage 0: a root `CLAUDE.md` exists → A; only `AGENTS.md` exists → B; the repo
already uses `.claude/rules/` → C; the user wants nothing in the repo → D.
Root `CLAUDE.md` is the field's overwhelming convention (roughly 45:1 over
`.claude/CLAUDE.md` in a GitHub code-search snapshot), which is why A is the
default for a repo that has one.

Show the exact text below, in a diff against the current file, before writing.
Append; never rewrite a file that already has content.

### A — append to the repository's `CLAUDE.md` (or `.claude/CLAUDE.md`)

```markdown
## selftracked

- Read the state first: the session brief printed at start, or `strk prime`.
- Change tracker state only through `strk` verbs — never `sqlite3` on
  `.selftracked/db.sqlite`, never a hand edit of `.selftracked/dump.sql` or `STATE.md`.
- Two verbs look like readers and write: `criteria check` (records evidence on a
  non-terminal epic) and `state` (rewrites `STATE.md`).
- Never answer a product-owner decision yourself: raise it as an `IN-REVIEW` task
  and `strk story block --reason …`.
- End every session with `git add .selftracked/dump.sql STATE.md && git commit`.
- The working loop is `/selftracked:strk`; that skill carries the full reference.
```

### B — `AGENTS.md` (harness-agnostic; names no plugin)

Write or append this, and — if a `CLAUDE.md` exists and does not already import
it — offer to add the single line `@AGENTS.md` to it (the documented import
pattern; the literal string appears in tens of thousands of indexed `CLAUDE.md`
files, so it is an observed convention, not just a documented one).

```markdown
# selftracked

This repository tracks its own work with **selftracked**. Whatever harness you
run under:

- **Read the state first.** Run `strk prime` at the start of a session for the
  current epics, ready work, blocked questions and totals. `STATE.md` is the
  human-readable projection.
- **Change state only through verbs.** Never touch `.selftracked/db.sqlite` and
  never hand-edit `.selftracked/dump.sql` or `STATE.md`. `strk help` lists the
  verbs; `criteria check` and `state` write despite reading like readers.
- **Never answer product-owner questions.** Raise them: an `IN-REVIEW` task plus
  `strk story block --reason …`.
- **End every session with a bookkeeping commit** — `git add
  .selftracked/dump.sql STATE.md && git commit` — or the next `strk verify`
  reports a dirty dump.
```

### C — `.claude/rules/strk.md`

```markdown
# selftracked: state changes only through verbs

This repository's work is tracked in `.selftracked/`. Obey these rules:

- **Never** run `sqlite3` against `.selftracked/db.sqlite`, and **never**
  hand-edit `.selftracked/dump.sql` or `STATE.md`. All state changes go through
  `strk` verbs. Raw reads are allowed but the read verbs (`list`, `show`, `log`,
  `prime`) are cheaper.
- **Two verbs read like readers and are not.** `criteria check` is a WRITE verb
  on a non-terminal epic: it records each runnable criterion's evidence and an
  events row, and regenerates the tracked `.selftracked/dump.sql` and
  `STATE.md`; only on a terminal epic is it report-only. `state` changes no
  tracker row but rewrites the tracked `STATE.md`. The verbs that write neither
  a tracker row nor a tracked file are `list`, `show`, `log`, `prime`, `ready`,
  `stale`, `verify`, `rel tree`, `rel cycles`, `epic list`, `epic show`,
  `paths ls` and `config ls`.
- **Never answer a product-owner decision yourself.** Move the question task to
  `IN-REVIEW` and `strk story block --reason` the affected story.
- **End every session with a bookkeeping commit** so the dump refreshed by your
  last write reaches git: `git add .selftracked/dump.sql STATE.md && git
  commit`. When the index starts empty git refuses the commit even though the
  pre-commit hook stages the refreshed pair.

Configuration lives in `meta` rows edited via `strk config` — there is no
config file.
```

### D — nothing in the repository

Legitimate, and state its cost out loud: the rule then reaches agents only
through the plugin's session hook and `/selftracked:strk`, and vanishes for
anyone who has the plugin disabled or uses another harness.

**Record:** `strk config set adopt.instruction_host <claude-md|agents-md|rule|none>`

---

## Stage 5 — Claude Code settings

A plugin cannot ship permissions or settings entries — that is a documented
hard constraint, not an omission — so the deny entry is a per-repository merge.

**Ask:** add the `sqlite3` deny entry to `.claude/settings.json`?
Recommend **yes**: it makes the read verbs the easier path rather than a rule to
remember. It is a convention backstop, not a security boundary.

If the file is absent, show it in full:

```json
{
  "permissions": {
    "deny": [
      "Bash(sqlite3:*)"
    ]
  }
}
```

If it exists, show a **diff**, merging at whichever key shape is already there
(`permissions` absent → add it; `permissions.allow` present but no `deny` → add
the `deny` key alongside; `deny` array present → append one entry). Never
replace an array you did not write.

Two further offers, both optional:

- **`enabledPlugins` / `extraKnownMarketplaces`** at project scope, so a
  teammate opening the repository is prompted to install the plugin rather than
  told about it in prose. Show the exact keys before writing.
- **A plugin-free SessionStart hook**, only if the user says they will not use
  the plugin. Its command must print plain text and must never emit JSON — a
  hook whose stdout starts with `{` is parsed as the hook-output protocol and
  its unknown keys are dropped, delivering nothing (measured; task #233). The
  text to install is the plugin's own `scripts/session-start.sh`, copied into
  the repository and invoked with `sh`.

**Record:** nothing (the settings file is its own record).

---

## Stage 6 — Git hooks

Detection decides which of three recipes to offer; never assume.

**No incumbent** (`core.hooksPath` unset **and** the resolved hooks directory
holds no file git dispatches):

```sh
git config core.hooksPath .selftracked/hooks
```

Say the disclosure with it: *repo-tracked hooks execute on your machine —
enable only on repos you trust.* Note that `core.hooksPath` is per clone and
cannot be shipped by anything, so every teammate runs it once.

**An existing `.git/hooks/pre-commit`, or a `core.hooksPath` already set**:
do **not** repoint — that silently disables the incumbent gate. Offer the
chaining recipe instead, as subprocess calls, never `source` (the scripts exit
internally and would abort the host hook), each existence-guarded so an
abandoned installation cannot block every commit with a 127:

```sh
# in <incumbent>/pre-commit :
[ ! -x .selftracked/hooks/pre-commit ] || .selftracked/hooks/pre-commit || exit $?

# at the TOP of <incumbent>/post-commit :
[ ! -x .selftracked/hooks/post-commit ] || .selftracked/hooks/post-commit
```

The `|| exit $?` on pre-commit is load-bearing: without it a RED `verify`
degrades to advisory. The post-commit line goes at the **top** because an early
`exit` in the incumbent would skip it at the bottom.

**A hook manager is in charge** — chain into its own config, one line, and show
the edit as a diff:

- husky — add to `.husky/pre-commit`:
  `[ ! -x .selftracked/hooks/pre-commit ] || .selftracked/hooks/pre-commit || exit $?`
  (and the post-commit line at the top of `.husky/post-commit`).
- lefthook — in `lefthook.yml`:
  ```yaml
  pre-commit:
    commands:
      selftracked:
        run: '[ ! -x .selftracked/hooks/pre-commit ] || .selftracked/hooks/pre-commit'
  ```
- pre-commit (Python) — in `.pre-commit-config.yaml`:
  ```yaml
  - repo: local
    hooks:
      - id: selftracked
        name: selftracked gate
        entry: sh -c '[ ! -x .selftracked/hooks/pre-commit ] || .selftracked/hooks/pre-commit'
        language: system
        pass_filenames: false
        always_run: true
  ```
  Note aloud that `pre-commit` stashes unstaged changes while it runs, so the
  dump the hook refreshes must be re-staged; verify the first commit by hand.

**Record:** `strk config set adopt.hooks_mode <takeover|chain-git|chain-husky|chain-lefthook|chain-precommit|none>`

---

## Stage 7 — Verify and record

```sh
strk verify
```

Read the exit code, not the prose. Then print a summary the user can check
against their own answers:

```
selftracked adoption — summary
  binary        : <channel>, <version>, <resolved path>, on PATH: yes/no
  instance      : .selftracked/ created (init)
  layout        : <contained|mapped>  (strk paths ls)
  instructions  : <file written, or "declined">
  settings      : deny entry <added|already present|declined>
  git hooks     : <mode>  (core.hooksPath = <value or unset>)
  verify        : exit <code>
  declined      : <every stage the user said no to>
```

Finally **offer** — do not run unasked — the bookkeeping commit, with the paths
listed explicitly. Never `git add -A`, `git add .` or `git commit -a`; stage
only what this adoption created, and name every file:

```sh
git add .selftracked/dump.sql STATE.md .gitignore CLAUDE.md .claude/settings.json
git commit -m "Adopt selftracked: instance, layout, instructions, hooks"
```

(Trim that list to the files that were actually written and accepted.) Do not
push; publishing is the owner's act.
```

---

## 6. `plugin/README.md`

```markdown
# selftracked — Claude Code plugin

Local-first work tracking for small AI-agent crews: a SQLite database, a fixed
set of verbs, a deterministic SQL dump that lives in git, and a working loop
the agents follow. This plugin is the integration layer; the tracker itself is
the `strk` binary, installed separately.

## Install

```
/plugin marketplace add https://github.com/Spoloborota/selftracked
/plugin install selftracked@selftracked
```

Then, in the repository you want tracked:

```
/selftracked:adopt
```

The adoption skill installs `strk` if it is missing, creates the tracker, and
asks before touching any file you own.

## What the plugin carries

- **`/selftracked:adopt`** — a guided, eight-stage adoption: detect, binary,
  `strk init`, layout, instructions, settings, git hooks, verify. Every write to
  a file you own is a question, then a diff, then a write.
- **`/selftracked:strk`** — the working loop: prime, triage, pick, execute,
  close; plus the full reference (`references/PROMPT.md`) it loads on demand.
- **A SessionStart hook** — in a tracked repository it prints the standing rule
  and `strk prime`'s state as plain text; in an untracked one it is silent.
- **A fail-open `strk` shim** (`bin/strk`) — resolves the real binary on `PATH`,
  then in the plugin's data directory, and otherwise prints one line naming the
  adoption skill and exits 0. It never fails its caller.

## What the plugin does not carry

- **The compiled binary.** A marketplace install verifies the git commit it
  clones, not how a committed binary was built, and a per-platform matrix would
  add tens of megabytes per version to this repository. Install `strk` from a
  channel with its own provenance: `go install` at a tag, a release archive
  checked against its published checksums, or a Homebrew tap.
- **Permissions or settings.** Claude Code plugins cannot ship them. The
  `Bash(sqlite3:*)` deny entry is offered per repository at adoption stage 5.
- **`core.hooksPath`.** Git hook activation is per clone; nothing can ship it.
  Every teammate runs stage 6 once.
- **Any file in your repository.** Only `strk init` writes, and only inside
  `.selftracked/`.

## Upgrading from a pre-plugin installation

A repository adopted by the old `selftracked init` has its own copies of the
things this plugin now carries. Before or right after installing the plugin:

1. **Remove the repository's own SessionStart hook** from
   `.claude/settings.json`. The plugin installs one; both would run and the
   brief would be printed twice.
2. Delete `.claude/skills/selftracked/` and `.claude/rules/selftracked.md` —
   the plugin's skill and session brief replace them. Keep them only if you
   deliberately want a plugin-free setup.
3. `PROMPT.md` at the repository root is no longer generated. Delete it once
   nothing in your own docs links to it; the plugin's copy is the live one.
4. Keep `.selftracked/`, `STATE.md`, your `core.hooksPath` setting and the
   `permissions.deny` entry — none of those move.

## Uninstall

```
/plugin uninstall selftracked@selftracked
```

The tracker itself is untouched: `.selftracked/`, `STATE.md` and the git hooks
keep working, and `strk` keeps running from wherever it was installed. Only the
skills and the session brief go away.
```

---

## Decisions for the owner

**D1. The untracked-repository branch of the session hook: silent, or one
line?** The draft above chooses **silent**, against the wording of the
amendment's delta 8, which prints *"selftracked is installed but this repository
is not tracked; run the adoption skill to adopt it."* The reason for the change:
the plugin is normally installed at **user scope** and its SessionStart hook
therefore fires in *every* repository the owner opens, most of which will never
be tracked — a permanent line of context noise, in every session, forever, whose
only job is to advertise a skill already visible in the `/` menu. The counter is
discoverability: without it, a user who installed the plugin months ago and now
wants to adopt a new repo has to remember the skill exists. Options: (a) silent
— recommended; (b) always print the line; (c) print it only on matcher
`startup`, not on `resume`/`clear`/`compact`, which cuts the noise per session
without losing the hint entirely. If (a) is wrong for the owner, **(c) is the
better fallback than (b)**. Whichever is chosen, the amendment's delta 8 text
must be edited to match — it currently mandates (b).

**D2. Does the session hook print the rule every session, or only a pointer?**
The draft prints the five-sentence rule *and* `prime`'s state on every session
start — that is roughly 10–15 lines of standing text per session, and the rule
never changes. The field's observed alternative (DataDog/saluki's SessionStart
hook, per findings-install-variation A5) prints a *pointer*: "Before doing any
work in this session, read AGENTS.md." Options: (a) rule + state, as drafted —
recommended, because the rule is the thing whose violation is expensive
(`sqlite3` on the database, a hand-edited dump) and a pointer is only followed
when read; (b) state only, with the rule delegated to whatever stage 4 wrote —
cheaper but silently weaker for adopters who chose stage 4 option D. If (b),
then stage 4 option D must be marked as *not recommended* rather than merely
weakest.

**D3. Does `/selftracked:strk` really need `disable-model-invocation`?** The
adoption skill carries it (drafted, and justified: it installs software, edits
the adopter's files, and changes git configuration — side effects whose timing
belongs to the user, exactly the doc's own criterion, "workflows with side
effects or that you want to control timing, like `/commit`, `/deploy`"). The
working-loop skill deliberately does **not** carry it, so its description stays
in context and Claude can load the loop when a session starts working on a
tracked repo. The residual question is whether that automatic loading is wanted
given the session hook already prints the rule. Recommendation: leave it
model-invocable — the hook prints the rule, the skill carries the loop, and the
two are different lengths of instruction.

**D4. The four `adopt.*` config keys do not exist and cannot be added without
an amendment.** Verified this pass: `internal/verb/dict.go:719` refuses any key
outside the closed list `idle_days, prime_cap, production_globs`, and
`internal/load/meta.go:29/37` enforces the same set on load. So
`strk config set adopt.binary_channel …` fails today, in three of the eight
stages. Options: (a) extend the closed list with the four `adopt.*` keys via the
same amendment that lands the plugin — recommended, since the amendment already
says "the closed key set is the implementing story's to fix" and `verify`'s
install partition (#232) is specified to *read* these choices; (b) record the
choices in the path dictionary via `paths set` — wrong shape, those are class
roots, not decisions; (c) record nothing and let `verify` re-detect everything —
loses the distinction between "declined" and "not yet done", which is exactly
what a repair run needs to know. If (a), the four keys and their closed value
vocabularies (drafted in stages 1, 3, 4, 6 above) belong in the amendment text,
because a closed list is a spec object. **Until this is decided, the adopt
skill's "Record:" lines are aspirational.**

**D5. Marketplace and plugin share the name `selftracked`, so the install id is
`selftracked@selftracked`.** It reads oddly and the plugin data directory
becomes `~/.claude/plugins/data/selftracked-selftracked/` (the shim's fallback
path depends on this). Options: (a) keep it — recommended, one name is one name
and the duplication is only visible at install time; (b) name the marketplace
`spoloborota` after the owner, giving `selftracked@spoloborota` — cleaner to
read, but introduces a second name users must learn for no functional gain.

---

## Open verifications — what must be tested on a real install

Each of these is a claim this draft could not test in read-only mode.

1. **The hook's text actually reaches the model's context.** Repeat experiment
   02's method (feasibility §5) against this plugin: seed a token that exists
   only in `prime`'s *text* output, install the plugin, start a session with the
   Bash tool disallowed, and ask whether the token is in context. Passing means
   the D-column becomes "delivered" where the JSON shape gave "not delivered".
   **This is the single test that decides whether the plugin works at all.**
2. **`prime`'s plain-text output never starts with `{`.** Verify against a
   real tracker, including the empty-tracker and diverged-dump cases, and
   including `prime`'s output when a notice is present. One leading brace turns
   the whole brief into a dropped hook-protocol document.
3. **`${CLAUDE_PLUGIN_DATA}` inside a skill-driven Bash call.** The docs state
   it is substituted in skill *markdown content* and in `allowed-tools` Bash
   rules, and that it is exported to *hook* processes. **UNVERIFIED**: whether
   `CLAUDE_PLUGIN_DATA` is set in the environment of a Bash tool call the agent
   makes while a plugin skill is active. The shim's `$HOME`-derived fallback
   exists precisely because this is unknown; test it by running
   `sh "${CLAUDE_PLUGIN_ROOT}/bin/strk" --version` from a skill turn with the
   real binary present only under the data directory.
4. **The exec bit after a real marketplace install.** Check
   `ls -l` on `plugin/bin/strk` and `plugin/scripts/session-start.sh` in
   `~/.claude/plugins/…` after `/plugin install`. The draft assumes the bit may
   be gone and routes everything through `sh`; confirm nothing else in the
   plugin depends on it.
5. **The shim's recursion guard.** Symlink `plugin/bin/strk` into a PATH
   directory as `strk`, then run it. It must print the "no strk binary found"
   line once and exit 0 — not loop, and not exit non-zero.
6. **Hook timeout.** `strk prime` on a large tracker, plus a `load` fallback,
   must finish inside the 20 s budget in `hooks.json`; measure on the largest
   tracker available and raise the number if it is close.
7. **`git config --get core.hooksPath` from inside the hook.** The hook runs
   with the session's working directory; confirm it is the repository root in
   a worktree and in a submodule, since `test -d .selftracked` is relative.
8. **The `#231` reminder does not fire falsely** in a repo that chained rather
   than repointed (its `core.hooksPath` is unset by design). This is a known
   limitation of the drafted check, not a bug to discover — decide whether to
   refine it before or after the first real adoption.
9. **`/plugin marketplace add` on the repository as it stands.** The manifest
   pair must parse and the plugin must appear; run it before writing any of the
   skill bodies, because a manifest error invalidates everything downstream.
10. **The adoption skill end-to-end on the example adopter clone**, once with
    every default accepted and once refusing at stages 4, 5 and 6 — the refusal
    run is the one that proves the guardrails, and it must leave the repository
    with nothing written outside `.selftracked/`.
