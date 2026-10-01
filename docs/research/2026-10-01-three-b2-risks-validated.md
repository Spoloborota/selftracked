# Three risks named after batch B2: validation

**Question.** The session that landed `ccebd17` (the dump emits stories
before tasks, task #391) and `49b51e8` (batch B2 of task #344, `link --note`)
named three architectural risks outside its scope. On the owner's word of
2026-10-01, three fresh-context researchers validated them, one per risk.
The key figures below were re-checked in the main session against the cited
source. A risk is fixed only if it is real and serious.

## Risk 1: a commit can land with R1 red

**Verdict: real, but narrower than claimed. Not fixed; tracked.** The
pre-commit hook runs `strk verify --fast --quiet`
(`.selftracked/hooks/pre-commit:11`), and `--fast` skips R1 entirely
(`docs/v0-spec.md:3251`). The skip is a recorded decision: "R1 is skipped
deliberately: the hook regenerates dump + STATE.md immediately after (§9),
so the pair is fresh by construction" (`docs/v0-spec.md:3264-3265`). That premise
covers two of R1's three conjuncts (`docs/v0-spec.md:3329`): the regenerated
dump equals the tracked one, and `STATE.md` equals its render. It does not
cover the third, that the tracked dump loads and re-dumps byte-equally. A
fresh dump can still fail to load when the serializer is wrong, and that is
how `2d426c1` and `283da1f` were committed R1-red. These are 2 of the 5
commits from `eb04e9a` to the fix. One defect caused both. Neither was
published, because pushing is the owner's act.

The fix as named ("the full R1 in the hook, a few seconds") overreaches.
`verify --fast` measured 0.03 s and full `verify` about 1 s. The full run
includes the git-bound rules, so the rebuild is only part of that gap. The
regeneration conjunct duplicates what the hook does anyway.

The options that remain:

- (A) No change. The FK-order class is now caught at `go test` by
  TC-OBS-166 (`internal/dump/tables_test.go`). Any other serializer defect
  that yields an unloadable dump is caught by `make gates`, which runs
  `TestR17GreenOnThisRepositorysOwnDump`
  (`internal/verify/r17_test.go:739`). CI runs `make gates`
  (`.github/workflows/ci.yml:57`) and then full `verify` on the loaded
  tracked tracker, before anything is published.
- (B) Rebuild only when serializer, loader or DDL code is staged. Rejected:
  it would not have caught `2d426c1`. That commit changed only data; the
  code was unchanged since `eb04e9a`.
- (C) Add only the load-and-re-dump conjunct to `--fast`. This catches the
  class on every commit. It costs an amendment to §7, a change to the hook
  generator and its tests, and one load pass per commit that grows with the
  tracker.

The residue is a future serializer defect of another kind. It would be
caught before publication, and it corrupts no data, because the database
stays sound and only the rebuild path breaks. Option (C) is not worth an
amendment today.

One wording gap was noted and left alone. §7 says "R1 is healed by the hook
itself in the non-divergent state" (`docs/v0-spec.md:3271`), with no
carve-out for a serializer defect, which the hook cannot heal. It belongs to
the next amendment that touches §7.

## Risk 2: the frozen migration goldens cannot be regenerated

**Verdict: mostly invalid. Dropped.** Freezing is the control, not an
omission. The corpus header says so: "Freezing the EXPECTED OUTPUT as well
as the input is what makes the byte-determinism claim checkable rather than
self-referential: a test that re-serializes and compares against its own
re-serialization asserts nothing" (`test/migration/migration_test.go:8-11`).
The expected file is "produced once by the new chain and reviewed by hand"
(`test/migration/migration_test.go:20`). The spec calls the corpus "the
largest single cost a schema version carries and is the price §8.6's fossil
model was chosen at" (`docs/v0-spec.md:5105-5106`). An `-update` flag would
let a broken transform or serializer write its own output into the golden,
leaving only diff review. The scaffold's `-update-golden`
(`internal/scaffold/scaffold_test.go:22`) is a different case: those
goldens render generator output and are not an independent oracle.

History supports this. `v2/expected-v3.sql` was created in `eb04e9a` and
edited once, in `ccebd17`, for a serializer table-order fix. Each schema bump
adds new expected files by design, so a regenerate flag would not help
there. The scripted edit in `ccebd17` did not weaken the control: the byte
comparison against the chain's real output is independent of how the file
was edited. The one tedious step is re-stamping the header's body digest. A
helper for it is not worth building for one occurrence.

## Risk 3: the convention for writing flags is not recorded

**Verdict: the premise is partly wrong. Dropped.** The spec is not "bare"
against a "metavariable" code. It is mixed within itself: `create` writes
`[--note N]` (`docs/v0-spec.md:3113`); `set-status`, `edit` and `rel add`
write `[--note]` (`:3117`, `:3120`, `:3121`); and the `link` row puts
`--role R` beside `[--note]`. The convention is recorded only in a proposal:
"`PROMPT.md` keeps its own `[--note N]` house spelling"
(`openspec/changes/link-carries-a-note/proposal.md:94-96`). The §6.2
preamble covers dispatch and positional counts only
(`docs/v0-spec.md:3040-3052`). "Every verifier raises it" is unsupported. A
search of the research directory found no verification report flagging
it; the one known instance is the B2 verifier, whose report sits outside
the tracked tree. On the code side, TC-HELP-08
(`internal/cli/help_catalog_test.go:304`) already requires every
metavariable in a usage string to be defined in `strk help refs`.

A one-sentence rule would be false today unless about ten table rows moved
with it. The only sentence that is true without row edits, "spec signatures
may omit metavariables", adds nothing. No exit code, refusal or stored value
depends on the spelling.

## Outcome

No code, spec or tracker change. Risk 1's §7 wording gap is left for the
next amendment that touches §7.
