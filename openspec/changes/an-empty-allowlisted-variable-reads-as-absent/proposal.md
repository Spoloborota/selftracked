# Change: an allowlisted variable set to the empty string reads as absent

## Rationale

§6.1 gives `env` "a boolean presence" (`docs/v0-spec.md:2926-2927`) and
says a rejected `TRACEPARENT` "shows as the variable present"
(`docs/v0-spec.md:2948-2949`). An empty value fails the grammar, so the
text can be read to make it present. The code reports presence only for a
non-empty value, and it does so for every name on the allowlist
(`internal/telemetry/detect.go:58`). A test already pins an empty
`TRACEPARENT` as absent (`internal/telemetry/telemetry_test.go:1473`).
Round #375 raised this reading as P-1 and R-1 and refuted it as a code
defect (`docs/research/2026-09-28-375-critic-round-outcome.md`, "Spec-delta
candidates for the owner"). The owner ruled to state the existing rule
(task #379). No rule changes.

## Inline delta

### Edit 1 — `docs/v0-spec.md:2926-2927` (§6.1)

Before:

```
  and `env` (a closed allowlist of variable **names** with a boolean
  presence, never a value). Every field is bounded by the schema, never
```

After:

```
  and `env` (a closed allowlist of variable **names** with a boolean
  presence, never a value; a variable set to the empty string reads as
  absent). Every field is bounded by the schema, never
```

### Edit 2 — `docs/v0-spec.md:2948-2949` (§6.1)

Before:

```
  nothing else; `env`'s allowlist names `TRACEPARENT`, so a rejected
  value shows as the variable present with no `span`. **Storage** is
```

After:

```
  nothing else; `env`'s allowlist names `TRACEPARENT`, so a rejected
  non-empty value shows as the variable present with no `span`, and an
  empty one as the variable absent. **Storage** is
```

### Edit 3 — the revision history

`docs/v0-spec.md:13` and the history paragraph's tail. The applier bumps
the Status line to the next free revision and replaces the tail's final
`→ this revision.` with the text below, both places matching.

Before:

```
→ this revision.
```

After:

```
→ an allowlisted variable set to the empty string reads as absent in
`env`, so an empty `TRACEPARENT` is not a rejected value
(`an-empty-allowlisted-variable-reads-as-absent`, §6.1; task **#379**,
epic `telemetry`) (rev <next free>) → this revision.
```

## Status

Accepted; applied (spec 3.158). Drafted 2026-09-28; size class **light** (spec text only).
Review tier under `.claude/critic-lenses.md` §0: LIGHT, no round, class =
a wording clarification that changes no rule.

## Ratification

2026-09-28 — the owner accepted the recommendations of round #375's
closure report.

Owner ruling 2026-09-28, by meaning: take option A, one clarification in
§6.1 that an empty value reads as absent, as for the whole allowlist; the
code stays as it is.
