# Change: seven sentences follow the plugin amendments

Target: `docs/v0-spec.md` at revision 3.171, §1's history and §9. Size
class **light**. Task **#429**, epic `plugin-implementation`, story S3.

## Rationale

Round #386's fork 1
(`docs/research/2026-10-03-386-critic-round-outcome.md:226-241`): seven
sentences contradict the text and code beside them; each has one forced
correction and no rule changes.

## Inline delta

Each Before is one contiguous span of the target.

1 — §9, `--force`. Before:

```
**read-only** and regenerating only the derived pair and the sidecar — no
```

After:

```
**read-only** and regenerating only the derived pair, the sidecar and the
instance's own generated files named next — no
```

2 — Before:

```
The **hook scripts are the stated exception** (second-pass
addendum): `.selftracked/hooks/` is rewritten
```

After:

```
The **hook scripts and the instance's ignore file are the stated exception** (second-pass
addendum): `.selftracked/hooks/` and `.selftracked/.gitignore` are rewritten
```

3 — Before:

```
hook does not survive `--force`. In
```

After:

```
hook or to the ignore file does not survive `--force`. In
```

4 — §9 stage 3. Before:

```
   §16 names, at the exact
```

After:

```
   §11 names, at the exact
```

5 — §9. Before:

```
It prints the per-machine activation
```

After:

```
`init` prints the per-machine activation
```

6 — §9. Before:

```
`the-tracker-arrives-as-a-plugin`, realising task **#234**'s stage 1): the
```

After:

```
`the-tracker-arrives-as-a-plugin`, realising the first stage of the owner's
ruling on task **#234**): the
```

7 — §9 stage 9. Before:

```
   they name, `strk verify`
```

After:

```
   they name — stage 4's instance ignore file included, as
   `adopt.gitignore = merged` — `strk verify`
```

8 — §1, history. Before:

```
settings-fence step name the plugin's `hooks.json` as the only copy of the
quoted members, the scaffold's
```

After:

```
settings-fence step name the plugin's copies as the only copies an adopter
runs, §11.4's PreToolUse member being carried verbatim by no shipped file,
the scaffold's
```

9 — Before:

```
`the-plugin-finds-the-tracker-and-pins-its-binary`; Edit 8 and §16's
```

After:

```
`the-plugin-finds-the-tracker-and-pins-its-binary`, with the light
`the-layout-stage-offers-the-class-documents`, §9; Edit 8 and §16's
```

10 — Before:

```
(rev 3.171) → this revision.
```

After:

```
(rev 3.171) → seven sentences follow the plugin amendments
(`seven-sentences-follow-the-plugin-amendments`, §1, §9, light; task
**#429**)
(rev the next free revision) → this revision.
```

## Status

Accepted; applied 2026-10-03 as revision 3.172 by the commit that carries
this proposal. An independent verifier re-derived it the same day. Review
tier under `.claude/critic-lenses.md` §0: LIGHT, no round, class =
wording clarification.
Story S3's closing round (task **#445**) read it with its object;
round held:
`docs/research/2026-10-04-445-critic-round-outcome.md`.

## Ratification

Owner ruling of 2026-10-03 on task **#428**, by meaning: the nine forks
of round #386 are accepted as recommended; fork 1 is this one light
wording proposal.
