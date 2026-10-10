# #475: the release pipeline's local part — what can be built now

Date: 2026-10-10. Read-only research; no tag, push, build or tracker write was made. Inputs: `strk show 475/226/409/474`, `docs/research/2026-09-03-release-pipeline-design.md` (916 lines), the spec, the code at HEAD e7bfa61.

## 1 Answer

Case: a genuine trade-off remains, but only on four owner decisions; most of the task is buildable now.

- The 2026-09-03 design is partly stale. Its prerequisites have landed since: `cmd/strk` exists, `--version` is wired, `plugin/.claude-plugin/plugin.json` is tracked (version 0.1.0), and the tag-coupling check already exists in `scripts/check-plugin.sh` step 5. What is still missing is exactly the release machinery: no `-ldflags`, no `ReadBuildInfo`, no `.goreleaser.yaml`, no `release.yml`, no tag.
- The task note's "declared minimum binary" is stale: since the 2026-10-02 amendment the plugin pins the EXACT binary version, and the pin is the manifest `version` (spec 5111-5120, 5726-5731). There is no separate minimum to check; "plugin == tag == binary stamp" is the coupling.
- Buildable locally without any tag/push: version stamping (incl. the `ReadBuildInfo` fallback, which `go install ...@vX` needs), a Makefile stamp recipe and test, a goreleaser config validated by snapshot, a `release.yml` that only triggers on `v*` tags, a tag-vs-manifest-vs-binary check script. The `.goreleaser.yaml` / `release.yml` files need an amendment, because spec §17 defers "release packaging (goreleaser)". Stamping alone needs none.
- Forced: nothing is tagged, pushed or published by any of this (non-negotiable 6); the rc rehearsal itself is the owner's act and is after the push.

## 2 Evidence

1. Task state. `strk show 475`: open, gates #226; note lists stamped version, one tag scheme chosen before rc, CI checking plugin version + tag + "declared minimum binary", runbook (#409) publishing archives before stable. `strk show 226` records: design 2026-09-03 (ReadBuildInfo, goreleaser CGO=0 darwin/linux x amd64/arm64, checksums.txt, GitHub attestations, `v*` workflow after `make gates`, SSH-signed annotated tag, rc tag, manifest check; brew deferred); 2026-10-02 "stamp a parseable version into the go install, archive and tag builds"; 2026-10-03 runbook fast-forwards stable only after archives are published, binary first (#409); 2026-10-08 sequence: S5+S6 -> sweep -> self-audit -> push -> #438 first CI run -> S4 done -> adoption -> tag. #474 (security self-audit) gates the push and is open.
2. Rulings that supersede the 2026-09-03 text.
   - One tag scheme: `docs/research/2026-10-02-plugin-pitfalls-adjudicated-b.md:68-72` "one annotated tag `vX.Y.Z` per release ... CI checks tag = `v` + plugin.json version"; #409's note: "DROP ... item 30 (one vX.Y.Z tag scheme; the plugin-tag form matters only for plugin dependencies)". Spec `docs/v0-spec.md:5111-5114` states the same. So the "tag scheme" fork of #475/#226 is already ruled: `vX.Y.Z`.
   - Brew: spec `:5133-5135` "there is no Homebrew channel at v0.1.0 (owner ruling 2026-09-06, fork R-D2 deferred)". Design D2 answered.
   - Update order binary-first, stable fast-forwarded after archives are published: spec `:5114`, `:5137`.
   - No ADR in `docs/decisions/` (0001-0004) concerns release; `grep -rli "goreleaser|tag scheme|release pipeline"` hits only research and `openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md`.
3. Code state.
   - `internal/version/version.go:6`: `var Version = "0.0.0-dev"`; comment says overridden by `-ldflags`. No `ReadBuildInfo` there (the only use is `internal/telemetry/record.go:319`, for something else).
   - Readers: `internal/cli/dispatch.go:567,569` (`--version`, json and text), `internal/telemetry/record.go:305` (`build`), `internal/version/version_test.go` (asserts `"strk "+Version`).
   - `Makefile:36`: `go build -trimpath -o bin/strk ./cmd/strk`, no `-ldflags`. Only `check-cross-build` (Windows) exists as a cross build (`Makefile:164-166`).
   - `.github/workflows/` holds only `ci.yml` (triggers `push: main`, `pull_request`, `workflow_dispatch`; no `workflow_call`). No `.goreleaser*`, no `release.yml`, `git tag | wc -l` = 0.
   - `plugin/.claude-plugin/plugin.json`: `"version": "0.1.0"`; no minimum-binary field.
   - `scripts/check-plugin.sh:98-104` manifest version must be release-shaped `\d+.\d+.\d+(-rc.\d+)?`; `:195-212` step 5: when `GITHUB_REF_NAME` is `v*`, manifest version must equal the tag minus `v`, and any change under `plugin/` since the previous tag needs a bump. The fixture `scripts/check-plugin-fixture.sh` runs it; `make check-plugin` calls the fixture (`Makefile:152-154`).
   - `.golangci.yml:28-30` already blesses the mutable `version.Version` global for `-ldflags`.
4. Consequence for `go install`. Today `go install ...cmd/strk@v0.1.0` would print `strk 0.0.0-dev`, classed "unstamped": the exact-pin gate passes with a notice (spec `:5736-5741`). So without `ReadBuildInfo` the primary channel of spec `:5132` is never pin-enforced. `docs/research/2026-10-02-three-plugin-risks-validated.md:118-120` says a stamp needs no amendment (spec asks only `strk <version>`); `:126` shows `go build -ldflags "-X github.com/Spoloborota/selftracked/internal/version.Version=0.1.0" ./cmd/strk` prints `strk 0.1.0`. The same doc `:133-136` warns a `ReadBuildInfo` fallback makes `bin/strk` report a pseudo-version or `+dirty` and changes `version_test.go`.
5. Design doc contents (2026-09-03): §1.1 tag `v0.1.0`, annotated, signed; §1.2 order `-X` -> `Main.Version` -> `vcs.revision(+dirty)` -> `0.0.0-dev`, draft code with `Version=""` default; §2.2 `.goreleaser.yaml` draft (CGO off, linux/darwin x amd64/arm64, tar.gz, `checksums.txt`, archive files `LICENSE`, `README.md`); §3 attestations (SLSA L2, `gh attestation verify`), cosign/L3 out; §4.2 `release.yml`; §4.4 `scripts/check-release-version.sh`; §4.5 dry run `goreleaser release --snapshot --clean`, proposes `make release-dryrun`; D1-D6 owner forks. Stale in it: go 1.25/1.26.6 (now `go.mod:3` go 1.26.0, toolchain go1.27.2; `ci.yml` pins `GOTOOLCHAIN: go1.27.2`), `cmd/selftracked`, "plugin.json does not exist", `Version=""` default would break `telemetry/record.go:305` and `dispatch.go:567` (they read `Version` directly, not a resolver).
6. Spec. §17 (`docs/v0-spec.md:6482`) lists "release packaging (goreleaser)" among explicit deferrals. §11.5 (`:5721-5760`) defines the gate; §16 step for tags (`:6024-6026`) already requires manifest == tag. `since` header: `:3788-3796`, `since=0.1.0` for schema v4, a per-schema constant (not derived from the build version). Spec rev numbers are assigned by the applying commit (`openspec/README.md`, "Revision number").
7. Amendment rule (`.claude/CLAUDE.md` non-negotiable 1): a deviation from the spec is a `proposal.md` first; `openspec/README.md` size classes light <=4096 B, full <=16384 B; a light proposal touching code is misclassed (full).

## 3 Local work items (all reversible, none triggers a tag/push/publish)

| # | Item | Files | Amendment? | Unblocks |
|---|---|---|---|---|
| L1 | Stamp: Makefile `VERSION`/`LDFLAGS` recipe with `-X .../internal/version.Version=...` used by `binaries` (release build only, default stays dev) | `Makefile`, `internal/version/version.go` | No (evidence 4: spec names no value or recipe) | #406-style gate runs live against a stamped `bin/strk` |
| L2 | `ReadBuildInfo` fallback via a resolver; point `dispatch.go:567-569` and `telemetry/record.go:305` at it; keep `Version` as override; keep `v`-strip contract (gate strips leading `v`, spec `:5731`) | `internal/version/*`, `internal/cli/dispatch.go`, `internal/telemetry/record.go`, tests | No (spec `:5737` already classes pseudo-versions unstamped); but touches shipped behaviour of `--version` | `go install @vX.Y.Z` reports `X.Y.Z` (the pin is enforced on the primary channel) |
| L3 | Test: stamped build prints `strk X.Y.Z`; unstamped prints dev; resolver order | `internal/version/version_test.go` | No | evidence for L1/L2 gate row |
| L4 | `scripts/check-release-version.sh` (+ fixture): tag == manifest `version` == `strk --version` of a stamped build; wire into `make gates`. Step 5 of `check-plugin.sh` already covers tag==manifest in CI, so only the binary-stamp third leg is new | `scripts/`, `Makefile`, fixture | No (spec `:6024` covers tag vs manifest; the binary leg is an addition, so a one-line spec rider is probable) | "plugin, tag and binary together" (task note) |
| L5 | `.goreleaser.yaml` (CGO off, 4 targets, `checksums.txt`, explicit archive files) validated by `goreleaser check` and `release --snapshot --clean` into gitignored `dist/` | `.goreleaser.yaml`, optional `make release-dryrun` | YES: spec `:6482` defers goreleaser; amend §17 and name the channel | archives for the runbook (#409) |
| L6 | `.github/workflows/release.yml` on `v*` tags only (plus `workflow_call` in `ci.yml`), `permissions` minimal, attestation step; inert until a tag is pushed | `.github/workflows/`, `ci.yml` | YES (same proposal as L5) | rc rehearsal; cannot be exercised locally (OIDC) |
| L7 | README install lines `@latest`/old path fix, runbook text "archives, then stable" | `README.md`, runbook of #409 | Maybe: runbook text is #409's done content | adopter commands |

If L5/L6 wait for the proposal, L1-L4 are independent of it and can land first.

## 4 Owner decisions still open

Already ruled, so NOT open: tag scheme `vX.Y.Z`, no brew at v0.1.0, binary-first, no plugin-tag form (evidence 2).

1. Archive targets. Options: linux+darwin x amd64+arm64 (design §2.2, recommended); add Windows. The spec targets POSIX environments for hooks, with Windows only in the dump-determinism CI matrix (`docs/v0-spec.md:4850-4852`), and `plugin/README.md:147` says Windows is not supported; the design recommends excluding. Why: shipping a binary whose hooks are not supported.
2. rc naming and whether to rehearse: `v0.1.0-rc.1` (the gate regex already accepts `X.Y.Z-rc.N`, `check-plugin.sh:103`; the pin gate treats rc as release-shaped, spec `:5736`). Note rc.1 requires the plugin manifest to read `0.1.0-rc.1` at that tag (step 5), so the rehearsal needs a manifest bump commit then a return to `0.1.0`; design D4 recommends rehearsing. The sequence question is the owner's: rc pushed before the adoption step or after.
3. Attestations: D5 recommends attesting archives only; D6 recommends signed annotated tags. Both owner-side (the SSH signing key is the owner's act).
4. Attest/cosign scope: SLSA L2 attestations (recommended) vs also cosign/L3 (design: out of scope). Why: cost and secrets vs adopter benefit; nothing in the spec requires it.
5. Whether the stamp's `ReadBuildInfo` fallback changes `bin/strk` output in development (pseudo-version or `+dirty`, evidence 4). Options: keep dev builds printing `0.0.0-dev` (set a default, only resolve for module-version builds) or print the revision. Both are "unstamped" to the gate; trade: telemetry `inv.build` (`docs/research/2026-10-08-482-telemetry-data-quality-audit.md:100` found `0.0.0-dev` on 9529 of 9530 records) gains a revision at the price of a changed test and a changed `--version` line.

## 5 Prior knowledge (training knowledge, not verified here)

- goreleaser is the common path for Go CLIs: `.goreleaser.yaml`, `goreleaser check`, `release --snapshot --clean` as the local dry run, `checksums.txt`, default `-X main.version`/`main.commit` ldflags; its default ldflags do not touch other package variables, so a `-X` to `internal/version` is set explicitly.
- `go install module@vX.Y.Z` yields `debug.ReadBuildInfo().Main.Version == vX.Y.Z`; Go 1.24+ stamps VCS-derived versions (pseudo-version or `+dirty`) into local builds too. Typical CLIs combine ldflags for archives with `ReadBuildInfo` for `go install`.
- Integrity: a checksums file is the common baseline; GitHub artifact attestations (`actions/attest-build-provenance`, `gh attestation verify`) or cosign keyless signing are the usual provenance add-ons; Homebrew tap and notarisation come later in most projects.

## 6 Not checked

- Whether goreleaser is installed locally (it is not needed for L1-L4); the snapshot run was not tried.
- That the design's `.goreleaser.yaml`/`release.yml` drafts still match goreleaser v2 syntax and the current action versions.
- Current `--version` golden tests beyond `version_test.go`; other readers of `version.Version` outside `internal/` and `cmd/` via grep were found only in the listed files.
- Whether the proposal for L5/L6 may be "light" (it touches workflow files, probably not code, but `Makefile`/Go edits from L1-L2 would make the stamp commit "full" territory only if a proposal exists for it; none is needed for stamping).
- The full text of `docs/research/2026-10-02-plugin-binary-version-gate-options.md` and `plugin-lifecycle-pitfalls.md` (read only via citations in the task note).

Noticed, out of scope: the design doc's header facts (go version, `cmd/selftracked`) are stale and it carries no superseded marker.
