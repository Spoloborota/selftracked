# Change: the tool meets the agent's guesses

Target: `docs/v0-spec.md` at revision 3.223 (§6.2 and the revision
history) and `docs/v0-test-design.md` at revision 124, together with the
code, the help texts and the agent contract. Size class: **full** (code and
tests). Tasks: **#519**, **#520** and **#521**, epic `prior-alignment`.

## Rationale

The journal shows the four kinds of guess agents still make
(`docs/research/2026-12-05-agent-priors-journal-and-vocabulary.md`,
section "Guesses, ranked"):

- a story or foreign status passed to `list --status`: 24 refusals in 11
  sessions, 6 of them after 2026-10-12;
- `story show` and `story list`: 11 refusals in 9 sessions;
- a story verb given the one token `epic:SLUG/SID` that `show` and the
  story verbs print: 12 refusals in 4 sessions;
- `set-status N IN-PROGRESS`: 6 refusals in 6 sessions.

The same document finds that renaming no stored value would cure a measured
class ("The one-time rename variant"). The owner ruled on 2026-12-05, by
meaning, that agents should handle statuses with as few errors as possible
and that no schema change is wanted unless the analysis needs one. The
analysis needs none.

The contract also tells the agent to begin with `prime`, while the
session-start hook has already printed `prime`'s state. Agents re-ran
`prime` in 16 of 35 measured sessions (task #485).

## Inline delta

### Edit 1 — §6.2, the story verbs' argument shape

Before:

```
`epic:SLUG/SID` for a story. The story verbs keep the split pair either way:
`epic:SLUG/SID` is not admitted as a single positional.
```

After:

```
`epic:SLUG/SID` for a story. A story verb also takes the story's §4
reference as ONE positional in place of the pair (amendment
`the-tool-meets-the-agents-guesses`): when a story subverb other than `add`
is given exactly one positional and that token parses as `epic:SLUG/SID`,
the dispatcher splits it into `SLUG` and `SID` before the arity check, so
`story start epic:my-epic/S2` and `story start my-epic S2` are one
invocation. A token that does not parse as a story reference is counted as
typed and keeps the arity refusal.
```

### Edit 1b — §6.2, the sentence before it

Before:

```
positional pair `SLUG SID` (§6.3) — the §4 combined form `epic:SLUG/SID` is
reference grammar for `show`/`log`/`link`, not the story verbs' argument
shape.
```

After:

```
positional pair `SLUG SID` (§6.3); the §4 combined form `epic:SLUG/SID` is
reference grammar for `show`/`log`/`link`, which a story verb also takes as
one positional in place of the pair (below).
```

### Edit 2 — §6.2, the `story` row's signature

Before:

```
| `story` | `add SLUG --title T · ready SLUG SID · start · block --reason · unblock --resolution TEXT · done --commits RANGE --gate G [--review R] · dissolve --why` |
```

After:

```
| `story` | `add SLUG --title T · ready SLUG SID · start · block --reason · unblock --resolution TEXT · done --commits RANGE --gate G [--review R] · dissolve --why · show` |
```

### Edit 3 — §6.2, the `story` row, its first sentence

Before:

```
The six transitions and `story add` **print the §4 reference form**
```

After:

```
`story show SLUG SID` prints what `show epic:SLUG/SID` prints, in text and `--json`; it writes nothing (amendment `the-tool-meets-the-agents-guesses`). The six transitions and `story add` **print the §4 reference form**
```

### Edit 4 — §6.2, the end of the `list` row

Before:

```
A `--json` row carries a `story` key when its task is attributed, beside `epic`, and omits it otherwise; the text row is unchanged. |
```

After:

```
A `--json` row carries a `story` key when its task is attributed, beside `epic`, and omits it otherwise; the text row is unchanged. **The status-vocabulary refusal names the way** (amendment `the-tool-meets-the-agents-guesses`): after the task statuses it says that stories carry their own statuses and are shown by `epic show SLUG`, that parking is the `--parked` flag, and that `ready` lists the tasks that can start. |
```

### Edit 5 — §6.2, the end of the `set-status` row

Before:

```
Story-side counterpart: `story unblock --resolution`. |
```

After:

```
Story-side counterpart: `story unblock --resolution`. A target outside the task vocabulary is refused naming it, and the refusal says that a story moves by the story verbs and that parking is `park` (amendment `the-tool-meets-the-agents-guesses`). |
```

### Edit 6 — `docs/v0-test-design.md`

Four `contract` rows, each with the provenance `spec:§6.2`. After
`TC-STORY-122`:

- `TC-STORY-123` (`#521`, the one-token story reference): two epics walk
  ready, start, block, unblock, start, done and dissolve, one spelling each
  story `epic:SLUG/SID` as one positional and the other `SLUG SID`, and both
  end in the same states; `story ready` given `epic:E`, `epic:E/`, `E/S1` or
  `epic:E/S1/x` alone keeps the arity refusal, `usage` at exit 2; `help refs`
  names the one-token form.
- `TC-STORY-124` (`#521`, `story show`): `story show E S1` and `story show
  epic:E/S1` print what `show epic:E/S1` prints, in text and with `--json`;
  the dump is unchanged.

After `TC-TASK-216`:

- `TC-TASK-217` (`#519`, the `list --status` refusal): `list --status
  IN-PROGRESS`, `PARKED` and `TODO` are each refused `usage` at exit 1, and
  the message names `strk epic show SLUG`, `--parked` and `strk ready`.
- `TC-TASK-218` (`#519`, the `set-status` target refusal): `set-status N
  IN-PROGRESS` on an OPEN task is refused `constraint` at exit 1, and the
  message names `strk story start SLUG SID` and `strk park ID`.

The revision line moves to 125, with a paragraph naming this change. §13 is
recounted: TC-STORY goes from 121 to 123, TC-TASK from 216 to 218, and the
total from 1965 to 1969.

### Edit 7 — §1, revision history

Before:

```
(rev 3.223) → this revision.
```

After:

```
(rev 3.223) → the tool meets the agent's guesses: the story verbs take
`epic:SLUG/SID` as one positional, `story show` prints a story, and the
status refusals of `list` and `set-status` name the way
(`the-tool-meets-the-agents-guesses`, §6.2; tasks **#519**, **#521**)
(rev 3.224) → this revision.
```

The Status line moves from revision 3.223 to 3.224. By openspec/README.md,
"Revision number", a draft names no number and the applying commit assigns
it in both places; this draft named 3.224 early, which is the number the
applying commit assigns.

### Edit 8 — the code, the help and the agent contract

- `internal/cli`: a story-pair marker on the story subverbs, and the split in
  the dispatcher.
- `internal/verb`: the `story show` subverb and its help, and the two refusal
  texts.
- `internal/cli/help.go`: the `SID` entry of `strk help refs` says a story
  verb also takes `epic:SLUG/SID` as one token.
- `plugin/skills/selftracked/references/PROMPT.md`:
  - the story verb list gains `story show SLUG SID` and the sentence that a
    story verb also takes `epic:SLUG/SID`;
  - "Start every session with `prime`" becomes: the session-start hook has
    already printed `prime`'s state, and `prime` is re-run after a write, in
    a subagent (which gets no hook output), or when its `--json` fields are
    needed (#520).
- `plugin/skills/selftracked/SKILL.md` step 1 says the same, and keeps the
  divergence stop.
- `internal/scaffold/content_test.go` follows the reworded `prime` sentence.
- Tests for the four rows above.

## Status

Accepted on the owner's word of 2026-12-05 (Ratification); applied
2026-12-05. Review: an independent verifier before the applying commit,
two passes. The first found one major defect, the `SID` entry of `help
refs` still saying the one-token form is refused, and three minor ones;
the second found all four closed and two more minor ones, both fixed.
`make gates` exit 0 after the fixes. The code joins the changes awaiting
one common critic round, by the owner's word of 2026-12-05 recorded on
#521 and listed on #524.

## Ratification

- 2026-12-05, PO, by meaning: agents should handle statuses with as few
  errors, collisions and misunderstandings as possible; no serious schema
  change unless the journal analysis requires one. The analysis requires
  none.
- 2026-12-05, PO, by meaning: accumulate changes and run one critic round
  over them together.
- Ruled by the session on the owner's delegation (2026-12-05): `--status
  PARKED` is answered by a refusal that names `--parked`, not by an alias.
  Parking is a flag, and a value outside the status vocabulary would blur the
  vocabulary the refusal prints. The cost to the agent is one call, as for
  the other classes.
