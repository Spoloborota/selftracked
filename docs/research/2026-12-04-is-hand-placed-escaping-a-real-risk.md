# Is escaping by hand at every print site a real risk

Date: 2026-12-04. Object: the tree at `ccb84d7`. Nothing in the code was changed by this research. The experiments ran in
scratch copies, through the verb catalog the binary ships.

## The question

The claim: the escape of invisible and control characters (`textrules.EscapeInvisible`) is placed by hand wherever a stored
value is printed as text; the project has no common check, so a new print site without the escape would go unnoticed.

**Answer: the arrangement is as described, the danger is much smaller than claimed. Leave it as it is.** The same claim was
validated once before with the same outcome (`docs/research/2026-10-01-three-397-risks-validated.md`, "Risk 1"), and on
2026-10-10 the owner ruled on two raw sites of the class, reachable through a verb, that they are not worth fixing (tracker
task #399; reopen "if such a rune ever reaches a stored value").

## Evidence

**1. No text output prints a stored value raw today, except two spans of `STATE.md`.** Two probes ran the verbs in text
mode and looked for any member of the set of §11.1 on stdout, stderr (the JSON refusals excepted) and in `STATE.md`.

- Ordinary doors: U+202E in every argument a write verb admits. 13 lines carry the rune raw, all of them the answer of
  a write verb repeating what the caller has just typed (`paths set`, `paths move`, `config set`, `link`, `unlink`,
  `link archive` and `unarchive`). Every reading verb was clean.
- Raw SQL: ESC and U+202E in the TEXT columns no CHECK closes. `STATE.md` prints the epic slug (`internal/state/state.go:94`)
  and the event time (`internal/state/state.go:164`, `:166`) raw; `epic pause` repeats the slug its caller typed. Nothing else.

**2. The tests already notice most of it.** Each of the 51 calls of the escape in `internal/verb`, `internal/verify` and
`internal/state` was removed, one at a time: 49 removals turn the tests red, 2 leave the whole suite green. The two are the
story id in the headline of `show <story>` (`internal/verb/tasks_show.go:327`) and the gate and review of an episode
(`internal/verb/tasks_show.go:366`). Both print escaped today.

Five new raw print lines were then added. Each printed only a hostile value, so that no test of the line's shape could see it:

| New raw line | Tests of today | The sweep of option C |
|---|---|---|
| task title, in `show <task>` | red | red |
| task title, in `rel tree` | red | red |
| story title, in the answer of `story ready` | green | red |
| epic status note, in `epic list` | green | green |
| task titles, in a new verb | green for the escape; red only for the missing `--json` step and the missing catalog text | red, once the verb has its `--json` step |

So "would go unnoticed" is false for a line added to the views whose tests assert that no raw rune is left (`escNoRaw` in
`internal/verb/render_escape_test.go`), and true for the answers of write verbs, `epic list` and a new verb.

**3. How often it happened.** The escape came on 2026-08-29 (`31283c2`). Its amendment left identifiers, a parked reason and
a `config` value raw on purpose (`openspec/changes/text-mode-shows-the-rune-instead-of-obeying-it/proposal.md`, "It does
not escape identifiers or closed vocabularies").

- Added raw after it, in lines that print stored values: four sites. All print an epic slug or a story id, and no write
  door admits a hostile one, `import` included.

  | Site | Added | Escaped |
  |---|---|---|
  | id of the next story, `prime` | `c53200d`, 2026-08-30 | `2f21b4d`, 2026-12-04 |
  | `story:` of `show <task>` | `eb04e9a`, 2026-09-30 | `d8c799c`, 2026-10-01 |
  | story links on `linked:` of `show <artifact>` | `54145da`, 2026-10-01 | `d8c799c`, 2026-10-01 |
  | epic name in `ready` | `895091d`, 2026-10-10 | `2f21b4d`, 2026-12-04 |

  Critic rounds found all four. **An ordinary write verb could reach none of them.**
- Raw before the rule and kept so by it: the parked reason, the token and root of `paths ls`, the old root in `paths move`,
  the value in `config ls`, the artifact name in `show <artifact>`. An ordinary verb reaches these (the first probe, run at
  `bcb63f0`, shows them raw). They were a decision and not a forgotten escape; `4afa36d`, `4d30a3c` and `950b8ab` closed them.
- In the data: no member of the set in any line ever added to the tracked dump, over the 725 commits that touch it.

**4. Who could meet it.**

- The doors refuse C0 and DEL in stored text and admit the invisible runes
  (`internal/textrules/textrules.go`, `ControlRune` and `Invisible`). `load` admits both, and `verify` then reports
  C0 and DEL, and a slug or a time out of form, under R17.
- A person who writes ordinary text meets nothing. A rune pasted by accident shows as one odd or misplaced character
  on one line, and the stored value stays intact.
- A hostile author must be able to commit to the repository. That author can put the same bytes into `STATE.md`, or into
  any file a reader prints, without the program. The repository's standing principle is that the tracker has no adversary.

## The three steps

1. **It happens: no, for ordinary use.** The four forgotten escapes could be reached by a crafted dump or raw SQL alone.
   Outside input counts for a security hole; under that reading the only stored values printed raw today are the two spans
   of `STATE.md`.
2. **It matters here: no.** The worst outcome is one misleading line on a terminal. Nothing is lost, corrupted or disclosed,
   and the hostile author gains nothing over a direct edit of a tracked file.
3. **Fixing beats leaving: no.** See the options.

The two spans of `STATE.md` fail steps 2 and 3 by themselves: the file travels in the same commit as the dump, and §11.1
names three escaped spans, so a fourth is an amendment.

## Options

What would refute each option was written down before its run, except for the static check, whose limit was set afterwards.

- **A. Leave it.** Cost: a raw line in an unguarded place waits for a review. The four took from under a day to 14 weeks.
- **B. One escaping writer under every verb in text mode** (about 30 lines in `internal/cli`). Refuted by a test going red
  or a JSON byte changing. The existing tests stay green, and no list is kept. But `telemetry tail` prints JSON lines in
  text mode, and a journal line holding U+202E came out as invalid JSON, so the writer needs an exception. It cannot escape
  a line feed inside a value, and it does not reach `STATE.md`. It also blinds the tests of the escapes placed by hand,
  which would stay green with the escape gone.
- **C. A sweep test** (35 lines): the script of `test/jsonsweep` run in text mode with U+202E in every prose flag. Refuted
  by a missed new line, a list to edit, or blindness to the cases of history. No false alarms, and a new verb is covered by
  the step it owes the `--json` sweep. But it missed the `epic list` line, a new prose flag must be added to its list, and
  with the four historical sites put back to raw **it stays green**: they hold values no door lets in. Today's tests go
  red there.
- **D. The same sweep over rows planted by SQL.** It would see the four, at the price of a second description of every
  table, to be edited with each schema version. Not built as a test; the second probe is its prototype.
- **E. A static check** that every string printed is wrapped. It flags 75 of 111 print calls in today's code, nearly all
  of them slugs, task references, statuses and fixed words: a Go type does not say that a string came from the database.
- **F. Remove the cause** by refusing invisible runes at the doors: it changes shipped verbs and the write-time set of the
  specification, refuses lawful text (a zero-width joiner is part of ordinary words and emoji), and does not stop a dump.

## Decision

Leave it. No code, test or gate is added. Option C is the cheapest guard, and it guards against a thing that has not
happened while missing the thing that has. Whether the security reading of the claim is dismissed is the owner's call.

**What would reopen it**, any one of these:

- a member of the set reaches a stored value of a real tracker (the owner's own condition on task #399);
- a text output that prints a free-text value raw is found in code written after this date, the case option C catches;
- the tracker begins to take dumps from people who cannot commit to the repository.

## Not checked

- What each terminal does with the characters, and other systems than the one the experiments ran on.
- Every refusal and every branch of every verb: the probes made 72 and 53 calls. Refusals are JSON, where
  the raw rune is ratified behaviour (task #213).
- The messages of the git hooks and the plugin scripts, beyond the output of the verbs they call.
- A line feed inside a stored value: the probes planted none.
