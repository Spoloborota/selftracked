# #475 resolver: verifier review outcome

Date: 2026-10-11. The part of task #475 its note names to land before the
stable tag: a `go install` of a tagged version printed `0.0.0-dev`, so the
plugin's exact version pin was not enforced on that channel
(`docs/research/2026-10-11-475-release-decisions-validation.md`, section
1 (d)). The version package now reports the build's module version when it
is release-shaped (`vX.Y.Z` or `vX.Y.Z-rc.N`, the version gate's class with
a leading `v`), an `-ldflags` stamp still winning, and `0.0.0-dev`
otherwise. Every reader goes through `version.Current()`.

## Ruling

Ruled by the session on the owner's delegation (2026-10-11), forced: no
spec amendment. The specification names no source of the version; it
fixes the gate's classes and lists `go install ...@v<P>` among the repairs
of a red gate, which this change makes effective. Revert: restore
`version.Version` as the value every reader takes.

## Experiment

A file module proxy served the working tree as v0.1.0, with a fresh module
cache (a shared cache had kept an older v0.1.0 from the earlier
experiment, which masked the change on the first try):
`go install github.com/Spoloborota/selftracked/cmd/strk@v0.1.0` printed
`strk 0.1.0` and `{"name":"strk","version":"0.1.0"}`; a `go build` of the
working tree printed `strk 0.0.0-dev`.

## Verification

One opus verifier, given the task note, the research and the diff:
ACCEPTABLE, 2 MINOR. It reproduced the experiment, drove the plugin's
version gate at pin 0.1.0 (the installed build green, the working-tree
build unstamped), showed an `-ldflags` stamp still wins, and ran the
version, cli and telemetry tests.
- The code comment said every working-tree build reports `0.0.0-dev`; a
  build off a clean release tag reports the release. Fixed in the comment
  and the test's comment.
- The specification's rationale clause that a source build matches no
  release is now imprecise for that same case; the classes stay true.
  Left for the goreleaser amendment #475 still owes.

## Gate

`make gates` exit 0 on this tree before the two comment fixes;
`go test ./internal/version/` and lint of the package clean after them.
