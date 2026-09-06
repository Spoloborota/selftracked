# Schema column usage against recorded intent (v0 schema, version 2)

Date: 2026-09-05. Epic `schema-review`, story S1. Evidence base for a later
schema-version bump; this document decides nothing.

All counts are `as of dump 7d352f916623` and every table below inherits that
anchor. Scope: 12 tables, 67 columns — the whole DDL of
`internal/schema/ddl.sql` (`meta`, `path_dictionary`, `epics`,
`epic_criteria`, `tasks`, `task_links`, `stories`, `worklog`, `artifacts`,
`task_artifacts`, `epic_artifacts`, `events`); `sqlite_sequence` is
SQLite's own and is not inventoried.

## Verdict vocabulary and what "read" means

Operationally, a column is **read** when some Go file outside the dump/load
round-trip (`internal/dump/`, `internal/load/`, `internal/schema/`) and
outside `internal/rules/r17.go` names it in a `SELECT`, a scan, or a
predicate. Two exclusions carry the weight:

- `internal/rules/r17.go:60-139` enumerates *every* text column for
  control-character and length hygiene. That reader is generic — it never
  looks at what a value means — so counting it would make every text column
  "read" by construction and the question unanswerable.
- The serializer (`internal/dump/serialize.go:70`) and the loader
  (`internal/load/steps_v1.go:52`) name every column because byte-equal
  round-trip is their contract, not because anything consumes the value.

Verdicts: **used as intended** · **echo-only** (a `show` verb prints it back;
nothing else consumes it) · **unread** (no reader) · **unreachable** (no
writer either) · **diverges** · **prose-only attribution**.

## 1. Column inventory

`set` = rows whose value is non-empty / non-zero / non-NULL.

### meta — rows 11 (spec `docs/v0-spec.md:1984`)

| column | intent | set | distinct | written by | read by | verdict |
|---|---|---|---|---|---|---|
| key | instance facts + config keys (`docs/v0-spec.md:1979`) | 11 | 11 | `config` `internal/verb/config.go`; `init` | `internal/rules/rules.go:405` (R9), `internal/verb/prime.go` | used as intended |
| value | the key's value (`docs/v0-spec.md:1984`) | 11 | 11 | same | same | used as intended |

All six `adopt.*` keys are populated, so R19's empty-value branch is
unexercised here.

### path_dictionary — rows 5 (`docs/v0-spec.md:2009`)

| column | intent | set | distinct | written by | read by | verdict |
|---|---|---|---|---|---|---|
| class | `(class,scope) → root` (`docs/v0-spec.md:2007`) | 5 | 5 | `internal/verb/dict.go:301` | `internal/verify/rules_fs.go:221` (R3), `internal/rules/rules.go:317` (R2) | used as intended |
| scope | second key axis (`docs/v0-spec.md:2010`) | **0** | 1 | `internal/verb/dict.go:301` | `internal/verify/rules_fs.go:222` | diverges — axis never used |
| root | repo-relative root (`docs/v0-spec.md:2011`) | 5 | 5 | `internal/verb/dict.go:301` | `internal/verify/rules_fs.go:221` | used as intended |
| ephemeral | existence-exempt class (`docs/v0-spec.md:2012`) | 2 | 2 | `internal/verb/dict.go:336` | `internal/verify/rules_fs.go:223`, `internal/verb/stale.go:173` | used as intended |
| note | free prose (`docs/v0-spec.md:2013`) | **0** | 1 | `paths set --note` `internal/verb/dict.go:193` | `internal/verb/dict.go:218` (echo) | echo-only, never populated |

### epics — rows 12 (`docs/v0-spec.md:2049`)

| column | intent | set | distinct | written by | read by | verdict |
|---|---|---|---|---|---|---|
| slug | identity (`docs/v0-spec.md:2050`) | 12 | 12 | `internal/verb/epics.go` | everywhere | used as intended |
| goal | the epic's goal (`docs/v0-spec.md:2051`) | 12 | 12 | `epic add`/`edit --goal` | `internal/state/state.go:75` | used as intended |
| status | lifecycle (`docs/v0-spec.md:2052`) | 12 | **2** (ACTIVE, CLOSED) | `internal/verb/epics.go:156,483` | `internal/verb/epics.go:447`, `internal/state/state.go` | diverges — 3 of 5 values unused |
| status_note | pause/dissolve why (`docs/v0-spec.md:2054`) | **0** | 1 | `internal/verb/epics.go:156,247` | R17 only | unread here; its CHECK never fired |
| close_sweep | close stamp (`docs/v0-spec.md:2055`) | 8 | 8 | `internal/verb/epics.go:483` | `internal/rules/r17.go:74` (day-form) | used as intended |
| created_at | creation instant (`docs/v0-spec.md:2056`) | 12 | 12 | `epic add` | `internal/verify/rules_fs.go:518` (R10 idle clock) | used as intended |

### epic_criteria — rows 39 (`docs/v0-spec.md:2083`)

| column | intent | set | distinct | written by | read by | verdict |
|---|---|---|---|---|---|---|
| epic, seq | key (`docs/v0-spec.md:2084`) | 39 | 9 / 7 | `criteria add` | `criteria check`, close cond. (3) | used as intended |
| criterion | executable acceptance (`docs/v0-spec.md:2078`) | 39 | 39 | `criteria add/edit` | `internal/verb/criteria.go` | used as intended |
| met | pass flag (`docs/v0-spec.md:2087`) | 30 | 2 | `criteria check/met` | `internal/verb/epics.go` close | used as intended |
| evidence | why it is met (`docs/v0-spec.md:2088`) | 30 | 31 | `criteria check/met` | close condition | used, but see §2 |

### tasks — rows 277 (`docs/v0-spec.md:2094`)

| column | intent | set | distinct | written by | read by | verdict |
|---|---|---|---|---|---|---|
| id | identity | 277 | 277 | `create` | everywhere | used as intended |
| title | the task (`docs/v0-spec.md:2096`) | 277 | 277 | `create`, `edit` | `list`, `show` | used as intended |
| status | lifecycle (`docs/v0-spec.md:2097`) | 277 | **5** of 7 | `internal/verb/tasks.go:1009` | `v_ready`, `internal/state/state.go:110` | diverges — DUPLICATE, LABEL unused |
| status_note | note per transition (`docs/v0-spec.md:2099`) | 268 | 267 | `internal/verb/tasks.go:1009` | `internal/verb/tasks.go:162` | prose-only attribution (§2) |
| parked | deferred-with-reason (`docs/v0-spec.md:2100`) | 9 | 10 | `park`/`unpark` | `v_ready`, `internal/verb/prime.go:404` | used as intended |
| dup_of | the canonical task (`docs/v0-spec.md:2102`) | **0** | 0 | `internal/verb/tasks.go:1009` | `internal/rules/rules.go:128` (R7) | unexercised |
| epic | epic homing (`docs/v0-spec.md:2103`) | 81 | 12 | `edit --epic/--detach` | `list --epic`, `prime` | used as intended |
| created_at / updated_at | timestamps (`docs/v0-spec.md:2104`) | 277 | 160 / 174 | verbs | `internal/rules/r17.go:86-87` | used as intended |

### task_links — rows 22 (`docs/v0-spec.md:2132`)

| column | intent | set | distinct | written by | read by | verdict |
|---|---|---|---|---|---|---|
| from_task, to_task | the edge (`docs/v0-spec.md:2133`) | 22 | 19 / 20 | `rel add`, `set-status --dup-of` | `v_ready`, `rel tree` | used as intended |
| type | 4-value vocabulary (`docs/v0-spec.md:2135`) | 22 | **1** (`relates`) | `rel add` | `v_ready` depends-predicate, `rel cycles` | diverges — 3 of 4 values unused |
| note | edge prose (`docs/v0-spec.md:2136`) | 17 | 13 | `rel add --note` | `rel tree` | used as intended |

### stories — rows 79 (`docs/v0-spec.md:2153`)

| column | intent | set | distinct | written by | read by | verdict |
|---|---|---|---|---|---|---|
| epic, id | key (`docs/v0-spec.md:2154`) | 79 | 12 / 19 | `story add` | everywhere | used as intended |
| title | the story (`docs/v0-spec.md:2156`) | 79 | 79 | `story add`, `edit` | `internal/verb/tasks.go:490` | used as intended |
| status | lifecycle (`docs/v0-spec.md:2157`) | 79 | 6 of 6 | `internal/verb/stories.go:242` | `internal/state/state.go:64`, `internal/verb/prime.go:308` | used as intended |
| dod | definition of done (`docs/v0-spec.md:2159`) | 48 | 46 | `story add --dod`, `edit --dod` | `internal/verb/tasks.go:490` (`show` echo) | echo-only |
| consumes | what the story consumes (`docs/v0-spec.md:2159`) | 26 | 27 | `internal/verb/tasks.go:1458` | `internal/verb/tasks.go:490-502` (`show` echo) | echo-only |
| produces | what it produces (`docs/v0-spec.md:2160`) | 27 | 27 | `internal/verb/tasks.go:1459` | `internal/verb/tasks.go:490-502` (`show` echo) | echo-only |
| blocked | the block reason (`docs/v0-spec.md:2161`, `docs/v0-spec.md:4328`) | 2 | 3 | `internal/verb/stories.go:242`, cleared `internal/verb/epics.go:297` | **none** | unread |

`stories.blocked` is written by `story block`, cleared by `story unblock` and
`epic dissolve`; no `SELECT` returns its value, so the reason text the spec
calls a PO-question surface is invisible to `show`, `prime` and `STATE.md`.

### worklog — rows 132 (`docs/v0-spec.md:2167`)

| column | intent | set | distinct | written by | read by | verdict |
|---|---|---|---|---|---|---|
| epic, seq | key (`docs/v0-spec.md:2168`) | 132 | 11 / 22 | story verbs, `worklog add` | close conditions | used as intended |
| story | story id or `V-<n>` (`docs/v0-spec.md:2170`) | 132 | 19 | `internal/verb/stories.go:103` | R4, close rule (2) | used as intended |
| date | episode date (`docs/v0-spec.md:2173`) | 132 | 119 | Go clock | R10 idle clock | used as intended |
| state | episode state (`docs/v0-spec.md:2174`) | 132 | 4 of 4 | story verbs | `internal/rules/rules.go:112` (R5/R6) | used as intended |
| commits | proving range (`docs/v0-spec.md:2175`) | 72 | 71 | `story done --commits` | `internal/rules/rules.go:102` (R5) | used as intended |
| gate | the gate that went green (`docs/v0-spec.md:2176`) | 71 | 57 | `internal/verb/stories.go:103` | **none** | unread |
| review | review reference (`docs/v0-spec.md:2176`) | 53 | 54 | `internal/verb/stories.go:103` | **none** | unread |
| corrects | corrected seq (`docs/v0-spec.md:2177`) | 3 | 3 | `internal/verb/worklog.go:72` | `internal/rules/rules.go:82`, `internal/verify/rules_fs.go:518` | used as intended |
| note | episode prose (`docs/v0-spec.md:2178`) | 22 | 23 | story/worklog verbs | `internal/verb/tasks.go:545` (`show` echo) | echo-only |

`story done` requires `--gate` (`internal/verb/stories.go:396`) and stores it
verbatim, while `show story` selects `seq, date, state, commits, note`
(`internal/verb/tasks.go:545`): 71 of 71 DONE rows carry a gate no surface
prints. One row carries `commits` while not being DONE (72 vs 71).

### artifacts / task_artifacts / epic_artifacts — rows 36 / 31 / 22

| column | intent | set | distinct | written by | read by | verdict |
|---|---|---|---|---|---|---|
| artifacts.id | identity | 36 | 36 | `internal/verb/artifacts.go:406` | link verbs | used as intended |
| artifacts.class | dictionary class (`docs/v0-spec.md:2231`) | 36 | **2** (adr, research) | `internal/verb/artifacts.go:406` | `internal/verify/rules_fs.go:221` | diverges — 3 of 5 classes unused |
| artifacts.scope | second key axis (`docs/v0-spec.md:2231`) | **0** | 1 | `internal/verb/artifacts.go:406` | `internal/verify/rules_fs.go:222` | diverges — axis never used |
| artifacts.relpath | the file (`docs/v0-spec.md:2232`) | 36 | 36 | `internal/verb/artifacts.go:406` | R3, `show` | used as intended |
| artifacts.archived | history flag (`docs/v0-spec.md:2233`) | **0** | 1 | `internal/verb/artifacts.go:605` | `internal/verify/rules_fs.go:223,584` | unexercised |
| artifacts.note | free prose (`docs/v0-spec.md:2234`) | **0** | 1 | **none** (`INSERT` at `internal/verb/artifacts.go:406` omits it) | **none** | unreachable |
| task_artifacts.role | closed 10-value vocabulary (`docs/v0-spec.md:2242`) | 31 | **3** | `internal/verb/artifacts.go:264` | `internal/verb/tasks.go:331`, R13 | diverges (see §3) |
| task_artifacts.note | link prose (`docs/v0-spec.md:2245`) | **0** | 1 | **none** (`internal/verb/artifacts.go:264`) | **none** | unreachable |
| epic_artifacts.role | same vocabulary (`docs/v0-spec.md:2252`) | 22 | **4** | `internal/verb/artifacts.go:267` | `internal/verb/epics.go` show | diverges |
| epic_artifacts.note | link prose (`docs/v0-spec.md:2254`) | **0** | 1 | **none** (`internal/verb/artifacts.go:267`) | **none** | unreachable |

Roles stored: task side `origin-research` 14, `evidence` 9, `grounding` 8;
epic side those three plus `adr`. `home`, `decision-package`, `workdir`,
`output`, `report`, `run` are never written by any door.

### events — rows 1331 (`docs/v0-spec.md:2270`)

| column | intent | set | distinct | written by | read by | verdict |
|---|---|---|---|---|---|---|
| seq | order | 1331 | 1331 | pipeline | `log` | used as intended |
| at | instant (`docs/v0-spec.md:2272`) | 1331 | 604 | `internal/verb/pipeline.go` | `log`, R12 | used as intended |
| entity | §4 grammar (`docs/v0-spec.md:2272`) | 1331 | 358 | pipeline | R8, R12, `log` | used as intended |
| event | 19-value vocabulary (`docs/v0-spec.md:2273`) | 1331 | **14** | pipeline | R8, `log` | diverges — `unlink`, `archive`, `unarchive`, `paths`, `gate-skip` never written |
| detail | verbatim payload (`docs/v0-spec.md:2277`) | 1297 | 1058 | pipeline | `log` | used as intended |

## 2. Free-text fields: structured facts encoded as prose

Counts are rows whose text matches the pattern. "sha-like" is a 7–40 char
hex token containing at least one digit and one letter (the plain hex regex
matches ordinary English words and was discarded).

| field | rows | `S\d+` | `#NNN` | ISO date | sha-like | owner-ruling marker |
|---|---|---|---|---|---|---|
| tasks.status_note | 277 | **70** | 98 | 155 | 123 | 64 |
| tasks.title | 277 | 7 | 10 | 5 | 0 | 4 |
| stories.dod | 79 | 13 | 30 | 21 | 0 | 18 |
| worklog.note | 132 | 4 | 1 | 5 | 2 | 5 |
| worklog.gate | 132 | 1 | 2 | 22 | 12 | 1 |
| worklog.review | 132 | 6 | 19 | 20 | 14 | 6 |
| epic_criteria.evidence | 39 | 15 | 7 | 20 | 19 | 5 |
| epics.goal | 12 | 0 | 3 | 4 | 0 | 4 |
| task_links.note | 22 | 0 | 9 | 0 | 0 | 0 |
| tasks.parked | 9 | 1 | 5 | 3 | 0 | 4 |

`as of dump` appears in 1 story DoD and 2 criteria evidence cells; nowhere in
task notes.

**Task→story attribution.** 73 of 277 tasks name a story id (`S<n>`) in their
title or note. 40 of those also carry an `epic`; **33 carry no epic at all**,
so the story reference is the only link and it is unresolvable — an `S1`
without an epic names no row. No column links a task to a story.
Anonymised examples (ids only): `#5`, `#124`, `#277`.

Other prose-encoded facts: 98 notes carry a `#NNN` that no `task_links` row
mirrors (22 edges exist in total) — a typical note reads "subsumed by #NNN;
see the epic's S-story"; 19 of 39 criteria evidence cells embed a commit sha
as text with no column to hold it; 64 task notes carry a dated owner-ruling
marker, while the ratification record is the events trail
(`docs/v0-spec.md:2305`), not a column.

## 3. Divergences

1. **`task_links.type` collapsed to one value.** 22/22 edges are `relates`;
   `depends`, `supersedes`, `duplicates` (`docs/v0-spec.md:2135`) have zero
   rows, so `v_ready`'s depends-blocking sub-select
   (`internal/schema/ddl.sql:319`) and `rel cycles` never fired on real data,
   and the 98 `#NNN` prose refs do the ordering work `depends` was specified
   for.
2. **`tasks.dup_of` / status `DUPLICATE` / link `duplicates` are a dead
   triangle.** 0 rows across 277 tasks; R7 (`internal/rules/rules.go:128`)
   has nothing to check. Status `LABEL` is likewise never used.
3. **`role='home'` was never once written**, yet R13
   (`internal/verify/rules_fs.go:584`) warns on every OPEN task without one:
   `verify` reports 26 advisories — 26 of 26 OPEN tasks, 100% of its output.
   The spec's R13 intent (`docs/v0-spec.md:2258`) never met practice.
4. **The `scope` axis is unused everywhere.** 0 of 36 artifacts and 0 of 5
   dictionary rows carry a scope (`docs/v0-spec.md:2010`, `:2231`); the
   composite `(class, scope)` FK is effectively a one-column key.
5. **`worklog.gate` and `worklog.review` are write-only.** `story done`
   *requires* `--gate` (`internal/verb/stories.go:396`) and 71 rows carry
   one, but no reader exists — the evidence pointer the project convention
   leans on cannot be surfaced without raw SQL.
6. **`stories.blocked` is write-only.** The one PO-question surface the spec
   names in three columns (`docs/v0-spec.md:4326-4329`) is readable in two.
7. **`consumes`/`produces` are echo-only** and half-empty (26 and 27 of 79).
   No rule, close condition or `prime` field consumes them; they duplicate
   what `dod` and worklog prose already say.
8. **Three `note` columns are unreachable**: `artifacts.note`,
   `task_artifacts.note`, `epic_artifacts.note` — every `INSERT`
   (`internal/verb/artifacts.go:264,267,406`) omits the column and no verb
   updates it. They are specified (`docs/v0-spec.md:2234,2245,2254`) and
   cannot be written through any door.
9. **`epics.status_note` is empty in all 12 rows** (PAUSED/DISSOLVED never
   used; its CHECK at `docs/v0-spec.md:2058` never bound anything), and
   **`artifacts.archived` is never set** — `archive`/`unarchive` are among
   the 5 of 19 event types never written.

## 4. Candidate amendment items

Settled by the data (S) versus an owner trade-off (T).

1. **(T) Task→story attribution: add `tasks.story` (or a `task_stories`
   link)**, constrained against `stories(epic,id)` with `tasks.epic`.
   Evidence: §2 — 73 tasks name a story in prose, 33 with no epic to resolve
   it against. Rides along §17's deferred *schematic task↔story
   blocked-question link* (`docs/v0-spec.md:4871-4872`) and §11.2's stated
   limitation (`docs/v0-spec.md:4333-4337`). Trade-off: a task can outlive
   its story, and §17 deferred this deliberately.
2. **(S) Make `worklog.gate`, `worklog.review` and `stories.blocked`
   readable.** No schema change — extend the `show` projections at
   `internal/verb/tasks.go:545` and `:490`. Evidence: divergences 5 and 6.
   Verb defects, not column defects; listed because a bump is the moment.
3. **(T) Drop or repair the three unreachable `note` columns**
   (`artifacts.note`, `task_artifacts.note`, `epic_artifacts.note`): give
   `artifact add`/`link` a `--note` flag, or drop them. Evidence: divergence
   8. Trade-off: dropping loses a specified affordance; an unwritable column
   is a standing lie in the DDL.
4. **(T) Decide `consumes`/`produces`: drop, or give them a reader.**
   Evidence: divergence 7. Trade-off: they may be intended input to a v0.1
   `stats`/`search` surface (§17 defers both, `docs/v0-spec.md:4845-4846`).
5. **(T) Narrow `task_links.type`, or leave the vocabulary for later use.**
   Evidence: divergence 1. Trade-off: dropping `depends` would remove
   `v_ready`'s only blocking mechanism — a capability, not dead weight.
6. **(T) Decide the duplicate triangle** (`tasks.dup_of`, status
   `DUPLICATE`, link `duplicates`, R7). Evidence: divergence 2. Trade-off:
   zero use in one instance is weak evidence for a general tracker.
7. **(S) Fix R13 or the `home` role, one of the two.** Either seed a home
   role at `create`, or make R13 conditional. Evidence: divergence 3 — 100%
   advisory noise. This is a rule/verb change, no column changes.
8. **(T) Collapse the `(class, scope)` composite key to `class`.** Evidence:
   divergence 4. Trade-off: `scope` is the multi-root affordance the path
   dictionary was designed around; unused here ≠ unusable elsewhere.
9. **(T) Add a structured provenance cell to `epic_criteria`** (`commits` or
   `anchor`). Evidence: §2 — 19 of 39 evidence cells embed a sha as prose;
   rides along §17's snapshot-anchor doc-lint (`docs/v0-spec.md:4858-4863`),
   which wants that value machine-readable. Trade-off: free prose by design.
10. **(S) Record the five never-written event types** (`unlink`, `archive`,
    `unarchive`, `paths`, `gate-skip`) as unexercised, not dead — each has a
    writing verb. No change proposed; listed so a bump does not prune them.

Items 2, 7 and 10 need no schema change and could land before a bump; items
1, 3, 4, 5, 6, 8 and 9 are owner trade-offs.

## 5. Method and limitations

- The tracked dump was copied to a private working folder and loaded into a
  throwaway SQLite file there; the live database was never opened and no
  write verb was run. Only `verify` (read-only) ran against the instance.
  The four scripts live in that private working folder and are not tracked.
  Anchor: `as of dump 7d352f916623`.
- "Unread" means: no `SELECT`, scan or predicate naming the column outside
  `internal/dump/`, `internal/load/`, `internal/schema/` and
  `internal/rules/r17.go`. Grep-based over `*.go` excluding tests; a reader
  building SQL by cross-line concatenation could have been missed, so every
  column in the reported unread set was re-checked by reading its verb file.
- Not determined: whether test fixtures exercise the unused enum values (the
  verdicts above describe *recorded tracker data*, not test coverage);
  whether the `import` doors can seat values the verbs cannot; and whether
  any unused vocabulary is exercised in an instance other than this one —
  this repository's tracker is the only corpus read.
- The prose patterns in §2 are regular expressions over one instance's
  English text. `#NNN` also matches ordinary numbering, and the date pattern
  matches dates written for other reasons; treat the counts as upper bounds
  on the phenomenon, and the `S\d+` task-attribution count (73) as the one
  checked by hand against the task ids listed.
