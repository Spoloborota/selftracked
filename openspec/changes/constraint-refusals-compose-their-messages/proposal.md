# Change: a constraint-class refusal composes its own message instead of passing the driver's through

Status: **accepted** · owner ruling on task #113 (option B), given
2026-08-10 and recorded in the task's events trail · the `SS-26` slice ·
review tier FULL (plan §5) · accepted by delegated ruling under the PO
#139 autonomous regime 2026-08-10, overridable until push · applied to the
spec the same day

## Proposal

Target: `docs/v0-spec.md` §6.1's error-shape convention — the bullet
fixing the JSON error envelope and the exit-code classes, which today says
what a refusal's **code** and **exit** are and nothing about its message,
so a SQLITE_CONSTRAINT-family failure surfaces the driver's own string.

Delta, one class-level sentence: a refusal in the **constraint class**
carries an operator-facing message **composed by the tool**, naming the
entities involved and the conflict — an artifact already linked to the
named task or epic with the role it already carries, a link row that
already exists, a role outside the closed vocabulary — and the driver's
raw text is not surfaced. **Exit codes and JSON `code` tokens are
unchanged**: §6.1 already fixes those, and this changes only what the
`message` field carries.

The **artifact-link class lands first** — `link`'s out-of-vocabulary role,
its duplicate `(task, artifact)` / `(epic, artifact)` pair, and its foreign
keys, which today reach the caller as
`internal/verb/artifacts.go:132-133`'s unwrapped driver error. The
convention is stated at the class, not at that one door, so the same
composition applies at the other raw pass-through sites **as their batches
touch them** — `rel add`'s PRIMARY KEY abort on an already-existing
`(from, type, to)` edge (the entity reference's `SS-63`) and the
`set-status` DONE/WONT-DO note CHECK (tracker #96) among them. A
convention written as one door's fix is one the next door does not
inherit; that is why the sentence is class-level and the landing is
incremental.

Code is **routed as code tasks (#113 and the sites its convention
reaches)**, riding batches B5/B6; the spec sentence lands first, per the
ruling's own sequencing. TC-REG-19 rides that code, not this spec landing.

## Evidence anchor

Owner ruling, task #113's events trail (`git show
HEAD:.selftracked/dump.sql`, events seq 616, 2026-08-10): "option B —
composed operator-facing messages for the constraint-refusal class,
replacing the raw driver pass-through … the spec sentence lands FIRST …
then the code: the artifact-link class the task names (out-of-vocabulary
role, duplicate pair, FK) plus the same convention at the other raw
pass-through sites as their batches touch them (rel add's PK refusal from
SS-63 among them) … exit codes and JSON codes unchanged (spec s6.1 already
fixes those)." Code, read this pass:
`internal/verb/artifacts.go:132-133` — `if _, err :=
tx.ExecContext(ctx, q, args...); err != nil { return nil, err }` with the
`//nolint:wrapcheck` comment "role vocabulary and FKs speak through the
mapper", i.e. the driver's string is the message. The open question this
resolves is the entity reference's `SS-26` (abort message shape), whose
`SS-63` neighbour names the same class.
