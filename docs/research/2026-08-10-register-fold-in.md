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
  zone contributions (3 + 3 + 5 + 5 across the story/timing, path,
  import and task/relation zones — findings B/n13, D/n19, H/n13, C/n15).
  The **distinct** tokens new to the register's complement are ten:
  `mismatch`, `chain`, `control-chars`, `containment`, `path-exists`,
  `future-date`, `date`, `dup-target`, `story-exists`, `status` — plus
  `migration-race` from SS-55's third branch (E/n15), which the corpus
  line files under SS-55 rather than SS-1. Three of the sixteen
  contributions duplicate each other across zones, and two more
  (`not-found`, `terminal`) are among the specification's named seven and
  so never belonged to the complement. The register states the distinct
  set.
- **SS-44, the failure-direction matrix.** Directions beyond the
  first-pass missing-copy case, from findings F/n18 and G/n20: a missing
  template is a pair-table error (not DRIFT); with both sides missing
  only the template error prints; an empty pair table fails the
  comparison run but `--list` still exits 0; a symlinked or otherwise
  irregular component on either side of a pair is red at the first such
  component; a malformed row is red; a `..`-bearing row refuses the whole
  run, `--list` included.

Both expansions were refuter-confirmed empirically during the second pass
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
run ledger). An independent verification pass over the complete diff
follows before #137 closes; its verdicts are recorded in the tracker's
evidence, and the consequential pass over `docs/v0-test-design.md` (char
rows whose silence the corpus answers; §12/§13 counts) travels with the
same task.
