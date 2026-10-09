# #417: verifier review of the attributes offer

Date: 2026-10-09. Task #417, epic `plugin-implementation`, story S6.
Object: `openspec/changes/the-layout-stage-offers-the-attributes/proposal.md`
(spec revision 3.206) and the adoption skill's stage 5 offer. One
independent verifier under the main loop's adjudication, on the owner's
word of 2026-10-09.

## 1. Answer

ACCEPTABLE, four minor findings, three applied. In a scratch repository
with git 2.54 the verifier showed the offered lines work: `git
check-attr` reports `linguist-generated: true` and `eol: lf` for both
paths; a clone with `core.autocrlf=true` checks the dump out LF with the
line and CRLF without it; `strk load --force` accepts the LF dump and
refuses the CRLF one (exit 2, the DDL block no longer byte-equal).

## 2. Findings

| Id | Finding | Disposition |
|---|---|---|
| V-1 | "at the location just chosen" read as applying to the dump too | Applied: "the tracked dump, and `STATE.md` where the stage just put it" |
| V-2 | The skill's block showed only the instance form of the `STATE.md` line | Applied: the root form is spelled out |
| V-3 | The stage-9 summary's `attributes` field exists only in the skill | Left: the summary is a report, not a record, as the proposal says |
| V-4 | The rationale said the README states "both halves" | Applied: the README states options A and D, not the end-of-line pin |

## 3. Not checked

GitHub's folding of `linguist-generated` files, which only the hosted
service shows.
