# Change: the session hook states its outcomes

Target: `docs/v0-spec.md` at revision 3.172 — §11.1, §11.2, §11.5 and §1's
history. Revision bump: **the next free revision** at application. Size
class **full** (a threshold enters the text, and code and tests land with
it). Tasks **#431**, **#441** and **#432**, epic `plugin-implementation`,
story S3.

## Rationale

Critic round #386 froze two forks on these sections
(`docs/research/2026-10-03-386-critic-round-outcome.md`, "The forks frozen
to the tracker", forks 3 and 4), and its three-risk validation added a
third point on the same bytes
(`docs/research/2026-10-03-three-risks-after-round-386-validated.md`,
Risk 3).

- **Three outcomes have no sentence.** The session script stops after one
  line in a subdirectory of a tracked repository
  (`plugin/scripts/session-start.sh@566454c:17-29`), replaces a large state
  by a pointer (`:121-125` there), and prints a second notice for a binary that
  reports no version (`plugin/scripts/version-gate.sh:56-61`). The first
  two follow rulings that promised a sentence and never wrote it
  (`docs/research/2026-10-02-plugin-pitfalls-adjudicated-a.md:40`, `:45`);
  the third follows §11.5's own class "anything else".
- **The pointer's threshold counts the state alone.** The script compares
  the state with 8,000 bytes, a number whose only home is a comment, while
  the harness caps the whole output; with every other line printed, a
  state at the threshold leaves about 95 bytes of slack, and no gate holds
  it (Risk 3). The cap is now measured: 10,000 characters arrive whole,
  10,001 are replaced by a file path and a 2 KB preview
  (`docs/research/2026-10-03-hook-output-cap-measured.md`).
- **The rule text carries four clauses §11.2 does not state**, while §11.2
  says the text is "this section's and nothing more". The clauses were
  added after incidents and a Go test pins them phrase by phrase
  (`internal/scaffold/content_test.go:608-625`); nothing compares the text
  with the section.

## Inline delta

### Edit 1 — §11.1, the subdirectory outcome

Before:

```
resolution does, in an ancestor, in which case it prints one line naming the
tracked root and that `strk` runs only from there, and no state; it runs
```

After:

```
resolution does, in an ancestor, in which case it prints one line naming the
tracked root and that `strk` runs only from there, and stops, exit 0: no
state, and neither the gate, the deferral, the guard nor the rule text
runs there, because the verbs refuse from a subdirectory (§6.1) and §11.5's
dispatcher finds the tracker by the same walk, so a red gate still refuses
every Bash call there; it runs
```

### Edit 2 — §11.1, the past-the-limit outcome

Before:

```
clone — with a binary-absent branch that prints the install instruction;
and it exits 0 in every branch, because a non-zero exit drops the hook's
```

After:

```
clone — with a binary-absent branch that prints the install instruction
and a past-the-limit branch: the harness delivers a hook's output whole up
to 10,000 characters and past that replaces it by a file path and a
preview of its first 2 KB (measured in headless sessions with a
settings-file hook, `claude` 2.1.288,
`docs/research/2026-10-03-hook-output-cap-measured.md`). The script
therefore counts the bytes of every line it prints, each with its newline
— the unstamped notice, the guard's warning, the rule text — and when
that count plus the state's bytes and its final newline is more than
10,000 it prints, where the state would go, one pointer line — `strk: the
state digest exceeds the hook output cap; run strk prime to read it in
full.` — and the first 200 bytes of the state's first line. Bytes are
never fewer than characters, so the pointer comes early and never late;
and it exits 0 in every branch, because a non-zero exit drops the hook's
```

### Edit 3 — §11.1, where the rule and the state are printed

Before:

```
**In a tracked repository the hook prints the rule text and the state, every
session** (owner ruling 2026-09-06, fork P-D2), not the state alone: the rule
```

After:

```
**In a tracked repository the hook prints the rule text and the state, every
session started at its root** (owner ruling 2026-09-06, fork P-D2), not the
state alone: the rule
```

### Edit 4 — §11.1, the branch count

Before:

```
The three branches are unchanged in meaning — healthy `prime`, `load` then
`prime` on a fresh clone, and a printed error naming the recovery — and
```

After:

```
The three branches that obtain the state are unchanged in meaning — healthy
`prime`, `load` then `prime` on a fresh clone, and a printed error naming
the recovery; the past-the-limit pointer above changes only how much of a
healthy state is shown — and
```

### Edit 5 — §11.5, a binary that reports no version

Before:

```
notice line, `strk <v> is a development build; the plugin's version pin
(<P>) is not enforced`, configured nowhere: a source build matches no
```

After:

```
notice line, `strk <v> is a development build; the plugin's version pin
(<P>) is not enforced` — or, where the first line `strk --version`
prints, stripped as above, is empty or holds a character other than a
letter, a digit, `.`, `+` or `-`, the line `strk on PATH reports no
version; the plugin's version pin (<P>) is not enforced` — configured
nowhere: a source build matches no
```

### Edit 6 — §11.2, the four clauses and the test

Before:

```
own file. The rule text the hook prints is this section's and nothing more:
a clause with no sentence here (a "research it first" instruction, for one)
is not the tool's to ship (ADR 0002).
```

After:

```
own file. The rule text the hook prints is this section's and nothing more:
the rules above in the text's own words, under an opening line that names
the instance directory, §11.1's line that the state is data, and four
clauses stated here. Never hand-edit `STATE.md` either: the verbs regenerate it (§6.1).
Two verbs read like readers and are not — `criteria check` records
evidence and an events row on a non-terminal epic and regenerates the
tracked dump and `STATE.md`, and `state` rewrites the tracked `STATE.md` —
and the text names the verbs that write neither a tracker row nor a tracked
file. Every session ends with a bookkeeping commit (§8.3, §11.3), whose
command the text gives with the dump and `STATE.md` staged by path. The
working loop is the skill of §11.3, whose reference carries the verb
catalog. A test holds the text to this section
(`TestRuleTextIsHeldToItsSection`): every line of the plugin's
`hooks/rule.txt` is paired with phrases the line carries and phrases this
section — for the data line, §11.1 — carries, a line with no pair fails,
and the text's digest is pinned beside the pairs, so no edit of the text
passes until the pairs have been revisited against this section. A clause
with
no sentence here (a "research it first" instruction, for one) is not the
tool's to ship (ADR 0002).
```

### Edit 7 — §1, revision history

Before:

```
(rev 3.172) → this revision.
```

After:

```
(rev 3.172) → the session hook states its outcomes: §11.1 gains the
subdirectory stop and the past-the-limit pointer, counted over everything
the hook prints against the measured 10,000; §11.5 the no-version notice;
§11.2 the four clauses the rule text carries and the test that holds the
text to the section (`the-session-hook-states-its-outcomes`, §11.1, §11.2,
§11.5; epic `plugin-implementation`, story S3, tasks **#431**, **#441**,
**#432**)
(rev the next free revision) → this revision.
```

## Code and tests that land with the text

- `plugin/scripts/session-start.sh`: the script counts the bytes of every
  line it prints (the unstamped notice, the hooks warning, the rule) and
  takes the pointer branch when that count plus the state's bytes and its
  newline is more than 10,000; the comparison of the state alone with
  8,000 retires, and the pointer branch cuts the state's first line at 200
  bytes. Bytes are counted by the shell under `LC_ALL=C`, with no external
  command. The pointer line and the outcomes of Edits 1 and 5 are
  unchanged.
- `scripts/check-plugin.sh`: cases at the boundary — a one-line state
  sized so that the rule plus the state is exactly 10,000 bytes is printed
  whole; the same state one byte longer yields the pointer; the
  exactly-10,000 state yields the pointer once the hooks warning precedes
  it; and a first line longer than 200 bytes is cut.
  `scripts/check-plugin-fixture.sh`: a session script with a raised limit
  is named red.
- `internal/scaffold`: `TestRuleTextIsHeldToItsSection` as Edit 6 states
  it — the line pairs and a pinned SHA-256 of the file.
  `plugin/hooks/rule.txt` does not change.

## Status

Accepted on the rulings below; applied 2026-10-03 as revision 3.173 by the
commit that carries this proposal. Size class: full. The
text and the code land in one commit: Edit 2 is true only of the changed
script. Review tier under `.claude/critic-lenses.md` §0: FULL (a hook
script changes), held with story S3's closing round (task **#445**). An
independent verifier re-derived the text and the code on 2026-10-03 in
three passes: four majors on the text alone and two on the text with its
code, all taken, then a pass on those two.
Round held:
`docs/research/2026-10-04-445-critic-round-outcome.md`.

## Ratification

Owner rulings of 2026-10-03, recorded in English by meaning. On task
**#428**: the nine forks of round #386 are accepted as recommended — fork
3, three sentences stating what the scripts do, and fork 4, option B,
§11.2 widened by the four clauses with a test holding the rule text to
the section. On the three risks validated after the round: "file them" —
Risk 3's option (a), the script compares everything it has printed plus
the state with the harness limit, decided together with fork 3 so that the
sentence states the total. One point is the session's own, made under the
owner's instruction of the same day to proceed without waiting and listed
for confirmation: the pointer branch cuts the state's first line at 200
bytes, so that the branch that guards the limit cannot itself pass it by a
long first line.
