# #279 after the plugin: delivering the verb syntax and the status vocabulary

Date: 2026-10-08. Task #279 carries the owner's ruling of 2026-09-05: the
session-start hook prints the working contract's `## Verbs` and
`## Status vocabulary` sections on every firing, from the binary's
embedded template, with `prime` unchanged and no read gate
(`openspec/changes/the-hook-prints-the-contract-sections/proposal.md`,
section "Ratification"). The proposal was accepted and never applied. This
document records what happened to it since, measures whether the problem
it targets still exists, and lays out the options the owner now rules on.
Nothing is implemented by this document, and the 2026-09-05 ruling stands
until the owner replaces it.

## 1. What happened to the task

- **The round never ran.** The proposal's Status says its FULL round
  "waits for the next critic-ledger plugin release (#277)"
  (`openspec/changes/the-hook-prints-the-contract-sections/proposal.md:332-333`).
  #277 is DONE; no round over this proposal was held. The later rounds on
  the plugin (#386, #445, #461) had other objects. The last document that
  names #279 mentions it only as a test case of the size gate
  (`docs/research/2026-09-30-three-owner-questions-verified.md:99-102`);
  none decides its fate (`grep -l '#279'` over `docs/` and
  `openspec/changes/*/proposal.md`).
- **Two maintenance debts were recorded and not acted on.** The proposal
  is 16,415 bytes, over the full-class ceiling (#279's note, 2026-09-17),
  and its Edit 6 no longer matches the template it edits
  (`docs/research/2026-09-27-three-architectural-risks.md`, section
  "Risk 3").
- **The plugin took a different route without a ruling on #279.** The
  plugin's hook prints the rule text and points at the skill:
  "its reference document carries the verb catalog"
  (`plugin/hooks/rule.txt:6`). No record says this pointer replaces the
  2026-09-05 ruling; the two designs diverged silently.
- **The hook the proposal edits is gone.** The proposal targets the
  settings-template hook of the pre-plugin design; the hook now lives in
  `plugin/scripts/session-start.sh`, and the contract in
  `plugin/skills/selftracked/references/PROMPT.md`.

Earlier evidence the task rests on, all still valid as history:
`docs/research/2026-09-05-working-contract-delivery.md` (0 of 7 sessions
read the contract in full; 7 guessed-syntax errors the two sections
document), `docs/research/2026-09-06-web-instruction-delivery-practices.md`
(presence of the rule at the moment of action drives compliance), and
`docs/research/2026-09-06-sessionstart-digest-lists-options.md` (cost of
the hook's output stacking with #279).

## 2. The problem still exists under the plugin

Usage refusals (`result.code` = `usage`) of calls the journal attributes
to an agent (`caller.kind` = `claude`), counted over
`.selftracked/journal/` of this repository with a short Python reader,
records before 2026-10-08T17:00Z:

| Period | Agent calls | Sessions | Usage refusals | Sessions with at least one |
|---|---|---|---|---|
| 2026-09-28 .. 2026-10-02 (before the plugin cutover) | 993 | 18 | 32 | 8 |
| 2026-10-03 .. 2026-10-08 (plugin hook in place) | 1142 | 17 | 20 | 8 |

Seven of the 32 earlier refusals are one repeated call in one session
(`create --story`). The 20 refusals under the plugin, by class:

- **Story statuses passed as task statuses** (6): `list --status` with
  `READY`, `PLANNED`, `IN-PROGRESS`, `BLOCKED`, `PARKED`.
- **`list --story`**, a filter that does not exist (5).
- **Other flags and subverbs that do not exist** (4):
  `story unblock --reason` (2), `story show` (1), `epic ls` (1).
- **A bare reference** (3): `show S3`, `show S4` where `epic:SLUG/SID`
  is meant, and `show` with a bare epic slug where `epic:SLUG` is meant.
- **Other** (2): `help add`; `show --json` placed before the reference.

The share of sessions that hit at least one refusal is the same before
and after the cutover. The plugin's pointer did not change the picture:
the classes the two sections document still account for 18 of the 20.

## 3. The ruled form no longer fits

The two sections now measure 7,881 bytes
(`sed -n 216,346p plugin/skills/selftracked/references/PROMPT.md | wc -c`;
4,620 bytes when the proposal was written,
`openspec/changes/the-hook-prints-the-contract-sections/proposal.md:20`).
The hook's output in this repository at b3304ee is 4,774 bytes
(`bash plugin/scripts/session-start.sh </dev/null | wc -c`). Together that
is about 12,650 bytes, past the 10,000-character limit beyond which the
harness replaces a hook's output with a file path and a 2 KB preview
(`docs/v0-spec.md:5010-5014`; `plugin/scripts/session-start.sh:17`).
Applied as ruled, the delivery would break, or the state the hook prints
would have to be cut.

## 4. Options

1. **Apply as ruled** — print both sections whole. Does not fit the limit
   without cutting the state; about 2,000 tokens per firing.
2. **A short card in the hook** — verb signatures and the status lists per
   entity kind (tasks, stories, epics), about 1.5-2 KB. Fits the limit; a
   new full amendment replacing the 2026-09-05 form, with its own round.
3. **Fix in the binary** — accept or hint what agents guess: `list
   --story` as a filter, a hint naming `epic:SLUG/SID` on a bare story id,
   a hint that `READY` is a story status on `list --status`. No context
   cost, and it reaches adopters whatever hook they run. Which guesses to
   cure is what the second journal analysis (#355) measures.
4. **Close as replaced by the plugin's pointer** — contradicted by
   section 2.

Recommended: option 3 first, from #355's data, then option 2 if a
material share of refusals remains. Option 3 targets the most frequent
refusals at no context cost; option 2 closes the residue at a bounded
cost; option 1 does not fit.

## 5. Tracker disposition (owner's word, 2026-10-08)

#279 stays open and keeps its number, because research documents, the
proposal's Ratification and #282 (its W5 re-measure) cite it. It is
retitled to the delivery problem rather than the 2026-09-05 mechanism,
re-homed to the plugin-implementation epic with no story (it does not
gate the release unless the owner places it in one), and depends on #355.
The proposal directory stays as written; its Status is updated when the
owner rules on a replacement form.
