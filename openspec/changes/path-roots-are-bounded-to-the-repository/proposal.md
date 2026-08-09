# Change: artifact/path roots and relpaths are cleaned but not meaningfully constrained

Status: **accepted** · ratified 2026-08-09 by the owner (task #100) · applied rev 3.51 spec-side (stabilization S6; code routed as a task) · raised 2026-07-27 by the phase-2 second-pass
divergence audit (epic `stabilization`, story S5; the second-pass audit
document under docs/research/ carries the finding and its adjudication)
· review tier FULL (plan §5, D-EP7) · owner ratification pending.

## Proposal (adjudicated second-pass finding)

Target: docs/v0-spec.md §5.2 (path_dictionary) and §6.2 (the `paths` and `link` rows), with a consequential clarification in §7 (R2/R3), mirrored afterwards in docs/v0-entity-state-reference.md §6.1 and §6.3. Delta 1 — §5.2 calls `root` a "repo-relative root" but no door enforces it: `paths set`/`paths move` apply filepath.Clean plus the control-character gate only (internal/verb/dict.go:110-113, :179-182; internal/verb/pipeline.go:343-356) and `import` inserts it uncleaned (internal/verb/import_insert.go:351-353), so absolute and escaping roots are accepted and functional. State whether such a root is refused, at which doors, and what the lower bound is — today an empty root cleans to `.` and `.` is accepted as a relpath, so a class root can be the whole repository and the root itself be filed as an artifact, making its R3 check a duplicate of R2. Delta 2 — one column has two resolution semantics: `link` joins the root without a base (internal/verb/artifacts.go:204) while R2/R3 join it onto the repo root (internal/verify/rules_fs.go:169, :201); for an absolute root the latter demotes it to a relative path, so `verify` reports a root that exists as missing. Delta 3 — §6.2's containment gloss ("no `..` escapes") should record that the shipped check adds symlink resolution for non-ephemeral classes only (artifacts.go:191-195, :203-223), an asymmetry ADR 0001 otherwise declares out of scope; that ADR is the authority on whether the layer stays, narrows, or is documented as-is.

## Evidence anchor

internal/verb/dict.go:110-111 (`paths set`, opened this run): `root := filepath.ToSlash(filepath.Clean(pos[1]))` then `if err := validateText("ROOT", root); err != nil {`; validateText (internal/verb/pipeline.go:345) rejects only control characters — `if r < 0x20 || r == 0x7f {`. No absolute, `..` or lower-bound test exists on a root at any door (`paths move` at dict.go:179-182 is identical; internal/verb/import_insert.go:351-353 INSERTs `p.Root` without even Clean), while docs/v0-spec.md:410 calls the column a "repo-relative root". The artifact relpath, by contrast, does carry a lexical guard at internal/verb/artifacts.go:187.
