# Change: §8.5 states the one mutation its door accepts

Status: **accepted** · raised 2026-08-11 by the residue register for the
`hardening` close (`docs/v0-residue-spec.md` item 5, task #167; the register
was critiqued as a set and this item survived refutation) · accepted
2026-08-11 under the PO #139 delegated mandate — the owner's 2026-08-11
ruling on register item 5 resolved both halves, and half (a), this
proposal, proceeds **unconditionally**: a stated boundary with an unstated
hole is wrong to leave standing even for a hole that is later closed, and
the sentence costs nothing that closing would waste · review tier FULL
(plan §5) · overridable until push · applied to the spec the same day.

## Proposal

Target: `docs/v0-spec.md` §8.5 (loading untrusted dumps); revision 3.78 →
3.79. No code change and no behaviour change: the door accepts today
exactly what it will accept after this sentence lands, and the acceptance
is already pinned by a test. What is missing is the **spec's** account of
it.

S8-A's mutation battery classifies 31 byte-level mutations of a valid dump
(`test/mutation/mutation_test.go`). Twenty-six are refused by the load
door; four are accepted and semantics-preserving — the rebuilt database
re-serializes byte-identically, which the suite asserts rather than
assumes. Exactly **one** class is accepted and semantics-**changing**:
`data-line-dropped`, the removal of a whole, internally consistent
`task_links` row. The loader accepts the mutated text and builds a
*different* database.

The reason it is accepted is structural, not an oversight. §8.5's whitelist
parser validates a dump's **grammar**; §7's DB-only rule set, which the load
battery runs before the atomic rename, validates the built database's
**internal consistency**. A row removed while the remainder stays consistent
violates neither: the door holds no external truth against which the row is
missing. Widening either check to see it would mean giving the door such a
truth — a row count or a checksum in the dump header.

The controls that **do** see it sit outside this door, and there are three:
§8.4's sidecar comparison (the tracked dump is compared against
`.selftracked/dump.hash`, so an edited dump reads as divergence), R1's first
conjunct (the dump regenerated from the live database must byte-equal the
tracked one), and the tracked dump's own git diff (the dump is a tracked
file; a dropped line is a review artefact).

## Delta

**§8.5** gains **one sentence**, as a paragraph closing the section's
numbered list, naming the accepted `data-line-dropped` residue — the
dropped, internally consistent `task_links` row — the reason the door
cannot see it, and its three watchers: §8.4's sidecar, R1's first conjunct,
and the tracked dump's git diff. It cites this amendment by name, as §8.5's
other amendment-carried clauses do, and it records the owner's ruling that
the hole stays open.

## Consequences accepted

**The hole stays open, by owner ruling 2026-08-11** (register item 5, half
(b), which is a separate question from this one and does not gate it). A
dump-header row-count/checksum would close it, and is recorded as a
piggyback candidate riding the **first future §8.6 schema-version bump** —
tracker task **#169**, parked. Two facts drove the ruling: the checksum
defends only against **accidental** truncation, since a hostile author
forges the header alongside the dump it describes; and a new dump-header
field is a schema-version change, which in this project means the entire
§8.6 versioned-rebuild subsystem for the new version (`docs/v0-spec.md`
§8.6) — a compiled-in canonical DDL, a loader whitelist, a pure-Go row
transform, and the migration-gate work around them. That is the cost of
closing the hole, not a caveat trailing a one-line fix.

**The residue's width is exactly one class**, and the test is what keeps it
there: `data-line-dropped` is pinned as an explicit third expectation kind
(`acceptedDifferent`) so that a future change which starts refusing it, or
which widens the set of accepted-but-semantics-changing mutations, shows as
a diff in that file rather than as silence.

## What this does NOT propose

**No code.** The door's behaviour is unchanged; nothing in `internal/load`
is touched.

**No new refusal.** Making the door refuse a dropped data line is half (b),
and half (b) is ruled: not now.

**No change to the load battery.** The §7 DB-only rule set that runs before
the rename keeps its scope; this sentence states what that scope does not
reach, it does not extend it.

## Evidence anchor

`test/mutation/mutation_test.go` — the package comment states the three
expectation kinds and names `data-line-dropped` as the sole
semantics-changing one, with the same argument and the same three watchers
(the comment reads "R1 check 1's regeneration against the live database";
the spec's own term for it is R1's first conjunct, §7's R1 row). The class
table's last row is the mutation itself: it drops the line whose prefix is
`INSERT INTO task_links (` and expects `acceptedDifferent`. Nothing in
`docs/v0-spec.md` said so before this amendment — which is the finding.
