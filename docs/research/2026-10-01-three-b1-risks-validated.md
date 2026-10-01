# Three risks named after batch B1: validation

**Question.** The session that landed batch B1 of task #344 (schema
version 3: `4ee9154`, `eb04e9a`, `2d426c1`) named three architectural risks
outside its scope. On the owner's word of 2026-10-01, each was validated
by one fresh-context researcher, and the key figures below were re-checked
in the main session against the cited source. A risk is fixed only if it
is real and serious.

## Risk 1 — a schema migration surfaces old text to the leak scan's warnings

**Verdict: real; not serious. Tracked only.** The pre-commit leak scan's
warn-only reference-phrase check reads the staged diff's added lines and
never compares them with its removed lines. A migration that adds a column
rewrites every row, so old rows reappear as added. `eb04e9a` changed the
dump by +564/−540 lines and drew three warnings, all on rows older than the
session. Only one dump commit has been rewritten wholesale this way. The
earlier bump `f63ffe3` changed the dump by +24/−5. The same effect already
follows any one-field edit of a row, because the dump holds one row per line.
No process consumes the warnings, and they block nothing. A fix would mean
matching added lines against removed ones after normalising columns. That
narrows a privacy gate heuristically: a phrase moved into another row would
go unseen. It buys about one warning batch per schema bump.

## Risk 2 — the pack's remaining proposals cite drifted code lines

**Verdict: real; cosmetic. No rule change; one tracker note.** In pack
members 3, 4, 6, 7 and 8, about 9 of 42 code anchors no longer point at the
line they name. Examples: `validateText` is now at
`internal/verb/pipeline.go:582` (cited `:554`), `showStory` at
`internal/verb/tasks_show.go:222` and `storyFields` at `:310` (cited
`:207`, `:293`). Every stale anchor can still be found by the symbol it
names, and no premise about the code in those five proposals is false.
Rebasing the anchors now would be undone by the next batch, since B2–B6
edit the same files in pack order. A rule extending "Before text" to code
anchors would not have caught the one false premise B1 met
(`openspec/changes/criteria-carry-their-commits/proposal.md:281-282`). That
premise was a claim about which reader two verbs share, not a line number.

**Fix:** a note on #344 tells each remaining batch to re-derive its
proposals' code obligations, the anchors and the premises, at HEAD before
coding.

## Risk 3 — `PROMPT.md` calls a bare `edit --epic` a cheap correction

**Verdict: not a defect. No change.** The sentence ("a wrong call is cheap
to correct (`edit --epic` / `--detach`)") sits in "Where new work goes".
That section is about classifying new work before its first write. A task
in that state carries no story unless `--story` was passed, and B1
migrated every existing row with a NULL story. So `edit --epic` alone still
works on the tasks the sentence is about. For a task that does carry a
story, the `edit` catalogue entry of the same file
(`moving-the-epic-never-carries-the-story`, Edit 2) names the form that
works, and the refusal message names it too.

## Not checked

Risk 1's fix was not prototyped. Risk 2's count was judged by eye from the
first cited line and the named symbol. A few anchors in
`internal/verb/tasks_edit.go` and `internal/verb/import.go` were not
examined, nor were the counts in the proposals' Rationale sections.
