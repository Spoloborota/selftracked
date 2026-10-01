# B4 forks: where a story's artifact links are read, and how a missing story is refused

Date: 2026-10-01 (clock date of the session). Batch B4 of task #344 applies
`openspec/changes/link-and-show-take-a-story-reference/proposal.md` (pack
member 6) to the code. Re-deriving its Code obligations at HEAD 393f6c6
found four questions neither the proposal nor the spec answers in a way the
code can follow without a choice. Each is worked here against the code, the
spec and the tests; the recommendation of each was then attacked by an
independent agent (section "Attacks").

## Fork 1 — what code does `link` give a story reference naming no story?

**Facts.**

- The spec's `link` row, as amendment 6's Edit 5b wrote it: "a reference
  naming no story takes the door's existing `not-found` refusal at exit 1"
  (docs/v0-spec.md:3122). The proposal's design point 1 gives the reason:
  "a reference naming no story takes the `not-found` refusal those doors
  already give" (openspec/changes/link-and-show-take-a-story-reference/proposal.md:28-29).
- That premise is false for `link`. Its existing refusal for a reference
  naming no task or no epic is the composed `constraint` refusal:
  `linkEntity` (internal/verb/artifacts.go:334-357) answers `refuseConstraint`
  "no task #N to link … to" / "no epic … to link … to". TC-REG-19 pins that
  code for "a dangling task or epic side" (docs/v0-test-design.md:4612;
  test/e2e/testdata/TC-REG-19-the-artifact-link-constraint-class-composes-its-messages.txtar),
  under §6.1's rule that a constraint-class refusal composes its message
  (amendment `constraint-refusals-compose-their-messages`).
- The premise is true for `unlink`: a pair it cannot find, a missing entity
  included, is `not-found` "no link between …"
  (internal/verb/artifacts.go:560-567).

**Options.**

- (a) `not-found` on `link`, as the spec's word says. One door then answers
  two codes for the same condition by target kind: `link #999 …` →
  `constraint`, `link epic:e/S9 …` → `not-found`.
- (b) `constraint` on `link`, the door's actual existing refusal, and
  `not-found` on `unlink`, as for a task or an epic. Needs a spec correction
  of one word plus the `unlink` half the sentence leaves implicit.
- (c) Move tasks and epics to `not-found` as well. Contradicts TC-REG-19 and
  the #113 ruling the constraint class rests on; out of B4's scope.

**Recommendation: (b).** The sentence's own justification is "the door's
existing refusal": its intent is consistency with the sibling target kinds,
and the code word was written from the false premise. The owner's ruling
(#292, quoted in the proposal's Ratification) says nothing about codes, so
the correction contradicts no ruling.

## Fork 2 — does `show <artifact>` list the stories linked to it?

**Facts.** The `show` row: "artifacts list their linked tasks/epics (reverse
lookup)" (docs/v0-spec.md:3114). `showArtifact` reads `task_artifacts` and
`epic_artifacts` only, text `linked: #7:home epic:e:evidence`, JSON keys
`tasks` and `epics` (internal/verb/tasks_show.go:341-367). TC-ART-40 pins two
tasks and one epic (docs/v0-test-design.md:2712). Before B4 no
`story_artifacts` row can exist (no verb writes the table), so the gap opens
with B4.

**Options.**

- (a) Leave the row as written. An artifact linked by a story alone prints
  `linked: ` with nothing after it, and its JSON carries two empty arrays: a
  reader is told the artifact is linked to nothing.
- (b) List stories too: `epic:SLUG/SID:role` after the epics in the same
  `linked:` line (the existing `ref:role` form), and a `stories` key beside
  `tasks` and `epics`, always present like them. Needs a spec edit.

**Recommendation: (b).** The ruling makes `story_artifacts` "shaped exactly
like `task_artifacts` and `epic_artifacts`"; a reverse lookup that silently
omits one of the three link tables makes `show` state a falsehood, and the
general-contract principle (.claude/CLAUDE.md, "Decision forks") prefers the
reader covering every link kind.

## Fork 3 — do `stale` and `link archive`'s live-home guard read story links?

**Facts.**

- `stale`: "git-changed files ∩ resolved non-ephemeral artifact links of
  non-terminal work" (docs/v0-spec.md:3129). `activeArtifactPaths` reads task
  links of non-terminal tasks and epic links of non-terminal epics
  (internal/verb/stale.go:170-179); `prime`'s `stale[]` shares it
  (internal/verb/prime.go:481). TC-OBS-37 characterises the selection as
  recorded, "stories playing no role" (docs/v0-test-design.md:4118) — a
  characterisation, written when no story could carry a link.
- Live-home guard: "`archive` warns and requires `--force` when the artifact
  is a live `home`" (docs/v0-spec.md:3122), and the story sentence of the
  same row says "archival — applies to the story form verbatim".
  `liveHomeCount` counts task and epic home links only
  (internal/verb/artifacts.go:697-707).
- R13 reads task homes only, by its own text and amendment
  `r13-watches-the-standalone-task`; untouched by any option here.

**Options.**

- (a) Neither reads story links. A changed grounding or output file of an
  IN-PROGRESS story is absent from `stale` and `prime`; archiving an artifact
  that is a story's `home` passes without `--force`, the guard's protection
  silently missing for one link kind.
- (b) Both read them: `stale` takes a story's links while the story is not
  DONE or DISSOLVED (the two terminal story statuses, internal/schema/ddl.sql:130-131);
  the guard counts a story's `home` link. Pinned in the spec so the reading
  is not left to the code; TC-OBS-37 re-recorded.

**Recommendation: (b).** "Artifact links of non-terminal work" and
"archival applies verbatim" both read naturally over the third link table;
(a) is a silent default (one link kind ignored by two readers).

## Fork 4 — what form do a story's artifacts take in `epic show`?

**Facts.** The `link` row: "`epic show` prints each story's artifacts under
the story the way it prints the epic's own" (docs/v0-spec.md:3122). The
epic's own are `  artifacts: <line>` section lines
(internal/verb/epics.go:336-340, 434-436). The one existing "under a line"
form in `epic show` is the criterion's commits: `  commits: <value>` on the
next line at the same indent (internal/verb/epics.go:466-478; the
`criteria` row of docs/v0-spec.md). The `epic` row fixes `--json`: "the
section's composed line is what `--json` carries there, that arm being an
array of strings" (docs/v0-spec.md:3123), and B1 applied it to the commits
line by appending ` commits: <v>` to the composed criterion line (#344
note, reading 3).

**Options.**

- (a) Text: each link as `  artifacts: <line>` immediately below its
  story's `  stories:` line; JSON: each link appended to the story's
  composed line as ` artifacts: <line>`, in the class → scope → relpath order.
- (b) Text indented one level deeper (`    artifacts:`); JSON a separate key
  (`story_artifacts`). Departs from both existing conventions, and the JSON
  half breaks "an array of strings" per section.
- (c) A separate `story-artifacts:` section after the stories. Not "under
  the story".

**Recommendation: (a)**, both halves forced by the two precedents. Cost
accepted: in text, a story's `  artifacts:` line and the epic's own differ
only by position (below a `stories:` line versus in the section after
`criteria:`), as the commits line's position is its only tie to its
criterion.

## Attacks

One fresh agent per question attacked each recommendation and looked for a
better option; the main loop re-derived each key fact before ruling.

- **Fork 1 — overturned, (a) taken.** The `constraint` code `link` gives a
  missing task or epic is the foreign-key abort's code, kept only because
  §6.1 froze codes when it obliged the messages to be composed: "Exit codes
  and JSON `code` tokens are **unchanged**; the bullets above fix those, and
  this governs the `message` field alone" (docs/v0-spec.md:2817-2819). It is
  not a rule for a reference naming nothing. Every other door that resolves a
  story reference refuses a missing one `not-found` with the same message —
  `refuse("not-found", "no story %s in epic %q", …)`
  (internal/verb/stories.go:235, internal/verb/tasks_edit.go:331) — and the
  same door already answers `not-found` for a missing artifact or pair
  (internal/verb/artifacts.go:520, :562). A new reference kind has no frozen
  code to keep, so the spec's `not-found` stands as written, and the
  proposal's "those doors already give" holds for the doors that resolve a
  story. No spec edit.
- **Forks 2 and 3 — upheld.** No other reader of the link tables decides
  anything: R3 is keyed on `artifacts`, R8 on `events`, R13 is task-only by
  its own text, and R17, the dump and the loader already carry
  `story_artifacts`. `stale`'s purpose is "reality moved under documented
  work" (§12's T7, docs/v0-spec.md:4977-4983), and stories are the main
  holders of inputs and outputs once they can link. The live-home half is the
  weaker one — nothing says a story `home` is meaningful — but the `link` row
  makes archival apply verbatim and counting it costs one term.
- **Fork 4 — text upheld (as the lower-divergence choice, not a forced
  one); JSON overturned.** One criterion carries at most one `commits`
  value; a story carries any number of links, each with spaces and a free
  prose note, so appending ` artifacts: <line>` per link to the story's
  composed string cannot be read back once a note contains that text.
  Interleaving one element per link into `stories` (the attacker's
  alternative) breaks one-element-per-story for every reader that counts
  stories. Taken: a separate `story_artifacts` array of strings, each
  `SID <line>`, ordered by story and then class → scope → relpath, `[]` when
  no story links anything — the section type the `epic` row names (an array
  of strings) and a story id that carries no space, so each element splits
  at its first space. The text half is built from the rows and escaped line
  by line, never derived from the JSON strings.

## Rulings

Taken by the session on the owner's word of this session (research the
forks and bring only a genuine value trade-off): fork 1 (a), no spec edit;
fork 2 (b); fork 3 (b); fork 4 text (a), JSON a `story_artifacts` array.
Forks 2–4 change or pin spec text and travel as one change proposal,
`openspec/changes/a-story-link-is-read-where-its-siblings-are/proposal.md`,
applied before B4's code.

**Observed beside the forks.** `show`'s task and epic arms print their
`artifacts:` lines without the §11.1 text-mode escape
(internal/verb/tasks_show.go:96, :203). When the text-mode amendment
landed, those lines carried identifiers only and were left as its stated
residue (openspec/changes/text-mode-shows-the-rune-instead-of-obeying-it/proposal.md:1169-1174);
`link-carries-a-note` (B2) then appended the link's stored prose note to the
same line, which §11.1 does oblige to escape ("Every text-mode render of a
stored prose value escapes the runes the sink would obey instead of show").
The story arm B4 adds is escaped (TC-STORY-113 as amendment 6 amends it),
and the shared printer escapes the task and epic arms with it — the whole
line, identifiers riding along, as `epic show`'s composed artifact line
already does.

## Not verified

- That no external consumer parses `epic show --json`'s `stories` array as
  one fixed composition (no in-repository consumer exists; checked by grep
  of `internal/` and `test/` for `"stories"`: the hits are import corpora,
  `prime`'s own `stories` object and `test/jsonsweep/jsonsweep_test.go:99`,
  which checks that `epic show --json` is one JSON document, not its keys).
