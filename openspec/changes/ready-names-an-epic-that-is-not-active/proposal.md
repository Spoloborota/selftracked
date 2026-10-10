# Change: `ready` names an epic that is not ACTIVE

Target: `docs/v0-spec.md` at revision 3.213 — §6.2's `ready` row, §11.1's
`totals{}` sentence and the revision history. Revision bump: the next
free revision. Size class **full** (the applying commit carries code and
tests). Task **#389**.

## Rationale

`docs/research/2026-09-30-three-owner-questions-verified.md`, "#353": the
ready queue counts the OPEN tasks of BACKLOG and PAUSED epics, which
overstates `prime`'s ready count; excluding them from `v_ready` would
need a schema step, change the telemetry snapshot's meaning and hide a
new epic's work. The owner ruled option D on 2026-09-30: leave the
definition alone and make the status visible — a ready row whose epic is
not ACTIVE names that status, and `prime` says how many ready tasks sit
in non-ACTIVE epics. A render change only.

## Inline delta (the §6.2 row is quoted by its opening; the rest of the row is unchanged)

### Edit 1 — §6.2, the `ready` row

Before:

```
| `ready` | `ready [--epic SLUG]` | `v_ready` (OPEN, unparked, deps terminal, id order). **`--epic` refuses
```

After:

```
| `ready` | `ready [--epic SLUG]` | `v_ready` (OPEN, unparked, deps terminal, id order). A row whose epic is **not ACTIVE names that epic's status** — in text "— epic SLUG is STATUS" after the row, in `--json` an `epic_status` key present only then — and `v_ready` keeps its definition (amendment `ready-names-an-epic-that-is-not-active`, task **#389**). **`--epic` refuses
```

### Edit 2 — §11.1, `totals{}`

Before:

```
path ASC; slug ASC for epic lists); `totals{}` is part of the stable contract and carries the full
count of every list plus `parked` (no separate scalar — one authoritative
representation).
```

After:

```
path ASC; slug ASC for epic lists); `totals{}` is part of the stable contract and carries the full
count of every list plus `parked` (no separate scalar — one authoritative
representation), and `ready_in_inactive_epics`, how many of the ready
tasks sit in an epic that is not ACTIVE, which the text digest appends to
its ready count when non-zero (amendment
`ready-names-an-epic-that-is-not-active`, task **#389**).
```

### Edit 3 — §1, revision history

Before:

```
(rev 3.213) → this revision.
```

After:

```
(rev 3.213) → `ready` names an epic that is not ACTIVE: a ready row
whose epic is not ACTIVE carries the epic's status, and `prime`'s
totals count those tasks; `v_ready`, the telemetry snapshot and the
schema are unchanged (`ready-names-an-epic-that-is-not-active`, §6.2,
§11.1; task **#389**)
(rev 3.214) → this revision.
```

## Status

Drafted and applied 2026-10-10; size class **full**. Review: an
independent verifier in place of the FULL round, as the owner allowed for
the autonomous run of 2026-10-09.

## Ratification

Owner ruling 2026-09-30, by meaning: option D of #353 — no change to
`v_ready`; the ready row names a non-ACTIVE epic's status and `prime`
counts such tasks (task #389). Owner ruling 2026-10-09: work autonomously
on what is not blocked.
