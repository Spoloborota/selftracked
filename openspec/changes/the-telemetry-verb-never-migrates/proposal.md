# Change: the telemetry verb never migrates

## Rationale

§8.6 starts every verb with the version gate: (i) the tracked dump's
header against the binary, then (ii) the database's `user_version`,
where "older triggers migration" (`docs/v0-spec.md:3734-3738`). `load`
alone skips comparison (ii) (`:3739-3742`;
`internal/migrate/cligate.go:24-28`). §11.4's `telemetry hook` is a
`telemetry` sub, so the first `strk` call after a binary upgrade can
migrate the database inside that hook (task #357; round #352's Q2 and
finding H-1, `docs/research/2026-09-27-352-critic-round-outcome.md:88-94`).

Three facts make that migration pointless and slightly harmful
(`docs/research/2026-09-27-telemetry-residue-options.md`, section #357):

- No `telemetry` sub opens the database
  (`internal/verb/telemetry.go:26-29`). Comparison (ii) therefore has no
  subject in this verb, which is the reason `load` already skips it.
- The migration notice goes to stderr
  (`internal/migrate/cligate.go:38`), and the settings command discards
  the hook's stderr (`docs/v0-spec.md:4825-4826`). A migration the hook
  runs is announced to nobody.
- The hook runs under a 5-second timeout. A kill between the migration's
  commit and its rename leaves the `-K` mark, and every verb but `load`
  then refuses (`docs/v0-spec.md:3786-3789`).

The `telemetry` verb keeps comparison (i): the forward-only refusal
costs it nothing, and §8.6's "every verb begins with the version gate"
stays true. The mode is keyed by verb, as `CLIGate` keys it
(`internal/migrate/cligate.go:17-29`), so it covers every `telemetry` sub.
Each of them is database-free by the first fact above.

`load`'s mode returns before `user_version` is read
(`internal/migrate/gate.go:93-99`), so it also passes over the
persisting `-K` mark that the check at `gate.go:117-120` refuses. §8.6 names
`load` as the one verb a persisting mark does not stop
(`docs/v0-spec.md:3786-3789`), so that sentence names `telemetry` too
(Edit 2). The consequence follows from the ruling: refusing on the mark
would mean opening the database to read its `user_version`, which the
ruling excludes. And a mark carries no risk for a verb that never touches
the database.

## Inline delta

### Edit 1 — `docs/v0-spec.md:3739-3742` (§8.6, the gate)

Before:

```
  clone has no DB to gate: (i), then rebuild — and `load`'s gate skips
  comparison (ii) **always**, precisely so `load --force` stays reachable
  as the recovery the persisting-mark refusal below names; a refusal whose
  named exit is itself gated would be a lock with the key inside). The
```

After:

```
  clone has no DB to gate: (i), then rebuild — and `load`'s gate skips
  comparison (ii) **always**, precisely so `load --force` stays reachable
  as the recovery the persisting-mark refusal below names; a refusal whose
  named exit is itself gated would be a lock with the key inside). The
  `telemetry` verb's gate, every sub included, is (i) alone, as `load`'s
  is: none of its subs opens the database, so (ii) has no subject, and a
  migration run inside §11.4's hook would go unannounced and could be cut
  by its timeout (amendment `the-telemetry-verb-never-migrates`). The
```

### Edit 2 — `docs/v0-spec.md:3786-3790` (§8.6, the persisting mark)

Before:

```
  another process may be migrating — retry. A persisting mark (a crash
  between commit and rename, or a swap in flight) makes every verb **but
  `load`** refuse exit 2 with a retryable message naming `load --force` as
  the last-resort rebuild — `load`'s gate skips the `user_version`
  comparison so the named recovery stays reachable (amendment
```

After:

```
  another process may be migrating — retry. A persisting mark (a crash
  between commit and rename, or a swap in flight) makes every verb **but
  `load` and `telemetry`** refuse exit 2 with a retryable message naming
  `load --force` as the last-resort rebuild — `load`'s gate skips the
  `user_version` comparison so the named recovery stays reachable, and
  `telemetry`'s skips it because none of its subs opens the database
  (amendment
```

### Edit 3 — `docs/v0-spec.md:4839-4841` (§11.4, the two hooks)

Before:

```
`off`'s). Any §6.1 off switch silences both. The
command exits 0 whatever `strk` does, so a binary without the subverb
blocks nothing.
```

After:

```
`off`'s). Any §6.1 off switch silences both. The
command exits 0 whatever `strk` does, so a binary without the subverb
blocks nothing, and it never migrates the database: `telemetry`'s
version gate is §8.6's comparison (i) alone.
```

### Edit 4 — the revision history

`docs/v0-spec.md:13` and the paragraph's tail at `:1832`. The applier
bumps the Status line to the next free revision and appends the
paragraph below, both places matching.

Before:

```
`schema-review`) (rev 3.154) → this revision.
```

After:

```
`schema-review`) (rev 3.154) → the telemetry verb never migrates:
`telemetry`'s version gate, `telemetry hook` included, is the newer-dump
comparison alone, as `load`'s is, so the first call after an upgrade
never migrates the database inside §11.4's hook
(`the-telemetry-verb-never-migrates`, §8.6, §11.4; task **#357**, epic
`telemetry`) (rev <next free>) → this revision.
```

## Status

Accepted; applied — the spec text at revision 3.155, the code in a later
commit. Drafted 2026-09-27; size class **full** (the applying change touches
code and tests: `internal/migrate/cligate.go` gains the `telemetry`
case, and a test pins that no `telemetry` sub migrates a database behind
schema and that a sub opening it and reporting the failure is caught; a
sub that opened it and swallowed the error would still pass). Review tier
under `.claude/critic-lenses.md`
§0: FULL (the dispatcher's gate). The round has not run yet; its dated
outcome document under `docs/research/` is named here when it closes.
The spec text is verified independently before it is applied.

## Ratification

2026-09-27 — the owner ratified this proposal as drafted.

Owner ruling 2026-09-27, by meaning: option C of the options research is
accepted as recommended — the `telemetry` verb takes `load`'s gate mode,
keeping the newer-dump check and never opening or migrating the
database.
