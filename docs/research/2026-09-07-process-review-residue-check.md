# Process review: the S8 residue check

Date: 2026-09-07. Filed on story **process-review S8** ("Residue: wordy
citations of the retired critic protocol marked, archive README completed,
the two practices recorded"). Method: read-only — `git grep` over the
tracked tree, `selftracked epic show process-review`, file reads; no write
verb, no `sqlite3`.

## 1. Citations of the retired critic protocol

Command, run at HEAD `f957628`:

```
git grep -n -i "critic-protocol\|conveyor\|two-critic" -- ':!.selftracked/dump.sql' | grep -v -i retired
```

Every remaining hit is historical narrative inside a dated document or an
applied proposal that names the 2026-08 batch process as the period it
belonged to (`docs/research/2026-07-18-spec-to-execution-planning.md:327`,
`docs/research/2026-09-05-review-depth-by-object-class.md:47-94`, the
"conveyor wave" notes in four proposals under `openspec/changes/`). None
is an instruction a reader could follow: every always-loaded file and every
live citation carries the "retired 2026-08-13" marker story S2 introduced
(`.claude/critic-lenses.md:9-10`, `docs/decisions/0001-*.md:65`,
`docs/v0-refactoring-testing-spec.md:388`). Unmarked live citations: 0.

## 2. Archive README

The archive of the retired conveyor lives in the local research archive
(gitignored by design — S2's worklog: "archived locally"); its README
names the ruling, lists the archived folders and points at the successor
lens file. Nothing tracked references it as unfinished.

## 3. The two practices

Both are recorded as conventions in `.claude/CLAUDE.md:83-85` (tracker
verbs run before the substantive commit) and `.claude/CLAUDE.md:86-88`
(a worklog gate or review entry cites the evidence document rather than
restating it). `PROMPT.md` and the scaffold template do not carry them: the
practices are this repository's own, not part of the generated contract.

## Verdict

No edit remains; S8 closes on this document.
