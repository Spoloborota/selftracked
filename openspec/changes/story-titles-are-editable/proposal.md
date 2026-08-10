# Change: `--title` edits a story's title

Status: **accepted** · accepted by delegated ruling under the PO #139
autonomous regime 2026-08-10 (ruling #140), overridable until push · raised
2026-07-27 by the phase-2 divergence audit (finding B-8) and filed as task
#95 (epic `hardening`) · applied the same day (spec rev 3.75 → 3.76; code and
tests ride the same landing) · review tier FULL (plan §5, D-EP7)

## Proposal

Target: `docs/v0-spec.md` §6.2's `edit` row. `internal/verb/tasks.go`:
`runEdit`'s story branch and `editStory`. Tests. No schema change — the
`stories.title` column already exists and already carries the value being
corrected.

§6.2's `edit` signature is generic — `edit <ref> [--title] [--goal] [--note]
[--dod] [--consumes] [--produces] [--epic|--detach]` — and states which
kinds an edit applies to nowhere except through the flag names. The code read
that silence as "`--title` is a task flag": the story branch admitted the
call when any of `--dod`/`--consumes`/`--produces` was present and then never
read `--title`, so `edit epic:SLUG/SID --title X --dod Y` exited 0, printed
`edited`, rewrote the DoD, and left the title as it was — no refusal, no
event mention, nothing on any surface to tell the caller the flag had been
dropped. `--title` alone was refused as though no field flag had been given.

A story title therefore had no correction path at any door. `story add`
writes it once; `import` writes it from a corpus; no verb rewrites it. A
typo entered at `story add` was permanent, and a story title is read by
`prime`'s sprint goals, by `epic show` and by `show epic:SLUG/SID`.

## Delta

§6.2's `edit` row gains one sentence: `--title` applies to a STORY reference
as well as a task one, and the story's `edit` event records the change
`title: old→new` with both operands bounded — the same §5.9 `detail`
convention the amendment behind task #102 established for that branch's
other three fields.

Two settled points ride with it, both by consistency rather than by new
rule:

- **Flag presence is unchanged.** `--title ""` remains the absent-flag
  sentinel (§6.1, amendment `edit-flag-presence-and-no-change-are-stated`):
  it does not clear a title, and a call carrying nothing but `--title ""` is
  the "editing a story takes …" usage refusal, which now names `--title`
  among the flags it takes.
- **No per-field no-change detection is added.** The story branch applies
  every flag it is given and records what it applied; it does not compare
  against the stored value, and `--title` behaves as `--dod`,
  `--consumes` and `--produces` already do. Whether that branch should
  acquire the task branch's `no-change` refusal is a question about all four
  fields at once, not about this one, and it is not settled here.

## What is deliberately NOT changed

The terminal-epic guard still stands in front of the story branch: a story
edit on a CLOSED or DISSOLVED epic is refused `terminal` whichever field it
names, because a title correction on a closed record is a write to a record
§6.4 closed. The repair path there is the one that refusal already names.

`epic show` and `show epic:SLUG/SID` render the title they read; neither is
touched. The `stories.title` CHECK (`title <> ''`) stays the schema's
backstop and is never reached, the empty value having been consumed as the
absent-flag sentinel one layer above it.
