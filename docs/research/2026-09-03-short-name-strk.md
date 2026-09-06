<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# Short binary name `strk` — collision research and repository impact

Generated: `date -u` → 2026-09-03T07:54:23Z (initial run); refreshed 2026-09-03.

**Headline finding (read first):** this is not a hypothetical proposal. The
owner already decided this in stage S2 (decision **D3**, `docs/v0-spec.md:2228-2230,3241,4118`)
and it is already implemented: `Makefile:30-32` builds `bin/strk` as a second
copy of `cmd/selftracked` alongside `bin/selftracked`, and a passing fixture
(`INV-176`, `docs/stage-openings/s2.md:46`, name `cli-binary-alias-strk`)
checks both names build from the one main and both answer `-h` with exit 0.
`git diff -- Makefile` in this checkout is empty, i.e. the alias target is
committed history, not in-flight work. What follows documents the collision
evidence D3 already used, re-verifies it, and inventories what is *not yet*
consistent (the binary's own usage/version strings still hardcode
`selftracked` regardless of which alias invoked it — see Part 2).

---

## Part 1 — collision research

### 1a. Is `strk` taken?

| Registry | Verdict | Evidence |
|---|---|---|
| Homebrew formula `strk` | **Not taken** | `https://formulae.brew.sh/api/formula/strk.json` → HTTP 404 (checked via WebFetch) |
| Homebrew cask `strk` | **Not taken** | `https://formulae.brew.sh/api/cask/strk.json` → HTTP 404 |
| Debian/Ubuntu package `strk` | **Not taken** (exact name) | `packages.debian.org` search for keyword `strk`, names-only, returned one substring match only: `golang-strk.kbt-projects-go-libravatar-dev` (a Go avatar library, unrelated) — no package literally named `strk` |
| Arch AUR `strk` | **Not taken** | Web search of `aur.archlinux.org` turned up no package named `strk` (only unrelated `stk`/`stlink`/etc. hits) — UNVERIFIED beyond search-engine coverage; AUR's own search endpoint was not queried directly |
| npm `strk` | **TAKEN** | `https://registry.npmjs.org/strk` → package exists, latest `0.0.15`, maintainer `wighawag`, depends on `@scure/starknet` and `starknet-core` — a Starknet-related JS library, last published 2024-10-23 per WebFetch's read of the registry metadata |
| PyPI `strk` | **Not taken** | `https://pypi.org/pypi/strk/json` → HTTP 404; `pip3 index versions strk` on this machine also → "No matching distribution found" |
| crates.io `strk` | **Not taken** | `https://crates.io/api/v1/crates/strk` → HTTP 404; web search of crates.io turned up no `strk` crate either |
| Go module path `strk` | **Not directly checked at pkg.go.dev** (no network fetch there); irrelevant to this decision anyway — Go modules are import paths (`github.com/Spoloborota/selftracked`), not installed-binary names, and `go install` names the binary after the `cmd/<dir>` directory (see Part 2) |
| GitHub repos named `strk` (exact) | **TAKEN, but low-signal** | `gh api search/repositories?q=strk+in:name` (top 10 by relevance): `strk/gnash` (82★, GNU SWF player — GitHub *user* `strk`'s fork/mirror), `strk/easycartodb` (7★), `strk/qgis_pgis_topoedit` (17★) — same GitHub user `strk` (a long-time OSGeo/PostGIS contributor, not a CLI-tool brand); other hits (`strk20-hackathon`, `peer-on-strk`, `strk-drop-checker`, `strkio/strkio.github.io`) are Starknet ecosystem projects. No repo is a CLI tool that installs a `strk` executable. |
| Docker Hub `strk` | **Not taken** (official library) | `https://hub.docker.com/v2/repositories/library/strk/` → HTTP 404. User-namespace images were not exhaustively enumerable via WebFetch; UNVERIFIED beyond the official-library check |
| STRK the Starknet token / Starknet CLI tooling | **Ticker only, no CLI binary collision** | STRK is Starknet's native gas/governance token (ticker on CoinMarketCap, Coinbase, etc.) — a currency symbol, not a shell command. Starknet's own CLI tooling installs *different* binary names: Starknet Foundry ships `sncast` (RPC/tx CLI) and `snforge` (test framework) — confirmed via `foundry-rs.github.io/starknet-foundry` docs; `starkli` (a separate, unrelated project) installs as `starkli`. Neither installs a `strk` binary. The npm package above (`strk`, a Starknet JS SDK helper) is a *library*, not a CLI — it does not register a shell command. |
| Common shell aliases / oh-my-zsh plugins | **UNVERIFIED, low risk** | No oh-my-zsh plugin or common dotfile convention defining `strk` as an alias was found in search; searches surfaced only unrelated `stk`/`st` hits. Not exhaustively checkable (aliases are per-user, ungoverned). |

**Collision verdict:** the only real collision is **npm's `strk` package**
(a small Starknet JS helper library, 0.0.15, low adoption) — and it is
irrelevant to this decision: npm package names govern `npm install` /
`require()` resolution, not shell `$PATH` binaries; `npm install -g strk`
would not put anything on `$PATH` under that name unless the package
declares a `bin` field pointing a command at `strk` (not confirmed either
way from the registry JSON alone — UNVERIFIED whether it ships a bin
stanza). Homebrew, Debian, AUR, PyPI, crates.io and Docker Hub (official
namespace) are all clean. This matches the owner's own D3 record in
`docs/research/2026-07-18-design-forks-evidence.md:39-47`, which disqualified
`st` (Homebrew self-declared conflict; Debian suckless-`st` bug #629998;
npm `st` ships a bin) and `stk` (owned by the Sound Synthesis Toolkit in
both Homebrew and Debian) but called `strk` "clean, but 4 awkward chars."

### 1b. This machine

```
$ command -v strk
bin/strk
```
This is **this repository's own build output** (untracked, `git status
--porcelain bin/` shows nothing tracked; `bin/` is not a git-ignored-only
artifact check target here but simply outside version control) — produced by
`make binaries` (Makefile:30-32). `file bin/strk` → `Mach-O 64-bit executable
arm64`, byte-identical size to `bin/selftracked` (11996834 bytes both),
consistent with "two copies of the same compiled main," not a third-party
tool. No other `strk` was found on `$PATH`:
```
$ ls /opt/homebrew/bin /usr/local/bin ~/.local/bin ~/go/bin 2>/dev/null | grep -i strk
(no output)
```
`brew search strk` → no exact `strk` match (only `stk`, an unrelated
formula). `npm view strk name version` → confirms the same public npm
package from 1a (`strk` / `0.0.15`) is visible from this machine too — it is
a live registry entry, not a stale search-index artifact. `pip3 index
versions strk` → "No matching distribution found" (`pip` itself is not on
PATH here; `pip3` was used and confirms PyPI is clean, matching 1a).

### 1c. Precedent: project name ≠ binary name

This is a well-established pattern, not a novelty:

- **ripgrep → `rg`**: the crate/project is `ripgrep`, the installed binary is `rg`.
- **fd-find → `fd`**: crates.io package is `fd-find` (name collision on crates.io forced the package rename), the binary is `fd`.
- **the_silver_searcher → `ag`**: project repo name is `the_silver_searcher`, binary is `ag`.
- **Jujutsu → `jj`**: project is "Jujutsu," chose a 2-letter binary `jj` deliberately for fast typing.
- **kubectl → `k`**: unlike the above, this is a *user-configured* shell alias, not a second binary shipped by the project — the project ships only `kubectl`.
- **Terraform → `tf`**: also user-alias territory; HashiCorp ships only `terraform`.
- **Beads → `bd`**: the issue tracker's own installed binary is named `bd`, distinct from the project name "Beads" (referenced in a user-level instruction file as a direct precedent for this exact "short binary, long project name" shape).
- **git, gh, docker compose**: control examples where the CLI name equals (or is a direct compound of) the project name — included for contrast, not as counter-evidence; they show the pattern is a choice, not a law.

Pattern: shipping a second, shorter, purpose-built binary name alongside (or
instead of) the full project name is common and precedented (`rg`, `fd`,
`ag`, `jj`, `bd`); this project's own D3 already lands on the same shape —
full project/module name `selftracked`, short invocation alias `strk`.

---

## Part 2 — repository impact if the binary answers to `strk`

### 2.0 Current state (already built, not proposed)

`Makefile:14,30-32`:
```
BIN     := bin/selftracked
...
binaries: ## Build bin/selftracked and its strk alias from the one main
	$(GO) build -trimpath -o bin/selftracked ./cmd/selftracked
	$(GO) build -trimpath -o bin/strk ./cmd/selftracked
```
Both binaries are built from the same `cmd/selftracked` package — i.e. this
is **Option (B)**-shaped already (see 2.3): `selftracked` stays the primary
build output/PATH name, `strk` is a second, separately-installed alias
produced by the same source. It is **not** an argv0-aware single binary
(Option C) and **not** a post-install symlink (a variant of A/B) — it is two
independently compiled copies, which doubles the on-disk binary size
(2×11996834 bytes observed) and means every literal string baked into the
binary (usage text, version string) is identical in both copies regardless
of which name invoked them:

- `internal/cli/dispatch.go:328` — `fmt.Fprintf(e.Stdout, "usage: selftracked <verb> [args]\n...")` — **hardcoded**, prints "selftracked" even when run as `strk`.
- `internal/version/version.go:9` — `func String() string { return "selftracked " + Version }` — **hardcoded**, same issue: `strk --version`-equivalent output would still say "selftracked 0.x.y".
- No `os.Args[0]` self-name detection exists anywhere in `cmd/` or `internal/` (only unrelated use in `internal/schema/gates_test.go:1387`, a test re-exec helper, not runtime self-naming).

So today, running `bin/strk prime` works (same verb dispatch), but its usage
and version text still self-identify as "selftracked" — a latent
inconsistency, not a blocker, and not itself scoped by this research task to
fix.

### 2.1 `git grep -n -w selftracked` counts by area (word-bounded)

```
$ git grep -c -w selftracked -- cmd/       → 0 files with the literal word "selftracked" as its own token (cmd/ hits are all substrings inside github.com/Spoloborota/selftracked import paths or .selftracked/, which -w's word-boundary regex does not isolate the way intended — see caveat below)
```
Caveat on method: `git grep -c -w` counts **matching lines per file**, and
`-w` only guards `selftracked` from being part of a larger identifier like
`selftrackedfoo`; it does **not** separate "the binary being invoked" from
"the module path" or "the directory name" when those substrings independently
satisfy word-boundaries (e.g. `github.com/Spoloborota/selftracked/internal/cli`
contains `selftracked` as a `/`-delimited, hence word-bounded, token). The
raw per-area line counts (word-bounded, all classes mixed):

| Area | Files with ≥1 match | (raw `git grep -c -w selftracked` file count) |
|---|---|---|
| `cmd/` | 3 | `cmd/selftracked/catalog_doc_test.go`, `cmd/selftracked/main.go`, `cmd/selftracked/main_test.go` |
| `internal/` | 196 files | dominated by class (ii): import paths `github.com/Spoloborota/selftracked/internal/...` and `.selftracked/` path literals in tests/scaffold templates |
| `docs/v0-spec.md` | 39 lines matched | mix of prose (class ii) and a handful of literal invocation examples (class i, e.g. line 3379's `command -v selftracked`) |
| `docs/` (other files) | not separately re-run; see targeted `command -v selftracked` and `bin/selftracked` tables below for the class-(i) subset |
| `openspec/` | 78 files | almost entirely class (ii) — proposal prose referencing "the selftracked project/tracker," not binary invocation; openspec change titles quoted verbatim in `docs/v0-spec.md`'s changelog are not binary-invocation sites |
| `PROMPT.md`, `AGENTS.md`, `README.md`, `Makefile` (top-level) | 48 lines matched combined | see class breakdown below — this is where the highest density of true class-(i) sites lives |
| `.claude/` | 6 files | see `.claude/settings.json:15` cited below (class i — a `command -v`/hint string) |
| `.selftracked/hooks/` | 2 files (`post-commit`, `pre-commit`) | both class (i): `command -v selftracked` |
| `.github/` | 1 file (`ci.yml`) | class (i): builds/references `bin/selftracked` |

Given the volume (196 files in `internal/` alone, mostly class ii — import
paths and `.selftracked/` test fixture paths), a full manual per-line
classification of all ~370 matched files was **not performed**; instead the
class-(i) subset (the only class that changes under any of options A–D) was
isolated directly by pattern, below, which is the actionable list.

### 2.2 Class-(i) files — binary being invoked (exact list, read-only)

**`bin/selftracked` literal path** (`git grep -c "bin/selftracked"`):
```
docs/research/2026-09-01-plugin-distribution-feasibility.md   5
Makefile                                                        4
.github/workflows/ci.yml                                        3
openspec/changes/the-gate-names-its-partition/proposal.md       2
openspec/changes/worklog-mixed-increments-shape-is-refused/proposal.md  1
openspec/changes/import-tasks-refuse-a-repeat-corpus/proposal.md        1
openspec/changes/corpus-json-refuses-duplicate-keys/proposal.md         1
internal/scaffold/testdata/golden/PROMPT.md                     1
internal/scaffold/templates/PROMPT.md                           1
internal/scaffold/content_test.go                                1
docs/research/2026-09-02-plugin-install-design-draft.md         1
README.md                                                        1
PROMPT.md                                                         1
```
(13 files, 23 lines total)

**`command -v selftracked`** (the git hooks' reachability check):
```
.selftracked/hooks/post-commit                                   1
.selftracked/hooks/pre-commit                                    1
internal/scaffold/templates/hooks/post-commit                    1
internal/scaffold/templates/hooks/pre-commit                     1
internal/scaffold/testdata/golden/.selftracked/hooks/post-commit 1
internal/scaffold/testdata/golden/.selftracked/hooks/pre-commit  1
internal/scaffold/hookscript_test.go                              1  (comment referencing the branch)
docs/v0-spec.md                                                    1
docs/v0-test-design.md                                             1
docs/v0-entity-state-reference.md                                  2
docs/research/2026-09-01-plugin-distribution-feasibility.md       3
docs/research/2026-09-02-plugin-install-design-draft.md            1
```
(12 files, 15 lines total) — **this is the exact "tracked git hooks call
`command -v selftracked`" surface the task description named.** The live
hooks (`.selftracked/hooks/{pre,post}-commit`) and their generator templates
(`internal/scaffold/templates/hooks/{pre,post}-commit`) plus the golden test
fixtures that pin their exact byte content
(`internal/scaffold/testdata/golden/.selftracked/hooks/{pre,post}-commit`)
are three copies of the same two files that must all move together if the
hook probe is ever pointed at `strk` instead of (or in addition to)
`selftracked`.

**`go install .../cmd/selftracked`**:
```
README.md:69:   go install github.com/Spoloborota/selftracked/cmd/selftracked@latest
```
**Usage/version strings baked into the binary**:
```
internal/cli/dispatch.go:328   fmt.Fprintf(e.Stdout, "usage: selftracked <verb> [args]\n...")
internal/version/version.go:9  func String() string { return "selftracked " + Version }
```
**SessionStart hook / `.claude/settings.json`**:
```
.claude/settings.json:15   "command": "sh -c 'selftracked prime --json ... || { selftracked load ... }
                             ... hint\":\"install selftracked (go install ./cmd/selftracked) and run selftracked load ...'"
```
**Makefile build targets** (already covers both names — see 2.0):
```
Makefile:14   BIN     := bin/selftracked
Makefile:30   binaries: ## Build bin/selftracked and its strk alias from the one main
Makefile:31       $(GO) build -trimpath -o bin/selftracked ./cmd/selftracked
Makefile:32       $(GO) build -trimpath -o bin/strk ./cmd/selftracked
```

### 2.3 Classes (ii) and (iii) — do NOT change under a renaming/aliasing decision

- **(ii) project/module name**: `github.com/Spoloborota/selftracked` (120
  files matched by `git grep -c "github.com/Spoloborota/selftracked"`) — the
  Go module path, which per the task's own framing stays `selftracked`
  regardless of binary invocation name; renaming it is a separate, far more
  invasive action not in scope here. Also `.selftracked/` as the on-disk
  state directory name (215 files matched by `git grep -c "\.selftracked/"`)
  — this is data-directory convention (like `.git/`), independent of what
  the binary that manages it is called; changing the binary's invocation
  name does not imply renaming this directory, and nothing in the task
  framing asked for that.
- **(iii) env vars / config keys**: `SELFTRACKED_*` (21 files matched by
  `git grep -c "SELFTRACKED_"`) — e.g. `SELFTRACKED_WRITE_ROOTS` (the pilot
  sandbox guard per user memory) — these are namespace prefixes for
  environment variables and config keys, orthogonal to the binary's argv0.

### 2.4 The Claude Code skill/plugin naming implication

Per `code.claude.com/docs/en/skills` (fetched 2026-09-03), the exact rule for
plugin skills:

> "Plugin skills use a `plugin-name:skill-name` namespace... For example,
> `my-plugin/skills/deploy/SKILL.md` becomes `/my-plugin:deploy`."

And on how a skill gets its command name (table, same page):
> "Plugin `skills/` subdirectory → Command name source: Frontmatter `name`
> or the directory name, namespaced by plugin → Example:
> `my-plugin/skills/review/SKILL.md` → `/my-plugin:review`, or
> `/my-plugin:fancy` with `name: fancy`."

Applied here: to get `/selftracked:strk` as the invocation the owner wants,
the **plugin stays named `selftracked`** (this is what supplies the prefix
before the colon) and the **skill directory (or its frontmatter `name`)
must be `strk`** — i.e. a skill at `<plugin-root>/skills/strk/SKILL.md`
(or any dir name with `name: strk` in frontmatter). A plugin *named* `strk`
would instead produce `/strk:<skillname>` — wrong shape, and would also
detach the plugin's own identity from the project name `selftracked` that
class (ii) keeps everywhere else. This matches the task's own framing
exactly ("`selftracked` for naming the project/plugin," "`strk` ... skill
autocomplete like `/selftracked:strk`").

Note: this repository's *current* project-local skill lives at
`.claude/skills/selftracked/SKILL.md` (frontmatter `name:
selftracked-loop`) — this is a **project-level** skill, not a plugin skill,
so the table's different rule applies here: "In a personal or project
skill, `name` sets only the display label... the command still comes from
the directory name" — i.e. this skill is invoked as `/selftracked`
regardless of the `selftracked-loop` frontmatter name. This is a separate
surface from the hypothetical distributed plugin the task discusses (see
`docs/research/2026-09-01-plugin-distribution-feasibility.md` and
`docs/research/2026-09-02-plugin-install-design-draft.md`, both already in
this repo and already reasoning about plugin packaging).

### 2.5 Options (facts only)

**(A) Rename the binary build target to `strk`, keep `selftracked` as a
symlink installed alongside.**
- Changes: `Makefile:14,30-32` — `BIN` becomes `bin/strk`; the `binaries`
  target's primary `go build -o` output flips, and `selftracked` becomes a
  symlink (`ln -sf strk bin/selftracked`) created by the same target or the
  install step, not a second full compile — this *shrinks* the doubled
  binary-size cost noted in 2.0.
  Note: today's Makefile does the reverse of A — primary is `selftracked`,
  secondary is `strk`.
- Hooks (`.selftracked/hooks/{pre,post}-commit`, plus their two template/
  golden copies, 6 files): `command -v selftracked` still finds it (the
  symlink), so **no hook change is strictly required**, though the probe
  could be switched to `command -v strk` to match a "real" name over an
  alias — that is a choice, not a requirement.
- `go install`: **does not support installing under a different binary name
  in one step for a remote module** — `go install pkg@version` always names
  the output binary after the last path component of the package directory
  (`cmd/selftracked` → binary `selftracked`), confirmed by Go's own
  documented behavior (`go help install` / `go build` doc: "the output
  binary name defaults to the name of the source directory"). To make `go
  install .../cmd/strk@latest` produce `strk` directly, the package
  directory itself would need to be (renamed to, or duplicated as)
  `cmd/strk` — a source-tree change, not a Makefile-only change.
- Homebrew formula: none exists yet in this repo (no `Formula/` dir, no
  `.goreleaser.yml` found by `find . -iname ".goreleaser*"` — none). Whenever
  one is authored, its `bin.install` stanza decides the shipped name(s)
  independently of this decision.
- Plugin `bin/`: whichever file(s) the plugin's `bin/` directory carries are
  a packaging choice at plugin-build time, downstream of whatever the
  Makefile step above produces.

**(B) Keep `selftracked` binary, add `strk` symlink/alias created at
install.** *(This is the shape the current Makefile already approximates,
except via a second full build rather than a symlink — see 2.0.)*
- Changes: none to `BIN` in Makefile; `binaries` target (or an install
  script) adds `ln -sf selftracked bin/strk` instead of a second `go build`.
- Hooks: unchanged, `command -v selftracked` keeps working as today.
- `go install`: same constraint as (A) — still only produces `selftracked`
  under this module layout; a `strk` alias needs a separate step (symlink,
  second `cmd/strk` dir, or `go build -o`) regardless of which name is
  "primary."

**(C) argv[0]-aware single binary that answers to both.**
- Changes: `internal/cli/dispatch.go:328` and `internal/version/version.go:9`
  would need to read `os.Args[0]` (via `filepath.Base`) instead of the
  hardcoded literal `"selftracked"`, so usage/version text matches
  whichever name invoked it. **Not implemented today** (verified: no
  `os.Args[0]` use outside one unrelated test helper). This is the only
  option that fixes the 2.0-noted self-identification inconsistency without
  needing two files on disk — a single binary, installed/symlinked under
  either name, self-reports correctly either way.
- Everything else (hooks' `command -v`, `go install` binary naming, Makefile
  targets) is identical to whichever of A/B supplies the on-disk name(s);
  C is orthogonal to those — it only changes what the binary *prints*.

**(D) Shell alias only** (`alias strk=selftracked` in the user's own shell
rc, à la `kubectl`→`k`).
- Changes: **none** in this repository — no Makefile, hooks, `go install`,
  or plugin `bin/` change at all. This is the only option that does not
  satisfy the task's stated reasons (skill autocomplete `/selftracked:strk`
  needs a real skill/plugin artifact, not a personal shell alias; a fresh
  human on a new machine gets no `strk` without manually adding the alias).
  Included for completeness/contrast only, per the task's own framing this
  option does not meet the stated goals.

No recommendation is offered among A–D per the task's "facts only" instruction.
