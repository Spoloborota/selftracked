# #475: the release pipeline amendment - verifier review outcome

Date: 2026-10-12. Object: amendment `release-archives-are-built-at-the-tag`
(spec 3.221 -> 3.222) with `.goreleaser.yaml`, `.github/workflows/release.yml`,
`.github/workflows/ci.yml`, `scripts/check-release-version.sh` and its
fixture, `scripts/check-plugin.sh`, `scripts/check-pins.sh`, the Makefile and
both READMEs. Review in place of a FULL round by the owner's standing word
(2026-10-10). Rehearsal evidence:
`docs/research/2026-10-12-475-release-pipeline-rehearsal.md`.

## 1 Pass 1 (opus): NOT ACCEPTABLE, 2 MAJOR and 7 MINOR

| Id | Finding | Disposition |
|---|---|---|
| V-1 MAJOR | §11 said every working-tree build reports `0.0.0-dev`; an unstamped build from a clean checkout at a tag reports the tag (the verifier reproduced `strk 0.1.0-rc.7`) | fixed: §11 and §11.5 name both routes to a release-shaped version |
| V-2 MAJOR | at a tag, `ci.yml`'s one-commit checkout made check-plugin step 5's bump check skip in silence | fixed: the gates job fetches the full history at a tag, and step 5 refuses a tag whose parent commit is missing (§16 clause added) |
| V-3 | the release-version step cannot detect a missing `-X` stamp at a clean tag; the spec overclaimed | fixed: §16 says the step proves agreement, not how the version was obtained |
| V-4 | `release.yml` did not export `GOTOOLCHAIN` (§3.2) | fixed: a step exports it from go.mod's `toolchain` directive (no new copy of the string) |
| V-5 | the workflow did not say why the check runs only there | fixed: a comment at the step |
| V-6 | the signed tag of the 2026-10-11 ruling and the rc tag form were absent from the spec | fixed: §11 names the owner-signed annotated tag and `vX.Y.Z-rc.N` |
| V-7 | the rc rehearsal belongs before the trial adoption | fixed in §11 |
| V-8 | the README's `install` line needs `~/.local/bin` to exist | fixed: `mkdir -p ~/.local/bin` (an allowlisted repair step) |
| V-9 | other tasks' tracker changes appeared in the tree | not a defect of this change: they are staged in the bookkeeping commit, not in this one |

## 2 Pass 2 (sonnet, fresh): ACCEPTABLE, 0 MAJOR and 1 MINOR

V-1 to V-8: seven CLOSED, V-4 PARTIAL, since nothing gated the new export
step (raised as V-9 of pass 2). Fixed after the pass: `scripts/check-pins.sh`
clause 1d requires the step in `release.yml`; with the step deleted the
gate exits 1 naming it, and with the file restored it exits 0.

Pass 2 re-derived independently: the spec equals HEAD's with the
proposal's seven Before -> After blocks and the Status bump applied (byte
identical); proposal 9,744 bytes then, under 16,384; actionlint clean on
both workflows; a depth-1 clone at a tag makes step 5 exit 1 naming the
missing parent, and a full clone exits 0; the seven README lines pass the
dispatcher's repair pattern.

## 3 Gates

`make gates` exit 0 on the tree before the pass-1 fixes, and again on the
final tree (the `exit=` line of each run's log). `make check-release-version`, `make check-citations`,
`./scripts/check-plugin-fixture.sh`: exit 0.

## 4 Not verified

Anything that needs GitHub: the draft upload, the attestation, the
publish step, the pinned action versions in a run, and that
`GITHUB_REF_NAME` inside the called `ci.yml` is the tag. The first rc tag
the owner pushes exercises them.
