# Change: a refusal names only routes the epic's terminal status still admits

Status: **accepted** · accepted by delegated ruling under the PO #139
autonomous regime 2026-08-10, overridable until push · raised 2026-07-27 by
the phase-2 second-pass divergence audit and filed as task #101 (epic
`hardening`) · applied the same day (spec rev 3.73 → 3.74; code and tests
ride the same landing) · review tier FULL (plan §5, D-EP7)

## Proposal

Target: `docs/v0-spec.md` §6.2's `worklog` row — specifically the sentence
the amendment `worklog-refusals-name-the-routes` (rev 3.29) put there, which
this change extends rather than replaces. `internal/verb/worklog.go`: the
route clause both manual-append refusals carry becomes terminal-aware.
Tests. No schema change, no new write route, no change to what is accepted
or refused — only to what a refusal says.

The sentence in force says both refusals "name the routes that apply in the
epic's current state", and elaborates that state along one axis only: the
epic's stories. The terminal-epic guard landed the day before it
(`terminal-epics-refuse-reopening-writes`, rev 3.28) and the interaction
between the two was never reconciled. So on a CLOSED or DISSOLVED epic the
clause names a route the guard refuses.

Reproduced on a clean instance (task #101; re-derived at application time on
a scratch tracker). On a CLOSED epic, `worklog add SLUG --story S1 --state
DONE` refuses `usage` and the clause ends "a new story (`story add …`) is a
scope change and the owner's call"; `story add` on that epic refuses
`terminal`. On a DISSOLVED epic both manual-append refusals — the `usage`
one and the `not-closed` one a `V-N` row meets — carry the same clause, and
the `terminal` refusal it leads to points back at `worklog add --story V-N`,
which `requireClosedEpic` refuses on a DISSOLVED epic. The two refusals
therefore refer to each other and the loop closes.

The cause is structural, not a wording slip: `existingEpicRouteClause`
received the slug and dispatched on `rules.StoryToOffer`, whose query reads
`stories` and never joins `epics`; the epic's status was read once, in
`requireClosedEpic`, and fed only the refusal's status token.

## Delta

§6.2's route sentence gains its terminal branch. The clause's content
becomes:

- **non-terminal epic** — unchanged: the transition verb that reaches the
  best-placed non-terminal story, or, in the dead zone, a new story (owner's
  call) or a standalone `create`;
- **CLOSED epic** — §6.4's post-close vocabulary: a `V-N` row and a
  `--corrects N` row; plus `story dissolve` of a non-terminal story **where
  one exists and this tracker's own `epic close` closed the epic**;
- **DISSOLVED epic** — the correction row **alone**: `V-N` rows are
  CLOSED-only, and every story route is refused.

The general rule the branch instantiates is stated with it: a route the
§6.4 terminal-epic guard refuses is not a route that applies. Normative
about which routes are named, not about their wording — as the sentence it
extends already says.

## Why the `story dissolve` branch is provenance-scoped

§6.4's carve-out for `story dissolve` is scoped by provenance and not by
status: `refuseTerminalEpicExcept` admits it only on an epic that is CLOSED
**and** was closed by this tracker's own `epic close`
(`rules.EpicClosedByVerb`), because `import` writes whatever status its
corpus declares and R16 stays silent about an epic that passed no gate.
Naming `story dissolve` on status alone would reintroduce exactly the defect
this change removes, one door further in: an epic that arrived CLOSED
through import would be told to run a verb that refuses `terminal`. The
clause therefore asks the same provenance predicate the guard does.

## What is deliberately NOT named

`create --title T` — the standalone task — stays takeable on a terminal
epic and is not named by the terminal branches. The ruling enumerates the
routes that record work **on this epic**, and a standalone task by
definition does not; the dead-zone clause already names it in the state
where an epic still has a claim on the work. A terminal epic's refusal that
offered it would be inviting the agent to file elsewhere rather than to use
the post-close vocabulary that exists for this case.

## Consequence accepted with this change

One end of the referral cycle is left standing, deliberately, because it is
outside this change's target: the terminal-epic guard's own message
(`internal/verb/terminal_epic.go`) reads "post-close work is a V-row
(`worklog add --story V-N`) or a correction row (`worklog add --corrects
N`)" on a **DISSOLVED** epic too, where the V-row half is refused. After
this change the agent no longer arrives there from `worklog add`, so the
cycle is broken; what remains is a two-step dead end for an agent that
starts at `story add`. It is recorded here rather than fixed, because the
guard's message is §6.4's surface and a change to it is a separate
proposal on a separate finding.
