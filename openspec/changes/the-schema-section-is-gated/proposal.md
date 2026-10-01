# Change: the schema section is gated against the compiled-in DDL

Target: `docs/v0-spec.md` §5 (the trigger block), §16 (a new bullet) and
the revision history. Applying it also adds a gate script, its fixture and
a `Makefile` target, and touches `docs/v0-test-design.md` (see **Code
obligations**). No schema object moves and `internal/schema/ddl.sql` is
not edited.

Line numbers cited from `docs/v0-spec.md` are those before this change.

## Rationale

`internal/schema/ddl.sql` calls itself "Verbatim from the specification's
§5" (`internal/schema/ddl.sql:3`), and nothing holds the two together: the
schema-version-3 pack edited both by hand in several commits, and the
agreement was established by a reviewer diffing them
(`docs/research/2026-09-30-b1-schema-v3-verification.md`). Task **#345**
registers the gate, to land after #344 through a full amendment adding its
§16 bullet — every gate being enumerated there.

Measured at d767dcc
(`docs/research/2026-10-01-345-schema-fence-forks.md`): the texts differ
in well over a hundred comment lines by design — the spec's comments grow
with each amendment, the file's are frozen with its schema version — and,
once `--` comments are removed, agree **line by line**, indentation
included, except for sixteen lines: eight refusal triggers the spec
abbreviates in one comment, "(events: same pair; every other table: a
BEFORE DELETE refusal trigger)" (`docs/v0-spec.md:2578`), and the file
writes out (`internal/schema/ddl.sql:270-285`).

Three choices follow, each researched, attacked by an independent agent
and ruled in that document:

1. **The shorthand is written out.** A gate that tolerated it would need
   either a hand-kept list of the eight names or a shape rule under which
   an unintended refusal trigger in the file passes. The shorthand is also
   a recorded ambiguity: "every other table" read literally reaches `meta`
   and `sqlite_sequence`, which carry no such trigger.
2. **The section is the unit.** The file claims to quote §5, so every SQL
   block of §5 is compared, found by the section heading rather than by
   one lead-in per block.
3. **Lines, not statements.** Since the comment-free texts agree line by
   line, the comparison needs no statement splitter; it is stricter than a
   whitespace-collapsing one, which is what "Do not reformat"
   (`internal/schema/ddl.sql:8`) asks of the text that quotes the file.

Edit 1b corrects, in the comment Edit 1 touches, the list of link tables:
`story_artifacts` (schema version 3) carries no delete trigger either and
`unlink` deletes its rows.

## Inline delta

Every `Before` block is one hit in `docs/v0-spec.md` (`grep -F -c`).

### Edit 1 — `docs/v0-spec.md:2578` — the eight triggers written out

Before:

```
-- (events: same pair; every other table: a BEFORE DELETE refusal trigger)
```

After (the file's lines 270-285, verbatim):

```
CREATE TRIGGER events_no_update BEFORE UPDATE ON events
  BEGIN SELECT RAISE(ABORT,'events is append-only'); END;
CREATE TRIGGER events_no_delete BEFORE DELETE ON events
  BEGIN SELECT RAISE(ABORT,'events is append-only'); END;
CREATE TRIGGER tasks_no_delete BEFORE DELETE ON tasks
  BEGIN SELECT RAISE(ABORT,'tasks: history is moved, never deleted'); END;
CREATE TRIGGER epics_no_delete BEFORE DELETE ON epics
  BEGIN SELECT RAISE(ABORT,'epics: history is moved, never deleted'); END;
CREATE TRIGGER stories_no_delete BEFORE DELETE ON stories
  BEGIN SELECT RAISE(ABORT,'stories: history is moved, never deleted'); END;
CREATE TRIGGER epic_criteria_no_delete BEFORE DELETE ON epic_criteria
  BEGIN SELECT RAISE(ABORT,'epic_criteria: history is moved, never deleted'); END;
CREATE TRIGGER artifacts_no_delete BEFORE DELETE ON artifacts
  BEGIN SELECT RAISE(ABORT,'artifacts: history is moved, never deleted'); END;
CREATE TRIGGER path_dictionary_no_delete BEFORE DELETE ON path_dictionary
  BEGIN SELECT RAISE(ABORT,'path_dictionary: history is moved, never deleted'); END;
```

### Edit 1b — `docs/v0-spec.md:2569` — the link tables named in the comment

Before:

```
-- (task_links, task_artifacts, epic_artifacts) carry no delete trigger:
```

After:

```
-- (task_links, task_artifacts, epic_artifacts, story_artifacts) carry no
-- delete trigger:
```

### Edit 2 — `docs/v0-spec.md:5376` — §16 gains the schema-fence bullet

Before:

```
- Implementation-phase re-verification of research-pass findings before
```

After:

```
- **Schema-fence step** (amendment `the-schema-section-is-gated`; task
  **#345**): `make gates` fails when the SQL §5 quotes differs from
  `internal/schema/ddl.sql`, the file the binary compiles in and every
  dump carries. It runs inside `gates`, this section's standing rule
  applying here as it does above. Four properties are normative. (1) The
  **section is the unit**. The heading line `## 5. Data model` must occur
  in the specification **exactly once**; the section runs from it to the
  next line beginning `## `; every fenced block in the section whose
  opening line is exactly three backticks followed by `sql` is taken, in
  document order, its body being every line strictly between that fence
  and the next closing one — a line of three backticks alone, trailing
  spaces and tabs tolerated on it; a block opened by any other fence line
  is walked to its own closing fence and left out; the bodies are
  concatenated. The file is
  compared **whole**: it claims to be verbatim from §5, so a statement in
  it that §5 does not quote is a difference, not an extra. (2) The
  comparison is **over lines, comments removed, and tolerates nothing
  else**. In each text a `--` comment is dropped from the two dashes to
  the end of its line, in **one left-to-right pass over the whole text
  that tracks single-quoted string literals**, a literal open at a line's
  end continuing on the next — a `--` inside a literal is content, a
  doubled quote inside a literal is an escaped quote, and an apostrophe
  inside a comment opens nothing; trailing whitespace is then trimmed and
  a line left empty is dropped. The lines that remain must be equal, **in
  order and with their indentation**. Comments are the one thing left out
  because they differ by design — the file is frozen with its schema
  version while this section's comments take every amendment's reasons —
  and the step **says on every run** that comments are not compared.
  Line structure is not normalised: the file's header forbids reformatting
  it, and the text that quotes it is held to the same lines. A difference
  names both paths and the first differing line of each, with its line
  number in its own file. (3) The step **fails closed**. An absent
  heading, a heading occurring more than once, a section holding no such
  block, a fence never closed, a string literal never closed and an
  absent file are each a **separate named failure** — never a skip. (4) A
  **red fixture proves it fails**: on a scratch tree it synthesizes under
  its own temporary directory, identity exits 0 and so does a difference
  in comments alone, while a one-character difference in a statement, a
  difference after a `--` inside a string literal, a statement present on
  one side only, two statements exchanged, a changed indentation, a
  string literal never closed, an absent heading, a doubled heading, a
  section with no block, an unclosed fence and a missing file each exit
  non-zero **naming the failure**. The
  recovery direction is fixed by the file's own rule: editing
  `internal/schema/ddl.sql` is a schema version change, so a drift that
  is not one is reconciled in this section. The step reads the current
  version's file only; the frozen per-version copies the migration chain
  loads are history. Like the steps above it this judges *this
  repository's* discipline rather than the tool's behaviour.
- Implementation-phase re-verification of research-pass findings before
```

### Edit 3 — `docs/v0-spec.md:13` and `:1862` — the revision history

The applier takes the **next free** revision number and writes it in the
status line and in place of "next free" below.

Before (unique in the file):

```
→ this revision.
```

After:

```
→ the schema section is gated: nothing held the SQL §5 quotes to
`internal/schema/ddl.sql`, the file that calls itself verbatim from it,
and the two were reconciled by a reviewer's diff. §16 gains a
**schema-fence step** that compares them line by line with comments
removed, and §5 writes out the eight refusal triggers it abbreviated, so
the comparison carries no exception
(`the-schema-section-is-gated`, §5, §16; task **#345**, epic
`schema-review`) (rev: next free) → this revision.
```

### Code obligations

Named, not written; they land in a commit after the spec text.

- `scripts/check-schema-fence.py` — the step, as Edit 2 states it: no
  file written, the not-compared note on every run, exit 0 or 1.
- `scripts/check-schema-fence-fixture.sh` — the red fixture of property
  (4), on a scratch tree of its own.
- `Makefile` — a `check-schema-fence` target running the fixture and then
  the step, added to `gates`; CI runs `make gates`.
- `docs/v0-test-design.md` — one row per property in the section that
  holds the settings-fence rows; `TC-META-42` gains the qualifier that
  the wording it pins against stood in §5 until this amendment. Counts by
  `scripts/check-test-design.py`.
- Task #394's note gains the two register entries of the entity-state
  reference, SS-17 and T-1, that cite the removed shorthand, with their
  narrative at `docs/v0-entity-state-reference.md:2931` and `:3116`.
- The frozen comment at `internal/schema/ddl.sql:265-269` speaks of "the
  specification's shorthand"; it is corrected with the next schema
  version, comments being outside the comparison.

## Status

Accepted; applied (spec 3.162; the gate itself landed in commit
`0c8b7d0`). Drafted 2026-10-01; size class **full** (under
the 16,384-byte cap). Review tier per `.claude/critic-lenses.md` §0: the
spec text is normative contract text — MEDIUM, round replaced by the sweep
of rule (a); the script, the fixture and the `Makefile` target are FULL
class and ride the implementation round of story S2 — round held:
`docs/research/2026-10-01-397-critic-round-outcome.md`.
Corrected by round #397 on 2026-10-01 under the same
ratification: the gate's landing commit named.

## Ratification

The owner's word of 2026-09-24 registered task #345, recorded in English
by meaning: a gate comparing the schema section's SQL with the compiled-in
DDL, as a normalised statement comparison with a fixture pair like the
other fence gates, landing after #344 through a full amendment that adds
its §16 bullet. The owner's word of 2026-10-01, by meaning: proceed by the
plan, research contested forks yourself and bring to the owner only a
genuine trade-off of values. The three forks were researched, each
recommendation attacked by an independent agent, and the session ruled on
the result; none was a trade-off of values. One ruling narrows the
registered wording: the comparison is over lines, a stricter form of the
"normalised statement comparison" the task names.
