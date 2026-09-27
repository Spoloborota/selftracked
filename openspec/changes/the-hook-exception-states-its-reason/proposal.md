# Change: the hook's journal exception states its whole reason

## Rationale

§6.1 exempts `telemetry hook` from the journal "which would double every
correlated call" (`docs/v0-spec.md:2863-2866`). The exception covers
every invocation of the sub, refused ones included, because it is set as
soon as the sub resolves (`internal/cli/dispatch.go:197`). The stated
reason covers only the well-formed call. The other half of the reason is
that the sub is never invoked by hand (`internal/verb/help_session.go:124-125`).
The owner ruled to keep the rule and complete its reason (task #358;
`docs/research/2026-09-27-telemetry-residue-options.md`, section #358).
No rule changes.

## Inline delta

### Edit 1 — `docs/v0-spec.md:2863-2866` (§6.1)

Before:

```
- **Every invocation is journalled** (amendment
  `the-binary-keeps-a-journal-of-every-invocation`), except
  `telemetry hook`'s own (§11.4), which would double every correlated
  call. The binary writes
```

After:

```
- **Every invocation is journalled** (amendment
  `the-binary-keeps-a-journal-of-every-invocation`), except
  `telemetry hook`'s own (§11.4), refused ones included: it is never
  invoked by hand, and journalling it would double every correlated
  call. The binary writes
```

### Edit 2 — the revision history

`docs/v0-spec.md:13` and the history paragraph's tail. Applied after
`the-telemetry-verb-never-migrates`; the applier bumps the Status line to
the next free revision and replaces the tail's final `→ this revision.`
with the text below, both places matching.

Before:

```
→ this revision.
```

After:

```
→ the hook's journal exception states its whole reason: `telemetry
hook` is never invoked by hand, refused calls included
(`the-hook-exception-states-its-reason`, §6.1; task **#358**, epic
`telemetry`) (rev <next free>) → this revision.
```

## Status

Accepted; applied (spec 3.156). Drafted 2026-09-27; size class **light** (spec text only). Review tier
under `.claude/critic-lenses.md` §0: LIGHT, no round, class = a wording
clarification that changes no rule.

## Ratification

2026-09-27 — the owner ratified this proposal as drafted.

Owner ruling 2026-09-27, by meaning: keep the exception whole and apply
this wording fix of its stated reason, as recommended.
