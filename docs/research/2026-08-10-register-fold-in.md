# Register fold-in — the ratified audit corpus enters the oracle's registers (task #137)

Date: 2026-08-10. Task: #137, executed under the autonomous-run mandate
recorded as PO decision #139. Target:
`docs/v0-entity-state-reference.md`, revision 2 → revision 3.

## 1. What was folded, and from where

The two phase-2 divergence audits answered nearly every open question the
oracle's registers hold: the first pass recorded the code's answer for all
57 then-live `SS-n` entries
(`docs/research/2026-07-27-model-vs-code-divergence-audit.md` §4), and the
second pass corrected and extended that corpus with ~40 refinements
(`docs/research/2026-07-27-divergence-audit-second-pass.md` §3, "the
ratification corpus — the registers themselves stay the single home once
ratified"). The owner ratified the phase-2 corpus on 2026-08-09 (#100), so
revision 3 moves the answers into the registers, which are now the single
home:

- **51 live `SS-n` rows** gained an appended **"The code's answer"** block
  (`audit:first-pass §4`, second-pass material `audit:second-pass §3`).
  Withdrawn rows (SS-23, SS-25, SS-30, SS-34, SS-43, SS-45, SS-54) were
  not touched; SS-31 already carried its surviving shape's answer from
  revision 2.
- **3 tension rows extended**: T-4 (R13 counts a dangling ephemeral home
  as live, suppressing the exact advisory its rationale preserves), T-8
  (a third-point field-order divergence beyond the two pinned
  adjacencies), T-17 (a malformed correction row survives `load`'s
  pre-rename battery and the §8.6 rebuild — R4's exclusion is stated in
  the code's own comment).
- **4 citing-cell corrections** where a cell asserted what the corpus
  corrects: the §5.1.1 BACKLOG × `epic close` message (the code prints
  only the dissolve-it-instead half; the admissible-source half belongs to
  the other, exclusive branch), the E-STORY events prose and the §5.3.1
  PLANNED × `block` cell (block's events detail is `block: <reason>`,
  prefixed — only unblock's resolution rides verbatim), and the §5.5.1
  LABEL × `reopen --why` cell (the terminal-epic guard precedes the
  status check, so the refusal on a terminal-epic-homed task is
  `terminal` and no matrix abort is reachable from `reopen`).

Recording is not ratification: every entry that was live stays live — the
specification is still silent until an amendment answers it — and the
device is declared in the §12 preamble and the revision note.

## 2. Decisions taken while folding (coordinator's, recorded here)

1. **SS-26's reachability wording.** The compressed corpus line says the
   load door admits a stories row with non-empty `blocked` "alongside
   IN-PROGRESS"; the underlying refuter-confirmed finding (and the CHECK's
   own predicate) show the door admits it alongside a **non**-IN-PROGRESS
   status (READY in the probe), which is what lets `story start` reach the
   DoR CHECK. The register records the finding's wording, not the corpus
   line's slip.
2. **LABEL × `reopen` phrasing tightened.** "The matrix is unreachable
   from `reopen` on any path" is true of a matrix **abort**;
   `tasks_transition` does fire on a successful reopen's UPDATE, whose
   edges are matrix-permitted. The cell says so precisely.
3. **SS-38's first-pass sentence superseded.** The first pass recorded the
   re-role probe as "matching the oracle's absence-of-guard reading"; the
   second pass showed re-role is refused (`constraint`, exit 1, plain
   INSERT, role never updated). The register carries the second-pass fact
   and drops the superseded clause rather than printing both.
4. **Typography.** The doc's set has `≥` and not `≤`; "zero or less" is
   written out (SS-41).

## 3. Enumerated expansions re-derived from the archived working papers

Two corpus lines are compressed counts whose members the tracked audit
documents do not name. The members were re-derived at fold time from the
audits' archived, refuter-confirmed working papers (retained locally with
the audit's working materials; not tracked) and are recorded here so the
register's text has a tracked source:

- **SS-1, "sixteen further observed tokens".** Sixteen is the count of
  per-zone contributions (3 + 3 + 5 + 5 — findings B/n13, D/n19, H/n13,
  C/n15). The arithmetic: sixteen contributions reduce to **thirteen**
  distinct tokens (`control-chars` appears three times, `path-exists`
  twice); of the thirteen, two (`not-found`, `terminal`) are among the
  specification's named seven and never belonged to the complement, and
  one (`blocked`) was already in the first-pass complement — leaving
  **ten** tokens new to the register: `mismatch`, `chain`,
  `control-chars`, `containment`, `path-exists`, `future-date`, `date`,
  `dup-target`, `story-exists`, `status`. The eleventh token the register
  states, `migration-race`, is not among the sixteen: it rides in from
  SS-55's third branch (finding E/n15).
- **SS-44, the failure-direction matrix.** Directions beyond the
  first-pass missing-copy case, from findings F/n18 and G/n20: a missing
  template is a pair-table error (not DRIFT); with both sides missing
  only the template error prints; an empty pair table fails the
  comparison run but `--list` still exits 0; a symlinked or otherwise
  irregular component on either side of a pair is red at the first such
  component; a malformed row is red; a `..`-bearing row refuses the whole
  run, `--list` included.

Three smaller rows also carry archive-derived detail beyond their
compressed corpus lines, each from a refuter-confirmed finding:

- **SS-7** states the full events-detail census — `add: <title>`, bare
  `ready`/`start`, `block: <reason>`, the verbatim resolution,
  `done: <commits>; gate: <gate>`, `dissolve: <why>` — from finding
  B/n2's literal census of `stories.go`, where the corpus line names only
  "block's detail prefix".
- **SS-22** states the replacement trichotomy (an empty file, an
  unreadable file, and a directory at the salt path are all
  decided-but-absent — the omitted-field outcome, never a fallback
  digest) from finding F/n14, beyond the corpus line's "silent
  digest-change consequence".
- **SS-41** states the non-integer case (a dispatcher parse error at
  exit 2) from finding E/n24, beyond the corpus line's "non-positive
  `--limit` handling".

All expansions were refuter-confirmed empirically during the second pass
(sandboxed probes; evidence retained with the audit's working materials)
and were not re-executed at fold time — the same graded-depth rule the
second-pass audit declares for its own doc-only refinements.

## 4. Method and verification

Applied by three sequential fixer agents against a coordinator-authored
itemized brief (the #99 pattern), one item per register row, deterministic
structural checks after every batch: 59 `SS-n` and 21 `T-n` ids each
exactly once, every edited row a single physical line with balanced cells,
no non-English text, no new provenance-mark forms, exactly one file
changed. The third batch's fixer re-derived every factual claim it wrote
from the code rather than trusting the brief (file:line evidence in the
run ledger).

**Verification.** An independent verifier walked the complete diff: all 60
brief items LANDED, a cell-wise deleted-line walk found zero fix-loss (68
of 69 replaced lines strictly append-only; the one rewrite is itself a
brief item), and ~20 rows plus every quoted code string were re-derived
against the sources and the binary's tree. The pass returned eight
findings — one major (SS-26's mark pointing at a corpus line whose wording
its own underlying finding corrects) and seven minor (mark scope,
arithmetic, attribution, style). All eight were adjudicated accepted,
fixed in one targeted batch, and re-verified by the same verifier per
item: 8/8 LANDED, zero fix-loss, structural battery clean.

**The consequential pass over `docs/v0-test-design.md`.** All 166 case
rows citing a folded register id were checked against the recorded
answers. The reclass trigger the task note anticipated (char → contract
where a silence closes) did not fire: recording is not ratification, no
spec sentence landed, every entry stays live — so every `char` case's
anchor is unchanged in kind and no case changed class. 22 rows were
edited: 19 stale-phrasing rows whose "the reference records no stated
outcome" clauses the fold-in falsified (each sharpened to pin the recorded
answer, spec-silence clauses kept), 2 rows whose pinned expectation the
recorded answers contradicted (TC-SKIP-07 — a repeated `gate skip-mark`
silently overwrites, last-wins; TC-DIM-10 — no verb DoR test exists, the
CHECK is the sole gate), and TC-DB-31 reworked to drive the gate function
directly (the SS-55 race being unreachable in this build) with TC-SW-10's
sequence twin re-scoped to the reachable interleaving. §12's coverage
prose was updated to match; `scripts/check-test-design.py` exits 0 with
class counts unchanged (char 181 / contract 1307 / pending 47 /
regression 29 over 1564 cases).
