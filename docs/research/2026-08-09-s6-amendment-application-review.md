# S6 amendment application — four-critic review and verification

Date: 2026-08-09. Story: `stabilization` S6, owner-commissioned: apply the
nineteen phase-2 amendment proposals the owner ratified the same day
(task #100; the ratification also settled #91, whose own amendment is
tracked by #125 and is not part of this story). Application was
spec-first per the project's flow: `docs/v0-spec.md` moved revision
3.44 → 3.63 in five commits (2228f1b, e6b080c, 55d31e1, 0ebd0f2,
a981a73), one revision per amendment, and every code deliverable was
routed as a tracker task rather than landed silently: #126 (R11
existence/relativity/mode), #127 (`epic dissolve` terminal precheck),
#128 (path-root bounds at three doors), #129 (`load` closed meta key
set), #131 (`config set` canonical decimal), #132 (divergence-refusal
messages name both directions), #133 (gitignore staging patterns), #134
(unknown-section refusal names the vocabulary), #135 (R12 predicate).
Two discoveries made en route were filed rather than absorbed: #130
(re-import into a carrying instance silently duplicates worklog rows)
and, from the review below, #136 (load-door value validation for the
configuration keys — an owner decision).

## Review method

Four fresh-context, read-only critics ran in parallel under
non-overlapping lenses per the critic protocol: proposal fidelity (all
19 proposals diffed against the landed spec text), internal consistency
and regression (including a full deleted-line walk of the 526-line
diff), code-factual claims (every implementation assertion in the added
spec text re-derived from the Go source), and the standing
security-and-leak lens. Findings were adjudicated by the coordinating
agent into a per-finding ledger, fixed as one targeted batch (spec rev
3.64, commit 2037b68), and the batch was verified by an independent
fresh verifier that re-derived every fix and walked every deleted line
of the fix diff.

## What the critics found (adjudicated, all accepted)

- **A fabricated citation.** The applied §8.5 sentence grounded the load
  door's boundary claim in "§10.2", a section that does not exist in the
  spec — the number was copied from the audit document, where it named a
  section of the entity-state reference, not of the spec. Corrected to
  ground in §8.5's own declaration and §16's fuzzing mandate.
- **An overstated ADR.** The `link` row's new sentence framed ADR 0001
  as sanctioning the symlink-resolution layer; the ADR's decision
  declares filesystem containment out of scope and sanctions nothing.
  Rewritten to document the layer as-is under the ADR's actual stance —
  which also covers the residual the security lens surfaced: a
  lexically in-bound dictionary root whose target is an
  outside-pointing symlink.
- **A wrong rationale on a security rule.** R12's new terminal-story
  clause claimed a rowless terminal story "has no lawful producer";
  the code-claims critic proved `import`'s explicit stories section
  lawfully produces exactly that under `--legacy`. The clause now
  states the honest boundary and routes the discriminator design to
  #135, the owner ratifying the outcome.
- **Unbounded echo obligations.** Two new refusal contracts (unknown
  md-table section, unknown meta key) obliged naming untrusted tokens
  with no bound while #112 tracks exactly that failure class; both now
  say the token is echoed bounded, and #129/#134 carry the requirement.
- **Register mismatches.** Two spec-first passages read as implemented
  behaviour without their inline routed-as-a-task markers (the §8.5
  filter, the epic row's precheck); both marked. §6.1's read-verb
  bullet now names the §8.4 redump heal among gate writes. All 19
  proposal status lines carried a stale "owner ratification pending"
  beside the new ratified stamp; dropped.
- **Everything else held.** The fidelity critic confirmed 19/19
  proposals applied with no other deviation; the consistency critic's
  deleted-line walk found no normative loss and the revision chain
  3.44 → 3.63 intact; the code-claims critic verified the remaining
  claim clusters (absent-config-key behaviours, `init --force`
  semantics, exit-code split, sidecar arm order, migration-gate edge
  cases, control-character set, R1 gating, last-wins flags, import
  ordering and events obligations, staging-file producers) true against
  the source; the security lens found the delta publication-clean
  (non-ASCII, secrets, machine-identifying data, pilot signals — all
  swept with commands attached, nothing found).

## Verification

The independent verifier re-derived all ledger ids against commit
2037b68: every fix LANDED, and the mandatory deleted-line walk of the
fix batch found zero fix-loss. Ledger arithmetic by script: 14 rows,
11 verified-landed, 3 initially pending the owner. Same day the owner
signed all twelve fork resolutions and ruled #136 the strict way —
the load door validates the three configuration values against
`config set`'s domain, applied as the owner-directed amendment
`load-validates-the-configuration-values` (spec rev 3.65), its code
riding #129 beside the key filter. The last row — the accepted
residue that the read-verb heal's locking discipline is unstated
(inert until a second schema version exists) — the owner accepted the
same day, closing the ledger at fourteen of fourteen rows terminal.

## Where the round's raw material lives

Critic and verifier reports were salvaged verbatim to the local
unversioned holding for this round (under `work/local/`), alongside the
fix ledger; they stay out of the repository by the salvage rule
(fail-closed before sanitization). This document is the round's tracked
record.
