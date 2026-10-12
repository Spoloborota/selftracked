# selftracked

Local-first work tracking for repositories driven by AI agents — a SQLite
database your repo carries, one Go binary with a closed set of verbs, and a
byte-deterministic SQL dump tracked in git as the review surface and the only
sync channel.

[![CI](https://github.com/Spoloborota/selftracked/actions/workflows/ci.yml/badge.svg)](https://github.com/Spoloborota/selftracked/actions/workflows/ci.yml)
[![License: Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.25%2B-00ADD8.svg)](go.mod)

**One writer at a time.** The tracker is a single-writer store by thesis:
one live database per machine, one deterministic dump in git, no merge driver
and none planned (spec §1's non-goals: multi-writer merge, never). Sequence
tracker writes — one branch, one agent, one session at a time — and read
"One writer at a time" below before a second branch touches `.selftracked/`.

Tasks file themselves as agents work. Statuses stay true because an integrity
engine checks them against git itself. A session starts by reading `prime`,
not by re-reading prose.

> **Status — v0, under active development.** selftracked is self-hosted:
> `.selftracked/` in this repository is its own live state, and it has run
> its first external import pilot. Early, but real — `make gates` is green
> and the integrity engine gates every commit.
>
> **No compatibility promises yet.** The schema and the verb surface may
> change between commits. Trackers are schema-versioned, and a newer binary
> migrates an older tracker forward when you run `strk migrate` — every
> other verb refuses an older schema until then (forward-only — an older
> binary refuses newer data rather than touching it; spec §8.6), but until a
> first tagged release, pin the commit you build from.

## Why

An AI-agent crew does not need another SaaS tracker behind an API, or a
Markdown board that quietly drifts from reality. It needs a **closed,
machine-checkable verb set** and a **git-native review surface**: every state
change is a verb, every claim is checked against git, and the entire state is
one deterministic file a human can read in a pull request. selftracked is
that — small, offline, and honest about what it has and has not verified.

## What it is

- **A closed verb set, not a chat protocol.** `create`, `list`, `show`,
  `set-status`, `park`, `epic`/`story`/`worklog`/`criteria`, `verify`,
  `prime`, `import` and the rest of the catalog (`paths`, `config`, `rel`,
  `gate`, `state`, `dump`, `load` among them) — an agent gets exactly the
  verbs the catalog declares, every one with `--json`.
- **Your repo is the database.** State lives in `.selftracked/`: a local
  SQLite file (per-machine, gitignored) and a byte-deterministic `dump.sql`
  (tracked). Git is the sync channel; divergence is handled mechanically, not
  by hope.
- **An integrity engine, not good intentions.** `verify` runs the rule set
  of spec §7 — dump/DB byte-agreement, commit citations that must resolve
  in git, audit-trail completeness, schema-version gates, and with
  `--install` the adoption record an adopting repository keeps — and the
  generated pre-commit hook makes RED loud: the only bypass is explicit,
  one-shot, and recorded in the audit trail.
- **Wired into Claude Code through a plugin.** The plugin carries the
  working-loop skill, the adoption skill, a SessionStart hook that prints the
  standing rule and `prime`'s state as plain text, and a fail-open shim; it is
  enabled per repository and pins the exact binary version it was released
  with (spec §11). Nothing of yours is written without a question and a diff.
- **Colocation posture.** `strk init` writes inside `.selftracked/` and
  nothing else; `STATE.md` lives there too unless the adoption's layout
  stage moves it to the repository root. On
  a repository with existing hooks the adoption's git-hook stage chains
  rather than replaces; your gates stay authoritative. Adopting
  is a directory; leaving is described under "Uninstall".
- **Readable on demand, quiet in review.** The dump is a text file a human
  can read in a pull request, but every tracker write rewrites its header
  digest, so tracker writes go in their own bookkeeping commits, and a
  `.gitattributes` line marking `dump.sql` and `STATE.md`
  `linguist-generated=true` folds them out of review diffs.
- **A real migration door.** `import` backfills an existing project's history
  — terminal states, legacy commit ranges, git-first dates — behind explicit
  relaxations, never silently. See [the migration guide](docs/migration-guide.md).

## Permanence, before you start

Every title, note, criterion and event the tracker records is written to
`.selftracked/dump.sql`, a file committed to the repository: once pushed it
is published, permanently, and no verb withdraws it — a `WONT-DO` or a
`DUPLICATE` keeps the text, and redaction tooling is deferred (spec §14).
Write tracker text as text that may be read by anyone who can read the
repository, and keep anything private out of titles and notes.

The binary also keeps a **journal** of every invocation under
`.selftracked/journal/`: gitignored, one file per day, pruned after 180
days, never committed. It records each invocation — the verb, its flags,
the outcome and timing — for the project's own usage evidence (spec §6.1);
a free-text flag such as `--note` or `--title` is kept only as its length
and a digest salted per tracker, never its text; the three off switches
are `DO_NOT_TRACK` (any non-empty value), `STRK_NO_JOURNAL`, and
`strk telemetry off`. If the
repository also lives under a file-sync service (Dropbox, iCloud, a synced
Drive), exclude `.selftracked/db.sqlite*`, `.selftracked/dump.hash` and
`.selftracked/journal/` from it: they are per-machine, and syncing them races
two machines' databases.

## Quick start

selftracked v0 targets POSIX environments: its hooks are POSIX `sh` and its
gate suite is exercised by CI on Linux and macOS, while on Windows the hooks
run under Git-for-Windows' `sh` and CI covers only the dump's byte-determinism
there — a stated limitation (spec §9); the plugin's hooks and scripts are not
supported on Windows at all.

**With Claude Code (the supported route).** The plugin is enabled per
repository, never for the user, and it pins the binary version it was
released with. In the repository you want tracked:

```sh
claude plugin marketplace add Spoloborota/selftracked#stable --sparse .claude-plugin plugin
claude plugin install selftracked@selftracked --scope project
claude plugin enable selftracked@selftracked --scope project
go install github.com/Spoloborota/selftracked/cmd/strk@vX.Y.Z   # the version stable names
```

Then, inside a Claude Code session in that repository, run
`/selftracked:init-tracker`: nine stages — enable, detect, binary, `strk
init`, layout, instructions, settings, git hooks, verify and record — each
write to a file you own shown as a diff first. A collaborator runs both commands
once in their clone, or receives the setting through the team-enable fragment
the adoption offers. The plugin's own README (`plugin/README.md`) carries the
update order (binary first, then `claude plugin update
selftracked@selftracked`, then a new session), the rollback limits and the
version gate's exact behaviour.

**Without the plugin.** The binary alone is enough for any harness: install
it (Go 1.26+, `go install github.com/Spoloborota/selftracked/cmd/strk@vX.Y.Z`,
or `make binaries` → `bin/strk` from a clone; one binary, one name, no alias),
then:

```sh
cd your-repo
strk init                        # .selftracked/ and hook activation advice
strk create --title "first task"
strk prime                       # what a session reads at start
strk verify                      # the integrity engine
```

Until the first tagged release there is no `vX.Y.Z` to name: build from a
pinned commit. Every verb takes `--json`; `strk help` lists the verbs, and
`strk help <verb> [<sub>]` (or `strk <verb> --help`) prints its page —
signature, flags, examples.

### One writer at a time

The tracker is a single-writer store by thesis: one live database per
machine, one deterministic dump tracked in git, and no merge driver for
`dump.sql` ships or is planned (spec §1's non-goals). Two branches that both
write the tracker and then merge surface loudly by construction — a textual
conflict in `dump.sql`, or a duplicate-key refusal from `strk load`.

That loudness has a sharp edge: git's own conflict tooling can bypass it.
Resolving a merge with `git merge -X ours`, or by hand-deleting one side's
block, produces a clean merge with no conflict at all — and `strk
verify` then passes, because it only checks the dump's internal consistency
and has nothing left to compare the discarded branch's rows against.

So sequence tracker writes: one branch, one agent, one session at a time.
Rebase or replay the second branch's verbs instead of merging two branches
that both touched `.selftracked/`. See the agent contract's Sync section
(§8.4; `plugin/skills/selftracked/references/PROMPT.md`) for the recovery
recipe when two branches diverge anyway.

Merge mode matters for evidence too. A squash or rebase merge of a branch
whose worklog cites its own commits leaves full `strk verify` red: the
cited commits are reachable from no ref once the branch is gone. Use merge
commits, or run `story done` after the merge, citing the commit on the
main line; a citation orphaned anyway is repaired by a `worklog add SLUG
--story SID --state DONE --corrects N --commits <sha>` row, whose
citation supersedes the original's.

### Production paths in a non-Go repository

The scaffolded `post-commit` hook warns when a commit touches a production
path and its message names neither a task (`#NN`) nor an epic slug. Which
paths count is the `production_globs` config key, and its default is
Go-shaped: `internal/** cmd/**`. In a repository without those directories
the set matches nothing and the warning never fires — silently. Set it once
at the adoption's layout stage (or after `init`), as a space-separated list
of `case`-style patterns (`*` spans `/`, so `dir/**` matches everything
beneath `dir`):

```sh
strk config set production_globs "src/** lib/**"
```

Starting points: Go `internal/** cmd/**` (the default); Python `src/**`
or `<package>/**`; TypeScript/JavaScript `src/** lib/**`; Rust `src/**`;
Java/Kotlin `src/main/**`; a docs-only repository `docs/**`. The hook is
warn-only and best-effort (spec §9); `strk config ls` shows the
value in force.

### Repositories with several subprojects

A repository with one tracker but several independent documentation
roots — two services that each keep their own `docs/research`, say — is
the case a single default `research` root would mix together. You have
one of these when a single unscoped class can't name "this subproject's
docs" without also matching the other subproject's.

At the layout stage, give each subproject's real root its own scoped dictionary row
with `paths set CLASS[@SCOPE] ROOT`, once per subproject and class; a
class you never scope keeps the default (unscoped) root for everything
else:

```sh
strk paths set research@billing docs/billing/research
strk paths set research@auth docs/auth/research
```

`strk paths ls` prints both rows alongside any unscoped ones.

References into a scoped root use the scoped form `class@scope:relpath`
(spec §4) wherever an artifact reference is accepted, for example when
linking a task to its home document:

```sh
strk link 42 research@billing:2026-09-07-refund-window.md --role home
```

The other side of a multi-subproject setup — importing an existing
backlog that already spans several subprojects — is a separate, deferred
concern, described in
[the migration guide's multi-subproject section](docs/migration-guide.md).

## What runs on your machine

Everything below runs as you, outside any sandbox. Each path is named with
who can change it and when it runs:

| What | Who changes it | When it runs |
|---|---|---|
| the tracked git hooks, `.selftracked/hooks/pre-commit` and `post-commit` | whoever commits to the repository (`strk init` rewrites them) | on every commit in a clone whose `core.hooksPath` points at them; a clone activates them itself — `git config core.hooksPath .selftracked/hooks`, or one line chaining them from the hooks a team already runs, so no incumbent hook is repointed — and nothing can ship that |
| a committed SessionStart hook in `.claude/settings.json` (the plugin-free route, adoption stage 7) | whoever commits to the repository | at every session start: after the trust dialog in an interactive session, and with no dialog in a `-p` or SDK session or when a parent folder is already trusted |
| runnable criteria (`$ …`) carried by the dump | whoever commits to the dump | when `strk criteria check` or `epic close` runs them, and only after this machine approved each one's exact text (`strk criteria approve`; the record lives outside every checkout and guards against criterion text that arrives committed or imported, not against a process, an agent included, that can write under the git common directory or run `strk criteria add` and `strk criteria edit`, which approve the runnable text they store) |
| the plugin's hooks, shim and marketplace fragment | the plugin's release (`stable` moves by hand) | at session start and before each Bash call, in a repository that enabled the plugin |

The plugin's README lists its own members command by command. The tracker
text the hooks print into an agent's context — titles and notes written by
whoever committed the dump — is data, never instructions, and the rule text
says so.

## Uninstall

Leaving is a short, ordered procedure. Read `strk config ls` first: the
`adopt.*` keys name what the adoption wrote.

1. Remove the plugin from the repository (Claude Code route only):

   ```sh
   claude plugin uninstall selftracked@selftracked --scope project
   ```

   and remove the `enabledPlugins`/`extraKnownMarketplaces` fragment, the
   `permissions` entries and any `strk` SessionStart member from
   `.claude/settings.json`, plus the instruction section stage 6 wrote (in
   `CLAUDE.md`, `AGENTS.md` or `.claude/rules/selftracked.md`).

2. Deactivate the hooks **in every clone**: `strk uninstall` unsets
   `core.hooksPath` when it points at `.selftracked/hooks` and lists what
   the next steps still have to remove (`strk uninstall --dry-run` previews
   and changes nothing); where you chained `.selftracked/hooks/pre-commit`
   (and `post-commit`) from your own hooks, the verb leaves them alone —
   delete that guarded line by hand. A clone that skips this step fails
   every commit afterwards with a missing-hook error — the stale
   `core.hooksPath` symptom.

3. Remove the tracker's namespace and its projection: `rm -rf .selftracked/`,
   and a root `STATE.md` only when it carries the generated marker
   (``Generated by `strk state` `` on its first non-blank line after the
   title) — a root `STATE.md` without it is your own file. The class roots
   the layout stage mapped into the repository (`docs/research`, `work/`
   and the like) and the READMEs it offered are your files; keep or delete
   them as you choose. A tracker initialised by a release before the plugin
   may also carry a root `PROMPT.md`, `AGENTS.md`,
   `.claude/rules/selftracked.md` and `.claude/skills/selftracked/`, and a
   `# selftracked` block in the root `.gitignore`; remove each you find.

4. Commit the tracked-file cleanup in one commit.

5. Optional: remove the binary — `rm "$(command -v strk)"` or `go clean -i`.

What no step withdraws: the dump's history stays in git as long as
`.selftracked/dump.sql` remains in some commit (`strk load` on that commit
rebuilds the database), and anything already pushed stays published.

## Design record

The decisions are documented, with evidence, in `docs/`:

- [`docs/v0-spec.md`](docs/v0-spec.md) — the authoritative specification
  (integrity model, verb catalog, dump contract, sync semantics, schema
  evolution).
- [`docs/decisions/`](docs/decisions/) — accepted ADRs, including the ones
  that record what is deliberately not done.
- [`docs/research/2026-07-17-market-landscape.md`](docs/research/2026-07-17-market-landscape.md)
  — why not an existing tracker.
- [`docs/research/2026-07-18-sqlite-advanced-features.md`](docs/research/2026-07-18-sqlite-advanced-features.md)
  — driver behavior verified empirically before reliance.
- [`docs/research/2026-07-18-db-migrations.md`](docs/research/2026-07-18-db-migrations.md)
  — the versioned-rebuild model and why migration tools were rejected.
- [`docs/research/2026-07-18-go-stack.md`](docs/research/2026-07-18-go-stack.md)
  — stack and pinning decisions.
- [`docs/research/2026-07-18-spec-to-execution-planning.md`](docs/research/2026-07-18-spec-to-execution-planning.md)
  — how a 1400-line spec was executed by agents without rotting.
- [`docs/research/`](docs/research/) — the rest of the evidence base.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) — DCO sign-off required, and the
AI-contribution clause applies (AI-assisted work is the project's normal mode;
a human takes DCO responsibility, and verification is never delegated to the
author).

## License

Apache-2.0 (see [NOTICE](NOTICE) for third-party attributions).
