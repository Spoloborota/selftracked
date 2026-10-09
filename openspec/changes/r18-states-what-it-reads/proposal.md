# Change: R18 states what it reads

Target: `docs/v0-spec.md` at revision 3.203, §7's R18 row and the
revision history. Revision bump: **3.204**. Size class **light**. Task
**#455**, epic `plugin-implementation`, story S6.

## Rationale

The owner's rulings of 2026-10-03 and 2026-10-04
(`docs/research/2026-10-03-444-446-owner-rulings.md`,
`docs/research/2026-10-04-round-445-owner-rulings.md`) confirmed R18's
behaviour and asked the row to state it: the settings file is read
through a symbolic link, the ignore file is not, which spellings of an
ignore entry git honours, and what continues the heading's word. The
code (`internal/verify/install.go`, `readRegular`, `gitignoreMerged`,
`isWordRune`) already does all of it. No rule changes.

## Inline delta

### Edit 1 — R18, the lead-in

Before: `plus the one file its value names — `

After: `plus the file its value names (for `claude_md`, the first of two homes) — `

### Edit 2 — R18, the ignore entry's spellings

Before: `(git reads an ignore line as written, so an entry behind a leading space is another pattern and counts as missing)`

After: `(git reads an ignore line as written: an entry behind a leading space or tab, followed by a tab or ending in an escaped space is another pattern, which git does not honour either; one followed by plain trailing spaces or by a carriage return git still honours, and R18 reports it missing all the same, the raw comparison standing; a byte-order mark at the file's start touches no entry, the template opening with a comment)`

### Edit 3 — R18, the ignore file as a link

Before: `template has no such line (§9); R18 reads this file`

After: `template has no such line (§9); the file counts only as a regular file in its own right, a symbolic link there being a finding, since git (2.32 on) follows none at an in-tree ignore file; R18 reads this file`

### Edit 4 — R18, the heading's word

Before: `whose text begins with the whole word `selftracked`, in any letter case,`

After: `whose text begins with the whole word `selftracked` (not continued by a letter, a digit, an underscore or a hyphen), in any letter case,`

### Edit 5 — R18, the settings file as a link

Before: `` `adopt.sql_denial = settings` ⇒ `.claude/settings.json` parses ``

After: `` `adopt.sql_denial = settings` ⇒ `.claude/settings.json`, a regular file or a symbolic link to one, parses ``

### Edit 6 — §1, revision history

Before: `(rev 3.203) → this revision.`

After (four lines):

```
(rev 3.203) → R18 states what
it reads (`r18-states-what-it-reads`, §7; epic `plugin-implementation`,
story S6, task **#455**)
(rev 3.204) → this revision.
```

## Status

Accepted; applied. Size class **light**; review tier LIGHT
(`.claude/critic-lenses.md` section 0).

## Ratification

Owner's rulings, 2026-10-03 and 2026-10-04, by meaning: the settings
clause is owed, and the same light amendment carries the ignore-entry
spellings, the heading's continuing characters and the two riders
(#455).
