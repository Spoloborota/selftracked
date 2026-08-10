# Register candidates from the phase-3 design — evidence and routing (task #138)

Date: 2026-08-10. Task: #138, executed under the autonomous-run mandate
(PO decision #139). The phase-3 test designers met ten questions the
oracle's registers did not hold (`docs/v0-test-design.md` §12 routes them
here by name). Each was researched against the specification, the oracle
and the binary — code-read plus sandboxed probes outside the repository —
and routed. Probes ran 2026-08-10 against the tree at oracle revision 3;
they are **not** owner-ratified, so no probe result enters a register row:
new entries are filed as questions only, and this record is the tracked
home of the evidence until a future corpus ratifies it.

## Routing summary

| # | Candidate | Route |
|---|---|---|
| 1 | `edit` flag domains per reference form | **SS-60** filed; the oracle-vs-binary contradiction on story `--title` routes as **task #140** |
| 2 | `criteria add` with both spellings identical | **SS-61** filed |
| 3 | `create --status` terminal-value refusal layer | **SS-62** filed |
| 4 | `rel add` of an existing edge | **SS-63** filed; message-shape half rides #113's constraint class |
| 5 | Cycle graph: per type or union | **SS-64** filed + amendment proposal `cycle-scope-is-stated` (parks for the owner) |
| 6 | `commits` three-form domain enforcement | **SS-65** filed + amendment proposal `worklog-commits-shape-is-gated` (parks for the owner) |
| 7 | `config set` VALUE: positional guard vs value domain | **SS-66** filed (an SS-57 sibling at the dispatcher/verb boundary) |
| 8 | Subverb positional-elision table | **Dissolved** — the spec states the full table (§6.2, one paragraph); the oracle cites it deliberately rather than reprinting (durable documents do not duplicate); no silence exists |
| 9 | Two-writer stop among #132's three divergence refusals | **Dissolved** — the three are absent sidecar, absent tracked dump, external change (§8.4 first bullet); the two-writer accident is a separate §8.4 bullet (merge conflicts / duplicate-PK `load` failures), and `busy` is §3.1 lock contention, unrelated |
| 10 | E-INSTANCE walk-bounds paragraph outside §2's devices | **Oracle structure fix, revision 4** — §7.1.1's and §5.5.2's preambles now declare their beneath-table material and §2's enumeration carries both |

## Evidence digests (probe answers, unratified)

1. **`edit` flag domains.** The code switches on reference kind with
   per-branch required-flag gates, not a column map: an epic edit requires
   `--goal` and silently ignores every other flag; a story edit requires
   one of `--dod`/`--consumes`/`--produces` and silently ignores
   `--title`/`--goal`/`--note`/`--epic`/`--detach`; only the task branch
   refuses cross-domain flags outright. Observed: `edit epic:demo/S1
   --title T` is refused ("editing a story takes
   --dod/--consumes/--produces") while the oracle's §5.3.2 header lists
   `--title` among the story `edit` flags — the contradiction #140
   adjudicates (a story's title otherwise has **no correction path**, the
   same class as T-7). Silent drop: `edit epic:demo --goal G --dod X
   --title X` exits 0 and logs only the goal change.
2. **`criteria add` identical pair** is accepted (exit 0), the value
   attributed to `--text` for downstream quoting; only differing values
   refuse `usage`.
3. **`create --status DONE`** refuses at the **verb body**, exit 1, code
   `status`, "create cannot produce status "DONE"; terminal statuses
   exist only via import" — an unknown value takes the identical branch.
4. **`rel add` re-add** has no pre-check: the composite PRIMARY KEY
   aborts, exit 1, code `constraint`, message = the driver's raw text
   ("UNIQUE constraint failed: task_links.from_task, …" with the extended
   code); a differing `--note` does not upsert. `rel rm` of a nonexistent
   edge refuses `not-found` at the verb (rows-affected), confirming
   SS-38's recorded answer.
5. **Cycle graph is per link type**: `wouldCycle` walks edges of the
   added type only, and `rel cycles` scans the two types separately — a
   mixed loop (`1 depends 2`, `2 supersedes 1`) is accepted and reported
   by nothing, `verify` included (R7 covers `duplicates` chains only).
6. **`commits` three-form domain has no write-time gate at any layer**:
   no CHECK (the domain is a schema comment), no verb validation beyond
   non-emptiness and the control-character screen. `story done --commits
   "not a sha at all, prose"` exits 0; the instance is then permanently
   R5-red — worklog is append-only and R5 reads every non-`legacy:` row
   with no notion of supersession — and R5 splits the cell on whitespace,
   one violation per word.
7. **`config set` VALUE is a positional**, so §3.2's leading-dash guard
   fires first: `config set idle_days -1` is a dispatcher `usage` refusal
   at exit 2 — the §6.2 value-domain refusal (exit 1) is never reached
   for a signed value. (`007`/`+5` are accepted verbatim — the already
   routed canonical-decimal gap, spec §6.2's own clause.)
8. Spec §6.2's signature-conventions paragraph states the complete
   elision table; the oracle §2.1 quotes the rule and cites the section.
   A reader deriving arity works from the spec, by design.
9. Spec §8.4: the three refusals name both directions and the selecting
   test; the two-writer bullet is excluded by its own mechanism
   (conflicts, not refusals). Residual observation, no action: no
   sentence states the exclusion — it is inferable only.
10. The design's P1 rule (`docs/v0-test-design.md` §2) had widened its
    admitted sources by its own authority to read the two undeclared
    beneath-table passages; revision 4 moves the declaration into the
    oracle where §2's device says it belongs. The P1 text now reads as a
    (correct) restatement rather than a patch.

## What was not done, and why

- No probe result was written into a register row: the fold-in device
  (oracle revision 3) is scoped to the owner-ratified corpus, and this
  session's probes are not ratified. The rows carry questions.
- The two amendment proposals were drafted and parked, not applied: the
  spec changes only by ratification (#100 pattern; ratification task
  filed IN-REVIEW).
- #140 was filed rather than the oracle cell silently corrected: which
  side is wrong (the binary refusing story `--title`, or the oracle's
  flag reading) is an adjudication with a product consequence — a story
  title's only correction path — and the spec is silent, so neither side
  can be called the defect from the desk.
