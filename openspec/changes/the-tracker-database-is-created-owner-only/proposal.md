# Change: the tracker database is created owner-only

## Rationale

Task #329. The tracker database is created by two paths, and neither sets
its mode today:

- **`load` and the migration rebuild** share one function,
  `internal/load/build.go` `Build`, called from `internal/load/verb.go`
  (`land`) and `internal/migrate/gate.go` (`rebuildCurrent`). It makes a
  temp file with `os.CreateTemp` (mode 0600), then removes it so SQLite
  can create its own, and SQLite recreates the path at the OS default
  under the process umask. §8.6 already states the opposite
  (`docs/v0-spec.md:3571`): the fresh database is built "in a temp file,
  which lands at mode 0600 — the temp-file API's mode, surviving the
  rename". The fix keeps the temp file SQLite then fills; that part is
  code catching up with an existing clause and needs no amendment.
- **`init`** (`internal/scaffold/scaffold.go` `buildDatabase`) opens the
  path with `schema.Open` and SQLite creates the file at the OS default
  under the umask. No section of the spec states a mode for the database
  `init` creates, so stating one is added scope (non-negotiable 2), and it
  is stated here before the code relies on it.

The fix for `init` creates the file at 0600 with `O_EXCL` before SQLite
opens it; opening an existing empty file reuses that file and its mode.
The tracker's other owner-only files are already created at 0600
explicitly in code, each by its own means: the journal opens with
`O_EXCL` at 0600 (`internal/telemetry/storage.go:35-41`), and the
identity salt is written by `os.CreateTemp` then an explicit `Chmod`
(`internal/instance/instance.go:25-30`).

## Inline delta

### Edit 1 — §9, the repository-layout tree

Before (`docs/v0-spec.md:3662`):

```
│   ├── db.sqlite       # gitignored
```

After:

```
│   ├── db.sqlite       # gitignored, 0600
```

### Edit 2 — §9, the staging-files paragraph's closing sentence

Before (`docs/v0-spec.md:3684-3686`):

> manual until `gc` ships (§17); what makes it safe to ignore is that every
> producer opens a fresh `CreateTemp` name and none ever re-reads a
> staging path.

After:

> manual until `gc` ships (§17); what makes it safe to ignore is that every
> producer opens a fresh `CreateTemp` name and none ever re-reads a
> staging path. `db.sqlite` itself lands at mode 0600 however it comes to
> exist — `init`'s fresh build, `load`'s replace, and the migration
> rebuild §8.6 already states it for — set when the file is created
> rather than left to the process umask (amendment
> `the-tracker-database-is-created-owner-only`).

### Edit 3 — the revision history

Before (`docs/v0-spec.md:1751-1752`, wrapped as in the spec):

> (`the-journal-never-overwrites-an-archived-day`, §6.1, §6.2, §9; story
> S6, epic `telemetry`) (rev 3.144) → this revision.

After:

> (`the-journal-never-overwrites-an-archived-day`, §6.1, §6.2, §9; story
> S6, epic `telemetry`) (rev 3.144) → the tracker database is created
> owner-only: §9 states that `db.sqlite` lands at mode 0600 whether `init`
> builds it, `load` replaces it or the migration rebuilds it, set at
> creation rather than left to the umask
> (`the-tracker-database-is-created-owner-only`, §9; task #329) (rev the
> next free revision) → this revision.

The Status line (`docs/v0-spec.md:13`) takes the same number.

### Code, no spec text

- `internal/load/build.go`: `Build` keeps the empty file `os.CreateTemp`
  made instead of removing it before SQLite opens the path.
- `internal/scaffold/scaffold.go`: `buildDatabase` creates the database
  file at 0600 with `O_CREATE|O_EXCL` before `schema.Open`.

### Gates to re-run after applying

- `go build ./...`, `go test ./...` and `make lint`, all exit 0.
- New tests: `internal/load/build_test.go` asserts the file `Build`
  returns is at 0600; `internal/scaffold/scaffold_mode_test.go` asserts
  the database `buildDatabase` creates is at 0600. Both skip on Windows.
- `wc -c` of this file at or below 16384.

## Status

Drafted, accepted and applied 2026-09-15 (spec 3.145) — accepted by an
independent verifier returning ACCEPTABLE; see the applying commit; size
class **full** (the applying commit touches code and tests). Review tier
per `.claude/critic-lenses.md` §0: FULL (class = code, database file);
the round was held over the applying commit together with the two
refactors that followed it, and its outcome document is
`docs/research/2026-09-15-hygiene-and-refactors-critic-round-outcome.md`.

## Ratification

No owner fork: the change states for `init` the mode the spec already
requires of the rebuild; accepted in batched mode when an independent
verifier returns ACCEPTABLE — it did, 2026-09-15.
