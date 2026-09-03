<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated 2026-09-01 as in its header. -->

# Init Inventory — Exact Output from Code

## 1. staticFiles and hookFiles Tables (lines 60-160)

### staticFiles — templates mapped to repo root targets
```
68:var staticFiles = []struct{ tmpl, target string }{
69:	{"templates/PROMPT.md", promptTarget},
70:	{"templates/AGENTS.md", agentsTarget},
71:	{"templates/adr_template.md", "docs/decisions/_template.md"},
72:	{"templates/readme_research.md", "docs/research/README.md"},
73:	{"templates/readme_decisions.md", "docs/decisions/README.md"},
74:	{"templates/readme_work.md", workReadme},
75:	{"templates/readme_runs.md", "work/runs/README.md"},
76:	{"templates/readme_reports.md", "work/reports/README.md"},
77:	{"templates/claude_rule.md", ".claude/rules/selftracked.md"},
78:	{"templates/claude_skill.md", ".claude/skills/selftracked/SKILL.md"},
79:	{settingsTemplate, settingsTarget},
80:}
```

Where constants (lines 40-49) resolve to:
- `promptTarget = "PROMPT.md"`
- `agentsTarget = "AGENTS.md"`
- `workReadme = "work/README.md"`
- `settingsTarget = ".claude/settings.json"`

### hookFiles — git hooks under .selftracked/hooks/
```
152:var hookFiles = []struct{ tmpl, name string }{
153:	{"templates/hooks/pre-commit", "pre-commit"},
154:	{"templates/hooks/post-commit", "post-commit"},
155:}
```

## 2. Template Files and Sizes

```
621 bytes      AGENTS.md
20730 bytes    PROMPT.md
621 bytes      adr_template.md
1611 bytes     claude_rule.md
543 bytes      claude_settings.json
5704 bytes     claude_skill.md
809 bytes      gitignore
511 bytes      readme_decisions.md
460 bytes      readme_reports.md
679 bytes      readme_research.md
388 bytes      readme_runs.md
1457 bytes     readme_work.md
2898 bytes     hooks/post-commit
2003 bytes     hooks/pre-commit
```

## 3. Full Content of claude_settings.json

```json
{
  "permissions": {
    "deny": [
      "Bash(sqlite3:*)"
    ]
  },
  "hooks": {
    "SessionStart": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "sh -c 'selftracked prime --json 2>/dev/null || { selftracked load >/dev/null 2>&1 && selftracked prime --json; } || echo \"{\\\"error\\\":\\\"selftracked state unavailable\\\",\\\"hint\\\":\\\"run selftracked load (if load refuses a newer dump, upgrade selftracked); see .selftracked/dump.sql\\\"}\"'"
          }
        ]
      }
    ]
  }
}
```

## 4. Head -30 of claude_skill.md Template

```
---
name: selftracked-loop
description: The selftracked working loop — how to prime, refine the backlog, pick and execute a story, and close out a session. Invoke at the start of any work session on a selftracked repo.
---

# The selftracked working loop

1. **`prime`.** Run `selftracked prime --json`. If it reports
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
     newer state, the local database is stale): `selftracked load
     --force` replaces the local database with the tracked dump (it
     prints what it discards first); re-apply any unsynced local writes
     through verbs, then re-prime.
   - **Local database is the good side** (the working-tree dump was
     clobbered by a checkout, a merge resolution or a hand edit, while
     the database holds writes that never reached git): discard nothing
     — `selftracked dump`, then `selftracked verify`. A `FAIL R1:
     STATE.md does not match the database (stale projection); run
     selftracked state` is part of the procedure, not a new failure: run
```

## 5. Head -20 of claude_rule.md Template

```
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

## 6. Git Hooks Activation and .gitignore Handling

### How core.hooksPath is Activated (from activate.go)

Git hooks are activated conditionally and communicated via printed advice:

- **clean repo** (no core.hooksPath, no incumbent hooks): print takeover command
  ```
  git config core.hooksPath .selftracked/hooks
  ```

- **repo with existing hooks**: print chaining recipe
  - In `.git/hooks/pre-commit`: `[ ! -x .selftracked/hooks/pre-commit ] || .selftracked/hooks/pre-commit || exit $?`
  - At TOP of `.git/hooks/post-commit`: `[ ! -x .selftracked/hooks/post-commit ] || .selftracked/hooks/post-commit`

- Hook activation is **not automatic** — init() prints advice; the user/owner must run the git config command or chain manually
- Both tracked hooks are EXECUTABLE and stored in `.selftracked/hooks/` (tracked, not gitignored)
- Trust note attached: "(repo-tracked hooks execute on your machine — enable only on repos you trust.)"

### .gitignore Merging (from mergeGitignore function)

init() appends to .gitignore (or creates it) via `mergeGitignore()`:

- Reads embedded template `templates/gitignore`
- Appends only NEW lines (no duplicates, skips comment lines)
- Adds section header: `# selftracked`

Template contents (.selftracked/db.sqlite, per-machine files):
```
# selftracked — local, per-machine files (the tracked surface is dump.sql).
# Anchored to the repo root: unanchored patterns would also match nested
# copies (a test fixture, a vendored tree).
/.selftracked/db.sqlite*
/.selftracked/dump.hash
/.selftracked/skip-pending
/.selftracked/instance.salt*

# The four staging files the atomic-rename producers write beside their
# targets (spec section 9). Each is listed EXPLICITLY: two of them already
# fell under a prefix above, and a coverage that holds by accident is one
# a rename of the ignore lines silently drops. A crash orphan under these
# names is inert — read by nothing, swept by no verb — and must never
# surface as untracked work.
/.selftracked/db.sqlite.load-*
/.selftracked/dump.sql.tmp-*
/.selftracked/instance.salt.tmp-*
/STATE.md.tmp-*
```

## 7. PROMPT.md and AGENTS.md Generation

From scaffold.go grep results:

```
/internal/scaffold/scaffold.go:5:// template, PROMPT.md, AGENTS.md, the `.claude/` rule and skill, and the
/internal/scaffold/scaffold.go:40:	promptTarget   = "PROMPT.md"
/internal/scaffold/scaffold.go:41:	agentsTarget   = "AGENTS.md"
/internal/scaffold/scaffold.go:69:	{"templates/PROMPT.md", promptTarget},
/internal/scaffold/scaffold.go:70:	{"templates/AGENTS.md", agentsTarget},
/internal/scaffold/scaffold.go:96:// (writeStatic), so an adopted repo's own PROMPT.md/README/ADR files
```

Both PROMPT.md and AGENTS.md:
- Are embedded templates (generated by init)
- Written by `writeStatic()` function
- **Protected on adoption**: if adopter already has these files, they are NOT clobbered
- Both are in the `staticFiles` table (lines 69-70)

## Directories Created by makeDirs()

- `.selftracked/` (instance directory)
- `.selftracked/hooks/` (hook scripts location)
- `.claude/rules/`
- `.claude/skills/selftracked/`
- All default root paths: `docs/research`, `docs/decisions`, `work`, `work/runs`, `work/reports`

## Complete Init Write Sequence (from writeScaffold function)

1. Check existing state (clone guard, force check)
2. Create all directories (makeDirs)
3. Build fresh database OR refresh existing (buildOrRefresh → buildDatabase or refreshDatabase)
4. Write static files from templates (writeStatic) — PRESERVES adopter's existing PROMPT.md/AGENTS.md
5. Write git hooks to `.selftracked/hooks/` (writeHooks) — ALWAYS overwrites (selftracked owns these)
6. Merge .gitignore entries (mergeGitignore)
7. Return list of preserved files (adoption-only)

## Additional Generated Files (Database/State)

Beyond templates, init also creates/refreshes:
- `.selftracked/db.sqlite` (SQLite database with schema + seeded meta rows and default path dictionary)
- `.selftracked/dump.sql` (deterministic SQL dump, tracked in git)
- `STATE.md` (derived state report from database)
