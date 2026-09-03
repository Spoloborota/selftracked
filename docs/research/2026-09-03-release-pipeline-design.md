<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# Design draft 3: the release pipeline for the first tagged release (v0.1.0)

Date (UTC): 2026-09-03 10:33 UTC. Status: DRAFT for owner discussion, written in
READ-ONLY mode (no repository file outside this one was written, no git
mutation, no `selftracked` write verb, no build). Scope: everything that must
exist before `#226 First tagged release (v0.1.0)` can be closed, so that an
adopter can answer **"was this binary built by this repository's workflow from
this tag?"** with one command, and every install channel of
`2026-09-03-plugin-install-stages-and-rulings.md` §Stage 1 works.

Inputs: `docs/research/2026-09-03-binary-install-channels.md`
(§1 provenance, §2 `go install`, §4 brew, menu table),
`docs/research/2026-09-03-plugin-install-stages-and-rulings.md` (owner rulings
2026-09-03: binary named `strk`, `cmd/selftracked` → `cmd/strk`, the plugin
does not bundle the binary), `.github/workflows/ci.yml`, `Makefile`, `go.mod`,
`internal/version/version.go`, `bin/selftracked show 226`.

Facts established by reading the repository in the same pass that wrote this
document (✓ = command run / file opened here):

- ✓ `go.mod` line 3: `go 1.25.0`; line 5: `toolchain go1.26.6`; module path
  `github.com/Spoloborota/selftracked`; `modernc.org/sqlite v1.54.0` is the
  only database dependency.
- ✓ `Makefile`: `export GOTOOLCHAIN := go1.26.6`, `export CGO_ENABLED := 0`;
  the `binaries` target builds `bin/selftracked` **and** `bin/strk` from the
  one main `./cmd/selftracked`, both with `-trimpath`; `gates` = `build vet
  test lint fix-check vuln check-pins check-copies check-hook-fence
  check-doc-links check-test-design test-e2e binaries`.
- ✓ `.github/workflows/ci.yml`: one workflow named `gates`, triggered on
  `push: branches: [main]`, `pull_request`, `workflow_dispatch`;
  `permissions: contents: read`; env `GOTOOLCHAIN: go1.26.6`, `CGO_ENABLED:
  "0"`; jobs `gates` (ubuntu+macos, runs `make gates`), `dump-determinism`
  (+windows), `dump-determinism-agree`, `policy`, `tracker`. It has **no**
  `workflow_call` trigger today.
- ✓ `git tag | wc -l` = 0 — the repository has no tags at all, so no
  `go install …@vX.Y.Z` channel exists yet.
- ✓ `internal/version/version.go` hardcodes `var Version = "0.0.0-dev"` and
  `String()` returns `"selftracked " + Version`; `grep -rn "internal/version"
  --include="*.go" . | grep -v _test.go` returns **nothing** — the package is
  dead code, imported only by its own test. There is no `--version` flag.
- ✓ `LICENSE` and `README.md` exist at the repo root; `README.md:69` still
  prints `go install github.com/Spoloborota/selftracked/cmd/selftracked@latest`
  — the wrong path (after the `cmd/strk` rename) and the `@latest`
  anti-pattern.
- ✓ `.gitignore` ignores `the local (untracked) work folder `, `/bin/`, `/dist/`.
- ✓ `plugin/.claude-plugin/plugin.json` does **not** exist in the tracked
  tree; `find . -name plugin.json -not -path './.git/*'` finds it only under
  `the local (untracked) work folder/…` (gitignored working copies). Every statement below about
  bumping the plugin version is therefore conditional on the plugin landing
  in the tracked tree first.

---

## 1. Tag and versioning

### 1.1 Tag scheme

Semantic versioning, `v`-prefixed, as Go modules require: **`v0.1.0`** is the
first tag. Under semver's own rules a `0.y.z` major-zero series carries no
compatibility promise, which matches the owner's ruling "no backward
compatibility at this stage" and keeps the `cmd/strk` rename inside the
allowed churn. Tags are annotated (`git tag -a`, not lightweight) so the tag
object carries an author, a date and — if the owner keeps the repository's SSH
signing habit — a signature; `gh attestation verify` does not read the tag, but
a signed tag is what makes the *source* side of the claim checkable
independently of GitHub.

Only the owner creates and pushes the tag (see §6). A tag push is what starts
the release workflow; nothing in this design lets CI create a tag.

### 1.2 How the binary learns its version

Today it does not: `internal/version.Version` is a hardcoded constant that no
command reads (✓ verified above). Two mechanisms are on the table, and the
important point is that **they cover disjoint channels**:

- **`-ldflags -X`** (what GoReleaser injects). Works for archives built by the
  release workflow; does nothing for `go install …@v0.1.0`, which the user's
  own toolchain compiles with no flags of ours.
- **`runtime/debug.ReadBuildInfo()`**. `info.Main.Version` is the module
  version the toolchain resolved. For `go install github.com/…/cmd/strk@v0.1.0`
  it is exactly `v0.1.0`. And since Go 1.24 it is also populated for plain
  local builds from a VCS checkout:

  > "The `go build` command now sets the main module's version in the compiled
  > binary based on the version control system tag and/or commit. A `+dirty`
  > suffix will be appended if there are uncommitted changes. Use the
  > `-buildvcs=false` flag to omit version control information from the
  > binary."
  > — https://go.dev/doc/go1.24

  The project's floor is Go 1.25 (✓ `go.mod`), so this behaviour is always
  available.

**Recommendation: `ReadBuildInfo` is the primary source, the `-X` variable is
an override.** `ReadBuildInfo` alone covers all four install channels (`go
install`, release archive built by GoReleaser from a tagged checkout, `brew`
(the same archive), and manual `go build` from a checkout); the `-X` override
costs one ldflag and guarantees the archive says the release version even if a
future build ever runs with `-buildvcs=false` or from a detached export where
no VCS is present. Order: `-X` value → `Main.Version` (when not empty and not
`(devel)`) → `vcs.revision`(+`vcs.modified`) → `0.0.0-dev`.

Draft (`internal/version/version.go`; the current file's `String()` prefix
`"selftracked "` and its test become `"strk "` as a rider of the `cmd/strk`
rename — see §7; the final form must still pass this repository's `make lint`,
which runs `gochecknoglobals` among others, so the mutable `Version` var keeps
its release-injection comment as justification):

```go
// Package version carries the build identity of the strk binary.
package version

import (
	"runtime/debug"
	"sync"
)

// Version is injected at release time with -ldflags -X. It is deliberately
// empty by default: an empty value means "ask the toolchain", which is what
// makes `go install <module>/cmd/strk@vX.Y.Z` report vX.Y.Z without any
// build flags of ours (Go 1.24+ also stamps it for local builds from a
// checkout).
var Version = ""

// Resolved returns the build version, preferring the injected value.
var Resolved = sync.OnceValue(func() string {
	if Version != "" {
		return Version
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "0.0.0-dev"
	}
	if v := info.Main.Version; v != "" && v != "(devel)" {
		return v
	}
	rev, dirty := "", ""
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			if len(s.Value) >= 12 {
				rev = s.Value[:12]
			}
		case "vcs.modified":
			if s.Value == "true" {
				dirty = "+dirty"
			}
		}
	}
	if rev != "" {
		return "0.0.0-dev+" + rev + dirty
	}
	return "0.0.0-dev"
})

// String returns the version as it should appear in output.
func String() string { return "strk " + Resolved() }
```

Wiring it to a `--version`/`version` surface is a separate, already-recorded
gap (`2026-09-03-cli-conventions-audit.md` F3, quoted in
`2026-09-03-plugin-install-stages-and-rulings.md`) and is a rider of this task, not of the
pipeline itself. Until something calls it, the release pipeline can still be
built and tested — but the adopter has no way to read the version back, which
makes the install stage's "detect an existing compatible `strk`" probe
(Stage 0/1) impossible. **Treat `--version` as a blocking rider.**

### 1.3 Module path and main package

The module path stays `github.com/Spoloborota/selftracked` (renaming it would
invalidate every import and the sumdb history of any future tag). Per the
owner's Q2 ruling (option A), the main package moves to `cmd/strk`, so the
install path is `github.com/Spoloborota/selftracked/cmd/strk@v0.1.0` and
`go install` names the produced binary `strk` after its directory. **The
rename must be in the tree at the tagged commit** — `go install
…/cmd/strk@v0.1.0` resolves the path *inside the tagged tree*, so tagging
before the rename produces a tag on which the documented command fails.

---

## 2. GoReleaser configuration

### 2.1 cgo

`CGO_ENABLED=0` is safe and is already the project's posture: ✓ the `Makefile`
exports `CGO_ENABLED := 0` and ✓ `ci.yml` sets `CGO_ENABLED: "0"` for every
job (the `test` recipe flips it to 1 only for the race detector). The only
C-shaped dependency is SQLite, and it is a transpiled pure-Go port:

> "Package sqlite is a sql/database driver using a CGo-free port of the C
> SQLite3 library."
> — https://pkg.go.dev/modernc.org/sqlite

So cross-compiling linux/darwin × amd64/arm64 from one ubuntu runner needs no
C toolchain and no `zig cc`/`CC` juggling.

### 2.2 Draft `.goreleaser.yaml`

```yaml
# GoReleaser configuration for the strk binary. Everything used here is
# GoReleaser OSS (v2); no Pro feature is required — see the note below.
#
# Validate without releasing:  goreleaser check
# Full local dry run:          goreleaser release --snapshot --clean
version: 2

project_name: strk

# No `go mod tidy` hook: tidy MUTATES go.mod/go.sum, and this repository gates
# its pins with `make check-pins`. The release builds the tree as tagged.
before:
  hooks:
    - go mod download

builds:
  - id: strk
    main: ./cmd/strk
    binary: strk
    env:
      - CGO_ENABLED=0
      # Pinned to the same toolchain the Makefile and ci.yml pin, so an
      # independent rebuild has one fewer variable (see §3.4).
      - GOTOOLCHAIN=go1.26.6
    goos: [linux, darwin]
    goarch: [amd64, arm64]
    flags:
      - -trimpath
    ldflags:
      - -s -w
      - -X github.com/Spoloborota/selftracked/internal/version.Version={{ .Version }}
    # Reproducibility: without this the binary carries the wall-clock time of
    # the build, so two builds of the same tag differ.
    mod_timestamp: "{{ .CommitTimestamp }}"

archives:
  - id: strk
    ids: [strk]
    formats: ["tar.gz"]
    # Yields strk_0.1.0_darwin_arm64.tar.gz — .Version is the tag WITHOUT the
    # leading v, while the download URL path keeps the v (see §5).
    name_template: "{{ .ProjectName }}_{{ .Version }}_{{ .Os }}_{{ .Arch }}"
    wrap_in_directory: false
    # Explicit, not the default glob list: an unpinned glob is how an
    # unintended file reaches a published archive (§6).
    files:
      - LICENSE
      - README.md

checksum:
  name_template: "checksums.txt"
  algorithm: sha256

changelog:
  use: git
  sort: asc
  filters:
    exclude:
      - "^docs:"
      - "^test:"
      - "^chore:"
      - "Bookkeeping:"

release:
  github:
    owner: Spoloborota
    name: selftracked
  draft: false
  # A tag like v0.1.0-rc.1 is published as a prerelease automatically.
  prerelease: auto
  header: |
    Install: see the README. Verify provenance:

        gh attestation verify strk_{{ .Version }}_<os>_<arch>.tar.gz --repo Spoloborota/selftracked

brews:
  - name: strk
    repository:
      owner: Spoloborota
      name: homebrew-tap
      # NOT secrets.GITHUB_TOKEN: that token is scoped to this repository and
      # cannot push to the tap repo.
      token: "{{ .Env.HOMEBREW_TAP_TOKEN }}"
    directory: Formula
    homepage: "https://github.com/Spoloborota/selftracked"
    description: "Local-first self-tracking for small AI-agent crews"
    license: "<the repo's LICENSE identifier>"
    install: |
      bin.install "strk"
    test: |
      system "#{bin}/strk", "--version"

snapshot:
  version_template: "{{ incpatch .Version }}-snapshot"
```

Field-shape citations: `builds` (`env`, `goos`, `goarch`, `ldflags`, `flags`,
`mod_timestamp`, `binary`, `main`) —
https://goreleaser.com/customization/builds/go/ ; `archives` `formats` is the
v2 spelling and the singular `format` is deprecated, default `files` is
`[ 'license*', 'LICENSE*', 'readme*', 'README*', 'changelog*', 'CHANGELOG*' ]`
— https://goreleaser.com/customization/archive/ ; `checksum` defaults
(`name_template: '{{ .ProjectName }}_{{ .Version }}_checksums.txt'`,
`algorithm: 'sha256'`) — https://goreleaser.com/customization/checksum/ .

### 2.3 The Homebrew tap, and its token

A tap is an ordinary GitHub repository named `homebrew-<something>`;
`Spoloborota/homebrew-tap` gives the command the task asks for,
`brew install Spoloborota/tap/strk` (Homebrew expands `owner/tap` to
`owner/homebrew-tap`). **The tap repository must be created by hand before the
first release** — GoReleaser pushes a formula into it, it does not create it.

Token: the GoReleaser docs are explicit that the workflow's own token will not
do:

> "You cannot use the default action token. You must use a separate token with
> content write privileges for the tap repository."
> — https://goreleaser.com/customization/publish/homebrew_formulas/

Concretely: a fine-grained personal access token scoped to
`Spoloborota/homebrew-tap` only, permission *Contents: Read and write*, stored
as the repository secret `HOMEBREW_TAP_TOKEN` and passed to the GoReleaser step
as an env var. That is a long-lived credential in the release repository — the
one piece of this design that adds standing secret material, which is why §D2
below offers deferring brew entirely.

### 2.4 OSS vs Pro

Everything above is OSS. The Pro-only features deliberately *not* used:
`nightly` builds, `partial`/split builds, `templated_files`, and — relevant
here — versioned formula names:

> "This feature is exclusively available with GoReleaser Pro"
> — https://goreleaser.com/customization/publish/homebrew_formulas/ (on
> `alternative_names`)

One caveat on that same page: the `brews` (formula) section is documented as
**deprecated since v2.10** in favour of `homebrew_casks`. Casks, however, are
macOS-only ("Not supported" for Linux — cask packaging is DMG/app-bundle/
notarization territory,
https://goreleaser.com/customization/publish/homebrew_casks/), and `strk`
targets linux and darwin equally. Deprecated-but-present formulas are the only
option that serves both. This is a genuine fork — see §D1.

---

## 3. Provenance

### 3.1 What the adopter runs

```
gh attestation verify strk_0.1.0_darwin_arm64.tar.gz --repo Spoloborota/selftracked
```

Synopsis and flag, verbatim:

> `gh attestation verify [<file-path> | oci://<image-uri>] [--owner | --repo] [flags]`
> `--repo`: "Repository name in the format <owner>/<repo>"
> `$ gh attestation verify example.bin --repo github/example`
> — https://cli.github.com/manual/gh_attestation_verify

`gh` is the only tool the adopter needs, and it is already the tool this
project's own workflow assumes for GitHub operations.

### 3.2 The workflow side

`actions/attest-build-provenance` (as of v4 a thin wrapper over
`actions/attest`) with the checksums file as the subject list:

> ```yaml
> permissions:
>   id-token: write
>   attestations: write
>   artifact-metadata: write
> ```
> `subject-checksums`: "Path to checksums file containing digest and subject names"
> `subject-path`: "File path to the attestation subject (supports globs and lists; max 1024 subjects)"
> — https://github.com/actions/attest (README)

`subject-checksums: dist/checksums.txt` registers **one attestation subject per
line of that file**, i.e. every archive, addressed by name and sha256. That is
the right granularity: the adopter downloads an archive, not the checksums
file, and `gh attestation verify <archive>` then matches by digest.

**Does it cover `checksums.txt` itself?** No — with `subject-checksums` the
checksums file is the *manifest*, not a subject, so `gh attestation verify
checksums.txt` would fail. Two positions: (a) leave it, because once each
archive is individually attested the checksums file is redundant belt for
users without `gh`; (b) add a second attest step with `subject-path:
dist/checksums.txt` so that even the checksum-only path is provenanced. See
§D5. GitHub's own guidance leans to (a):

> sign "Binaries people will run, packages people will download, or manifests
> that include hashes of detailed contents"; not "Individual files like source
> code, documentation files, or embedded images"
> — https://docs.github.com/en/actions/concepts/security/artifact-attestations

### 3.3 SLSA level, and cosign

GitHub states the level plainly:

> "Artifact attestations by itself provides SLSA v1.0 Build Level 2."
> — https://docs.github.com/en/actions/concepts/security/artifact-attestations

Build Level 3 needs a hardened, isolated builder —
`slsa-framework/slsa-github-generator`'s reusable workflow, verified with
`slsa-verifier` rather than `gh`
(https://github.com/slsa-framework/slsa-github-generator). **Deferred**: it is
a second provenance toolchain for the maintainer and a second, less-installed
verifier for the adopter, buying one level that no adopter of a v0.1.0
single-maintainer CLI is asking for.

Cosign keyless (`goreleaser`'s `signs:` block over `checksums.txt`,
https://goreleaser.com/customization/sign/sign/) is the alternative to (not a
complement of) §3.2: same Sigstore/Fulcio/Rekor guarantee, but the adopter must
install `cosign`. **Recommendation: GitHub attestations only.** Adding cosign
later is additive and breaks nothing.

### 3.4 Can a third party rebuild and compare?

Yes, with caveats, and this is worth documenting in the release notes because
it is the only check that does not trust GitHub at all. GoReleaser's own
framing:

> "given the same source code, build environment and build instructions, any
> party can recreate bit-by-bit identical copies of all specified artifacts"
> — https://goreleaser.com/blog/reproducible-builds/

> "GoReleaser will by default inject a `ldflag` with the current timestamp as
> `main.date`, which you can use to display build time information. We will
> want to change that to use some fixed date, for instance, the date of the
> commit being built."
> — same page

The three variables that must match are pinned in §2.2: the Go toolchain
(`GOTOOLCHAIN=go1.26.6`, the same pin `Makefile` and `ci.yml` already carry),
the filesystem paths (`-trimpath`), and the timestamp
(`mod_timestamp: {{ .CommitTimestamp }}`). What is *not* pinned and cannot be:
the GoReleaser version itself (a template change moves the archive bytes, not
the binary bytes) — so the honest claim is **the binary inside the archive is
reproducible; the .tar.gz is not necessarily byte-identical** (tar metadata and
gzip headers are GoReleaser's, though it does normalise them). Document the
binary-level check:

```
git clone https://github.com/Spoloborota/selftracked && cd selftracked
git checkout v0.1.0
GOTOOLCHAIN=go1.26.6 CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 \
  go build -trimpath \
  -ldflags "-s -w -X github.com/Spoloborota/selftracked/internal/version.Version=0.1.0" \
  -o strk-rebuilt ./cmd/strk
tar -xzOf strk_0.1.0_darwin_arm64.tar.gz strk | shasum -a 256
shasum -a 256 strk-rebuilt
```

Note `-buildvcs`: it defaults to true in a git checkout and stamps
`vcs.revision`/`vcs.time`/`vcs.modified` into the binary. A rebuild from a
clean checkout of the same tag stamps the same values, so it does **not**
break the comparison; a rebuild from a dirty tree stamps `vcs.modified=true`
and will differ — correctly. `go version -m ./strk` reads all of it back with
no network and no extra tooling, and is the cheapest sanity check an adopter
can run (findings §1f).

---

## 4. The release workflow

### 4.1 Reusing the gates

`ci.yml` today has no `workflow_call` trigger (✓ read above), so `release.yml`
cannot call it. Two ways to make the release run the same gates:

- **(a) copy the `gates` job into `release.yml`.** Cheap, and exactly the
  second-definition-of-one-gate that `ci.yml`'s own comment argues against
  ("a workflow step that re-types a recipe is a second definition of the same
  gate that nothing keeps equal").
- **(b) add `workflow_call:` to `ci.yml`'s `on:` and `uses:` it from
  `release.yml`.** A three-line edit to `ci.yml`, no duplication, and the
  release runs the *whole* gate suite (including the dump-determinism and
  tracker jobs) against the tagged commit.

**Recommendation: (b).** Draft edit to `ci.yml` (the only change to it):

```yaml
on:
  push:
    branches: [main]
  pull_request:
  workflow_dispatch:
  workflow_call:      # so release.yml can require the whole suite on a tag
```

### 4.2 Draft `.github/workflows/release.yml`

```yaml
name: release

# Only a tag push releases. The owner creates and pushes the tag; nothing here
# creates one (see the repository's push policy).
on:
  push:
    tags:
      - "v*"

# A release is not cancellable halfway: a cancelled run can leave a GitHub
# release created and its assets missing.
concurrency:
  group: release-${{ github.ref }}
  cancel-in-progress: false

permissions:
  contents: read

jobs:
  # The full gate suite, on the tagged commit, from the single definition in
  # ci.yml — not a copy of it.
  gates:
    uses: ./.github/workflows/ci.yml

  release:
    needs: gates
    runs-on: ubuntu-latest
    permissions:
      contents: write        # create the GitHub release, upload assets
      id-token: write        # OIDC token for Sigstore
      attestations: write    # persist the attestation
    env:
      GOTOOLCHAIN: go1.26.6
      CGO_ENABLED: "0"
    steps:
      - uses: actions/checkout@v4
        with:
          # GoReleaser reads the tag history for the version and changelog.
          fetch-depth: 0

      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
          cache: true

      # The tag and the plugin manifest must agree. A check, not an edit:
      # a workflow that commits back to main would be CI pushing to the
      # repository, which this project's rules reserve to the owner.
      - name: plugin manifest version matches the tag
        run: ./scripts/check-release-version.sh "${GITHUB_REF_NAME}"

      - uses: goreleaser/goreleaser-action@v6
        with:
          distribution: goreleaser
          version: "~> v2"
          args: release --clean
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
          HOMEBREW_TAP_TOKEN: ${{ secrets.HOMEBREW_TAP_TOKEN }}

      # One attestation subject per line of checksums.txt, i.e. per archive.
      - uses: actions/attest-build-provenance@v3
        with:
          subject-checksums: dist/checksums.txt
```

Shape taken from GoReleaser's own recommended action workflow (`fetch-depth:
0`, `permissions: contents: write`, `version: "~> v2"`, `args: release
--clean`, `GITHUB_TOKEN`) — https://goreleaser.com/ci/actions/ . Action
versions above are conservative pins to majors this repository already uses
(`actions/checkout@v4`, `actions/setup-go@v5` — ✓ both in `ci.yml`); the
GoReleaser docs currently show `@v7`/`@v7` for checkout/setup-go and
`goreleaser-action@v7`, so the exact majors are a bump decision, not a design
one.

### 4.3 Tagging: manual or release-please

**Recommendation: manual, owner-created annotated tag.** `release-please` (and
every conventional-commits release bot) works by opening and merging a
release PR and then pushing a tag *from CI* — i.e. it makes the machine the
publisher. That is exactly what this repository's rule 6 ("Commit freely,
never push. Publishing is a separate act and is the owner's alone") reserves
to the owner, and the pre-publication audit practice (§6) assumes a human gate
before anything becomes public. A bot that tags also needs write permission on
`main`, which is a strictly larger blast radius than the tap token. Revisit
only if release cadence ever becomes a burden — at v0.1.0 with one maintainer
it is not.

### 4.4 The plugin manifest version

The plugin does not exist in the tracked tree yet (✓ verified). When it does,
`plugin/.claude-plugin/plugin.json` carries its own `version`, and the two can
drift silently.

**Recommendation: check, do not edit.** A workflow step that edits and commits
is CI pushing to the repository (rule 6), and it would also have to push
*after* the tag already points at a commit whose manifest was wrong — the tag
would then name a tree that fails its own check. A check makes the mismatch a
red release, fixed by the owner retagging, and it is also runnable locally as
part of `make gates` so the mismatch is caught long before the tag.

Draft `scripts/check-release-version.sh` (new file; sits beside the other
gate scripts in `scripts/`):

```sh
#!/bin/sh
# Fail unless the plugin manifest's version equals the tag without its
# leading v. Argument: the tag name (e.g. v0.1.0). With no argument, derive
# it from `git describe --tags --exact-match` so `make gates` can run it on
# a tagged checkout and skip quietly otherwise.
set -eu

manifest='plugin/.claude-plugin/plugin.json'

tag="${1:-$(git describe --tags --exact-match 2>/dev/null || true)}"
if [ -z "$tag" ]; then
	echo "check-release-version: no tag on HEAD, nothing to compare" >&2
	exit 0
fi
if [ ! -f "$manifest" ]; then
	echo "check-release-version: $manifest absent — the plugin is not in the tree yet" >&2
	exit 0
fi

want="${tag#v}"
got=$(sed -n 's/.*"version"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$manifest" | head -1)

if [ "$got" != "$want" ]; then
	echo "check-release-version: $manifest says \"$got\", tag $tag wants \"$want\"" >&2
	exit 1
fi
echo "check-release-version: $manifest == $tag"
```

(The two `exit 0` escapes are deliberate: this script must be harmless on
every non-tagged commit and before the plugin lands. Once the plugin is
tracked, the second escape should be deleted — a gate that passes when its
subject is missing is the failure mode this repository has already recorded
under "hook_success is not delivery".)

### 4.5 Dry run before the first tag

Nothing about a release pipeline should first execute on the real tag. In
order:

```
goreleaser check                                  # config is valid
goreleaser healthcheck                            # required tools present
goreleaser build --snapshot --clean --single-target   # fast, one platform
goreleaser release --snapshot --clean             # full: all 4 archives,
                                                  # checksums, no publish
```

`--snapshot` implies no publishing and no tag requirement; `--clean` wipes
`dist/` first. Inspect `dist/` afterwards: four `strk_*_*.tar.gz`, one
`checksums.txt`, and the archive contents limited to `strk`, `LICENSE`,
`README.md` (§6). Worth a `make release-dryrun` target so the command is in
the canonical catalogue rather than in someone's memory — the `Makefile`'s
stated purpose ("Agents and humans run `make <target>` instead of
reconstructing toolchain invocations from memory").

The attestation step cannot be dry-run locally (it needs the Actions OIDC
token). Rehearse it by cutting `v0.1.0-rc.1` first: `prerelease: auto` marks
it a prerelease, the whole pipeline runs for real, and the artifacts can be
verified with the actual `gh attestation verify` before `v0.1.0` exists. See
§D6.

---

## 5. The commands the adoption skill prints

Placeholders are written `<…>`; the concrete values for the recommended
default are shown for darwin/arm64. **Note the `v` asymmetry**: the tag and
therefore the URL path is `v0.1.0`, while GoReleaser's `{{ .Version }}` in the
file name is `0.1.0` without it.

### Channel 1 — `go install` (recommended when a Go toolchain is present)

```
go install github.com/Spoloborota/selftracked/cmd/strk@v0.1.0
```

Then, verbatim in the printed instruction:

```
# The binary lands in $GOBIN, else $GOPATH/bin, else $HOME/go/bin — which is
# NOT automatically on PATH. Check and fix:
go env GOBIN GOPATH
command -v strk || echo 'add "$(go env GOPATH)/bin" to PATH in your shell profile'
strk --version
# Optional, offline, no extra tooling: read the commit the binary reports.
go version -m "$(command -v strk)"
```

Requires the consumer's Go to be ≥ the module's `go` line (`go 1.25.0` ✓);
with `GOTOOLCHAIN=auto` (the default) an older toolchain downloads a newer one
rather than failing, if it can reach the network.

### Channel 2 — verified release download (darwin/arm64 shown)

```
VER=0.1.0
OS=darwin          # linux | darwin      (uname -s, lowercased)
ARCH=arm64         # amd64 | arm64       (uname -m: x86_64 -> amd64, aarch64 -> arm64)
BASE=https://github.com/Spoloborota/selftracked/releases/download/v${VER}

curl -fsSLO "${BASE}/strk_${VER}_${OS}_${ARCH}.tar.gz"
curl -fsSLO "${BASE}/checksums.txt"

# 1. Tamper-evidence (works with no extra tooling). Portable form: pull the
#    one line that names our archive rather than relying on --ignore-missing.
grep " strk_${VER}_${OS}_${ARCH}.tar.gz\$" checksums.txt | shasum -a 256 -c -

# 2. Provenance: this archive was built by this repository's workflow.
#    Requires gh; skip with a warning if absent (step 1 still holds).
gh attestation verify "strk_${VER}_${OS}_${ARCH}.tar.gz" --repo Spoloborota/selftracked

# 3. Install into a per-user PATH dir.
mkdir -p "$HOME/.local/bin"
tar -xzf "strk_${VER}_${OS}_${ARCH}.tar.gz" strk
install -m 0755 strk "$HOME/.local/bin/strk"    # install(1) sets the exec bit
rm -f strk "strk_${VER}_${OS}_${ARCH}.tar.gz"

# 4. macOS only: clear the quarantine attribute the download propagated
#    through the tarball, or Gatekeeper blocks the unsigned binary.
[ "$OS" = darwin ] && xattr -d com.apple.quarantine "$HOME/.local/bin/strk" 2>/dev/null || true

# 5. PATH check — ~/.local/bin is NOT on a stock macOS PATH.
command -v strk || echo 'add "$HOME/.local/bin" to PATH in your shell profile'
strk --version
```

### Channel 3 — Homebrew tap

```
brew install Spoloborota/tap/strk
```

(`brew tap Spoloborota/tap && brew install strk` is equivalent.) Homebrew
verifies the formula's baked-in `sha256` and handles quarantine, the exec bit
and PATH itself; it does **not** check the attestation, so a user who wants the
provenance claim runs channel 2's step 2 against the installed file's source
archive. Upgrades: `brew upgrade strk`.

### Channel 4 — manual build from a checkout

```
git clone https://github.com/Spoloborota/selftracked
cd selftracked
git checkout v0.1.0
mkdir -p "$HOME/.local/bin"
go build -trimpath -o "$HOME/.local/bin/strk" ./cmd/strk
command -v strk || echo 'add "$HOME/.local/bin" to PATH in your shell profile'
strk --version
```

No quarantine handling is needed (the file was produced locally, not
downloaded) and `go build -o` writes it executable. The version comes from the
toolchain's VCS stamping (§1.2), so it reports `v0.1.0` even without ldflags.

---

## 6. Interaction with this repository's rules

**No workflow may reference a gitignored path as a dead reference.** `dist/`
is gitignored (✓ `.gitignore`), and `release.yml` names `dist/checksums.txt`.
This is not a violation of the rule's intent: the rule targets *citations* to
paths a cloner will not have, whereas `dist/` is a build output the same
workflow creates two steps earlier — the identical shape `ci.yml` already uses
with the gitignored `/bin/` (`go build -trimpath -o bin/selftracked
./cmd/selftracked`, and `./bin/selftracked load`). Worth one comment line in
`release.yml` saying so, so a future reviewer does not re-litigate it.

**Nothing from `the local (untracked) work folder` can reach a release.** Three separate reasons, all
already true in the draft: (i) `the local (untracked) work folder ` is gitignored, so it is not in
the tagged tree the workflow checks out; (ii) the archive `files:` list is
explicit (`LICENSE`, `README.md`) rather than the default glob set, so no root
glob can pick anything up; (iii) GoReleaser's source archive is disabled by
default and stays disabled — and even enabled it uses `git archive`, which
carries only tracked files. The one channel that *does* leak prose is the
**changelog**, which is generated from commit subjects: commit messages are
already covered by the pre-publication audit, and the `filters.exclude` list in
§2.2 additionally drops the `Bookkeeping:` and `docs:` traffic that dominates
this repository's log.

**Where the release sits relative to the push.** CI cannot start a release; a
tag push can, and only the owner pushes. The sequence, extending #226's own
recorded ordering (✓ read from the task note: "pre-publication audit -> push ->
adoption -> tag"):

1. `security-self-audit` over the working tree, the full history and the git
   metadata — the owner's pre-publication practice.
2. **Owner** pushes `main`. (Agents never run `git push`, `git push --tags`
   included.)
3. The adoption criterion of #226 is met on an external repository (init
   clean, SessionStart delivers prime, one full story cycle, plus the
   rehearsed legacy import the owner added on 2026-08-31).
4. The pipeline artifacts land on `main` and go green on a normal CI run:
   `.goreleaser.yaml`, `.github/workflows/release.yml`, the `workflow_call`
   line in `ci.yml`, `scripts/check-release-version.sh`, the version/`--version`
   rider, the README install-command fix.
5. Local dry run (§4.5) — `goreleaser release --snapshot --clean` — inspected.
6. **Owner** creates and pushes `v0.1.0-rc.1`; the workflow runs end to end;
   the owner verifies the published artifacts with the exact §5 commands from
   a clean machine or a fresh directory.
7. **Owner** creates and pushes `v0.1.0`.

A second audit pass is not needed between 6 and 7 provided no new commit lands
between them — the tag names a tree that step 1 already audited. If commits do
land, the audit's scope is the new range.

---

## 7. What #226 must be extended with, and what is out of scope

`#226` today (✓ `bin/selftracked show 226`) is a one-line title plus two owner
rulings about *when* to tag; it names no artifact that must exist for a tag to
be releasable and carries no criteria rows. Extend it with the following
checkable obligations (as criteria on the epic, or as tasks homed to it):

1. `cmd/selftracked` renamed to `cmd/strk`, `Makefile` `binaries`/`BIN`
   updated, `ci.yml`'s `go build -o bin/selftracked ./cmd/selftracked`
   updated — **the rename must be in the tagged tree** (§1.3), so it precedes
   the tag rather than following it.
2. `internal/version` wired to a real `--version`/`version` surface and
   resolving through `debug.ReadBuildInfo` (§1.2); its test's `"selftracked "`
   prefix updated. Without it, channel 1's and channel 2's final `strk
   --version` line is a lie, and the install stage cannot detect an existing
   compatible binary.
3. `.goreleaser.yaml` at the root, `goreleaser check` green, `goreleaser
   release --snapshot --clean` producing exactly four archives plus
   `checksums.txt`, archive contents inspected.
4. `.github/workflows/release.yml` added, `workflow_call` added to `ci.yml`.
5. `scripts/check-release-version.sh` added and reachable from `make gates`.
6. `Spoloborota/homebrew-tap` repository created; `HOMEBREW_TAP_TOKEN`
   fine-grained PAT minted (Contents: RW on the tap repo only) and stored as a
   repository secret — **or** the brew channel deferred (§D2).
7. `README.md:69` corrected: `@latest` → `@v0.1.0`, `cmd/selftracked` →
   `cmd/strk`; the four channels of §5 documented there.
8. A rehearsal tag `v0.1.0-rc.1` released and verified with `gh attestation
   verify` from a clean directory (§D6).
9. Release notes / README state the reproducible-rebuild recipe of §3.4.

Explicitly **out of scope** for v0.1.0, with the reason:

- **Windows.** `ci.yml`'s own comment settles it: "v0 targets POSIX (docs/
  v0-spec.md §9) … Hook scripts and CLI behaviour are POSIX-only by design …
  full Windows support is out of v0 scope (tracked separately)." Adding
  `goos: windows` would ship a binary whose hooks and CLI the project does not
  claim to support. (The cost of adding it later is one line in
  `.goreleaser.yaml` plus a `format_overrides` zip entry.)
- **Apple notarisation / codesigning.** Requires a paid Apple Developer ID, a
  signing certificate in CI, and `notarytool` credentials as long-lived
  secrets; it buys the removal of one `xattr -d` line (§5 step 4) for
  curl-installed users, and nothing at all for `go install`/`brew` users. The
  quarantine workaround is documented and standard for unsigned Go CLIs.
- **SLSA Build Level 3** via `slsa-github-generator` (§3.3), **cosign**
  (§3.3), **Linux packages** (deb/rpm/apk via GoReleaser's `nfpms`),
  **Docker images**, **`release-please`** (§4.3), and **Scoop/winget** — all
  additive later, none blocking an adopter's one-command verification.

---

## Decisions for the owner

**D1 — Homebrew: `brews` (formula) or `homebrew_casks`?**
`brews` is marked deprecated as of GoReleaser v2.10 but is the only one that
covers Linux; `homebrew_casks` is the maintained path and is macOS-only
("Not supported" for Linux). A cask would also drag in the notarisation
question this design defers.
*Recommendation:* `brews`. It still works, it serves both target OSes, and the
deprecation is a GoReleaser-side concern that costs one config migration if
and when it is removed — whereas a cask silently drops Linux users today.

**D2 — Ship the brew channel at v0.1.0, or defer it?**
It is the only piece of this design that creates standing secret material: a
long-lived fine-grained PAT with write access to a second repository, sitting
in this repository's secrets. Deferring it costs adopters nothing they cannot
get from channel 1 or 2 (both of which are strictly better provenance), and
removes a credential from the pre-publication picture.
*Recommendation:* defer brew to v0.2.0. Cut v0.1.0 with `go install` + verified
download + manual. If the owner disagrees, the tap repo and the PAT are the
first two prerequisites of the release and must exist before step 6 of §6.

**D3 — Plugin manifest version: check-and-fail, or edit-and-commit?**
An auto-bump step would have CI committing and pushing to the repository,
which rule 6 reserves to the owner, and it cannot fix a tag that already points
at the wrong tree.
*Recommendation:* check (§4.4), runnable both in `make gates` and in the
release workflow. The only cost is that a mismatch means the owner deletes and
recreates the tag.

**D4 — Rehearsal tag `v0.1.0-rc.1` before `v0.1.0`?**
The attestation step, the tap push and the GitHub-release creation cannot be
exercised locally; the alternative to a rehearsal is that they first execute
on the real v0.1.0, and a failed or half-published release is repaired by
deleting a public release and a public tag.
*Recommendation:* yes, rehearse. `prerelease: auto` already handles the
labelling, and the rc tag can be deleted afterwards or simply left as history.

**D5 — Attest `checksums.txt` itself as well?**
`subject-checksums` attests every archive but not the manifest, so `gh
attestation verify checksums.txt` fails; a second attest step with
`subject-path: dist/checksums.txt` would make it succeed. GitHub's guidance
advises against attesting files that are not themselves run or downloaded as
packages.
*Recommendation:* archives only. Anyone with `gh` verifies the archive
directly, which is the stronger claim; anyone without `gh` gets tamper-evidence
from the checksum line and nothing about the manifest's own provenance would
change that.

**D6 — Are tags SSH-signed?**
The repository already SSH-signs commits. A signed annotated tag makes the
source side of the claim verifiable without trusting GitHub's UI, and costs a
`-s` and `git config gpg.format ssh` already being in place; it also means a
future history rewrite (which strips signatures — a hazard this project has
already hit once) is visible on the tag too.
*Recommendation:* sign the tag (`git tag -s v0.1.0 -m "…"`), and say so in the
release notes so a verifier knows to run `git tag -v v0.1.0`.
