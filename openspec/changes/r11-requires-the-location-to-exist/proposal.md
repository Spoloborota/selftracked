# Change: R11 requires the effective hook location to exist

Target: `docs/v0-spec.md` §7 (R11's rule text and its variant table).
Code change required on acceptance: `internal/verify/r11.go` (the
`samePath` lexical fallback) plus a red fixture for the dangling-path
state. Security-class per the critic protocol §8 (a detection control
that fails open), escalated to the owner accordingly.
Status: **accepted** · ratified 2026-08-09 by the owner (task #100) · applied rev 3.48 spec-side (stabilization S6; code routed as a task) · raised 2026-07-27 by the phase-2 divergence audit
(epic `stabilization`, story S3;
`docs/research/2026-07-27-model-vs-code-divergence-audit.md` §2.2 F-2,
resolving the reference's `SS-31` shape (b)) · review tier FULL (plan §5,
D-EP7) · owner ratification pending.

## Why

R11's rule reads: the effective hook location (`core.hooksPath` when set,
else `.git/hooks`) "must either **be** `.selftracked/hooks` or contain a
hook file referencing" its counterpart. A `core.hooksPath` that still
*names* `.selftracked/hooks` after that directory was deleted satisfies
the first clause **by name** while holding no hook file at all — the
spec-derived reference registered exactly this hole as `SS-31` shape (b).

The implementation follows the letter: `samePath` falls back to a lexical
absolute-path comparison when resolving the nonexistent path fails, so
the dangling location is treated as "is our hooks dir" and R11 reports
**nothing**. Empirically confirmed: set `core.hooksPath` to
`.selftracked/hooks`, delete the directory, run full `verify` — the
advisory array is byte-identical to the healthy state. In that
configuration git itself runs no hooks, so every commit bypasses the
gate chain silently — the exact condition R11 exists to warn about, made
invisible by the rule's own wording. R11's stated best-effort ceiling
covers comment-detection false silence, not existence; this failure mode
is cheaper to close and worse to leave.

## What changes

R11's rule text gains the existence condition: the effective hook
location satisfies R11 only if it **exists and contains the expected hook
files** — "being" `.selftracked/hooks` means resolving to a directory
that holds the generated pre-commit and post-commit, not matching the
path string; a location that does not exist, or exists without a hook
file, is reported per hook exactly like an unchained one (the warning
naming what is missing). The variant table gains two rows: a dangling
`core.hooksPath` naming `.selftracked/hooks` (must warn), and an existing
`.selftracked/hooks` missing one of the two hook files (must warn,
naming that hook). Implementation follows on acceptance with a red
fixture per new row.

## Consequences accepted

- R11 gains a filesystem existence check it did not have; it stays in
  the non-`--fast` partition, so the pre-commit path's cost is unchanged.
- A repository that deliberately pointed `core.hooksPath` at
  `.selftracked/hooks` before ever running `init` (directory not yet
  created) will warn until `init` runs — correct behaviour, since its
  commits are equally ungated in that window.
- The reference's `SS-31`(b) and E-HOOKS cells are rewritten via the
  audit's oracle-corrections task once accepted.

## Second-pass addendum (2026-07-27, story S5 — visibly marked, proposal still pending)

The second-pass audit adds two facets of the same rule, adjudicated the
same way (spec gap, fail-open direction):

- **Path-comparison relativity**: R11's location comparison resolves the
  configured `core.hooksPath` against the process working directory, so
  a relative value that names the right directory from the repository
  root can compare unequal (or vice versa) depending on where `verify`
  runs — `internal/verify/r11.go` (`samePath` and its caller).
- **Mode-blindness, shared by both predicates**: neither R11 nor
  `init`'s activation advice tests the executable bit, so a
  non-executable (0644) hook file counts as an active gate although git
  will not run it. The rule text should state whether "contains a hook
  file" requires executability.

Both ride the same amendment; the fixture table gains rows for a
relative `core.hooksPath` and a non-executable hook.
