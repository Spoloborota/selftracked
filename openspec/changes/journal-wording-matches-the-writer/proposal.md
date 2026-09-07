# Change: journal wording matches the writer

## Rationale

The 2026-09-07 verification of the journal writer (epic `telemetry` S2,
commit `f45ee22`) found the writer itself sound — it follows owner ruling
J-1 and §6.1's own wording — but three sentences elsewhere in the spec
describe it the other way.

**E1** — §14 (`docs/v0-spec.md:4665-4667`) says the journal "never
records an absolute path," beside its own line above saying the journal
"records flag values, positionals, ... whatever was typed." `inv.repo`
is a basename, "never the path itself," under owner ruling J-1
(`internal/telemetry/record.go:212-221`; recommendation (α),
`docs/research/2026-09-03-journal-schema-and-loader.md:834-841`: values
recorded, redaction at the export door). But `cmd.flags`/`positionals`
carry a caller-typed value verbatim, path included
(`internal/telemetry/record.go:224-238`; `internal/cli/dispatch.go:187-192`
`flagsAsSet`). §6.1 already scopes "never an absolute path" to `inv`
alone (`docs/v0-spec.md:2674`); §14 must say the same.

**E2** — §6.1 (`docs/v0-spec.md:2690-2692`) says the session key "is
`CLAUDE_CODE_SESSION_ID`," i.e. the variable's own value, which §14
forbids. The writer records a 12-hex SHA-256 digest instead
(`internal/telemetry/detect.go:98-101,108-117,119-126`,
`sessionKeyChars` at `:37-40`).

**E3** — §6.1 (`docs/v0-spec.md:2672`) says the record nests "exactly
two levels," but `cmd.flags` is a map of flag name to value
(`internal/telemetry/record.go:232`; `dispatch.go:192`), one level
deeper — forced by the same sentence's "flag names with their values."

## Inline delta

### Edit 1 — `docs/v0-spec.md:4665-4667` (§14)

Before:

```
  `dump.sql`, `STATE.md` or any tracked file, and never
  records an absolute path, an environment variable's value, the
  instance salt or a verb's output — so the bullet above stays true of
```

After:

```
  `dump.sql`, `STATE.md` or any tracked file, and its own fields never
  carry an absolute path (`inv.repo` is a basename — §6.1), an
  environment variable's value, the instance salt or a verb's output; a
  value the caller typed into a flag or a positional is recorded as
  typed, redacted only at export (§17) — so the bullet above stays true of
```

### Edit 2 — `docs/v0-spec.md:2690-2692` (§6.1, session key)

Before:

```
**The session key** is
  `CLAUDE_CODE_SESSION_ID` when present, else the parent pid and the
  date, else empty, its source recorded beside it
```

After:

```
**The session key** is
  a digest of `CLAUDE_CODE_SESSION_ID` when present, else the parent pid
  and the date, else empty, its source recorded beside it
```

### Edit 3 — `docs/v0-spec.md:2672` (§6.1, nesting)

Before:

```
Seven groups, nested exactly two levels: `inv` (id,
```

After:

```
Seven groups, nested two levels except the `flags` map inside `cmd`,
  one level deeper, forced by "flag names with their values" below:
  `inv` (id,
```

### Edit 4 — the revision history

`docs/v0-spec.md:13` and the paragraph's tail at `:1721`. The applier
bumps the Status line by one and appends the paragraph below — 3.142 if
this lands next, else the next free number, both places matching.

Before:

```
epic `stabilization`) (rev 3.141) → this revision.
```

After:

```
epic `stabilization`) (rev 3.141) → journal wording matches the writer:
§14's blanket "never records an absolute path" is narrowed to the
journal's own fields, the session key is recorded as a digest per §14's
own rule, and §6.1's "nested exactly two levels" excepts the `cmd.flags`
map
(`journal-wording-matches-the-writer`, §6.1, §14; epic `telemetry`) (rev
3.142) → this revision.
```

## Status

Drafted 2026-09-07; size class **light**. Review tier per
`.claude/critic-lenses.md` §0: **LIGHT — no round**, object class "a
wording clarification that changes no rule, threshold or criterion."
Task **#277**'s pack-wide postponement covers only the pack's
FULL/MEDIUM amendments; it is moot here, LIGHT holding no round
regardless. Not yet ratified.

## Ratification

Pending the owner's ruling.
