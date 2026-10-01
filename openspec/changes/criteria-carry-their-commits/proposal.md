# Change: criteria carry their commits

Target: `docs/v0-spec.md` §5.4 (the `epic_criteria` DDL mirror), §6.2 (the
`criteria` verb row), §14 (the privacy list) and the revision history;
`internal/schema/ddl.sql`;
`PROMPT.md` and its template mirror
`internal/scaffold/templates/PROMPT.md`. Applying it also touches
`internal/verb/criteria.go`, `internal/verb/epics.go`, the dump/loader
column lists and the migration package (see **Code obligations** and
**Status**).

## Rationale

An epic's acceptance record says *that* a criterion was met and, in prose,
*why*; it has nowhere to say **which commits prove it**. Agents already
write the fact anyway — 19 of 39 `epic_criteria.evidence` cells embed a
sha-shaped token as prose
(`docs/research/2026-09-05-schema-column-usage.md:268-271`, re-derived
unchanged at HEAD in `docs/research/2026-09-06-schema-items-1-3-9.md:263-268`;
the table stands at **43 rows as of dump `5b0689593e7a`**, the number
`grep -c '^INSERT INTO epic_criteria ' .selftracked/dump.sql` prints at
that anchor). Prose is the
wrong home for it: no reader, rule or gate can find it, and the same fact
one table over is a typed column.

That column is the design this change copies rather than invents.
`worklog.commits` (`internal/schema/ddl.sql:140`, mirrored at
`docs/v0-spec.md:2304`) is `TEXT NOT NULL DEFAULT ''` carrying
`'<sha>..<sha>' | '<sha>' | 'legacy: <why>'`, and both of its write doors
run one grammar-only gate, `checkCommitsShape`
(`internal/verb/import_dates.go:145-153`, called at
`internal/verb/stories.go:415` and `internal/verb/worklog.go:56`), under
the amendment `worklog-commits-shape-is-gated`. `epic_criteria` has the
same `(epic, seq)` composite key and the same `STRICT, WITHOUT ROWID`
shape, so this is applying an existing convention to a second table, not a
second provenance mechanism
(`docs/research/2026-09-06-schema-items-1-3-9.md:303-309`).

The research also corrects the record on **why** the item was open. The
schema inventory filed it as "riding along" §17's snapshot-anchor doc-lint
deferral; those are different facts — §17's anchor is a SHA-256 of
`dump.sql`'s historical content used to date a *document's* numeric claims,
while these tokens are commit hashes proving code landed
(`docs/research/2026-09-06-schema-items-1-3-9.md:283-297`). Item 9
therefore depends on nothing in §17 and is not deferred by it.

**Owner's ruling (#292, 2026-09-07), recorded by meaning:** accepted as
recommended — `epic_criteria` gains a `commits` column mirroring
`worklog.commits` exactly, same three forms and the same write-time shape
gate, reused by reference rather than restated; the "rides along §17"
framing is corrected, the item being independent of the doc-lint anchor
deferral.

**Two consequences the owner is asked to accept.**

1. **No backfill.** The column is added empty by the migration; the
   sha-shaped tokens sitting in `evidence` are **not** parsed out. Prose is
   not parsed anywhere in this system — a token that looks like a sha in a
   sentence may be a range endpoint, an example, or a quotation, and a
   transform that guessed would write unverifiable provenance into the one
   record an epic was closed on. Rows are filled by a later manual pass
   through `criteria met --commits`, one at a time, by whoever can vouch
   for the citation.
2. **`verify` gains nothing.** R5 keeps reading `worklog.commits` alone;
   the new column is shape-gated at its door and otherwise unread by any
   rule. Extending a rule's population is a separate amendment, not a rider
   on a column addition.

## Inline delta

Every `Before` block below was verified **unique** in its file with a
literal count. `docs/v0-spec.md` is edited in six places, three of them
inside the single table row at `:2960`.

### Edit 1 — `docs/v0-spec.md`:2217-2218 — §5.4's DDL mirror gains the column

Before:

```
  evidence TEXT NOT NULL DEFAULT '',
  CHECK (met = 0 OR evidence <> ''),
```

After:

```
  evidence TEXT NOT NULL DEFAULT '',
  commits TEXT NOT NULL DEFAULT '',  -- '<sha>..<sha>' | '<sha>' | 'legacy: <why>' (§5.7's forms)
  CHECK (met = 0 OR evidence <> ''),
```

### Edit 2 — `internal/schema/ddl.sql`:69-70 — the live DDL, same column

Before:

```
  evidence TEXT NOT NULL DEFAULT '',
  CHECK (met = 0 OR evidence <> ''),
```

After:

```
  evidence TEXT NOT NULL DEFAULT '',
  commits TEXT NOT NULL DEFAULT '',  -- '<sha>..<sha>' | '<sha>' | 'legacy: <why>'
  CHECK (met = 0 OR evidence <> ''),
```

The column carries **no CHECK**: the three forms are enforced at the verb
door by `checkCommitsShape`, exactly as `worklog.commits` has no CHECK
either — one gate, one place, and rows arriving through `import` or
`load --force` keep the same latitude they have on the worklog side.

### Edit 3 — `docs/v0-spec.md`:2960 — the `criteria` row's signature cell

Before:

```
`criteria met SLUG SEQ --evidence E`
```

After:

```
`criteria met SLUG SEQ --evidence E [--commits RANGE]`
```

### Edit 4 — `docs/v0-spec.md`:2960 — the `met` sentence states the new flag

Before:

```
`met` is for owner-attested (non-runnable) criteria only.
```

After:

```
`met` is for owner-attested (non-runnable) criteria only. **`--commits` is its optional provenance cell** (amendment `criteria-carry-their-commits`): `epic_criteria.commits` mirrors `worklog.commits` exactly — §5.7's three forms, `'<sha>..<sha>' | '<sha>' | 'legacy: <why>'` — and is **shape-gated at the door by the same grammar-only check the worklog verbs run** (amendment `worklog-commits-shape-is-gated`): a non-empty value matching none of the three forms is a `usage` refusal at exit 1, with no git resolution at write time. The flag is optional, an omitted one leaves the column empty, and an empty value is never a refusal here — `--evidence` remains the required half, because a criterion is attested by a reason and only sometimes by a range. **`criteria check` never writes the column**: it records a verdict its own subprocess produced, and no commit is part of that verdict, so a `check` following a `met` leaves the cited range standing beside the evidence it rewrites. `epic show` and `show epic:SLUG` print `  commits: <value>` under the criterion line **when the column is non-empty** and print nothing when it is empty, the conditional-field convention §6.2's other show surfaces already keep. R5 does **not** read this column: resolution and reachability obligations stay on `worklog.commits`, whose population `verify` walks.
```

### Edit 5 — `docs/v0-spec.md`:2960 — `criteria edit` resets the new column too

Before:

```
**resets `met` to 0 and `evidence` to empty** in the same statement
```

After:

```
**resets `met` to 0, `evidence` to empty and `commits` to empty** in the same statement
```

The sentence's stated reason is unchanged and covers the third column: a
range cited as proof of a criterion as it then read does not survive a
rewrite of the criterion. The success line and the `--json` document of
`criteria edit` do **not** change — `criterion N edited; met and evidence
cleared` names the acceptance state, and `commits` is cleared with it.

### Edit 6 — `PROMPT.md`:240 and its two mirrors — the `criteria` catalogue line

The passage is carried byte-identically by **all three tracked copies** —
`PROMPT.md`, the scaffold source `internal/scaffold/templates/PROMPT.md` and
the scaffold golden `internal/scaffold/testdata/golden/PROMPT.md`. The same
edit reaches all three, the golden by regeneration
(`go test ./internal/scaffold -update-golden`,
`internal/scaffold/scaffold_test.go:22`) rather than by hand, and a
divergence between them is a gate failure, not a choice.

Before:

```
    `criteria met SLUG SEQ --evidence E` · `criteria check SLUG` ·
```

After:

```
    `criteria met SLUG SEQ --evidence E [--commits RANGE]` ·
    `criteria check SLUG` ·
```

### Edit 6b — `PROMPT.md`:404 and its two mirrors — the privacy inventory

The "Privacy & publication" section lists the user-authored fields that may
carry a local path into a published `dump.sql`. The new column belongs on
that list before it can be written: its `'legacy: <why>'` form is free
text, `epic show` prints it, and `dump.sql` publishes it permanently. The
edit reaches all three tracked copies on Edit 6's terms, the golden by
regeneration. The Before is unique in each file.

Before:

```
and user-authored fields (criteria commands, DoD,
```

After:

```
and user-authored fields (criteria commands,
`epic_criteria.commits`'s `legacy:` text, DoD,
```

### Edit 6c — `docs/v0-spec.md:4779` — §14's copy of the privacy inventory

§14 carries the same list, and the column joins it in this landing on Edit
6b's grounds. The Before is unique in the file.

Before:

```
  commands, DoD,
```

After:

```
  commands, `epic_criteria.commits`'s `legacy:` text, DoD,
```

### Edit 7 — `docs/v0-spec.md`:13 and the revision history's tail at `:1763`

The status line reads `Status: **DRAFT, revision 3.141 — for owner
review.**`. The applier bumps it by one and appends the paragraph below;
the number is **the next free revision** at apply time, not fixed here, and
the same number goes in both places. Because this proposal belongs to a
pack of schema amendments that land together, the applier takes its number
in the order the pack index gives.

Before (the paragraph's tail; this anchor is the whole Before and is unique
in the file):

```
→ this revision.
```

After (the applier takes the **next free** revision number and writes it in
place of `3.142` here and at line 13):

```
→ criteria carry their commits: an epic's
acceptance record could name the reason a criterion was met but not the
commits that prove it, so agents wrote sha-shaped tokens into
`epic_criteria.evidence` as prose no reader, rule or gate could find.
`epic_criteria` gains `commits TEXT NOT NULL DEFAULT ''` mirroring
`worklog.commits` — §5.7's three forms under the same grammar-only door
gate — written by `criteria met --commits`, cleared with `met` and
`evidence` by `criteria edit`, never touched by `criteria check`, and
printed by `epic show` when set. The migration adds it empty: the tokens
already embedded in evidence prose are not parsed, a later manual pass
citing them instead. R5's population is unchanged
(`criteria-carry-their-commits`, §5.4, §6.2, §14; task **#292**, epic
`schema-review`) (rev: next free) → this revision.
```

The applier replaces `3.142` in both places with the number taken at line
13.

### Code obligations

Named for the implementation task; **not** authorized until ratification,
and no Go is written in this proposal.

- `internal/verb/criteria.go:115-119` — the `criteria met` verb gains a
  `--commits` string flag beside `--evidence`, calls
  `checkCommitsShape` (`internal/verb/import_dates.go:145`) on it before
  any write, and `criteriaMet` (`:383`) writes the column in its existing
  `UPDATE` at `:407`. The events detail at `:413` appends the cited value,
  bounded per §5.9, only when non-empty.
- `internal/verb/criteria.go:354` — `criteriaEdit`'s `UPDATE` clears
  `commits` alongside `met` and `evidence`; `lookupCriterion` (`:268-272`)
  and `storedCriterion` (`:283-291`) do not carry the column, so the
  `criteria edit` event's cleared-state detail (`clearedNote`, `:302`)
  keeps §6.2's two cleared texts, `(was met; evidence cleared)` and
  `(evidence cleared)`, and names no range.
- `internal/verb/criteria.go:466` — `criteriaCheck` is unchanged and must
  stay unchanged; a regression test pins that a `check` after a
  `met --commits` leaves the column standing.
- `internal/verb/epics.go:328-329` — the criteria section's query selects
  `commits` and renders the conditional line; `show epic:SLUG` shares this
  reader.
- `internal/rules/r17.go:77-79` — the `epic_criteria` text-column list
  gains `{name: "commits"}`, so the new column is bounded and defect-scanned
  like every other text column of the table.
- `internal/dump/serialize.go:58` and `internal/load/parse.go:49` — the
  serialization and loader column lists for the new version gain `commits`
  in last position; `internal/load/steps_v1.go:45` and
  `internal/load/ddl_v1.sql` are historical and stay untouched.
- `internal/schema/schema.go:28` and its `stampSQL` literal at `:40` move
  to **3** through the pack's shared migration, not through this proposal
  alone (see **Status**). The `T_2` transform's obligation for this table
  is a single one: carry every row across with `commits = ''`.
- `docs/v0-test-design.md` — cases for the door gate (each of the three
  forms accepted, a fourth shape refused `usage` at exit 1), the
  `criteria edit` three-column reset, the `criteria check` non-write, the
  conditional `epic show` line, and a v2→v3 migration fixture under
  `test/migration/testdata/` whose expected v3 rows carry the empty column.
  That fixture is the pack's one `v2/{old.sql,expected-v3.sql}` pair,
  completed with the shared migration at proposal 5; this change
  contributes its `epic_criteria` rows and creates neither file.

## Status

Pack order: 2 of 8, applied after `tasks-carry-their-story`. No span this
proposal quotes is touched by that one — `epic_criteria`'s DDL, the
`criteria` row at `docs/v0-spec.md:2960` and the `criteria` catalogue line
of `PROMPT.md` are disjoint from it — so every Before below is the text as
the files carry it today.

Drafted 2026-09-07; size class **full** (under the 16,384-byte
cap) — the applying commit touches code and tests, which `openspec/README.md`
states is a misclass for a light proposal, and the change moves a schema
object besides; review tier: FULL (schema object) — round held:
`docs/research/2026-09-16-r5-critic-round-outcome.md`.

The change **rides the pack's shared bump to schema version 3**: today
`internal/schema/schema.go:28` compiles `Version = 2`, and the schema-review
S2 pack moves it to 3 through one migration `T_2` coordinated by the pack
index, which every schema-touching proposal of the pack joins. This
proposal does not bump the version by itself and must not be applied
outside that migration: its column is one obligation of `T_2`, not a
migration of its own.

**ACCEPTED 2026-09-08; applied** (spec 3.150, schema 3). Corrected by R5
on 2026-09-16 under that ratification. Corrected by round #397 on
2026-10-01 under the same ratification: the `criteriaEdit` obligation
states that the two readers do not carry `commits`.

## Ratification

Owner ruling 2026-09-08, by meaning: ratified as drafted, in pack order.

Item 9 (owner, 2026-09-07, recorded by meaning): accepted as recommended
— `epic_criteria` gains a `commits` column mirroring `worklog.commits`;
the "rides along section 17" framing is corrected, the item being
independent of the doc-lint anchor. Quoted here on the owner's word of
2026-09-24 (#336).
