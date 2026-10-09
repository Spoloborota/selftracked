# #490: the intended-use signature catalogue at record shape five

Date: 2026-10-09. Task #490, epic `telemetry`, story S11. This document
amends the catalogue of `docs/research/2026-09-03-intended-use-signatures.md`
(section "Signature catalogue", S-01 to S-30, and section 3, W-1 to W-12)
for the journal as it now stands: record shape 5 (spec revision 3.195),
the drop count of revision 3.196, and the facts the S11 audit
(`docs/research/2026-10-08-482-telemetry-data-quality-audit.md`) and its
follow-up checks (`docs/research/2026-10-09-482-audit-follow-up-checks.md`)
established. The catalogue's own text is not edited; where this document
and the catalogue disagree, this document holds for shape 5 records.

## 1. Answer

Of the 42 signatures, 24 can be computed from the journal of shape 5
alone, 9 partly and 9 not. Shape 5 moves two from partly or not to
computable: S-05 (`prime` now records `state.divergence`) and S-15 (a
help page's topic is now recorded). The definitions the data broke are
corrected in section 3 (S-23, S-26, S-28, W-10) and section 4 (the
per-commit signatures), and four rules every signature must follow are
in section 2.

## 2. Rules every signature follows

1. **Hook traffic is filtered first.** Keep `caller.kind` other than
   `hook`; the first record of most sessions is the SessionStart hook's
   (audit section 4).
2. **Agent calls are the records whose span's parent is a Bash call.**
   When joining to the trace stream, records under Agent or interaction
   spans are launches and hooks, not commands (audit section 4, the row
   on hook records under Agent and interaction spans).
3. **Order by `inv.start`, then file order.** Shape 5's start is to the
   millisecond; for shapes 1 to 4 (whole seconds) file order breaks ties,
   never `pid`.
4. **Counts are lower bounds unless the day's drop count is zero.** Until
   2026-10-09 the journal dropped records silently (follow-up checks
   section 2); from revision 3.196 `telemetry status` reports
   `dropped`. A per-commit signature takes its commits from git and reads
   a missing hook record as unknown, never as a skipped hook.

Development traffic (the tool testing itself) is separated with the rule
recorded in #485 before any count is read.

## 3. Status per signature at shape 5

"Fields" names the shape-5 journal fields; "stream" means the local trace
stream is needed as well.

| Id | Status | Fields, or what is missing |
|---|---|---|
| S-01 | computable | `sess.key`, `inv.start`, `cmd.verb`, `caller.kind` |
| S-02 | computable | as S-01, plus `result.wrote_row` / `wrote_file` |
| S-03 | computable | as S-01 |
| S-04 | computable | `cmd.flags` names |
| S-05 | **computable (new)** | a write after a `prime` with `state.divergence` true, and no `load --force` or `dump` between |
| S-06 | computable | `state.triage` on `prime`, triage verbs |
| S-07 | partly | `prime_cap` is not recorded; read it from the tracker's configuration |
| S-08 | computable | `cmd.flags` names, `inv.start` |
| S-09 | computable | `cmd.verb` |
| S-10 | computable | `cmd.flags`, `state.epics_active` |
| S-11 | not | needs the conversation (transcripts) |
| S-12 | partly | `result.code = terminal` exists; telling a sanctioned route from a reopening needs the refused entity, which `cmd.positionals` carry, matched by hand |
| S-13 | computable | `result.exit`, `result.code` |
| S-14 | computable | `result.code = usage`, `cmd.flags`, `inv.start` |
| S-15 | **computable (new)** | a `<help>` record's `cmd.positionals` name the topic; a verb-level `--help` keeps its verb |
| S-16 | computable | `result.code`, `cmd.help` |
| S-17 | computable | `cmd.flags` names against the registry |
| S-18 | computable | `cmd.verb`, `cmd.sub` |
| S-19 | partly | no in-progress-story count in `state`; read the story from the tracker by time |
| S-20 | partly | no blocked-story or active-story count in `state` |
| S-21 | computable | `cmd.verb`, `cmd.sub` |
| S-22 | computable | `result.code` by `cmd.sub` |
| S-23 | not | not an invocation signature: `verify` R6 decides it, and a red `verify` records no rule ids |
| S-24 | computable | `cmd.verb`, `cmd.sub`, `inv.start` |
| S-25 | partly | the commit half comes from git |
| S-26 | computable | **corrected:** excludes `cmd.help = true` records (the only gate skip-mark record in the window was a help read) |
| S-27 | not | `git commit -n` runs no `strk`; git and the stream only |
| S-28 | computable | **corrected:** hook calls are separated by `caller.kind`, not by flag shape |
| S-29 | not | a denied call runs no process |
| S-30 | computable | `result.wrote_row`, `wrote_file`; 2003 reads to 295 row writes over the audit's window |
| W-1 | not | a hand edit runs nothing; `verify` and git only |
| W-2 | not | as W-1 |
| W-3 | not | as S-29 |
| W-4 | partly | the later `verify` rule id is not recorded |
| W-5 | not | nothing is invoked |
| W-6 | computable | `create` against `story add` frequency |
| W-7 | partly | needs the authorizing human turn |
| W-8 | computable | `set-status` with a story target |
| W-9 | not | as S-27 |
| W-10 | computable | as S-26, corrected the same way |
| W-11 | partly | commit messages from git; hook records as in rule 4 |
| W-12 | partly | absence of records is only meaningful against git activity |

Counted: computable 24 (S-01 to S-06, S-08 to S-10, S-13 to S-18, S-21,
S-22, S-24, S-26, S-28, S-30, W-6, W-8, W-10), partly 9 (S-07, S-12,
S-19, S-20, S-25, W-4, W-7, W-11, W-12), not 9 (S-11, S-23, S-27, S-29,
W-1, W-2, W-3, W-5, W-9). Over S-20 to S-30 and W-1 to W-12 this is the
follow-up checks' 9, 6 and 8 unchanged; S-05 and S-15 are the two that
moved.

## 4. Per-commit signatures (S-25, S-27, W-9, W-11)

Take the commit list and times from git. Pair a commit's pre-commit and
post-commit records by `corr.span` (equal in all 36 commits of the
audit's window where both landed). Count only the `dump` and `state`
records that `strk`'s own hooks made, paired as above. A commit with no hook record is unknown for records
older than revision 3.196, and for newer ones only when the day's drop
count is zero is it evidence that the hook did not run.

## 5. Left out, with the reason

The blocked-story and active-story counts S-20 and S-19 need would widen
`state`; no analysis has asked for them yet, so shape 5 did not take them
(#483's note). They are the first candidates when one does.

## 6. Not checked

The figures in section 3 are carried from the follow-up checks over
2026-09-28 to 2026-10-08 (shape 4 records); no shape 5 window exists yet
to recount them.
