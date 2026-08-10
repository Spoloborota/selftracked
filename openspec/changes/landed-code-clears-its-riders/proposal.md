# Change: landed code clears its "routed as a task" riders

Status: **accepted** · raised 2026-08-10 by the B5-L6 landing (tasks #157,
#132, #133) · accepted by delegated ruling under the PO #139 autonomous
regime 2026-08-10, overridable until push · applied the same day.

## Proposal

Target: `docs/v0-spec.md` — every live-text rider that states its
enforcement is pending and is now false because the routed code landed in
B5 (the revision-history mentions stay: they are narrative and true);
revision 3.74 → 3.75. Precedent: the `config` row dropped its identical
rider when its enforcement landed, and the clearing travelled the
amendment flow.

Delta, six sites, wording only — no rule content changes:

- §7 R11's row: "Enforcement routed as a code task; today's silence is
  pinned by the variant table's own row below" → the enforcement landed
  (task #157); the variant table's fifth row exercises it.
- §8.4: "(second-pass rider; message alignment routed as a task)" → the
  alignment landed (task #132).
- §9's gitignore paragraph: "(template update routed as a task)" → the
  template update landed (task #133).
- §5.7's comment fence ("Enforcement is routed as a code task") and the
  §6.2 `story` and `worklog` rows' twin riders → the commits three-form
  gate landed (task #158, B5-L3).
- §6.1's constraint-class bullet ("routed as code tasks (#113 and the
  sites its convention reaches)") → the first classes landed (#113's
  artifact-link family and its B5 siblings); the convention stays
  standing for further raw pass-through sites as their batches touch
  them.
- §6.2's `import` row ("message routed as a code task") → the
  unknown-section message landed (task #134, S5).

## Evidence anchor

B5-L6: `internal/verify/r11.go` (the chaining branch tests the exec bits;
TC-HOOKS-49 re-pinned contract), `internal/verb/pipeline.go`
(divergenceSelectingTest/divergenceRecoveries, the three §8.4 arms),
`internal/scaffold/templates/gitignore` + `.gitignore` (all four staging
patterns explicit; init fixture check-ignores each). All three tasks DONE
with red proofs and green gates in the same landing commit.
