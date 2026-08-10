# Change: `--dup-of` points at the older task; the newer of the pair is the duplicate

Status: **accepted** · accepted by delegated ruling under the PO #139
autonomous regime 2026-08-10, overridable until push · raised 2026-08-10 by
the S4 group-A authoring of `TC-REG-01`, which found the shape on the
PRE-change binary, and filed as task #152 (epic `hardening`) · applied the
same day (spec rev 3.72 → 3.73; code and tests ride the same landing) ·
review tier FULL (plan §5, D-EP7)

## Proposal

Target: `docs/v0-spec.md` §6.2's `set-status` row. Delta, one sentence:
`--dup-of` must name a task whose id is **lower** than the id being marked —
the newer of a pair is the duplicate — and the verb refuses a forward
reference (exit 1).

The bound is not new; only the door is. `dump.sql` inserts `tasks` in id
order and `dup_of` is a plain `REFERENCES tasks(id)`, so a row whose
`dup_of` points forward is one the loader meets before its target exists.
Task #8 closed exactly this for the import door and `docs/migration-guide.md`
§3 states it there ("A `DUPLICATE` task's canonical must precede it in the
corpus … a forward reference refuses"). Nothing covered the verb door, where
the caller got no refusal at all and a red instance instead: `set-status`
exited 0, its dump-regeneration tail wrote the tracked dump, and R1 then
reported `tracked dump does not rebuild: dump refused: tasks row: FOREIGN KEY
constraint failed (787)` — a lawful verb call producing a dump a fresh
clone's `load` cannot read.

Refusal is chosen over the alternative the task named — deferring the
loader's FK checks so a forward reference rebuilds — for three reasons. The
loader's FK pass is the load door's whole integrity argument, and relaxing it
for one column widens what a hand-edited dump can smuggle in. The
serializer's id order is also the dump's diff stability, so the other repair
(emitting `tasks` in dependency order) would trade a deterministic file for a
data-dependent one. And the pair is not un-markable, only upside down: the
same fact recorded the other way round is legal, which is what the refusal
says.

Consequence accepted, and stated because it is a real loss: a caller who
genuinely means "this older task is a duplicate of that newer one" cannot
record it in that direction. Ids are not renumberable, so the routes are to
mark the newer task the duplicate, or to leave the older one open with a
`relates` edge. The refusal names the first.

## Evidence anchor

Reproduced against the pre-fix binary in a scratch instance, 2026-08-10 (the
full chain, verb through R1):

    $ selftracked create --title 'the older'   # id 1
    $ selftracked create --title 'the newer'   # id 2
    $ selftracked set-status 1 DUPLICATE --dup-of 2
    #1 NEEDS-TRIAGE -> DUPLICATE               # exit 0
    $ grep 'INSERT INTO tasks' .selftracked/dump.sql
    ... VALUES (1, 'the older', 'DUPLICATE', '', '', 2, NULL, …);
    ... VALUES (2, 'the newer', 'NEEDS-TRIAGE', '', '', NULL, NULL, …);
    $ selftracked verify                       # exit 1
    FAIL R1: tracked dump does not rebuild: dump refused: tasks row:
      constraint failed: FOREIGN KEY constraint failed (787)
    $ selftracked load --force                 # exit 2
    {"error":{"code":"refused","message":"dump refused: tasks row: …(787)"}}

Code, read this pass: `internal/verb/tasks.go`'s `duplicateTarget` — the
pairing checks it ran were the two `dup-chain` ones and nothing about
ordering; `internal/dump/serialize.go`'s table list declares the `tasks`
table's `orderBy` as `id`; the FK is `dup_of INTEGER REFERENCES tasks(id)` in
`internal/schema/ddl.sql`.
Documented import-door twin: `docs/migration-guide.md` §3, the first of the
"two authoring constraints found in real rehearsals".
