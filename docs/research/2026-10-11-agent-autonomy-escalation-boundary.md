# Agent autonomy and the escalation boundary: what outside practice says

Date: 2026-10-11.

This document answers one question: which decisions does outside practice (vendor documentation, research papers, human-organisation analogues) say an autonomous AI work agent should take on its own, and where does it put the boundary of escalation to a human? It collects criteria used to draw the boundary, how an unclear case is handled, and how delegated authority is kept from growing. It gathers evidence only and does not judge any local rule text. Quotes are verbatim from the fetched page unless marked "(search summary)", which means the page itself was not read and the wording is a secondary paraphrase. Each finding states what kind of source it is.

## 1. Answer

- Reversibility and consequence severity are the most widely used criteria. The human-organisation analogue (F1) and the vendor and research material (F3, F4, F6, F7) converge on them: irreversible or high-consequence steps go to a human, reversible ones are taken by the agent.
- Blast radius, meaning how far the effect reaches beyond the task, is the second criterion. It appears as "escalates beyond your request" and "unrecognized infrastructure" (F3), and as criticality plus contextuality (F6).
- Uncertainty is a third, separate trigger: the agent asks when it does not know what the principal wants (F2, F5, F8), and escalates after repeated failure (F7).
- Explicit principal authorization is the pivot. Actions the agent picks on its own count as unauthorized until the principal says otherwise, and a vague request does not authorize a bulk or destructive act (F3).
- The practical vendor boundary is a deny-by-default list of named action classes, not a principle: production deploys, force push, external publication, data leaving trusted locations, credential use (F3).
- For "unclear which side", every source that addresses it chooses the conservative side: block, pause or ask (F3 "err on the side of blocking", F5 "raising concerns, seeking clarification, or declining to proceed", F8 "wait for approval when unsure"). One source warns of the opposite cost: heavyweight process applied to reversible decisions (F1).
- Delegated authority is kept from growing by design, not by exhortation: least privilege, autonomy that "should not be static", re-certification and just-in-time grants (F6, F11). No source gives a proven interval; the periodic-review claims come from vendor blogs.
- Observed practice shows authority does grow through habit: users auto-approve more with experience, and approval prompts are approved 93% of the time, so blanket per-action approval loses its protective value (F2, F3).
- Oversight is framed as the ability to intervene, not approval of every action (F2). Every source assumes the boundary is set per risk class and revised with evidence.

## 2. Findings

### F1. One-way and two-way doors (Amazon, 2015 shareholder letter)

Source: Amazon 2015 shareholder letter, exhibit 99.1, https://www.sec.gov/Archives/edgar/data/1018724/000119312516530910/d168744dex991.htm. Kind: corporate practitioner statement, opinion backed by operating history, not peer reviewed.

- "Some decisions are consequential and irreversible or nearly irreversible – one-way doors –" and "these decisions must be made methodically, carefully, slowly, with great deliberation and consultation."
- "But most decisions aren't like that – they are changeable, reversible – they're two-way doors."
- "Type 2 decisions can and should be made quickly by high judgment individuals or small groups."
- Criterion: reversibility, paired with consequence. The failure mode named is over-escalation (search summary of the same letter: large organisations apply the heavy Type 1 process to Type 2 decisions, producing slowness and less experimentation).
- Related: the 2016 letter, https://www.sec.gov/Archives/edgar/data/1018724/000119312517120198/d373368dex991.htm: "most decisions should probably be made with somewhere around 70% of the information you wish you had. If you wait for 90%, in most cases, you're probably being slow." This sets a tolerance for incomplete information on reversible decisions. It does not address irreversible ones.
- Holds under: human organisations with a small number of high-judgment deciders; the letter gives no procedure for classifying a borderline case.

### F2. Anthropic, measuring agent autonomy in practice (2026)

Source: https://www.anthropic.com/research/measuring-agent-autonomy. Kind: vendor empirical analysis of its own usage data.

- "effective oversight doesn't require approving every action but being in a position to intervene when it matters."
- "Claude is an active participant too, stopping to ask for clarification when it's unsure how to proceed."
- "only 0.8% of actions appear to be irreversible (such as sending an email to a customer)."
- "Newer users (<50 sessions) employ full auto-approve roughly 20% of the time"; the page reports this rising above 40% of sessions by 750 sessions (paraphrase of the page's figure).
- Search summary only: average human interventions per session fell from 5.4 to 3.3 over four months while experienced users interrupted more often.
- Criteria: irreversibility (measured as a share of actions), uncertainty (agent-initiated question). Holds under: Claude Code and API usage logs; descriptive, not a normative policy.

### F3. Claude Code permission modes and auto mode classifier

Sources: https://code.claude.com/docs/en/permission-modes and https://www.anthropic.com/engineering/claude-code-auto-mode. Kind: vendor product documentation and engineering post.

- "A separate classifier model reviews actions before they run, blocking anything that escalates beyond your request, targets unrecognized infrastructure, or appears driven by hostile content Claude read."
- "Auto mode reduces permission prompts but does not guarantee safety. Use it for tasks where you trust the general direction, not as a replacement for review on sensitive operations."
- Default-blocked classes listed on the page include: "Production deploys and migrations", "Force push", "Toggling, ramping, or deleting a production feature flag", sending data outside trusted locations, and "Pushing secrets or personal or entrusted data to a repository known to be public".
- "The classifier trusts your working directory and the remotes that were configured for it when the session started." Everything else is treated as external until configured.
- Authorization rule: "Name the action and its specifics: your message has to name the action and the specific thing that makes it dangerous, such as the branch of a force push. Naming the verb alone clears nothing."
- Engineering post: actions the agent chooses on its own count as "unauthorized until the user says otherwise"; Stage 1 is told to "err on the side of blocking"; the main classifier miss is whether a consent signal covers "the blast radius of the action". A vague cleanup request does not permit a bulk deletion.
- Fatigue figure: "Claude Code users approve 93% of permission prompts." Also: "The 17% false-negative rate on real overeager actions is the honest number."
- Non-interactive runs: "When repeated blocks reach a threshold, the action doesn't run and Claude keeps working. Claude Code doesn't stop the run."
- Criteria: scope of the user's request, blast radius, irreversibility, trust boundary of infrastructure. Unclear case: block. Holds under: a research-preview classifier with a published error rate; boundary encoded as enumerated action classes plus an extensible trusted-infrastructure list.

### F4. Anthropic, building effective agents

Source: https://www.anthropic.com/engineering/building-effective-agents. Kind: vendor engineering guidance.

- "Agents can then pause for human feedback at checkpoints or when encountering blockers."
- "The autonomous nature of agents means higher costs, and the potential for compounding errors."
- "Agents' autonomy makes them ideal for scaling tasks in trusted environments."
- "We recommend extensive testing in sandboxed environments, along with the appropriate guardrails."
- Criteria: trust in the environment, cost, error compounding. Two escalation triggers: fixed checkpoints and blockers. No numeric thresholds.

### F5. Anthropic, trustworthy agents framework

Source: https://www.anthropic.com/research/trustworthy-agents (fetched via the tool; the older URL /news/our-framework-for-developing-safe-and-trustworthy-agents returned 404 to the fetcher). Kind: vendor policy statement.

- "humans still need to retain meaningful control over how they work."
- Users can "configure permissions (e.g., always allow, needs approval, block)" per action; a harness can enforce "never submit expenses without user confirmation."
- The cited constitution favors "raising concerns, seeking clarification, or declining to proceed" over acting on assumptions; an agent needs to know "when to stop and ask for clarification when it's uncertain".
- Criteria: per-action risk tier set by the principal (three states), uncertainty about intent. Unclear case: ask or decline.

### F6. DeepMind, "Intelligent AI Delegation"

Source: https://arxiv.org/html/2602.11865 (arXiv 2602.11865, February 2026). Kind: research paper, preprint, conceptual framework without experiments on this question.

- Delegation is "a sequence of decisions involving task allocation, that also incorporates transfer of authority", with responsibility and accountability.
- Task axes: criticality ("The measure of the task's importance and the severity of consequences associated with failure"), reversibility ("Irreversible tasks that produce side effects in the real world"), uncertainty ("The level of ambiguity regarding the environment, inputs, or the probability of successful outcome"), contextuality ("High-context tasks introduce larger privacy surface areas").
- "Tasks with high criticality and low reversibility may require further structured permissions and tiered approvals."
- "failures in irreversible, high-criticality tasks must trigger immediate termination or human escalation."
- Authority growth: "This level of autonomy should not be static"; agents should be "dynamically adjusting its standing based on the task criticality"; the aim is "not to grant AI agents limitless autonomy, but rather just the right level of autonomy"; "a delegatee agent should never be granted more permissions than are strictly necessary to complete its task."
- Trust calibration: "where the level of trust placed in a delegatee is aligned with their true underlying capabilities". Also "a range of instructions that are executed without critical deliberation or moral scrutiny" (zone of indifference), and a de-skilling warning: "The immediate efficiency gains achieved through delegation may come at the cost of gradual skill degradation."
- Holds under: framework-level claims; the closing 10K characters of the page were not read.

### F7. OpenAI, practical guide to building agents (not read directly)

Source: https://cdn.openai.com/business-guides-and-resources/a-practical-guide-to-building-agents.pdf. The PDF was binary to the fetcher, so this finding rests only on search summaries of it (search summary). Kind: vendor guidance, wording unverified.

- Escalate when the agent exceeds predefined failure thresholds (for example, repeated failure to understand intent).
- Sensitive, irreversible or high-stakes actions (cancelling orders, large refunds, payments) trigger human oversight until reliability is established; tools get a low, medium or high risk rating that drives checks.
- Criteria: risk rating per tool, repeated failure, irreversibility. The "until reliability is established" clause is the only authority-growth rule found here and is unverified.

### F8. Cognition, Devin planning and confidence

Sources: https://cognition.ai/blog/devin-2-1 and https://docs.devin.ai/work-with-devin/interactive-planning (search summaries; pages not opened). Kind: vendor product documentation.

- Devin reports a confidence level; when not green it "will ask clarifying questions". Reported figure: green confidence gave twice the likelihood of a merged PR compared with red (search summary).
- Devin 2.1: it waits for user approval when it is unsure about its plan, otherwise proceeds and accepts asynchronous feedback; the earlier timed auto-proceed setting is being deprecated.
- Criterion: self-reported uncertainty, with the plan as the checkpoint. Unclear case: wait for approval.

### F9. LangGraph interrupts

Source: https://docs.langchain.com/oss/python/langgraph/interrupts. Kind: framework documentation, a mechanism and not a policy.

- "Interrupts allow you to pause graph execution at specific points and wait for external input before continuing."
- "One of the most common uses of interrupts is to pause before a critical action and ask for approval" (the page names API calls, database changes and financial transactions).
- The framework supplies the gate; what counts as critical is left to the builder. Practical caveat from the page: operations before an interrupt must be idempotent, because the node re-runs on resume.

### F10. Levels of autonomy for AI agents

Source: https://arxiv.org/abs/2506.12469 (University of Washington preprint, June 2025). Kind: research paper, conceptual.

- "We argue that an agent's level of autonomy can be treated as a deliberate design decision, separate from its capability and operational environment."
- Five levels named for the user's role: "operator, collaborator, consultant, approver, and observer". The approver level involves the user only in risky or pre-specified scenarios (search summary of the paper body).
- Proposes "AI autonomy certificates ... to govern agent behavior in single- and multi-agent systems", a written, reviewable grant of autonomy. Details of certificates were not read.

### F11. Permission drift and re-certification (security practice)

Sources: https://sonraisecurity.com/blog/how-ai-agents-accumulate-permissions-over-time-and-the-associated-security-risks/, https://nhimg.org/glossary/agent-privilege-drift/, https://gravitee.io/corpus/gen-1904/identity-and-access-management/access-certification-and-recertification-for-ai-agent-identities.html (all search summaries). Kind: vendor blogs with commercial interest; weakest evidence in this report.

- Drift accumulates from "stale tool permissions, inherited service account rights, over-broad API scopes" and test workflows never cleaned up.
- Recommended controls: continuous or periodic access certification where owners "explicitly review and approve" permissions; just-in-time access with the exposure window "minutes, not indefinite".
- A delegation loophole is warned of: an agent denied an API can reach it by delegating to another agent with broader permissions.

### F12. Mission command and commander's intent

Source: https://www.army.mil/article/215297/mission_command_requires_sharp_commanders_intent and search summaries of Army doctrine (ADP 6-0). Kind: military doctrine, professional opinion.

- Doctrine definition (search summary): authority exercised "through mission orders to enable disciplined initiative within the commander's intent"; principles include mutual trust, shared understanding, clear intent, disciplined initiative, mission orders and prudent (risk acceptance).
- Page: intent has "an identified task, purpose, critical factors, and vision of the end state"; initiative is bounded: "within prescribed parameters and guidance", and "some situations require directive leadership through command and control".
- Criterion: who holds the knowledge at the point of action, with a stated purpose that lets the subordinate decide what the order did not foresee. Gives no explicit tie-break for an unclear case.
- Doctrine versions disagree on the number of principles (six versus seven); not resolved here.

### F13. RAPID decision roles

Source: https://thinkinsights.net/strategy/rapid-decision-framework and other summaries of the 2006 HBR article "Who Has the D?" (search summaries). Kind: consulting practice, not peer reviewed.

- Roles: Recommend, Agree (a narrow veto "on predefined grounds such as legal, risk, or brand"), Perform, Input, Decide (a single decision-maker).
- Criterion: decision rights are assigned per decision by role, with a bounded veto and exactly one decider. No threshold or escalation detail was found; those would need the primary book.

### F14. Fully autonomous agents argument

Source: https://arxiv.org/abs/2502.02649. Kind: research position paper.

- "This paper argues that fully autonomous AI agents should not be developed." and "The more control a user cedes to an AI agent, the more risks to people arise."
- Supports a ceiling on delegation, not a method for placing the line.

## 3. Implications for a delegation rule

1. Classify by consequence of being wrong, with reversibility as the lead test and blast radius beyond the task as the second (F1, F3, F6). State both in the rule as questions an agent can answer from the situation.
2. Name the classes that are always the principal's, as concrete action classes (production changes, force push, external publication, data leaving the trusted boundary, credential use), not only as a principle (F3). Vendor practice shows the enumerated list is what works in operation.
3. Treat "unclear which side" as the principal's, but make the cost of asking small: ask once, in plain words, with options (F3, F5, F8). F1 warns that escalating reversible work is itself a failure, so the default must be tied to the unclear case and not extended to every case.
4. Make authorization explicit and specific: a general request does not cover a destructive or wide-reaching act; the grant must name the action and what is risky about it (F3).
5. Separate two escalation triggers in the rule: a standing class (known in advance, regardless of output) and a dynamic one (the agent's own uncertainty or repeated failure) (F2, F4, F7, F8).
6. Keep grants from growing silently: write each grant down with its scope, apply least privilege, and re-open it when the evidence changes (F6, F10, F11). Experience raises auto-approval, so growth by habit is the observed default, not a hypothetical (F2, F3).
7. Do not rely on per-action approval as the only control; a 93% approval rate means the human check degrades (F3). Prefer checkpoints at plans and at the named classes, with the ability to intervene (F2, F4, F8).
8. Where the agent holds knowledge the principal lacks, state the purpose behind the boundary so the agent can handle what the rule did not foresee (F12), and keep the exceptions list short (F13: one decider, narrow veto).
9. Treat capability evidence as the basis for widening a grant, not elapsed time or convenience (F6 trust calibration; F7 "until reliability is established", unverified).

## 4. Not checked

- OpenAI's guide (F7), Devin's pages (F8), Army doctrine ADP 6-0 text (F12), RAPID primary sources (F13) and the permission-drift blogs (F11) were not read in full; they rest on search summaries.
- The Codex approvals documentation (approval policy and sandbox modes) was not reached: the fetched page only pointed to a further page. GitHub Copilot agent docs were not searched.
- The last 10K characters of the DeepMind paper (F6) and the body of the autonomy-levels paper (F10) were not read.
- No source was found that gives a quantitative method for classifying a borderline decision, an empirical comparison of boundary designs, or a measured effect of re-certification intervals.
- The Amazon letter is a corporate opinion; no independent evidence was sought that the reversibility test improves outcomes.
- Search results are US-only; non-English and non-vendor academic literature on human-agent teaming was not searched.
