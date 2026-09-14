# Change: the binary keeps a journal of every invocation

Target: `docs/v0-spec.md` §6.1, §6.2, §9, §11.1, §14, §17, plus the
scaffold hook and `.gitignore` templates, their goldens and
`internal/scaffold/content_test.go` (see **Status**).

## Rationale

The owner cannot see how the tracker is actually used. The epic's
question — is the working loop used as designed, where does an agent
guess syntax or work around a missing feature, which verbs are dead — is
**ordinal within a session**, which counters cannot answer: every
signature in the catalogue
(`docs/research/2026-09-03-intended-use-signatures.md`, S-01..S-30) is a
`LAG`/`LEAD` over one row per invocation
(`docs/research/2026-09-03-journal-schema-and-loader.md` §1; §3 measures
the shape at 811 B per record, 5.5 MB in a realistic month).

**Owner rulings, 2026-09-03**, by meaning, held in
`docs/research/2026-09-03-telemetry-two-tiers-and-rulings.md` §"Owner
ruling 2026-09-03": the deliverable is a full structured journal the
binary writes on every action — verb, flags with their values, the state
of the moment, the outcome — not the closed-vocabulary anonymised
record, the owner being its only consumer for now; `log/slog`, not a new dependency; storage
`.selftracked/journal/`, untracked; error, warn and info only; the
anonymised export and the signature report deferred until external
adopters exist. The five forks were accepted as recommended (the schema
study, §"Decisions for the owner"): **J-1** values recorded, redaction
at the export door; **J-2** `argv` on usage errors and unknown verbs;
**J-3** the state snapshot on every database-touching invocation;
**J-4** `sqlite-utils` before a loader; **J-5** the hooks self-mark.

Two obligations follow from code the amendment must not falsify.
`instance.Digest` **creates** the salt on first use
(`internal/instance/instance.go:62`, `ensureSalt` at `:122`), which
`internal/verb/prime.go:186` calls "§6.1's one named read-verb
exception, scoped to prime alone" — a writer calling `Digest` would make
every verb a salt-creating verb (task **#253**). And the generated
pre-commit runs five verbs per commit
(`internal/scaffold/templates/hooks/pre-commit:9,15,19,20,24`), traffic
otherwise indistinguishable from an agent's — its own `prime` alone
poisons S-01 — so the hooks mark themselves, and §9 quoting the script
verbatim is what makes that an amendment (task **#254**).

Nothing here is forbidden elsewhere: `telemetry` is not §17's deferred
`stats`, the journal is neither a tracker row nor a tracked file, and no
`verify` rule enumerates directory contents (schema study, §6).

## Inline delta

### Edit 1 — §6.1, the journal

`docs/v0-spec.md:2581-2582`, a new bullet between the read-verb bullet
and the resolution bullet.

Before:

```
  on exactly the installed base that most needs it.
- **Where `.selftracked/` is resolved** (amendment
```

After:

```
  on exactly the installed base that most needs it.
- **Every invocation is journalled** (amendment
  `the-binary-keeps-a-journal-of-every-invocation`). The binary writes
  **one wide `log/slog` JSON record per invocation** at the single
  dispatcher, at the process's own close — never a stream of lines
  inside a verb. Seven groups, nested exactly two levels: `inv` (id,
  start, duration, pid/ppid, instance digest, repository basename,
  build, os/arch — never an absolute path), `sess` (session key and its
  source), `caller` (hook · claude · tty · other), `cmd` (verb, subverb,
  positionals, flag names **with their values**, and `argv` **only** when
  the code is `usage` or the verb is unknown), `result` (exit, code,
  message, row count, touched entity ids), `state` (frontier counts,
  active epic slugs, schema version, database size — from a connection
  the verb already holds, **absent** otherwise, and never the divergence
  check or the git-shelling staleness scan, which `prime` alone records),
  and `env` (a closed allowlist of variable **names** with a boolean
  presence, never a value). Every field is bounded by the schema, never
  by the data: the journal records the *shape* of an output — a count, a
  set of ids, a boolean — never the output, and never the instance salt.
  **The level is derived, never authoritative**: `INFO` on exit 0,
  `WARN` on exit 1 and on the caller-authored half of exit 2 (`usage`),
  `ERROR` on the environment or unclassified half; the exit and refusal
  codes are the authority whenever the two disagree, and nothing below
  `INFO` is ever emitted (no debug tier — §17). **The session key** is
  `CLAUDE_CODE_SESSION_ID` when present, else the parent pid and the
  date, else empty, its source recorded beside it; that variable is
  undocumented and never required, gap-based sessionization being the
  backstop. **Storage** is
  `.selftracked/journal/`, gitignored (§9), one file per UTC day,
  gzipped once the day closes, capped per file, pruned by age, never
  `fsync`ed. **Fail-open is absolute**: any journal failure — read-only
  filesystem, full disk, permissions, a marshalling error — is
  swallowed, and no verb changes its exit code or its output because of
  it; health is what `telemetry status` probes for. **Off
  switches**: `DO_NOT_TRACK` (any non-empty value), `STRK_NO_JOURNAL`
  and `telemetry off`. The journal is **not** a tracker row and **not**
  a tracked file, so the read-only verbs named above stay read-only in
  the sense that rule uses; and the writer reads the §11.1 identity
  through the read-without-create accessor that section names, never
  creating the salt.
- **Where `.selftracked/` is resolved** (amendment
```

### Edit 2 — §6.2, a catalog row

`docs/v0-spec.md:2724`, the `prime` row; the new row goes immediately
after it.

Before:

```
| `prime` | `prime` | §11.1 contract. |
```

After:

```
| `prime` | `prime` | §11.1 contract. |
| `telemetry` | `telemetry status` · `on` · `off` · `path` · `clear` · `tail [--since REF] [--verb V] [--limit N]` | The journal's verb family (§6.1; amendment `the-binary-keeps-a-journal-of-every-invocation`; task **#252**). `status` reports whether the writer is enabled, what disabled it (`DO_NOT_TRACK`, `STRK_NO_JOURNAL`, `off`) and whether the directory is writable — probed by a zero-length append at the moment of asking, since a broken writer cannot report its own breakage; `on`/`off` set the persisted switch; `path` prints the journal directory; `clear` deletes the journal files after naming them; `tail` prints recent records, filtered — the journal is never read whole. Analysis happens in a **separate** SQLite database, never the tracker's own. None writes a tracker row; `on`, `off` and `clear` write per-machine gitignored state only. **Not** §17's deferred `stats`: that reports over tracker rows, this over invocations. |
```

### Edit 3 — §9, the layout tree

`docs/v0-spec.md:3481-3482`.

Before:

```
│   ├── instance.salt   # gitignored — per-tracker identity salt (§11.1)
│   └── hooks/          # tracked — generated git hooks
```

After:

```
│   ├── instance.salt   # gitignored — per-tracker identity salt (§11.1)
│   ├── journal/        # gitignored — invocation journal (§6.1; daily JSONL, gzipped when closed)
│   └── hooks/          # tracked — generated git hooks
```

### Edit 4 — §9, the ignore requirement and the repair route

`docs/v0-spec.md:3499-3501`, a new paragraph between the staging-file
and working-directory paragraphs.

Before:

```
staging path.

The tree's `<repo>/` is the **process's working directory** — the
```

After:

```
staging path.

The **journal directory is covered by one anchored directory pattern**,
`/.selftracked/journal/`, carried by the generated `.gitignore` for the
reason the staging patterns are listed one by one: a coverage that holds
by prefix accident is one a later rename silently drops. It covers the
daily files, their gzipped predecessors, the prune stamp and any
analysis database placed there. **The repair route for an existing
tracker is stated rather than discovered**: the merge appends only
absent lines and the hooks are rewritten unconditionally on any `init`
that proceeds, so a repository initialised before this amendment gains
both by running `init --force` — until it does, its journal shows as
untracked work. This repository is the first affected.

The tree's `<repo>/` is the **process's working directory** — the
```

### Edit 5 — §9, the quoted hook script marks itself

`docs/v0-spec.md:3715-3717`, the head of the generated `pre-commit`
block. The identical two-line head goes into both hook templates
(`internal/scaffold/templates/hooks/`).

Before:

```
#!/bin/sh
command -v selftracked >/dev/null 2>&1 || {
```

After:

```
#!/bin/sh
STRK_CALLER=hook; export STRK_CALLER
command -v selftracked >/dev/null 2>&1 || {
```

One exported assignment rather than a per-call prefix: the pre-commit
calls the binary on six lines including the skip path, the post-commit
on two more, and a prefix list is one a later edit falls off.

And the narrative half, `docs/v0-spec.md:3752-3753`.

Before:

```
run under Git-for-Windows' sh; the *dump determinism* CI matrix includes
Windows, the hook scripts are exercised on POSIX runners — stated limitation).
```

After:

```
run under Git-for-Windows' sh; the *dump determinism* CI matrix includes
Windows, the hook scripts are exercised on POSIX runners — stated limitation).
Both generated hooks export `STRK_CALLER=hook` before their first
call, so §6.1's journal can tell the gate's own invocations from a
session's (amendment `the-binary-keeps-a-journal-of-every-invocation`,
task **#254**): the pre-commit alone runs five verbs per commit,
including a `prime`, and without the marker every measurement of how a
session begins is wrong by that traffic.
```

### Edit 6 — §11.1, the read-only digest

`docs/v0-spec.md:4250-4254`, the salt bullet.

Before (the bullet's closing sentence):

```
  guessable, and a predictable one restores the oracle it removes.
```

After:

```
  guessable, and a predictable one restores the oracle it removes. That
  exception stays **scoped to `prime`** now a second consumer exists: the
  §6.1 journal writer resolves the identity through a
  **read-without-create** accessor, which reports "no identity" rather
  than creating an absent salt, so its records carry an empty identity
  until the tracker's first `prime` — an accessor that created
  the salt would make every verb a salt-creating verb and this sentence
  false (amendment `the-binary-keeps-a-journal-of-every-invocation`,
  task **#253**).
```

### Edit 7 — §14, the journal bullet

`docs/v0-spec.md:4507`, the last bullet of §14.

Before:

```
- `load` treats all dump content as untrusted (§8.5).
```

After:

```
- `load` treats all dump content as untrusted (§8.5).
- The §6.1 **journal is local, untracked and project-touching**: it
  records flag values, positionals, refusal messages and the repository
  directory's basename, so it holds whatever was typed. It never enters
  `dump.sql`, `STATE.md` or any tracked file, and never
  records an absolute path, an environment variable's value, the
  instance salt or a verb's output — so the bullet above stays true of
  it. It is the owner's to read, to delete (`telemetry clear`) and to
  export whole; a redaction door is deferred (§17), so an export is
  reviewed by hand as a public dump is.
```

### Edit 8 — §17, the deferrals

`docs/v0-spec.md:4878`, the closing line of the deferral list.

Before:

```
in notes) · multi-writer anything (never, by thesis).
```

After:

```
in notes) · multi-writer anything (never, by thesis).

Deferred by `the-binary-keeps-a-journal-of-every-invocation` (§6.1), so
the boundary is read rather than inferred: the **anonymised aggregate
layer** — a closed-vocabulary `telemetry export --redact` with a
redaction test, and `telemetry report` computing the signature catalogue
— until adopters other than the author exist; a **built-in journal
loader**, until the record shape has stopped moving (`sqlite-utils`
serves meanwhile); and a **debug or trace tier**, which would break the
journal's size budget — a verb's internals go to a separate file behind
a separate flag, never into the journal. `stats` above reports over
tracker rows and `telemetry` over invocations, so that deferral is not
violated here.
```

### Edit 9 — the revision history

`docs/v0-spec.md:13` and `docs/v0-spec.md:1640-1641`. The number assumes
this is the next amendment applied; if
`the-hook-prints-the-contract-sections` (accepted, not applied) lands
first, the applier takes the next free number.

Before (line 13):

```
Status: **DRAFT, revision 3.134 — for owner review.**
```

After (line 13):

```
Status: **DRAFT, revision 3.135 — for owner review.**
```

Before (the running paragraph's tail):

```
(`the-fence-covers-the-sessionstart-command`, §16; task **#262**, epic
`pilot-rework`) (rev 3.134) → this revision.
```

After:

```
(`the-fence-covers-the-sessionstart-command`, §16; task **#262**, epic
`pilot-rework`) (rev 3.134) → the binary keeps a journal of every
invocation: one wide `log/slog` JSON record, seven attribute groups,
levels derived from the exit and refusal codes rather than authored, a
session key from the harness when it offers one, storage in the
gitignored `.selftracked/journal/` with daily files and gzip, and
fail-open in the strongest sense — no verb changes its exit code or its
output because the journal could not be written. A `telemetry` family
and `DO_NOT_TRACK` govern it; the writer reads the §11.1 identity
through a read-without-create accessor, so salt creation stays `prime`'s
exception alone; and both generated hooks export
`STRK_CALLER=hook`, without which the gate's five verbs per
commit are indistinguishable from a session's. The anonymised export,
the signature report, the loader and any debug tier are deferred
(`the-binary-keeps-a-journal-of-every-invocation`, §6.1, §6.2, §9,
§11.1, §14, §17; tasks **#252**–**#254**, epic `telemetry`) (rev 3.135)
→ this revision.
```

### Gates to re-run after applying

`go test ./internal/scaffold/... -run TestInitGolden -update-golden`,
then `go test ./...`, then `make check-copies` and `make gates` (§16's
hook-copy step compares §9's quoted `pre-commit` against the template,
the golden and the installed copy).

## Status

**ACCEPTED 2026-09-06; applied — see the applying commit.** Size class:
**full**.

Review tier under `.claude/critic-lenses.md` §0: **FULL** — the change
touches hooks and scaffold templates (that row's "code, scripts, hooks")
as well as normative contract text (MEDIUM), and the tier follows the
riskiest class. The FULL round was held on 2026-09-13 and 2026-09-14 as
critic round R3 (task **#305**, run 2026-09-13-231223-r3-telemetry-journal);
its outcome is recorded in
`docs/research/2026-09-14-r3-critic-round-outcome.md`.

**Applying this proposal touches files beyond the spec text**:

- `internal/scaffold/templates/hooks/pre-commit` and
  `internal/scaffold/templates/hooks/post-commit` — Edit 5's two-line head.
- `internal/scaffold/templates/gitignore` — the `/.selftracked/journal/`
  line (Edit 4).
- `internal/scaffold/testdata/golden/.selftracked/hooks/pre-commit`,
  `internal/scaffold/testdata/golden/.selftracked/hooks/post-commit` and
  `internal/scaffold/testdata/golden/.gitignore` — regenerated by
  `-update-golden`, never hand-edited.
- `internal/scaffold/content_test.go` — assertion rows keyed to **#254**
  pinning the exported marker in both hooks and the journal ignore line.
- This repository's installed copies `.selftracked/hooks/pre-commit`,
  `.selftracked/hooks/post-commit` and `.gitignore`, which §16's
  hook-copy step and `make check-copies` compare against the templates;
  refreshed by `init --force`, the repair route Edit 4 states.

Everything else — the writer package, the dispatcher frame, the panic
recovery, the `telemetry` verbs, the fail-open test — is story S2's.

## Ratification

Owner ruling, 2026-09-06, recorded by meaning: "Accepted as a whole,
as recommended; the hooks self-mark with one exported assignment at
their head; the variable names follow the binary rename (#259)."
Tracker: epic telemetry, story S1; tasks #252, #253, #254.
