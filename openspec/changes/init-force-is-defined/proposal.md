# Change: `init --force` is defined in §9

Target: `docs/v0-spec.md` §9 (a new short paragraph defining the flag)
and §6.2 (the `init` row's note gains the pointer). No code change — the
spec catches up to implemented semantics the audit adjudicated correct.
Resolves the reference's `T-12` and `SS-30`.
Status: **proposed** · raised 2026-07-27 by the phase-2 divergence audit
(epic `stabilization`, story S3;
`docs/research/2026-07-27-model-vs-code-divergence-audit.md` §2.2 F-1) ·
review tier FULL (plan §5, D-EP7) · owner ratification pending.

## Why

The verb catalog lists `init [--force]`; §9 never defines the flag; §16
makes non-overwrite "what makes `init` safe to re-run on a live
repository". The spec-derived reference filed the undefined flag as
tension `T-12` and silence `SS-30`.

The implementation defines it fully (`internal/scaffold/scaffold.go`,
empirically confirmed):

- On a **clone** (tracked dump present, no local database), `init
  --force` refuses exactly as plain `init` does — the flag does not
  bypass the clone door (`load` is that door).
- On an **existing tracker**, plain `init` refuses `exists` (exit 1);
  `init --force` proceeds: it opens the database **read-only** and
  re-renders only the derived surfaces — `dump.sql`, `STATE.md`, the
  sidecar — dropping no row and writing no entity.
- Generated scaffold documents are written by the same non-overwriting
  path with or without the flag: an absent document is created, a present
  one is never overwritten. `--force` does not reach them, so §16's
  non-overwrite property survives the flag.

## What changes

§9 gains one paragraph after the `init` enumeration: **`init --force`
re-initializes over an existing tracker**: it refuses on a clone (the
tracked-dump-no-database state belongs to `load`), and on an existing
tracker it opens the database read-only and regenerates only the derived
pair and the sidecar — no entity row is written or dropped, and generated
documents keep `init`'s never-overwrite rule, absent ones created,
present ones untouched. §6.2's `init` row's note becomes "§9 (incl.
`--force`)".

## Consequences accepted

- `init --force` in the externally-diverged state regenerates the pair
  from the local database — the local-DB-is-good move. This is the
  documented recovery direction of §8.4 performed explicitly by an
  operator, not silently by a hook; the paragraph states it so the choice
  is informed.
- The reference's `T-12`/`SS-30` entries and the E-SCAFFOLD cells are
  rewritten via the audit's oracle-corrections task once accepted.
