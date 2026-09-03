<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated 2026-09-01 as in its header. -->

# Prior art: distributing a compiled CLI binary a Claude Code plugin/skill/hook depends on

Research date: 2026-09-01. Method: GitHub code/issue search via `gh search`/`gh api`, WebSearch, WebFetch against official docs. Kill criteria (~25 fetches, ≥5 concrete plugin examples) reached; search saturated on repeated patterns.

## 1. Concrete Claude Code plugins and how they get their binary

Three mechanisms observed, all present in real repos:

- **(a) Binary shipped inside the plugin** (bundled, invoked via `${CLAUDE_PLUGIN_ROOT}`)
- **(b) Bootstrapped by a script/hook** (`go install`, `cargo install`, curl+tar, npx wrapper)
- **(c) Declared as a PATH prerequisite in README/plugin.json**, plugin just calls it by name

Examples:

- **Chachamaru127/claude-code-harness** — https://github.com/Chachamaru127/claude-code-harness (3079 stars, MIT) — **mechanism (a), bundled**. Ships a pre-built Go binary per platform: `bin/harness-darwin-arm64`, `bin/harness-windows-amd64.exe`, etc., resolved through a `bin/harness` shim script. Hooks invoke it as `"command": "${CLAUDE_PLUGIN_ROOT}/bin/harness hook pre-compact"` (`go/DESIGN.md`, `docs/MIGRATION-v4.md`). Quote (`docs/MIGRATION-v4.md`): *"The Go binary (`bin/harness`) is pre-built and bundled with the plugin. No local Go installation is required for most users."* Windows note (`docs/CLAUDE_CODE_COMPATIBILITY.md`): *"Native Windows Git Bash/MSYS/Cygwin sessions resolve `bin/harness-windows-amd64.exe` through the `bin/harness` shim. WSL2 sessions use the Linux binary."* This is the closest direct precedent to selftracked's situation: a Go engine, invoked from Claude Code hooks, shipped inside the plugin tree.

- **xberg-io/xberg** — repo found via code search — **mechanism (b), bootstrap script**. `plugin/scripts/mcp-launch.sh` reads `PLUGIN_ROOT="${CLAUDE_PLUGIN_ROOT:-}"` and falls back to `cargo install xberg-cli` if the binary isn't present (Rust, not Go, but identical bootstrap-on-first-use pattern applicable to `go install`).

- **rohitg00/agentmemory** — https://github.com/rohitg00/agentmemory — **mechanism (b), curl+tar bootstrap, pinned version**. README: prebuilt-binary install for macOS arm64 is `mkdir -p ~/.local/bin && curl -fsSL https://github.com/iii-hq/iii/releases/download/iii/v0.11.2/iii-aarch64-apple-darwin.tar.gz | tar -xz -C ~/.local/bin && chmod +x ~/.local/bin/iii`, always pinned to an exact tag (v0.11.2), with an explicit CHANGELOG entry noting a past incident: *"[CRITICAL] `curl | sh` in CLI startup — the CLI auto-installed iii-engine via `execSync(\"curl -fsSL https://install.iii.dev/iii/main/install.sh | sh\")`. Removed entirely."* — i.e. they moved away from an unpinned interactive-style curl-pipe-sh precisely because it grabbed `latest` instead of a pinned release. Their Claude Code plugin manifest references bundled scripts via `${CLAUDE_PLUGIN_ROOT}`; a `.codex-plugin/plugin.json` variant explicitly documents that Codex injects `CLAUDE_PLUGIN_ROOT` into hook subprocesses too, for cross-host compatibility.

- **DataDog/datadog-agent** — `.claude-plugins/datadog-agent-gopls/` in https://github.com/DataDog/datadog-agent — **mechanism (c), declared prerequisite**. README: *"go install golang.org/x/tools/gopls@latest"* then *"Make sure `$GOPATH/bin` (or `$HOME/go/bin`) is in your `PATH`."* The plugin's LSP config calls `gopls` by bare name; the plugin itself ships no binary.

- **dshakes/compass** — `plugins/core-lsp/.claude-plugin/plugin.json` — **mechanism (c)**. Description field: *"Language-server intelligence (diagnostics, navigation) for Go, Rust, TypeScript, and Python. Opt-in companion to core — requires the language servers installed on PATH."*

- **Piebald-AI/claude-code-lsps** — https://github.com/Piebald-AI/claude-code-lsps — **mechanism (c)**, plus official docs mirror this: Claude Code's own `plugins-reference` docs state a `command` field for LSP servers *"must be in PATH"*, and the official `ericbuess/claude-code-docs` mirror confirms the failure mode: *"a language server that fails to start appears there, for example with `Executable not found in $PATH` when the binary isn't installed."*

**Locating the binary — PATH vs `${CLAUDE_PLUGIN_ROOT}`:** the two mechanisms are used for two different classes of binary. Anything the plugin **ships itself** is referenced by absolute path built from `${CLAUDE_PLUGIN_ROOT}` (exported as an env var to hook/MCP/LSP subprocesses per the official docs) — never PATH, because PATH isn't guaranteed. Anything the plugin **expects the user to have installed separately** (gopls, ast-grep, language servers generally) is called by bare name and relies on PATH, with the plugin's only obligation being to fail loudly (`Executable not found in $PATH` in the `/plugin` Errors tab) and document the install step in README.

**Platform handling** in the bundled case: `claude-code-harness` ships one binary per OS/arch under `bin/`, all reachable through a single dispatch script (`bin/harness`) that picks the right one — the shim resolves to `bin/harness-darwin-arm64`, `bin/harness-windows-amd64.exe`, etc. This mirrors goreleaser's standard per-platform archive naming.

## 2. Go MCP-server packages: npm wrapper with per-platform optionalDependencies

Confirmed real, Go-language example (verified `language: Go` via `gh api`):

- **googleapis/mcp-toolbox** — https://github.com/googleapis/mcp-toolbox — top-level wrapper package `@toolbox-sdk/server` (`npm/server/package.json`, fetched raw):
  ```json
  {
    "name": "@toolbox-sdk/server",
    "bin": { "toolbox": "./bin/run.js" },
    "optionalDependencies": {
      "@toolbox-sdk/server-darwin-arm64": "1.10.0",
      "@toolbox-sdk/server-darwin-x64": "1.10.0",
      "@toolbox-sdk/server-linux-x64": "1.10.0",
      "@toolbox-sdk/server-win32-arm64": "1.10.0",
      "@toolbox-sdk/server-win32-x64": "1.10.0"
    }
  }
  ```
  Each platform package (`npm/server-darwin-arm64/package.json` etc.) declares `"os"`/`"cpu"` fields so npm's installer only pulls the matching one; `bin/toolbox` inside each platform package is the actual Go binary. `bin/run.js` in the wrapper dispatches to whichever platform package landed in `node_modules`. This is the exact "esbuild/biome/turbo" `optionalDependencies`-per-platform-binary pattern, applied to a Go server, and it is what a Claude Code MCP-server config (`.mcp.json`) or a skill would `npx @toolbox-sdk/server` to get.

- **korotovsky/slack-mcp-server** and its fork **Klavis-AI/klavis** (`mcp_servers/slack_atlas/npm/`) — same pattern: `slack-mcp-server-linux-arm64`, `slack-mcp-server-windows-arm64` packages, each with an `"os": [...]` field, feeding a top-level dispatcher package. Confirms the pattern isn't unique to Google.

- General confirmation from search (Sentry engineering blog and others, not fetched verbatim but consistent with the above): *"the most reliable option is to ship the binaries inside `optionalDependencies` and download the binary via a `postinstall` script as a backup strategy"* — i.e. optionalDependencies is primary, postinstall-download is the fallback for platforms npm didn't anticipate.

- Azure's MCP server (`@azure/mcp-darwin-arm64` etc. on npm) follows the same per-platform-package naming, though the azure-mcp GitHub repo itself is C#/.NET-hosted (`language: C#` confirmed via API) — so it is evidence for the *npm naming convention*, not a Go example; do not cite it as Go.

## 3. Go-specific distribution channels and non-interactive fit

- **`go install module@vX.Y.Z`** — needs a Go toolchain on the machine running the hook; pinning requires a real tag (`@latest` is explicitly the anti-pattern the `agentmemory` CHANGELOG called out and removed). Not viable as a zero-dependency SessionStart bootstrap unless Go is already a hard prerequisite of the environment.

- **goreleaser + GitHub Releases** — the dominant convention for Go CLIs (confirmed via GoReleaser's own docs and multiple independent how-tos): builds per-platform archives, generates a `checksums.txt`, optionally publishes a Homebrew tap or Scoop manifest, and can push the same archives through GitHub Actions. `claude-code-harness`'s own `bin/harness-<os>-<arch>` layout matches this convention. Install command found in docs: `go install github.com/goreleaser/goreleaser@latest` (for the tool itself, not the distributed binary).
  - **Signing/verification**: GoReleaser's own docs describe signing checksum files with **cosign** (keyless signing via GitHub Actions OIDC is the modern default; cosign v3 bundles cert+signature into one `.sigstore.json`) and generating **SLSA provenance** via `slsa-github-generator` as an official integration (`goreleaser/example-slsa-provenance`). Neither is mandatory — plain `checksums.txt` with no signature is still the common case — but both are drop-in goreleaser config blocks, not custom engineering.

- **`gobinaries.com`** — https://gobinaries.com — on-demand compile-and-serve for Go module paths, install line `curl -sf https://gobinaries.com/<PKG>[@VERSION] | sh` (installs to `/usr/local/bin`). No project-side release pipeline needed, but it's a third-party build service in the trust chain (unclear current maintenance status — origin project `tj/gobinaries` — not independently verified as still operating reliably in 2026).

- **`eget`** — a single Go binary that downloads the right pre-built asset from a GitHub Releases page by pattern-matching asset names; requires the target project already publish goreleaser-style per-platform archives (i.e. it's a *client*, not a hosting service). Fits a hook that already has `eget` on PATH, or is itself installed first — adds a bootstrap layer rather than removing one.

- **`ubi` (universal binary installer, houseabsolute/ubi)** — same shape as `eget`: single static binary or `cargo install ubi` / prebuilt release, then `ubi --project owner/repo` fetches the matching GitHub Release asset. Used as the "ubi backend" in `mise-en-place` (`mise.jdx.dev/dev-tools/backends/ubi.html`), i.e. already integrated into at least one mainstream dev-tool version manager.
  - Search found no direct Go analogue of `cargo-binstall` (which is Rust/crates.io-specific); `ubi`/`eget` are the closest Go-ecosystem equivalents, both operating purely against GitHub Releases rather than a package registry.

**Fit for a non-interactive SessionStart hook, ranked by dependency weight**:
1. Bundle the compiled binary in the plugin tree (`${CLAUDE_PLUGIN_ROOT}/bin/...` or `scripts/...`, matching `claude-code-harness`) — zero network call, zero toolchain, at plugin-install/update time rather than every session.
2. goreleaser-published GitHub Release + a hook that does a plain `curl -fsSL .../download/vX.Y.Z/selftracked_<os>_<arch>.tar.gz | tar -xz` into a project-local `.selftracked/bin/`, pinned to an exact tag (the `agentmemory` pattern, and the pattern implicit in `eget`/`ubi` without adding either tool as a dependency) — no Go toolchain required, one `curl`+`tar` call.
3. `go install module@vX.Y.Z` — only if a Go toolchain is already assumed present in the target environment.
4. `gobinaries.com` — avoid: third-party build service, unclear operational status, adds an availability dependency outside the project's control.

## 4. Official Claude Code marketplace policy on binaries; relevant GitHub issues

**Policy — verbatim from official docs** (`https://code.claude.com/docs/en/plugin-marketplaces`, section "Keep executables out of the top-level bin directory", fetched via WebFetch):

> "Don't include a top-level `bin/` directory in any plugin you distribute through organization settings. claude.ai rejects a plugin that has one, whether the plugin arrives by marketplace sync or by direct upload... The error message starts with `Plugin contains a top-level bin/ directory`... Keep executables in another directory, such as `scripts/`, and reference them as `${CLAUDE_PLUGIN_ROOT}/scripts/<name>` from your skills, hooks, or MCP server configs."

And from `https://code.claude.com/docs/en/plugins-reference` (file-locations reference table):

> "**Executables** | `bin/` | Executables added to the Bash tool's `PATH` and invokable as bare commands while the plugin is enabled. You can't include this directory in a plugin you distribute through claude.ai organization settings."

So: a plugin *can* ship a `bin/` directory and have its contents auto-added to PATH for git/marketplace-installed plugins — that's exactly what `claude-code-harness` relies on — but that specific directory name is rejected by the **claude.ai organization-settings** distribution path (managed/enterprise plugin push), which is a separate distribution channel from `/plugin marketplace add`. The documented workaround is simply to name the directory something other than `bin/` (e.g. `scripts/`) and reference it via `${CLAUDE_PLUGIN_ROOT}`.

No explicit **package size limit**, checksum/signing requirement, or SLSA/provenance requirement was found in either doc page fetched. A search-summarized (not independently fetched/verified) claim of a "50 MB plugin file limit" and "100 plugins per marketplace" surfaced from a secondary source (`heyclau.de` blog); **not confirmed against a primary Anthropic doc** — treat as unverified.

**GitHub issues in anthropics/claude-code about plugins and binaries** (all found via `gh search issues`, titles/bodies fetched directly):

- **#39798**, closed but reproduced with evidence — *"Plugin deployment strips execute bit from hook shell scripts"*. Root cause per the filer: plugin deployment copies from cache to the marketplace directory as new inodes and does not preserve the git-tracked executable bit, so `.sh` hooks land as `644` and fail with `Permission denied`. Filer's suggested fixes: preserve mode on copy (`cp -p`), explicitly `chmod +x` post-deploy, or invoke hooks via `bash <script>` to sidestep the +x requirement entirely.
- **#38686**, closed — *"Ralph Loop plugin: stop-hook.sh missing execute permission on Linux"* — same defect, reported against Anthropic's **own official** `claude-plugins-official` marketplace (`ralph-wiggum` plugin), explicitly noted as *"the same root cause as #20432... That issue was closed as stale/inactive and is now locked — but the underlying bug was never fixed."* — i.e. a recurring, still-open-in-practice class of bug, not a one-off.
- **#39931**, **#40187**, **#39607**, **#39378**, **#39802** — five more closed/stale issues, same execute-bit-loss family, across macOS and Linux, across different plugins (`learning-output-style`, marketplace sync generally). Consistent pattern: any plugin that ships an executable **script** (and by extension a compiled binary invoked directly rather than through an interpreter) risks losing its executable bit on install/update; the most robust hook `command` field either re-`chmod`s defensively or shells out through an interpreter (`bash "$X"`) instead of relying on the file's own +x bit.
- **#43367**, **#43454**, **#46264** — a related but distinct family: the bundled `apply-seccomp` sandbox binary itself loses its executable bit or fails to write `/proc/self/setgroups` after auto-update, on Linux — evidence that this is a Claude Code deployment-pipeline defect affecting Anthropic's own bundled binaries too, not something unique to third-party plugins.
- **#40013** — closed/stale — *"Hooks from non-enabled marketplace plugins still fire during SessionStart"* — a correctness bug in hook scoping, relevant if selftracked's SessionStart hook must not fire when the plugin/marketplace isn't active.

No issue was found specifically about a **compiled Go binary** (as opposed to a `.sh` hook script) losing its executable bit inside a plugin cache — the reported cases are all shell scripts — but the deployment mechanism described (new inode on copy, mode reset to umask default) would affect any non-interpreted executable the same way, including a bundled `bin/harness`-style Go binary. This is inferred from the deployment mechanism as described in #39798, not separately confirmed by a binary-specific report.

## Summary of dominant patterns

1. **Bundle a pre-built per-platform binary inside the plugin, invoked via `${CLAUDE_PLUGIN_ROOT}`** — the strongest direct precedent (`claude-code-harness`), and matches official docs' `bin/`-on-PATH mechanism, with the caveat that a directory literally named `bin/` is rejected for claude.ai organization-settings distribution (use e.g. `scripts/` there) and that non-interpreted executables have a documented, recurring history of losing their executable bit through the plugin deployment pipeline (#39798 and five+ related issues) — mitigated by invoking via an interpreter shim or defensively `chmod +x`-ing in the hook itself.
2. **Declare the binary a PATH prerequisite and document install in README** — common for LSP-server-style plugins (`gopls`, language servers generally), lower plugin complexity but pushes the install burden onto the user and fails loud (`Executable not found in $PATH`) if skipped.
3. **npm wrapper with per-platform `optionalDependencies`** — the standard channel when the CLI is also meant to be `npx`-invokable or used as an MCP server dependency; `googleapis/mcp-toolbox` is a confirmed, verified Go example of this.

Best-fitting Go channel for selftracked: **goreleaser → GitHub Releases with per-platform archives + checksums**, consumed either by (a) bundling the resulting binaries directly into the plugin's `.claude-plugin` tree under a non-`bin/` directory (mirroring `claude-code-harness`) for the simplest, most reliable zero-network path, or (b) a pinned-tag `curl | tar` fetch in the SessionStart hook into a project-local path if in-plugin bundling proves too heavy — never an unpinned `curl | sh` (the exact anti-pattern `agentmemory`'s CHANGELOG documented fixing).
