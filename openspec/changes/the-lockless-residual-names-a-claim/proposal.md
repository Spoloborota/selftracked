# Change: the lockless residual names a claim

Target: `docs/v0-spec.md` §6.1 (the journal's second residual loss) and
the revision history. Size class **light**: wording that alters no rule,
threshold or criterion — it states the size of a loss §6.1 already
accepts. Task **#487**, epic `telemetry`, story S11.

## Rationale

`docs/research/2026-10-09-482-audit-follow-up-checks.md` section 3: with
locks unavailable, two closes merging the same claim overwrite each
other's archive and lose the claim's lines together (400, 315, 230, 400
and 230 of 400 records kept in five runs), where §6.1 says only that such
a platform "can lose lines". v0 targets POSIX, so the text is corrected,
not the code.

## Inline delta

Every Before block is one hit in `docs/v0-spec.md` (`grep -F -c`).

### Edit 1 — §6.1, the second residual loss

Before:

```
  closing the same day at once, can lose lines there. **Fail-open is
```

After:

```
  closing the same day at once, can lose lines there, up to all the
  lines of a claim two closes merge at once. **Fail-open is
```

### Edit 2 — §1, revision history

Before:

```
(rev 3.196) → this revision.
```

After:

```
(rev 3.196) → the lockless
residual names a claim: without locks two closes can lose a claim's lines
together (`the-lockless-residual-names-a-claim`, §6.1; epic `telemetry`,
story S11, task **#487**)
(rev 3.197) → this revision.
```

## Status

Drafted 2026-10-09; size class **light**; review tier **LIGHT**, no
round, class = a wording clarification that changes no rule. Accepted
2026-10-09 on the ratification below; applied as revision 3.197 by its own
commit, apart from #487's code.

## Ratification

Owner's word, 2026-10-09, by meaning: work the telemetry epic
autonomously, resolving forks by research without waiting; the finding
was filed as #487 on the owner's word of 2026-10-08 to save every
research finding to tasks.
