# Task #421: a provenance gate for runnable criteria - the options

Date (UTC): 2026-10-04. Story S4 of epic `plugin-implementation`;
the fork the owner left open on 2026-10-03 ("disclose now, decide the
gate before publication", `strk show #421`). Finding 11, path 4, of
`docs/research/2026-10-02-adoption-friction-group-d-trust-exit-security.md`
reproduced that a criterion carried by the dump runs after `load`; its
option C proposed that `criteria check` refuse, or ask through a flag,
before running a criterion whose text arrived through `load` rather than
this machine's `criteria add` or `edit`. This document works that option
out against the code and the specification and widens it where the
code makes the original shape impossible. Facts are as of HEAD
e3fc72662437. Nothing is decided here.

**Correction, 2026-10-04 (same day, after the adversarial re-derivation in
`docs/research/2026-10-04-runnable-criteria-gate-options-attacked.md`):** option C's
refusal text names an exit that does not exist - `criteria met` refuses a
runnable criterion (`internal/verb/criteria.go:430-431`) - and the adoption
guide puts a runnable criterion on the adoption epic (`docs/v0-spec.md:1360-1362`),
so under C a team that recorded `adopt.hooks_mode = none` could never close
it; R11's predicate derives the hook location from `--git-dir`
(`internal/verify/r11.go:183-187`) and reports a linked worktree with live
chained hooks as inactive. Option B as written is defeated by committing the
approval file (`.selftracked/.gitignore` is tracked). The recommendation of
section 4 is withdrawn; the ranking of the second document stands.

## 1. What the code and the spec hold today

- **Two doors execute criteria, through one engine.** `criteria check`
  and close condition (3) of `epic close` share `runCriteria`
  (`internal/verb/close_conditions.go:44`, `internal/verb/criteria.go:513`),
  which runs every `$ `-prefixed text through `sh -c` from the repository
  root with the inherited environment and a five-minute timeout
  (`internal/verb/criteria.go:50-54`).
- **The stated threat model** (spec section 6.2, verb table, and the code
  comment at `internal/verb/criteria.go:44-49`): a runnable criterion is a
  shell command from repository state, so executing it "is the same trust
  decision as running the repo's build/tests or its tracked hooks; a
  hostile branch already owns those surfaces, so criteria add no new
  one". Section 14 states only the hooks half: "Repo-tracked hooks execute
  on the committer's machine once activated - informed per-machine step
  (§9)" (`docs/v0-spec.md:5570-5571`).
- **The equation holds only on a machine that activated the hooks.**
  Activation is per-machine local git config (`docs/v0-spec.md:1523`), and
  `adopt.hooks_mode = none` records a deliberate choice not to activate
  (R11, `docs/v0-spec.md:3469`). On such a clone the build and tests still
  need a hand to run them; the tracked hooks run nothing; a runnable
  criterion runs on the next `criteria check` or `epic close` with no
  per-machine step at all. That is the surface option C names.
- **"Arrived through load" is not a fact the tracker can read.**
  `epic_criteria` has no provenance column (`internal/schema/ddl.sql:64-73`),
  and `load` restores the `events` table from the dump too
  (`internal/load/steps_v2.go:44`), so a criterion seated by `load` and
  one typed here are indistinguishable in the database after any reload.
  The original shape of option C ("text that arrived through load") needs
  a record that lives outside the dump.
- **A config row cannot be the switch.** Configuration rows travel in the
  dump (`strk config ls` prints `adopt.*`, `prime_cap` and the rest from
  the loaded database), so a hostile branch that plants a criterion can
  flip the key in the same commit.
- **Machine-local untracked state has a precedent.** `.selftracked/journal/`
  and `instance.salt` are instance files git never sees
  (`.selftracked/.gitignore:16`); a per-machine approval record would be a
  third.
- **The agent reaches both doors.** The working contract lists
  `criteria check SLUG` among the verbs
  (`plugin/skills/selftracked/references/PROMPT.md:283`). The adoption
  skill's `permissions.allow` fragment pre-approves `Bash(strk epic
  close*)` but not `criteria check`
  (`plugin/skills/init-tracker/settings-fragment.json:29`): under that
  fragment a dump-borne criterion runs through an allow-listed `epic
  close` with no dialog, while a `criteria check` prompts in manual mode.
- **R11 already computes per-machine hook liveness.** `effectiveHooksDir`
  resolves `core.hooksPath` or `.git/hooks` and the rule checks for the
  executable generated hooks or a live chain (`internal/verify/r11.go:179`,
  `docs/v0-spec.md:3469`).

## 2. Options

**A. No gate; the threat model's qualification is written down.**
Section 14 gains the missing half: runnable criteria execute on
`criteria check` and `epic close` on every clone, with or without hook
activation, and the per-machine decision for them is the clone itself.
Finding 11 is "accepted with a documented sentence" (#411's vocabulary).
Cost: one spec bullet and one README sentence (the README section is
#420's). Residual: the gap of section 1, third bullet, stays open; a clone
that declined tracked hooks still runs dump-borne commands, and the
allow-listed `epic close` runs them with no dialog.

**B. A per-machine approval record.** A criterion runs only if the digest
of its text is in an untracked instance file (next to the journal), which
`criteria add` and `criteria edit` write for the text they store and an
explicit act writes for a loaded one: `criteria approve SLUG SEQ` (a new
subverb) or `criteria check --approve SLUG` for the epic's current set.
An unapproved runnable criterion is a refusal at exit 1 naming the
command's first line and the approving verb; `epic close` refuses on the
same condition. Cost: a new instance file class (section 8.x and the
instance `.gitignore` template), a subverb or flag (section 6.2), a
section 14 bullet, the help pages, goldens and a repair-matrix row; code
in `runCriteria` plus the two writers; medium, the largest of the four.
Residual: the agent that is tricked into typing a criterion on this
machine approves it by typing it (the group D document's own caveat); a
deleted instance directory forgets every approval, so a fresh clone
approves everything once, which is the point.

**C. Execution rides the hook decision already made.** `runCriteria`
executes runnable criteria only when this machine has activated the
tracked hooks, by R11's own predicate (the effective hook location holds
the executable generated hooks or a live chain); otherwise it refuses at
exit 1, naming the activation command and the alternative of attesting
the criterion through `criteria met` after running the command by hand.
This makes the stated threat model literally true: criteria run exactly
where the machine has already accepted that tracked text executes. Cost:
one predicate call in `runCriteria` (the function exists), one refusal
text, a section 6.2 and section 14 amendment, goldens, a repair-matrix
row; small. Residual: on an activated clone nothing changes, so a
hostile dump change still runs there - which the threat model already
accepts, hooks being the same surface; a clone with
`adopt.hooks_mode = none` cannot close an epic with runnable criteria
without running them by hand first.

**D. A flag on every run.** `criteria check --run` and
`epic close --run-criteria` are required to execute; without the flag
runnable criteria are reported as not run and close refuses. Cost: small.
Residual: a flag the agent always passes is no gate - the working
contract would teach it in the first session; rejected unless the owner
wants a speed bump rather than a gate.

## 3. Comparison

| | A | B | C | D |
|---|---|---|---|---|
| closes the unactivated-clone gap | no | yes | yes | no in practice |
| new state outside the dump | none | one instance file | none | none |
| new verb or flag | none | one | none | two |
| what a hostile branch can still run | everything, everywhere | nothing until approved here | everything on a clone that activated hooks | everything, once the agent learns the flag |
| cost (estimate, not measured) | one bullet | medium | small | small |

## 4. Recommendation

Option C, with A's sentence as its statement in section 14. It needs no
state the dump could carry and no new verb, it reuses a predicate the
specification already defines, and it turns an argument by analogy into
a mechanism (the owner's standing preference for mechanical guards over
instructions). Option B is the stronger gate and the right answer if the
owner wants protection on activated clones too; its cost is the new
instance file and verb. Whichever is ruled, the `permissions.allow`
fragment's `epic close` entry should be revisited in the same amendment:
today it is the one door that runs dump-borne commands with no dialog.

## 5. Not checked

- How often `epic close` with runnable criteria is run by agents in real
  sessions (the journal would tell; not read here).
- Whether the R11 predicate's best-effort chain detection
  (`docs/v0-spec.md:3469`, "best-effort textual detection") is acceptable
  as an execution gate, where a false negative refuses a legitimate run
  and a false positive runs where it should not; the spec states its
  fail-open direction for a warning, not for a gate.
- Effort figures are estimates from reading the code; nothing was
  prototyped.
