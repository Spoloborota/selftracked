# Change: `show` prints the gate, the review and the block

Target: `docs/v0-spec.md` §6.2 (the `show` row and the `epic` row's `epic
show` sentence) plus the revision history. Applying it also touches
`internal/verb/tasks.go`, `internal/verb/epics.go`, their tests and
`docs/v0-test-design.md` (see **Code obligations** and **Status**). No
schema change: every column it reads exists today.

## Rationale

Three columns the tracker writes on every story close have no reader at
all. `story done` **requires** `--gate`
(`internal/verb/stories.go:390-397`, the door refusing a blank one) and
71 of 132 `worklog` rows carry a gate value, yet no verb surfaces it — the
evidence pointer this project's own convention leans on ("a worklog
`gate` or `review` entry cites the file that holds the evidence") is
reachable only through raw SQL against `.selftracked/db.sqlite`, which
§11.2 tells agents not to run
(`docs/research/2026-09-05-schema-column-usage.md:214-217`, divergence 5;
counts as of dump `5b0689593e7a`). `stories.blocked` is in the same
state: §11.2 states that one PO question shows up in **three**
status-bearing columns kept in step by the verbs
(`docs/v0-spec.md:4606-4607`), of which two are readable — the question
task's `IN-REVIEW` status and the `BLOCKED-ON-OWNER` worklog episode —
while the reason text itself, the only one of the three that says *what*
the owner was asked, is write-only
(`docs/research/2026-09-05-schema-column-usage.md:218-219`, divergence 6).

This is the same defect the amendment `show-surfaces-what-the-row-stores`
already fixed for `dod`, `consumes` and `produces`, and it is fixed the
same way: `show` renders one entity on explicit request and is where a
stored value is fetched per entity, so the fields print there, unclipped
and only when non-empty. No column, CHECK or write door changes; the read
side stops discarding what it already selects from.

Owner ruling, `strk show 292` (2026-09-07, recorded by meaning):
items 2, 7 and 10 of the schema-review are **settled by the data and need
no ruling**. The sequencing ruling is #302 (owner order, 2026-09-07,
recorded by meaning): the verb-level fixes for the settled items travel
as **their own proposals, landable before the schema-version bump**. This
proposal therefore rides **no** schema version: `internal/schema/schema.go:28`
stays at `Version = 2`, and it is independent of the pack's shared
migration `T_2` to version 3.

Why it is **full** and not light: the applying commit touches code and
tests, which `openspec/README.md`'s size rule calls a misclass for a
light proposal, and the delta changes an output contract §6.2 states.

## Inline delta

Every `Before` block was checked **unique** in `docs/v0-spec.md` with
`grep -F -c` (1 hit each). Edit 1's span is not touched by
`link-carries-a-note`, whose own Edit 3 rewrites the clause ending
`ordered class → scope → relpath` earlier in the same row.

### Edit 1 — `docs/v0-spec.md:2950` — the `show` row's story clause

Before:

```
stories show episodes (amendment `show-verbs-print-linked-artifacts`).
```

After:

```
stories show episodes (amendment `show-verbs-print-linked-artifacts`); each episode line carries its `worklog.gate` and `worklog.review` values, each **when non-empty**, as ` gate: <value>` and ` review: <value>` appended after the note in that order, and in `--json` as the `gate` and `review` keys of the episode object, absent when empty (amendment `show-prints-the-gate-and-the-block`). A story reference also prints `blocked` **when non-empty**, on the same terms and in the same place as the story fields below — the reason text is the only one of the three status-bearing columns §11.2 pairs that says *what* the owner was asked, and it was readable in none of them.
```

### Edit 1b — `docs/v0-spec.md:2950` — the `show` row's landed spellings

The same row states the landed shapes of the conditional fields; `blocked`
is a fourth story field and a further JSON key, so the count and the
enumeration move with it.

Before (after `tasks-carry-their-story`, whose Edit 7b leaves this clause
reading `the five JSON keys are …`):

```
the story fields are three `  LABEL: VALUE` lines labelled with their own column names, in the schema's column order, **above** the episode list; the five JSON keys are `dup_of`, `story`, `dod`, `consumes`, `produces`, and
```

After:

```
the story fields are four `  LABEL: VALUE` lines labelled with their own column names, in the schema's column order, **above** the episode list; the six JSON keys are `dup_of`, `story`, `dod`, `consumes`, `produces`, `blocked`, and
```

### Edit 1c — `docs/v0-spec.md:2950` — the same cell's count sentence

The cell's count sentence stands a few sentences earlier and counts the
same conditional fields, so it moves with them: a landing that changed the
enumeration alone would leave one cell contradicting itself.

Before (after `tasks-carry-their-story` Edit 7b(c), which makes the count
five; unique — the copy at `:503` reads `bound sits on`):

```
None of the five is clipped — §11.1's render bound governs
```

After:

```
None of the six is clipped — §11.1's render bound governs
```

### Edit 2 — `docs/v0-spec.md:2959` — the `epic` row's closing sentence

Before:

```
`epic list` does **not**, a listing naming entities while the detail lives on a show verb.
```

After:

```
`epic list` does **not**, a listing naming entities while the detail lives on a show verb. `epic show`'s `worklog` and `stories` sections carry the same two additions as `show`'s (amendment `show-prints-the-gate-and-the-block`): a `worklog:` line gains ` gate: <value>` and ` review: <value>` when non-empty, and a `stories:` line gains ` blocked: <value>` when non-empty. The two verbs read the same rows and must not disagree about which of them are legible; the section's composed line is what `--json` carries there, that arm being an array of strings.
```

### Edit 3 — `docs/v0-spec.md:13` and `:1763` — the revision history

The status line reads `Status: **DRAFT, revision 3.141 — for owner
review.**` and the running paragraph ends `epic \`stabilization\`) (rev
3.141) → this revision.` The applier bumps the number by **one** and
takes the **next free** revision rather than the literal below, writing
the same number in both places.

Before (the paragraph's tail; this anchor is the whole Before and is unique
in the file):

```
→ this revision.
```

After (the applier takes the **next free** revision number and writes it in
place of `3.142` here and at line 13):

```
→ `show` prints the gate, the review and
the block: `worklog.gate`, `worklog.review` and `stories.blocked` were
written on every story close and read by nothing, so the evidence pointer
the gate exists to carry, and the text of the question a BLOCKED story is
waiting on, were reachable only by raw SQL against the private database —
the one read §11.2 tells agents not to make. `show` and `epic show` now
render all three, each when non-empty, on the terms
`show-surfaces-what-the-row-stores` set for a story's stored fields
(`show-prints-the-gate-and-the-block`, §6.2; task **#292**, epic
`schema-review`) (rev: next free) → this revision.
```

### Edit 4 — `docs/v0-test-design.md` §8.2, new `TC-OBS` rows

§8.2 (`docs/v0-test-design.md:3942`) is where the `show` and `epic show`
cases live; the rows are appended after that section's last row, one row
per case (§1's rule). The maximum id in the document at drafting is
**`TC-OBS-164`**, so the first free id is `TC-OBS-165`; ids need not be
contiguous but must not repeat, and the applier takes the next free ids
at apply time rather than these literals. Four cases:

1. `show <story-ref>` on a story whose newest episode carries both a gate
   and a review → both suffixes print, in the stated order, after the
   note; the `--json` episode object carries both keys.
2. The same verb on an episode with a gate and **no** review → ` gate: …`
   prints, no ` review: ` token appears anywhere in the line, and the
   `review` key is absent from the JSON object — the absent case being
   what distinguishes this from an unconditional field.
3. `show <story-ref>` on a BLOCKED story → the `blocked` line prints with
   the full reason text, unclipped, above the episode list; on a story
   whose `blocked` is empty no such line and no such key.
4. `epic show` over the same fixture → the `worklog:` lines carry the two
   suffixes and the `stories:` line of the BLOCKED story carries
   ` blocked: <reason>`, the two verbs agreeing on the same rows.

§13's traceability block then changes by exactly these **deltas** —
document revision line and every `As of revision N` +1 with the apply
date, total cases +4, `contract` +4, the `TC-OBS` prefix row +4, every
other prefix and category unchanged. Every figure is recomputed by
`scripts/check-test-design.py`, **never by hand**. That document's own
convention also requires a revision-history paragraph for the new
revision.

### Code obligations

Recorded so the implementation task does not re-derive them; **not**
authorized until ratification, and no Go is written here.

- `internal/verb/tasks_show.go:250-256` — the `storyEpisode` struct gains
  `Gate` and `Review` string fields, both `json:",omitempty"` like
  `Commits` and `Note`, so an empty value carries no key.
- `internal/verb/tasks_show.go:263-266` — `storyEpisodes`'s `SELECT seq, date,
  state, commits, note FROM worklog …` gains `gate` and `review`, with
  the matching `Scan` targets.
- `internal/verb/tasks_show.go:207-211` — `showStory`'s `SELECT title, status,
  dod, consumes, produces FROM stories …` gains `blocked`.
- `internal/verb/tasks_show.go:293-302` — `storyFields` gains `blocked` as a
  fourth pair, **after** `produces`: the schema's own column order
  (`internal/schema/ddl.sql`, the `stories` table), which is the order
  `show-surfaces-what-the-row-stores` fixed for these lines. It inherits
  that function's two properties unchanged — printed only when non-empty,
  and unclipped — so no printing code in `showStory` changes and the
  fields stay above the episode list.
- `internal/verb/tasks_show.go:239-242` — the episode print gains the two
  suffixes, each emitted only when its value is non-empty, both passed
  through `textrules.EscapeInvisible` exactly as `Commits` and `Note` are
  (§11.1's escape rule names `show` among its sinks).
- `internal/verb/epics.go:336-337` — `epicShowFull`'s `secWorklog`
  section query composes its line in SQL; the two values are appended
  there under the same when-non-empty condition, and the `stories`
  section query at `:327` appends ` blocked: ' || blocked` for a
  non-empty `blocked`. The composed string is escaped once at the print
  site (`internal/verb/epics.go:374`), which already covers it.
- Tests: one e2e `.txtar` fixture under `test/e2e/testdata/` and no unit
  test — `TC-OBS-167-show-prints-the-gate-and-the-block.txtar`, named for
  its lead `TC-OBS` id and carrying all four cases, mirroring the fixtures
  `show-surfaces-what-the-row-stores` landed. Each new case must **fail**
  on the pre-fix tree — a test green before the change pins nothing.
- Gates to re-run after applying: `make build`, `make vet`, `make test`,
  `make lint`, `make check-test-design`, `make check-doc-links`,
  `make test-e2e`; `make gates` is the superset a stage close needs.

## Status

Drafted 2026-09-07; size class **full** (under the 16,384-byte
cap); review tier: FULL (schema object) — round held:
`docs/research/2026-09-16-r5-critic-round-outcome.md`.

Pack order: 4 of 8, applied after `link-carries-a-note`. Edit 1b's Before is
the landed-spellings clause as `tasks-carry-their-story` (pack order 1)
leaves it; `link-and-show-take-a-story-reference` (pack order 6) then
re-quotes Edit 1b's After when it drops `consumes`/`produces` from the same
clause.

The item's ruling calls it a verb-level fix needing no schema change, and
it is drafted at **full** because `openspec/README.md`'s rule is
explicit: a light proposal whose applying commit touches code or tests
was misclassed. This proposal rides **no** schema version — it is
landable before the bump, per #302 — and `internal/schema/schema.go:28`
stays at `Version = 2`; the pack's schema-touching proposals ride the
bump to 3 through the shared migration `T_2`, coordinated by the pack
index, and this one is independent of it.

**ACCEPTED 2026-09-08; applied** (spec 3.152). Corrected by R5
on 2026-09-16 under that ratification. Corrected by round #397 on
2026-10-01 under the same ratification: the Tests obligation names the one
e2e fixture that landed and no unit test.

## Ratification

Owner ruling 2026-09-08, by meaning: ratified as drafted, in pack order.
