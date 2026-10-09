# #422: verifier review of the free-text journalling change

Date: 2026-10-09. Task #422, epic `plugin-implementation`, story S5.
Object: the change proposal
`openspec/changes/free-text-flags-are-journalled-as-length-and-digest/proposal.md`
(spec revision 3.198) and the code that implements it. The FULL round
that `.claude/critic-lenses.md` section 0 requires for code was replaced,
on the owner's word of 2026-10-09, by independent verifiers under the
main loop's adjudication: one on the specification text, one on the code,
re-run after each fix.

## 1. Answer

The specification verifier's findings were applied and its re-check was
ACCEPTABLE. The code verifier returned NOT ACCEPTABLE twice on leak paths
in a refused call's `argv`, both fixed; its third pass found the #422
code sound, its one major finding being a lint failure in another task's
file (fixed, `make gates` exit 0), and four minor findings, three
accepted as within the specification's letter and one a staging note.

## 2. Specification verifier

| Finding | Disposition |
|---|---|
| `--gate` and `--dod` were classed as commands on a mis-cited source | Reclassed as free text: their values are often prose |
| The digest's preimage order was not stated | Stated: the salt bytes, then the value bytes |
| The §14 sentence ran two rules together | Split; reworded to "a free-text flag's text is never recorded" |

## 3. Code verifier

| Pass | Finding | Disposition |
|---|---|---|
| 1 | A refused call's `argv` kept flag values as typed | `argv` digests a flag's value by the same rule as `cmd.flags` |
| 1 | `--corrects` was missing from the structured flags | Added; a test walks the registry and requires one class per valued flag |
| 1 | A `legacy:` commits reason was kept as typed | Recorded as `legacy: ` and the length-and-digest form |
| 2 | In `argv`, a value starting with `-` and a `legacy:` value after `--commits` stayed as typed | The token after any flag that takes a value goes through the flag's rule, whatever it starts with; booleans are read from the registry, and a test requires a name to be boolean everywhere or nowhere; the spec's `argv` clause says so |
| 3 | `make gates` exit 2: a lint finding in the R5 correction test (another task) | Fixed; `make gates` exit 0 |
| 3 | A flag-parse refusal quotes the value a boolean or structured flag was given (`--json=X`, `--status=X`) in `message` | Accepted: these are not free-text flags, whose values the rule protects; a string flag cannot fail to parse. Residue named in section 4 |
| 3 | A flag the resolved sub does not declare, but whose name is structured elsewhere, keeps its value in `argv` | Accepted: the specification's letter ("recorded as that flag's value is"); residue named in section 4 |
| 3 | `help`'s flag-like positionals are recorded as typed | Accepted: positionals are recorded as typed by §6.1 |
| 3 | The working tree carries another task's hunks | The applying commit stages by path and leaves them out |

## 4. Residue

A value typed into a flag that is not free text is recorded as typed in
`message`, `cmd.flags` or `argv` even when it was the wrong kind of
value. Closing it would need a refusal-message redactor; no evidence
shows the case occurs, so it is left as stated.

## 5. Gates

`make gates` exit 0 on the tree the third pass reviewed, the lint fix
applied; `go test -count=1` over `internal/cli`, `internal/verb`,
`internal/telemetry`, `internal/instance` and `internal/scaffold` exit 0
(the verifier's own run).
