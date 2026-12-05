# Standing critic lenses — this repository

Critic rounds in this repository run only through the installed
`critic-ledger` plugin (skill `critic-ledger:critic-ledger`); the plugin owns
the procedure, and the owner's user-level CLAUDE.md names what the plugin
leaves to the owner. This file holds the one thing the plugin cannot know:
the lenses this repository adds to every round's lens list, read out to the
owner before any critic is spawned. Earlier in-house schemes (the rule file
`.claude/rules/critic-protocol.md`, retired 2026-08-13, and the hand-rolled
two-critic "conveyor" of 2026-08) are retired; do not reproduce them.

## 0. Review tiers — which round a change gets

A round runs on the owner's word, over the changes accumulated since the
last one (`.claude/CLAUDE.md`, non-negotiable 5): no change waits for a
round of its own. The tiers below say how deep that round goes for the
object classes it covers.

The tier follows the riskiest object class the change touches; when the
class is uncertain, the tier goes up, never down.

| Tier | Round | Object classes |
|---|---|---|
| FULL | the plugin's full panel plus the standing lenses below | code, scripts, hooks, `Makefile`, the database schema, anything on the security boundary, any document as a whole before publication, a story or epic close |
| MEDIUM | two lenses: the domain lens and security-and-leak | normative contract text — a rule, a threshold, a refusal text, an acceptance criterion, a tier or procedure definition |
| LIGHT | no round: the pre-commit checks plus the lead agent's own read | a wording clarification that changes no rule, threshold or criterion |

Five rules make the grading real. (a) A sweeping FULL round over all
changed tracked prose precedes any publication and, for the prose it
covers, replaces the per-amendment LIGHT and MEDIUM rounds, which no
longer hold there, and it is where leak-class findings are caught; a
sweep that has been held is recorded as a dated document under
`docs/research/`, so a reader of tracked files alone can tell whether it
has run. The sweep starts on the owner's word and runs before the owner
publishes; an agent never initiates it and never publishes
(non-negotiable 6). (b) The tier is verifiable: a proposal's status names
the round's dated outcome document under `docs/research/`, states "LIGHT,
no round, class = <object class>", or, for prose the sweep of rule (a)
covers, states "<tier>, round replaced by the sweep of rule (a)" and names
the sweep's dated outcome document once the sweep has run. (c) "Tier" is
this repository's word for the pre-round choice; "profile" stays the
`critic-ledger` plugin's word for how deep a running round verifies. (d) A
MEDIUM round's domain lens is one of
exactly three: normative consistency (the object does not contradict its
own other stated homes), domain correctness (the rule, threshold, refusal
text or acceptance criterion is substantively right for what it gates), or
citation accuracy (every citation the object rests on resolves at HEAD and
supports the claim); security-and-leak stays the fixed second lens. This
closed list overrides the plugin's per-object derivation of a lens set, as
the fixed lens count of a MEDIUM round already does. (e) An edit to a rule
home of this tier rule — this file, the non-negotiables and Conventions of
`.claude/CLAUDE.md`, `openspec/README.md`, the ADRs — is graded by these
same rules, from 2026-09-09 forward and not retroactively; such an edit
rides the next round the owner orders. Decided by
ADR 0003 and, for (a)'s trigger, (b)'s outcome document, (d) and (e),
by ADR 0004; evidence in
`docs/research/2026-09-05-review-depth-by-object-class.md`.

## 1. security-and-leak (every round)

Rides every round, plan and implementation alike — as a dedicated critic
when the round fans out, by the orchestrator on a small change — and is
mandatory whenever the work touches code that runs a subprocess, parses or
loads untrusted input, reads or writes the filesystem, handles paths or
symlinks, or alters the published surface. Three facets, all in scope:

- (a) code vulnerabilities — injection (SQL, argument, command), path
  traversal and symlink escape (CWE-59), unsafe writes, unbounded reads,
  missing input validation;
- (b) publication leaks — secrets and credentials, personal or
  machine-identifying data, author de-anonymisation signals, the identity of
  any private project this tool is adapted to, references to gitignored
  paths from tracked files, and non-English text in a tracked file.
- (c) reputational prose — a named third party, or the author's own work, is
  described by measurement only: no evaluative adjective, and no defect
  narrative without a citation.

Why standing: this repository is public and largely agent-authored, and these
are the classes a first-pass author most reliably misses. A refutation of a
finding under this lens is re-verified by an actor other than the one who
refuted it before
it reaches the owner.

## 2. pilot-confidentiality (when a pilot adaptation is in scope)

Applies to any round whose object touches a pilot adaptation: nothing that
could identify or describe the pilot project may reach a tracked file, a
commit message or the tracker. The lens text and the identifying vocabulary
are kept outside the tracked tree; the orchestrator hands that text to the
plugin's critic as the lens brief. Outside
a round the same agent may be used as a pre-check on a single text; a
pre-check is not a review round and records nothing.
