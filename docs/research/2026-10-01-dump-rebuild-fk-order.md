# The tracked dump stopped rebuilding once a task carried its story

**Question.** Starting batch B2 of task #344, `go test ./internal/verify`
failed `TestR17GreenOnThisRepositorysOwnDump`, and `strk verify` reported
`FAIL R1: tracked dump does not rebuild: dump refused: tasks row: constraint
failed: FOREIGN KEY constraint failed (787)`. How is it fixed, and does the
fix need a spec change?

## Finding

- **Cause.** Schema version 3 added `tasks.story` with
  `FOREIGN KEY (epic, story) REFERENCES stories(epic, id)`
  (`internal/schema/ddl.sql:97`). The serializer's table list put `tasks`
  before `stories`, although its own comment states the order's purpose:
  "parents before children so S4's loader can insert in file order with FKs
  on" (`internal/dump/serialize.go`, the comment on `type table`). The loader
  replays the dump in file order under the DSN's `foreign_keys(1)`, so the
  first task row carrying a story referenced a stories row not yet inserted.
- **When it surfaced.** The test passes at `eb04e9a` (B1, every
  `tasks.story` NULL after the migration) and fails at `2d426c1`, the
  commit that gave eleven open tasks their story through `edit --story`.
  `internal/` is unchanged between the two commits. The data is sound: the
  live database passes `foreign_key_check`; only rebuilding from the dump
  failed.
- **Why the gates missed it.** Nothing checked the serializer's order
  against the DDL's foreign keys; `make gates` ran at B1, before any task
  carried a story; the migration corpus migrates every task to a NULL
  story; and the pre-commit path runs `verify --fast`, which does not
  rebuild the dump (§7, `docs/v0-spec.md:3243-3244`).

## Options

1. **Reorder the DDL** (declare `stories` before `tasks`). Contradicted:
   the `ddl.sql` header makes any edit a schema-version change
   (`internal/schema/ddl.sql:6`), so this is a version 4 bump and a
   migration for an ordering fact.
2. **Emit `stories` before `tasks` in the serializer.** The spec fixes
   only "fixed table order with `events` last" (§8.1,
   `docs/v0-spec.md:3427`) and enumerates no order, so any fixed order
   with events last conforms. It restores the serializer's stated
   invariant. The cost is a one-time move of the stories block in every
   current-version dump. The two frozen migration goldens are the only
   fixtures affected.
3. **Load with foreign keys off and check them once over the built
   database.** Contradicted by the spec: §6.2's `set-status` row and the
   revision note of `duplicate-points-backward` rest the `--dup-of` rule on
   a per-row check — "the tracked dump inserts `tasks` in id order and
   `dup_of` is a plain FK, so a forward reference produces a dump that does
   not rebuild" (`docs/v0-spec.md:3117`, again at `:359`). With foreign keys
   off during the inserts, such a dump would rebuild. The mutation class
   `cross-table-rows-reordered` (`test/mutation/mutation_test.go`) also
   expects that refusal.

**The fork dissolves to option 2.** A first attempt took option 3. The
independent verifier showed it contradicts `docs/v0-spec.md:3117` and
`:359`, and the full suite showed the mutation test failing. Both were
re-checked in the main session, and the attempt was reverted before
anything was committed. Option 2 needs no amendment: the order is the
serializer's, not the spec's.

## What changed

- `internal/dump/serialize.go` emits `stories` ahead of `tasks`.
- `internal/dump/tables_test.go`, `TestTableOrderIsParentsBeforeChildren`
  (TC-OBS-166), reads every foreign key from `pragma_foreign_key_list`.
  It fails when a referenced table is emitted after the table that
  references it. It is the guard whose absence let B1 break the order.
- `internal/load/fk_order_test.go` (TC-LOAD-39) pins two things: a task
  carrying its story loads and re-dumps byte-equal, and a dangling story
  reference is refused at the `tasks` insert.
- The two frozen `test/migration/testdata/v*/expected-v3.sql` goldens
  carry the moved block and a re-stamped digest. The migration tests
  compare them with the chain's real output, byte for byte.
- `internal/verb/read_instant_test.go` derives its tear position from
  `dump.TableOrder()` instead of counting tables by hand.
- Fail-before controls were run: both new tests fail on the old order.
- The tracked `.selftracked/dump.sql` takes the new order at the first
  write by a binary built from this tree. Between rebuilding the binary
  and that write, R1 reports the old-order dump as not matching the
  regenerated one. Writes are not blocked, because the pre-write
  divergence check compares the tracked file with its own recorded hash,
  not with the serializer's output. The first write heals it. This
  repository went through that window once, and task #391's own `create`
  was the healing write.
