# Change: §9 states that `init` seeds the three configuration defaults

Target: `docs/v0-spec.md` §9 (the sentence enumerating what `init` seeds
in `meta`) and §5.1 (the parenthetical defaults gain their producer). No
code change — the spec catches up to behaviour the audit adjudicated
correct.
Status: **accepted** · ratified 2026-08-09 by the owner (task #100) · applied rev 3.46 (stabilization S6) · raised 2026-07-27 by the phase-2 divergence audit
(epic `stabilization`, story S3;
`docs/research/2026-07-27-model-vs-code-divergence-audit.md` §2.2 E-1,
resolving the reference's `SS-45`) · review tier FULL (plan §5, D-EP7) ·
owner ratification pending.

## Why

§9 says `init` "seeds the `meta` system rows (`schema_version`,
`events_archived_through` = 0)". §5.1 carries parenthetical values for
the three configuration keys (`production_globs 'internal/** cmd/**'`,
`idle_days '14'`, `prime_cap '20'`), and §11.1 calls 20 `prime_cap`'s
default — but no sentence names the producer of those rows, whether an
absent row falls back to a default, or what R10(b) and `prime` read when
one is missing. The spec-derived reference registered exactly this as
`SS-45`.

The implementation answers it the simple way: `seedRows`
(`internal/schema/schema.go`) writes all five rows at `init` — the two
system rows and the three configuration keys with exactly the §5.1
values. Empirically confirmed: a fresh `init` followed immediately by
`config ls` prints all three keys populated. No fallback path exists in
code and none is needed, because no `init`-produced database can lack the
rows.

## What changes

§9's seeding sentence becomes: `init` seeds the `meta` **system** rows
(`schema_version`, `events_archived_through` = 0 — §8.2) **and the three
configuration keys at their §5.1 defaults** (`production_globs`,
`idle_days`, `prime_cap`) — so a configuration key is never absent in a
database `init` produced, and no reader needs a fallback. §5.1's
parentheticals gain "(seeded by `init` — §9)" at first mention so the
values and their producer are stated in one place each.

## Consequences accepted

- A database that predates this seeding (or was built by raw SQL) can
  still lack a key; the spec continues not to define a fallback, and R10/
  `prime` behaviour against such a database stays unstated — that state
  is only reachable by routes the integrity model already classes as
  tampering or legacy import, and inventing a fallback contract for it
  would dignify a state no verb produces.
- The spec-derived reference's E-META Creation cell ("and only those")
  and `SS-45` are rewritten via the audit's oracle-corrections task.

## Second-pass addendum (2026-07-27, story S5 — visibly marked, proposal still pending)

The second-pass audit weakens this proposal's second consequence ("no
fallback path exists or is needed"): on a database whose configuration
row is absent anyway (hand-crafted, legacy, or raw-SQL-deleted), the
three keys fail in three uncoordinated ways — the consumers do not
share a fallback and none is stated anywhere. The amendment should
either state the three observed behaviours as the contract or add the
one sentence that unifies them; the audit document carries the
per-consumer detail.
