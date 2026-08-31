# Interactive protocol (#61): the integration surface as of 2026-08-31

- **Date:** 2026-08-31 (from `date`).
- **Status:** groundwork research for parked task #61 ("Interactive protocol
  (v0.1): the agent surfaces work that has no home and puts the choice to the
  owner"). No design decision is taken here; #61 stays parked. Recorded so the
  session's findings survive until the task is picked up.
- **Provenance:** every `file:line` below was verified against the working
  tree on 2026-08-31. Line numbers drift; anchor on the quoted symbol or
  heading and re-locate before relying on them.

## 1. Why this was researched now

The owner asked whether selftracked could be integrated into a consumer
project "as a skill that intercepts conversational intent" — e.g. a user
writes, in prose, "let's park this to the backlog", and the tracker records
it through the proper verb. The answer split into two halves: the delivery
mechanism already exists, and the interception contract is exactly the gap
#61 owns. This document records both halves with citations, so the future
#61 session starts from evidence instead of re-deriving it.

## 2. The delivery mechanism already exists

Integration into a consumer repository is already skill-shaped, installed
once by the `init` verb:

- `init` is a registered CLI verb (`internal/scaffold/verb.go:16`). Its
  static file set (`internal/scaffold/scaffold.go:60-72`) installs, among
  others, `.claude/skills/selftracked/SKILL.md`, `.claude/rules/selftracked.md`
  and `.claude/settings.json` into the adopting repo.
- The spec's integration layer is §11 (`docs/v0-spec.md:3391`), in three
  parts: the SessionStart hook + `prime` contract (§11.1,
  `docs/v0-spec.md:3393`) that puts tracker state into the agent's context at
  session start; the rule (§11.2, `docs/v0-spec.md:3676`) that confines state
  changes to verbs; and the skill (§11.3, `docs/v0-spec.md:3700`) that
  describes the working loop.
- ADR 0002 (`docs/decisions/0002-the-governance-apparatus-is-the-method-not-the-product.md`)
  fixes that what `init` installs is byte-identical to this repo's own live
  copies (gated by `scripts/check-installed-copies.sh`), and that the
  development-process apparatus is deliberately not part of that scaffold.

So "package selftracked as a deeply integrated skill" is not a new
direction: it is the shipped v0 design. What is not shipped is the
*conversational interception* contract.

## 3. The gap #61 owns, precisely

§11.3 mechanizes exactly one classification case: the `no-workable-story`
notice (`docs/v0-spec.md:3727`). Everything else — recognizing that an
owner's prose utterance ("park this", "put it in the backlog", "we should
look at X someday") is a tracker event, choosing story-vs-task, and issuing
the verb — is, in the spec's own words at the same anchor, "the agent's own
judgement, unenforced", pending the v0.1 interactive protocol. There is no
NLU layer, no utterance→verb mapping table, and no enforcement that a parked
intention actually reaches `create`/`park`.

#61's park reason (PO ruling of 2026-07-25, recorded on the task) is that
this protocol is v0.1 scope; its v0 half shipped as #66. Prerequisites named
in the task's note (#55, #58, #59) have since landed; the remaining scope is
the enforcement half.

## 4. Candidate shapes for the protocol (to evaluate when unparked)

Collected here as a starting option space, not a proposal. Each would travel
the amendment flow (plan §2) since §11.3 is spec text.

1. **Skill-text strengthening (no new machinery).** Extend the installed
   skill with an explicit utterance-class table: which prose shapes are
   tracker events, and the exact verb recipe for each ("defer/park language →
   `create` + `park` immediately, not at session end"). Cheapest; stays
   convention-backed; enforcement remains nil.
2. **Hook-side detection.** A consumer-side Claude Code hook (e.g. on prompt
   submission) that flags backlog-shaped utterances and reminds the agent of
   the recipe — deterministic nudge, still not enforcement, and adds a hook
   surface `init` would have to own and version.
3. **Notice-channel extension (the direction #61's title already points).**
   Grow the machine half: more `prime`-style notices that surface homeless or
   unrecorded work and put a closed choice to the owner, mirroring how
   `no-workable-story` already works (§11.1, `docs/v0-spec.md:3434` shows a
   notice consumed by the skill's loop). Enforcement lives in the binary,
   vocabulary stays out of it.
4. **MCP wrapper.** Deferred to v0.1+ by D5
   (`docs/research/2026-07-18-design-forks-evidence.md:61`): a thin wrapper
   over stable verbs, rejected for v0 on churn and token-cost evidence. An
   MCP tool surface would make verb invocation more discoverable to the
   agent, but D5's reasoning still applies and is not re-litigated here.

## 5. What this research does not decide

No option above is selected; no spec change is proposed. The single recorded
conclusion is factual: the integration *transport* is done (v0, §11 + `init`
scaffold), and #61's remaining scope is the *contract* for turning
conversational intent into verb calls — options 1–4 are the field to
evaluate when the owner unparks it.
