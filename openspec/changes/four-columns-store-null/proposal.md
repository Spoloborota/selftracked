# Change: four columns store NULL, and §5 names no schema version

Target: `docs/v0-spec.md` §5 (the opening paragraph), §8.1 (the NULL
clause) and the revision history. Applying it also corrects one code
comment and one test-design row that restate the same fact (see **Code
obligations**). No schema object, no verb and no rule changes.

Line numbers cited from `docs/v0-spec.md` are those before this change.

## Rationale

Schema version 3 added `tasks.story`, declared without `NOT NULL` and
commented "NULL = unattributed" (`internal/schema/ddl.sql:86-87`). Two
sentences of the specification still count three NULL-storing columns:
§5's opening paragraph, "No column ever **stores** NULL except
`tasks.dup_of`, `tasks.epic` and `worklog.corrects`"
(`docs/v0-spec.md:2200-2201`), and §8.1's serializer clause, "NULL emitted
only for `tasks.dup_of`, `tasks.epic` and `worklog.corrects` — the three
columns §5 permits to store it" (`:3468-3469`). The second is a statement
about the dump, and this repository's own dump contradicts it on every
task row that carries no story. The amendment that added the column,
`tasks-carry-their-story`, does not mention either sentence; they were
missed, not decided
(`docs/research/2026-10-01-three-risks-after-345-validated.md`, Risk 2).

`tasks.story` is the only omission: the DDL's other columns declared
without `NOT NULL` are the three already listed and the `INTEGER PRIMARY
KEY` rowid aliases the paragraph's own parenthesis sets aside. No check
depended on the stale count — R17 reads the DDL, not the prose, and treats
a NULL `tasks.story` as it treats a NULL `tasks.epic`.

The same paragraph opens "Schema v1." (`docs/v0-spec.md:2199`), unedited
since the specification's first commit while the schema moved to version 2
and to version 3. A number written there goes stale at every bump and no
bump's amendment has remembered it; the sentence now says where the
version is stated instead of restating it.

## Inline delta

Every `Before` block is one hit in `docs/v0-spec.md` (`grep -F -c`).

### Edit 1 — `docs/v0-spec.md:2199-2202` — §5's opening paragraph

Before:

```
Schema v1. All tables `STRICT`; text columns `NOT NULL DEFAULT ''` unless
stated. No column ever **stores** NULL except `tasks.dup_of`, `tasks.epic`
and `worklog.corrects`, where absence is the meaning: no duplicate, no epic,
no row being corrected. (Columns declared `INTEGER PRIMARY KEY` accept NULL
```

After:

```
The schema at its current version, whose number is the `schema_version`
row of `meta` and the header of every dump (§8.1) — this section restates
no number, which would go stale at the next bump. All tables `STRICT`;
text columns `NOT NULL DEFAULT ''` unless stated. No column ever
**stores** NULL except `tasks.dup_of`, `tasks.epic`, `tasks.story` and
`worklog.corrects`, where absence is the meaning: no duplicate, no epic,
no story, no row being corrected (amendment `four-columns-store-null`:
`tasks.story` joined the list with schema version 3, and the list had not
followed). (Columns declared `INTEGER PRIMARY KEY` accept NULL
```

### Edit 2 — `docs/v0-spec.md:3468-3469` — §8.1's NULL clause

Before:

```
emitted only for `tasks.dup_of`,
`tasks.epic` and `worklog.corrects` — the three columns §5 permits to store
```

After:

```
emitted only for `tasks.dup_of`,
`tasks.epic`, `tasks.story` and `worklog.corrects` — the four columns §5 permits to store
```

### Edit 3 — `docs/v0-spec.md:13` and the revision history

The applier takes the **next free** revision number and writes it in the
status line and in place of "next free" below.

Before (unique in the file):

```
→ this revision.
```

After:

```
→ four columns store NULL: §5 and §8.1 still counted three,
`tasks.story` having joined them with schema version 3, so §8.1 described
a dump this tracker's own dump contradicted; both now name the four, and
§5's opening no longer restates a schema version number it had carried
unchanged since version 1
(`four-columns-store-null`, §5, §8.1; epic `schema-review`)
(rev: next free) → this revision.
```

### Code obligations

Named, not written.

- `internal/dump/serialize.go` — the comment on `writeLiteral` says the
  bare NULL is one "§5 permits in exactly three columns"; it says four.
- `docs/v0-test-design.md` — `TC-WLOG-29` calls `corrects` "one of the
  three columns in the whole schema permitted to" store NULL; it says
  four. No case is added: no behaviour changes, and the serializer's NULL
  for `tasks.story` is already exercised by every fixture whose task
  carries no story.
- Task #394's note gains the two passages of the entity-state reference
  that restate the count, `docs/v0-entity-state-reference.md:2177` and
  `:4115`.

## Status

Accepted; applied (spec 3.163). Drafted 2026-10-01; size class **full** — the
applying commit touches a code comment, which `openspec/README.md` rules
out of the light class (under the 16,384-byte cap). Review tier per
`.claude/critic-lenses.md` §0: MEDIUM, round replaced by the sweep of rule
(a); class = normative contract text. The code comment is FULL class by
its file; it landed in commit `1f2a8e7` and rides the implementation round
of story S2 — round held:
`docs/research/2026-10-01-397-critic-round-outcome.md`. Corrected by round
#397 on 2026-10-01 under the same ratification: the comment's landing commit
named.

## Ratification

The owner's word of 2026-10-01, recorded in English by meaning: consider
the three named architectural risks for fixing. This is the second of
them. The owner ruled no wording; the rest is the session's own finding:
an independent researcher validated the risk, the session re-checked its
facts, and no option but correcting the two sentences was left standing —
they state a fact about the schema that the schema itself contradicts. An
independent verifier returned ACCEPTABLE on the applied text.
