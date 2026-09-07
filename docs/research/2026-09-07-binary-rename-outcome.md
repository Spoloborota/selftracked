# The binary is strk: outcome of the rename (#255)

Date: 2026-09-07. Filed on epic **plugin-implementation** story **S1** and
task **#255**, applying the rename slice of the accepted amendment
`the-tracker-arrives-as-a-plugin` (Edit 1, Edit 6 and the rename riders;
owner rulings 2026-09-03 fork Q2 option A and 2026-09-06). Method: the
change landed in commits `3854ce5` and `cf20e25`; counts below are
`git grep` over those commits; no `sqlite3`, no hand-edit of the dump.

## 1. What changed

- `cmd/selftracked` moved to `cmd/strk`; `make binaries` builds one
  binary, `bin/strk`; the usage line reads `usage: strk <verb> [args]`
  (`internal/cli/dispatch.go`) and the version string starts with `strk`
  (`internal/version/version.go`). No alias and no compatibility binary.
- Every invocation in the generated hooks, the working contract, the
  rule, the skill, the SessionStart command, the class READMEs and their
  goldens, the installed copies, `README.md`, `docs/migration-guide.md`,
  `docs/v0-entity-state-reference.md`, `docs/v0-test-design.md` and the
  test transcripts under `test/e2e/testdata` and `internal/cli/testdata`
  spells `strk`.
- `docs/v0-spec.md` rev 3.142: §6.1's D3 bullet now names `strk` as the
  binary (Edit 1), §9's hook listing probes `command -v strk` (Edit 6),
  every command example spells `strk`; the revision history narrating
  earlier revisions is unchanged.
- The plugin proposal's Status records the partial application; Edits
  2-5 and 7-11 and the staged-adoption riders stay unapplied (#256-#258).

## 2. What keeps the old word, and why

`selftracked` remains the project's name: the module path, the
`.selftracked/` directory, the dump header literal
(`-- selftracked dump schema_version=`, a file format), the rule and
skill file names, package identifiers, and the R11 chaining probe in the
SessionStart guard (`grep -q selftracked` over the incumbent pre-commit
hook detects a chaining wrapper by the `.selftracked/hooks/` path it
contains, so renaming that probe would raise a false warning). Historical
and derived documents (`docs/stage-openings/`, `docs/v0-execution-plan.md`,
`docs/v0-residue-spec.md`, `docs/v0-refactoring-testing-spec.md`,
`docs/research/` other than its README) keep their examples as written.

## 3. Gates

`make gates` exit 0 at both commits (build, vet, test, lint, fix-check,
vuln, pins, copies, hook fence, settings fence, doc links, test design,
e2e, binaries). `ls bin/` shows `strk` only; `./bin/strk --help` prints
the strk usage line.

## 4. Residue

- The class README copies are not in `scripts/check-installed-copies.sh`'s
  pair table; they were synchronised by hand. `work/README.md` carries a
  pre-existing sentence its template lacks.
- The owner's machine-local hooks that spawn the binary were adapted the
  same day (outside the repository).
- The FULL critic round for this change waits for the next critic-ledger
  plugin release (#277 postponement).
