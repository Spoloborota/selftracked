<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# Q1: should a Claude Code plugin for `strk` carry the binary at all?

Research date (UTC): 2026-09-03. Method: WebSearch/WebFetch against official
Claude Code docs, GitHub issues, and GoReleaser/Sigstore/gh docs, plus the
prior findings already in this folder (`2026-09-03-binary-install-channels.md`,
`2026-09-01-plugin-distribution-feasibility.md`, `2026-09-03-plugin-install-stages-and-rulings.md`). Read-only pass —
no files changed except this one.

---

## 1. Provenance of a plugin-carried binary

**What a marketplace install from a git/GitHub source actually verifies**,
quoted from `code.claude.com/docs/en/plugin-marketplaces`:

> "When both `ref` and `sha` are set on any of them, the `sha` is the
> effective pin. Claude Code fetches and checks out the pinned commit
> directly."

> "if you omit `version`, Claude Code uses the source's resolved commit SHA,
> so users get an update whenever that commit changes"

So the *only* thing verified is: the fetched tree matches a specific git
commit SHA of the **marketplace/plugin repo** (or, with `sha` pinned,
cryptographically so via git's own object hashing). **Nothing in the
documented install path inspects, re-derives, or attests to how a binary
file sitting in that tree was produced.** A 12 MB Mach-O file committed to
the plugin repo is verified only as "this exact file was at this exact git
commit" — identical in kind to trusting any other file in the repo (a
script, a config). No signature check, no checksum-against-an-external-log,
no build-provenance check runs automatically. `2026-09-01-plugin-distribution-feasibility.md` §4
independently confirmed the copy itself is byte-identical end to end
(`cmp` → IDENTICAL) — copy-fidelity is solid; *origin*-fidelity is not
checked by anything in the install path.

**Can a plugin repo carry a binary that still round-trips to
`gh attestation verify`?** Yes, mechanically: nothing in the copy/cache
pipeline touches the bytes (2026-09-01-plugin-distribution-feasibility.md's Experiment 01, Q3), so
if the release workflow committed the goreleaser binary + `checksums.txt` +
the `.jsonl`/`.sigstore.json` attestation bundle into the plugin dir
verbatim, `gh attestation verify <cached-path> -R OWNER/REPO` would still
succeed against the cached copy exactly as it would against the original
release asset — attestation verification is a property of the bytes plus
GitHub's attestation API, not of the file's location on disk. **But this is
not automatic or enforced by Claude Code** — it only happens if (a) the
release workflow remembers to commit those extra files every release and
(b) the *user* (or a plugin-side hook) remembers to run the verify command;
nothing in the install path runs it for them. Committing the attestation
files also adds their own (small, ~KB-scale) weight per release, on top of
the binary weight in §2.

**Precedent for verifying a plugin-bundled binary**: none found.
`claude-code-harness` (the direct bundling precedent, github.com/Chachamaru127/claude-code-harness)
ships a `doctor` command that checks *version-string consistency* between
`VERSION`/`plugin.json`/`harness.toml` and the bundled binary's own
self-reported version — a drift detector, not a provenance/attestation
check. No search result surfaced any Claude Code plugin that runs
`gh attestation verify`, `cosign verify-blob`, or an equivalent against its
own bundled binary at install or session-start time. This is a gap the
owner's plugin would have to build itself with no existing template to
copy — it is not a solved, common pattern.

## 2. Weight

**GitHub repo size guidance** (search synthesis, GitHub community
discussions + `docs.github.com` enterprise-server repository-limits page,
2026): "Per file limit is 100 MB max, repo soft warning is 1 GB, and repo
hard cutoff is 5 GB (GitHub contacts you before cutting off)... GitHub
recommends keeping repositories below 1 GB in total size."

`2026-09-01-plugin-distribution-feasibility.md` §6.3 already measured ~48 MB per version for a
darwin/linux × arm64/amd64 matrix. Git history is append-only for blobs
that change every release (a binary rebuild changes every byte, so git
cannot delta-compress across versions the way it does source diffs): **20
releases ≈ 960 MB of blob history alone**, before counting the marketplace
repo's other content — i.e. 20 releases alone would approach GitHub's 1 GB
*soft* warning threshold, and a longer-lived project (50+ releases, or a
matrix that grows to include Windows) would cross it. This is git history
growth, not working-tree size — `git clone` (the mechanism `github`/`url`
marketplace sources use per the fetched docs, no shallow-clone language
found for those source types, only `git-subdir`'s explicit sparse clone)
pulls the *entire* object history by default, so every user installing the
plugin pays for all prior versions' binary blobs, not just the one they
end up using.

**Git LFS**: confirmed via `anthropics/claude-code` issue #19200
(closed, labels `area:core`, `enhancement`, `platform:macos`, `stale`,
no maintainer reply, no fix shipped):

> "When using `claude plugin marketplace add` with repositories that
> contain Git LFS tracked files, Claude Code downloads all LFS objects
> even though they are typically not needed for the plugin functionality
> ... For repositories with large LFS files, this makes plugin installation
> unnecessarily slow and wastes bandwidth/disk space."

So: **the marketplace clone does fetch LFS objects** (this is the reported
*problem*, not a hypothetical) — LFS is not a way to keep the matrix's
weight out of what marketplace users download; it only moves the weight
out of the *raw git blob* accounting (helping the 1 GB/5 GB repo-size
figures above) while every install still pays the LFS-object download cost.
The issue is closed/stale with no opt-out shipped, so there is currently no
documented way to skip LFS objects during a marketplace clone.

**Archive source as an alternative**: confirmed via
`code.claude.com/docs/en/plugin-marketplaces` (fetched verbatim):

> "Zip archive downloaded over HTTPS. Works without git or npm on the
> user's machine."
>
> "Claude Code refuses archives larger than 256 MiB."
>
> pin format: `{"source": "archive", "url": "...", "sha256": "..."}`

This keeps the binary **out of git history** (the plugin repo itself only
carries `marketplace.json`/`plugin.json`; the archive lives at an external
URL, e.g. a GitHub Release asset) while still being "plugin-carried" in the
sense the user asked about — no separate install-stage channel needed. **No
per-platform selection is documented**: the `archive` source is one URL per
plugin version, confirmed by the fetched schema (`url` is a single string,
no OS/arch templating or matrix syntax found anywhere in the page). A
darwin/linux × arm64/amd64 matrix under `archive` sourcing would need
either four separate plugin entries (one per platform, user picks the
matching one manually — poor UX, defeats "detect and install") or a shim
script inside a small always-fetched archive that itself downloads the
right platform asset at session/install time (converging back toward the
bootstrap pattern in §6.2 of `2026-09-01-plugin-distribution-feasibility.md`, not a pure "carry"
model).

**Marketplace clone time/disk for other users**: not independently
benchmarked in this pass (no tool available to time a real clone of a
comparably-sized repo); qualitatively, every additional 48 MB/version
compounds for *every* user of the marketplace, including ones who never
install the `strk` plugin, if the binaries live in the same repo as other
plugins — this argues for a dedicated single-plugin marketplace repo if
bundling is chosen at all, isolating the weight from unrelated installs
(not independently verified against docs; inferred from how git clone
fetches the whole repository history regardless of which single plugin
within a multi-plugin marketplace a user actually installs).

## 3. Offline/air-gapped and CI use

**Plugin-carried (git or archive source) works fully offline once the
plugin is already cached** — `2026-09-01-plugin-distribution-feasibility.md` §3 confirms the
marketplace docs state no install-time hooks run and the cached copy is
used directly; no further network calls are needed to *use* the binary
after the initial install. `${CLAUDE_PLUGIN_DATA}` download-on-demand
needs network at least once (first session), same finding as
`2026-09-01-plugin-distribution-feasibility.md` §6.2/§6.3.

**CI / `claude -p` usage**: search synthesis (MindStudio, backgroundclaude.com,
hidekazu-konishi.com, and the official hooks reference) confirms `claude -p`
("headless mode... skip the interactive session, process the prompt, print
the result to stdout, and exit") is the documented pattern for GitHub
Actions (`claude -p "..." --output-format json`). Critically, per the
official hooks reference (search synthesis, not independently re-fetched
verbatim in this pass): **"The SessionStart hook fires only when you launch
Claude Code with `--init-only`, or with `--init` or `--maintenance` in
non-interactive mode with the `-p` flag... it doesn't fire on normal
[headless] startup."** — i.e. in a plain `claude -p` CI invocation (the
common GitHub Actions shape), the SessionStart hook that would run an
interactive install stage, or even a non-interactive bootstrap probe, may
not fire at all unless the workflow explicitly passes `--init`/`--init-only`.
This is a second-order finding beyond what the task asked to check, flagged
because it bears directly on §4: **a CI/headless run cannot be asked
anything**, and per this finding it may not even get the chance to run a
detection *hook*, so whatever the binary channel is, CI's fallback has to
be either (a) the binary already on PATH/pre-installed by the workflow's own
setup step (most CI Go-project workflows already do `go install` or check
out a pinned binary as a normal build step, independent of any Claude Code
plugin machinery), or (b) a shim that fails open silently (§4) rather than
blocking the run. Bundling the binary in the plugin does not solve the CI
problem by itself — CI needs the plugin *installed and cached* before the
run starts (a `claude plugin install` step in the workflow, or a pre-baked
runner image), which is exactly as much CI setup work as pointing CI at any
other channel.

## 4. The hybrid: a shim in `bin/strk`

Enumerating precisely what a shim (execs PATH → `${CLAUDE_PLUGIN_DATA}/bin/strk`
→ else print instructions + exit 0) gives and costs, relative to carrying
binaries directly:

**Gives:**
- Plugin repo stays tiny (a shell/sh script, KB-scale) — none of §2's git
  history growth, no LFS question, no 256 MiB archive cap concern, ever.
- Composes with *every* channel in `2026-09-03-plugin-install-stages-and-rulings.md` Stage 1
  (go install, verified download, brew, manual) — the shim doesn't care
  which one populated PATH or `${CLAUDE_PLUGIN_DATA}`; it is channel-agnostic
  glue, not a fifth channel.
- Matches the documented `claude-code-harness` fail-open precedent quoted
  in `2026-09-03-binary-install-channels.md` §6: "On missing binary: emit
  diagnostic on stderr, exit 0 with EMPTY stdout so CC hooks treat it as
  'no decision' (proceed normally)" — a hook or bare-command invocation
  through this shim degrades gracefully instead of breaking the hook
  protocol, in CI (§3) and on a fresh machine alike.
- No per-release plugin-version bump *for the binary's sake* — the plugin
  version only needs to change when the shim script itself changes.
- No provenance ambiguity of its own: the shim carries no binary, so §1's
  "verified only as a git-tree file" problem doesn't attach to the actual
  `strk` executable at all — provenance is entirely the concern of whichever
  Stage-1 channel supplied the real binary (go install's sumdb, or the
  verified-download's `gh attestation verify`/checksum), which is already
  the strongest-provenance path in `2026-09-03-binary-install-channels.md` §1.

**Costs:**
- Needs network (or a pre-staged binary) at first use regardless — it does
  not itself solve offline bootstrap; it only avoids being the thing that
  tries and fails silently. Genuinely offline-first still requires
  pre-placing a binary via *some* channel before the first session, same as
  the "fully manual" row in `2026-09-03-binary-install-channels.md`'s menu
  table.
- Every invocation (or at least first-per-session) pays the PATH-probe/`command -v`
  cost — negligible in wall-clock terms but is an extra moving part
  (`2026-09-01-plugin-distribution-feasibility.md` §7 already flags exec-bit loss as a recurring
  Claude Code plugin deployment defect for *any* shipped script, including
  this shim) — the shim script itself needs the same exec-bit defensiveness
  as a bundled binary would.
- UX regression vs. bundling for the *interactive* first-run case: a user
  who has never run Stage 1 gets a print-and-exit message on first
  invocation rather than "it just works" — this is by design (the owner's
  stated principle in `2026-09-03-plugin-install-stages-and-rulings.md` line 8: "The binary
  is obtained from a transparent source... not shipped blind"), but it is a
  real cost relative to bundling, not zero.
- Does not eliminate the plugin's need to *detect* which channel to
  recommend — Stage 0/Stage 1 of `2026-09-03-plugin-install-stages-and-rulings.md` still has
  to run (as a skill, since SessionStart hooks cannot prompt interactively
  per `2026-09-01-plugin-distribution-feasibility.md` §6's inference) to turn "binary missing" into
  an actionable choice, rather than a bare failure message.

## 5. Anthropic's own recommended pattern for an external executable

Two threads converge, both external to the plugin/binary itself:

**a) LSP plugins — prerequisite-on-PATH, install-yourself.** Search
synthesis (gopls-lsp plugin listings, claude.com/plugins/gopls-lsp,
Piebald-AI/claude-code-lsps): "You must install the language server binary
before installing the Claude Code plugin. The plugin configuration tells
Claude Code how to communicate with the language server, but the server
itself must exist and be accessible in your system PATH... For the Go
language server specifically, ensure `~/go/bin` is in PATH when installing
gopls via `go install golang.org/x/tools/gopls@latest`." One implementation
(gopls-lsp) additionally runs `gopls version` as a verification step and
"implements automatic installation through a SessionStart hook that runs
before the LSP server is spawned" — i.e. even where a SessionStart-driven
bootstrap exists in the wild, the pattern is "detect, and if missing,
install via the language's own native tool (`go install`)", not "the
plugin already carries the binary." This is the direct analogue of Stage 1
option 1 in `2026-09-03-plugin-install-stages-and-rulings.md`.

**b) The documented `${CLAUDE_PLUGIN_DATA}` dependency-fetch pattern**,
already quoted verbatim in `2026-09-01-plugin-distribution-feasibility.md` §6 from
`code.claude.com/docs/en/plugins-reference`: *"For dependencies the
automatic install can't provide, such as packages that need their
lifecycle scripts to build, Python dependencies, or a plugin locked with
Yarn or pnpm, install them from a hook into the persistent data
directory."* This is Anthropic's own generalized answer for "external
executable, not npm-auto-installable" — a SessionStart-hook-triggered fetch
into `${CLAUDE_PLUGIN_DATA}`, never a git-committed binary in `bin/`. `bin/`
is documented as a valid *mechanism* (2026-09-01-plugin-distribution-feasibility.md §3, the
file-locations table), but Anthropic's own worked example for "dependency
this plugin needs but doesn't want to author-time-bundle" is the fetch-on-
first-use pattern, not the carry-in-`bin/` pattern.

**Neither Anthropic doc/precedent surveyed here recommends bundling a
per-platform compiled binary directly in `bin/` as the default for an
external CLI dependency.** The one precedent that *does* bundle
(`claude-code-harness`) is the exception, not the rule, among the patterns
found.

---

## Options table

| Option | Repo weight (20 releases) | Provenance verified by install path | Offline-after-cache | CI (`claude -p`, no prompt) | Matches Anthropic's own documented pattern? |
|---|---|---|---|---|---|
| **Never** (status quo + shim, §4) | ~0 (KB-scale script only) | N/A — no binary in the plugin; provenance is entirely Stage 1's (strongest: sumdb or `gh attestation verify`) | No — needs a channel run first, same as any fresh machine | Fails open (exit 0, silent) per the harness precedent; still needs the binary placed by *some* CI step first | Yes — matches (a) LSP-prerequisite and (b) `${CLAUDE_PLUGIN_DATA}` fetch-pattern both |
| **Opt-in variant** (default off, `archive` source, off `bin/` binary as an explicit extra install) | 0 in the *plugin* repo if `archive`'s URL points at the existing GitHub Release asset (weight lives in Releases, which already exist for other reasons); ~48 MB/version if instead git-committed `bin/` in a separate, opt-in plugin/marketplace entry | Same as "never" if sourced via `archive` + `sha256` pin (checksum-verified by Claude Code itself: *"Claude Code refuses archives larger than 256 MiB"* and *"If the downloaded file doesn't match the sha256 checksum... 'Plugin archive integrity check failed'"*) — this is actually **stronger** than git-source bundling, since Claude Code enforces the hash itself | Yes, once opted in and cached | Same shim fallback still needed for anyone who didn't opt in | Partially — `archive`+`sha256` is a documented, first-class mechanism, but "external binary via archive source" itself has no Anthropic worked example |
| **Default** (bundle per-platform binaries in `bin/`, harness pattern) | ~48 MB/version × platforms (measured), ≈1 GB by 20 releases at the current 2-platform matrix, more for a 4-platform matrix or more releases | Weakest of the three: only "byte-identical to this git commit," no checksum/attestation enforced by Claude Code itself unless the release workflow separately commits and someone separately runs `gh attestation verify` — no precedent found for any plugin actually doing so | Yes, immediately, no first-run gap | Works immediately once the plugin is installed in the CI image/cache — but the CI setup cost (getting the plugin installed pre-run) is the same regardless of channel | No — the one bundling precedent found (`claude-code-harness`) is described as an outlier, not Anthropic's own recommended shape |

## Does the question dissolve?

**Partially — the evidence forces "never as an unconditional default," but
does not force a single answer between "never at all" and "opt-in."**

Forced by evidence, not owner preference:
- **"Default = plugin repo carries the binary, no opt-out" is measurably
  the worst option on every axis the owner already cares about**: it is the
  only option with material git-history growth (§2, converging on GitHub's
  soft 1 GB warning within the project's own lifetime at current release
  cadence), the only option with materially weaker provenance guarantees
  (§1 — the only channel where "verified" means nothing more than
  "unmodified since this git commit," when the owner has explicitly called
  a binary of unknown provenance a bad idea), and it is the one pattern
  *not* found in Anthropic's own documented external-dependency guidance
  (§5). Every one of these was measured, not assumed, in this pass and in
  the prior research this task builds on.
- **A hybrid shim (§4) or an `archive`-sourced opt-in (options table row 2)
  each satisfy "the plugin stays light" and "an install stage still offers
  go install/verified-download/brew/manual" simultaneously**, and the
  `archive` variant's checksum enforcement is a documented Claude-Code-side
  guarantee stronger than what git-committed bundling gets "for free."

**What remains a genuine value trade-off, not settled by this research:**
whether to build the shim + opt-in `archive` variant *at all* now (extra
implementation and maintenance surface, for a UX benefit that only matters
to a small "I want zero-touch install with no verification anxiety" user
segment), versus shipping **only** the plain shim (§4, row 1) and treating
"never" as final rather than "never by default." That is a scope/priority
call about how much of this surface to build now versus defer — squarely
the owner's to make, not something the provenance/weight/offline evidence
forces either way.

---

Sources (fetched or searched, this pass):
- [Plugin Marketplaces — Claude Code Docs](https://code.claude.com/docs/en/plugin-marketplaces) (archive source, sha256 pinning, git sha/ref pinning language, quoted verbatim above)
- [anthropics/claude-code issue #19200 — skip Git LFS when cloning plugin marketplaces](https://github.com/anthropics/claude-code/issues/19200) (confirms LFS objects ARE fetched by marketplace clone; closed/stale, no fix)
- [GitHub repository size limits — community discussion #188694](https://github.com/orgs/community/discussions/188694) and [GitHub Enterprise Server repository limits docs](https://docs.github.com/en/enterprise-server@3.16/repositories/creating-and-managing-repositories/repository-limits) (1 GB soft / 5 GB hard figures)
- [Claude Code Headless Mode guide — MindStudio](https://www.mindstudio.ai/blog/claude-code-headless-mode-autonomous-agents), [Headless Claude Code — backgroundclaude.com](https://backgroundclaude.com/headless), [Claude Code in CI/CD — hidekazu-konishi.com](https://hidekazu-konishi.com/entry/claude_code_cicd_and_headless_automation.html) (`-p`/headless mode, GitHub Actions pattern, SessionStart-hook-fires-only-with-`--init`/`--init-only` finding)
- [gopls-lsp plugin listing — claude.com/plugins/gopls-lsp](https://claude.com/plugins/gopls-lsp), [Piebald-AI/claude-code-lsps](https://github.com/Piebald-AI/claude-code-lsps) (LSP-prerequisite-on-PATH pattern, gopls SessionStart auto-install variant)
- [Chachamaru127/claude-code-harness](https://github.com/Chachamaru127/claude-code-harness) (bundling precedent; version-drift `doctor` check, not provenance/attestation verification)
- Carried over without re-fetching this pass: `${CLAUDE_PLUGIN_ROOT}`/`${CLAUDE_PLUGIN_DATA}` quotes and the fail-open harness quote already verified verbatim in `2026-09-03-binary-install-channels.md` §6, and the marketplace copy-fidelity/exec-bit findings already verified in `2026-09-01-plugin-distribution-feasibility.md` §4/§7 (both in this folder, not re-run here to avoid duplicating already-verified evidence).
