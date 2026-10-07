# `prime`'s migration-consequence line in the DB-side-only state — options

Date: 2026-10-07. Facts checked at commit `5d5af4f`. A fork raised by the
closing round of story S4 and frozen to the tracker: what `prime` says
when a migration stayed in the database is a sentence no ratified text
decides.

## The fact

- `docs/v0-spec.md:4033-4036` (§8.6, applied by
  `schema-migration-is-honest-and-self-describing`, 3.183): `prime` "prints,
  in its text digest, one line stating the migration and its consequence:
  the tracked dump now carries the new schema, it is committed on its own,
  and every teammate needs this `strk` or newer to commit" — unconditional.
- `docs/v0-spec.md:4026-4028` (the same section): "in the externally-changed
  state the migration stays DB-side only — §8.4" and "a crash-residue
  mismatch also stays DB-side".
- `internal/migrate/gate.go` `finishMigration`: "re-dump only when the
  pre-migration state showed no external change"; it returns
  `Result{Migrated: true, From, To}` in BOTH cases, and the result does not
  say whether the dump was rewritten.
- `internal/migrate/cligate.go` sets `e.Migrated = "vK→vN"` on
  `res.Migrated` alone; `internal/verb/prime.go:727-729` prints
  `migrated: schema vK→vN — ` followed by the constant
  `migratedConsequence` (`prime.go:753-754`: "the tracked dump now carries
  the new schema; commit it on its own, and every teammate needs this strk
  or newer to commit") whenever `out.Migrated` is set.
- So in the externally-changed state `prime` asserts a dump it did not
  write, two lines before the divergence line that says the dump differs.

## Options

(a) The gate's `Result` says whether the dump was rewritten (`Redumped
    bool`, true on the `!divergedBefore` branch); `CLIGate` carries it into
    `Env`; `prime` prints the consequence as it is when true and, when
    false, `migrated: schema vK→vN — the migration stayed in this
    database; the tracked dump still carries the old schema (see the
    divergence line) and is rewritten by `strk dump` or `strk load --force`
    once you chose a side`. The spec sentence gains "when the dump was
    rewritten; in the externally-changed state the line says the migration
    stayed DB-side and points at the divergence line". Cost: one field,
    two sentences, a prime test with a divergent pre-state.
(b) `prime` prints no consequence in the DB-side state (the divergence line
    alone speaks). Cost: smaller; the agent then sees `migrated:` with no
    consequence and must infer the dump's state from a later line.
(c) The spec sentence alone is qualified ("where the migration re-dumped")
    and the code is left: the digest keeps asserting the dump carries the
    new schema when it does not — not an option that restores anything.

## Recommendation

(a): the digest's purpose in 3.183 is a migration that is "honest and
self-describing", and a line that names the state it is in costs one
boolean the gate already knows. (b) is acceptable if the owner prefers
fewer words; (c) is not a cure.
