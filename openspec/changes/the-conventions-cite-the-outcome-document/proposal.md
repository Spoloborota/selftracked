# The Conventions bullet cites the outcome document

## Rationale

`.claude/CLAUDE.md:87` still told a worklog `gate`/`review` entry to cite "a
round's ledger" as one of its two citable homes. `.claude/critic-lenses.md:31-32`
already carries the corrected form — "a proposal's status names the round's
dated outcome document under `docs/research/`" — and ADR 0004
(`docs/decisions/0004-the-tier-rule-is-executable-from-tracked-files.md:37-38`)
states the same decision: "A proposal's status names the round's dated
outcome document under `docs/research/`…", explicitly superseding the
"ledger path" form because a ledger path resolves only inside a gitignored
directory and is not checkable from tracked files. `.claude/CLAUDE.md:87` was
the one remaining live rule text still naming the superseded form; the fix
brings it in line with the wording already ratified in the other two homes.

## Inline delta

### `.claude/CLAUDE.md` — Conventions bullet

Before:

```
- A worklog `gate` or `review` entry cites the file that holds the
  evidence (a dated document under `docs/research/`, a round's ledger)
  rather than restating it.
```

After:

```
- A worklog `gate` or `review` entry cites the file that holds the
  evidence (a dated document under `docs/research/`, or a round's dated
  outcome document under the same directory) rather than restating it.
```

## Status

Drafted and applied 2026-09-15; size class **full** (the bullet is rule
text, so `openspec/README.md`'s light class does not fit, though the byte
count is small). Review tier per `.claude/critic-lenses.md` §0: MEDIUM,
round replaced by the sweep of rule (a); class = normative rule text.

## Ratification

No new ruling: the change aligns a second rule home with the correction
already recorded in ADR 0004
(`docs/decisions/0004-the-tier-rule-is-executable-from-tracked-files.md`);
accepted by the main loop as a consistency fix in batched mode.
