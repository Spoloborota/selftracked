# selftracked

Local-first work tracking for repositories driven by AI agents — a SQLite
database your repo carries, one Go binary with a closed set of verbs, and a
byte-deterministic SQL dump tracked in git as the review surface and the only
sync channel.

[![CI](https://github.com/Spoloborota/selftracked/actions/workflows/ci.yml/badge.svg)](https://github.com/Spoloborota/selftracked/actions/workflows/ci.yml)
[![License: Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.25%2B-00ADD8.svg)](go.mod)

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
> migrates an older tracker forward automatically (forward-only — an older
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
- **Wired into Claude Code.** `init` also installs a SessionStart hook, a
  project rule and a skill under `.claude/`, so a session starts by reading
  `prime` output instead of prose (spec §11).
- **Colocation posture.** On a repository with existing hooks, `init` detects
  them and chains rather than replaces; your gates stay authoritative.
  Adopting is a directory; abandoning is deleting it (plus dropping the one
  chained line from your hook).
- **A real migration door.** `import` backfills an existing project's history
  — terminal states, legacy commit ranges, git-first dates — behind explicit
  relaxations, never silently. See [the migration guide](docs/migration-guide.md).

## Quick start

selftracked v0 targets POSIX environments: its hooks are POSIX `sh` and its
gate suite is exercised by CI on Linux and macOS, while on Windows the hooks
run under Git-for-Windows' `sh` and CI covers only the dump's byte-determinism
there — a stated limitation (spec §9).

Install (Go 1.25+):

```sh
go install github.com/Spoloborota/selftracked/cmd/strk@latest
```

There is no tagged release yet, so `@latest` means the latest commit; to
pin, replace it with a commit sha.

Or build from a clone: `make binaries` → `bin/strk`. There is one binary and
one name: no alias is built, installed or accepted.

```sh
cd your-repo
strk init                        # scaffold + hook activation advice
strk create --title "first task"
strk prime                       # what a session reads at start
strk verify                      # the integrity engine
```

Every verb takes `--json`; `strk help` lists the verbs, and `strk help
<verb> [<sub>]` (or `strk <verb> --help`) prints its page — signature,
flags, examples.

### One writer at a time

The tracker is a single-writer store by thesis: one live database per
machine, one deterministic dump tracked in git, and no merge driver for
`dump.sql` ships or is planned (spec §16 non-goals). Two branches that both
write the tracker and then merge surface loudly by construction — a textual
conflict in `dump.sql`, or a duplicate-key refusal from `strk load`.

That loudness has a sharp edge: git's own conflict tooling can bypass it.
Resolving a merge with `git merge -X ours`, or by hand-deleting one side's
block, produces a clean merge with no conflict at all — and `strk
verify` then passes, because it only checks the dump's internal consistency
and has nothing left to compare the discarded branch's rows against.

So sequence tracker writes: one branch, one agent, one session at a time.
Rebase or replay the second branch's verbs instead of merging two branches
that both touched `.selftracked/`. See `PROMPT.md`'s Sync section (§8.4) for
the recovery recipe when two branches diverge anyway.

### Production paths in a non-Go repository

The scaffolded `post-commit` hook warns when a commit touches a production
path and its message names neither a task (`#NN`) nor an epic slug. Which
paths count is the `production_globs` config key, and its default is
Go-shaped: `internal/** cmd/**`. In a repository without those directories
the set matches nothing and the warning never fires — silently. Set it once
after `init`, as a space-separated list of `case`-style patterns (`*` spans
`/`, so `dir/**` matches everything beneath `dir`):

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

At `init`, give each subproject's real root its own scoped dictionary row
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

## Uninstall

v0 ships no `uninstall` verb, and the files `init` writes carry no
generation marker (`STATE.md` is the one exception: it says "do not
hand-edit"). Removing selftracked from a repository is a manual, ordered
procedure, and the adopter decides file by file whether a generated
document is still theirs to keep.

1. Deactivate the hook. If `init` took over `core.hooksPath`:

   ```sh
   git config --unset core.hooksPath
   ```

   If instead you chained `.selftracked/hooks/pre-commit` (and
   `post-commit`, if you added that too) from your own hooks, delete that
   guarded line from your hook script by hand.

2. Remove the tracker's own namespace:

   ```sh
   rm -rf .selftracked/
   ```

   `.selftracked/dump.sql` is tracked, so this removal still needs a commit
   (step 6) before it takes effect in git.

3. Remove the generated documents, each named exactly — keep any you have
   since hand-edited, since nothing marks which ones changed:
   `PROMPT.md`, `AGENTS.md`, `docs/decisions/_template.md`,
   `docs/research/README.md`, `docs/decisions/README.md`, `work/README.md`,
   `work/runs/README.md`, `work/reports/README.md`.

4. Remove the scaffolded `.claude/` pieces:
   - `.claude/settings.json` — if `init` wrote the whole file (nothing
     existed there before), delete it; if you already had one, `init` never
     touched it and only printed a recipe, so remove the `SessionStart`
     entry you added by hand from that recipe.
   - `.claude/rules/selftracked.md`
   - `.claude/skills/selftracked/` (the whole directory)

5. Your root `.gitignore` needs no edit: `init` never touches it. The
   tracker's ignore lines live in `.selftracked/.gitignore`, which step 2
   removed with the directory. Only a tracker initialised by an earlier
   release has a `# selftracked` block in the root `.gitignore`; remove
   that block if you find one. Its lines all start with `/.selftracked/`,
   plus one `/STATE.md.tmp-*`.

6. Stage and commit the tracked-file cleanup in one commit: whichever of the
   files above were tracked (the generated docs, the `.claude/` pieces,
   `.selftracked/dump.sql`, `.selftracked/.gitignore`), plus the root
   `.gitignore` if you edited it.

7. Optional: remove the binary itself — `rm "$(command -v strk)"` or
   `go clean -i`.

The tracker's history stays recoverable from git as long as
`.selftracked/dump.sql` remains somewhere in it: `strk load` on a
checkout of an old commit rebuilds the database from that commit's dump.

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
