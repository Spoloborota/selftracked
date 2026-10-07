# Change: schema migration is honest and self-describing

Target: `docs/v0-spec.md` at revision 3.182 — §8.1's header field order,
§8.6's migration notice and forward-only paragraphs, §9's generated
`pre-commit` and its stage-7 sentence, §11.1's state sentence, §8.4's
branch-(5) state, §1's history (nine edits). Revision bump: **the next free revision** at application.
Size class **full** (Go, sh, goldens). Task **#412**, epic
`plugin-implementation`, story S4. Release blocker for #226: only binaries
already in the field can print these lines.

## Rationale

Measured 2026-10-02
(`docs/research/2026-10-02-adoption-friction-group-b-binary-and-schema.md`,
finding 3): the SessionStart member's `strk prime 2>/dev/null` throws away
the only notice of a schema migration, so a teammate's upgrade migrates the
tracker silently and the migrated dump rides the next commit of unrelated
code; on a fresh clone the heal notice says `migration-crash residue
healed` when no crash happened (a `load` of an older dump leaves the same
state, `internal/load/verb.go` "deliberately NOT rewritten here"); a
teammate on the older binary reads `dump_divergence` with two recoveries
that binary refuses before the one line that applies, and the pre-commit
calls the refusal "interrupted … not bypassable" when `STRK_SKIP=1`
bypasses it; and no message names the release to upgrade to. The owner
ruled on 2026-10-03 that every adoption-friction fix is taken as its
document recommends (`docs/research/2026-10-03-plugin-epic-plan.md`, "The
owner ruled on 2026-10-03"), which for finding 3 is option 3B; #412's note
records the ruling as "accepted as recommended".

## Inline delta

### Edit 1 — §8.1, the header's field order

Before:

```
The field order is fixed — `schema_version`, `tasks`, `artifacts`,
`body_sha256` — and the digest covers the DDL block and every data line,
```

After:

```
The field order is fixed — `schema_version`, `tasks`, `artifacts`, then
`since`, the first `strk` release that compiles that schema, written for a
schema version a release has carried (`since=0.1.0` for v3; a per-schema
constant that changes only with the schema, so the header gains no churn,
and placed after the two high-water fields so their byte positions hold;
read by §8.6's gate and by `prime` to name a release and for nothing else,
it steers no decision and sits outside the digest with the rest of the line
— amendment `schema-migration-is-honest-and-self-describing`, task
**#412**), and
`body_sha256` — and the digest covers the DDL block and every data line,
```

### Edit 2 — §8.6, the migration notice

Before:

```
  re-dump). Automatic, no user-facing
  `migrate` command; the notice line always goes to stderr (no
  output-limiting flag suppresses it), and `prime` additionally reports
  `"migrated": "vK→vN"` in its JSON. Two same-machine read verbs may race
```

After:

```
  re-dump). Automatic, no user-facing
  `migrate` command; the notice line always goes to stderr (no
  output-limiting flag suppresses it), and `prime` additionally reports
  `"migrated": "vK→vN"` in its JSON and prints, in its text digest, one
  line stating the migration and its consequence: the tracked dump now
  carries the new schema, it is committed on its own, and every teammate
  needs this `strk` or newer to commit (amendment
  `schema-migration-is-honest-and-self-describing`, task **#412**). The
  branch-(5) re-dump's notice names the state and not a cause: a database
  ahead of the tracked dump is what a `load` of an older dump leaves (the
  dump-side hydration source rewrites no tracked file) as much as what a
  crash before the re-dump leaves, and the notice says both and ends with the
  migration line's consequence, since on a fresh clone of an older dump this
  notice is the one a session reads (§8.4 names the state the same way). Two same-machine read verbs may race
```

### Edit 3 — §8.6, the forward-only refusal

Before:

```
- **Forward-only, permanently** (the pg_dump contract): a dump whose
  `schema_version` is newer than the binary is a hard exit-2 refusal naming
  the required upgrade (git's repository-format rule: an unknown version
```

After:

```
- **Forward-only, permanently** (the pg_dump contract): a dump whose
  `schema_version` is newer than the binary is a hard exit-2 refusal naming
  the required upgrade — the release the header's `since` field names
  (§8.1) when the header carries one, the bare instruction to upgrade when
  it does not (git's repository-format rule: an unknown version
```

### Edit 4 — §8.6, `prime` on a newer dump

Before:

```
  value is reported as `"dump_requires_newer_binary": true` in healthy JSON
  (§11.1) — without this the SessionStart fallback chain would reduce the
  refusal to an uninformative "run load" loop.
```

After:

```
  value is reported as `"dump_requires_newer_binary": true` in healthy JSON
  (§11.1) — without this the SessionStart fallback chain would reduce the
  refusal to an uninformative "run load" loop. The text digest then prints
  the upgrade line first, naming the dump's version and its `since` release
  when the header carries one, and states §8.4's divergence without its
  recoveries: a newer dump differs from this database by construction, and
  both recoveries are refused by this binary, so naming them would send the
  reader to two refusals (amendment
  `schema-migration-is-honest-and-self-describing`, task **#412**).
```

### Edit 5 — §9, the generated `pre-commit`

Before:

```
strk verify --fast --quiet; rc=$?
if [ "$rc" = 1 ]; then
  echo "strk: verify RED in the --fast partition — 'strk verify' for details and for the rules this gate skips (serialization; filesystem/git); STRK_SKIP=1 bypasses ONCE (recorded)" >&2; exit 1
elif [ "$rc" != 0 ]; then
  echo "strk: verify did not complete (rc=$rc — interrupted or environment failure) — re-run; not bypassable as RED" >&2; exit 1
fi
```

After:

```
verr=$(strk verify --fast --quiet 2>&1 >/dev/null); rc=$?
[ -z "$verr" ] || printf '%s\n' "$verr" >&2
if [ "$rc" = 1 ]; then
  echo "strk: verify RED in the --fast partition — 'strk verify' for details and for the rules this gate skips (serialization; filesystem/git); STRK_SKIP=1 bypasses ONCE (recorded)" >&2; exit 1
elif [ "$rc" != 0 ]; then
  case $verr in *'"needs-newer-binary"'*)
    echo "strk: the tracked dump was written by a newer strk than this one (the line above names it) — upgrade strk, then commit; STRK_SKIP=1 commits without the gate, and this strk cannot record the skip" >&2; exit 1 ;;
  esac
  echo "strk: verify did not complete (rc=$rc — interrupted or environment failure) — re-run; not bypassable as RED" >&2; exit 1
fi
```

### Edit 6 — §9, stage 7's plugin-free hook

Before:

```
   that wants the state there commits the plugin-free SessionStart hook at
   this stage, which prints the guard's warning and the state and never the
   rule, and installs `strk` in the cloud environment's setup script; the
```

After:

```
   that wants the state there commits the plugin-free SessionStart hook at
   this stage, which prints the guard's warning and the state — the stderr
   of `prime` and of `load` joined to it, so §8.6's notices reach the
   session (amendment
   `schema-migration-is-honest-and-self-describing`, task **#412**) — and
   never the
   rule, and installs `strk` in the cloud environment's setup script; the
```

### Edit 7 — §11.1, the state

Before:

```
through the shim by full path — `prime`, or `load` then `prime` on a fresh
clone — with a binary-absent branch that prints the install instruction
```

After:

```
through the shim by full path — `prime`, or `load` then `prime` on a fresh
clone, the stderr of `prime` and of `load` joined to the state it prints,
so §8.6's migration and re-dump notices reach the session (amendment
`schema-migration-is-honest-and-self-describing`, task **#412**; before it
both hooks sent that stderr to `/dev/null`, and the migration a session
start performs was invisible) — with a binary-absent branch that prints the install instruction
```

### Edit 8 — §8.4, the branch-(5) state

Before:

```
  DB's `user_version` is ahead of the tracked dump's header version, that is
  migration-crash residue (crash between the DB swap and its re-dump),
  healed by re-running the re-dump — a heal the version gate may perform
```

After:

```
  DB's `user_version` is ahead of the tracked dump's header version, that is
  a database ahead of its dump — what a `load` of an older dump leaves (§8.5's
  hydration source rewrites no tracked file) and what a crash between the DB
  swap and its re-dump leaves, two states no marker tells apart —
  healed by re-running the re-dump — a heal the version gate may perform
```

### Edit 9 — §1, revision history

Before:

```
(rev 3.182) → this revision.
```

After:

```
(rev 3.182) → schema migration is honest and self-describing: the header
carries `since`, the forward-only refusal names that release, `prime`'s
digest states a migration and puts the upgrade line ahead of a divergence
whose recoveries it drops, the re-dump notice names both causes, the
pre-commit names the upgrade on `needs-newer-binary`, both SessionStart
hooks keep `strk`'s stderr
(`schema-migration-is-honest-and-self-describing`, §8.1, §8.4, §8.6, §9, §11.1;
epic `plugin-implementation`, story S4, task **#412**)
(rev the next free revision) → this revision.
```

## Code, goldens and tests that land with the text

- `internal/schema`: the per-schema `since` constant (v3 → `0.1.0`; v1
  and v2 were never released and have none). `internal/dump`: the header
  writes `since=` after `artifacts` when the constant exists; the header
  readers return version and release for the gate and `prime`.
- `internal/migrate`: the forward-only refusals name the release when the
  header carries one; the branch-(5) notice names both causes and the team
  consequence. `docs/v0-entity-state-reference.md`'s branch-(5) row follows
  §8.4. The repository's installed `pre-commit` copy takes the template
  (gate `check-copies`); the test design's TC-SCAF-62 row and the
  `sessionstart.txtar` comment stop describing the discarded stderr.
- `internal/verb/prime.go`: the digest's `migrated` line; the upgrade line
  first and the divergence line without recoveries when the dump is newer.
- `internal/scaffold/templates/hooks/pre-commit` (the §9 block, fenced by
  `check-hook-fence`), its branch table test and stub.
- `plugin/scripts/session-start.sh` and the fragment's member: stderr
  joined to the state; the fragment's test pins the new form.
- Goldens: the two frozen `expected-v3.sql` headers, the scaffold golden
  dump, the tracked dump at the applying commit (the body digest covers
  the body only, so the digests stand). Tests: header reader, refusal
  text, digest lines, the pre-commit branch (the stub's refusal on
  stderr, as `verify --fast --quiet` writes it — measured: exit 2, the
  coded error on stderr, nothing on stdout; `gate skip-mark` is refused the
  same way, so the skip is not recorded), a fresh clone of the frozen v2
  corpus printing `schema migrated` and no sentence asserting a crash.

## Status

Accepted on the ruling below; applied 2026-10-05 as revision 3.183 by the
commit that carries this proposal, text and code in one commit. Size class
**full**. Tier **FULL** (the version gate and the hooks,
`.claude/critic-lenses.md` §0), held as round #461 (round held:
docs/research/2026-10-07-461-critic-round-outcome.md). Text
verified independently (PASS, four minor findings fixed); the applied text
and code were re-derived by an independent verifier before the commit
(outcome in the applying commit's message).

## Ratification

Owner ruling, 2026-10-03, by meaning: option 3B of finding 3 accepted as
recommended — honest messages and a release in the header, landing before
the first release. Beyond the ruling, this text decides: the field is
named `since` and sits after `artifacts`, so the high-water fields keep
their byte positions; the re-dump notice names
both causes rather than choosing one, because the two states are
byte-identical and no marker tells them apart; the pre-commit's generic
"not bypassable" sentence is left as it is, a question for the round.
