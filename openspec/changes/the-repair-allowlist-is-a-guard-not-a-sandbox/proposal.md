# Change: the repair allowlist is a guard, not a sandbox

Target: `docs/v0-spec.md` at revision 3.177 — §11.5 and §1's history;
`plugin/README.md`, the first Limitations bullet. Size class **light**.
Task **#435**, epic `plugin-implementation`, story S3.

## Rationale

Round #386's fork 7
(`docs/research/2026-10-03-386-critic-round-outcome.md`, "The forks frozen
to the tracker"): the allowlist bounds the first word of each segment, so
a repair verb passes with any arguments; no text says whether the gate is
a security boundary. The ruling behind it makes it a mechanical guard
against an agent ignoring an instruction, with reads and edits left
working
(`openspec/changes/the-plugin-pins-the-binary-it-was-released-with/proposal.md:13-22`).
One sentence says so; no behaviour changes. The optional exclusion of `#`
is not taken: a `#` only turns the rest of the agent's own line into a
comment.

## Inline delta

### Edit 1 — §11.5

Before:

```
the first call after the repair. An internal fault of the gate, an untracked repository and a plugin
```

After:

```
the first call after the repair. The allowlist bounds what a call may
begin with, not what an allowed command does with its arguments: the gate
is a mechanical restriction on an agent that would otherwise go on with a
skewed binary, and it is not a sandbox — it does not contain a call made
to get around it, and permission rules remain that boundary. An internal fault of the gate, an untracked repository and a plugin
```

### Edit 2 — `plugin/README.md`

Before:

```
  the repair. A development build (`0.0.0-dev`, a pseudo-version, `+dirty`)
```

After:

```
  the repair. It is a guard against drift, not a sandbox: the allowed
  commands run with the arguments they are given, and permission rules
  remain the boundary. A development build (`0.0.0-dev`, a pseudo-version,
  `+dirty`)
```

### Edit 3 — §1, revision history

Before:

```
(rev 3.177) → this revision.
```

After:

```
(rev 3.177) → the repair allowlist is a guard, not a sandbox
(`the-repair-allowlist-is-a-guard-not-a-sandbox`, §11.5, light; task
**#435**)
(rev the next free revision) → this revision.
```

## Status

Accepted on the ruling below; applied 2026-10-03 as revision 3.178 by the
commit that carries this proposal; an independent verifier re-derived it
the same day. Review tier under
`.claude/critic-lenses.md` §0: LIGHT, no round, class = wording
clarification; because the sentence speaks of a hook on the security
boundary, story S3's closing round (task **#445**) reads it as well.
Round held:
`docs/research/2026-10-04-445-critic-round-outcome.md`.

## Ratification

Owner ruling of 2026-10-03 on task **#428**, by meaning: the nine forks of
round #386 are accepted as recommended — fork 7, option A: keep the
allowlist and say in §11.5 and the README that it is a guard, not a
sandbox.
