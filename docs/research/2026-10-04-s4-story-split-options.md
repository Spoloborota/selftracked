# Story S4 of plugin-implementation: one story or several

Date (UTC): 2026-10-04. Tracker numbers are as of HEAD `b93f801`. Epic
`plugin-implementation`, story S4 "Adoption hardening" (`strk epic show
plugin-implementation`). This document classifies the epic's open tasks
and weighs ways to cut S4; it decides nothing and proposes no change to
code or specification. The records themselves live in the tracker
(`strk show <id>`) and are not restated beyond what a row needs.

## 1. Question

Story S4 is one story with one closing FULL round (a story close is always
FULL: `.claude/critic-lenses.md:19`). Should it stay so, or be split into
two or three stories, each closed by its own round?

As of HEAD `b93f801` the epic has 26 tasks not DONE: 22 homed to S4 (#412
to #426, #438, #446, #454, #455, #457, #458, #459) and four homed to no
story (#257, #319, #411, #443) (`strk list --epic plugin-implementation`;
the `story:S4` field of each `strk show`). The plan already anticipates
more than one closing round: "each S4 story close takes its own round per
§0" (`docs/research/2026-10-03-plugin-epic-plan.md:72`).

## 2. The task table

Tier per `.claude/critic-lenses.md:17-21` (FULL: code, scripts, hooks,
schema, security boundary; MEDIUM: normative contract text; LIGHT:
wording that changes no rule). Deadlines: **push** = before publication of
the repository; **tag** = before the first tagged release / plugin tag
(#226); **offer** = before the plugin is offered to adopters (#411's
gate; `strk show #226` records "the tag also waits on #411", so offer and
tag coincide in practice, but #411's ruling says "most", not all).
"Landed" marks parts that S3 already delivered, found by grep at HEAD.
Sizes in quotes come from the task note; the rest are marked est.

| Id | Gist | Object classes | Tier | Depends on | Deadline | Owner decision still needed | Size |
|---|---|---|---|---|---|---|---|
| #412 | Honest migration lines; dump header carries the first release compiling the schema; hooks stop discarding stderr | §8.6, §11.1; Go (prime, heal, dump header); generated pre-commit; plugin `plugin/scripts/session-start.sh:130,133` and fragment `plugin/skills/init-tracker/settings-fragment.json:38` (`strk prime 2>/dev/null`); goldens | FULL | none; #413 needs its header field | tag ("Must be in the first release", `strk show #412`; plan :86-87) | none (ruled) | "small amendment ... about 60-100 lines of Go and sh" |
| #413 | Schema bump becomes an explicit act; supersedes D12's automatic migration (`docs/v0-spec.md:5601`) | §8.6, D12; Go (schema gate, migrate); corpus cases; SessionStart fallback | FULL | #412 (plan :88-89) | offer (via #411) | yes: owner ratifies the superseding proposal; 3C vs 3C' weighed at drafting | "about 150-250 lines" |
| #414 | Divergence after pull/checkout: recipe corrected, `load --force` prints the delta, safe post-merge/post-checkout hooks | §8.4 (supersedes "the choice is the operator's", `docs/v0-spec.md:3721`), §9; Go (load); two new generated hooks (today only `pre-commit`, `post-commit`); goldens | FULL | none; #454's rider covers its recipe | offer | none (ruled) | "hours for C, 1.5-2.5 days for A, about a day for B" |
| #415 | R5 honours a `--corrects` row | R5, §5.7; Go (verify); skill text | FULL | none | offer | none | "about a day plus hours" |
| #416 | One tracker branch enforced by a config key; write verbs refuse elsewhere | §6, §8.4; Go (config, every write verb); init output | FULL | none | offer | none | "about a day plus hours"; README part landed (`README.md:12,145`) |
| #417 | Review churn: adoption stage offers `.gitattributes` (linguist-generated plus an end-of-line pin), §8.2 two lines -> three, bookkeeping-commit policy | §8.2 (`docs/v0-spec.md:3628`), §9 stage text; adoption skill | MEDIUM | shares §8.2:3628 with #426; names the STATE.md path #423 resolves | offer | none (ruled; rider `docs/research/2026-10-04-round-445-owner-rulings.md:127-132`) | "hours"; README claim landed (`README.md:69`) |
| #418 | Part 2: §11.3 narrowed (owner's chat request authorizes; unmatched work becomes a create; bookkeeping commit due) | §11.3; contract `PROMPT.md`; skill text | MEDIUM | part 1 done (`b9576bb`) | offer | none (no governance profile, ruled) | est. hours |
| #419 | `strk uninstall` with dry run; create event keeps edit's 40-rune prefix; redaction deferred | §5.9, §6.2; Go (new verb touching `core.hooksPath`, dump events) | FULL | none | verb: tag (title of `strk show #419`); rest offer | yes: the redaction-deferral accept sentence is owner-ratified | est. 1-1.5 days; README half landed (`README.md:80-83`) |
| #420 | Code-execution disclosure; §11.4 correlation hooks offered only when correlation is on | §11.4, §14; plugin `hooks.json` and dispatcher; adoption stage | FULL | shares §11.4 members with #446 | offer (plan step 4 lists it as a release blocker, :56-60) | none | est. half a day; README sections landed (`README.md:219`, `plugin/README.md:97`) |
| #421 | `criteria check` refuses or asks before running a criterion that arrived through `load` | §6.2, §14 threat model; Go (criteria check, load provenance) | FULL | none | push ("decided before publication", `strk show #421`) | yes: the gate's form (refuse vs ask through a flag) and the threat-model amendment, a security ratification | est. 1 day |
| #422 | Journal stores free-text flag values as length plus digest | §6.1, §14; Go (journal); init output; contract line | FULL | none | offer | yes: supersedes a ratified clause on privacy (non-negotiable 5: privacy ratified by the owner) | est. 1 day; README part landed (`README.md:87`) |
| #423 | STATE.md under `.selftracked/` by default: one resolver, pre-commit reads it, one-time move | Go (derived, state, scaffold); generated pre-commit; skill stages 4-5 | FULL | spec half landed (`docs/v0-spec.md:4038-4041`) while the binary lacks it (`plugin/skills/init-tracker/SKILL.md:209-210`) | offer | none | est. 1 day |
| #424 | Stages 4/6 choices: path-scoped sqlite deny, explicit allow list, `production_globs` | spec §9 stage 7, R18 predicate; fragment; skill | (FULL if any work remains) | none | offer | none | appears landed: `docs/v0-spec.md:4336-4346`, `internal/verify/install.go:389`, `plugin/skills/init-tracker/settings-fragment.json:6-29`, `plugin/skills/init-tracker/SKILL.md:267` - est. closure only |
| #425 | Generated pre-commit guards the unborn branch (`internal/scaffold/templates/hooks/pre-commit:26`) | generated hook, golden, installed copy, §9 listing | FULL | shares the pre-commit with #412, #414, #423 | none | none | "hours" |
| #426 | §8.2 diff-line counts follow the header digest; four test-design rows | §8.2; `docs/v0-test-design.md` | LIGHT | same sentence as #417 | none | none | est. hours |
| #438 | CI lockfile for the pinned CLI | CI workflow, `.github/claude-cli/` | FULL (review owed) | none | after push: the first CI run (`strk show #438`) | the owner's act: publish, observe the run | landed in `8d164e9`; review only |
| #446 | Hook scripts rebuild PATH; members start `/bin/sh`; linear settings scan; riders | §11.1, §11.4, §11.5; all plugin scripts (389 lines), `hooks.json`, fence, gate cases, red fixtures | FULL (security) | none; same members as #412, #420 | plugin tag or marketplace announcement; publication does not wait (`docs/research/2026-10-04-round-445-owner-rulings.md:36-44`) | the proposal says whether the fragment's inline member takes the guard (`docs/research/2026-10-03-444-446-owner-rulings.md:23-25`); security rows signed by the owner | est. 1.5-2 days |
| #454 | Repair-matrix test over damaged-instance states, divergence recipe included | Go tests | FULL | #413 and #414 change the refusals and recipe it pins | none | none | est. half a day |
| #455 | Light amendment of the R18 row: settings file via symlink, ignore spellings, heading characters, riders | R18 (`docs/v0-spec.md:3475`) | LIGHT | carries #445's 3 frozen rows (`docs/research/2026-10-04-445-critic-round-outcome.md:88-91`) | none | none | est. hours; light cap unverified (`docs/research/2026-10-04-round-445-owner-rulings.md:151-152`) |
| #457 | Four wording gaps: §11.2, §9 stages 2 and 6, option C's closing line | §11.2, §9; skill text | LIGHT (re-class full if a rule changes) | none | none | none | est. hours |
| #458 | R18 recogniser reads past a BOM; finding names an accepted heading | Go (verify) | FULL | same row as #455 | none | none | est. hours |
| #459 | Test ties the bookkeeping commit's keeper paths to init's seeded roots | Go test over skill text | FULL | none | none | none | est. hours |
| #257 | Plugin live verifications; three owner rows left | live harness runs; no code | none | one row needs the first push | tag (adoption rehearsal) | owner rows: skill twice interactive, `#stable --sparse` after push, over-cap rendering | owner runs |
| #319 | (parked) install paths spelled by hand | Go | FULL if unparked | none | none | parked on the owner's word | the cited lines no longer hold it: at HEAD only `internal/verify/install.go:275` spells the rule path in non-test Go, beside 5 spellings in `plugin/skills/init-tracker/SKILL.md` |
| #411 | Umbrella: thirteen friction findings each named fixed or accepted | a dated closure document | none | every friction task | tag (`strk show #226`) | judging "most" for the offer | closure doc |
| #443 | Three plugin-loading checks | live probes | none | none | URL case: tag; two others none | none | est. hours |

**Unhomed tasks.** #257, #443 and #411 have no review object of their own
and are tracked by #226's sequence; none belongs in an S4 story. #411
closes with the last story that holds a friction task. #319 is parked; its
premise has moved from three Go spellings to code-versus-skill-text, the
class #459 tests; if unparked it sits beside #459.

## 3. Principles weighed

**By deadline.** Three hard deadlines exist: push (#421's decision), tag
(#412, #419's verb, #446, #443's URL case) and offer (all friction tasks
through #411). It isolates what must not slip (plan :86-87: #412 is "the
only change whose value is lost if it misses the first release"). It cuts
badly as the only principle: since the tag waits on #411, every friction
task is tag-bound, so the residue left over (#425, #426, #454, #455, #457,
#458, #459) shares files with the bound set - the pre-commit (#425 with
#412, #414, #423), §8.2:3628 (#426 with #417), R18 (#455/#458 beside
#424), and #454 pins refusals #413/#414 change.

**By object class and review risk.** Three clusters: (H) hook and
execution boundary - plugin scripts, `hooks.json`, generated git hooks,
§11.1/§11.4/§11.5, §14: #446, #412, #420, #421, #425, #423; (C) tracker
core - schema gate, load, R5, write verbs, journal: #413, #414, #415,
#416, #422, #454; (T) adoption texts, R18 and wording: #417, #418, #424,
#426, #455, #457, #458, #459. Groups the security lens's work into one
round and keeps shared passages together. Cuts: #412 (header field) and
#419 (verb) are core code bound to the tag; #414 adds two hooks.

**By dependency chain.** Chains: #412 -> #413; #413 and #414 -> #454;
#423 -> #417 (the STATE.md path); #446 / #412 / #420 on the same members.
Every chain fits inside one story or runs from an earlier story to a later
one under the H -> C -> T order; none forces a single story.

**By owner-decision points.** Before push: #421. In the story: #446's
inline-member choice and security signatures, #419's accept sentence,
#422's privacy ratification, #413's ratification (late, plan :88-89).
One story means one sitting with all of them; a split puts #421 and the
security signatures in the first story and #413 and #422 in the core one.

**By round size.** Reference: round #445 read 32 paths, 18,740 lines at
the pin (`docs/research/2026-10-04-445-critic-round-outcome.md:6-7`), raised 71 findings (:23-24),
ended at 77 rows (:32), used five of six batches (:36) and two passes
(:62-74), and closed in one autonomous run. Round #386 read 108 files,
38,141 lines (`docs/research/2026-10-03-386-critic-round-outcome.md:5`),
raised 131 findings (:27), 176 rows (:35), seven batches plus a
micro-batch (:39), and froze 26 rows on nine forks (:99, :112-114) that
became tasks #429-#437 and a second FULL round, #445. S4 whole carries
about 16 proposals over §5.7, §5.9, §6, §6.1, §6.2, §8.2, §8.4, §8.6, §9,
§11.1-§11.5, §14, R5, R18 and D12, plus code in roughly ten packages, two
new hooks, the plugin scripts and CI: by scope (est.) the #386 class, not
the #445 class.

## 4. Options

**Option 1 - one story (status quo).** All 22 tasks; order as the plan's
steps 4-5 (`docs/research/2026-10-03-plugin-epic-plan.md:56-72`). One closing round, est. #386
scale. Owner: one sitting for every decision. Locks in: nothing new;
fewest rounds. Risks: a round of #386's size froze nine forks and needed
a second FULL round; the tag-hard items (#412, #419, #446) are not
reviewed until the last core amendment (#413, late by design) lands.

**Option 2 - two stories.**
- S4 "plugin surface and release blockers" (16): #421 first (earliest
  deadline, owner decision), #446, #412, #420, #425, #423, #419, then
  #424 (confirm and close), #418, #417, #426, #455 with #458, #457, #459;
  the round also reads `8d164e9` for #438. Serves push and tag. Load:
  about 11 proposals plus plugin scripts, generated hooks, prime, dump
  header, a new verb, criteria check, resolver, R18, CI - est. above
  #445's 32 paths.
- S5 "tracker-core amendments" (6): #414, #415, #416, #422, #413, #454.
  Serves offer. Load: five full proposals and the heaviest code (from the
  notes, about 7-10 days of work), est. near #445.
- Locks in: two rounds; #413 and #422's sittings after the release
  blockers are closed. Risks: S4 is the larger story and may exceed the
  #445 reference; the skill is edited in both stories.

**Option 3 - three stories.**
- S4 "release blockers and the execution boundary" (8): #421, #446, #412,
  #420, #425, #423, #419; the round reads `8d164e9` (#438). Serves push
  and tag. Load: about six proposals plus scripts, hooks and three Go
  areas - est. #445 scale. Security-heavy (#446, #421, #420, #419).
- S5 "tracker-core amendments" (6): as in option 2, order #414, #415,
  #416, #422, #413, #454. Serves offer.
- S6 "adoption texts, R18 and wording" (8): #424, #418, #417, #426, #455,
  #458, #457, #459. Serves offer (#417, #418, #424 are findings 5, 4, 8,
  9 and 13a); the rest none. Load: four or five mostly light proposals,
  two small code items, one test, plus #445's three frozen rows - est. a
  third of #445. May run beside S5 once S4 closes (#417 needs #423).
- Locks in: three rounds, one of them FULL over mostly LIGHT text, as
  §0 makes every story close FULL. Risks: §8.2, R18 and the skill are
  read in a story that did not write the neighbouring passage (#414's
  pre-commit change in S5 after S4's three).

In every option the tag still waits on #411, so a split shortens the path
to the tag only if the owner names some findings accepted rather than
fixed; what a split buys is rounds of the size known to close in one run,
and the tag-hard work reviewed first.

## 5. Recommendation and why

Option 3. Each of its rounds sits at or below the one reference that
closed in one run (#445), while option 1 sits at the scale that froze nine
forks and cost a second round (#386), and option 2's first story likely
exceeds #445. It reviews the tag-hard and security work first, matching
the plan's step 4 before step 5 (`docs/research/2026-10-03-plugin-epic-plan.md:56-72`), and gives
#421 its owner decision ahead of any push. Its chains run forward only
(#412 -> #413, #423 -> #417, #413/#414 -> #454). Its cost is one extra
FULL round, small because S6 is mostly wording. If the owner prefers
fewer rounds, option 2 is the fallback; folding S6 into S4 is the cheap
move, and the S4 pin's path count against #445's 32 is the check.

## 6. Not checked

- No diff exists for any S4 task; every path count and round load above
  is an estimate from the notes and the files named, not a measurement.
- Effort figures in the notes were not re-measured; "est." sizes are mine.
- #424's landed state is inferred from greps of four files; whether
  round #386's object range included those commits was not checked.
- Whether #455, #457 and #426 stay within the light cap (4096 bytes,
  `openspec/README.md:13-15`) is known only at drafting.
- Whether #413 could technically follow the first tag (no older schema
  exists in the field at v0.1.0) was reasoned, not tested; the owner's
  #411 ruling binds it to the offer either way.
- The brief's count of 24 open tasks, 20 in S4, differs from the 26 and
  22 the verbs print at HEAD `b93f801`; the verbs' count is used here.
- The friction review and the group A-D documents were not reread; the
  finding numbers come from `strk show #411`.
