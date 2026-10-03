# The points round #386 left for the owner: researched

**Question.** Critic round #386
(`docs/research/2026-10-03-386-critic-round-outcome.md`, "Other items for
the owner" and "Security-class rows") left points that no fork and no
signature covered; task #444 keeps them. What does each rest on, and what
is there to decide?

**Answer.** Eight points. Two are settled by facts and need no ruling
(points 6 and 7). Three were written down by the session as the code
already behaves and wait for a confirmation (points 2, 3 and 8). Three
are the owner's to decide (points 1, 4 and 5), each with a
recommendation. Nothing here changes a file beyond this document.

## 1. Three values the adoption skill records where the specification is silent (row K-13)

The specification fixes the vocabulary of each `adopt.*` key (§6.2) and
not which value a given situation takes. The skill
(`plugin/skills/init-tracker/SKILL.md`, stages 3, 6 and 7) records:
a manual install as `adopt.binary_channel = release_download` when the
user ran the printed archive commands and `path_incumbent` when a `strk`
was already on `PATH`; a refused instruction-host diff as
`adopt.instruction_host = plugin_only`; and `adopt.session_delivery =
none` when the repository neither enables the plugin at project scope nor
carries the plugin-free hook.

- (A) Accept the three readings as the skill states them. No change.
- (B) Give a refused diff and a manual install values of their own. Each
  new value is a schema version (§6.2: the vocabularies are closed per
  schema version).

Recommended: (A). Each reading maps a situation onto the value whose
predicate is true of the repository afterwards — R18 judges what the
repository holds, not how the choice was reached — and (B) spends a
schema version on a distinction no rule reads.

## 2. The section heading is matched in any letter case (row I-5)

`internal/verify/install.go` (`headingBeginsWithWord`) compares the
heading's first word with `selftracked` case-insensitively. The skill
writes it in lower case only. Since revision 3.179 the R18 row says "in
any letter case" (amendment `r18-names-the-instruction-hosts-files`),
written by the session as the code has it. To confirm, or to reverse into
an exact-case match (one line of code and one word of the row).
Recommended: confirm — the lenient side of a rule that is red on
contradiction only.

## 3. Which files `verify` reads through a symbolic link (row S-13)

`readRegular` follows a link for the instruction file and for
`.claude/settings.json` and does not for the instance's ignore file
(`internal/verify/install.go`, the three callers). The ignore file is not
followed because git itself does not follow a link at an in-tree ignore
file; the other two are followed because the harness reads them through
links. R18 scans the content and prints none of it. Revision 3.179 states
the instruction-file half; the settings-file half is stated nowhere.
Recommended: confirm, and let the settings-file clause ride the next
edit of the R18 row.

## 4. This repository's own raw-SQL deny entry (row A-2)

The cutover narrowed the entry in this repository's `.claude/settings.json`
to the path-scoped form the settings stage writes,
`Bash(sqlite3 *.selftracked/*)`; before it the entry denied every
`sqlite3` call. The narrow form leaves `sqlite3` free on other databases
(the telemetry analysis database is one).

- (A) Keep the narrow entry: this repository runs what an adopter gets.
- (B) Restore the wide entry here as a local choice; R18 accepts either
  spelling.

Recommended: (A).

## 5. The security class recurred a third time

The round's recount reported the class as due for a class-kill on three
rows (I-9, E-17, V-E-8) and, by the procedure, left the decision to the
owner. The class's recurring shape is one: a hook or a rule trusting a
name or a path it did not resolve itself. V-E-8's cure landed
(amendment `the-permission-member-guards-its-path`), its verifier found
the same shape one word earlier, and the measured reach of that residue
is `docs/research/2026-10-03-hook-commands-under-a-hostile-path.md`
(task #446). Recommended: decide it together with #446 — its option (B)
with the gate case it brings is the mechanical kill of this class for the
plugin's scripts; no separate gate is proposed.

## 6. The session hook and the caller marker (row H-3, beside task #338)

Task #338 recorded that the plugin's SessionStart command, as the
proposal first wrote it, ran `strk prime` without the caller marker. The
script that shipped exports `STRK_CALLER=hook` before `prime`
(`plugin/scripts/session-start.sh`), the plugin-free member does the
same, the gate library's own `--version` call carries it, and
`scripts/check-plugin.sh` fails when `prime` runs without it ("must run
strk prime with STRK_CALLER=hook"). The defect #338 names is absent; the
task is closed on that evidence. Nothing to decide.

## 7. A light proposal whose Status names no round

`openspec/changes/the-layout-stage-offers-the-class-documents/proposal.md`
landed in the commit round #386 reviewed and its Status still reads
"LIGHT, no round". Under `.claude/critic-lenses.md` §0(b) that statement
is complete for a LIGHT change; the round having read it as well is a
fact for the closing round's Status pass, not a defect. Nothing to
decide.

## 8. The pointer branch cuts the state's first line at 200 bytes

Noticed beside task #441 and filed here: the branch that guards the
hook-output limit printed the state's first line unbounded. The session
bounded it at 200 bytes in amendment
`the-session-hook-states-its-outcomes` (revision 3.173), recorded there
as the session's own decision. To confirm, or to name another bound.
Recommended: confirm.
