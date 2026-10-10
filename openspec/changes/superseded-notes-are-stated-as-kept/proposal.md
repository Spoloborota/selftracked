# Change: superseded notes are stated as kept

Target: the agent contract `plugin/skills/selftracked/references/PROMPT.md`
(the `set-status` bullet) and the revision history of `docs/v0-spec.md` at
revision 3.214. Size class **light** (wording only). Task **#335**.

## Rationale

The contract says a note `set-status` rewrites survives in the events
trail. Only a `set-status` or `reopen` note does, verbatim (§6.2's
`set-status` row);
`create` and `edit` keep a 40-rune prefix (§5.9's `detail` contract, as
amended by `exit-has-a-verb-and-the-trail-keeps-a-prefix`, whose ruling
places the full text in the dump's git history). Evidence:
`docs/research/2026-09-27-three-architectural-risks.md`, "Risk 6".

## Inline delta

### Edit 1 — PROMPT.md, the `set-status` bullet

Before:

```
    note, so pass `--note` (superseded notes survive in the events
    trail). When a task turns out to restate an OLDER open task, say so
```

After:

```
    note, so pass `--note` (a note `set-status` or `reopen` wrote
    survives verbatim in the events trail; one `create` or `edit` wrote
    keeps only a 40-rune prefix there, the full text in the dump's git
    history).
    When a task turns out to restate an OLDER open task, say so
```

### Edit 2 — §1, revision history

Before:

```
(rev 3.214) → this revision.
```

After:

```
(rev 3.214) → superseded notes are stated as kept: the agent
contract's `set-status` bullet says a superseded note survives in
the trail verbatim only when `set-status` or `reopen` wrote it, and as a prefix
otherwise (`superseded-notes-are-stated-as-kept`, the agent
contract; task **#335**)
(rev 3.215) → this revision.
```

## Status

Drafted and applied 2026-10-10; size class **light**; an independent
verifier reviews it, as the owner allowed for this run.

## Ratification

Owner ruling 2026-10-05 (#419), by meaning: the trail keeps a prefix and
the full text lives in the dump's git history. Owner ruling 2026-10-10,
by meaning: the session's changes are accepted and work continues on the
remaining questions; #335 dissolved into this wording fix.
