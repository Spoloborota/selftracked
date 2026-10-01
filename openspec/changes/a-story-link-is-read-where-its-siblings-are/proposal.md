# Change: a story's artifact link is read where a task's and an epic's are

Target: `docs/v0-spec.md` §6.2 (the `show`, `link` and `stale` rows) and
the revision history.

Line numbers cited from `docs/v0-spec.md` are those before this change.

## Rationale

Schema version 3 added `story_artifacts`, "shaped exactly like
`task_artifacts` and `epic_artifacts`" (owner ruling on #292, quoted in
`openspec/changes/link-and-show-take-a-story-reference/proposal.md`,
Ratification), and that amendment gave `link`, `unlink` and `show` a story
reference. Three other readers of the link tables were not named by it,
and one form it named is not fixed:

1. `show <artifact>` lists "its linked tasks/epics (reverse lookup)"
   (`docs/v0-spec.md:3114`); `showArtifact` reads the task and epic tables
   only (`internal/verb/tasks_show.go:341-367`). An artifact linked by a
   story alone would print `linked: ` with nothing after it — the reader
   told it is linked to nothing.
2. `stale` intersects git-changed files with "artifact links of
   non-terminal work" (`docs/v0-spec.md:3129`) without saying which
   statuses are non-terminal; the code selects task and epic links
   (`internal/verb/stale.go:170-179`), and `TC-OBS-37` records "stories
   playing no role" — written when no story could carry a link. A changed
   grounding or output file of a story in progress would be invisible to
   `stale` and to `prime`'s `stale[]`, which shares the reader.
3. `link archive` "warns and requires `--force` when the artifact is a live
   `home`" and the `link` row says archival "applies to the story form
   verbatim" (`docs/v0-spec.md:3122`); the guard counts task and epic homes
   only (`internal/verb/artifacts.go:697-707`).
4. "`epic show` prints each story's artifacts under the story the way it
   prints the epic's own" (`docs/v0-spec.md:3122`) fixes no `--json` form.
   Appending each link to the story's composed string — the form B1 gave
   the single `commits` value — cannot be read back once a link's prose
   note contains the label, and interleaving links into `stories` breaks one
   element per story.

The options, the independent attack on each recommendation and the rulings
are in `docs/research/2026-10-01-b4-story-link-forks.md`. A fifth question
the same research settled needs no edit: a story reference naming no story
keeps the `link` row's `not-found`.

## Inline delta

### Edit 1 — `docs/v0-spec.md:3114` — the `show` row's reverse lookup

Before (unique in the file):

```
Any §4 ref; artifacts list their linked tasks/epics (reverse lookup);
```

After:

```
Any §4 ref; artifacts list their linked tasks, epics and stories (reverse lookup — a story as `epic:SLUG/SID:role` after the epics, and under a `stories` key in `--json`, present and `[]` when none like `tasks` and `epics`; amendment `a-story-link-is-read-where-its-siblings-are`);
```

### Edit 2 — `docs/v0-spec.md:3122` — the `link` row's closing sentence

Before (unique in the file, with its cell terminator):

```
`epic show` prints each story's artifacts under the story the way it prints the epic's own. |
```

After:

```
`epic show` prints each story's artifacts under the story the way it prints the epic's own: in text, one `  artifacts: <line>` line per link immediately below that story's `  stories:` line; in `--json`, a `story_artifacts` array of strings, each `SID <line>`, ordered by story and then class → scope → relpath, `[]` when no story of the epic has a link — the `stories` array keeps one element per story (amendment `a-story-link-is-read-where-its-siblings-are`). `link archive`'s live-home guard counts a story's `home` link as it counts a task's or an epic's; R13 still reads task homes alone. |
```

### Edit 3 — `docs/v0-spec.md:3129` — the `stale` row names the statuses

Before (unique in the file):

```
git-changed files ∩ resolved non-ephemeral artifact links of non-terminal work;
```

After:

```
git-changed files ∩ resolved non-ephemeral artifact links of non-terminal work — a task's while it is not DONE, WONT-DO or DUPLICATE, an epic's while it is not CLOSED or DISSOLVED, a story's while it is not DONE or DISSOLVED, an archived artifact never (amendment `a-story-link-is-read-where-its-siblings-are`);
```

### Edit 4 — the revision history and the Status line

The applier takes the next free revision number and writes it in both
places. Before (the running paragraph's tail, unique in the file):

```
→ this revision.
```

After:

```
→ a story's artifact link is read where a task's and an epic's are:
`show <artifact>`'s reverse lookup, `stale` and `link archive`'s live-home
guard take the story's links, and `epic show` fixes the per-story form, a
`story_artifacts` array in `--json`
(`a-story-link-is-read-where-its-siblings-are`, §6.2; task **#344**, epic
`schema-review`) (rev: next free) → this revision.
```

## Code obligations

Named, not written; batch B4 of task #344 lands them with amendment
`link-and-show-take-a-story-reference`'s code.

- `internal/verb/tasks_show.go` `showArtifact` — a third reverse-lookup
  query over `story_artifacts`, the `stories` JSON key.
- `internal/verb/stale.go` `activeArtifactPaths` — a third `EXISTS` arm over
  `story_artifacts` joined to `stories` with the story not DONE or
  DISSOLVED; `prime`'s `stale[]` follows through the shared reader.
- `internal/verb/artifacts.go` `liveHomeCount` — a third term over
  `story_artifacts`.
- `internal/verb/epics.go` `epic show` — the per-story text lines and the
  `story_artifacts` JSON key.
- `internal/verb/tasks_show.go` — the `artifacts:` lines `show` prints for
  a task, an epic and now a story pass §11.1's text-mode escape through one
  printer: since `link-carries-a-note` the line carries the link's stored
  prose note, which that rule obliges to escape (no spec edit; §11.1
  already says it).
- `docs/v0-test-design.md` — new rows for the four readers; `TC-OBS-37`
  and `TC-ART-45` re-recorded with the story arm; `TC-STORY-113` gains the
  story's artifact line among its escaped spans, as amendment
  `link-and-show-take-a-story-reference` amends it; `TC-ART-14`,
  `TC-DIM-30` and `TC-ART-40` stay true unchanged, the story arm riding
  the new rows; §13's counts by `make check-test-design`.

## Status

Accepted; applied (spec 3.161). Drafted 2026-10-01; size
class **full** (spec text; under the 16,384-byte cap). Review tier per
`.claude/critic-lenses.md` §0: MEDIUM, round replaced by the sweep of rule
(a); class = normative contract text. Applied in a spec-only commit ahead
of batch B4's code commit.

## Ratification

The owner's word of 2026-10-01 for batch B4, recorded in English by
meaning: research contested forks yourself and bring to the owner only a
genuine trade-off of values. The research recommended each option, an
independent agent per question attacked it, and the session ruled on the
result: forks 2 and 3 as recommended, fork 4's `--json` form changed by the
attack, fork 1 left on the spec's existing word.
