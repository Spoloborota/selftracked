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

Status: **accepted by the owner, 2026-08-31; applied 2026-08-31** · task **#222** ("init silently skips an
existing .claude/settings.json: merge or warn"), homed to epic
`first-adoption` (story S1) · review tier FULL (plan §5, D-EP7 — mandatory
for anything touching the spec) · **applied in commit `21b5a55`**; the
application addendum is at the end of this document.

The owner's ruling of 2026-08-31, recorded here as the ground: **warn, not
merge** — `init` does not perform surgery on an adopter-owned JSON file; the
detect-and-advise posture already ratified for incumbent git hooks
(`chainingRecipe`) extends to the incumbent settings file. Merge remains a
possible later feature and is deliberately not part of this change. The
motivating defect: on any adopting repository that already uses Claude Code,
`.claude/settings.json` exists, the skip is silent, and the adoption
criterion recorded on #226 — "the SessionStart hook delivers prime into the
agent's context" — fails with no signal pointing at the cause.

## Delta at application (exact text; written at landing per the accepted design)

The accepted sections above fix the design; this section, written when the
application began, fixes the exact text so the critic pass can diff the
applied documents against the proposal (plan §2.1). The ruling and scope
above are unchanged by it.

### 1. `docs/v0-spec.md` §9 — the `--force` block names the rule's new voice

In the `init --force` paragraph, the sentence

> Generated scaffold documents keep `init`'s never-overwrite rule with or
> without the flag: an absent one is created, a present one untouched.

becomes

> Generated scaffold documents keep `init`'s never-overwrite rule with or
> without the flag: an absent one is created, a present one untouched —
> and preserved documents are named on the run's output either way
> (amendment `init-names-what-it-preserved`, below).

### 2. `docs/v0-spec.md` §9 — the preserved-list contract, one new paragraph

Inserted after the hook-activation/chaining paragraph (the one ending
"…whose incumbent pre-commit was load-bearing.") and before the
"Generated `pre-commit`:" listing:

> **`init` names what it preserved** (amendment
> `init-names-what-it-preserved`; task **#222**). A run that proceeds and
> skips one or more generated documents because the target already existed
> prints one additional text-arm line after its existing output, naming
> every preserved relative path — same stream, exit 0 unchanged, on the
> warn contract `paths set` established (§6.2): the preservation is the
> never-overwrite rule working, so it is reported, never refused. When
> nothing was preserved the line does not print — the quiet run's output
> is byte-identical to what it was before this amendment. When the
> preserved set includes `.claude/settings.json` the warning additionally
> states the consequence — the SessionStart hook was NOT installed, so
> `prime` will not reach the agent's context at session start (§11.1) —
> and prints the object to merge into the incumbent file's `hooks`
> section, rendered from the same embedded template a clean `init`
> installs, so the printed recipe cannot drift from the installation;
> this is the incumbent-git-hook detect-and-advise posture above applied
> to the one integration surface that was still skipped silently, and
> `init` still writes into no adopter-owned file. Under `--json` the
> document carries the same fact as a **`preserved`** field — an array of
> the skipped relative paths, empty when none: a fact the text arm warns
> about is never absent from the machine arm.

### 3. `docs/v0-spec.md` — status line and revision history

`docs/v0-spec.md:13`: "revision 3.122" → "revision 3.123". The history's
closing line "(rev 3.122) → this revision." becomes:

> (rev 3.122) → `init` names what it preserved: the never-overwrite rule
> for generated scaffold documents held silently, and on any adopting
> repository that already uses Claude Code the silence broke the
> integration promise with no signal — `.claude/settings.json` exists
> there, so the SessionStart hook that delivers `prime` into the agent's
> context (§11.1) was simply not installed, and nothing said so. A
> proceeding run now prints one additional text-arm line naming every
> preserved relative path (same stream, exit 0, `paths set`'s warn
> precedent), the `.claude/settings.json` case additionally states the
> consequence and prints the hook object to merge, rendered from the same
> embedded template a clean `init` installs so the recipe cannot drift,
> and the `--json` document gains the one field `preserved`, an array of
> the skipped relative paths, empty when none. The rule itself is
> untouched — with or without `--force`, an absent document is created
> and a present one preserved; a run that preserved nothing prints
> byte-identically to before. No schema change, no new verb, no new flag,
> no new refusal token, no exit-code change
> (`init-names-what-it-preserved`, §9; task **#222**, owner-ruled
> 2026-08-31: warn, not merge — `init` performs no surgery on an
> adopter-owned JSON file)
> (rev 3.123) → this revision.

### 4. `docs/v0-test-design.md` — four `TC-SCAF` rows, revision 71

Header revision 70 → 71 with the date of landing. Appended after
`TC-SCAF-48` in §5.7:

> | TC-SCAF-49 | `E-SCAFFOLD / present × init — the preserved-list line` | contract | cli | at least one generated document present before a proceeding `init` → the text arm prints one additional line naming every preserved relative path; same stream, exit 0 | spec:§9, `#222` |
> | TC-SCAF-50 | `E-SCAFFOLD / present .claude/settings.json × init — consequence and recipe` | contract | cli | `.claude/settings.json` present before a proceeding `init` → the warning states the SessionStart hook was not installed and prints the hook object to merge, derived from the same embedded template a clean `init` installs | spec:§9, spec:§11.1, `#222` |
> | TC-SCAF-51 | `E-SCAFFOLD / present × init --json — the preserved field` | contract | cli | the same runs under `--json` → the document carries `preserved` listing the same relative paths the text arm names; an empty array when nothing was preserved, never null | spec:§9, `#222` |
> | TC-SCAF-52 | `E-SCAFFOLD / absent × init — the quiet run` | contract | cli | no generated document present → a proceeding `init` prints no preserved line; its output is byte-identical to the pre-amendment shape | spec:§9, `#222` |

A revision-71 history paragraph records the landing in the document's own
established shape; §13's counts are recomputed by
`scripts/check-test-design.py`, never by hand.

### 5. Code — exact shape

- `writeStatic(root string) ([]string, error)`: collects `f.target` at the
  existing skip, in `staticFiles` order; the skip itself is untouched.
- `writeScaffold(ctx, root, force) ([]string, error)`: threads the list
  through; all callers (tests included) updated.
- `run` (`internal/scaffold/verb.go`): JSON arm gains
  `"preserved": preserved` normalized to an empty non-nil slice; text arm
  appends `preservedNotice(preserved)` after the two existing lines iff
  the list is non-empty.
- `preservedNotice` + `settingsRecipe` live beside `writeStatic` in
  `internal/scaffold/scaffold.go`; `settingsRecipe` unmarshals the
  embedded `templates/claude_settings.json` and re-emits its `hooks`
  member indented — the printed object is derived from the same bytes a
  clean `init` writes, so drift is structurally impossible.

## Application addendum (2026-08-31)

Applying commit `21b5a55`
(`21b5a55a3eaf8a741f06c19b7e20a5f27466ac14`) — 10 files, 455 insertions,
47 deletions: `docs/v0-spec.md`, `docs/v0-test-design.md`, the
`internal/scaffold` code and its tests, and the derived tracker pair
riding along. The citations below are the **landed** ones, re-derived
from the committed files.

1. **Spec: revision 3.123.** `docs/v0-spec.md:13` reads "DRAFT, revision
   3.123 — for owner review."; the new §9 paragraph "**`init` names what
   it preserved**" landed at `:3205-3225`; the rev-3.122 history entry
   opens at `:1297` and the history's closing line "(rev 3.123) → this
   revision." is at `:1316`.
2. **Test-design: revision 71.** `docs/v0-test-design.md:3` reads
   "Revision 71, 2026-08-31."; the revision-71 paragraph is at `:1163`;
   rows `TC-SCAF-49`–`TC-SCAF-52` landed at `:3272-3275`; §13's count,
   recomputed by `scripts/check-test-design.py` and never by hand, reads
   **1820 cases** at `:4349`.
3. **Code.** `preservedNotice`
   (`internal/scaffold/scaffold.go:320`) and `settingsRecipe` (`:335`)
   live beside `writeStatic`; the text arm prints the notice from
   `internal/scaffold/verb.go:61`, and the JSON arm carries `preserved`.

**Deviation of letter — the fidelity characterization.** The accepted
sections above say the hook object is printed "verbatim from the
template" (*What changes* §2) and call the embedded template "the
**verbatim source** of the printed hook object" (*Code and files at
application time*). What landed is weaker in letter and equal in value:
`settingsRecipe` `json.Unmarshal`s the embedded
`templates/claude_settings.json`, takes the `SessionStart` member of its
`hooks` object as a `json.RawMessage` and re-emits it through
`json.Indent` (`internal/scaffold/scaffold.go:344-359`) — a
**value-identical re-indentation of the same embedded bytes** a clean
`init` writes. The JSON value cannot differ; the byte formatting can. The
reason: the recipe prints only that `SessionStart` member, re-indented
for the terminal under its own key, so a byte-verbatim excerpt of the
template file does not exist as a printable unit. Value identity preserves the accepted design's intent — the printed
recipe cannot drift from the installation — so the landed wording
("rendered from the same embedded template a clean `init` installs, so
the printed recipe cannot drift from the installation",
`docs/v0-spec.md:3217-3219`) is the accurate one and stands.

**Review-round correction — which member is printed (commit
`7d75ee7`).** As commit `21b5a55` landed it, `settingsRecipe` printed the
whole hooks-keyed object and told the adopter to merge that object into
the incumbent file — the shape the delta section above records for that
epoch. The round's S-1 security finding showed the hazard: a literal
paste of a second top-level `"hooks"` key is resolved by most JSON
tooling in favour of the last occurrence, silently discarding the hooks
the adopter already had. Commit `7d75ee7` narrowed the printed unit to
the `SessionStart` entry of the template's `hooks` object and aligned the
instruction to `Add this entry to the "hooks" object of
.claude/settings.json (create "hooks" if it is absent):`. The delta
section above is left untouched as the record of what `21b5a55` did;
this addendum describes what is in the tree.

**Gates at landing.** `make gates` exit 0; `go test ./...` exit 0;
`python3 scripts/check-test-design.py` exit 0 (1820 cases);
`./scripts/check-doc-links.sh` exit 0.

**Verification.** A FULL-tier critic round ran at landing per plan §5 /
D-EP7, its corrections landing as follow-up commits; the evidence is
recorded on the tracker's story S1 of epic `first-adoption`.
