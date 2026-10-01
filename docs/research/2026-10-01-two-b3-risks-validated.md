# Two risks named after batch B3: validation

**Question.** The session that landed `e80b487` (batch B3 of task #344,
`show-prints-the-gate-and-the-block`) named two architectural risks outside
its scope. On the owner's word of 2026-10-01, two fresh-context researchers
validated them, one per risk. The key quotes below were re-checked in the
main session against the cited source. A risk is fixed only if it is real
and serious.

## Risk 1: the gate, review and blocked suffixes are built in two places

**Verdict: real, but minor. Tracked as task #393; not fixed.**

- **What is duplicated.** Only three labels and their order: ` gate:`,
  ` review:` and ` blocked:`.
  - `show` spells them in Go, in `episodeSuffix` and `storyFields`
    (`internal/verb/tasks_show.go`).
  - `epic show` spells them in its section SQL
    (`internal/verb/epics.go:331-344`).
- **What differs on purpose.** The rest of the two renderings is
  different by design:
  - `show` prints `blocked` as its own line above the episodes, while
    `epic show` appends it to the story's line.
  - `epic show`'s worklog line carries the story id; `show`'s does not.
  - The artifact line is already one shared expression, `artifactLineSQL`.
- **What the spec asks.** It asks for agreement on *which* values are
  legible, not for identical lines: "The two verbs read the same rows and
  must not disagree about which of them are legible"
  (`docs/v0-spec.md:3123`).
- **History.** Both copies landed in one commit (`git log -S episodeSuffix`
  returns only `e80b487`). No incident of one verb gaining a field the
  other lacked was found.
- **Guards.** TC-OBS-170 pins today's agreement. A future worklog field
  would travel an amendment that names both verbs, as this one did.
- **Fix options.** The fixes that change no output are small:
  - shared label constants, about 5 lines;
  - a shared SQL fragment, about 10-15 lines;
  - moving `epic show`'s worklog off SQL into a Go helper, about 30-50
    lines.

  None is worth a change on its own. The natural moment is the next
  amendment that adds a field to both verbs.

## Risk 2: `epic show --json` carries its sections as strings

**Verdict: the shape is real and deliberate; not serious today. Dropped
until a field-level consumer appears.**

- **The rule.** It is recorded: a `--json` document's keys "mirror the
  verb's text output", and "The per-verb shapes are deliberately NOT
  enumerated" (`docs/v0-spec.md:2736-2742`, amendment
  `json-success-shapes-are-stated`). `epic show`'s row states its arm
  directly: "the section's composed line is what `--json` carries there,
  that arm being an array of strings" (`docs/v0-spec.md:3123`).
- **Consumers.** None is live. No code, hook, script, CI step, scaffold
  template or `PROMPT.md` passage parses the sections.
  - The one parsing snippet found is in a historical research document
    (`docs/research/2026-09-25-280-battery-freeze.md:531-535`).
  - It runs a pre-rename binary and reads only the criterion's stable
    `N [state]` prefix.
- **Churn.** The composed lines changed about three times: the artifacts
  section, the criterion's ` commits:` suffix (`eb04e9a`) and B3's suffixes
  (`e80b487`). Each change appended a conditional suffix at the end. No
  breakage was recorded.
- **Asymmetry.** One exists: `show <story-ref> --json` carries a story's
  episodes as objects with `gate` and `review` keys, while `epic show`'s
  worklog arm carries strings. The researcher missed this, and the main
  session checked it. Both follow the mirror-the-text rule, since `show`
  prints a story's episodes from a struct and `epic show` composes a line.
  A consumer that needs one story's fields has the structured door.
- **Cost of the fix.** Structured sections would be a breaking output
  change through a full amendment. It would touch:
  - `epicShowJSON`;
  - spec lines 2736, 3114 and 3123;
  - about seven test files and five or more test-design rows.

  The cheap middle option is one spec sentence documenting the line
  grammar; it needs no reader before a consumer exists.

## Outcome

No code or spec change. Risk 1 is task #393, filed on the owner's word;
it rides the next amendment that adds a field to both `show` and
`epic show`. Risk 2 is reopened only when a
field-level consumer of `epic show --json` appears.
