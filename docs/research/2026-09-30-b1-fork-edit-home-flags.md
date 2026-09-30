# B1 fork: the `edit` home flags (R1 `--epic` alone, R2 `--story` with `--detach`)

Date: 2026-09-30. Working tree of batch B1 (task #344, schema version 3), read as uncommitted. No run of the gates or any write verb.

## Question
Two readings in `internal/verb/tasks_edit.go` are stated nowhere in the spec. For each: (a) forced by ratified text, so no proposal; or (b) a real gap needing a proposal before B1 commits, and then which behaviour is right.
- R1: `edit <id> --epic B` alone on a task carrying a story of epic A is refused `usage`, naming `--epic SLUG --story SID` and `--detach`.
- R2: `--story` together with `--detach` is refused `usage` as mutually exclusive.

## Evidence
- Spec edit row, `docs/v0-spec.md:3112`: signature `[--epic SLUG\|--detach] [--story SID]`. The `\|` alternation holds only `--epic`/`--detach`; `--story` stands outside it. The prose names `--epic`/`--detach` exclusivity only in passing ("beside `--epic`/`--detach`'s", same row). Same row: "`--story SID` re-homes the task inside its epic and refuses (`usage`, exit 1) when the row has no epic and none is supplied in the same command; **`--detach` clears the story with the epic** ... and clearing the story alone has no flag in v0." Nothing states the outcome of `--epic B` over a stored story, nor `--story` with `--detach`.
- Ratified proposal, `openspec/changes/tasks-carry-their-story/proposal.md:44-47` (design point 2): "`--detach` clears the story with the epic ... re-homing travels `--epic SLUG --story SID`, and clearing the story alone is not offered here." Ratification `:400`: "ratified as drafted, in pack order" (2026-09-08). The proposal's own spec Edits (`:202`) carry only the "re-homes inside its epic ... `--detach` clears" text, not the design-point sentence. So the spec never received "re-homing *travels* `--epic SLUG --story SID`".
- Test design, `docs/v0-test-design.md:2489` (TC-TASK-209, uncommitted): "§6.2 names no outcome for moving the epic under a kept story id ... so the row pins the refusal reading `#344` records." The working tree itself calls R1 an unstated reading. `:1406` repeats "a reading #344 records". No row pins R2 (grep of TC-TASK-206..209 names only R1).
- Code R1: `internal/verb/tasks_edit.go:537-551` (`screenStoryEdit`; the comment at `:525-536` gives the reasons). Code R2: `:422-425` in `screenEditHome` (message "--story and --detach are mutually exclusive: --detach clears the story"), beside the `--epic`/`--detach` refusal at `:419-421`.
- `editHomeSet` (`:502-521`): with `--detach` it emits `story = NULL`, and any `--story` value then emits a second `story = ?` assignment in the same UPDATE. Without the R2 screen that is a duplicate-column SET, or (if deduplicated) a row with story set and epic NULL.
- Schema (`internal/schema/ddl.sql:97`, `:214`): `FOREIGN KEY (epic, story) REFERENCES stories(epic, id)`; the CHECK `story IS NULL OR epic IS NOT NULL` is in the same table. FK enforcement is on for every connection (`internal/schema/schema_test.go:282-286` asserts `PRAGMA foreign_keys` = 1; `internal/verify/verify_test.go:81` notes a bare `sql.Open` leaves it OFF, so the schema DSN turns it on). SQLite composite FK, default MATCH SIMPLE: any NULL column satisfies it; two non-NULL columns must match a `stories(epic, id)` row.
- Repository principles: `.claude/CLAUDE.md` "Decision forks" — prefer the most general contract; "facing an ambiguous corpus, refuse and ask the author rather than guess"; a fork dissolves when other options are contradicted by code, ADR or ruling. `docs/decisions/` holds ADRs 0001-0004 only (containment, governance, review tier); none touches `edit`. R5 outcome (`docs/research/2026-09-16-r5-critic-round-outcome.md`) and the pack index `2026-09-07-schema-bump-amendment-pack.md` contain no statement on moving an epic under a story or on `--story`+`--detach` (grep for detach/epic-alone returned nothing in either; I read them by grep, not in full).

## R1 — `--epic B` alone over a stored story (epic A)
Options and what SQLite does:
1. Refuse `usage` (current). Row unchanged; the message names the two working spellings. Cost: one extra command for the caller.
2. Silently clear the story (log `story: S1→`). The spec says clearing the story alone "has no flag in v0" and design point 2 says it "is not offered here"; this option would offer it as a side effect of another flag. Contradicted by ratified text.
3. Keep the story, let the FK decide. If epic B has no story `S1`: FK constraint error at UPDATE (a storage-level error class, not a `usage` refusal; unclear exit code). If B holds an `S1` (story ids are epic-scoped, so a clash is ordinary): the UPDATE succeeds and the task is silently attributed to another epic's story of the same number — the exact "unresolvable/wrong reference" the column exists to end (proposal `:44-46`). Data-integrity loss; violates refuse-rather-than-guess.
4. Something else: accept `--epic B` and default the story to NULL only when the caller passes an explicit flag — this is what `--epic B --story SID` already does (`editHomeSet`, `:514-518`: story is written when the epic moves under it).

Verdict: SURVIVES, narrowly. Options 2 and 3 are contradicted by ratified text/SQL behaviour, and design point 2 ("re-homing travels `--epic SLUG --story SID`") points to option 1 — but that sentence sits in the proposal's rationale and never reached the spec, and the refusal is a new observable behaviour (an edit that was legal in v2 — `--epic` alone on a task — now refuses for some rows). CLAUDE.md non-negotiable 1 wants the deviation in an inline-delta proposal before the code merges; TC-TASK-209 already cites `spec:§6.2` as silent. So behaviour is settled (refuse); the gap is that the spec does not say so.

## R2 — `--story` with `--detach`
Options:
1. Refuse `usage` (current).
2. Let `--detach` win, ignore `--story`: silent drop of a given flag, which the spec row (`each-edit-branch-refuses-the-flags-it-does-not-read`, `:3112`) exists to end.
3. Let `--story` win / keep the story while clearing the epic: violates the CHECK (story NOT NULL, epic NULL) and is rejected by SQLite regardless.
4. Apply both in order (clear then set): impossible under the CHECK.

Verdict: DISSOLVES — forced by text already ratified. The spec row already says `--story SID` "refuses (`usage`, exit 1) when the row has no epic and none is supplied in the same command"; `--detach` leaves the row with no epic and `--epic` cannot accompany it, so `--story` then has no epic — the stated `usage` refusal. The CHECK at `ddl.sql` confirms no other outcome is storable, and options 2 is excluded by the spec's own no-silent-drop rule. Only the message wording is the code's; the refusal class and exit code are the spec's. (An R2-only proposal would be belt and braces, not needed.)

## Recommendation
- R2: no proposal; pin it with a test row if the suite lacks one (TC-TASK-206..209 do not name it; I did not open the txtar files).
- R1: keep the refusal and add one spec sentence to the `edit` row via a change proposal (new directory under `openspec/changes/`, one `proposal.md`, size class per `openspec/README.md`) before B1's migrating commit. Reasons: refusing is the only reading that neither guesses nor leaks cross-epic attribution; the proposal is tiny, reuses ratified design point 2 and can cite `docs/v0-test-design.md:2489`. Alternative if the owner would rather not open a proposal: drop the screen (option 3 behaviour) — not recommended, it makes the silent re-attribution reachable.

Minimal edit. Before anchor (HEAD, `docs/v0-spec.md:3112`, within the edit row; verify with `git show HEAD:docs/v0-spec.md | grep -n`):
`**`--detach` clears the story with the epic** (amendment `tasks-carry-their-story`) — a story id outliving its epic is the unresolvable reference the column exists to end — and clearing the story alone has no flag in v0.`
After (append):
`... no flag in v0. Consequently `--epic SLUG` alone on a task that carries a story whose epic differs from SLUG is a verb-body `usage` refusal (exit 1, row unchanged) naming `--epic SLUG --story SID` (re-home the pair) and `--detach` (clear both), because the stored story id is scoped to the old epic and keeping it would either fail the `(epic, story)` foreign key or attribute the task to an unrelated story of the same number in the new epic; `--story` together with `--detach` is the same `usage` refusal, the row having no epic left to scope the story by.`
Also the same sentence would belong in §6.2's counterpart (proposal `:313` mirror) if the spec repeats the flag text there; I did not check every mirror (`:1122`, `:1779`, `:2322`).

## Not verified
- Whether the HEAD spec Before text at `:3112` is byte-identical to what I quoted (I copied from the working-tree grep; `git status` showed the spec unmodified, so it should match).
- Runtime behaviour: I did not execute the binary or SQLite; FK semantics (MATCH SIMPLE, constraint-error exit code) are from SQLite's documented behaviour plus the code/tests cited, not from a run.
- The txtar tests and §6.1's general mutual-exclusion text in full; R5 and pack docs only by grep.
- Whether exit code for a raw FK error is mapped to a named class in the verb layer.

Noticed, out of scope: the test-design revision paragraph (`:1406`) records R1 as "a reading #344 records" without any tracker proposal reference.
