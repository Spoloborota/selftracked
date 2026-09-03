<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# Findings: binary install channels for selftracked's Claude Code plugin

Research date (UTC): 2026-09-03. Method: WebSearch + WebFetch against official docs
(GitHub, Sigstore, SLSA, GoReleaser, mise, XDG, Anthropic Claude Code docs) and
install-script/README pages of comparable Go CLIs. Builds on
`docs/research/2026-09-01-plugin-distribution-feasibility.md` (goreleaser conventions,
the `claude-code-harness` bundling precedent, official plugin `bin/` policy) —
not repeated here.

Scope reminder: the owner does **not** want four platform binaries shipped
inside the plugin by default. This document surveys the channels an
*interactive install stage* could offer instead: `go install`, a verifiable
tagged-release download, or fully manual.

---

## 1. Release provenance for Go CLIs (2025-2026)

Layered options, from "already true of any tagged Go module" to "extra CI
machinery":

**a) `go install module@vX.Y.Z` itself is a provenance channel.** The module
proxy (`proxy.golang.org`) and checksum database (`sum.golang.org`) mean the
fetched source is checksummed against a public, append-only log the first
time anyone fetches that version — this is "free" and needs no release
pipeline. See §2.

**b) GoReleaser + GitHub Releases + `checksums.txt`.** Baseline: a single
`shaXXXsum`-style file listing every archive's hash; a user runs `sha256sum -c
checksums.txt` after download. No identity/signing, just tamper-evidence
*if* the user already trusts the checksums file's origin (which is the same
GitHub release, so this alone does not prove *who* built it).

**c) Cosign keyless signing (Sigstore).** GoReleaser has a `sign`
customization that keyless-signs `checksums.txt` (or each archive) using
Sigstore's Fulcio (short-lived cert issued via GitHub Actions OIDC) and Rekor
(public transparency log) — no long-lived private key to manage or leak.
Cosign v3 bundles cert+signature into one `.sigstore.json` file
(https://goreleaser.com/blog/cosign-v3/,
https://docs.sigstore.dev/cosign/verifying/verify/). User-side verify:

```
cosign verify-blob --bundle checksums.txt.sigstore.json \
  --certificate-identity 'https://github.com/OWNER/REPO/.github/workflows/release.yml@refs/tags/vX.Y.Z' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  checksums.txt
```

**d) GitHub native artifact attestations** (`actions/attest-build-provenance`,
GA since 2025) — a GitHub-hosted alternative to running cosign yourself; the
workflow step calls the action, GitHub stores the attestation, and the user
verifies with the `gh` CLI already on their machine, no cosign install
needed:

```
gh attestation verify PATH/TO/BINARY -R OWNER/REPO
```
(https://docs.github.com/en/actions/concepts/security/artifact-attestations,
https://github.com/actions/attest-build-provenance). Default predicate is
build provenance; the CLI as of the 2025 update prints every policy it
evaluated. This is the single command that answers "did this binary come
from this repo's Actions build" with least setup on the *consuming* side
(gh is far more likely to already be installed than cosign, and it's the
same tool the plugin/owner already uses for the tracker's git workflow).

**e) SLSA provenance.** `slsa-framework/slsa-github-generator`'s reusable
workflow produces SLSA Build Level 3 provenance (names source commit,
builder workflow, inputs) as a `.intoto.jsonl` attestation
(https://github.com/slsa-framework/slsa-github-generator). Verify with:

```
slsa-verifier verify-artifact PATH/TO/BINARY \
  --provenance-path multiple.intoto.jsonl \
  --source-uri github.com/OWNER/REPO --source-tag vX.Y.Z
```

Overlaps heavily with (d) — GitHub's own attestations *are* SLSA provenance
under the hood; `gh attestation verify` is generally the friendlier
end-user surface, `slsa-verifier` matters when the artifact leaves GitHub's
ecosystem or a consumer wants SLSA-framework-neutral tooling. NOT independently
verified here whether GitHub-native attestations claim SLSA level 3 by
default or require the separate slsa-github-generator workflow for that
specific level — treat "SLSA L3" as `slsa-github-generator`'s claim, and
GitHub attestations as "provenance, SLSA-shaped" without a stated level.

**f) Reproducible-build hygiene** (orthogonal to signing — makes the
*source→binary* link independently re-checkable): build with `-trimpath`
(strips local filesystem paths from the binary) and `-buildvcs=true` (embeds
the exact commit hash, dirty-state, and Go version into the binary's build
info — Go 1.18+ default when building from a VCS checkout). A recipient runs:

```
go version -m ./selftracked
```

and reads the embedded `vcs.revision`, `vcs.time`, `mod` lines back out —
this is a **local, zero-network way to confirm the binary's exact source
commit**, complementary to attestations (attestations prove *who built it and
how*; `go version -m` proves *what commit it says it's from*, self-reported
by the binary and not independently attestable on its own).

**One-command verification summary (best fit for selftracked, ranked by
setup cost to the *consumer*):**
1. `gh attestation verify ./selftracked -R Spoloborota/selftracked` — zero
   extra tooling if `gh` is already present (likely, given this project's own
   workflow), proves repo+workflow provenance.
2. `sha256sum -c checksums.txt` — zero tooling, proves tamper-evidence only
   (not who built it).
3. `cosign verify-blob --bundle ...` — needs cosign installed, same
   provenance guarantee as (1) via a different toolchain.
4. `go version -m ./selftracked` — zero tooling (ships with any Go install),
   proves embedded commit metadata, self-reported not attested.

Sources:
[Artifact attestations](https://docs.github.com/en/actions/concepts/security/artifact-attestations),
[attest-build-provenance action](https://github.com/actions/attest-build-provenance),
[GitHub Changelog: Artifact Attestations improvements](https://github.blog/changelog/2025-02-18-recent-improvements-to-artifact-attestations/),
[Sigstore verify docs](https://docs.sigstore.dev/cosign/verifying/verify/),
[GoReleaser cosign v3 blog](https://goreleaser.com/blog/cosign-v3/),
[GoReleaser sign customization](https://goreleaser.com/customization/sign/sign/),
[slsa-github-generator](https://github.com/slsa-framework/slsa-github-generator),
[slsa-verifier](https://github.com/slsa-framework/slsa-verifier).

---

## 2. `go install github.com/Spoloborota/selftracked/cmd/selftracked@vX.Y.Z`

- **Toolchain requirement**: the consumer's `go` binary must be ≥ the
  module's `go` directive in `go.mod` (project is Go 1.25 per this project's
  own go.mod — ✓ not re-verified in this research pass, use the repo's own
  go.mod as source of truth). Since Go 1.21 this is a **hard** requirement,
  not advisory: an older toolchain refuses to build a module whose `go` line
  names a newer version (https://go.dev/doc/toolchain). Go 1.21+ toolchains
  can also auto-download a newer toolchain on demand if `GOTOOLCHAIN=auto`
  (default) and the module's `go` line names something newer than what's
  installed — so a slightly-behind Go install often self-heals rather than
  hard-failing, *if* network access to the toolchain distribution point is
  available.
- **Where the binary lands**: `$GOBIN` if set, else `$GOPATH/bin`, else
  `$HOME/go/bin` (POSIX) / `%USERPROFILE%\go\bin` (Windows). NOT guaranteed on
  PATH — this is a well-known first-run gotcha; most Go install guides
  explicitly tell the user to add it
  (https://go.dev/wiki/GOPATH, https://www.jetbrains.com/help/go/configuring-goroot-and-gopath.html).
- **Verification "for free"**: `go install` with a pinned version goes
  through `GOPROXY` (default `https://proxy.golang.org,direct`) and
  `GOSUMDB` (default `sum.golang.org`) — the fetched module content is
  checked against the public checksum transparency log the first time
  *anyone* on the internet fetches that version/commit, and against the
  user's local `go.sum`-equivalent cache thereafter. This is real
  tamper-evidence with zero extra CI work, but it is **not** the same claim
  as "built by this repo's CI from this exact release tag" — it only proves
  the source tree at that commit hasn't been altered post-first-fetch; the
  *build* itself happens locally, non-reproducibly, on the user's own
  machine and toolchain version.
- **`@latest` vs pinned tag**: `@latest` resolves to whatever the highest
  semver tag is *at fetch time* — non-reproducible across machines/time,
  called out repeatedly as the anti-pattern in this project's own prior-art
  research (`agentmemory`'s CHANGELOG fix) and independently confirmed here:
  "Using @latest can cause issues in team environments or CI/CD pipelines, as
  different machines or time periods may resolve to different versions"
  (search synthesis, consistent with https://go.dev/doc/go-get-install-deprecation
  and general Go tooling guidance). selftracked has **zero git tags today**
  (per the task context) — `go install .../selftracked@latest` would
  currently resolve to nothing published, and `@vX.Y.Z` requires a tag to
  exist first. This means "offer `go install`" as an install-stage option is
  gated on cutting at least one tag.
- A version suffix (`@vX.Y.Z` or `@latest`) makes `go install` ignore the
  *current directory's* `go.mod`/`go.work` entirely — it always builds in
  module-aware "ignore local module" mode, so this is safe to run from any
  cwd, including inside a consuming repo that has its own unrelated Go
  module.

Sources: [Go Toolchains](https://go.dev/doc/toolchain),
[go.mod file reference](https://go.dev/doc/modules/gomod-ref),
[Go Wiki: GOPATH](https://go.dev/wiki/GOPATH),
[go get install deprecation](https://go.dev/doc/go-get-install-deprecation).

---

## 3. Download-and-place patterns in comparable Go CLIs

| Tool | Install options documented | Curl-script target dir | Checksum verify | os/arch detection |
|---|---|---|---|---|
| `gh` (GitHub CLI) | brew, MacPorts, conda (macOS); winget, scoop, choco, MSI (Windows); apt/dnf/pacman repos (Linux); raw release tarball; `webi.sh` curl script | webi installs to its own managed dir, adds to PATH itself | NOT independently verified in this pass for the official apt/dnf repo path (repo signing handles it); release tarball has no documented one-liner verify step found | package-manager-native; no single official curl+detect script found for the raw-tarball path |
| `lazygit` | brew, Linux package managers (apt/pacman/AUR), Windows (scoop/choco/winget), Go install, manual curl+tar | manual example installs to `/usr/local/bin` via `sudo install lazygit -D -t /usr/local/bin/` | not shown in the common community snippet (relies on GitHub HTTPS transport, no checksum step in the widely-copied one-liner) — nothing here to reuse | version detection via GitHub API (`api.github.com/.../releases/latest`), arch hardcoded per example (`Linux_x86_64`) rather than auto-detected in the common snippet |
| `task` (go-task) | release tarball, deb/rpm/apk packages, brew, scoop, go install, official `install-task.sh` | `install-task.sh` (following the `client9/misspell`-style installer convention) | ships `task_checksums.txt` (SHA-256 per asset) for manual `sha256sum -c`; the install script itself does verify (per repo, not independently fetched/quoted here — NOT VERIFIED verbatim) | `install-task.sh` has an explicit `uname_arch_check` function mapping `uname -m` output to Go's `GOARCH` names |
| `lefthook` | Ruby gem, npm, pip, Swift SPM, Go install, Homebrew, Scoop, Winget, Snap, distro-specific curl-to-repo scripts (e.g. Cloudsmith `setup.deb.sh`), manual binary download | manual: "download the executable for your OS and Arch, then put it under the $PATH" (no dir prescribed) | not documented for the manual path in the fetched summary | manual path leaves detection to the user |
| `golangci-lint` | `install.sh` (canonical URL **`https://golangci-lint.run/install.sh`**, not the raw GitHub master-branch script — a real, dated bug: the master-branch copy of `install.sh` had a broken `hash_sha256_verify` function post v2.12.1, fixed only on `main`), brew, go install, apt/deb, docker | script-configurable target dir via `-b` flag | ships `golangci-lint-{version}-checksums.txt`; script verifies against it (verify logic present but had a real regression, confirming checksum-verify scripts are not "install once, trust forever" — they need their own CI) | script does the OS/arch detection |
| `k9s` | Go install, Homebrew (macOS/Linux), Snap, Pacman, Scoop, Chocolatey, `webi.sh` curl script, raw release tarball | webi manages its own dir/PATH | not independently verified for the raw-tarball path in this pass | webi's script does detection; raw path is manual |
| `mise` (`jdx`) | see §5 — not itself the subject here, but relevant as a *consumer* of other tools' release assets via its `ubi`/`github` backends | n/a | `ubi`/`github` backends fetch straight from GitHub Releases and validate against the project's `checksums.txt` when present (per mise's own docs — not independently re-verified verbatim here) | mise's backend does OS/arch mapping generically |

**Consensus target dir for a per-user (no-sudo) install**: `~/.local/bin`,
per the XDG Base Directory spec — "`$HOME/.local/bin` ... Distributions
should ensure this directory shows up in the UNIX `$PATH`"
(https://wiki.archlinux.org/title/XDG_user_directories); Ubuntu, GNOME, KDE,
Xfce ship this in PATH by default for interactive shells. `/usr/local/bin`
remains the consensus for a system-wide, sudo-requiring install (what
`lazygit`'s common snippet and many curl-installers default to, trading
"no PATH edit needed on most default configs" for requiring `sudo`).
**No single universal default was found** — tools split roughly evenly
between "install system-wide with sudo to `/usr/local/bin`" (simpler for the
common case, since `/usr/local/bin` is on PATH by default on macOS and most
Linux distros without any user action) and "install to `~/.local/bin`, tell
the user to check their PATH" (no sudo, but requires the shell profile to
already export it — true on Ubuntu-family systems, NOT universally true
otherwise, e.g. NOT VERIFIED for macOS's default `PATH` in a fresh Terminal
today — macOS 15+ `/etc/paths` typically does *not* include `~/.local/bin`
out of the box).

**How curl-installers verify checksums (pattern, not universal)**: download
`checksums.txt` (or `*_checksums.txt`) alongside the archive from the same
release, then `grep` the target filename's line out of it and feed to
`sha256sum -c` / `shasum -a 256 -c` against the just-downloaded archive.
`golangci-lint`'s script implements exactly this (and had a real, shipped
bug in the hash-check function — evidence that a bespoke shell checksum
verifier is itself an attack-surface/reliability liability, an argument for
keeping the install-stage script as thin as possible and preferring `gh
attestation verify` / `sha256sum -c` composed from an already-trusted `gh`
or `shasum`, rather than a bespoke verify function).

**How curl-installers detect os/arch (pattern)**: `uname -s` (`Darwin`/
`Linux`) plus `uname -m` (`x86_64`/`arm64`/`aarch64`), then a shell
`case`/lookup table mapping `uname -m` output to Go's `GOARCH` naming
(`x86_64`→`amd64`, `arm64`/`aarch64`→`arm64`) — `go-task`'s
`uname_arch_check` function is the named example of this pattern found in
this pass (not independently fetched verbatim — NOT VERIFIED line-for-line).

Sources:
[gh cli install roundup](https://github.com/cli/cli),
[lazygit repo](https://github.com/jesseduffield/lazygit),
[ComputingForGeeks lazygit install](https://computingforgeeks.com/install-lazygit-linux/),
[Task installation docs](https://taskfile.dev/docs/installation),
[go-task install-task.sh](https://github.com/go-task/task/blob/main/install-task.sh),
[lefthook install docs](https://github.com/evilmartians/lefthook/blob/master/docs/install.md),
[golangci-lint install.sh](https://github.com/golangci/golangci-lint/blob/master/install.sh),
[golangci-lint devcontainers issue #1635](https://github.com/devcontainers/features/issues/1635),
[k9s install docs](https://k9scli.io/topics/install/),
[XDG user directories — ArchWiki](https://wiki.archlinux.org/title/XDG_user_directories).

---

## 4. Homebrew personal tap

- A tap is just a GitHub repo named `homebrew-<name>` (e.g.
  `Spoloborota/homebrew-selftracked`); `brew tap owner/repo` clones it, `brew
  install owner/repo/formula` (or after tapping, `brew install formula`)
  reads a Formula Ruby file from it. "When someone runs a brew command,
  Homebrew clones the homebrew-tap repo, looks for the formula file, and
  installs from there. That's the entire discovery mechanism — no registry,
  no approval process" (search synthesis of
  https://mcginniscommawill.com/posts/2026-03-17-personal-homebrew-tap/).
- **GoReleaser generates this automatically.** The `brews:` (current name;
  the standalone `Homebrew Formulas` customization page is now marked
  deprecated in favor of the newer `homebrew_casks`/`brews` config, per
  https://goreleaser.com/customization/publish/homebrew_formulas/) section
  of `.goreleaser.yml` takes repo owner/name, description, homepage,
  license, dependencies, and a token; on release GoReleaser writes/pushes the
  Formula file (with per-platform `url`+`sha256` blocks) straight into the
  tap repo — no manual Formula authoring needed once configured
  (https://appliedgo.net/release2/, https://bindplane.com/blog/creating-homebrew-formulas-with-goreleaser).
- Formula shape: either a **prebuilt-binary formula** (per-OS/arch `url` +
  `sha256` blocks, `bin.install "selftracked"`) or a **build-from-source
  formula** (`depends_on "go"`, then `system "go", "build", ...` in
  `install`). GoReleaser's generated formula is normally the prebuilt-binary
  form, i.e. it still depends on the same GitHub Release archives §1/§3
  discuss — a personal tap is a *distribution UX layer* on top of the release
  pipeline, not a separate provenance mechanism. `brew audit`/`brew install`
  itself does not perform attestation/signature verification beyond the
  `sha256` match baked into the formula (NOT VERIFIED further in this pass).

Sources:
[GoReleaser Homebrew Formulas docs](https://goreleaser.com/customization/publish/homebrew_formulas/),
[Setting Up a Personal Homebrew Tap with GoReleaser](https://mcginniscommawill.com/posts/2026-03-17-personal-homebrew-tap/),
[Applied Go — Packaging a project release](https://appliedgo.net/release2/).

---

## 5. Detecting the environment during an install stage

Concrete, composable shell checks a SessionStart hook / skill / install
script could run:

- **Go toolchain present + version**: `command -v go` (existence);
  `go version` → parse `go1.XX.Y`; compare numerically against the module's
  `go.mod` `go` line. (`GOTOOLCHAIN=auto`, Go's default since 1.21, means an
  *older* local Go can sometimes self-upgrade on demand — see §2 — so
  "too old" is a soft rather than hard blocker if network access exists.)
- **Homebrew present**: `command -v brew` (existence); `brew --prefix` for
  its install root.
- **Existing `selftracked`/`strk` on PATH**: `command -v selftracked`,
  `command -v strk`; if found, `selftracked --version` (or equivalent) to
  detect a stale/mismatched version before offering to install another copy.
- **mise/asdf shims**: `command -v mise`, `command -v asdf`; `mise ls` /
  `asdf list` NOT independently re-verified here for exact subcommand syntax
  in the currently-installed version — treat as a starting point, not a
  copy-paste-safe command.
- **Which PATH dirs are writable and already on PATH**: iterate
  `IFS=: read -ra dirs <<< "$PATH"` and test `[ -w "$d" ]` per entry;
  `~/.local/bin` and `/usr/local/bin` are the two dirs worth checking first
  given §3's consensus — `[ -d ~/.local/bin ] && [ -w ~/.local/bin ]` and
  same for `/usr/local/bin` (the latter is often root-owned on Linux, so the
  writability check matters more there than on a typical macOS Homebrew
  setup where `/usr/local` is user-owned).
- No single documented "environment probe" tool covering all of the above at
  once was found (i.e. no analogue of `npx envinfo` specifically scoped to
  "is this machine ready to install a Go CLI") — this would be
  selftracked's own script to write, composed from the primitives above.

Sources:
[Ubi Backend — mise-en-place](https://mise.jdx.dev/dev-tools/backends/ubi.html),
[Go Backend — mise-en-place](https://mise.jdx.dev/dev-tools/backends/go.html),
[Go Toolchains](https://go.dev/doc/toolchain).

---

## 6. Claude Code plugin angle

**`${CLAUDE_PLUGIN_DATA}`** (fetched verbatim from
https://code.claude.com/docs/en/plugins-reference):

- Resolves to `~/.claude/plugins/data/{id}/`, where `{id}` is the plugin
  identifier with non-`[a-zA-Z0-9_-]` characters replaced by `-` (e.g.
  `formatter@my-marketplace` → `~/.claude/plugins/data/formatter-my-marketplace/`).
- **Persistent and survives plugin updates** — created on first reference,
  "remains after the plugin is updated or reinstalled." This is exactly the
  right place for a downloaded `selftracked` binary: it would not need
  re-downloading on every plugin update the way something under
  `${CLAUDE_PLUGIN_ROOT}` would.
- **"`${CLAUDE_PLUGIN_DATA}` is not automatically added to the shell PATH"**
  (quoted verbatim from the fetch) — confirms the task's premise: a binary
  placed there is invokable only via its full path from a hook/skill/MCP
  config, never as a bare command from the Bash tool, unless the
  install stage separately symlinks/copies it into a PATH directory (§3/§5).
- Deleted automatically on uninstall from the last scope, unless
  `claude plugin uninstall <plugin> --keep-data` is used.
- **Documented officially-sanctioned pattern for a plugin fetching a runtime
  dependency via SessionStart hook** (quoted from the same page): a hook
  command that diffs a bundled manifest against a copy in
  `${CLAUDE_PLUGIN_DATA}`, and on mismatch `cd`s into the data dir and
  installs (`npm install` in the doc's own example) — i.e. Anthropic's docs
  themselves describe exactly this "hook-triggered dependency fetch into
  persistent plugin data" shape, just illustrated for npm packages rather
  than a Go binary download. The doc explicitly generalizes past npm:
  *"For dependencies the automatic install can't provide, such as packages
  that need their lifecycle scripts to build, Python dependencies, or a
  plugin locked with Yarn or pnpm, install them from a hook into the
  persistent data directory."* A `go install`/curl-download-into-
  `${CLAUDE_PLUGIN_DATA}` step is a direct extension of this documented
  pattern, not something off the beaten path.
- No explicit guidance was found for a plugin **prompting the user
  interactively** during install/first-run (the owner's desired "offer
  choices, record which was chosen" UX) — SessionStart hooks in the fetched
  doc are non-interactive shell commands; an interactive choice would more
  naturally live in a **skill** invoked explicitly (which can converse with
  the user) rather than a SessionStart hook (which cannot prompt). This is
  an inference from the hook/skill tool-model difference described in the
  doc, not a directly quoted statement — flagged as inferred, not verbatim.

**`claude-code-harness`'s `bin/harness` shim** (fetched from
`raw.githubusercontent.com/Chachamaru127/claude-code-harness/main/bin/harness`) —
what it does if the platform binary is missing, quoted:

> "On missing binary: emit diagnostic on stderr, exit 0 with EMPTY stdout so
> CC hooks treat it as 'no decision' (proceed normally)"

with the exact message template `claude-code-harness: no binary for %s-%s at
%s (command %s skipped).` — design rationale quoted: *"we don't know which
hook/command is being called and emitting the wrong schema breaks the hook
protocol."* This is a directly relevant precedent for selftracked's own
hooks: **a hook whose backing binary might not (yet) be installed must fail
open (exit 0, empty stdout) rather than fail the hook protocol**, regardless
of which install channel (§1-§5) ultimately supplied the binary.

Sources:
[Claude Code plugins-reference](https://code.claude.com/docs/en/plugins-reference)
(fetched in full for this section),
[claude-code-harness bin/harness](https://github.com/Chachamaru127/claude-code-harness/blob/main/bin/harness)
(fetched in full for this section).

---

## 7. Risk register

- **macOS Gatekeeper/quarantine**: any file macOS considers "downloaded"
  (curl, browser, `.tar.gz` extracted from a downloaded archive — the
  quarantine xattr propagates through `tar`/`unzip` in the normal case) gets
  `com.apple.quarantine` set; first execution triggers a Gatekeeper prompt
  or outright block if the binary is unsigned/unnotarized. Fix: `xattr -d
  com.apple.quarantine <path>` (single file) or `xattr -dr
  com.apple.quarantine <dir>` (recursive) — quoted pattern from
  https://vh.cmp.uea.ac.uk/index.php/MacOS_Quarantine. **Real gotcha found
  in research**: even a properly signed+notarized binary can still land
  quarantined again "when downloading onto another system" per a noted
  real-world report (unverified primary source, flagged as-is) — i.e.
  notarization reduces friction but does not eliminate the need for the
  install script to handle the xattr itself when distributing via plain
  `curl`+`tar` rather than a notarized `.pkg`/`.dmg`. selftracked's release
  pipeline does not currently notarize (NOT VERIFIED — no evidence either
  way found; treat as "no" until confirmed), so **an install-stage script
  downloading a raw tarball on macOS should proactively `xattr -d
  com.apple.quarantine` the extracted binary** rather than relying on the
  user to debug a silent Gatekeeper block.
- **Linux exec bit**: `tar` preserves the exec bit from the archive if the
  archive-creation step set it (goreleaser does, by default, for its
  archives); `curl`-downloaded loose binaries (not archives) do **not**
  arrive executable and need an explicit `chmod +x`. This project's own
  prior-art file separately documents a related but distinct class of bug —
  Claude Code's plugin *deployment* pipeline stripping the exec bit off
  bundled scripts (issues #39798 etc.) — that risk is about files shipped
  *inside* the plugin tree, not about a freshly-downloaded external binary,
  so it does not directly apply to a `${CLAUDE_PLUGIN_DATA}`-downloaded
  `selftracked` binary, but the same defensive habit (`chmod +x` after
  placing, don't trust the source's mode bit) is good practice for both.
- **Windows**: out of scope per the task, noting only that all of `go
  install`, curl-tar (needs a `.zip` + PowerShell equivalent instead), and
  PATH semantics differ materially — not researched further here.
- **Corporate proxies**: `go install` depends on reaching
  `proxy.golang.org` and `sum.golang.org` (module proxy + checksum DB) unless
  `GOPROXY`/`GONOSUMCHECK`/`GOPRIVATE`/`GOFLAGS` are pre-configured for an
  internal mirror — a firewalled `proxy.golang.org` produces a hard failure
  (`go: cannot find module for path x`), not a graceful fallback, unless the
  proxy list uses comma-chaining with `direct` as a fallback (only triggers
  on HTTP 404/410, not on timeouts/DNS failures) — so `go install` is
  **not** reliably firewall-safe out of the box, and a curl-to-GitHub
  download has the identical problem if `github.com`/`objects.githubusercontent.com`
  are themselves blocked. Neither channel is inherently more
  firewall-friendly than the other; both need the same escape hatch
  (documented manual-download fallback, §"Menu" below).
- **Offline machines**: both `go install` and any download-based channel
  fail outright with no network; the only channel that works offline is
  "the binary was already placed on this machine by some prior online step"
  — i.e. fully-manual / pre-staged install is the only offline-capable
  option, reinforcing the owner's instinct to always keep a manual path in
  the menu.

Sources:
[MacOS Quarantine — vh.cmp.uea.ac.uk](https://vh.cmp.uea.ac.uk/index.php/MacOS_Quarantine),
[pnpm quarantine xattr issue #11056](https://github.com/pnpm/pnpm/issues/11056),
[Go Modules Behind The Corporate Firewall](https://www.dudley.codes/posts/2020.04.02-golang-behind-corporate-firewall/),
[Go FAQ: How the Go Module Proxy Works](https://www.gofaq.org/en/how-the-go-module-proxy-works-goproxy/).

---

## Menu of install options

| Option | Prerequisites | What the user verifies | What selftracked's release pipeline must produce | Failure modes |
|---|---|---|---|---|
| **`go install .../selftracked@vX.Y.Z`** | Go toolchain ≥ go.mod's `go` line (or `GOTOOLCHAIN=auto` + network to fetch a newer one); network to `proxy.golang.org`/`sum.golang.org` (or a configured mirror) | Implicit: module proxy + sumdb checksum-log match on first global fetch. Explicit, post-install: `go version -m $(command -v selftracked)` to read back the embedded commit | **At least one git tag** (currently zero — blocking); nothing else — this channel works off the tagged source alone, no CI artifacts needed | No tags yet (today); toolchain too old with no network for auto-upgrade; corporate proxy blocks `proxy.golang.org` with no mirror configured; `$GOBIN`/`$GOPATH/bin` not on PATH after install (silent — `selftracked` "not found" despite success) |
| **Verified tagged-release download (curl + tar/zip)** | `curl`, `tar`/`unzip`, `gh` (for attestation verify) or `cosign`; a writable PATH dir (`~/.local/bin` or `/usr/local/bin`) | `gh attestation verify` (repo+workflow provenance) **and/or** `sha256sum -c checksums.txt` (tamper-evidence); optionally `cosign verify-blob` | goreleaser pipeline: per-OS/arch archives, `checksums.txt`, `gh attestation`/cosign signing step wired into the release workflow | macOS quarantine block post-extract (needs `xattr -d`); exec bit missing on a loose (non-archived) binary; `gh`/`cosign` absent on the user's machine (degrades to checksum-only, weaker guarantee); firewall blocks GitHub |
| **Homebrew personal tap** | Homebrew installed; tap added (`brew tap Spoloborota/selftracked`) | Formula's baked-in `sha256` (brew verifies on install); no attestation/signature check beyond that unless added manually to the formula | goreleaser `brews:` config pushing a Formula into a `homebrew-selftracked` repo, itself depending on the same archives+checksums as the download channel above | Homebrew absent (macOS-first tool, less common on Linux/CI); tap repo goes stale if release automation breaks; still ultimately trusts the same GitHub release artifacts, so shares that channel's supply-chain surface |
| **Fully manual** (owner builds locally, or downloads by hand, places on PATH) | Whatever the owner already has; no automation | Owner's own judgment / manual `sha256sum` if they bother | Nothing extra — works even with zero release pipeline, using `go build` straight from a checkout | None from selftracked's side; all risk is on the user correctly placing/trusting the binary themselves — the appropriate fallback for offline machines and the "I don't trust any of the above" case |

**Cross-cutting requirement for whichever channels ship**: install-stage
hooks/skills should record *which option the user chose* (per the task's
own framing) — the natural place per §6 is a small state file under
`${CLAUDE_PLUGIN_DATA}` (persistent, per-plugin, survives updates), e.g.
`${CLAUDE_PLUGIN_DATA}/install-choice.json` noting channel, version, and
timestamp; and any hook that depends on the resulting binary should fail
open on a missing binary (§6's `claude-code-harness` precedent), not break
the hook protocol.

**Not researched in this pass (explicitly out of scope or hit the kill
criterion first)**: Windows install specifics; whether GitHub-native
attestations formally claim a specific SLSA level; exact current-day default
`PATH` contents of a fresh macOS Terminal.app profile; whether
`golangci-lint`'s checksum-verify regression has since been fixed on the
canonical `install.sh` URL as of this date (only the *reported* v2.12.1 bug
was found, not a later fix confirmation).
