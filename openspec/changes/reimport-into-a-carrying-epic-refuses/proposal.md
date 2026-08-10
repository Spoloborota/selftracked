# Change: an import whose corpus carries worklog rows for an epic that already has them refuses

Target: `docs/v0-spec.md` §6.2 (the `import` row — one new refusal) and the
source-map determinism qualification in the §10 import-events prose;
revision 3.67 → 3.68. `internal/verb/import_insert.go` — the refusal in the
worklog insert path, before any row is written. New red fixture. No schema
change. Status: **accepted** · raised 2026-08-10 by task #130 under epic
`hardening`, story S5 (batch B4) · review tier **MEDIUM** (phase-4 spec §3)
· accepted by delegated ruling under the PO #139 autonomous regime
2026-08-10, overridable until push · applied to the spec at rev 3.68.

## Why

Task #130 (second-pass audit): re-importing a corpus whose epic already has
worklog rows inserts every row again — no dedupe, no warning, `verify`
green. `insertWorklog` continues seq from the instance's high-water
(`maxSeq`), so the duplicates are contiguous and R-rule-clean. The worklog
table is append-only by design: no verb can withdraw the duplicated rows
afterwards, which makes this the one import mistake the operator cannot
repair without a restore.

The epics section already refuses this shape for its own entity (`epic %q
already exists in the instance`), so a full re-import of the same corpus
refuses today — but only because the epic row gets there first. A
worklog-bearing corpus for an epic created live, or a corpus trimmed to its
worklog section, reaches `insertWorklog` and duplicates silently. The
existing determinism prose acknowledges the hole rather than closing it:
"two imports of the same file byte-agree" is qualified as holding on a
fresh instance "and NOT on a re-import into an instance already carrying
that epic's rows".

## What changes

**`import` refuses a corpus that supplies worklog rows for an epic that
already carries worklog rows in the instance.** The check runs per epic in
the worklog insert path before any insert; the refusal is atomic — the
whole batch is rejected, consistent with the door's other verdicts
(`epic-exists`, the inserted-nothing refusal, the date bounds). The refusal
names the epic (bounded) and states the reason: appended duplicates in an
append-only table cannot be withdrawn. Code `{"code":"worklog-exists"}`,
exit 1, joining `epic-exists` in the refusal vocabulary.

**The determinism qualification simplifies.** With the refusal in place, a
re-import into a carrying instance never reaches the source map, so the
"NOT on a re-import" carve-out describes an unreachable case; the spec
states the refusal where the carve-out stood. Seq still continues from the
high-water for the case that remains legal — worklog rows for an epic whose
existing rows are zero.

An epic that exists in the instance but has **no** worklog rows stays
importable-into: no duplication is possible there, and refusing it would
break the legitimate "epic created live, history imported once" flow.

## Alternatives considered and rejected

**Warn and insert.** Rejected: the design's fixed contract (TC-EVENT-39)
is that "the duplicate-row consequence is closed" — a warning beside the
same duplicated rows closes nothing, and the table's append-only property
makes the damage permanent. The inserted-nothing amendment already
rejected warn-beside-exit-0 on this surface once.

**Dedupe — skip rows already present.** Rejected: the corpus has no row
identity to dedupe on. Seq is assigned by the importer, not carried by the
corpus; identity would have to be the fuzzy value tuple, and a partially
overlapping corpus (the file edited between imports) breaks the ascending
per-epic date order the importer must produce — rows older than the
existing high-water cannot be legally appended at all, so dedupe
degenerates into refusal for exactly the cases where it is not trivial.

**Refuse only when the corpus's rows byte-match existing rows.** Rejected:
it turns the door into a diff engine and still leaves the partial-overlap
ordering problem; the simple shape — carrying epic refuses — is the one an
operator can predict.

## Consequences accepted with this change

An operator who maintains a hand-kept worklog file and re-imports it as it
grows loses that flow: the second import refuses. This is accepted — that
flow was already producing silent duplicates, and the supported shape
(import history once into a fresh or non-carrying epic; append live rows
with `worklog add`) is stated by the refusal message. TC-SW-19, the
characterization row pinning today's silent duplication, is re-pinned with
this landing to assert the refusal.
