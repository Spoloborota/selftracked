# Change: the environment variables follow the binary rename

Target: `docs/v0-spec.md` — the status line (`:13`), §9's prose sentence on
the chaining recipe, §9's **verbatim** generated `pre-commit` block (held to
the template by `make check-hook-fence`), and one revision-history entry.
Riders: the three hook copies, the gate verb, the hook-script test, and the
two spec-derived documents.

Revision bump: **the next revision at application**; no number is claimed
here, because two other proposals are landing ahead of this one on the day
it was drafted and each takes one.

**Line numbers below are drafting-time, taken while those two proposals were
in flight; the spec's numbering moved during drafting.** Every edit is
therefore anchored by its quoted **Before** text, which is unique in its
file, and the applier locates it by that text, never by the number. The
occurrence set itself — which files, how many sites each — was taken from
`git grep -n "SELFTRACKED_SKIP\|SELFTRACKED_CALLER"` over tracked files and
is stable.

## Rationale

The binary was renamed `selftracked` → `strk` by owner ruling Q2 on
2026-09-03 (`docs/research/2026-09-03-plugin-install-stages-and-rulings.md:91`),
which explicitly declined a backward-compatible alias and left one clause
open: whether the `SELFTRACKED_*` environment variables follow. That clause
was filed as task **#259** (`.selftracked/dump.sql:655`) and researched in
`docs/research/2026-09-06-env-var-prefix-after-the-rename.md`.

The research settles three things, each cited there:

1. **Scope.** Of the three variables the task bundled, only
   `SELFTRACKED_SKIP` is shipped (`internal/verb/gate.go:18,128,130`, the
   verbatim spec block, three hook copies, one test file — research `:51`);
   `SELFTRACKED_CALLER` exists only in an unratified draft (research `:52`);
   `SELFTRACKED_WRITE_ROOTS` is local, unpublished harness tooling and never
   reaches an adopter (research `:53`), so it is **out of scope here** and
   renamable independently, with no amendment.
2. **Precedent does not force either name.** Five CLIs whose project and
   binary names differ split 2–2 between the two conventions (research
   `:66-72`). The one precedent matching this project's own shape — a short
   binary beside a longer project name — splits by *variable kind*:
   persistent identity/config-location variables keep the project name,
   ephemeral per-invocation flags take the binary name (research `:72`).
   Both variables in scope are per-invocation operational flags (research
   `:89-99`), so both land on the short-name side.
3. **Cost only rises.** The variable is quoted verbatim in the spec and
   baked into three hook copies, and the epic's own finding is that there
   are zero external adopters today (research `:105-113`) — the same ground
   the Q2 ruling itself stood on.

The owner ruled on 2026-09-06 to accept that recommendation (quoted under
Ratification). This proposal is that amendment.

**Not edited, and why.** Dated documents under `docs/research/` are evidence
of what was true when written, and applied proposals under
`openspec/changes/` are historical records; neither is rewritten. Spec
revision-history entries stay as narrative — the same treatment rev 3.75
gave a comparable rename (`docs/v0-spec.md:383`) — so `docs/v0-spec.md:1108`
is deliberately **not** edited. Existing `gate-skip` events rows in
`.selftracked/dump.sql` are recorded history, not text: their details keep
the name that was live when they were written. The DRAFT journal proposal
`openspec/changes/the-binary-keeps-a-journal-of-every-invocation/proposal.md`
names `SELFTRACKED_CALLER` at `:196,218,343`; it is **not edited by this
change** — its text follows this rename at its own application, which is
also when `STRK_CALLER` first reaches a shipped file. `docs/stage-openings/s8b.md`
(two occurrences of `SELFTRACKED_SKIP`, at its lines 15 and 151) is a dated
stage-opening record and keeps the name the stage used, the same treatment
as the revision-history narrative at `docs/v0-spec.md:1108`. `PROMPT.md`, its
template, the README and the migration guide contain no occurrence of
either variable (`git grep` over tracked files at drafting).

## Inline delta

Every line citation is a drafting-time one. Where a file's occurrences are a
bare token swap inside otherwise unchanged text, the rule is stated once and
the lines are listed: **`SELFTRACKED_SKIP` → `STRK_SKIP`**, no other byte on
the line changes.

### `docs/v0-spec.md`

**Edit 1 — the status line (`:13`).** The only edit is the revision number:
the applier reads the number the line carries at application and writes the
next free one, leaving every other byte of the line untouched.

```
Status: **DRAFT, revision <current> — for owner review.**
Status: **DRAFT, revision <next free> — for owner review.**
```

**Edit 2 — §9, the chaining-recipe sentence.**

Before:

```
`SELFTRACKED_SKIP=1` bypasses only selftracked's own gate (and still writes
```

After:

```
`STRK_SKIP=1` bypasses only selftracked's own gate (and still writes
```

**Edit 3 — §9's verbatim generated `pre-commit` block, the skip branch.**

Before:

```
if [ "$SELFTRACKED_SKIP" = "1" ]; then
```

After:

```
if [ "$STRK_SKIP" = "1" ]; then
```

**Edit 4 — §9's verbatim block, the RED refusal line.**

Before:

```
  echo "selftracked: verify RED in the --fast partition — 'selftracked verify' for details and for the rules this gate skips (serialization; filesystem/git); SELFTRACKED_SKIP=1 bypasses ONCE (recorded)" >&2; exit 1
```

After:

```
  echo "selftracked: verify RED in the --fast partition — 'selftracked verify' for details and for the rules this gate skips (serialization; filesystem/git); STRK_SKIP=1 bypasses ONCE (recorded)" >&2; exit 1
```

Edits 3 and 4 are inside the block `make check-hook-fence` compares byte for
byte against `internal/scaffold/templates/hooks/pre-commit`; the template
edit below is the same two lines and must land in the same commit.

**Edit 5 — the revision-history entry, appended in place of the trailing
"→ this revision" at the end of the history.**

Before (`<prev>` is whatever number the line carries at application):

```
(rev <prev>) → this revision.
```

After (`<new>` is the number Edit 1 wrote):

```
(rev <prev>) → the environment variables follow the binary
rename: the CLI's per-invocation flags were still named after the project
after the binary became `strk` (owner ruling Q2, 2026-09-03, which left the
prefix clause open). `SELFTRACKED_SKIP` becomes **`STRK_SKIP`** — §9's
verbatim block, its three hook copies, the gate verb and the hook-script
test — and the not-yet-shipped `SELFTRACKED_CALLER` becomes `STRK_CALLER`
wherever a tracked file names it. There is **no alias and no deprecation
window**: the ruling that renamed the binary declined one on the same
ground, zero external adopters. No rule changes partition, no gate is
widened, no schema change, no schema-version bump, no new verb, no new
flag, no `--json` document change
(`the-env-vars-follow-the-binary-rename`, §9; task **#259**, folded into
the **#255** rename) (rev <new>) → this revision.
```

### The three hook copies — **same edit**, applied identically

Paths (all three are byte-identical at drafting; `make check-copies` and
`make check-hook-fence` hold them so):

- `internal/scaffold/templates/hooks/pre-commit:4,11`
- `internal/scaffold/testdata/golden/.selftracked/hooks/pre-commit:4,11`
- `.selftracked/hooks/pre-commit:4,11` (this repository's installed copy)

Before (`:4`), after (`:4`):

```
if [ "$SELFTRACKED_SKIP" = "1" ]; then
if [ "$STRK_SKIP" = "1" ]; then
```

Before (`:11`), after (`:11`): the RED refusal line, byte-identical to
Edit 4's before/after above.

### `internal/verb/gate.go`

**`:18`** — the `skipFile` doc comment.

Before:

```
// is written mid-commit by the pre-commit hook's SELFTRACKED_SKIP=1 path
```

After:

```
// is written mid-commit by the pre-commit hook's STRK_SKIP=1 path
```

**`:128` and `:130`** — the `gate-skip` events detail.

Before:

```
	detail := "pre-commit gate skipped (SELFTRACKED_SKIP=1)"
		detail = "pre-commit gate skipped at " + moment + " (SELFTRACKED_SKIP=1)"
```

After:

```
	detail := "pre-commit gate skipped (STRK_SKIP=1)"
		detail = "pre-commit gate skipped at " + moment + " (STRK_SKIP=1)"
```

Rows already in the tracker keep their recorded text; only newly written
details carry the new name.

### `internal/scaffold/hookscript_test.go` — token swap, seven sites

`SELFTRACKED_SKIP` → `STRK_SKIP` at `:157`, `:160`, `:460` (the subtest
name), `:467`, `:469` (the failure message), `:473` (the failure message)
and `:484`. The environment-map keys at `:157`, `:160`, `:467` and `:484`
are what the script actually reads, so this file is not cosmetic: it goes
red if the hook edit is applied without it.

### `docs/v0-entity-state-reference.md` — token swap, rider

These riders are located by every occurrence of the token in the file, not
by line number: the applier greps, never trusts a line. `SELFTRACKED_SKIP` →
`STRK_SKIP` at each of the file's **2** occurrences (invariant (a) and the
dimension table's `SELFTRACKED_SKIP=1` row, whose first cell becomes
`` `STRK_SKIP=1` ``). Its header revision (`:3`) is bumped by one from
whatever it reads at application.

### `docs/v0-test-design.md` — token swap, rider

These riders are located by every occurrence of the token in the file, not
by line number: the applier greps, never trusts a line. `SELFTRACKED_SKIP` →
`STRK_SKIP` at each of the file's **12** occurrences. No case is added,
removed or re-classed, so §13's counts do not move; if the applier's edit
changes them anyway they are recomputed by `scripts/check-test-design.py`,
**never by hand**. Its header revision (`:3`) is bumped by one from whatever
it reads at application.

## Status

**Size class: full.** The change touches the hook template, its golden, the
installed copy, Go code and a test file, so the light class (a wording
change touching no code or test) is unavailable by
`openspec/README.md:19-21`.

**ACCEPTED 2026-09-06; applied — see the applying commit.** The owner has
ruled (below); the edits above have been made, at spec revision 3.138
(entity-state reference 45, test design 87).

**Review tier: FULL**, by `.claude/critic-lenses.md` §0 — the riskiest
object class the change touches is code, scripts and hooks, all three of
which sit in the FULL row. The round is **batched into the pending S5
sitting, task #277**, which is already holding the process amendments'
FULL round for the next `critic-ledger` release; this proposal's ledger
path is recorded in this Status section when that round closes.

**Gates the applier must run green before the commit:** `make
check-hook-fence` (§9's block against the template), `make check-copies`
(the installed copy against the template), `make test` (the hook-script
test and `TestInitGolden`, which holds the golden to the template), and
`make check-test-design` for the test-design rider.

**Tracker:** task **#259** (IN-REVIEW at drafting) moves to done at
application and folds into the **#255** rename; task **#252**'s open
`STRK_*` naming item is unblocked by this ruling.

## Ratification

Owner ruling, 2026-09-06, recorded in English by meaning:

> Rename `SELFTRACKED_SKIP` and `SELFTRACKED_CALLER` to the `STRK_` prefix
> now, while there are no external adopters.

Tracker: task **#259**. Evidence:
`docs/research/2026-09-06-env-var-prefix-after-the-rename.md`.
