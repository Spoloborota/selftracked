# When `criteria add`/`edit` open the approval record — options

Date: 2026-10-07. Facts checked at commit `0c3831f`. A fork raised by the
closing round of story S4 and frozen to the tracker: the applied
specification and the code state opposite orders, and the specification
sentence is the ratified proposal's own wording.

## The fact

- `docs/v0-spec.md:3307` (§6.2, the `criteria` row), verbatim from
  `openspec/changes/runnable-criteria-run-only-when-approved-here/proposal.md:58`
  (revision 3.181, commit `11f32e7`): `criteria add` and `edit` "open the
  record for append before their transaction (creating directory and
  file)"; the same row: "Each failure is met before any write".
- `internal/verb/criteria_approval.go:94-98` (`openApprovalAppend`): "It
  is called INSIDE the door's transaction, after every tracker-side
  refusal (terminal, not-found, no-change), so a record that cannot be
  used refuses before any write and a tracker refusal never creates the
  record." `internal/verb/criteria.go:271` says the same for `add`.
- Observable difference: under the spec's order a `criteria add` on a
  missing epic creates `.git/selftracked/approved-criteria` before it
  refuses `not-found`; under the code's order it creates nothing (pinned
  since commit `0c3831f` by `internal/cli/testdata/criteria-approve.txtar`).
  The precedence among record, git and tracker-side refusals is stated
  nowhere.

## Options

(a) The spec follows the code: "open the record for append inside their
    transaction, after every tracker-side refusal and before the row is
    written". Both of the row's promises hold (no write precedes a
    failure; a refused write leaves no file). Cost: one sentence; a
    reading the ratified text did not make, so an owner's word.
(b) The code follows the spec: open before the transaction. A refused
    add then creates the directory and an empty record. Cost: code
    reorder plus a test change; that pin is reversed.
(c) Leave both and state the residue. Not a cure.

## Recommendation

(a): the code's order keeps "each failure is met before any write" and
adds that a refused write touches nothing; the spec sentence predates the
implementation detail it now contradicts.
