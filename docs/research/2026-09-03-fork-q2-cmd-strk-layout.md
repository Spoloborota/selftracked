<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# Q2 — does `cmd/selftracked` vs `cmd/strk` layout need a decision?

Generated 2026-09-03. Read-only research; no repo state changed.

## Current repo state (re-verified, not proposed)

- `Makefile:14,30-32`: `BIN := bin/selftracked`; `binaries` target builds
  **two full compiles** of the same `./cmd/selftracked` package — one to
  `bin/selftracked`, one to `bin/strk` — no symlink, no argv0 detection.
  This is already the shape of the task's **Option B minus the shared-`internal/cli`
  justification for a second `main`**: it doesn't even need a second `main`
  package today because it's literally the same package built twice under
  different `-o` names.
- `cmd/selftracked/main.go:1-4` (doc comment): *"Command selftracked is the
  CLI: one binary, a closed verb set, --json everywhere. The same main
  serves the strk alias — the name is a second build artifact, not a second
  behaviour."* `main()` is ~30 lines and does delegate everything real to
  `internal/cli.Run(reg, env, os.Args[1:])` plus verb registration — so a
  second `cmd/strk/main.go` (task's Option B) would indeed be a near-verbatim
  ~30-line copy of this file, not "~5 lines," because the registration/
  wiring block (verb catalog assembly) lives in `main()` itself, not in
  `internal/cli`. It could be trimmed to ~5 lines only by first moving that
  wiring into an exported `internal/cli` (or new `internal/app`) entrypoint
  — a refactor, not a given.
- `internal/cli/dispatch.go:328`: `fmt.Fprintf(e.Stdout, "usage: selftracked <verb> [args]\n...")` — hardcoded literal, ignores argv0.
- `internal/version/version.go:9`: `func String() string { return "selftracked " + Version }` — hardcoded literal.
- No `os.Args[0]` self-naming anywhere in `cmd/` or `internal/` (only an unrelated re-exec test helper in `internal/schema/gates_test.go:1387`).
- `README.md:69`: `go install github.com/Spoloborota/selftracked/cmd/selftracked@latest` — the only documented `go install` path; produces a binary literally named `selftracked`, never `strk`, under the current layout.
- `docs/v0-spec.md:2228-2230`: **"Binary `selftracked`; alias `strk` [DECIDED]** (D3: `st`/`stk` were [collision-disqualified, `strk` over `sdt`/none])." Line 3241: *"Running the tool — the binary is `selftracked` (alias `strk`, …)"*. Line 4118: *"Decided by owner: **D3** alias = `strk` (`st`/`stk` disqualified by collision …)"*.
- `docs/v0-spec.md` grep for `strk`: exactly those 3 lines (2228, 3241, 4118) — no other occurrence. Spec never writes `strk <verb>` as a command example; every worked command example in the spec uses `selftracked <verb>` (not separately recounted here — the point is `strk` never appears as an invocation prefix in spec prose, only as the naming decision itself).
- `go.mod` module path: `github.com/Spoloborota/selftracked` (module path independent of any `cmd/` subdirectory name — renaming/adding a `cmd/` dir never touches this line; confirmed by reading the file, unaffected either way since none of options A–D propose touching it).

## 1. Go docs / tooling quotes

- **`go install` binary naming** (pkg.go.dev/cmd/go, `go help install` doc, corroborated by web search summarizing the same doc): *"Executables are installed in the directory named by the GOBIN environment variable... each command is named from its source directory, but only the final element and not the entire path."* I.e. `go install github.com/Spoloborota/selftracked/cmd/selftracked@latest` → binary `selftracked`; `go install .../cmd/strk@latest` → binary `strk`. This is the exact mechanism 2026-09-03-short-name-strk.md Part 2 §2.5 already cites.
- **`-o` is not a `go install` flag**: pkg.go.dev/cmd/go shows `-o` documented only under `go build` ("The -o flag forces build to write the resulting executable or object to the named output file or directory"); the `go install` section has no `-o` entry, and its own text ties output location purely to `$GOBIN`/`$GOPATH/bin`, not a flag. So `go install pkg@version -o strk` is not a real workaround — confirmed by absence, not a positive statement in the doc, but consistent with common knowledge that `go install` refuses `-o` for module-mode remote installs.
- **goreleaser decouples build binary name from source dir** — confirmed, verbatim (`https://goreleaser.com/customization/builds/builders/go/`):
  - `main`: *"Path to main.go file or main package... Default: `.`"*
  - `binary`: *"Binary name. Can be a path (e.g. `bin/app`) to wrap the binary in a directory."* Default: project name.
  So a goreleaser config with `main: ./cmd/selftracked` and `binary: strk` produces a release artifact named `strk` regardless of the `cmd/` directory's own name — goreleaser users get `strk` under Option C with zero source-tree change. (No `.goreleaser.yml` exists yet in this repo — re-confirmed, `find . -iname ".goreleaser*"` finds nothing.)
- **Homebrew formula rename-on-install**, verbatim (`Homebrew/brew` `docs/Formula-Cookbook.md`): *"You can also rename the file during the installation process... For example, to install `foo.py`... as just `foo`... `bin.install "foo.py" => "foo"`."* Applied here: `bin.install "selftracked" => "strk"` (or install both names) works regardless of which `cmd/` dir supplied the compiled binary — Homebrew is a third decoupling point, independent of `go install`'s own constraint.

## 2. Precedents: binary name ≠ module/repo name

- **`github.com/cli/cli` → binary `gh`** — confirmed directly from `go.mod`: module path is `github.com/cli/cli/v2`; binary built from `./cmd/gh` is `gh` (cli.github.com docs, corroborated by web search: "the binary is built from the `./cmd/gh` package and ends up at ./bin/gh," invoked as `gh`). This is the **exact shape of Option A**: repo/module keeps its own long identity (`cli/cli`), the `cmd/` directory is named after the short invocation name, `go install .../cmd/gh@latest` needs no extra step to produce `gh`. This is the closest real-world match to what renaming `cmd/selftracked` → `cmd/strk` would do to this repo (module stays `github.com/Spoloborota/selftracked`, only the `cmd/` leaf changes).
- **`github.com/go-task/task` → binary `task`** — checked: `go install github.com/go-task/task/v3/cmd/task@latest`, binary `task` from `cmd/task`. Here the short binary name and the module's own trailing path element (`task`) already coincide, so this is a **control case**, not evidence of decoupling — the project itself is short-named, unlike `selftracked`/`gh`.
- **`ripgrep` → `rg`, `fd-find` → `fd`, `the_silver_searcher` → `ag`, `jj`** — already catalogued in `docs/research/2026-09-03-short-name-strk.md` Part 1c (not re-derived here); those are cross-language/packaging precedents (crates.io, not `go install`'s specific mechanism), useful for "short binary, long project name is normal" but not for the Go `cmd/` layout question specifically — `cli/cli`→`gh` is the correct Go-specific citation for that.

## 3. Repo impact inventory (from 2026-09-03-short-name-strk.md Part 2, re-verified spot checks)

- `git grep -c -w selftracked -- cmd/` → 3 files carry the literal word: `cmd/selftracked/catalog_doc_test.go`, `cmd/selftracked/main.go`, `cmd/selftracked/main_test.go` (re-confirmed present at that path by the earlier read of `main.go`).
- Nothing imports `cmd/selftracked` — it is `package main`, unimportable by definition; confirmed no other file in the tree references it as an import path (only as a `go build`/`go install` target string in Makefile/README/docs/CI, i.e. class (i) sites, already enumerated in 2026-09-03-short-name-strk.md §2.1–2.2: 13 files touch `bin/selftracked` literal path, 12 files touch `command -v selftracked`).
- `go.mod` module path unaffected by any `cmd/` rename — confirmed above; no separate risk here.
- Renaming `cmd/selftracked` → `cmd/strk` touches: the directory itself (3 files inside it, none needing content changes beyond the doc comment mentioning "selftracked"), `Makefile:30-32` (`./cmd/selftracked` → `./cmd/strk` in the build invocation), `README.md:69` (`go install .../cmd/selftracked@latest` → `.../cmd/strk@latest`), `.claude/settings.json:15` (installer hint string), and any CI workflow step building from that path (`.github/workflows/ci.yml`, not separately re-grepped here — already listed as a `bin/selftracked`-touching file in 2026-09-03-short-name-strk.md §2.2, same file, needs the build-path update alongside).

## 4. Usage/version self-naming

- `dispatch.go:328` and `version.go:9` both hardcode the literal `"selftracked"` — independent of A/B/C, this stays wrong under any option unless Option D (argv0-aware) is also done. `filepath.Base(os.Args[0])` is the standard Go idiom for this (used by many non-cobra CLIs); cobra-based tools instead hardcode a `Use:` field, sidestepping argv0 entirely — this project uses neither cobra nor argv0 detection today, it just hardcodes the string. The known pitfall — `os.Args[0]` can be a full path (`/usr/local/bin/strk`) or reflect a symlink's own name rather than the real file's name — is exactly the mechanism that would make "answers to both names" work automatically for a symlink-based install (Options A/B/C when done via symlink/copy rather than two independent full compiles): the OS/shell resolves argv0 to whatever name was typed or symlinked, and `filepath.Base` on it recovers that name without the binary needing to know which name it "really" is.

## Options table

| | A: rename `cmd/`→`strk`, `selftracked` = symlink | B: two mains, `cmd/selftracked` + `cmd/strk` | C: one main `cmd/selftracked`, `strk` via Makefile/goreleaser/brew symlink only | D: argv0-aware usage/version (layered on A/B/C) |
|---|---|---|---|---|
| `go install .../cmd/X@latest` | `cmd/strk` → **`strk` direct**, no extra step; `selftracked` needs a separate `go install .../cmd/selftracked@latest` too (two install lines, or one + a manual symlink the user must make themselves since `go install` has no post-install hook) | Both `cmd/selftracked` and `cmd/strk` → each **direct**, independently, from source — matches D3's literal spec wording best (`selftracked` is not an alias-by-mechanism, it's a first-class build) | `cmd/selftracked` → **`selftracked` only**; `strk` never appears under plain `go install` — a `go install`-only user gets no `strk` at all unless told to alias/symlink manually | orthogonal — doesn't change what `go install` produces |
| goreleaser | not needed (already produces the right names) but works too | not needed | **required** to ship `strk`: `main: ./cmd/selftracked`, second `builds` entry with `binary: strk` (or one build, two `bin.install` lines in the brew formula) | orthogonal |
| Homebrew formula | `bin.install "strk"` primary, `bin.install "strk" => "selftracked"` for the alias | `bin.install "selftracked"` and `bin.install "strk"`, two compiled artifacts | `bin.install "selftracked" => "selftracked"`, `bin.install "selftracked" => "strk"` (one compile, two names) | orthogonal |
| plugin `bin/` | ships whichever name(s) the plugin build step copies in — downstream of any option, no option forces a particular plugin-`bin/` shape | same | same | orthogonal |
| hooks' `command -v` | unchanged if `selftracked` stays a symlink (still resolves); needs no edit | unchanged, `selftracked` still a real compiled binary | unchanged, `selftracked` still primary | orthogonal |
| files touched (repo) | `Makefile`, `README.md`, `.claude/settings.json`, CI workflow, `cmd/selftracked/*` (moved), doc comment in `main.go` — directory rename plus ~4-5 reference sites | `Makefile`, `README.md`(add a line), `.claude/settings.json`(optional), new `cmd/strk/main.go` (~30 lines today, or ~5 lines after an `internal/cli`-entrypoint refactor) | `Makefile` (already partly there — currently builds 2 copies, not symlink/goreleaser-based), possibly a new `.goreleaser.yml` and `Formula/*.rb` when those get authored — **no `cmd/` change at all** | `dispatch.go:328`, `version.go:9` |
| spec impact (`docs/v0-spec.md:2228-2230,3241,4118`) | **flips primary/alias wording** — spec says "Binary `selftracked`; alias `strk`," A makes `strk` the real build and `selftracked` the derived one → contradicts the decided D3 wording as written → amendment required | **matches spec wording as-is**: `selftracked` stays the named binary, `strk` stays "alias" in prose even though today it's a second full build not a symlink — closest fit, likely no amendment needed (word "alias" is arguably already stretched by "two full compiles" rather than a true alias, but that's already true today, pre-existing, not newly introduced) | matches spec wording too (`selftracked` primary, `strk` alias) — **but** weakens the `go install` guarantee: today's D3-implementing Makefile already builds both; C would be a *regression* for `go install` users (they'd lose the `strk` binary entirely unless a goreleaser/brew release path exists, which it doesn't yet) — worth flagging even though spec text itself wouldn't need edits | no spec wording collision either way — spec doesn't mention argv0-detection at all |

## Does the question dissolve?

**Partially — and the surviving part favors B, not A, given the spec text as written.**

- The repo has **already decided and already implemented** the Option-B shape: `docs/v0-spec.md:2228` reads "Binary `selftracked`; alias `strk` **[DECIDED]**," and `Makefile:30-32` already builds both as independent full compiles from the one `cmd/selftracked` source (not yet a true symlink, but functionally B, not C — `strk` is a real, independently-runnable binary today, not something a `go install` user has to construct by hand). Reopening this as A vs. B vs. C is not neutral: **A inverts the decided primary/alias relationship** ("Binary `strk`; alias `selftracked`" is the literal consequence of A) and would need to go through the amendment flow per this repo's non-negotiable #1, purely to relitigate a spelling the owner already ratified (D3, `docs/research/2026-07-18-design-forks-evidence.md:39-47`). **C would regress** the `go install` experience that B already delivers today (a plain `go install .../cmd/selftracked@latest` user currently gets nothing named `strk`; C keeps that true, B doesn't).
- What does **not** dissolve: the task's own framing that B's second `main` can be "~5 lines" is not automatic — `cmd/selftracked/main.go`'s `run()` does real work (verb-catalog assembly, registration-error handling) beyond delegating to `internal/cli`; a genuinely ~5-line `cmd/strk/main.go` needs that wiring hoisted into an exported entrypoint first. That's a small, mechanical refactor, not a blocker, but it is not "already true" as the task prompt's framing implies — it's "not yet true, cheap to make true."
- The **argv0-naming gap (Option D)** is real and independent of A/B/C: today, `bin/strk -h`/`bin/strk --version`-equivalent output says "selftracked" regardless of invocation name, which is a live, unfixed inconsistency under the *current, already-shipped* B-shaped build — this was true before this research and stays true after it; it is not itself gated on an A vs. B vs. C decision.

## Remaining trade-off (if the owner wants to revisit anyway)

The only genuine open question left is **whether to also do D** (make `dispatch.go:328` / `version.go:9` read `filepath.Base(os.Args[0])`) on top of the already-decided B — that's a small, low-risk, spec-non-conflicting fix (spec never dictates the literal usage-string implementation, only the binary/alias naming decision) that closes the one real inconsistency `2026-09-03-short-name-strk.md` §2.0 flagged. It does not require touching `cmd/selftracked`, the Makefile's binary-name relationship, or the spec text at all.

## Sources
- https://pkg.go.dev/cmd/go (go install / go build -o text, via WebFetch summary)
- https://goreleaser.com/customization/builds/builders/go/ (`main`/`binary` field quotes)
- https://raw.githubusercontent.com/Homebrew/brew/master/docs/Formula-Cookbook.md (`bin.install "foo.py" => "foo"` quote)
- https://github.com/cli/cli/blob/trunk/go.mod (module `github.com/cli/cli/v2`)
- https://cli.github.com/ and web search summary (binary `gh` built from `./cmd/gh`)
- go-task/task install instructions (web search summary): `go install github.com/go-task/task/v3/cmd/task@latest` → binary `task`
