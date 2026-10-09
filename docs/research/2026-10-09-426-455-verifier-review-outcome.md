# #426 and #455: verifier review of two light amendments

Date: 2026-10-09. Tasks #426 and #455, epic `plugin-implementation`,
story S6. Objects: `openspec/changes/dump-diff-counts-follow-the-header-digest/proposal.md`
(spec revision 3.203, applied at 9905df9) and
`openspec/changes/r18-states-what-it-reads/proposal.md` (revision
3.204). Both are light; one independent verifier re-derived both under
the main loop's adjudication.

## 1. Answer

Both ACCEPTABLE. The verifier re-measured every count of §8.2 on a
binary built from the commit (a task's status flip 3, `create` 3,
`story done` 4, `story unblock` 3) and checked each new R18 sentence
against the code and against git 2.54 in a scratch repository: plain
trailing spaces and a carriage return are still ignored by git and
reported missing by R18; a trailing tab, an escaped trailing space and
a leading space or tab are not ignored by git; a symbolic link at the
in-tree ignore file is not followed by git and is a finding of R18; the
settings file is read through a link.

## 2. Findings

| Id | Finding | Disposition |
|---|---|---|
| V-1 | The working tree also held code of tasks #458 and #459 | The #455 commit stages the spec and its proposal only |
| V-2 | `docs/v0-entity-state-reference.md` still says a status flip diffs as two lines, in two places | Out of these amendments' scope; named as a risk for the owner |
| V-3 | `story start` and `story block` diff as four lines (the worklog row too); §8.2's "a status flip" means a task's | No change: §8.2 claims no count for those verbs |

## 3. Not checked

Git below 2.54 (the text says "2.32 on", from the code's comment).
