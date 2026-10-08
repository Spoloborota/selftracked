# Change: the journal record drops the hook keys

Target: `docs/v0-spec.md` at revision 3.191 — §6.1 (the help page's flag
list, the journal bullet's exemption, `record_shape`, `corr`, the trace
context's switches), §6.2's `telemetry` row, §8.6's `telemetry` gate,
§9's working-contract bullet, the revision history. Revision bump: **the
next free revision** at application. Size class **full**. Pack of three,
this one second, after `the-correlation-hook-retires`, whose Rationale,
code obligations and ruling it shares. Task **#481**, epic `telemetry`,
story S10.

## Rationale

With §11.4's rewrite gone (`the-correlation-hook-retires`), nothing
produces `--x-corr`: the flag, the record keys it fed, the `hook` and
`correlation` subs, and the status lines that measured the hook's
coverage describe nothing. The trace context, which carried every agent
record the hook did and 2289 more
(`docs/research/2026-10-08-377-correlation-hook-fate.md`, section 1),
stays as `corr`'s only source. Records already written keep their keys;
the analysis reads them as JSON.

## Inline delta

### Edit 1 — §6.1, a sub's help page

Before:

```
  marker, the §6.2 signature, each positional, every flag its FlagSet
  declares with its description (`--json` included) except §11.4's
  hidden `--x-corr`, at least one
```

After:

```
  marker, the §6.2 signature, each positional, every flag its FlagSet
  declares with its description (`--json` included), at least one
```

### Edit 2 — §6.1, the journal bullet's exemption

Before:

```
- **Every invocation is journalled** (amendment
  `the-binary-keeps-a-journal-of-every-invocation`), except
  `telemetry hook`'s own (§11.4), refused ones included: it is never
  invoked by hand, and journalling it would double every correlated
  call. The binary writes
```

After:

```
- **Every invocation is journalled** (amendment
  `the-binary-keeps-a-journal-of-every-invocation`), refused ones
  included. The binary writes
```

### Edit 3 — §6.1, `record_shape`

Before:

```
  inside a verb. The record carries one top-level integer,
  `record_shape`, naming the shape it follows — **3** for the shape
  stated here, **2** for it without `corr`'s `trace` and `span` and
  `env`'s `TRACEPARENT`, a record without the field being shape 1 — and then
```

After:

```
  inside a verb. The record carries one top-level integer,
  `record_shape`, naming the shape it follows — **4** for the shape
  stated here, **3** for it with `corr` also open to `call`, `turn`,
  `agent`, `role` and `role_key` from the retired `--x-corr`, **2** for shape 3 without
  `corr`'s `trace` and `span` and
  `env`'s `TRACEPARENT`, a record without the field being shape 1 — and then
```

### Edit 4 — §6.1, `corr`

Before:

```
  source), `caller` (hook · claude · tty · other), `corr` (present when
  a valid `--x-corr` (§11.4) was given or a valid trace context was
  inherited, each key absent when its source did not give it: from
  `--x-corr`, `call`, `turn` and `agent`, `digest12` of the harness's
  tool-use, prompt and agent ids, `agent` absent in the main loop;
  `role`, one of `Explore` · `Plan` · `general-purpose` · `claude` ·
  `statusline-setup` · `claude-code-guide` · `plugin` (a value holding
  `:`) · `custom` · `invalid` (outside §11.4's charset or cap); and
  `role_key`, `digest12` of the raw role, for `plugin` and `custom`
  only; from the trace context, `trace` and `span`, `digest12` of its
  trace id and span id — advisory fields, a caller being able to type
  the flag or set the variable),
```

After:

```
  source), `caller` (hook · claude · tty · other), `corr` (present when
  a valid trace context was inherited: `trace` and `span`, `digest12` of
  its trace id and span id — advisory fields, a caller being able to set
  the variable),
```

### Edit 5 — §6.1, the trace context's switches

Before:

```
  each tool call. It is read under the journal's switches alone, never
  §11.4's, whatever the caller kind, and validated as written, nothing
```

After:

```
  each tool call. It is read under the journal's switches alone,
  whatever the caller kind, and validated as written, nothing
```

### Edit 6 — §6.2, the `telemetry` row (five spans of one table line)

Before → After, each span unique in the line:

```
`tail [--since REF] [--verb V] [--limit N]` · `correlation on\|off` · `hook` |
→
`tail [--since REF] [--verb V] [--limit N]` |
```

```
record is dropped, and §11.4's correlation — `on (env)`, `on (marker)` or `off`, an environment source being seen only by the process it was set for — whether today's file holds a record carrying §11.4's `corr` keys, the share of today's `caller=claude` records without them, the share of today's
→
record is dropped, and the share of today's
```

```
is never warned — and the count of permission requests met by rewritten calls, with the remedy beside a non-zero count; under
→
is never warned; under
```

```
set the persisted switch; `correlation on`/`off` create or remove §11.4's marker, never the variable, `on` printing §11.4's recipe; `hook` is §11.4's handler, never typed; `path` prints
→
set the persisted switch; `path` prints
```

```
`on`, `off`, `correlation`, `hook` and `clear` write
→
`on`, `off` and `clear` write
```

### Edit 7 — §8.6, the `telemetry` gate

Before:

```
  is: none of its subs opens the database, so (ii) has no subject, and a
  migration run inside §11.4's hook would go unannounced and could be cut
  by its timeout (amendment `the-telemetry-verb-never-migrates`).
```

After:

```
  is: none of its subs opens the database, so (ii) has no subject
  (amendment `the-telemetry-verb-never-migrates`).
```

### Edit 8 — §9, the working contract's caller bullet

Before:

```
  journal records that traffic as `hook` and not as the agent's. It
  tells the agent never to type `--x-corr`, and to report, not retry,
  a refused call whose text shows §11.4's rewrite.
```

After:

```
  journal records that traffic as `hook` and not as the agent's.
```

### Edit 9 — §1, revision history

Before:

```
(rev the revision `the-correlation-hook-retires` assigns) → this revision.
```

After:

```
(rev the revision `the-correlation-hook-retires` assigns) → the journal
record drops the hook keys: `corr` holds the trace context alone,
`record_shape` 4, the `hook` and `correlation` subs and their status
lines removed, `--x-corr` no longer a flag
(`the-journal-record-drops-the-hook-keys`, §6.1, §6.2, §8.6, §9; epic
`telemetry`, story S10, task **#481**)
(rev the next free revision) → this revision.
```

## Status

Drafted 2026-10-08; size class **full**; review tier **FULL**, the
pack's one round. Pack order: 2 of 3; Edit 9's Before is the history
line pack member 1 leaves. Accepted 2026-10-08 on the
ratification below; applied as revision 3.193 by the commit that carries
the pack and its code. The owner replaced the FULL round with
independent verifiers under the main loop's adjudication (2026-10-08):
`docs/research/2026-10-08-481-verifier-review-outcome.md`.

## Ratification

Owner ruling, 2026-10-08, by meaning: option R1 of
`docs/research/2026-10-08-377-correlation-hook-fate.md` — retire the
hook. Beyond the ruling, this text decides: `record_shape` moves to 4,
so a reader tells a record that could carry the hook keys from one that
cannot; a typed `--x-corr` is refused as any unknown flag is, since the
working contract no longer names it.

The owner ratified the pack's text and the decisions beyond the
ruling stated above as drafted, 2026-10-08, by meaning.
