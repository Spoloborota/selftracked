# Change: the payload grows with the active epics, by design

Target: `docs/v0-spec.md` §11.1, the paragraph at `docs/v0-spec.md:3398-3406`
(one sentence replaced). Status: **proposed** — owner-ruled 2026-08-30
(option A), drafted same day; not yet applied. Revision bump: the next free
number at application time (3.116 current at drafting, `docs/v0-spec.md:13`,
history ending "(rev 3.116) → this revision." at `:1155`) — re-derived
before landing, per `the-idle-anchor-has-a-reader`'s convention.

## Why

Task **#191** ("prime/STATE.md payload is unbounded by row count even with per-value bounds") asked whether
the payload's growth with the number of ACTIVE epics should be capped. The owner's ruling (`selftracked show
'#191' --json`, this reply): option A — keep it uncapped by row count. "Active epics are the owner's
deliberate choice and do not reach dozens by accident, so the payload's linear growth in
`epics_active[]`/`sprint_goals[]` is an accepted consequence, not a defect; section 2's nothing-hides
principle and INV-468 stand unchanged." Options B (a `prime_cap`-style cap) and C (an activation limit) were
rejected. Remaining scope: one sentence in §11.1 stating the design intent — no code, no cap, no create-time
limit.

§11.1 already states the *what* twice — "`sprint_goals[]` and `epics_active[]` are never capped"
(`docs/v0-spec.md:3313`) and "the bound is per **value**, not per payload ... a tracker holding very many
ACTIVE epics still renders a large payload" (`docs/v0-spec.md:3403-3405`) — but names the gap outright: "That
count axis is **not closed here**." (`docs/v0-spec.md:3406`). That sentence is the literal antecedent of what
#191 settles, so the new sentence replaces it rather than sitting beside it: §11.1 should not carry an open
question its own next sentence answers.

## What changes

**One sentence** at `docs/v0-spec.md:3406`, inside the paragraph spanning
`:3398-3406`.

Before (`docs/v0-spec.md:3398-3406`, verbatim):

> Two costs are accepted with it, both stated rather than absorbed. **§2's
> "nothing hides" is traded at the margin**: a goal past 1024 runes reaches
> the session truncated, and its full text is one `epic show` away. That is
> the trade this ruling makes deliberately — an unbounded channel hides
> everything by being unreadable, which is the worse form of the same
> failure. And the bound is per **value**, not per payload: `prime` stays
> O(active) in the **number** of entries, which §2 requires, so a tracker
> holding very many ACTIVE epics still renders a large payload. That count
> axis is **not closed here**.

After — the final sentence ("That count axis is not closed here.")
replaced by:

> Two costs are accepted with it, both stated rather than absorbed. **§2's
> "nothing hides" is traded at the margin**: a goal past 1024 runes reaches
> the session truncated, and its full text is one `epic show` away. That is
> the trade this ruling makes deliberately — an unbounded channel hides
> everything by being unreadable, which is the worse form of the same
> failure. And the bound is per **value**, not per payload: `prime` stays
> O(active) in the **number** of entries, which §2 requires, so a tracker
> holding very many ACTIVE epics still renders a large payload. That count
> axis stays open by design: an ACTIVE epic is the owner's
> deliberate choice and never accumulates by accident, so the payload —
> `epics_active[]`, `sprint_goals[]`, the digest and STATE.md's Active
> epics block — is linear in the number of active epics and no cap,
> `prime_cap` or activation limit bounds it (task #191).

Nothing else in the paragraph changes. The "never capped" clause at `docs/v0-spec.md:3313-3316` is **not**
touched — that sentence states the *what* (which fields are uncapped and why WIP=1 bounds them); this one
states the *why* the count axis itself is left open, and cross-references the earlier clause by naming the
same two fields rather than restating it.

**One sentence, three sinks, no mirror.** §11.1 already treats the `prime` JSON, the human digest and
`STATE.md` as one set of sinks for the render-bound paragraph two above this one — "`prime` — both the JSON
payload and the human digest — the generated `STATE.md` ... clip what they emit"
(`docs/v0-spec.md:3324-3326`). The new sentence follows that convention: it names the payload generically and
lists the concrete fields it grows in — `epics_active[]`, `sprint_goals[]` (the JSON), the digest, and
STATE.md's Active-epics block (`internal/state/state.go:56-98`, confirmed this session to carry no
`prime_cap` gate) — so no separate STATE.md sentence is needed. Stated explicitly under "does NOT do" below.

## Test obligations

None. Precedent `worklog-story-guard-rule-pointer` (a one-sentence,
pure-documentation spec correction with zero code and zero behavior change)
carries no Test-obligations section at all
(`openspec/changes/worklog-story-guard-rule-pointer/proposal.md`) — the
direct analog for this change's shape. The rows that already pin the
behaviour this sentence documents stay exactly as they are, checked rather
than assumed:

- `docs/v0-test-design.md:1418`, `TC-EPIC-147` — "`prime_cap = k`, k+2
  ACTIVE epics → `prime` → `epics_active[]` carries all of them: it is
  never capped" (`spec:§11.1`).
- `docs/v0-test-design.md:1737`, `TC-STORY-107` — "`prime_cap` IN-PROGRESS
  stories, then `prime_cap`+1 → `prime` → both render in full;
  `sprint_goals[]` is never capped" (`spec:§11.1`).
- `docs/v0-entity-state-reference.md:3983`, the `prime` state row —
  "`sprint_goals[]`, `epics_active[]` and `notices[]` are **never
  capped**" (`spec:§11.1`).
- `internal/verb/prime_test.go:279,282` — asserts `len(out.EpicsActive)`
  and `len(out.SprintGoals)` equal an uncapped count, both `t.Fatalf`
  messages naming INV-468 by number.

No row asserts a payload byte-size bound, and none would need to: this
change adds design-intent prose to a fact those rows already test.

## What this change does NOT do

- **No code, no cap, no create-time limit** — the owner's ruling in as many
  words. `internal/verb/prime.go`'s `fillActiveEpics`/`fillSprintGoals` and
  `internal/state/state.go`'s `renderActiveEpics` are untouched.
- **No STATE.md-specific sentence.** The one sentence names STATE.md's
  Active-epics block as one of the payload's sinks rather than adding a
  second, STATE.md-only clause — there is no §11.4 to hold one separately
  (`grep '^### 11\.'` returns only 11.1/11.2/11.3, this session).
- **INV-468 and the §2 WIP=1 row are unchanged.** INV-468
  (`docs/stage-openings/s8c.md:117-123`) states the never-capped fact only,
  not the design-intent sentence this change adds; the owner's "stands
  unchanged" claim in the task note checks out.
- **No entity-reference or test-design revision, no `prime_cap` or
  activation-limit config key.** Neither document's text changes (see "Test
  obligations" above); options B and C stay rejected, not reopened.

## Consequences accepted

Linear growth is accepted: a tracker holding dozens of ACTIVE epics renders
a correspondingly large `prime` payload, digest and STATE.md Active-epics
block, and that is the owner's deliberate choice, not a defect to fix later.
The existing per-value bounds (§11.1's rune clips) still apply to every
individual field; only the payload's row count stays unbounded.

## Choices this ruling does not pin

None — the ruling is fully settled (option A, one sentence, no mirror); no
open fork remains for the owner.

## Evidence anchor

Measured this session, working tree clean at HEAD `fa21563ebde4`; dump sha12
`a8ab270d20a6` (`git hash-object .selftracked/dump.sql | cut -c1-12`);
`selftracked prime --json | wc -c` → 379 bytes; `selftracked epic list
--active` → no output, zero ACTIVE epics on this tracker today (all six are
CLOSED). The linear-growth concern is real for the design but not
observable on this instance right now. This anchor names the commit it
measured (`fa21563`); concurrent bookkeeping commits are in flight, and the
applier re-derives every citation and number here at application time
regardless.

## Verification

1. `bash scripts/check-doc-links.sh` — exit 0.
2. `make gates` — exit 0 (includes `check-test-design`, unaffected since no
   test-design row changes).
3. `grep -n "stays open by design" docs/v0-spec.md` — one hit, at the
   landed line.

## Application addendum

Proposal commit `557a11b`; applying commit `20b5261` — 1 file, 23
insertions, 3 deletions (`git show --stat 20b5261`); bookkeeping `f477435`
(#191 DONE). Spec revision 3.116 → 3.117 (`docs/v0-spec.md:13`).

**Landed shape.** The replacement sentence lands byte-exact at its
re-derived line: `grep -n "stays open by design" docs/v0-spec.md` → one
hit, `docs/v0-spec.md:3422` (drafted against `:3406`; the history-entry
insertion above it shifted the paragraph down 16 lines). No test-design or
entity-reference revision: both stay at the values the proposal pinned —
`docs/v0-test-design.md:3` reads "Revision 64, 2026-08-30."; `docs/v0-
entity-state-reference.md:3` reads "Revision 40, 2026-08-30." — confirmed
this session, not carried over from drafting.

**Deviation from the proposal as drafted.** One, of letter only: the new
`docs/v0-spec.md:13` history entry paraphrases the removed clause ("closed
... an open question") instead of quoting "not closed here" verbatim, so
`grep -n "not closed here" docs/v0-spec.md` still returns no hit and the
proposal's own verification grep (`stays open by design`) stays the only
match. The §11.1 sentence itself lands exactly as drafted, word for word.

**Verification evidence.** `bash scripts/check-doc-links.sh` (re-run now)
→ "check-doc-links: all relative links resolve", exit 0. `python3
scripts/check-test-design.py --manifest test/expected-fail.txt` (re-run
now) → "OK: 1788 cases, 28 prefixes", case count unchanged from drafting.
`make gates` exit 0 is the independent verifier's result, not re-run in
this addendum pass. No code, cap or create-time limit was added — `git
show --stat 20b5261` touches only `docs/v0-spec.md`.

**Evidence anchor.** Dump sha12 at application `c943839bd61a`
(`git hash-object .selftracked/dump.sql | cut -c1-12`); date `2026-08-30`
(`date +%F`).
