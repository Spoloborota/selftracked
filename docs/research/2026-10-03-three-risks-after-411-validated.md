# Three risks named with the #411 research: validation

**Question.** The session that validated the thirteen adoption-friction
findings (task #411; the group A-D documents of 2026-10-02/03) named
three architectural risks outside that scope. On the owner's word of
2026-10-03, three fresh-context researchers validated them, one per risk,
each given the risk as a claim to test and free to answer "deliberate",
"already guarded" or "drop". The key facts below were re-checked in the
main session against the cited source at `240f6ff`. The owner ruled on
2026-10-03; the last section records what was filed.

## Risk 1: the first commit of a repository prints a JSON git error

**Verdict: real; low.** Reproduced on an unborn branch: the commit exits
0 and the only effect is one JSON line on stderr. The producing line is
`strk stale --since HEAD || true`
(`internal/scaffold/templates/hooks/pre-commit:26`, quoted verbatim in
the spec at `docs/v0-spec.md:4250`); `verify --fast` and `prime --json`
are silent in that state, and the post-commit is not involved. The
verb's refusal is spec-stated — `stale`'s git meeting an unborn `HEAD`
is "the tool's own diagnostic" (`docs/v0-spec.md:2855`;
`internal/verb/stale.go:123-152`) — so the gap is only that the hook
template has no guard.

**Options.** (a) A guard in the hook (`git rev-parse --verify HEAD`
before the `stale` line): the template, the golden, the installed copy
and the §9 listing change together, because `scripts/check-hook-fence.sh`
compares them byte for byte; an amendment plus a hook test for the unborn
case; the verb contract is untouched. (b) `stale` silent on an unborn
`HEAD`: contradicts `docs/v0-spec.md:2855` and the §6.2 row, and changes
behaviour for every caller. (c) Accept and document: still an amendment
for any spec sentence.

**Recommendation.** (a), the narrowest fix that reopens no stated
contract; a few hours.

## Risk 2: §8.2's diff-line counts predate the header digest

**Verdict: confirmed, wider than claimed; low.** A status flip changes
three logical lines of the dump — the header (new `body_sha256`), the
task row and the events row — where `docs/v0-spec.md:3548` says "two
lines". Three sibling sentences are stale with it: `create` "one more
line" (`:3549`), `story done` "three lines" (`:3550`), `story unblock`
"two-line" (`:3551`). The digest-introducing amendment
(`verify-gains-an-install-partition-and-the-schema-moves-to-2`, commit
`f63ffe3`) never touched these counts. The test-design rows TC-EVENT-48
and TC-OBS-62/63/64 assert the old counts, but no Go test references
them, so nothing is red. No open proposal edits these sentences.

**Recommendation.** A light amendment of its own (a wording change that
alters no rule, `openspec/README.md` "Size class"), correcting the four
sentences and the four test-design rows together; the author chooses the
counting unit (logical dump lines, not `git diff` lines, matches the
section's intent). Whether touching `docs/v0-test-design.md` counts as
"tests" for the light class is checked at drafting.

## Risk 3: the local write guard refuses the session scratchpad

**Verdict: holds in mechanism; the named cost is wrong; low.** The
guard is the gitignored PreToolUse script wired in
`.claude/settings.local.json`. Its rule: a write verb whose cwd-resolved
target is not a declared write root is refused; the roots come only from
`SELFTRACKED_WRITE_ROOTS` or, unset, the launch root plus `TMPDIR`. The
scratchpad is refused because the allowlist lacks it, not because of a
symlink or realpath difference. The one-line fix the risk named does not
work: the guard does no globbing, and declaring the scratchpad's parent
as a root also makes the repository root a prefix root, so `cd docs &&
strk init` would pass — the failure the guard exists to catch. Deriving
the path dynamically needs new guard code and contradicts its
"declaration by environment only" principle.

**Recommendation.** No change to the guard. Research briefs that build
scratch trackers say `cd "${TMPDIR%/}/<name>"`, which the guard's own
tests allow and which all seven researchers of 2026-10-02/03 ended up
using. Recorded as a session habit, not a tracker item.

## What the owner is asked

- Risk 1 — filed on the owner's word of 2026-10-03 as #425 (story S4).
- Risk 2 — filed on the owner's word of 2026-10-03 as #426 (story S4).
- Risk 3 — nothing; dropped as a guard change, kept as brief wording.

## Not checked

- Windows `sh` and other git versions for the unborn-branch case.
- The `story done`, `story unblock` and `create` counts were derived by
  reading the serializer, not run in scratch.
- Whether `SELFTRACKED_WRITE_ROOTS` set in the settings `env` propagates
  after a relaunch; the guard's own test suite was not run.
