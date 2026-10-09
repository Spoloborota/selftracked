# Change: the dump's diff counts follow the header digest

Target: `docs/v0-spec.md` at revision 3.202, §8.2 and the revision
history. Revision bump: **3.203**. Size class **light**. Task **#426**,
epic `plugin-implementation`, story S6.

## Rationale

`docs/research/2026-10-03-three-risks-after-411-validated.md`, Risk 2:
since schema v2 the dump's header carries `body_sha256`, which changes
on every write, so each count in §8.2 is one line short. Measured on
2026-10-09 (`diff` of the dump before and after, added lines): a status
flip 3, `create` 3, `story done` 4, `story unblock` 3. Counted in
logical dump lines. No rule changes.

## Inline delta

### Edit 1 — §8.2

Before:

```
A status flip diffs as two lines (state row + events row in the tail).
Verbs that create entities also bump the seq header comment (one more line);
`story done` is three lines (story, worklog, events); `story unblock` is the
two-line shape with its resolution prose riding in the events line — same
```

After:

```
A status flip diffs as three lines: the header, whose `body_sha256`
changes on every write (§8.1), the state row and the events row in the
tail. A verb that creates a task or an artifact bumps its high-water
count in that same header line, so `create` is three lines too; `story
done` is four
(header, story, worklog, events); `story unblock` is the three-line
shape with its resolution prose riding in the events line — same
```

### Edit 2 — §1, revision history

Before:

```
(rev 3.202) → this revision.
```

After:

```
(rev 3.202) → the dump's diff
counts follow the header digest
(`dump-diff-counts-follow-the-header-digest`, §8.2; epic
`plugin-implementation`, story S6, task **#426**)
(rev 3.203) → this revision.
```

## Status

Accepted; applied. Size class **light**; review tier LIGHT
(`.claude/critic-lenses.md` section 0); the test-design rows
`TC-EVENT-48` and `TC-OBS-62`, `-63` and `-64` follow in the applying
commit.

## Ratification

Owner's word to file, 2026-10-03 (#426, by meaning: correct the counts
as a light amendment).
