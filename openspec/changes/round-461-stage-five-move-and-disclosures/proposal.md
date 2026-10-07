# Change: round 461 stage-five move and disclosures

Target: `docs/v0-spec.md` — §9 stage 5, §11.4's residue, §14's criteria
bullet and the revision history; `plugin/skills/init-tracker/SKILL.md`
stage 5; `README.md` and `plugin/README.md`, the runnable-criteria row of
"What runs on your machine" (seven edits). Size class **full** (Edits 1
and 2 add a rule: the stop on an occupied destination). Tasks **#462**
and **#472** (epic `plugin-implementation`, story S4), carried out of
critic round **#461**.

## Rationale

1. **#462.** §9 stage 5 and the adoption skill move `STATE.md` with
   `git mv` alone, and a fresh adopter's `.selftracked/STATE.md` is not
   yet tracked when stage 5 runs, so the "root" answer fails as written
   (git exits 128,
   `docs/research/2026-10-07-stage-5-move-of-an-untracked-state-file-options.md:23`).
   The ruled cure
   (`docs/research/2026-10-07-round-461-owner-items-rulings.md:37`, item 1):
   `git mv` when git tracks the file, `mv` otherwise, and stop and ask
   when the destination exists, since a plain `mv` overwrites it (rulings,
   line 43).
2. **#472, S-2 and S-7.** §11.4 rebuilds `PATH` from its absolute
   components without saying those are kept, and the PreToolUse member it
   quotes runs the bare `strk` with no guard. The owner accepted both as
   stated assumptions (rulings, items 11 and 14, lines 147 and 162):
   §11.4's residue names them, and no guard is added.
3. **#472, S-8.** §14 and both READMEs present the approval record as the
   gate without its residual (rulings, item 15, line 165): one sentence
   each says what the record does not guard against.

## Inline delta

Every Before block is one hit in its file (`grep -F -c`).

### Edit 1 — `docs/v0-spec.md` §9 stage 5

Before:

```
   and written by nothing. The move is `git mv` in either direction, this
   stage's act on the adopter's answer, and the one-time move of a tracker
   that predates the default is the same command; a root `STATE.md`
```

After:

```
   and written by nothing. The move, in either direction, is this stage's
   act on the adopter's answer: `git mv` when git tracks the file, a plain
   `mv` otherwise, and when the destination already exists the stage stops
   and asks instead of moving (amendment
   `round-461-stage-five-move-and-disclosures`, task **#462**); the
   one-time move of a tracker that predates the default is the same move;
   a root `STATE.md`
```

### Edit 2 — `plugin/skills/init-tracker/SKILL.md` stage 5

Before:

```
  line, else the instance. On "root", run `git mv .selftracked/STATE.md
  STATE.md` (command shown first) and nothing else; a tracker that predates
  the default and keeps a generated root file is moved into the instance
  the same way, on "instance". Never leave both: `verify` names the root
  copy as unread (R1).
```

After:

```
  line, else the instance. On "root", move `.selftracked/STATE.md` to
  `STATE.md` (command shown first) and do nothing else: `git mv` when git
  tracks the file (`git ls-files --error-unmatch <source>` exits 0), a
  plain `mv` otherwise; when the destination already exists
  (`ls -ld <destination>` exits 0, a dangling link included), stop and
  ask instead of moving. A tracker that predates the default and keeps a
  generated root file is moved into the instance the same way, on
  "instance". Never leave both: `verify` names the root copy as unread (R1).
```

### Edit 3 — `docs/v0-spec.md` §11.4, the residue

Before:

```
of its own under such a `PATH` is the harness's.
```

After:

```
of its own under such a `PATH` is the harness's. The rebuilt `PATH` keeps
every absolute component in the user's order, so what an absolute directory
there holds runs as the user's own; and the PreToolUse member quoted above,
which carries no guard, assumes the user's `PATH` holds no empty, `.` or
other relative component: where one is present and the working directory
holds a `strk`, that working-directory `strk` runs on each `strk` Bash call
the member sees (amendment
`round-461-stage-five-move-and-disclosures`, task **#472**).
```

### Edit 4 — `docs/v0-spec.md` §14, the runnable-criteria bullet

Before:

```
  command still runs the repository's code as checked out.
```

After:

```
  command still runs the repository's code as checked out. The record
  guards against criterion text that arrives committed or imported, not
  against a process, an agent included, that can write under the git
  common directory or run `criteria add` and `criteria edit`, which
  approve the runnable text they store.
```

### Edit 5 — `README.md`, "What runs on your machine"

Before:

```
(`strk criteria approve`; the record lives outside every checkout) |
```

After:

```
(`strk criteria approve`; the record lives outside every checkout and guards against criterion text that arrives committed or imported, not against a process, an agent included, that can write under the git common directory or run `strk criteria add` and `strk criteria edit`, which approve the runnable text they store) |
```

### Edit 6 — `plugin/README.md`, "What runs on your machine"

Before and After: Edit 5's, byte for byte.

### Edit 7 — `docs/v0-spec.md:13` and the revision history

The applier takes the **next free** revision number and writes it in the
status line and in place of "next free" below.

Before:

```
→ this revision.
```

After:

```
→ round 461 stage-five move and disclosures: stage 5 moves `STATE.md` by
`git mv` only when git tracks it and stops on an occupied destination;
§11.4's residue names the kept absolute `PATH` components and the
unguarded PreToolUse member's assumption; §14 and both READMEs say what
the approval record does not guard against
(`round-461-stage-five-move-and-disclosures`, §9, §11.4, §14; epic
`plugin-implementation`, story S4, tasks **#462** and **#472**)
(rev: next free) → this revision.
```

## Status

Accepted; applied (spec 3.191). Drafted 2026-10-07; size class **full**
(adds a rule; under the 16,384-byte cap). Review tier per
`.claude/critic-lenses.md` §0: MEDIUM, class = normative contract text
(a procedure step and security disclosures); round held:
`docs/research/2026-10-07-462-472-critic-round-outcome.md`. After the
round closed, an independent verifier returned ACCEPTABLE on the text
before application, one minor taken (Edit 3: a working-directory `strk`
runs wherever the member is installed, not only once correlation is on).

## Ratification

The session's ruling on the owner's delegation of 2026-10-07 for #462,
and the owner's own word of 2026-10-07, one question each, for the three
security rows, all recorded in English by meaning in
`docs/research/2026-10-07-round-461-owner-items-rulings.md` (items 1, 11,
14 and 15): the minimal stage-5 cure, the move by `git mv` when the file
is tracked and by `mv` otherwise with a stop on an occupied destination;
accept the `PATH` assumption and name it in half a sentence of §11.4; one
§11.4 sentence that absolute components are kept; one sentence in §14 and
both READMEs that the record guards against committed or imported
criterion text, not against a process, an agent included, that can write
under the git directory. Edit 3's assumption names every other relative
component beside the signed empty and `.` ones, because the sibling
PermissionRequest member's guard (`*::*|*:[!/]*`) refuses exactly an
empty, a `.` or another relative component. Edit 3 also states the
consequence of each accepted assumption beyond the signed text (what an
absolute directory there holds runs as the user's own; and, by round
finding S-5, a working-directory `strk` runs on each `strk` Bash call
where a relative component is present and such a file exists), because an assumption stated
without its consequence leaves the reader unable to judge the risk, and
§11.4's neighbouring sentences already state theirs. Edits 4-6 also name
`criteria add` and `criteria edit` beyond the signed text, because
§6.2's `criteria` row already says they approve the runnable text they
store and the sentence would otherwise understate the boundary (round
findings D-1 and S-1); and they say "git common directory" where the
signed text says "git directory", because the record lives under the
directory `git rev-parse --git-common-dir` prints (§6.2; `Locate` in
`internal/approval/approval.go`), which for a linked worktree differs
from its git directory.
