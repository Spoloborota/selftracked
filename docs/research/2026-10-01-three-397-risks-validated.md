# Three risks named after the #397 round: validation

**Question.** The session that closed the critic round over the
schema-version-3 implementation (`e23d577`, outcome
`docs/research/2026-10-01-397-critic-round-outcome.md`) named three
architectural risks outside the round's scope. On the owner's word of
2026-10-01, three fresh-context researchers validated them, one per risk,
each given the risk as a claim to test and free to answer "deliberate",
"already guarded" or "drop". The key quotes and figures below were
re-checked in the main session against the cited source at `e23d577`, and
one finding was reproduced by running the binary. Nothing is fixed by this
document: every item that stays open is the owner's.

## Risk 1: output escaping is placed by hand at each print site

**Verdict: the arrangement is deliberate and tested per family; one site
it leaves raw is a real hole reachable through a verb. Not fixed; it is
row NB-2 of the round, which waits for the owner.**

- **The arrangement is a recorded choice.** The amendment
  `text-mode-shows-the-rune-instead-of-obeying-it` wraps stored prose and
  nothing else, identifiers and closed vocabularies staying raw: "A status,
  a `parked` reason, an `events.event` […], a slug, a story id, a task
  ref, a date and a `config` value […] are not stored prose and are not
  wrapped"
  (`openspec/changes/text-mode-shows-the-rune-instead-of-obeying-it/proposal.md:594-598`).
  Its tests are one per site family, because "One combined assertion would
  pass with fifteen of seventeen sites unpatched"
  (`internal/verb/render_escape_test.go:20-21`). No analyzer or lint rule
  enumerates print sites: 119 print statements outside tests under
  `internal/`, 25 of them wrapping a value in `textrules.EscapeInvisible`
  (`grep -rnE "Fprint|io.WriteString|fmt.Print"` and
  `grep -rn "EscapeInvisible("`, tests and `internal/textrules/` excluded).
- **The `epic:` token is bounded.** `show <task>` prints `tasks.epic` raw
  (`internal/verb/tasks_show.go:74`), and that value is an epic's slug:
  `epic create` refuses a slug that is not kebab-case before it writes
  (`internal/verb/epics.go:114-121`). The schema itself carries no CHECK
  on the column (`internal/schema/ddl.sql:47`), so a hostile slug arrives
  only through a crafted dump or a write outside the verbs.
- **The `parked:` text is not.** `park --why` gates its value with the
  write-time text rule alone (`internal/verb/tasks_status.go:457-462`),
  and that rule's set is "the first C0 control character or DEL […]
  deliberately that set and not the wider Unicode Cc category"
  (`internal/textrules/textrules.go:89-92`). A bidirectional override
  passes it. Reproduced on a throwaway tracker: `park 1 --why` with a
  value carrying U+202E exits 0, and `show 1` then prints the bytes
  `e2 80 ae` raw after `parked:` (`internal/verb/tasks_show.go:92`). The
  amendment's premise that a `parked` reason is "not stored prose" does
  not hold for a free-text flag value, and the specification's own rule
  speaks of "Every text-mode render of a stored prose value"
  (`docs/v0-spec.md:4669`) without listing the reason on either side.
  `render_escape_test.go` has no case naming `parked`.
- **This corrects one thing said about the round.** Its outcome document
  records NB-1 and NB-2 as out of scope because both lines are older than
  the round's object, which stands. The session's summary to the owner
  added that a hostile byte reaches these two lines only by writing the
  database outside the verbs; that is true of `epic:` and of the C0
  controls, and false of `parked:` for the runes the write-time rule
  admits.
- **Cost of each cure.** A shared escaping writer cannot filter the
  stream, since the output mixes structural newlines with stored values
  and the escape set includes LF and TAB; it would have to be a per-value
  wrapper, which is today's design under another name. A lint rule has
  only a heuristic form: whether a string came from the database is not
  in its Go type. The site itself is one wrapped argument and one test
  case; whether the reason is stored prose under section 11.1 is a
  reading of the specification, so the change travels with that question
  answered.
- **Not closed by the researcher.** Four raw families were listed and not
  traced to their doors: `worklog.date`, `events.at`, the path
  dictionary's token and root in `paths ls`, and the messages `verify`
  composes from stored values.

## Risk 2: one statement about a verb is kept in four places by hand

**Verdict: the count was wrong and the arrangement is guarded as far as a
mechanical guard reaches; one sentence is stale and is already an
amendment candidate before the owner. Dropped as an architectural item.**

- **Three texts, not four copies.** The catalog sentence stands in
  `PROMPT.md:225` and in two mirrors that `make gates` holds to it byte
  for byte (`scripts/check-installed-copies.sh:35` and the scaffold's
  golden file; `cmp` reports the three identical). The specification's
  `create` row never said "an existing artifact": it says the flag runs
  `link`'s own door with "the same existence check"
  (`docs/v0-spec.md:3152`). The flag's help is the third text.
- **The stale sentence is real.** Batch B1 of the round (`d8c799c`)
  changed the help to "linked with role home under link's own rules; its
  row need not exist first" (`internal/verb/tasks_create.go:33`) and
  touched no `PROMPT.md`. The catalog still reads "`--home` links the new
  task to an existing artifact". The round recorded it as V2-1 among the
  spec-delta candidates for the owner, beside V2-2, the same kind of
  disagreement on `criteria edit`. Those two are the prose-content cases
  found; the earlier cases were omissions of a verb or a flag.
- **Omissions are already gated; prose is not.**
  `TestGeneratedPromptListsEverySubAndFlag` holds every sub-verb and flag
  to the catalog and states its own limit: "It proves that nothing is
  missing, not that each signature is spelled right"
  (`cmd/strk/catalog_doc_test.go:57-58`). No test compares a sentence of
  the catalog with a help string.
- **Why generation is not the cure.** A flag's help is one clause; the
  catalog sentence for `create` also carries the rule about R13 and the
  advice on where to write a story attribution, which no help string
  holds. Generating the catalog would need a per-verb prose field in the
  registry, a generator, a changed byte gate and an amendment to the
  sections that describe the generated `PROMPT.md`. No mechanical
  comparison was found that tells "an existing artifact" from "its row
  need not exist first".
- **What remains.** The one sentence is corrected through the amendment
  flow, in the three copies, when the owner takes V2-1 up; nothing else
  is proposed.

## Risk 3: the mutation check lives only in the round's run folder

**Verdict: real and recurring; no decision or record covers it. Left for
the owner's word.**

- **The claim holds.** The round's gate K-1 — "a mutation sweep over a
  scratch copy of the tree, 18 mutants at closure"
  (`docs/research/2026-10-01-397-critic-round-outcome.md:119-120`) — is a
  171-line script in the round's run folder, which the repository ignores
  (`git check-ignore` names the ignore rule; `git ls-files` lists none of
  it). `make gates` runs no mutation step (`Makefile:193`), and
  `go.mod`'s tool block names no mutation tool.
- **It is a pattern.** Round #375 met the same class and built its own
  sweep: "24 mutants. Before the fix, 8 survived"
  (`docs/research/2026-09-28-375-critic-round-outcome.md:69-70`). The two
  harnesses share nothing; each round rebuilt the sweep from the rows it
  had upheld.
- **Nothing decides it.** No ADR, amendment, lens text in
  `.claude/critic-lenses.md` or open task mentions mutation testing of
  source code or a rule that every condition has a pinning test. The
  "mutation" the test design speaks of mutates the serializer's inputs.
- **One figure is withdrawn.** The session said a full run takes about
  half an hour. No log records a run time; the figure was an estimate and
  is not evidence.
- **Cost of each cure.** (a) Tracking the round's script as a non-gating
  target keeps 18 mutants written as exact strings of the code at one
  commit: a refactor of those lines turns a mutant void, which the script
  reports as a failure, so it is a regression list that needs upkeep and
  finds no new unpinned condition. (b) A general Go mutation tool is a
  new pinned dependency, was not tried, and would not reach nine of the
  eighteen mutants — the usage strings and the Python gate script. (c) A
  lens line requiring the sweep in every implementation round writes down
  what rounds #375 and #397 did unasked, at no cost in code and none in
  `make gates` time; a change to the lens file is graded by the tier rule
  that file states.

## Outcome

Nothing fixed and nothing filed. Risk 1's open site is row NB-2 of the
round and closes on the owner's word; risk 2 is dropped, its one sentence
being amendment candidate V2-1; risk 3 is left for the owner's word on
which cure, if any, to file.
