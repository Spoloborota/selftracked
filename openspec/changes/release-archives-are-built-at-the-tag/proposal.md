# Change: release archives are built at the tag

Target: `docs/v0-spec.md` at revision 3.221 (§11, §11.5, §16, §17 and the
revision history). Size class **full** (a new gate step, a workflow and
scripts). Task **#475**, epic `plugin-implementation`.

## Rationale

§11 names "a verified release archive checked against its published
checksums and, where the tooling exists, its build attestation" as a
channel for the binary, and §17 still defers "release packaging
(goreleaser)": nothing says how an archive comes to exist, and no file
builds one (`docs/research/2026-10-10-475-release-pipeline-local-part.md`,
section 2, evidence 3 and 6). The decisions the pipeline needs were ruled
by the session on the owner's delegation and validated by experiment
(`docs/research/2026-10-11-475-release-decisions-validation.md`, section
1): four POSIX targets and no Windows archive, attestation of the
archives plus a signed tag, `0.0.0-dev` for development builds, an rc
rehearsal tag before the stable one. The version resolver that makes a
`go install` at a tag report its release landed without an amendment
(`docs/research/2026-10-11-475-resolver-verifier-review-outcome.md`), which
left §11.5's "a source build matches no release" imprecise: a source build
off a clean release tag now does. The pipeline was rehearsed on a scratch
clone with goreleaser v2.18.2: `goreleaser check` passes, a snapshot and a
local `v0.1.0-rc.1` tag each build the four archives and `checksums.txt`,
the checksums verify, and the tagged binary prints `strk 0.1.0-rc.1`
(`docs/research/2026-10-12-475-release-pipeline-rehearsal.md`).

## Inline delta

### Edit 1 — §11, a paragraph after "The compiled binary is not carried"

Before:

```
feasibility is not the same as the right default.

What the plugin carries, the adopting repository does not. The scaffolded
```

After:

```
feasibility is not the same as the right default.

**The release archives are built at the tag** (amendment
`release-archives-are-built-at-the-tag`). A pushed release tag runs one
workflow, and nothing else builds an archive: first the gates, the same
workflow a merge runs; then goreleaser cross-builds `strk` with cgo off for
linux and darwin on amd64 and arm64 — no Windows archive, since every hook
and `criteria run` start `sh` — stamps the tag's version without its `v`
into the binary, packs each build as `strk_<version>_<os>_<arch>.tar.gz`
with the licence and the README, and uploads them with `checksums.txt` to
a draft release; then the stamped binary is held to the tag and the
manifest (§16), the archives' build provenance is attested (a GitHub
artifact attestation, checked with `gh attestation verify`), and only then
is the draft published. A failure at any step leaves at most an
unpublished draft. A tag carrying `-rc.N` publishes a prerelease: the
pipeline's rehearsal, made before the trial adoption, and so before the
stable tag, with the manifest bumped to the rc version and back. **Which
version a binary reports:** a stamp set at build time wins; else a build
whose module version is a clean release or rc tag — a `go install
…@vX.Y.Z`, or a build from an unmodified checkout at the tag — reports
that version; every other build — an untagged or modified working tree,
a pseudo-version — reports `0.0.0-dev`.

What the plugin carries, the adopting repository does not. The scaffolded
```

### Edit 1b — §11, the release tag

Before:

```
decision, never a schedule: one annotated tag `vX.Y.Z` on the chosen
commit, the plugin's manifest `version` equal to it and set nowhere else,
```

After:

```
decision, never a schedule: one annotated tag `vX.Y.Z` on the chosen
commit, signed by the owner (a rehearsal tag reads `vX.Y.Z-rc.N`), the
plugin's manifest `version` equal to it and set nowhere else,
```

### Edit 1c — §16, the plugin gate's tag clause

Before:

```
  previous tag came with a bumped version — a cached install is never
  refreshed otherwise. The version gate has its own red and green fixtures
```

After:

```
  previous tag came with a bumped version — a cached install is never
  refreshed otherwise; a checkout that lacks the tag's parent commit is
  refused, never read as having no previous tag, and the gate workflow
  fetches the full history when it runs at a tag. The version gate has its
  own red and green fixtures
```

### Edit 2 — §11.5, the unstamped class's reason

Before:

```
nowhere: a source build matches no
release, so pinning it means nothing, and the notice keeps the bypass
visible.
```

After:

```
nowhere: a development build matches no release — a build off a clean
release tag, by `go install` or from a checkout at the tag, reports that
release (§11) and is release-shaped — so pinning it means nothing, and
the notice keeps the bypass
visible.
```

### Edit 3 — §16, a step after the binary-name step

Before:

```
  `gates` and reports the number of files swept, so an emptied file list
  cannot pass as green.
- **Tracked-tracker `verify` step** (amendment
```

After:

```
  `gates` and reports the number of files swept, so an emptied file list
  cannot pass as green.
- **Release-version step** (amendment
  `release-archives-are-built-at-the-tag`; task **#475**): at a release
  tag the release workflow fails, before the draft release is published,
  unless three copies of one version agree — the tag without its `v`, the
  plugin manifest's `version`, and the first line the binary built for the
  tag prints, `strk <version>`; a tag that is not release-shaped is
  refused too. The step proves that the versions agree, not how the binary
  came by its version: a build at a clean tag reports the tag even without
  the stamp (§11). It runs only in the release workflow, the one place
  where a release tag and the binary built for it both exist (property (2)
  of the gate-target step below), and a **red fixture inside `gates`
  proves it fails**: on a scratch tree with
  its own manifest and fake binaries, identity exits 0, and a manifest
  behind the tag, an unstamped binary, a binary stamped with another
  release, a tag that is not release-shaped and a missing binary each exit
  1 naming the copy that differs.
- **Tracked-tracker `verify` step** (amendment
```

### Edit 4 — §17, the deferral is lifted

Before:

```
magnitude — long-horizon research doc) · release packaging (goreleaser) ·
doc-lint core for prose files (index-sync
```

After:

```
magnitude — long-horizon research doc) ·
doc-lint core for prose files (index-sync
```

### Edit 5 — §1, revision history

Before:

```
(rev 3.221) → this revision.
```

After:

```
(rev 3.221) → release archives are built at the tag: one workflow on a
pushed release tag runs the gates, builds four POSIX archives with
goreleaser into a draft release, holds the stamped binary to the tag and
the manifest, attests the archives and then publishes; the release-version
step; the version a binary reports; the release tag signed by the owner;
a shallow checkout refused at a tag; the goreleaser deferral lifted
(`release-archives-are-built-at-the-tag`, §11, §11.5, §16, §17; task
**#475**)
(rev 3.222) → this revision.
```

The Status line moves from revision 3.221 to 3.222.

### Edit 6 — the files

- `.goreleaser.yaml` (new): the four targets, cgo off, the `-X` stamp of
  `internal/version.Version`, tar.gz archives with `LICENSE` and
  `README.md`, `checksums.txt`, a draft release, rc tags as prereleases.
- `.github/workflows/release.yml` (new): on `v*` tags only; jobs `gates`
  (calls `ci.yml`) and `release` (goreleaser-action v7.2.3 running
  goreleaser v2.18.2, after exporting `GOTOOLCHAIN` read from go.mod's
  `toolchain` directive; the release-version step, `actions/attest` v4.2.2
  over `checksums.txt`, then `gh release edit --draft=false`); the top
  level grants `contents: read`, the release job alone `contents: write`,
  `id-token: write` and `attestations: write`.
- `.github/workflows/ci.yml`: a `workflow_call` trigger, and the gates
  job's checkout fetches the full history at a tag.
- `scripts/check-plugin.sh`, step 5: a tag whose parent commit is missing
  is refused.
- `scripts/check-pins.sh`, clause 1d: `release.yml` must carry the step
  that exports `GOTOOLCHAIN` from go.mod's `toolchain` directive.
- `scripts/check-release-version.sh` and
  `scripts/check-release-version-fixture.sh` (new); `Makefile`: a
  `check-release-version` target running the fixture, in `gates`, and a
  `release-dryrun` target (`goreleaser check` and a snapshot into the
  ignored `dist/`).
- `plugin/README.md`: the archive steps, each a repair command of §11.5;
  `README.md`: the Go version a `go install` needs is 1.26.

## Status

Drafted and applied 2026-10-12; size class **full**. An independent
verifier reviews it in place of a FULL round, by the owner's standing
word (2026-10-10) for verifiers instead of a FULL round. The workflow is
inert until the owner pushes a tag; its first run is the rc rehearsal.

## Ratification

Ruled by the session on the owner's delegation (2026-10-12; the owner
keeps only principle questions). The channel itself — a verified release
archive beside `go install` — is the owner's ratified distribution
decision (epic `plugin-implementation`'s goal, owner ruling 2026-09-06);
the platforms, the attestation, the development version and the rc
rehearsal were ruled 2026-10-11 and recorded on #475 after a validating
researcher (`docs/research/2026-10-11-475-release-decisions-validation.md`).
What this change adds — the tool that builds the archives, the order of
the workflow's steps, the gate and its fixture — is how an owner-ruled
step is carried out, so it is of the session's scope. Nothing here tags,
pushes or publishes: a release stays the owner's act. Revert by
reverting the applying commit; no stored data depends on it.
