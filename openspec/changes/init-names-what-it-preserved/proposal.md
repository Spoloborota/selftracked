# Change: init names what it preserved

Target: `docs/v0-spec.md` §9's never-overwrite rule for generated scaffold
documents (stated inside the `init --force` block, "an absent one is
created, a present one untouched", `docs/v0-spec.md:3057-3058`) and §9's
statement of `init`'s printed output (the two text-arm lines and the JSON
arm, described with the hook-activation advice around
`docs/v0-spec.md:3153-3158`). Revision bump: **revision next** at
application time (revision 3.122 is current in the working tree at drafting,
`docs/v0-spec.md:13`; the history's last line is "(rev 3.122) → this
revision." at `:1297`).

## What changes

`init` keeps the never-overwrite rule exactly as it stands — no file that
exists is ever touched, with or without `--force` — and stops being silent
about applying it:

1. **The preserved list is named.** When one or more `staticFiles` targets
   already exist and are therefore skipped, `init`'s text arm prints one
   additional line naming every preserved path — same stream, exit 0
   unchanged, on the precedent of `paths set`'s existing warn contract
   ("warns — same stream, exit 0, row written", `docs/v0-spec.md:2357`).
   Nothing is printed when nothing was preserved: the quiet run stays
   byte-identical to today's.
2. **`.claude/settings.json` gets its consequence and its repair.** When the
   preserved set includes `.claude/settings.json`, the warning additionally
   states the consequence — the SessionStart hook was NOT installed, so
   `prime` will not reach the agent's context at session start (§11.1,
   `docs/v0-spec.md:3393`) — and prints the hook object to merge into the
   incumbent file's `hooks` section, verbatim from the template. This is the
   `chainingRecipe` precedent applied to the one remaining silently-skipped
   integration surface: for an incumbent git hook, `init` already detects
   and prints an exact chaining recipe instead of taking over
   (`internal/scaffold/activate.go:78-89`); the incumbent settings file gets
   the same detect-and-advise treatment, and `init` still never writes into
   an adopter-owned file.
3. **The JSON arm carries the same fact.** The `--json` document gains one
   field, `preserved`: an array of the skipped relative paths, empty when
   none. The text arm and the JSON arm state the same run; a fact the text
   arm warns about cannot be absent from the machine-readable arm.

## Code and files at application time

- `internal/scaffold/scaffold.go` — `writeStatic`
  (`internal/scaffold/scaffold.go:285-300`) returns the preserved relative
  paths instead of dropping the fact at the `exists` skip (`:288-290`,
  "never clobber an existing file"); the skip itself is untouched.
- `internal/scaffold/verb.go` — `run` (`internal/scaffold/verb.go:30-54`)
  threads the preserved list into both arms: the JSON map
  (`:47-49`) gains `preserved`, the text arm (`:51-53`) gains the warning
  line(s) after the two existing lines. The settings-recipe text lives
  beside `chainingRecipe` in `activate.go` or in `scaffold.go` — placement
  is the implementer's, the content is this proposal's.
- The embedded template `internal/scaffold/templates/claude_settings.json`
  is the verbatim source of the printed hook object — the recipe cannot
  drift from what a clean `init` installs, because it is read from the same
  embedded file.

## What does not change

No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql`. No new verb, no new flag, no change to any verb's
arity, no new refusal token, no exit-code change — `init`'s green run stays
green. The never-overwrite rule itself is untouched: this change adds a
sentence about the rule firing, never an exception to it. `init --force`
semantics (`docs/v0-spec.md:3050-3062`) are untouched — the warning appears
under `--force` exactly as without it, because the preserved-file rule is
the same rule on both paths.

## Riders at application time

- `docs/v0-test-design.md` (Revision 70 at drafting,
  `docs/v0-test-design.md:3`): new rows in the `TC-SCAF` family (family
  present at drafting, e.g. `TC-SCAF-46`/`TC-SCAF-47` cited at
  `docs/v0-test-design.md:454,1053`) covering (a) the preserved-list line
  fires iff at least one target existed, (b) the `.claude/settings.json`
  case prints the consequence and the mergeable hook object, (c) the JSON
  arm's `preserved` field matches the text arm's list, (d) the quiet run —
  nothing preserved — prints nothing new. §13's counts are recomputed by
  `scripts/check-test-design.py`, never by hand.
- `docs/v0-entity-state-reference.md` (Revision 43 at drafting, `:3`) —
  **no change, checked rather than assumed**: the `E-SCAFFOLD` entity row
  (`docs/v0-entity-state-reference.md:1170`) enumerates the scaffold
  documents' states (absent / present-identical / drifted), and this change
  moves no file between those states — it reports one of them; verb output
  is not an entity state.

## Status

Status: **accepted by the owner, 2026-08-31; not yet applied** · task **#222** ("init silently skips an
existing .claude/settings.json: merge or warn"), homed to epic
`first-adoption` (story S1) · review tier FULL (plan §5, D-EP7 — mandatory
for anything touching the spec) · **not yet applied**; the application
addendum is reserved and is filled at landing.

The owner's ruling of 2026-08-31, recorded here as the ground: **warn, not
merge** — `init` does not perform surgery on an adopter-owned JSON file; the
detect-and-advise posture already ratified for incumbent git hooks
(`chainingRecipe`) extends to the incumbent settings file. Merge remains a
possible later feature and is deliberately not part of this change. The
motivating defect: on any adopting repository that already uses Claude Code,
`.claude/settings.json` exists, the skip is silent, and the adoption
criterion recorded on #226 — "the SessionStart hook delivers prime into the
agent's context" — fails with no signal pointing at the cause.
