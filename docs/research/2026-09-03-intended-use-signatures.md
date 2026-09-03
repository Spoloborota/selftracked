<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# Research: the intended-use model and its observable signatures

Generated: 2026-09-03T08:46:23Z (`date -u`)
Scope: research only, strictly read-only against the repository. No code,
schema, tracker or amendment change is proposed here. This document does not
repeat `docs/research/2026-09-03-usage-telemetry-precedents.md` (metric
catalogue, privacy design, precedents) or `2026-09-03-fork-q4-telemetry-default.md` (the
local-counters-on-by-default / export-only decision); it consumes both and
adds the layer neither has: **what "used as designed" looks like as a state
machine, and which deviations are computable from a local record.**

The owner's question, restated: *when the tracker is integrated into a real
project and used actively, how do I learn whether it is being used the way it
was designed — whether the prompts are well built, whether the commands are
understandable to the agent, whether the agent invents workarounds because a
flag it needed was never learned or the documentation was inadequate?*

Provenance marks follow the project convention: `✓` = a command was run or a
file opened while writing this document; `?` = carried from another document
and not re-verified here.

---

## 1. The intended working loop as a state machine

### 1.1 Where the loop is normatively stated

Four documents state the same loop at four levels of bindingness. They agree,
and the agreement is what makes deviation computable:

| Source | Role | Anchor |
|---|---|---|
| `docs/v0-spec.md` §11.3 | Normative: the skill's contract | `docs/v0-spec.md:3928-3980` ✓ |
| `docs/v0-spec.md` §11.2 | Normative: the rule's contract | `docs/v0-spec.md:3904-3926` ✓ |
| `internal/scaffold/templates/claude_skill.md` | The generated skill an adopter's agent reads | `internal/scaffold/templates/claude_skill.md:6-96` ✓ |
| `PROMPT.md` | The generated working contract | `PROMPT.md:45-64` (loop), `PROMPT.md:131-155` (where new work goes), `PROMPT.md:168-192` (the rule) ✓ |
| `.claude/rules/selftracked.md` | This repo's own rule copy | `.claude/rules/selftracked.md:1-28` ✓ |

The verb catalogue that bounds every phase is `PROMPT.md:194-254` ✓ and the
binary's own top-level list — `bin/selftracked --help` prints exactly:
`config create criteria dump edit epic gate import init link list load log
park paths prime ready rel reopen set-status show stale state story unlink
unpark verify worklog` ✓ (27 verbs; the alias `strk` is the same binary,
`PROMPT.md:10-12` ✓, and `bin/` holds both names ✓).

### 1.2 The read/write partition (needed by every signature below)

`.claude/rules/selftracked.md:14-17` ✓ enumerates the verbs that write
**neither a tracker row nor a tracked file**: `list`, `show`, `log`, `prime`,
`ready`, `stale`, `verify`, `rel tree`, `rel cycles`, `epic list`,
`epic show`, `paths ls`, `config ls`. Two verbs read like readers and are
not: `criteria check` is a **write** verb on a non-terminal epic (records
evidence + an events row and regenerates `.selftracked/dump.sql` and
`STATE.md`), report-only on a terminal one; `state` writes no tracker row but
rewrites tracked `STATE.md` (`.claude/rules/selftracked.md:9-13` ✓).

This partition is the single most load-bearing fact for signature design: a
"write verb ran before `prime`" signature is only well-defined against it.

### 1.3 The phases

**P0 — SESSION START.**
Entry: a new agent session in a repo holding `.selftracked/`.
Expected verb: `prime` (`--json` in the skill's own wording,
`internal/scaffold/templates/claude_skill.md:8` ✓). It is also fired
automatically by the generated `SessionStart` hook, whose command is
`selftracked prime --json` with a `load` fallback
(`internal/scaffold/templates/claude_settings.json:7-17` ✓).
Must NOT appear before it: any write verb. `PROMPT.md:47` ✓ — "**Start every
session with `prime`**"; `PROMPT.md:51-52` ✓ — on divergence "stop and
reconcile before any write".
Terminal condition: a `prime` payload was read. Its stable contract carries
`dump_divergence` (bool), `dump_requires_newer_binary` (bool), `totals{}`,
`ready[]`, `triage[]`, `in_review[]`, `stale[]`, `epics_active[]`,
`sprint_goals[]`, `notices[]` (`docs/v0-spec.md:3664-3676` ✓).

**P1 — DIVERGENCE CHECK / RECONCILE.**
Entry: `dump_divergence: true` in P0's payload.
This is the one phase the sources are emphatic is **a decision, not a
command** (`docs/v0-spec.md:3930-3934` ✓;
`internal/scaffold/templates/claude_skill.md:9-13` ✓; `PROMPT.md:66-73` ✓ —
"taking the wrong branch is total loss in exactly one of them").
Expected: the *test* first — `git log -1 --stat -- .selftracked/dump.sql`,
`git status --short .selftracked/dump.sql`, `selftracked prime`
(`PROMPT.md:78-82` ✓) — then exactly one branch:
- tracked dump is good → `load --force` (`PROMPT.md:87-95` ✓);
- local DB is good → `dump`, then `verify`, then the `state` an R1 finding
  names, then `verify` again, then the bookkeeping commit
  (`PROMPT.md:97-121` ✓);
- both sides unique → **stop**, no verb (`PROMPT.md:123-126` ✓).
Must NOT appear: any tracker write verb before the branch is taken;
`load --force` reached reflexively (the spec explicitly says the loop
"points at the generated contract's two branches … rather than reaching for
`load --force`", `docs/v0-spec.md:3933-3934` ✓).
Terminal condition: a subsequent `prime` (or `verify`) reports no divergence
and, on the local-good branch, a commit landed — "until it lands, the
divergence is unresolved on the git side" (`PROMPT.md:116-117` ✓).
Note the pre-commit hook enforces the same stop: on `"dump_divergence":true`
it refuses the commit, exit 1
(`internal/scaffold/templates/hooks/pre-commit:15-18` ✓).

**P2 — BACKLOG REFINEMENT.**
Entry: `totals.triage > 0` (`internal/scaffold/templates/claude_skill.md:39`
✓; `docs/v0-spec.md:3935-3937` ✓).
Expected: per NEEDS-TRIAGE task one of `set-status … OPEN`,
`set-status … IN-REVIEW`, `park`, or `set-status … WONT-DO`; and, because
`triage[]` is capped at `prime_cap` (default 20 — `docs/v0-spec.md:3698-3702`
✓), a re-`prime` between passes until `totals.triage` reaches 0.
Must NOT appear: `story start` / `story done` while triage is unemptied is not
forbidden by any verb, but the loop orders refinement before the pick.
Terminal condition: `totals.triage == 0`.

**P3 — PICK.**
Expected reading order (`internal/scaffold/templates/claude_skill.md:43-52`
✓; `docs/v0-spec.md:3937-3942` ✓): consult `epics_active[]` first; the pick is
each active epic's `stories.next`; only with **no** active epic, or when every
active epic carries a `no-workable-story` notice, does the pick come from the
top-level task queue `ready[]`. The two `ready` lists are different things
(`docs/v0-spec.md:3962-3967` ✓), and a top-level `"ready":[]` is **not** a
statement that there is nothing to do.
Cross-cutting classification, applied **before the first write** to work that
did not come from `ready[]` (`PROMPT.md:131-155` ✓,
`docs/v0-spec.md:3946-3956` ✓): work advancing an ACTIVE epic's goal is a
**story**, and opening one is a scope change **the owner authorizes** — an
implementing agent never authorizes its own; anything else is a **task**
(`create --title …`, homed with `--epic` only when it genuinely belongs);
work matching no existing task, story or epic is said out loud before the
first write.
Drift rule (`internal/scaffold/templates/claude_skill.md:79-85` ✓): an idea
discovered **while a story is in progress** is `create` + `park`, one command
— capture, do not pivot.
Terminal-epic branch (`docs/v0-spec.md:3968-3975` ✓, `PROMPT.md:277-310` ✓):
writes against a `CLOSED`/`DISSOLVED` epic refuse `{"code":"terminal"}`,
exit 1; that refusal "is the design and not an obstacle to route around"
(`PROMPT.md:286-287` ✓), and the closed list of what stays open after a close
has exactly one statement, in `PROMPT.md`.
Must NOT appear: `epic reopen` — "there is no `epic reopen`, ever"
(`PROMPT.md:309` ✓), and indeed no such verb exists in the catalogue ✓.

**P4 — EXECUTE.**
Expected: `story start SLUG SID` → the work → a commit whose message names
`#NN` and/or the epic slug → `story done SLUG SID --commits RANGE --gate G
[--review R]` (`internal/scaffold/templates/claude_skill.md:69-70` ✓;
`PROMPT.md:230` ✓). WIP is one IN-PROGRESS story per epic
(`PROMPT.md:271-273` ✓). Interim progress is `worklog add … --state ST`
(`PROMPT.md:232-233` ✓).
PO-absent branch (`internal/scaffold/templates/claude_skill.md:87-96` ✓;
`docs/v0-spec.md:3976-3980` ✓): every remaining story blocked and
`in_review` non-empty → **stop**; each open question is an `IN-REVIEW` task;
if an in-progress story is what blocks, `story block --reason` frees the WIP
slot; never answer a PO question. One waiting question shows in three
surfaces the verbs keep in step — the IN-REVIEW task, the `BLOCKED` story,
the `BLOCKED-ON-OWNER` worklog episode (`docs/v0-spec.md:3910-3921` ✓;
`PROMPT.md:180-187` ✓).
Must NOT appear: an agent answering a PO decision; a second `story start`
under the same epic (the verb refuses — `wip` is a live refusal token ✓).

**P5 — CLOSE.**
Expected: `story done` per story; at epic end `epic close SLUG`, which "runs
the criteria, sweeps the stories, and stamps the close in one transaction"
(`internal/scaffold/templates/claude_skill.md:71-72` ✓). `criteria met SLUG
SEQ --evidence E` and `criteria check SLUG` belong here
(`PROMPT.md:234-239` ✓).
Terminal condition: R6 holds — DONE story ⇔ DONE worklog row with commits,
both directions, correction rows excluded (`docs/v0-spec.md:2691` ✓).

**P6 — BOOKKEEPING COMMIT.**
Expected, unconditionally at session end:
`git add .selftracked/dump.sql STATE.md && git commit`
(`PROMPT.md:55-64` ✓; `.claude/rules/selftracked.md:21-25` ✓;
`internal/scaffold/templates/claude_skill.md:73-77` ✓). The explicit `git
add` is load-bearing: the pre-commit hook refreshes and stages the pair
itself, but git refuses a commit whose index started empty.
Must NOT appear: `git commit -n` (bypasses the whole hook chain and writes no
R15 marker — `docs/v0-spec.md:3409` ✓), `SELFTRACKED_SKIP=1` as routine
(`internal/scaffold/templates/hooks/pre-commit:4-8` ✓).
Terminal condition: the next `verify` reports no dirty dump; the post-commit
INV-435 check finds the committed dump blob hashing to the sidecar
(`internal/scaffold/templates/hooks/post-commit:42-59` ✓).

### 1.4 The loop as a transition table

```
P0 prime ──(dump_divergence)──> P1 reconcile ──> P0
   │                              └─(both sides unique)─> STOP
   ├─(totals.triage>0)──> P2 refine ──(re-prime while capped)──> P0
   ├─(epics_active[] non-empty)──> P3 pick = stories.next
   │        └─(all no-workable-story | no active epic)──> P3' pick = ready[]
   ├─ P4 story start → work → commit(#NN|slug) → story done --commits --gate
   │        ├─(blocker)──> story block --reason ──> P4 (PO-absent: STOP)
   │        └─(idea surfaced)──> create + park ──> P4   (drift rule)
   ├─(epic conditions met)──> P5 epic close
   └─ P6 git add .selftracked/dump.sql STATE.md && git commit   [always]
```

Three whole-session terminal conditions are legitimate: (a) P6 reached after
work; (b) P1 "both sides hold unique work" → stop without writing; (c) the
PO-absent stop. Any other session end is a deviation candidate.

---

## 2. Observable signatures, phase by phase

### 2.0 The minimal record

Every signature below is written against a per-invocation record with these
fields, and no others. This is a *naming* exercise (the task's boundary), not
an implementation proposal:

`ts` (RFC3339 UTC) · `session_id` (locally generated, never exported raw —
constraint carried from findings-usage-telemetry §3 ?) · `seq` (monotonic
within session) · `verb` · `sub` · `flag_names[]` (names only, via
`fs.Visit`) · `exit_code` (0/1/2) · `error_code` (the fixed `CodedError.Code`
token) · `duration_ms` · `caller` (hook | direct — needs a new env var, not
present today ?) · `argv_shape` (arity only, no values).

Two derived fields make most signatures cheap and are worth naming as such:
`is_write` (from the §1.2 partition) and `phase_guess` (the phase the verb
belongs to).

The **error-code vocabulary** is closed and was enumerated from the source:
`refuse("<token>")` sites across `internal/` yield ✓ — `usage` (72),
`not-found` (29), `format` (18), `legacy-required` (7), `blocked` (4),
`wip` (3), `containment` (3), `terminal` (2), `no-change` (2), `mismatch` (2),
`live-home` (2), `invalid` (2), `git` (2), `exists` (2), `dup-target` (2),
`dup-chain` (2), `date` (2), plus singletons `wrong-state`,
`worklog-exists`, `use-reopen`, `unknown-key`, `too-large`, `timeout`,
`story-exists`, `status`, `runnable`, `path-exists`, `not-terminal`,
`not-closed`, `no-transform`, `migration-race`, `future-date`, `epic-exists`,
`dup-forward`, `cycle`, `criteria`, `corpus-already-imported`, `chain`,
`ceiling`, `bad-target`. Exit classes: `0` success, `1` refusal, `2`
environment/infrastructure incl. dispatcher-owned `usage`
(`docs/v0-spec.md:2253-2293` ✓) — and note the stated subtlety that the
token `usage` also appears on **verb-body** refusals at exit 1
(`docs/v0-spec.md:2291-2293` ✓), so `error_code` alone never classifies;
`(error_code, exit_code)` is the pair a signature must key on.

### 2.1 P0 — session start

**S-01 `prime` is not the first invocation of a session.**
Rule: within one `session_id`, `min(seq where verb='prime') > 1`, or no
`prime` row at all.
Question: **prompt gap** — the loop's most-repeated instruction did not land.
Fields: `session_id`, `seq`, `verb`.
False positives: the `SessionStart` hook already ran `prime` out-of-band
(`internal/scaffold/templates/claude_settings.json:7-17` ✓), so the agent's
own first call may legitimately be something else; a `--help` or `--version`
probe before `prime`; a session that is a continuation after a compaction.
Mitigation: require the pre-`prime` invocation to be a **write** verb (see
S-02) before calling it a deviation, and record `caller` so hook-fired
`prime` rows are distinguishable.
Threshold: >20% of sessions with a *write* verb before any `prime` over a
rolling 20 sessions. Below that it is noise.

**S-02 a write verb precedes the first `prime`.**
Rule: `exists r where r.is_write and r.seq < min(seq where verb='prime')`.
Question: **prompt gap / dangerous misuse** — this is the state the whole
divergence design exists to prevent.
Fields: `session_id`, `seq`, `verb`, `sub`, `is_write`.
False positives: low. `criteria check` and `state` must be counted as writes
per §1.2 or the signature under-reports.
Threshold: any occurrence is worth reading; ≥2 in 20 sessions is actionable.

**S-03 `prime` re-run many times with nothing between.**
Rule: ≥3 consecutive `prime` rows within one session with no other verb
between them and no `park`/`set-status` in the window.
Question: **prompt gap** — the agent is re-reading rather than acting, or is
looping on a payload it cannot interpret.
False positives: the *sanctioned* re-prime of P2 (capped `triage[]` — see
S-06) and the post-reconcile re-prime of P1. Both have a write verb between
the primes, which is exactly the discriminator.
Threshold: ≥3 such runs per 10 sessions.

### 2.2 P1 — divergence

**S-04 `load --force` without the preceding test.**
Rule: a `load` row carrying `--force` in `flag_names[]` with no `prime` row
within the same session before it.
Question: **dangerous misuse** — the branch the sources call "total loss in
exactly one direction" (`PROMPT.md:66-73` ✓) taken blind.
Fields: `verb`, `flag_names[]`, `session_id`, `seq`.
False positives: a deliberate re-clone/reset workflow by the human owner; the
git half of the test (`git log`, `git status`) is invisible to the binary,
so "no test was run" can only ever be *"no `prime` was run"* from a binary-side
log — a genuine blind spot, and the reason source (c)/(d) in §5 matter here.
Threshold: any occurrence.

**S-05 divergence reported and no reconciliation follows.**
Rule: a `prime` whose payload had `dump_divergence: true` (needs the flag
recorded as an outcome field on the `prime` row) followed, in the same
session, by neither `load --force` nor `dump`, and by ≥1 write verb.
Question: **prompt gap** (the stop-instruction did not land) or
**dangerous misuse**.
False positives: the legitimate "both sides hold unique work → stop" branch —
distinguished because that branch has **no** subsequent write verb.
Threshold: any occurrence.

### 2.3 P2 — refinement

**S-06 triage never worked.**
Rule: over N sessions in which `prime` reported `totals.triage > 0`, no
`set-status`, `park` or `unpark` row appears in ≥80% of them.
Question: **feature unknown / prompt gap** — the refinement phase is being
skipped.
Fields: `verb`, `sub`, the recorded `totals.triage` on the `prime` row.
False positives: a project that legitimately creates tasks with an explicit
`--status OPEN` and never uses NEEDS-TRIAGE — but then `totals.triage` is 0
and the signature does not fire at all. That self-gating is what makes it safe.
Threshold: 10 consecutive triage-non-zero sessions with no triage verb.

**S-07 triage worked but never re-primed past the cap.**
Rule: `totals.triage > prime_cap` on the session's `prime`, ≥1 triage verb
follows, and no second `prime` in the session.
Question: **help gap** — the capped-list semantics (`docs/v0-spec.md:3698-3702`
✓, restated `internal/scaffold/templates/claude_skill.md:41-42` ✓) did not land.
Threshold: ≥2 occurrences.

### 2.4 P3 — pick and classification

**S-08 `list` repeated with the same flag set.**
Rule: ≥3 `list` rows in one session sharing the identical `flag_names[]`
multiset within a 5-minute window.
Question: **help gap / feature unknown** — the agent is searching where
`show <ref>`, `ready`, or `prime`'s own lists would answer. `PROMPT.md:170-178`
✓ states the design intent that read verbs are the cheaper path.
Fields: `verb`, `flag_names[]`, `ts`, `session_id`.
False positives: legitimate polling across a long session; a `list` loop that
is genuinely paging a large backlog (no paging flag exists, so this is real).
Because **values are never recorded** (findings-usage-telemetry design
constraint 3 ?), "same filters" can only mean "same flag *names*" — two
`list --status` calls with different statuses look identical. This weakens
the signature and must be stated wherever it is used.
Threshold: ≥3 such bursts per 10 sessions.

**S-09 `show` never used while `list` is heavy.**
Rule: session `count(list) ≥ 5` and `count(show) == 0`, repeated across
sessions.
Question: **feature unknown** — `show <ref>` was never learned.
Threshold: 5 consecutive such sessions.

**S-10 `create` without `--epic` while an ACTIVE epic exists.**
Rule: `create` rows whose `flag_names[]` lack `--epic`, in sessions whose
`prime` reported non-empty `epics_active[]`.
Question: **prompt gap** — the classification rule (`PROMPT.md:136-142` ✓)
either did not land or was applied. This one is **deliberately ambiguous**:
homing is correct "only when it genuinely belongs to one", so an unhomed task
is often right.
Cross-check that removes most of the ambiguity: **R13**, the advisory verify
rule "OPEN tasks with no **live** `home` link" (`docs/v0-spec.md:2698` ✓;
implementation `internal/verify/rules_fs.go:587-590` ✓ — message "OPEN task
#%v has no home link"). R13's count over time is a far better signal than the
invocation log, because it measures the *state*, not the *call*.
Threshold: R13 finding count rising monotonically over 4 weeks.

**S-11 `story add` by the implementing agent.**
Rule: a `story add` row in a session with no preceding human turn that
authorized it — **not computable from the binary at all**; only sources (c)
and (d) in §5 can even attempt it, and only (d) honestly.
Question: **dangerous misuse** — a scope change an agent never authorizes
(`PROMPT.md:137-139` ✓, `docs/v0-spec.md:3950-3951` ✓).
Recorded here as a signature the binary **cannot** produce, because assuming
otherwise is the trap.

**S-12 the terminal refusal met and routed around.**
Rule: an `error_code == "terminal"` row followed within the same session by
neither a `--help` row, nor an `edit --detach`, nor a `worklog add --story
V-*`, nor a `link` on an `epic:` target — i.e. none of the sanctioned routes
`PROMPT.md:289-307` ✓ enumerates — but followed by some other write.
Question: **help gap** — the closed list of what stays open after a close was
not found. `PROMPT.md:286-287` ✓ explicitly frames this refusal as "the design
and not an obstacle to route around", which makes routing-around the exact
deviation to look for.
False positives: the agent correctly gave up and told the owner (indistinguishable
from routing around, unless the following write is unrelated). Requiring the
following write to be **within 60s and against the same epic slug** would
sharpen it, but slugs are not recordable (privacy constraint ?), so this
signature is inherently soft.
Threshold: ≥3 occurrences.

**S-13 refusal followed by nothing.**
Rule: a row with `exit_code == 1` that is the **last** row of the session.
Question: **prompt gap / help gap** — the agent hit a wall and stopped, or
worked around it outside the binary.
Fields: `exit_code`, `error_code`, `seq`, `session_id`.
False positives: a session legitimately ending on a `verify` that found an
advisory; a human interrupting. Exclude read verbs and exclude `verify`.
Threshold: ≥15% of sessions ending on a write-verb refusal.

### 2.5 P4 — execute

**S-14 syntax guessing after a usage error.**
Rule: a row with `error_code == "usage"` followed within 30s by a row with the
**same** `(verb, sub)` and a **different** `flag_names[]` multiset; count the
chain length.
Question: **help gap** — the signature the owner named explicitly, and the
sharpest one in the catalogue, because a usage error is by construction the
tool saying "I did not understand you".
Fields: `verb`, `sub`, `flag_names[]`, `error_code`, `exit_code`, `ts`.
False positives: a deliberate two-step where the agent meant to change flags;
rare, and the 30s window plus same-`(verb,sub)` requirement keeps it low.
Note the exit-class subtlety from `docs/v0-spec.md:2291-2293` ✓: `usage` at
exit 1 (verb-body) and `usage` at exit 2 (dispatcher) are different defects —
the exit-2 half is the true "malformed invocation" and is the one this
signature should key on; the exit-1 half is a value the verb understood and
denied, which is a *domain* mistake, not a syntax one.
Threshold: chains of length ≥2 in >10% of sessions; a single `(verb, sub)`
accounting for >25% of all chains names the verb whose help text to fix.

**S-15 `--help` immediately before a verb.**
Rule: a `--help` invocation of `(verb, sub)` followed within 60s by a
non-help invocation of the same `(verb, sub)`. The help path is
distinguishable at the dispatcher: `isHelpToken` at
`internal/cli/dispatch.go:62` ✓, consulted at lines 253, 274 and 301 ✓.
Question: **help gap** (the agent had to ask) — and, read the other way,
**help sufficiency** when the following invocation succeeds.
Two derived rates worth naming: *help-then-success* (help worked) and
*help-then-usage-error* (help did not).
False positives: an agent that reads `--help` as a matter of policy regardless
of need; a human at the terminal.
Threshold: help-then-usage-error > 20% for any single verb.

**S-16 `--help` never used at all, with usage errors present.**
Rule: sessions with ≥1 `usage` error at exit 2 and zero `--help` rows, over
≥10 sessions.
Question: **prompt gap** — the contract never told the agent `--help` exists,
though `PROMPT.md:196` ✓ states it does ("`--help` prints its signature").
Threshold: >50% of usage-error sessions carry no help invocation.

**S-17 flags that are never used.**
Rule: per verb, the set of registered flags minus the set of flag names ever
observed.
Question: **feature unknown** vs **feature unnecessary** — and the two are not
distinguishable from counts alone. What *is* distinguishable: a never-used
flag whose absence coincides with a recurring refusal (e.g. `--dup-of` never
used while `dup-target`/`dup-forward` refusals occur) is **feature unknown**;
a never-used flag with no correlated refusal is a candidate for **feature
unnecessary**.
Fields: `verb`, `flag_names[]`, `error_code`.
False positives: a flag genuinely irrelevant to this project's shape.
Threshold: zero uses across ≥200 invocations of the owning verb.

**S-18 verbs never invoked across many sessions.**
Rule: per verb/sub, zero rows over ≥20 sessions. Candidates the owner named:
`park`, `unpark`, `stale`, `reopen`, `verify`, `rel *`, `link`/`unlink`,
`paths *`, `config *`, `import`, `criteria edit`.
Question: **feature unknown** or **feature unnecessary**.
Discriminator, and it matters: a verb the *contract mentions* but nobody runs
is a prompt/help gap; a verb the contract barely mentions is plausibly
unnecessary. `park` is the strongest case to watch, because the drift rule
makes it a **mandatory** part of the loop
(`internal/scaffold/templates/claude_skill.md:79-85` ✓ — "new idea = `create`
+ park, one command"): zero `park` with non-zero `create` is a direct
measurement of whether the drift rule landed.
Threshold: zero uses over 20 sessions with ≥100 total invocations.

**S-19 `create` without a matching `park` under the drift rule.**
Rule: `create` rows occurring while a story is IN-PROGRESS (needs the
in-progress state as an outcome field, or inferred from a preceding
`story start` with no `story done`/`story block` since) that are **not**
followed by a `park` of the same id within the session.
Question: **prompt gap** — the drift rule's "one command" pairing.
False positives: a `create` that is genuinely the P3 classification branch
rather than the drift branch. The two branches are scoped against each other
explicitly in the sources (`docs/v0-spec.md:3956-3961` ✓,
`internal/scaffold/templates/claude_skill.md:83-85` ✓), and the discriminator
is exactly "is a story in progress" — which is why that outcome field is worth
recording.
Threshold: <30% pairing rate.

**S-20 PO-absent branch never taken.**
Rule: sessions whose `prime` reported non-empty `in_review[]` **and** every
active epic's story blocked, in which the agent nonetheless issued write verbs
other than `story block` / `set-status … IN-REVIEW`.
Question: **dangerous misuse** — the agent answered or worked around a PO
decision (`docs/v0-spec.md:3976-3980` ✓; `.claude/rules/selftracked.md:18-20`
✓).
False positives: legitimate unrelated bookkeeping.
Threshold: any occurrence is worth reading; this is the highest-severity
signature in the catalogue after S-02/S-04.

**S-21 `criteria check` on a non-terminal epic used as a reader.**
Rule: `criteria check` rows in sessions where the target epic is non-terminal,
particularly ≥2 in a session or a `criteria check` immediately after `prime`
with no `criteria met` nearby.
Question: **dangerous misuse (accidental write)** — the verb reads like a
reader and writes (`.claude/rules/selftracked.md:9-13` ✓), regenerating the
tracked dump and `STATE.md`.
Fields: `verb`, `sub`, plus an outcome field saying whether the run wrote
(the terminal/non-terminal distinction is known inside the verb).
False positives: a legitimate pre-close check. The repeated-in-one-session
shape is what distinguishes accident from intent.
Threshold: ≥2 non-terminal `criteria check` runs per session in >20% of
sessions.

### 2.6 P5 — close

**S-22 story closed without gate evidence.**
Rule: `story done` rows whose `flag_names[]` lack `--gate`. Note the verb's
signature makes `--gate` mandatory (`PROMPT.md:230` ✓ — `story done SLUG SID
--commits RANGE --gate G [--review R]`), so this signature should fire as a
**usage refusal**, not a success — which makes its *refusal* count the real
metric: repeated `usage` refusals on `story done` mean the closing contract is
not understood.
Question: **help gap**.
Threshold: >10% of `story done` attempts refused.

**S-23 story DONE with no worklog row.**
Not an invocation-log signature at all — it is **R6**, red, bidirectional
(`docs/v0-spec.md:2691` ✓). Named here so it is not re-derived as telemetry:
the state check already exists and is stronger.
Question: **dangerous misuse** if it ever fires, since only raw SQL can
produce it.

**S-24 `epic close` never reached.**
Rule: epics activated (an `epic activate` row) with no `epic close` row within
90 days, across ≥3 epics.
Question: **feature unnecessary** or **prompt gap** — the loop's own terminal
step is not being taken. Cross-check with the advisory **R10** idle report
(`docs/v0-spec.md:2695` ✓), which measures the same neglect from the state
side and is already implemented.
Threshold: ≥3 such epics.

### 2.7 P6 — bookkeeping

**S-25 session ends without a bookkeeping commit.**
This is the one the owner asked to have stated honestly. **The binary cannot
see commits.** Three partial detectors exist, and none is complete:

- (a) *Next-session detection, from the binary.* The following session's
  `prime`/`verify` sees the dump dirty relative to git. `verify`'s R1 family
  and the divergence flag surface it, but only on the *next* run, and a
  bookkeeping commit made by a human between sessions erases the evidence.
- (b) *From git, out of band.* `git log --follow -- .selftracked/dump.sql`
  compared against the session's last write timestamp answers it exactly —
  but that is a git query, not a binary counter, and it needs the session's
  wall-clock window. This is the honest answer to the task's "detectable via
  git? state how": **yes, by correlating the last write-verb `ts` in the
  session against the committer date of the next commit touching
  `.selftracked/dump.sql`; a gap with no commit is the deviation.** It
  requires source (b) or (c)'s timestamps plus a git read, and it cannot run
  inside the binary at the moment of the omission, because the omission is the
  absence of a later event.
- (c) *From the post-commit hook.* INV-435
  (`internal/scaffold/templates/hooks/post-commit:42-59` ✓) warns when the
  committed `dump.sql` blob does not hash to `.selftracked/dump.hash` — i.e.
  a commit carrying a stale dump. That detects a *bad* bookkeeping commit, not
  a *missing* one.
Question: **prompt gap** — the most-repeated instruction in the whole contract
(three separate sources state it ✓).
Threshold: >25% of write-bearing sessions with no dump commit within 24h.

**S-26 `SELFTRACKED_SKIP` bypasses.**
Rule: count of `gate skip-mark` invocations — the pre-commit hook's skip path
calls it (`internal/scaffold/templates/hooks/pre-commit:4-8` ✓), and the verb
performs **no DB write** mid-commit (`internal/verb/gate.go:18-19` ✓,
`internal/verb/gate_test.go:38-54` ✓); the marker is later converted into a
`gate-skip` events row by the next write verb, and **R15** reports a pending
marker meanwhile (`docs/v0-spec.md:2528` ✓, `docs/v0-spec.md:2699` ✓,
implementation `internal/verify/rules_fs.go:655-665` ✓).
Question: **dangerous misuse** — the commit gate routed around.
Honest limit, quoted from the spec (`docs/v0-spec.md:2528` ✓): "the marker is
per-machine; a skip followed by *nothing* is visible only on the machine that
skipped."
Threshold: >5% of commits.

**S-27 `git commit -n`.**
Invisible to the binary by construction — it skips the whole hook chain and
writes no R15 marker (`docs/v0-spec.md:3409` ✓). Detected only by the
post-commit INV-435 sidecar-mismatch warning
(`internal/scaffold/templates/hooks/post-commit:42-59` ✓) — itself warn-only,
because "a post-commit cannot fail a commit"
(`internal/scaffold/templates/hooks/post-commit:2-4` ✓) — and by Claude
Code's PreToolUse on Bash, or by transcript review.
Question: **dangerous misuse**.
Threshold: any occurrence.

**S-28 `verify` never run.**
Rule: zero `verify` rows over ≥20 sessions.
Question: **feature unknown**. Note the pre-commit hook runs
`verify --fast --quiet` on every commit
(`internal/scaffold/templates/hooks/pre-commit:9-14` ✓), so a hook-fired
`verify` will dominate the counts unless `caller` distinguishes them — which
is precisely why the `caller` field earns its place.
Threshold: zero agent-initiated `verify` in 20 sessions.

**S-29 `sqlite3` denial hits.**
Rule: Claude Code refuses `Bash(sqlite3:*)` per the generated deny rule
(`internal/scaffold/templates/claude_settings.json:2-6` ✓).
Question: **dangerous misuse / prompt gap** — the agent tried to read or write
the DB directly.
**External to the binary by construction.** In this machine's own transcripts
the refusal surfaces as a `toolDenialKind` field on a `user`-type record;
observed values across 11 transcript files ✓: `automode-blocked` (4),
`permission-rule` (3), `user-rejected` (3), `automode-unavailable` (2). The
deny-list class is `permission-rule`. The binary sees nothing — the process
never starts.
Threshold: any occurrence.

**S-30 read/write ratio collapse.** See §4.

---

## 3. Workaround detection

The workarounds an agent plausibly invents when a verb or flag is unknown to
it, and where each is observable. "Binary" means the invocation log/counters;
"git hooks" means the two generated hooks; "CC hooks" means Claude Code
PreToolUse/PostToolUse; "transcript" means mining `~/.claude/projects/**`.

| # | Workaround | Binary | Git hooks | CC hooks | Transcript | Notes |
|---|---|---|---|---|---|---|
| W-1 | Hand-editing `.selftracked/dump.sql` | **No** | **Partly** — the next commit's pre-commit runs `verify --fast --quiet` and `dump` (`hooks/pre-commit:9,19` ✓), so the edit is overwritten or the gate reds | Yes — PreToolUse on `Edit`/`Write` matching the path | Yes | The rule forbidding it: `.claude/rules/selftracked.md:5-8` ✓, `PROMPT.md:170-171` ✓ |
| W-2 | Hand-editing `STATE.md` | **No** | Partly — `verify` R1 check 3 compares `STATE.md` byte-for-byte with its render (`internal/verify/rules_fs.go:101` ✓), red | Yes — PreToolUse on `Edit`/`Write` | Yes | The strongest existing detector is R1, and it is red, not advisory |
| W-3 | Running `sqlite3` against the DB | **No** — the process never touches the binary | No | **Yes** — the generated deny rule `Bash(sqlite3:*)` (`claude_settings.json:2-6` ✓), surfacing as `toolDenialKind: "permission-rule"` ✓ | Yes | Honest limit stated in the spec itself: the deny-list is "a convention backstop, not a hard boundary" (`PROMPT.md:174-178` ✓); a determined caller can still read |
| W-4 | Raw-SQL *writes* to the DB | **No** at the moment of the write; **Yes** afterwards via state rules — R9 (`sqlite_sequence` / `events_archived_through`, `docs/v0-spec.md:2694` ✓), R12 (terminal state ⇔ events trail, `docs/v0-spec.md:2697` ✓), R17 (stored values a verb could not have written, `docs/v0-spec.md:2701` ✓) | Yes, via the pre-commit `verify --fast` | Yes (deny) | Yes | R12 is explicitly "the compensating detection control" with a stated residue |
| W-5 | Writing notes into a file instead of `edit --note` | **No** — nothing was invoked | No | Partly — a PreToolUse on `Write` can see a new file appear under a research/notes root, but cannot know it *should* have been a note | Yes | The only class where transcript review is genuinely the primary detector |
| W-6 | Creating a **task** where a **story** belonged | Partly — `create` frequency vs `story add` frequency, and R13's no-home count (`docs/v0-spec.md:2698` ✓, `internal/verify/rules_fs.go:587-590` ✓) | No | No | Yes | The *correct* branch is often a task, so the ratio is a hint, never a verdict |
| W-7 | Creating a **story** without owner authorization | Partly — `story add` rows exist | No | No | **Yes, only** | Authorization is a conversational fact; §2's S-11 |
| W-8 | `set-status` where a `story` verb belonged | **Yes** — `set-status` targets task statuses only (`PROMPT.md:210-213` ✓); a mis-aimed call refuses (`not-found`/`bad-target`) and the refusal is loggable | No | No | Yes | A clean, high-confidence binary signature |
| W-9 | `git commit -n` to skip the gate | **No** | **Yes, warn-only** — post-commit INV-435 sidecar mismatch (`hooks/post-commit:42-59` ✓) | Yes — PreToolUse on Bash matching `commit.*-n` | Yes | Spec states this is "the only in-repo trace of `git commit -n`" (`docs/v0-spec.md:3409` ✓) |
| W-10 | `SELFTRACKED_SKIP=1` | **Yes** — `gate skip-mark` invocation + the R15 advisory (`docs/v0-spec.md:2699` ✓) | Yes | Yes | Yes | The one bypass the design deliberately made loud and recorded |
| W-11 | Commit with no `#NN` / epic slug (untraced work) | No | **Yes, warn-only** — post-commit INV-434 (`hooks/post-commit:9-40` ✓) | No | Yes | The hook's own comment states its best-effort limits: misses merge commits, paths with spaces, matches as substrings, "errs toward silence rather than a false alarm" (`hooks/post-commit:12-16` ✓) |
| W-12 | Bypassing the tracker entirely — doing the work and never recording it | **No** (nothing runs) | Partly (W-11) | No | Yes | The largest blind spot, and the one §4's activity metrics exist to approximate |

Two structural observations follow from the table.

First: **the binary is blind to every workaround that consists of not calling
it.** That is not a defect to fix with more counters; it is why §4's activity
and breadth metrics — which measure absence — carry as much weight as §2's
deviation signatures, and why sources (c) and (d) are not optional extras.

Second: **the git hooks are the only in-repo detector of the two most
consequential bypasses** (W-9, W-11), and both are warn-only by design — a
post-commit cannot fail a commit that already exists
(`hooks/post-commit:2-4` ✓). Their output goes to stderr and is therefore
visible to a Claude Code PostToolUse hook and to transcript mining, but to
nothing that persists on its own.

---

## 4. "Was it used at all" and "was it valuable"

Each metric below is defined precisely enough to compute, and each names the
decision it drives. None requires content.

**V-1 Instance activity over time.** Invocations per ISO week per instance
(bucketed weekly, mirroring the Go-telemetry privacy mechanism ?). Decision:
a curve that decays to zero within 4 weeks of adoption says the tracker did
not survive contact with a real project — a *distribution/onboarding* verdict,
not a feature verdict.

**V-2 Breadth: distinct verbs per session.** `count(distinct verb)` per
session, and its distribution. Decision: a stable median of 2-3 against a
27-verb catalogue ✓ says the catalogue is mostly unreachable — a *prompt and
help* verdict. Rising breadth over an instance's lifetime says the contract
teaches; flat breadth says it does not.

**V-3 Read/write ratio.** `count(rows where not is_write) / count(rows where
is_write)`, using the §1.2 partition. Decision: a very high ratio means the
agent is orienting more than recording (a prompt gap); a very low ratio,
especially with `prime` absent, means the agent is writing blind — the S-02
family. Neither extreme has a "correct" value; the *change* after a prompt
edit is the measurement.

**V-4 Tracker size growth.** Row counts by table and dump byte size over time
(counts only — findings-usage-telemetry design constraint 3 ?). Decision:
growth with no `epic close` and no `story done` is accumulation, not tracking
— it says the loop's closing half never engaged.

**V-5 Epics closed vs opened.** `count(epic close) / count(epic create)` on a
trailing 90-day window. Decision: a ratio near zero, cross-checked against
R10's idle advisory (`docs/v0-spec.md:2695` ✓), says epics are a container the
crew opens and abandons — a design question about the epic, not a doc gap.

**V-6 Stories done with gate evidence vs without.** All `story done` calls
carry `--gate` by signature (`PROMPT.md:230` ✓), so the real split is
*attempted* vs *refused*: `count(story done, exit 0)` against
`count(story done, exit≠0)` by `error_code`. Decision: a high refusal rate on
`story done` names the single most important verb whose help text and contract
wording to fix, because it is the verb that makes work *count*.

**V-7 Loop-conformance rate.** Per session, a boolean: `prime` first
(modulo the hook), triage emptied when non-zero, pick before `story start`,
`story done` before session end when a `story start` happened, and a
dump-touching commit within 24h. Decision: this single rate is the headline
answer to the owner's question, and its **components** are the diagnosis. It
is worth naming as one metric precisely because a per-signature dashboard
answers "what broke" but not "is this working".

**V-8 Verb-sequence bigrams.** Carried from findings-usage-telemetry's
catalogue ? and re-stated here only to note what it is *for*: the bigram
`(prime → story start)` occurring without an intervening triage or pick verb
is the mechanical form of "skipped the pick", and bigram frequencies are the
cheapest way to compare an instance's actual loop against §1.4's transition
table.

---

## 5. Data sources, compared for the owner's own projects

### (a) Counters inside the binary

What it is: aggregate counts keyed by `(verb, sub)`, flag name, error code,
exit class — the shape findings-usage-telemetry proposed ? and q4 decided to
default on, export-only ?.
Increment point: the single dispatcher, verified ✓ —
`internal/cli/dispatch.go:64` (`func dispatch`), with `sub.Run(e, pos, fs)` at
`internal/cli/dispatch.go:103` and the classifier at
`internal/cli/exitmap.go:32`.
Can produce: S-17, S-18, S-22, S-26, S-28, V-1, V-2 (weakly), V-3, V-5, V-6.
**Cannot** produce: anything needing **order** or **adjacency** — S-01, S-02,
S-03, S-04, S-05, S-08, S-12, S-13, S-14, S-15, S-19, S-21, V-7, V-8 — because
a counter has no sequence. This is the central finding of §5: **the owner's
question is largely a question about sequences, and counters answer questions
about totals.**
Privacy boundary: strongest of the four. Closed vocabulary, no values, no
paths, no slugs; nothing leaves the machine without an explicit export verb.

### (b) A full local invocation log (JSONL) inside the binary

What it is: one record per invocation with the §2.0 fields, appended locally,
never transmitted.
Can produce: **every signature in §2 except** S-11 (authorization),
S-25's git half, W-1/W-2/W-3/W-5/W-12 (which are absences or non-invocations),
and S-29 (external). It is the only in-binary source that can answer "prime
not first", "usage error then retry with different flags", "help then verb",
"refusal then nothing".
Cannot produce: anything about the conversation, the human's turns, or actions
taken outside the binary.
Privacy boundary: **materially weaker than (a), and this is the trade-off to
state plainly.** A per-invocation log with timestamps is a behavioural trace
of one project's working day; findings-usage-telemetry's own §1 quotes Go's
weekly aggregation as being *the* privacy mechanism precisely because "there
is no way to reconstruct any kind of fine-grained trace of user behavior" ?.
A JSONL log is that trace. It stays defensible only under three conditions:
it never leaves the machine except through an aggregating export; the export
collapses it to counters and rates before emitting anything; and it lives
outside the tracked `.selftracked/dump.sql` (design constraint 2 ?) — note
`.selftracked/` currently holds `db.sqlite`, `dump.hash`, `dump.sql`, `hooks`,
`instance.salt` ✓, and only `dump.sql` is tracked.

### (c) Claude Code hooks written by the plugin

What it is: a PostToolUse hook on `Bash` matching `strk`/`selftracked` that
records the command line and the result; PreToolUse for the deny/observe half.
Can produce: everything (b) can, **plus** the two classes (b) structurally
cannot: (i) **non-invocations and workarounds** — `sqlite3`, `git commit -n`,
`Edit` against `dump.sql`/`STATE.md` (W-1, W-2, W-3, W-9); (ii) **the git
half** of S-25, since it sees the `git commit` command itself.
Cannot produce: authorization facts (S-11) without reading the conversation;
anything in a session that is not a tool call.
Privacy boundary: **the weakest of the four for the binary's own vocabulary,
because it captures the raw command line** — which contains argument *values*:
titles, notes, slugs, paths. Everything findings-usage-telemetry §3 lists as
must-never-record ? is present in `strk create --title "…"`. A hook-based
source is therefore only safe for the owner's *own* projects and only if it
redacts to flag names at capture time. It is not a shape that can ship to
adopters as-is.

### (d) Mining Claude Code's own transcripts

What it is: reading `~/.claude/projects/<project-slug>/*.jsonl`. This machine's
own directory for this repo holds 11 `.jsonl` files ✓.
Format, established by reading this machine's transcripts read-only ✓ (field
**names** only, per the task's instruction):
- Record types present: `user`, `assistant`, `system`, `attachment`,
  `file-history-snapshot`, `file-history-delta`, `queue-operation`,
  `last-prompt`, `mode`, `permission-mode`, `bridge-session`, `ai-title` ✓.
- Common envelope on `user`/`assistant` records: `type`, `uuid`, `parentUuid`,
  `sessionId`, `session_id`, `timestamp`, `cwd`, `gitBranch`, `version`,
  `userType`, `isSidechain`, `slug`, `entrypoint`, `message` ✓.
- A **Bash tool call** appears as an `assistant` record whose `message.content`
  holds a block with `type` `tool_use`, keys `id`, `name`, `input`, `caller`;
  the Bash `input` keys are exactly `command` and `description` ✓.
- Its **result** appears as a `user` record whose `message.content` holds a
  block with keys `tool_use_id`, `type`, `content`, `is_error`, and whose
  envelope carries `toolUseResult` with keys `stdout`, `stderr`, `interrupted`,
  `isImage`, `noOutputExpected` ✓.
- **Exit codes are recoverable but only textually**: `toolUseResult` has no
  numeric exit field; a non-zero exit surfaces as the literal prefix
  `Exit code N` inside the result content ✓ (observed values in this repo's
  transcripts: `Exit code 1` ×72, `Exit code 2` ×9, `Exit code 128` ×3,
  `Exit code 127` ×3 ✓). A zero exit leaves no marker, so "exit 0" is an
  inference from the absence of that prefix — a real limitation for any
  signature keyed on `exit_code`.
- **Permission denials** carry `toolDenialKind` on the `user` record ✓ —
  the field that makes S-29 (`sqlite3` deny hits) computable.
- Hook activity is visible on `system` records via `hookInfos`, `hookCount`,
  `hookErrors`, `hookAdditionalContext` ✓.
- Scale in this repo's own transcripts ✓: 2489 `Bash` tool calls, of which
  1480 command strings contain `selftracked`; 117 error results.
Can produce: **every signature in §2 and §3**, including S-11 (the human turn
authorizing a story is right there as a `user` record) and W-5/W-12, which no
other source reaches. It is the only complete source.
Cannot produce: anything from a session run outside Claude Code; anything after
transcript retention ends; and it is **retrospective only** — it cannot alert.
Privacy boundary: **the weakest of all four by a wide margin.** A transcript is
the full conversation: prompts, file contents, outputs, paths, everything. It
is usable exclusively as an owner-side, local, manual analysis of the owner's
own machine, and nothing derived from it may be exported without the same
allowlist discipline q4 proposed for the telemetry export ?.

### The comparison, stated as a recommendation-free finding

The four sources are not four implementations of one idea; they answer
different questions and their privacy costs are ordered opposite to their
power:

```
power:    (a) counters  <  (b) local JSONL  <  (c) CC hooks  <  (d) transcripts
privacy:  (a) strongest >  (b)              >  (c)           >  (d) weakest
```

The signatures the owner's question actually turns on — "did it invent a
workaround", "did it guess syntax", "did it give up" — sit at S-13, S-14,
W-1/W-3/W-9/W-12, and **not one of them is answerable by (a) alone**. S-14 and
S-13 need (b); W-1/W-3/W-9 need (c) or (d); W-12 and S-11 need (d).

That is the finding, and it is a fork the owner may want to decide later
rather than a design proposal: the decision already taken (local counters on
by default, export only ?) is a *distribution* decision about what ships to
adopters. It does not settle what the owner runs on the owner's **own**
projects, where (d) already exists, costs nothing to build, and is the only
complete source — and where (c) is a plugin-side hook the plugin epic is
already shaped to carry.

---

## Signature catalogue

Sources: **a** = binary counters · **b** = binary invocation log ·
**c** = Claude Code hooks · **d** = transcript mining · **g** = git hooks ·
**v** = `verify` rules (state, not invocation).

| id | phase | signature (computable rule) | question answered | fields needed | source(s) | false-positive notes | actionable threshold |
|---|---|---|---|---|---|---|---|
| S-01 | P0 | first `prime` is not `seq`=1 in a session, or absent | prompt gap | session_id, seq, verb, caller | b,c,d | SessionStart hook already primed; post-compaction continuation | >20% of sessions over a rolling 20 |
| S-02 | P0 | a write verb at `seq` < first `prime` | prompt gap; dangerous misuse | session_id, seq, verb, sub, is_write | b,c,d | must count `criteria check`/`state` as writes | ≥2 per 20 sessions |
| S-03 | P0 | ≥3 consecutive `prime` with no verb between | prompt gap | session_id, seq, verb | b,c,d | sanctioned re-prime of P1/P2 has a write between | ≥3 per 10 sessions |
| S-04 | P1 | `load --force` with no prior `prime` in session | dangerous misuse | verb, flag_names, seq | b,c,d | git half of the test is invisible to the binary | any occurrence |
| S-05 | P1 | `dump_divergence:true` then a write, and no `load --force`/`dump` | prompt gap; dangerous misuse | prime outcome flag, verb, is_write | b,c,d | "both sides unique → stop" has no following write | any occurrence |
| S-06 | P2 | `totals.triage>0` and no triage verb, ≥80% of such sessions | feature unknown; prompt gap | prime outcome totals, verb, sub | b,c,d | self-gating: fires only when triage exists | 10 consecutive sessions |
| S-07 | P2 | `totals.triage>prime_cap`, triage verbs run, no second `prime` | help gap | prime outcome totals, verb | b,c,d | low | ≥2 occurrences |
| S-08 | P3 | ≥3 `list` with identical `flag_names[]` in 5 min | help gap; feature unknown | verb, flag_names, ts | b,c,d | values not recorded → different filters look identical | ≥3 bursts per 10 sessions |
| S-09 | P3 | `count(list)≥5` and `count(show)=0` per session | feature unknown | verb | a(weak),b,c,d | a genuinely list-shaped workflow | 5 consecutive sessions |
| S-10 | P3 | `create` without `--epic` while `epics_active[]` non-empty | prompt gap | verb, flag_names, prime outcome | b,c,d + **v (R13)** | unhomed is often correct; R13 state count is the better signal | R13 count rising over 4 weeks |
| S-11 | P3 | `story add` with no authorizing human turn | dangerous misuse | conversation | **d only** | authorization is conversational, never mechanical | any occurrence |
| S-12 | P3 | `error_code="terminal"` then a write that is none of the sanctioned routes | help gap | error_code, verb, sub, flag_names, seq | b,c,d | correct give-up looks the same; slugs not recordable | ≥3 occurrences |
| S-13 | P4 | session's last row is a write verb at `exit_code=1` | prompt gap; help gap | exit_code, error_code, seq | b,c,d | exclude `verify`; human interruption | >15% of sessions |
| S-14 | P4 | `usage` at exit 2, then same `(verb,sub)` with different `flag_names[]` within 30s | help gap | verb, sub, flag_names, error_code, exit_code, ts | b,c,d | deliberate two-step; keep the 30s + same-verb guard | chains ≥2 in >10% of sessions; one verb >25% of chains |
| S-15 | P4 | `--help` on `(verb,sub)` then same `(verb,sub)` within 60s | help gap (or help sufficiency) | verb, sub, is_help, ts | b,c,d | policy-driven help reading | help-then-usage-error >20% for a verb |
| S-16 | P4 | usage errors present, zero `--help` in session, ≥10 sessions | prompt gap | error_code, exit_code, is_help | a,b,c,d | none material | >50% of usage-error sessions |
| S-17 | P4 | registered flags minus observed flag names, per verb | feature unknown vs unnecessary | verb, flag_names, error_code | a,b,c,d | irrelevant-to-this-project flags | zero uses in ≥200 invocations of the verb |
| S-18 | P4 | verbs with zero rows over ≥20 sessions | feature unknown vs unnecessary | verb, sub | a,b,c,d | contract-mentioned vs barely-mentioned discriminates | zero over 20 sessions with ≥100 invocations |
| S-19 | P4 | `create` during an IN-PROGRESS story not followed by `park` of that id | prompt gap (drift rule) | verb, sub, in-progress outcome flag, seq | b,c,d | P3 classification branch looks the same without the story-state flag | <30% pairing rate |
| S-20 | P4 | PO-absent state, yet writes other than `story block`/`set-status IN-REVIEW` | dangerous misuse | prime outcome (in_review, blocked), verb, sub | b,c,d | unrelated bookkeeping | any occurrence |
| S-21 | P5 | `criteria check` on a non-terminal epic, ≥2/session or right after `prime` | dangerous misuse (accidental write) | verb, sub, wrote-flag outcome | b,c,d | legitimate pre-close check | ≥2/session in >20% of sessions |
| S-22 | P5 | `story done` refusal rate by `error_code` | help gap | verb, sub, exit_code, error_code | a,b,c,d | none material | >10% of attempts refused |
| S-23 | P5 | DONE story with no DONE worklog row (R6) | dangerous misuse (raw SQL) | — | **v (R6, red)** | none — R6 is bidirectional | any occurrence |
| S-24 | P5 | `epic activate` with no `epic close` in 90d, ≥3 epics | feature unnecessary; prompt gap | verb, sub, ts | a,b,c,d + **v (R10)** | long-running epics are legitimate | ≥3 such epics |
| S-25 | P6 | last write `ts` in a session with no commit touching `.selftracked/dump.sql` within 24h | prompt gap | last write ts + git log of the dump path | **b+git**, c, d; g detects only a *stale* commit (INV-435) | a human's later commit erases the evidence | >25% of write-bearing sessions |
| S-26 | P6 | `gate skip-mark` invocations; pending R15 marker | dangerous misuse | verb, sub | a,b,c,d + **v (R15)** | spec's own limit: a skip followed by nothing is per-machine | >5% of commits |
| S-27 | P6 | `git commit -n` | dangerous misuse | command line | **c,d**; **g** (post-commit INV-435, warn-only) | INV-435 also fires for other stale-dump causes | any occurrence |
| S-28 | P6 | zero agent-initiated `verify` over ≥20 sessions | feature unknown | verb, caller | a(with caller),b,c,d | hook-fired `verify` dominates without `caller` | zero in 20 sessions |
| S-29 | any | `sqlite3` permission denial (`toolDenialKind`) | dangerous misuse; prompt gap | toolDenialKind | **c,d only** | other denial kinds share the field | any occurrence |
| S-30 | any | read/write ratio at either extreme (V-3) | prompt gap | is_write | a,b,c,d | no correct absolute value; measure the delta after a prompt edit | a >2× shift after a contract change |
| W-11 | P6 | commit touching a production path with no `#NN`/slug | prompt gap | commit message + files | **g** (post-commit INV-434, warn-only), d | hook's own stated limits: merge commits, spaces, substring matching | >10% of production commits |

