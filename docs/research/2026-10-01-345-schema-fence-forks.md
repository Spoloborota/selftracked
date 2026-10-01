# Task #345 forks: what the schema-fence gate compares, and how

Date: 2026-10-01 (clock date of the session). Task #345 asks for a gate
that holds the SQL the specification quotes in its schema section to
`internal/schema/ddl.sql` — "normalised statement compare, fixture pair like
the other fence gates" — landing after #344 through a full amendment that
adds its §16 bullet. #344 closed at d767dcc. This document measures the two
texts at that commit, works the three questions the task's one line leaves
to a choice, and records the attack an independent agent made on each
recommendation (section "Attacks"). Every `path:line` below reads the tree
at d767dcc.

## What the two texts are today

- **The spec's side.** §5 runs from `## 5. Data model`
  (docs/v0-spec.md:2190) to `## 6. CLI` (`:2667`) and holds exactly three
  fenced blocks, each opened by ```` ```sql ````: the tables (`:2208-2560`),
  the triggers under `### Schema gates (triggers)` (`:2564-2634`) and the
  views under `### Views` (`:2638-2649`).
- **The code's side.** `internal/schema/ddl.sql`, 351 lines. Its header
  calls it "Verbatim from the specification's §5" and "the single
  compiled-in source", and says "Editing it is a schema version change,
  never a patch" (`:3-6`).
- **Bytes differ by design.** The three blocks concatenated differ from the
  file in well over a hundred lines, every one a comment: the spec's
  comments grow with each amendment, the file's are frozen with its schema
  version.
- **Statements agree but for one shorthand.** With `--` comments removed
  outside string literals and whitespace collapsed, the spec holds 25
  statements and the file 33. The 25 are identical to their counterparts
  and in the same order. The other 8 are refusal triggers the spec
  abbreviates in a comment — "(events: same pair; every other table: a
  BEFORE DELETE refusal trigger)" (docs/v0-spec.md:2578) — and the file
  writes out, saying so: "The specification's shorthand is written out
  here because this file is the byte-compared artifact"
  (`internal/schema/ddl.sql:265-266`).

## Fork 1 — the eight abbreviated triggers

**Options.**

- (a) The amendment writes the eight triggers out in the spec, in the
  file's order, replacing the shorthand comment. The gate is then plain:
  the two ordered statement lists are equal. The file's frozen comment
  about "the specification's shorthand" turns stale and waits for the next
  schema version, comments being outside the comparison.
- (b) The shorthand stays. The gate requires the spec's statements to be an
  ordered subsequence of the file's and every file-only statement to have
  the shape of a refusal trigger. A refusal trigger dropped from the file
  then passes: the shorthand names no table list the gate could count.
- (c) The shorthand stays and the gate carries the eight names. That is
  the hand-kept exception list task #345's own note gives as the reason
  the gate could not land earlier.
- (d) The gate compares tables and views only. The trigger block — the
  part §5 itself titles "Schema gates" — is then unguarded.

**Recommendation: (a).** Sixteen lines of spec buy a gate with no
exception and no hole; "every other table" is in fact imprecise — the link
tables carry no delete trigger, as the comment above it says — so the
written-out form is also the more accurate one. The stale comment in the
frozen file is the cost, recorded as a rider for the next version.

## Fork 2 — how the blocks are found

**Facts.** The two sibling gates locate a block by a lead-in line that
occurs exactly once and is followed, as the first non-blank line, by the
opening fence (docs/v0-spec.md:5273-5290, `:5332-5337`). Two of §5's
blocks sit right under a heading; the first follows several paragraphs of
prose.

**Options.**

- (a) Section-scoped: the heading `## 5. Data model` must occur exactly
  once; the section runs to the next line beginning `## `; every fenced
  block in it whose opening line is exactly ```` ```sql ```` is taken, in
  document order, and their bodies concatenated. An unclosed fence, a
  missing or doubled heading and a section with no such block are named
  failures. A later illustrative SQL example in §5 would join the
  comparison and turn the gate red — loudly, not silently.
- (b) Three lead-in rows under the siblings' rule. The first block has no
  adjacent lead-in; a prose line would have to serve as one, and a new
  fourth block would be silently outside the gate.

**Recommendation: (a).** The claim being gated is about the section — the
file is "verbatim from §5" — so the section is the unit; (b) fits blocks
that quote one template each, which is not this case.

## Fork 3 — what "normalised" means

**Options.**

- (a) The least that removes the two differences that exist by design:
  `--` comments outside string literals are dropped; outside string
  literals every run of whitespace becomes one space; statements end at a
  `;` outside a literal, a trigger's `BEGIN … END;` body staying one
  statement; the two ordered lists must be equal. String literals are
  compared byte for byte. A difference reports both statements whole.
- (b) Also fold keyword case and the spaces around punctuation.
- (c) Parse both with SQLite and compare `sqlite_master`. That compares
  what the engine stores, which keeps comments inside a statement and
  would need the Go toolchain or the `sqlite3` binary in the gate.

**Recommendation: (a).** Nothing differs today beyond comments and the
line breaks their removal leaves; every further tolerance in (b) is a
difference the gate would stop seeing, with no present case that needs
it. (c) answers a different question — whether two schemas behave alike —
when the claim is that one text quotes the other.

## Dissolved without a choice

- **The vehicle** is a script with a fixture script under `make gates`,
  as the task says ("fixture pair like the other fence gates"); Python,
  as `scripts/check-settings-fence.py` and `scripts/check-test-design.py`
  already are, since tracking string literals is not a job for `awk`. CI
  runs `make gates`, so no workflow edit follows.
- **Comments are not compared**, and the gate says so on every run, the
  way the settings-fence step "names what it does not compare"
  (docs/v0-spec.md:5350-5357).
- **The frozen per-version copies** `internal/load/ddl_v1.sql` and
  `ddl_v2.sql` are history and outside the gate: the spec's §5 describes
  the current version only.

## Attacks

Each recommendation was handed to a separate fresh-context agent with the
instruction to refute it and to look for a better option; the facts each
returned were re-read at their sources before being recorded here.

- **Fork 1 — (a) survives, with a consequence to carry.** The shorthand was
  never ruled on: it stands in the specification's first commit, and no ADR
  or change proposal mentions it. It is a documented ambiguity — the
  entity-state reference reads "every other table" literally as reaching
  `meta` and `sqlite_sequence` (`docs/v0-entity-state-reference.md:4321`,
  `:4395`, register entries SS-17 and T-1), and `TC-META-42` pins that no
  delete trigger covers `meta` "against the literal" reading
  (`docs/v0-test-design.md:2985`). Writing the triggers out removes the
  ambiguity; the two register entries then cite wording that is gone, which
  joins the pass task #394 records, and `TC-META-42` says which wording it
  meant. The file's comment is already inaccurate before this change — its
  first paragraph lists the link tables under "no DELETE"
  (`internal/schema/ddl.sql:257-260`), its second says they carry no such
  trigger (`:265-269`) — so (a) adds one stale sentence to a comment that
  already waits for the next version. (b)'s hole is real in one direction
  only: a dropped trigger is caught by the schema package's own tests, an
  extra refusal-shaped trigger in the file is not, and only (a) sees it.
- **Fork 2 — (a) survives.** §5 holds six fence lines, three openers and
  three closers, and no other info string; the only lines beginning `## `
  in the range are the two headings; no ```` ```sql ```` fence and no
  `CREATE` statement stands outside §5. The siblings' "word for word"
  sentence speaks of those two gates; neither amendment weighed a
  section-scoped rule.
- **Fork 3 — a better option was found and is taken.** Once the comments
  are gone the two texts already agree **line by line**, indentation
  included, apart from the sixteen lines of the eight triggers. So the
  comparison needs no statement splitter and no rule for trigger bodies:
  - (d) Drop `--` comments in one left-to-right pass that tracks string
    literals, trim trailing whitespace, drop the lines left empty, and
    require the remaining lines of the two texts to be equal in order.

  The pass has to be a single one: a `--` stands inside a literal at
  `internal/schema/ddl.sql:313` ("in --note"), and apostrophes stand in
  many comments. (d) is stricter than (a) — a re-wrapped statement in the
  spec turns the gate red — which is what a file "verbatim from §5" under
  "Do not reformat" asks of the text that quotes it. (c) is out for a
  second reason: `sqlite_master` keeps the comments inside a statement.
  Order stays part of the comparison: the dump emits the block in file
  order and the loader compares it byte for byte.

No fork survived to the owner. Rulings: fork 1 (a), fork 2 (a), fork 3 (d).

## Verification of the amendment

An independent fresh-context verifier checked the uncommitted amendment
`the-schema-section-is-gated` and its application to the specification
against task #345, the amendment rules and the three rulings above:
ACCEPTABLE, with three minor findings and no critical or major one. With a
script of its own it found the two texts 189 lines each and identical on
the working tree, and sixteen lines apart at the commit before, all on the
file's side.

The findings, all taken: the ratification now says that the comparison
over lines narrows the registered "normalised statement comparison"; the
§16 bullet now defines the closing fence, says a block opened by another
fence line is walked and left out, and says the literal-tracking pass runs
over the whole text; the follow-up for task #394 names the two narrative
passages beside the two register entries.

## Verification of the gate

An independent fresh-context verifier checked the uncommitted gate — the
script, its fixture, the `Makefile` target and the test-design rows —
against the §16 bullet clause by clause: PASS with two minor findings.
Twelve mutations on scratch copies of the two real texts behaved as the
bullet states: a changed character, a deleted trigger, two triggers
exchanged, one extra space of indentation, a change after `--` inside the
literal, a block added inside the section, an absent or doubled heading,
an unclosed fence and a missing file each turned the gate red naming the
place; a changed comment and a block added past the section left it green.
Against the specification as it stood one commit before the amendment the
gate is red, naming the first abbreviated trigger. Four sabotaged copies
of the gate — always green, blind to literals, trimming indentation,
blind to the section's end — each failed the fixture at the case written
for it.

The findings, both taken: a comment in the script said a CRLF copy goes
red while the code trims a carriage return as trailing whitespace, which
is what the bullet's words decide — the comment now says so; and the
fixture now asserts the not-compared note on every red run, which
`TC-OBS-174` claims.

One reading goes to the later FULL round: a CRLF copy of either text
compares equal to an LF one, where the two sibling gates, comparing bytes,
turn red.
