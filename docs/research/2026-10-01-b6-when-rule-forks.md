# B6 forks: where the binary states the when-rule

Date: 2026-10-01 (clock date of the session). Batch B6 of task #344 applies
`openspec/changes/the-contract-says-when-a-link-is-made/proposal.md` (pack
member 8): the working contract says when a `depends` edge and a
`DUPLICATE` are recorded. Its anchors and Code obligations were re-derived
at HEAD ef124ed before any edit; this document records what that found, the
two questions left to a choice and the attack an independent agent made on
each recommendation (section "Attacks"). Every `path:line` below reads the
tree at ef124ed.

## The premises, re-derived

| Premise | At HEAD |
|---|---|
| Edit 1, `PROMPT.md:223-224`, the `rel` line | **drifted** to `:244-245`; the Before is one hit |
| Edit 2, `PROMPT.md:217-218`, the `set-status` line | **drifted** to `:238-239`; one hit |
| Edit 3, `PROMPT.md:274-275`, the `DUPLICATE` entry | **drifted** to `:300-301`; one hit |
| Edit 5, `.claude/skills/selftracked/SKILL.md:39-41` | holds; the installed copy and `internal/scaffold/templates/claude_skill.md` are identical |
| `internal/verb/relations.go:37`, `rel add`'s `Usage` | holds |
| `internal/verb/tasks_status.go:23`, `set-status`'s `Usage` | holds |
| `internal/scaffold/content_test.go:176-181`, the `SKILL.md` rows | holds |
| a `Usage` string can gain a prose clause | **false since `help-is-a-page-and-a-refusal-points-at-it`** — see Fork 1 |

## Fork 1 — where does the when-rule clause live in the binary?

**Facts.** The Code obligations say each `Usage` string "keeps its signature
and gains one clause"
(openspec/changes/the-contract-says-when-a-link-is-made/proposal.md:144-149).
They were drafted on 2026-09-07, when a sub's `Usage` string was its whole
help. Since spec 3.146 a sub has a help **page**, and the spec fixes what
the page prints: "summary, write marker, the §6.2 signature, each
positional, every flag its FlagSet declares with its description"
(docs/v0-spec.md:2696-2698). The `Usage` field is that signature: the page
prints it, and the glossary test tokenizes it for placeholders — "its <…>
spans and its UPPERCASE words" (`internal/cli/help_catalog_test.go:175-176`).
The proposal changes no §6.2 row ("No spec revision", `:9`). The registry
has a place for prose: `Help.Notes`, "an optional pre-wrapped paragraph"
(`internal/cli/cli.go:165-166`), which `set-status` already uses for its
rules of use (`internal/verb/help_tasks.go:68-70`); `rel add` has none, and
its relation-type positional is glossed "15 depends 14 keeps #15 off ready
until #14 is finished" (`internal/verb/help_relations.go:19-20`).

**Options.**

- (a) The clause goes into each page's `Notes`: `rel add` gains the
  paragraph, `set-status`'s gains a sentence. `Usage` stays the §6.2
  signature.
- (b) The clause is appended to the `Usage` string, as written. The page
  then prints a signature the §6.2 row does not carry, and every
  upper-case word of the clause (`OLDER`, `DUPLICATE`) becomes a
  placeholder the glossary must define.
- (c) `rel add`'s clause extends the positional's gloss; `set-status`'s
  goes into `Notes`.
- (d) The binary says nothing; `PROMPT.md` alone carries the rule. Drops
  two ratified obligations.

**Recommendation: (a).** The obligation's intent is that the verb's own
help names the rule; the field it names has since become the signature
line the spec holds to §6.2. (a) delivers the intent where the page keeps
its prose, on both subs alike; (c) splits one rule across two kinds of
field. The ratification's reason for the full class — "the code
obligations touch two usage strings and a scaffold test" — stands in
substance: the commit touches two help texts and that test.

## Fork 2 — the `set-status` page's own example writes `same as #14`

**Facts.** Edit 2 writes into the contract: "`set-status <newer> DUPLICATE
--dup-of <older>`, never a note reading `same as #N`". The `set-status`
page's third example is `strk set-status 16 DUPLICATE --dup-of 14 --note
"same as #14"` (`internal/verb/help_tasks.go:74`). The example is lawful —
the link is recorded and the note only repeats it — but it models, on the
page that will state the rule, the phrase the rule names as the thing not
to write. `DUPLICATE` needs no note (`:68`: "DONE and WONT-DO need
--note, and so does leaving IN-REVIEW").

**Options.**

- (a) Leave the example.
- (b) Keep the `--note` and give it text the link does not already say.
- (c) Drop the `--note` from the example.

**Recommendation: (c).** With `--dup-of` the link says which task is the
canonical; the shortest example shows that the door alone records the
fact. (b) invites inventing a reason nobody needs.

## Dissolved without a choice

- **The three `PROMPT.md` anchors** moved by pack members 1-7 and are
  matched by text; Edit 3's Before is a prefix of line 301, which goes on
  to the `LABEL` entry, and is replaced in place.
- **The tests.** The proposal asks for one `content_test.go` row for the
  skill sentence; the two help paragraphs get one test of their own, so
  the binary half fails on the tree before the change like the generated
  half. The test design takes a row for each (`TC-SCAF-64`,
  `TC-HELP-13`), the proposal naming none.

## Attacks

Each recommendation was handed to a separate fresh-context agent with the
instruction to refute it and to look for a better option; the facts each
returned were re-read at their sources before being recorded here.

- **Fork 1 — (a) survives.** Under (b) the clause would also ride inside
  three dispatcher refusals, which end `usage: <Usage>`
  (`internal/cli/dispatch.go:418-419`, `:588-592`), and the field's own
  comment calls it "the one-line signature printed for -h and usage
  errors" (`internal/cli/cli.go:76`). No new change proposal is needed:
  the proposal heads its Code obligations "Named, not written" (`:142`),
  and the spec keeps the per-sub texts in the registry, "not copied here"
  (docs/v0-spec.md:2720-2721). (c) breaks no layout but splits the rule
  across two kinds of field; (d) drops a ratified obligation.
- **Fork 2 — (c) survives.** The call is lawful: only `DONE` and `WONT-DO`
  require a note, and `TC-REG-21`'s fixture already runs `set-status 3
  DUPLICATE --dup-of 1` bare. No test, golden or document copies the
  example. Few of the pages' examples carry `--note`, each where the note
  is required or says why; any text for (b) would be invented.

No fork survived to the owner. One reading goes to the later FULL round:
the when-rule lives in the two pages' `Notes`, not in their `Usage`
strings as the Code obligations word it.

## Verification

An independent fresh-context verifier checked the uncommitted batch against
the proposal, the spec and the two choices above: PASS with three minor
findings, no critical or major one. Its nine deterministic checks passed —
among them Edits 1-3 and 5 byte for byte in every copy, the two `Usage`
strings untouched, the test-design deltas exactly +2 cases (`TC-HELP` +1,
`TC-SCAF` +1), and both new assertions failing on the tree before the
change.

The findings, adjudicated: the new test compared the signature line by
suffix and picked it by its `[--json]` ending, so a clause moved into the
`Usage` string could have passed — it now takes the line under `usage:` and
compares it whole; the proposal's drifted line anchors are left as drafted,
their Before texts matching and the drift recorded in the table above.
Whether delivering a Code obligation in another field than the one it
names needs more than the proposal's status line and this document is
stated by no rule the verifier or this session found; it is recorded for
the later FULL round.
