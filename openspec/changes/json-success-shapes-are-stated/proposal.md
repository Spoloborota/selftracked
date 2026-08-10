# Change: `--json` is honoured on success, not only on refusal

Status: **accepted** · accepted by delegated ruling under the PO #139
autonomous regime 2026-08-10, overridable until push · raised 2026-07-27 by
the phase-2 divergence audit's second pass and filed as task #108 (epic
`hardening`) · applied the same day (spec rev 3.76 → 3.77; code and tests
ride the same landing) · review tier FULL (plan §5, D-EP7)

## Proposal

Target: `docs/v0-spec.md` §6.1's `--json` bullet — the global statement, and
the only place the promise is made. Code: every verb package with a success
path (`internal/verb`, `internal/dump`, `internal/load`, `internal/scaffold`),
plus the shared encoder in `internal/cli`. Tests: a registry-walking sweep.
No schema change; no verb gains or loses a flag.

The registry owns `--json` (`internal/cli/cli.go`'s `flagSet`, bound at
`internal/cli/dispatch.go`'s `parseFlags`), so every registered sub PARSES
it — that much is structural, and `TestEveryRegisteredVerbHasJSON` proves
it. Only twelve call sites READ it: `verify`, `epic show`, `prime`, and
eight in `internal/verb/tasks.go`. Everything else — the dictionary and
config listings, `rel` and `log`, `stale`, the criteria verbs, `link`,
`unlink`, `link archive`, `state`, `dump`, `load`, `import`, `init`, `park`,
`unpark`, `edit`, `gate skip-mark`, the story verbs and every epic subverb
but `show` — printed plain text on success at exit 0 while its errors stayed
the JSON object.

A scripted consumer therefore got a parseable document exactly when the call
FAILED and prose when it succeeded, which is the inversion of what the
promise is for. It is the same defect the S10 dogfood fixed in `epic show`
as task #6, whose in-code note reads the §6.1 guarantee as machine-readable
output rather than as mere flag acceptance; that reading was applied to one
verb and left everywhere else.

## Delta

§6.1's `--json` bullet gains the success half of the promise, stated once
for the whole surface:

- every registered sub honours `--json` on **success** as **a single JSON
  document** on stdout, with nothing beside it;
- the document's keys **mirror the verb's text output** — the identifiers it
  names, the counts it reports, the listings it prints;
- empty collections are **empty arrays**, never `null`;
- a verb whose text success is a bare confirmation line carries **at least
  the affected identifier(s) and the action**;
- a verb's own `--quiet` is the one exception and keeps suppressing the
  report under `--json`, because that flag exists so a caller can read the
  exit code off a byte-empty stdout (`verify --quiet`, `stale --quiet`).

That class-level sentence is the whole spec delta. **Per-verb shapes are
deliberately not enumerated in the spec**: there are more than forty of them,
they are readable from the code in one place each, and a spec row per verb
would be a second copy going stale on its own. What holds them honest is a
test that walks the REGISTRY — not a list of verb names — and asserts that
every registered sub's success channel under `--json` parses as one JSON
document; a verb added tomorrow without a shape fails it without anyone
remembering to add a case.

Three usage strings gain the `[--json]` the rest of the catalog already
advertises (`state`, `prime`, `import`). That is a code-level consistency
fix, not a signature change: §6.2's rows carry the flag on no verb, because
§6.1 states it globally.

## What is deliberately NOT changed

**The error shape.** `{"error":{"code","message"}}` on stderr is untouched,
and so is every exit code. This amendment adds a success channel; it does
not renegotiate refusals.

**The text output.** Every text line this landing touched still prints
exactly what it printed. The documents were derived FROM those lines — that
is what "mirror the verb's text output" means — so a reader of either
surface sees the same facts.

**`--quiet`'s precedence.** `verify` already let `--quiet` win over `--json`,
and `stale` now does the same rather than the reverse. Callers parse the
byte-empty stdout of a `--quiet` run; a document there would break them.

**Machine-readable does not mean stable-forever.** The per-verb shapes are
code, and this amendment does not promise them as a versioned interface. The
class-level rules above are what the spec guarantees; a shape change is a
code change with its own test, not an amendment.
