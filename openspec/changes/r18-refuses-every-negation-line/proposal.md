# Change: R18 refuses every negation line

Target: `docs/v0-spec.md` at revision 3.179 — §7's R18 row and §1's
history. Revision bump: **the next free revision** at application. Size
class **full** (a rule's predicate changes). Task **#450**, epic
`plugin-implementation`, story S3.

## Rationale

`docs/research/2026-10-03-three-risks-after-447-validated.md`, "Risk C",
holds the measurements; this section cites them.

- **The negation clause misses and over-reports.** Revision 3.176
  (`r18-refuses-a-negated-ignore-entry`) made a finding of the line that,
  trimmed, is `!` followed by a template entry, and stated every other
  spelling as a ceiling. Measured: `!db.sqlite`, `!*.sqlite`, `!*` and
  `!/db.sqlite-wal` each leave a database file not ignored and R18 green;
  the exact negation standing before its entry, or behind leading spaces,
  changes nothing for git and is red.
- **An entry is compared trimmed.** `gitignoreMerged`
  (`internal/verify/install.go`) trims each line before it looks an entry
  up. git reads the line as written, so the entry behind a leading space
  is another pattern: the database is no longer ignored and R18 is green.
- **The file has no line of the adopter's.** `init` writes it whole and
  §9 says that "a local edit to a generated hook or to the ignore file
  does not survive `--force`"; the template has no negation line. A rule
  that refuses every negation line and reads entries on the raw line
  therefore refuses nothing `init` writes, and what it refuses
  `strk init --force` repairs.

## Inline delta

### Edit 1 — §7, R18's ignore-file predicate

Before:

```
`adopt.gitignore = merged` ⇒ the instance's ignore file, `.selftracked/.gitignore`, carries every entry of the template and no line that negates one — a line that, trimmed, is `!` followed by a template entry, wherever it stands; R18 reads the file's lines and not git's verdict, so another spelling or a narrower negation of the same files (`!db.sqlite*`, `!/db.sqlite-wal`, `!*`) is a stated ceiling and goes undetected (amendment `the-ignore-file-lives-in-the-instance`:
```

After:

```
`adopt.gitignore = merged` ⇒ the instance's ignore file, `.selftracked/.gitignore`, carries every entry of the template, each as a whole line exactly as the template writes it (git reads an ignore line as written, so an entry behind a leading space is another pattern and counts as missing), and no negation line — a line that, trimmed, begins with `!`, whatever it names and wherever it stands: `init` writes the file whole and the template has no such line (§9); R18 reads this file's lines and not git's verdict, so a database file git already tracks, or one added with `git add -f`, is a stated ceiling and goes undetected (amendment `the-ignore-file-lives-in-the-instance`:
```

### Edit 2 — §1, revision history

Before:

```
(rev 3.179) → this revision.
```

After:

```
(rev 3.179) → R18 refuses every negation line: for `adopt.gitignore =
merged` each template entry counts only as a whole line as the template
writes it, and any line beginning with `!` is a finding; the ceiling is
what git tracks regardless of the file
(`r18-refuses-every-negation-line`, §7; epic `plugin-implementation`,
story S3, task **#450**)
(rev the next free revision) → this revision.
```

## Code and tests that land with the text

- `internal/verify/install.go`, `gitignoreMerged`: an entry is present
  only as a whole untrimmed line; every line that, trimmed, begins with
  `!` is a finding that names the lines and the repair. Unit cases: six
  negation spellings (red), three lines that only contain the character
  (green), an entry altered by a leading space, a tab, a trailing space
  and a carriage return (missing).

## Status

Accepted on the ruling below; applied 2026-10-03 as revision 3.180 by
the commit that carries this proposal; an independent verifier re-derived
the text and the code the same day. Size class: full. The text and the
code land in one commit. Review tier under `.claude/critic-lenses.md`
§0: FULL (code changes), held with story S3's closing round (task
**#445**).
Round held:
`docs/research/2026-10-04-445-critic-round-outcome.md`.

## Ratification

Owner ruling of 2026-10-03, given on the options of the research
document above and recorded in English by meaning: any line with `!` is
a finding and the template's entries are compared without trimming — a
full amendment before the closing round.

Not part of the ruling, the drafter's note: the text this replaces is
option (a) of fork 8 as ruled on task **#428**.
