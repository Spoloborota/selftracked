# #475: the four pre-release decisions, validated empirically

Date: 2026-10-11. Read-only research at HEAD 564dcb9. Experiments ran in a scratch directory outside the repository; no tag, push or publish was made. Inputs: `docs/research/2026-10-10-475-release-pipeline-local-part.md` (cited as LP), `docs/research/2026-09-03-release-pipeline-design.md`, the spec, the code.

## 1 Answer per decision

### (a) Platforms: linux + darwin x amd64 + arm64, no Windows - CONFIRMED
- All six GOOS/GOARCH combinations (linux, darwin, windows x amd64, arm64) build with `CGO_ENABLED=0`; sizes 13.5-14.5 MB (section 2.1). The pure-Go `modernc.org/sqlite` means no C toolchain is needed, so goreleaser can cross-build all four archives from one Linux runner.
- Windows already compiles, vets and test-compiles; CI already tests the dump and the telemetry package on `windows-latest` (`.github/workflows/ci.yml:104,121-125`). So adding Windows is cheap to BUILD; the reason to exclude it is support, not feasibility: `plugin/README.md:147` says Windows is unsupported and archives are "built for darwin and linux only"; spec `docs/v0-spec.md:4850-4852` says v0 targets POSIX.
- What would break on Windows at run time: `internal/verb/criteria.go:64` runs acceptance criteria through `exec.CommandContext(ctx, "sh", "-c", command)`, so `strk criteria run` needs `sh` on PATH (works only under Git for Windows); all plugin hooks and scripts are `#!/bin/sh` (`plugin/scripts/*.sh`, `strk-shim`, `version-gate.sh`; hook commands start `/bin/sh`, checked by `scripts/check-plugin.sh` step 10). Off-unix fallbacks exist for the FIFO-safe corpus read and `O_NOFOLLOW` (`internal/verb/readcorpus_other.go`, `internal/approval/nofollow_other.go`), so they compile.
- Recommendation: keep the four POSIX targets. Shipping a `.exe` would advertise support that README denies.

### (b) rc rehearsal: when - decide AFTER the push, before the adoption tag; the adoption step does not need it
- What an rc tag exercises that nothing else does: the `v*`-tag workflow itself (OIDC token, attestation, release upload, goreleaser on a real runner), checksums as published, and the `go install ...@v0.1.0-rc.1` and archive paths from an outside machine. None of this can be run locally (no OIDC; goreleaser is not installed here, so even `--snapshot` was not run, section 6).
- Risk of skipping it: the first real failure happens on the stable tag. A tag cannot be reused cleanly once adopters may have fetched it; the recovery is a new tag number (`v0.1.1`), and the plugin pin forces plugin and binary to move together. It costs nothing to adopters if only the rc fails.
- Interaction with the version pin (tested, section 2.4): `check-plugin.sh` step 5 demands manifest version == tag minus `v`. Tag `v0.1.0-rc.1` with manifest `0.1.0` fails; with manifest `0.1.0-rc.1` passes; manifest `0.1.0-rc.2` fails. The manifest regex and `claude plugin validate --strict` accept rc strings. `version-gate.sh` treats `0.1.0-rc.1` as release-shaped, so pin rc.1 + binary rc.1 = green, pin rc.1 + binary 0.1.0 = red (both directions enforced). So the rehearsal needs a manifest-bump commit to `0.1.0-rc.1`, the tag, then a bump back to `0.1.0` before the stable tag; the "plugin/ changed since previous tag needs a bump" rule is satisfied by that return (the version differs from rc.1).
- Adopters are not touched by the rc: spec `docs/v0-spec.md:5111-5116` says the marketplace is added at `stable`, which is fast-forwarded only after archives are published; an rc tag on main moves nothing for them.
- Ordering: the rc needs the push (CI), and adoption needs a released or installable binary, so rc-before-adoption is the safer sequence if the owner wants the pipeline proven before an external project depends on it. If the trial adoption uses `go install` of a local build, it does not depend on the rc. This is the genuine owner choice (section 5).

### (c) Signing: build-provenance attestation of archives + signed tag - CONFIRMED, with one caveat
- GitHub artifact attestation (web research, section 2.3): works in PUBLIC repositories on all current plans, free; private/internal repositories need GitHub Enterprise Cloud. Workflow needs `id-token: write`, `contents: read`, `attestations: write`. Users verify with `gh attestation verify <archive> -R Spoloborota/selftracked`. As of v4, `actions/attest-build-provenance` is a thin wrapper over `actions/attest`, which the action README recommends for new setups: use `actions/attest` (pin an exact version).
- Caveat: the repository must be public when the release workflow runs (the push is the owner's act and is gated on the security audit #474). A private repo on a free plan cannot attest at all.
- The spec already leans this way: `docs/v0-spec.md:5130-5132` lists "a verified release archive checked against its published checksums and, where the tooling exists, its build attestation".
- Signed tag: `git tag -s v0.1.0` needs a signing key in git's configuration; for GitHub to display "Verified" the public key must be registered as a SIGNING key in the GitHub account (not verified here). Verification by adopters of a tag signature is rare; attestation of the archives is the part adopters can actually check.
- Cost for a solo maintainer: about 10 workflow lines, no secrets (keyless OIDC), no key management beyond the existing SSH key. cosign/L3 is not needed and cosign is not installed here.

### (d) Dev `--version`: keep `0.0.0-dev` - CONFIRMED, and a stronger reason than LP found
- Experiment (section 2.2): a plain `go build` embeds `Main.Version = v0.0.0-20261010224552-564dcb9a0f9d+dirty` (pseudo-version with `+dirty` on this tree); with `-buildvcs=false` it embeds `(devel)`. Today the binary ignores both and prints `strk 0.0.0-dev`.
- All dev strings classify as `unstamped` in `plugin/scripts/version-gate.sh` (the pin is not enforced, one notice line), so either choice is gate-safe: `(devel)` fails the character test (parentheses) and yields empty/unstamped; the pseudo-version passes the character test and is not release-shaped, so unstamped.
- Printing the revision buys nothing the repo lacks: telemetry already records the VCS revision separately (`internal/telemetry/record.go:313-315`, `buildRevision()`), so the `inv.build` field staying `0.0.0-dev` is harmless. Printing it would make `bin/strk` output change on every commit, which breaks the golden-style test `internal/version/version_test.go` and any stable text.
- BUT a `go install ...@v0.1.0` build is the real gap: it prints `strk 0.0.0-dev` today although `Main.Version` is `v0.1.0` (section 2.2), so the primary install channel (spec `:5132`) is classed unstamped and the exact pin is not enforced there. The decision should therefore be split: (d1) dev builds keep `0.0.0-dev`; (d2) a resolver uses `Main.Version` only when it is a clean release-shaped semver (`vX.Y.Z[-rc.N]`, no `+dirty`, not a pseudo-version) and otherwise falls back to `0.0.0-dev`. That makes `go install @tag` enforce the pin without changing dev output. This is code (L2 in LP section 3), spec-compatible per LP evidence 4.

## 2 Experiments

All under `$TMPDIR/q4`. Toolchain go1.27.2 darwin/arm64.

### 2.1 Cross-compile and portability
- `CGO_ENABLED=0 GOOS=<os> GOARCH=<arch> go build -trimpath -o out/strk-<os>-<arch> ./cmd/strk` for os in linux, darwin, windows and arch in amd64, arm64: six builds, no errors. `file`: Mach-O x86_64 / arm64, ELF x86-64 / aarch64 "statically linked", PE32+ x86-64 / Aarch64.
- Sizes (bytes): darwin-amd64 14405264, darwin-arm64 13848146, linux-amd64 14220004, linux-arm64 13547769, windows-amd64 14521856, windows-arm64 13647360.
- `go version -m` on the darwin-arm64 build: `CGO_ENABLED=0`, `-trimpath=true`; `otool -L` shows only libSystem and libresolv (OS libraries, the normal Go darwin runtime). The binary runs: `strk 0.0.0-dev`. `modernc.org/sqlite` v1.54.0 is pure Go, so cgo is not required.
- `GOOS=windows go vet ./...` and `GOOS=linux go vet ./...`: no output (pass). `GOOS=windows GOARCH=amd64 go test -c -o /dev/null ./internal/...`: no output (all packages' tests compile). Windows tests were not RUN (no Windows host).
- `Makefile:164-166` `check-cross-build` already guards the Windows build in `make gates`.
- `grep` of non-test Go for `sh`/`syscall`: `internal/verb/criteria.go:64` (`sh -c`), `internal/verb/readcorpus_unix.go:30-34`, `internal/approval/nofollow_unix.go:8` (the last two have `_other` counterparts).

### 2.2 Version stamping
- `go build -trimpath -ldflags "-X github.com/Spoloborota/selftracked/internal/version.Version=0.1.0" ./cmd/strk` then `--version`: `strk 0.1.0`.
- Plain `go build ./cmd/strk`: `strk 0.0.0-dev`; `go version -m`: `mod github.com/Spoloborota/selftracked v0.0.0-20261010224552-564dcb9a0f9d+dirty`, `vcs=git`, `vcs.revision=564dcb9a...`, `vcs.modified=true`. (Dirty only because untracked research files exist in the working tree.) So Go 1.27 DOES embed a VCS pseudo-version automatically; the binary does not read it.
- `-buildvcs=false`: `mod ... (devel)`.
- `go install` at a tag: a file-based module proxy in scratch served a copy of HEAD as `v0.1.0`; `GOPROXY=file://... go install github.com/Spoloborota/selftracked/cmd/strk@v0.1.0` succeeded (so the repo's `tool` directive and `go 1.26.0` do not block `go install`); the result prints `strk 0.0.0-dev`, `go version -m` shows `mod ... v0.1.0`. Contradicts nothing in LP evidence 4, confirms it by experiment.
- `version-gate.sh` with fake `strk` printing each string, plugin pin 0.1.0 (sourced `gate_eval`):

| binary prints | GATE_BIN | state |
|---|---|---|
| `0.1.0` | 0.1.0 | green |
| `v0.1.0` | 0.1.0 | green (v stripped) |
| `0.1.0-rc.1` | 0.1.0-rc.1 | red |
| `0.1.1` | 0.1.1 | red |
| `0.0.0-dev` | 0.0.0-dev | unstamped |
| `(devel)` | empty | unstamped |
| `v0.0.0-20261010224552-564dcb9a0f9d+dirty` | 0.0.0-2026...+dirty | unstamped |
| `0.1.0+dirty` | 0.1.0+dirty | unstamped |
| `0.1.0-0.20261010-abc` | same | unstamped |

  With pin `0.1.0-rc.1`: binary `0.1.0-rc.1` green, `0.1.0` red.

### 2.3 Attestation (web, 2026-10-11)
- docs.github.com "Using artifact attestations to establish provenance for builds": permissions `id-token: write`, `contents: read`, `attestations: write`; verify with `gh attestation verify <file> -R <owner/repo>`.
- github.com/actions/attest-build-provenance README: v4 is a wrapper over `actions/attest` (recommended for new use); public repositories on all current plans; private/internal need GitHub Enterprise Cloud; public repos use the public-good Sigstore instance.
- Not fetched: the SLSA level wording (design doc says L2; LP section 5 is training knowledge).

### 2.4 rc and the manifest pin
Copy of HEAD in scratch, `plugin.json` version edited, `GITHUB_REF_NAME` set, `sh scripts/check-plugin.sh .` (includes `claude plugin validate --strict`, `claude` is on PATH):

| tag | manifest | exit | message |
|---|---|---|---|
| v0.1.0 | 0.1.0 | 0 | all OK |
| v0.1.0-rc.1 | 0.1.0 | 1 | release tag v0.1.0-rc.1 but plugin.json version is 0.1.0 |
| v0.1.0-rc.1 | 0.1.0-rc.1 | 0 | all OK, validate --strict passes |
| v0.1.0-rc.1 | 0.1.0-rc.2 | 1 | tag/version mismatch |

The "previous tag" half of step 5 (`git describe`) was not exercised: the scratch copy has no git history.

## 3 Risks
1. `go install @tag` prints `0.0.0-dev` (section 2.2): the exact-pin gate is silently off on the primary channel until a resolver lands. Evidence: the experiment; spec `:5736-5741` classes it unstamped. Not a regression, a gap; severity depends on whether adopters install by `go install` rather than archive.
2. Resolver danger: using `Main.Version` blindly would print `0.0.0-2026...+dirty` for dev builds and change `internal/version/version_test.go`; also `ReadBuildInfo` in tests returns `(devel)`. Mitigation is the clean-semver filter in (d2).
3. rc manifest bump leaves `main` at `0.1.0-rc.1` between commits; harmless to adopters (they follow `stable`), but anyone running `check-plugin` locally on a non-tag ref passes either way (regex accepts rc).
4. Attestation needs a public repo: if the release workflow ever ran while private on a free plan, the attest step fails, and so does the whole job unless ordered after the upload.
5. Workflow/goreleaser files cannot be validated end to end locally; goreleaser is not installed, so `--snapshot` was NOT run. The design's `.goreleaser.yaml` syntax is unverified against goreleaser v2.
6. Windows users who `go install` get a working binary whose `criteria run` and hooks fail without Git Bash; README says unsupported, so this is documented, not hidden.

## 4 Options re-weighed
- (a) Add Windows as a fifth/sixth archive: cheap, but contradicts `plugin/README.md:147` and adds a support promise nobody tests (CI runs only dump determinism there). Reject for v0.1.0; adding it later needs no tag-scheme change.
- (b) Three variants: rc before adoption (safest for the pipeline, costs one extra manifest round trip and one more push); rc after adoption (adoption on a local/`go install` build, pipeline proven later); no rc (stable tag is the first real run). The first and second differ only in order; skipping is the one with a real downside.
- (c) Alternatives: checksums only (zero cost, no provenance); attestation (recommended, free on a public repo); cosign keyless (more verification steps for users, no benefit over `gh attestation verify` for a GitHub-hosted project); signed tag only (verifiable by few). Combining checksums + attestation + signed tag is the cheapest complete set.
- (d) Option "print revision" rejected (section 1d). New option (d2): resolver on clean release-shaped `Main.Version` only. It is an implementation detail that does not need an owner ruling once (d1) is ruled; it changes no spec text (LP evidence 4).

## 5 What can be deferred safely
- Windows archives (add later, no coupling).
- Homebrew and cosign/L3 (already deferred, spec `:5133-5135`).
- The exact rc date: any time after the push and before the stable tag; nothing else waits on it. The OWNER'S genuine choice is only whether the rc comes before the trial adoption or after.
- Deciding (d2) can follow (d1); but it must land before the stable tag, or the primary channel ships unenforced.
- Not deferrable: the amendment proposal for `.goreleaser.yaml` and `release.yml` (spec `:6482` defers goreleaser), and the owner's push (gated on #474).

## 6 Not checked
- goreleaser snapshot, workflow syntax, current action versions (goreleaser, cosign not installed; no network upload allowed).
- That a signing key is registered on GitHub; whether the repository will be public at tag time.
- Windows tests were compiled, not run; Windows behaviour of `sh -c` under Git for Windows not tried.
- `check-plugin.sh` step 5's previous-tag branch (no history in the scratch copy).
- SLSA level wording of attestations (not on the fetched pages).
- Behaviour of a real `go install` through the public proxy (simulated with a local file proxy serving a copy of HEAD).
