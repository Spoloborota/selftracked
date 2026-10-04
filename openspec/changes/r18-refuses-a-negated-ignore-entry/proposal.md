# Change: R18 refuses a negated ignore entry

Target: `docs/v0-spec.md` at revision 3.175 — §7's R18 row and §1's
history. Revision bump: **the next free revision** at application. Size
class **full** (a rule's predicate changes). Task **#436**, epic
`plugin-implementation`, story S3.

## Rationale

Critic round #386's fork 8
(`docs/research/2026-10-03-386-critic-round-outcome.md`, "The forks frozen
to the tracker").

- **(a) A negation defeats R18.** For `adopt.gitignore = merged` R18
  checks that the instance's ignore file carries every entry of the
  template (`internal/verify/install.go`, `gitignoreMerged`): it reads the
  lines as a set. A later line `!/db.sqlite*` leaves every template entry
  present and R18 green while git no longer ignores the database
  (reproduced in the round: `git check-ignore` exits 1 for the database
  after the line is appended).
- **(b) `init`'s refusal for a non-regular ignore file is uncoded.** The
  refusal the round added (`internal/scaffold/scaffold.go`,
  `notRegularError`) reaches the caller as a bare error, so it exits 2 as
  an environment fault with code `error`, where §6.1 gives exit 1 to a
  call that was understood and correctly denied; and its message ends
  "remove it and run init again", a repair an existing tracker refuses
  with `exists`, while R18's message for the same file names
  `strk init --force`. The specification enumerates no token list for
  `init`, so the code needs no sentence; it is recorded here because it
  lands with (a).

## Inline delta

### Edit 1 — §7, R18's ignore-file predicate

Before:

```
`adopt.gitignore = merged` ⇒ the instance's ignore file, `.selftracked/.gitignore`, carries every entry of the template (amendment `the-ignore-file-lives-in-the-instance`:
```

After:

```
`adopt.gitignore = merged` ⇒ the instance's ignore file, `.selftracked/.gitignore`, carries every entry of the template and no line that negates one — a line that, trimmed, is `!` followed by a template entry, wherever it stands; R18 reads the file's lines and not git's verdict, so another spelling or a narrower negation of the same files (`!db.sqlite*`, `!/db.sqlite-wal`, `!*`) is a stated ceiling and goes undetected (amendment `the-ignore-file-lives-in-the-instance`:
```

### Edit 2 — §1, revision history

Before:

```
(rev 3.175) → this revision.
```

After:

```
(rev 3.175) → R18 refuses a negated ignore entry: for `adopt.gitignore =
merged` the instance's ignore file carries every template entry and no
line that negates one, the narrower negations a stated ceiling
(`r18-refuses-a-negated-ignore-entry`, §7; epic `plugin-implementation`,
story S3, task **#436**)
(rev the next free revision) → this revision.
```

## Code and tests that land with the text

- `internal/verify/install.go`, `gitignoreMerged`: a trimmed line equal to
  `!` followed by a template entry is a finding that names the line and
  the repair (`strk init --force` rewrites the file); unit cases for a
  negated entry, for a negation of something the template does not list
  (no finding) and for the unchanged green case.
- `internal/scaffold`: the non-regular refusal becomes the coded refusal
  `not-regular`, exit 1, beside `exists` and `clone`; its message ends
  "remove it and run strk init --force"; a test asserts the code, the exit
  status and the message. This also settles round #386's row V-E-5.

## Status

Accepted on the ruling below; applied 2026-10-03 as revision 3.176 by the
commit that carries this proposal; an independent verifier re-derived the
text and the code the same day. Size class: full. The text
and the code land in one commit. Review tier under
`.claude/critic-lenses.md` §0: FULL (code changes), held with story S3's
closing round (task **#445**). Later change: Edit 1's
After sentence was replaced in the specification by
`openspec/changes/r18-refuses-every-negation-line` (revision 3.180, task
**#450**): any line beginning with `!` is a finding.
Round held:
`docs/research/2026-10-04-445-critic-round-outcome.md`.

## Ratification

Owner ruling of 2026-10-03 on task **#428**, recorded in English by
meaning: the nine forks of round #386 are accepted as recommended — fork
8: (a) R18 refuses a line that negates a template entry and states the
remaining ceiling; (b) `init`'s refusal for a non-regular ignore file
gains a code beside `exists` and `clone`, exit 1, and a message naming
`strk init --force`.
