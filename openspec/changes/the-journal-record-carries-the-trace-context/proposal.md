# Change: the journal record carries the trace context

Target: `docs/v0-spec.md` §6.1 (the journal bullet), §6.2 (the
`telemetry` row), §14 (the journal bullet), the revision history. Story
S9, epic `telemetry`; tasks #371, #372, #373. Line numbers are of
revision 3.156.

## Rationale

S8's hook correlates 14 of 1139 real Bash calls that invoke `strk`,
because it rewrites only a simple command
(`docs/research/2026-09-28-correlation-coverage-options.md:88-93`). A
harness with tracing on hands every process of a tool call its identity
in `TRACEPARENT`, whose span id is that call's execution span in the
OpenTelemetry stream (`docs/research/2026-09-28-trace-context-correlation.md:42-60`).
The owner ruled T1 with T3 of that document on 2026-09-28 (#370): the
binary records the trace context, and the hook stays until the new
records show whether it still adds anything (#377).

1. **Where the variable is set** (#371,
   `docs/research/2026-09-28-s9-traceparent-experiments.md`, "the
   experiments"): in every process of a Bash call, nested, background,
   sandboxed and in subagents at depth two; in hook commands as the
   turn's span; nowhere with tracing off or behind a custom base URL
   without the propagation switch (section 1, cases 1-17).
2. **Shape and rules** (#372,
   `docs/research/2026-09-28-s9-record-shape-options.md`, "the
   options"): twelve of thirteen questions dissolve (its section 1):
   `digest12` keys `corr.trace` and `corr.span` (Q1, Q2); no flags (Q3);
   `TRACEPARENT` joins `env`'s allowlist, so a rejected value is visible
   (Q4); the W3C grammar applied strictly (Q5); `record_shape` 3,
   because §6.1 defines the number as naming the stated shape (Q6);
   disjoint from `--x-corr`'s keys (Q7); every caller kind (Q8); the
   journal's switches, not §11.4's (Q9); §14's one exception extended
   (Q10); a `status` line, the two existing corr measures narrowed to the
   hook's keys (Q11). The analysis join rule (Q13) belongs to #355, not
   to the spec.
3. **The coverage warning** (Q12, options section 3): the owner ruled
   option C (warn only on evidence that tracing is on) and added that a
   user with telemetry off must never be warned, so the warning also
   requires the journal to be on (Edit 4).

## Inline delta

Where an After below is part of a §6.2 table cell, it is one line.

### Edit 1 — §6.1, the shape number (`docs/v0-spec.md:2879-2880`)

Before:

```
  `record_shape`, naming the shape it follows — **2** for the shape
  stated here, a record without the field being shape 1 — and then
```

After:

```
  `record_shape`, naming the shape it follows — **3** for the shape
  stated here, **2** for it without `corr`'s `trace` and `span` and
  `env`'s `TRACEPARENT`, a record without the field being shape 1 — and then
```

### Edit 2 — §6.1, the `corr` group (`docs/v0-spec.md:2886-2894`)

Before:

```
  source), `caller` (hook · claude · tty · other), `corr` (present only
  when a valid `--x-corr` (§11.4) was given, each key absent when not
  given: `call`, `turn` and `agent`, `digest12` of the harness's
  tool-use, prompt and agent ids, `agent` absent in the main loop;
  `role`, one of `Explore` · `Plan` · `general-purpose` · `claude` ·
  `statusline-setup` · `claude-code-guide` · `plugin` (a value holding
  `:`) · `custom` · `invalid` (outside §11.4's charset or cap); and
  `role_key`, `digest12` of the raw role, for `plugin` and `custom`
  only — advisory fields, a caller being able to type the flag),
```

After:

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

### Edit 3 — §6.1, the trace context (`docs/v0-spec.md:2926-2928`)

Before:

```
  and the date, else empty, its source recorded beside it; that variable is
  undocumented and never required, gap-based sessionization being the
  backstop. **Storage** is
```

After:

```
  and the date, else empty, its source recorded beside it; that variable is
  undocumented and never required, gap-based sessionization being the
  backstop. **The trace context** is `TRACEPARENT`, the W3C Trace
  Context carrier a harness with tracing on sets in the processes of
  each tool call. It is read under the journal's switches alone, never
  §11.4's, whatever the caller kind, and validated as written, nothing
  trimmed or case-folded: at most 256 bytes; the version two lowercase
  hex digits other than `ff`, version `00` exactly 55 characters in four
  `-`-separated fields, a higher version at least those four; the trace
  id 32 and the span id 16 lowercase hex characters, neither all zeros;
  the flags two lowercase hex digits, not recorded. `TRACESTATE` is not
  read. A value that fails leaves `trace` and `span` absent and changes
  nothing else; `env`'s allowlist names `TRACEPARENT`, so a rejected
  value shows as the variable present with no `span`. **Storage** is
```

### Edit 4 — §6.2, the `telemetry` row (`docs/v0-spec.md:3100`)

Before (a fragment of the one-line cell):

```
whether today's file holds a `corr` group, the share of today's `caller=claude` records without one, and the count of permission requests met by rewritten calls,
```

After:

```
whether today's file holds a record carrying §11.4's `corr` keys, the share of today's `caller=claude` records without them, the share of today's `caller=claude` records without `corr.span` (§6.1's trace context) — followed by a warning line when the journal is on, `status`'s own environment carries a valid `TRACEPARENT`, today's file holds `caller=claude` records and none of them carries `span`, so a machine with the journal or tracing off is never warned — and the count of permission requests met by rewritten calls,
```

### Edit 5 — §14, the journal bullet (`docs/v0-spec.md:5017-5019`)

Before:

```
  typed, redacted only at export (§17), except `--x-corr`, which §6.1
  records only as `corr`'s bounded values — so the bullet above stays true of
  it. It is the owner's to read, to delete (`telemetry clear`) and to
```

After:

```
  typed, redacted only at export (§17), except `--x-corr` and
  `TRACEPARENT`, which §6.1 records only as `corr`'s bounded values — so
  the bullet above stays true of them. It is the owner's to read, to delete (`telemetry clear`) and to
```

### Edit 6 — the revision history (`docs/v0-spec.md:13`, `:1840`)

Line 13 becomes the next free revision. Before (line 1840):

```
`telemetry`) (rev 3.156) → this revision.
```

After (N being the next free revision):

```
`telemetry`) (rev 3.156) → the journal record carries the trace context:
§6.1 records `digest12` of `TRACEPARENT`'s trace id and span id as
`corr.trace` and `corr.span` under a strict W3C reading, `env` names the
variable, and the shape moves to 3; `telemetry status` separates the
hook's coverage from the trace context's
(`the-journal-record-carries-the-trace-context`, §6.1, §6.2, §14; story
S9, epic `telemetry`) (rev N) → this revision.
```

## Status

Accepted; applied — see the applying commit. Size class: full. Review
tier under `.claude/critic-lenses.md` §0: FULL — the change reaches the
dispatcher's journal record; the round is #375, over the implementation,
held: `docs/research/2026-09-28-375-critic-round-outcome.md`.
Applying it touches `internal/telemetry` (the reader and validator, the
allowlist, `corr`'s two keys, the shape number, the day-file counts) and
`internal/verb` (`telemetry status` and its help page) with their tests
(#374). The S8 hook, its flag and §11.4 are unchanged (T3); their fate
is #377.

## Ratification

2026-09-28 — the owner ratified this proposal and ruled Q12 as the
recommended option C, adding that a user whose telemetry is not on must
receive no warning at all (recorded by meaning).

Rulings already given, recorded by meaning: 2026-09-28 — the binary
records the harness's trace context and the S8 hook stays until the new
records exist (T1 with T3, #370); the second analysis runs on the new
scheme (#355); options research and experiments come before the
amendment.
