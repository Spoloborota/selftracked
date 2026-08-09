# Change: "usage" names a JSON code, not an exit class, for verb-body refusals

Target: `docs/v0-spec.md` §6.1 (the exit-code taxonomy's `usage` mention)
and §6.2 (the two rows that name a verb-level refusal `usage` by that
word: the `criteria` row's both-flags-differing-values refusal, and the
`worklog` row's non-`V` `--story` without `--corrects` refusal). No
schema change; whether any code changes depends on which branch the owner
ratifies.
Status: **accepted** · ratified 2026-08-09 by the owner (task #100) · applied rev 3.45 (stabilization S6) · raised 2026-07-27 by the phase-2 divergence audit
(epic `stabilization`, story S3;
`docs/research/2026-07-27-model-vs-code-divergence-audit.md` §2.2 A-1) ·
review tier FULL (plan §5, D-EP7) · owner ratification pending.

## Why

The specification's own words currently support two contradictory
readings of what exit code the two named `usage` verb refusals carry:

- §6.1 places `usage` in the exit-2 class: "`2`
  environment/infrastructure error (busy, corrupt, usage)".
- §3.2 says "usage errors exit 2" — but in a clause scoped to the
  dispatcher's own parse errors (arity, unknown flag, leftover tokens).
- §6.2 names two *verb-body* refusals "a `usage` refusal" without stating
  an exit.

The binary implements one coherent split, empirically confirmed by the
audit: every verb-body refusal built by the shared `refuse()` helper
exits **1** whatever its JSON `code` string — including all three
occurrences of the named `usage` cases (`criteria add` with both flags at
differing values; the corpus-side twin; `worklog add` with a non-`V`
`--story` and no `--corrects`) — while the dispatcher's shape violations,
and the one verb-body call that uses the dispatcher's `cli.Usage` helper
(`stale --since` with a leading-dash value), exit **2**.

The divergence audit adjudicated this a spec gap, not a code bug: exit 1
matches §6.1's own deeper principle (a refusal "understood and correctly
denied" — the caller's request was well-formed flag-wise and denied on
its meaning), and exit 2 matches the literal word-to-class mapping. The
spec-derived reference asserted exit 2 in two cells while registering the
general question as `SS-54`; both readings were made in good faith from
the same text, which is the definition of a gap.

## What changes

Ratify the implemented split as the contract (recommended):

1. §6.1's exit-2 parenthetical "(busy, corrupt, usage)" gains a scoping
   clause: `usage` there means a **malformed invocation the dispatcher
   refuses** (arity, unknown flag, leftover tokens, a flag value no
   invocation of the verb could make valid — `stale --since`'s
   leading-dash guard is this class and already exits 2). A verb-body
   refusal keeps exit 1 regardless of the JSON `code` token it carries;
   the token `usage` on such a refusal describes the mistake, not the
   exit class.
2. §6.2's two named `usage` refusals each gain "(exit 1 — a verb-body
   refusal; the `usage` token names the mistake, §6.1)" so the next
   reader cannot re-derive exit 2.

The alternative branch — moving the two named refusals to exit 2 in code
— is stated for completeness and not recommended: it would split the
`refuse()` helper's uniform contract for two cases whose practical
callers (agents scripting the verbs) treat 1 and 2 identically as
"denied", and the audit found a third verb-body `usage` (`set-status
DUPLICATE` without `--dup-of`) that would then also demand
re-classification.

## Consequences accepted

- The word `usage` becomes deliberately class-ambiguous across layers,
  resolved by a stated rule rather than avoided by renaming — renaming
  the JSON token on the verb side would break any consumer matching on
  it.
- The spec-derived reference's two exit-2 cells and `SS-54` are rewritten
  to the ratified rule via the audit's oracle-corrections task.

## Second-pass supporting note (2026-07-27, story S5 — recommendation unchanged)

The second-pass audit widened the empirical survey from two to five
verb-body `usage` cases (adding `set-status DUPLICATE` without
`--dup-of`, an import-door case, and `--dup-of` with a `#NN`-form
value); all five exit 1 uniformly, strengthening the recommended
branch (ratify the implemented split).
