# The schema-review S2 amendment pack: order, shared migration and open questions

Date: 2026-09-07. Filed on `epic schema-review` story **S2** ("Amendment
pack for the schema-version bump: the ten candidate items of
`docs/research/2026-09-05-schema-column-usage.md` section 4 put to the
owner in one sitting … then one openspec proposal per accepted item riding
the next schema version") and task **#292**, whose worklog now reads "All
ten items are now ruled" after eight rulings recorded there 2026-09-07.

Counts below are as of dump `192fd901f5a2` (`git log -1 --format=%H --
.selftracked/dump.sql`, which equals HEAD at drafting) — except section 1's
**bytes** column, which `wc -c` measured at commit `f3c25b8` (first at
`65eda00`). Method: read-only —
`selftracked show 292`/`epic show schema-review` (read verbs only),
`wc -c`/`grep`/`python3` over the eight `openspec/changes/` proposals and
the repository, and `git log` for the dump anchor. No `sqlite3`, no write
verb beyond `show` was run.

## 1. The pack

| # | proposal directory | item(s) of #292 | class | bytes | rides bump | what it changes |
|---|---|---|---|---|---|---|
| 1 | `tasks-carry-their-story` | 1 | full | 16368 | yes | adds `tasks.story`, lifts §11.2/§17's task↔story deferral |
| 2 | `criteria-carry-their-commits` | 9 | full | 14319 | yes | adds `epic_criteria.commits` |
| 3 | `link-carries-a-note` | 3 | full | 15059 | no | wires the three specified-but-unwritable `note` columns via `--note` |
| 4 | `show-prints-the-gate-and-the-block` | 2 | full | 12644 | no | `show`/`epic show` print `gate`, `review`, `blocked` |
| 5 | `stories-link-their-artifacts` | 4 (schema half) | full | 11502 | yes | drops `consumes`/`produces`, adds `story_artifacts` |
| 6 | `link-and-show-take-a-story-reference` | 4 (verb half) | full | 14773 | no (depends on 5) | `link`/`unlink`/`show` accept a story reference |
| 7 | `r13-watches-the-standalone-task` | 7 | full | 16303 | no | narrows R13 to homeless *standalone* tasks; `create --home` |
| 8 | `the-contract-says-when-a-link-is-made` | 5+6 | full | 8000 | no | contract/skill/help state when `depends` and `DUPLICATE` apply |

All eight are drafted **full** (`openspec/README.md`'s 16 KB cap; #1 is the
closest, 16 bytes under it) even where an item's own ruling or the prior
options research called it *light* — every applying commit here touches
code or tests, which the README's misclass rule redirects to full.

## 2. Application order and why

The pack applies strictly 1→8. Six proposals (1–5, 7) share spans of
`docs/v0-spec.md:13`/`:1763` (the revision history) and chain through it in
that order; three named collisions are quoted, not paraphrased, by the
proposals themselves:

- **The `create` row's signature** (`docs/v0-spec.md:2949`) — proposal 1's
  Edit 4 After, `` `create … [--epic SLUG] [--story SID] [--label]
  [--json]` ``, is verbatim proposal 7's Edit 3 Before (confirmed by direct
  comparison of the two files).
- **The `link`/`show` §6.2 rows and `PROMPT.md`'s catalogue lines** —
  proposal 3's After for the `link` signature and its `PROMPT.md:225` line
  are quoted as Before by proposal 6's Edits 5 and 8(a); proposal 4's Edit
  1b (the landed-spellings clause, quoted as proposal 1 leaves it) is
  re-quoted by proposal 6's Edit 4 as it drops `consumes`/`produces` from
  it; proposal 1's Edits 5, 6 and 8(c) (the `edit` row and the `edit`
  catalogue line) are quoted as Before by proposal 6's Edits 1, 2(a) and 7,
  while its Edit 8(b) (the `create` catalogue line) is quoted by proposal
  7's Edit 5.
- **The `ddl.sql` home comment** — proposal 5's Edit 2 appends the
  story-artifact sentences and leaves the R13 clause reading "tasks with no
  home, and reads task homes only"; proposal 7's Edit 2 Before is exactly
  that trailing clause (confirmed by direct comparison), and its After is
  the only place that narrows R13's predicate.
- **The revision-history anchor** (`docs/v0-spec.md:13`/`:1763`) — touched
  by proposals 1, 2, 3, 4, 5 and 7 in that sequence; proposal 6 adds no
  entry of its own (its half is covered by proposal 5's Edit 4) and
  proposal 8 makes no spec revision at all.

A script-driven simulation on 2026-09-07 extracted every fenced
`Before`/`After` pair from the eight proposals (`Before`/`After` marker
lines paired 1:1 per file) and confirmed **61 pairs** at that date (68 at
commit `df807f3`, counted as the lines opening a `Before` block);
spot-checking the
first-in-pack Befores against the current working tree and the collision
points above against their predecessors' Afters found **0 failures** —
proposal 1's Edit 1 Before is byte-identical to `internal/schema/ddl.sql`
today, and both chains above match verbatim.

Three edits are lists of test-design rows rather than fenced Before/After
text, and are excluded from the 61: proposal 4's Edit 4 (new `TC-OBS` rows
appended after `docs/v0-test-design.md` §8.2's last row — ids assigned at
apply time, not quotable in advance), proposal 7's Edit 8 (existing rows
amended in place plus new cases, same reason), and proposal 8's Edit 4
("the same three spans" — it points at its own Edits 1–3 applied verbatim
to `internal/scaffold/templates/PROMPT.md`, and at a regenerated golden
that must come out byte-identical to `PROMPT.md`, not at separate text).

## 3. The shared migration

Proposals 1, 2 and 5 add columns or tables and ride one bump of
`internal/schema/schema.go:28` (`Version = 2` today) to 3 through one
transform `T_2`, coordinated by the pack rather than defined by any single
proposal:

- `tasks.story` — added `NULL` everywhere, no backfill from the 73 prose
  references (unverifiable provenance; `edit --story` is a separate,
  task-tracked follow-up).
- `epic_criteria.commits` — added empty on all 39 rows, no backfill from
  the 19 prose-embedded shas.
- `story_artifacts` — created empty; the 27 non-empty `consumes`/`produces`
  values are carried as unparsed text into the story's `dod` ("inputs: …
  outputs: …"), never turned into links.

The constant edit itself — `internal/schema/schema.go:28` and its `stampSQL`
literal at `:40`, from 2 to 3 — is no proposal's own: it lands once, with
proposal 5 (`stories-link-their-artifacts`, the last of the three), so
proposals 1 and 2 add their columns and their `T_2` obligations without
moving the constant. `T_2` is then automatic and forward-only: the first
invocation of any verb — a read verb included — by a binary carrying
version 3 migrates the tracker in place, there being no `migrate` command
and no way to decline (`docs/v0-spec.md:3613`, `:3629-3630`, `:3656-3657`,
`:3679`), so the three consequences above are taken at that moment.

Proposals 3, 4, 6, 7 and 8 ride no version; 3, 4 and 8 land before the bump
(each says so in its own Status), while 6 wires the `story_artifacts` table
5 adds and 7 chains its `role='home'` comment edit from 5's Edit 2, so both
land after 5 — and so after the bump.

## 4. Items with no proposal

- **Item 10** (five event types never written: `unlink`, `archive`,
  `unarchive`, `paths`, `gate-skip`) — kept as unexercised, not dead. Each
  has a writing verb: `evUnlink`/`evArchive`/`evUnarchive`
  (`internal/verb/artifacts.go:24-26`, the `link archive`/`unarchive` door),
  `evPaths` (`internal/verb/dict.go:24`, `paths set`), and `gate-skip`
  (`internal/verb/gate_test.go:74-177`, load's marker event).
  `docs/research/2026-09-05-schema-column-usage.md:272-274` grounds it; no
  change is proposed.
- **Item 8** (the `(class, scope)` composite key) — no schema change; the
  owner's condition (tell an adopter how to recognise a multi-subproject
  repository) is met by task **#301**, done: README's "Repositories with
  several subprojects" subsection (`README.md:132-163`), whose worklog note
  cross-checked the plugin epic's six `adopt.*` keys as unrelated
  (installation choices, not dictionary scoping).

## 5. Questions for the owner at ratification

*Answered 2026-09-08 (owner ruling, by meaning; the workings are the
session's research, not republished): (a) full — the code obligations
exclude light under `openspec/README.md`'s misclass rule; (b) the
dissolved-fork finding stands as the ruling on item 7, to be re-examined
under task #297 of epic `prior-alignment` once the priors are measured;
(c) within the ruling — a note column that stays must be readable;
(d) satisfies the ruling, which named the column and no reverse column.
The pack is ratified as drafted; each proposal's Status and Ratification
sections record it. Two mechanical corrections landed with the
ratification: the revision-history blocks name no number (`rev: next
free`, per `openspec/README.md` "Revision number") and two command
examples spell `strk`.*


- **(a) Proposal 8's size class.** Ruling on items 5+6 called the change
  *light*; the proposal's own Status redeclares it *full* under
  `openspec/README.md`'s misclass rule (the scaffold template, its golden
  and the `rel`/`set-status` help strings are code and tests) and states
  "the owner is asked to confirm the class at ratification, the sizing
  being the one part of the ruling this proposal does not follow."
- **(b) Proposal 7 narrows R13's predicate.** Item 7's ruling called this
  "settled by the data and need[ing] no ruling," delegating the choice
  between two named repairs to implementation judgment; the proposal
  builds its narrowing on the third option (b5) that
  `docs/research/2026-09-07-r13-home-role-options.md` §7 found "the fork
  **dissolves**" over. Confirm that a dissolved-fork finding stands in for
  the ruling proposal 7 otherwise lacks.
- **(c) Proposal 3 changes `show`'s output.** Item 3's ruling accepted "a
  `--note` flag on the artifact link verbs; the three note columns stay,"
  naming no output change; proposal 3's own Status says its Edit 3 "touches
  `show`'s output contract in §6.2's verb table," which is what its class
  redeclaration rests on. Confirm the output change is within the ruling's
  scope.
- **(d) Proposal 1's blocked-question link has no back-pointer.** Item 1's
  ruling accepted the schematic task↔story blocked-question link "wider
  than the recommendation"; proposal 1 realises it through `tasks.story`
  plus a contract convention in Edit 8, adding no reverse column on
  `stories`. Confirm a column-plus-convention reading satisfies the ruling.

## 6. What happens after ratification

The postponed FULL critic round runs first — round R5, task **#307**
under umbrella #277 (`docs/research/2026-09-08-critic-round-plan.md`);
every proposal's own Status names review tier FULL. Application then follows §2's order,
`make gates` between each, the shared bump (§3) landing with proposal 5.
