# #475: the release pipeline rehearsed locally

Date: 2026-10-12. Scratch clones of this repository at d1d381e under
`${TMPDIR%/}`; no tag, push or publish reached the repository or any
remote. Tools installed outside the repository: goreleaser v2.18.2
(published 2026-09-17; v2.18.3, published 2026-10-08, is too recent to
pin), actionlint v1.7.12.

## 1 Answer

The pipeline the amendment `release-archives-are-built-at-the-tag`
describes builds, stamps and checksums the four archives as specified;
what cannot run locally is the GitHub side (the draft upload, the
attestation, the publish), which the first rc tag exercises.

## 2 Experiments and results

| # | Command (in the scratch clone) | Result |
|---|---|---|
| 1 | `goreleaser check` | `1 configuration file(s) validated` |
| 2 | `goreleaser release --snapshot --clean` | four archives `strk_0.0.0-SNAPSHOT-a856030_{darwin,linux}_{amd64,arm64}.tar.gz` and `checksums.txt`; `release succeeded` |
| 3 | `tar tzf` of the darwin arm64 archive | `LICENSE`, `README.md`, `strk` |
| 4 | `shasum -a 256 -c checksums.txt` in `dist/` | four `OK` |
| 5 | the snapshot binary's `--version` | `strk 0.0.0-SNAPSHOT-d1d381e` (the `-X` stamp reaches `internal/version.Version`) |
| 6 | commit the config, `git tag -a v0.1.0-rc.1`, `goreleaser release --clean --skip=publish` | four `strk_0.1.0-rc.1_*` archives; first attempt refused as a dirty tree because the log file was written inside the clone, passed once `dist/` and the log were excluded; the real repository already ignores `/dist/` |
| 7 | the rc binary's `--version` | `strk 0.1.0-rc.1`: release-shaped, so §11.5's gate compares it with the pin |
| 8 | `scripts/check-release-version.sh v0.1.0 <rc binary>` | exit 1, `prints 'strk 0.1.0-rc.1', want 'strk 0.1.0'` |
| 9 | `scripts/check-release-version-fixture.sh` | exit 0: identity passes for a release and an rc, five disagreements exit 1 naming the copy, a missing argument exits 2 |
| 10 | `actionlint .github/workflows/release.yml .github/workflows/ci.yml` | exit 0, no finding |
| 11 | `shasum -a 256 --ignore-missing -c checksums.txt` beside one archive only | the one archive `OK`, exit 0 (the plugin README's step) |
| 12 | the plugin README's six archive lines, placeholders filled, against the dispatcher's repair-segment pattern (`plugin/scripts/pre-tool-use.sh`, the `grep -Eq` of the segment loop) | all six pass |

Action versions pinned in the workflow, each the newest release and older
than two weeks: `goreleaser/goreleaser-action` v7.2.3 (2026-06-29),
`actions/attest` v4.2.2 (2026-08-04; with only `subject-checksums` it
produces SLSA build provenance, per its README's mode table). `actions/attest`
is the action the `attest-build-provenance` README points new setups to.

## 3 Not checked

- The draft upload, the attestation and `gh release edit --draft=false`
  (they need GitHub's OIDC token and a public repository; attestation is
  free only there).
- That `GITHUB_REF_NAME` inside the called `ci.yml` is the tag, so that
  `check-plugin` step 5 holds the manifest to it in the release's gate job
  (GitHub documents the caller's context as inherited; not observed).
- `check-plugin` step 5's previous-tag branch on a real runner. Found by
  the verifier: a one-commit checkout made `git describe` find no previous
  tag, so the bump check was skipped in silence. Now the gates job fetches
  the full history at a tag and step 5 refuses a tag whose parent commit
  is missing; on scratch clones a depth-1 clone at a tag exits 1 naming
  the missing parent and a full clone exits 0.
- A `go install …@v0.1.0-rc.1` through the public module proxy (the
  2026-10-11 resolver work simulated it with a file proxy).
