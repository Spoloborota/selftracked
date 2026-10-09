# Change: the working loop narrows to the tracker

Target: `docs/v0-spec.md` at revision 3.206 — §8.3, §11.3 and the revision
history. Revision bump: **3.207**. Size class **full** (it changes
what the loop asks of an agent). Task **#418** (part 2), epic
`plugin-implementation`, story S6.

## Rationale

`docs/research/2026-10-03-adoption-friction-group-c-contract-and-permissions.md`,
finding 4: the working contract reaches every piece of work in a
tracked repository, not only tracker writes. Three of its imperatives
go further than the tracker needs: the story branch "stops for the
owner" even when the owner is the person who asked for the work in the
conversation; work matching nothing is "put to the owner" before the
first write; and every session owes a bookkeeping commit, also one that
wrote nothing. The owner accepted option A (done, part 1) and then C:
the owner's own chat request authorizes the story, unmatched work
becomes a `create`, and the commit is due after a session that wrote the
tracker. Option B, an opt-in governance profile, was rejected by the
owner's ruling of 2026-10-03.

## Inline delta

### Edit 1 — §11.3, the bookkeeping commit

Before:

```
--gate …` → at epic end `epic close` → **end every session with a
bookkeeping commit** (the dump refreshed by the session's last write must
reach git — §8.3). **Work that did not come from `ready[]`** — an owner's
```

After:

```
--gate …` → at epic end `epic close` → **end every session that wrote
the tracker with a bookkeeping commit** (the dump refreshed by the
session's last write must reach git — §8.3; a session that wrote nothing
owes none). **Work that did not come from `ready[]`** — an owner's
```

### Edit 2 — §11.3, who authorizes a story

Before:

```
advancing an ACTIVE epic's goal is a story under it, and **opening one is
a scope change the owner authorizes**, never the implementing agent;
anything else is a task; work matching no existing task, story or epic is
named out loud before the first write. Of that last case v0 mechanizes
```

After:

```
advancing an ACTIVE epic's goal is a story under it, and **opening one is
a scope change the owner authorizes**, never the implementing agent on
its own initiative — an owner's request in the conversation is that
authorization, so the loop stops only for work the agent starts itself
(amendment `the-working-loop-narrows-to-the-tracker`); anything else is
a task; work matching no existing task, story or epic becomes a `create`,
named out loud before the first write. Of that last case v0 mechanizes
```

### Edit 3 — §8.3, the commit that carries the last write

Before:

```
write of a session rides in the *next* commit; the skill therefore ends every
session with a bookkeeping commit (§11.3), and `verify` reports a dirty dump.
```

After:

```
write of a session rides in the *next* commit; the skill therefore ends every
session that wrote the tracker with a bookkeeping commit (§11.3), and
`verify` reports a dirty dump.
```

### Edit 4 — §1, revision history

Before:

```
(rev 3.206) → this revision.
```

After:

```
(rev 3.206) → the working loop
narrows to the tracker: an owner's request authorizes its story,
unmatched work becomes a `create`, and the bookkeeping commit follows a
session that wrote the tracker (`the-working-loop-narrows-to-the-tracker`,
§8.3, §11.3; epic `plugin-implementation`, story S6, task **#418**)
(rev 3.207) → this revision.
```

Non-spec text follows the same three points: the working-loop skill's
steps 3 and 6 and the agent contract's "Where new work goes" and its
bookkeeping-commit sentence. The rule text the session hook prints
(§11.2, `plugin/hooks/rule.txt`) keeps "End every session with a
bookkeeping commit so the dump refreshed by your last write reaches
git": it is pinned with §11.2's quote, and a session with no write has
no refreshed dump to carry.

## Status

Accepted; applied. Drafted 2026-10-09; size class **full**; review tier
by `.claude/critic-lenses.md` section 0, replaced on the owner's word of
2026-10-09 by an independent verifier under the main loop's
adjudication; outcome in the dated document the applying commit names.

## Ratification

Owner ruling, 2026-10-03, by meaning: finding 4 accepted, options A then
C; no opt-in governance profile (#418). Owner's word, 2026-10-09, by
meaning: work autonomously and replace full critic rounds with
independent verifiers.
