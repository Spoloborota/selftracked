# Human oversight of autonomous agents: prompt fatigue, how to ask, how to report self-taken decisions

Date: 2026-10-11.

This document answers one question: what outside evidence exists on (1) how the volume of approval prompts and alerts degrades the quality of human approval, (2) which decisions an agent should put to a human and in what form (one at a time versus batched, wording, recommendation), and (3) what makes a decision that an agent took by itself auditable and reversible afterwards without asking the human each time. It gathers evidence only; it does not judge any particular rule text. Quotes marked "(fetched)" were returned by a direct page fetch of the cited URL; quotes marked "(search snippet)" come from a search-result summary and were not re-read on the primary page.

## 1. Answer

- Prompt volume degrades approval quality in practice: a vendor of an agent reports that users accept 93% of manual permission prompts (finding 1); this is a telemetry figure, not a controlled study.
- Habituation is documented outside agents too: browser warnings (25M impressions) and on-call paging show that frequent, often-false prompts get skimmed or clicked through (findings 3, 4); clinical alert overrides are very high but the causal role of volume is contested (finding 5).
- The consistent remedy across sources is to cut the number of prompts by changing what is gated, not to ask more carefully: sandboxing cut prompts by 84%; pages must be actionable and non-rote; routine items should be automated (findings 2, 4, 6).
- Experienced agent users move from approving each action to monitoring and interrupting; the agent stops to ask more on complex tasks than humans interrupt it (finding 6).
- Humans do not reliably catch errors in automation even when expert and instructed; complacency and automation bias are durable (finding 7). A rubber-stamped approval is therefore weak evidence of a checked decision.
- Reversibility is the best-evidenced triage criterion: one-way (hard to reverse) decisions get slow consultation, two-way decisions are made fast by the person closest to them (finding 8).
- Evidence for one-at-a-time versus batched questions is indirect: batching notifications three times a day improved attention and mood in an RCT (n = 237), but no study of batched approval questions to a supervisor was found; "choice overload" from many options is, on average, near zero in a meta-analysis (findings 9, 10).
- Deciding when to ask is a studied sub-problem: ask-selectively methods roughly double the gain of random clarification at a 10% question budget, and an expected-value test (act only if expected value exceeds inaction, weigh the cost of bothering) is the classic framing (findings 11, 12).
- For after-the-fact audit, the best-established practice is the short decision record with an explicit status and a "superseded" link, keeping the old record rather than deleting it; delegation scales name the "decide, then inform" and "decide, then justify on request" levels explicitly (findings 13, 14).
- Not found: any measured study of how humans audit batches of agent self-decisions, so the "one line per ruling in the next report" design rests on analogy, not direct evidence.

## 2. Findings

### Finding 1. Agent permission prompts are accepted 93% of the time

- Source: Anthropic Engineering, "Claude Code auto mode", https://anthropic.com/engineering/claude-code-auto-mode (fetched).
- Quote: "Over time that leads to approval fatigue, where people stop paying close attention to what they're approving."
- Quote: "Manual prompts sit in the middle, and in practice users accept 93% of them anyway."
- Quote: "If a session accumulates 3 consecutive denials or 20 total, we stop the model and escalate to the human."
- Conditions: vendor engineering blog, not peer reviewed; the sample behind 93% is not stated on the page. One secondary article cited 97% instead; the primary page says 93%. The page also describes a design where a classifier handles routine actions and the human is called only on repeated blocks.

### Finding 2. Sandboxing cuts permission prompts by 84%

- Source: Anthropic Engineering, "Making Claude Code more secure and autonomous with sandboxing", https://www.anthropic.com/engineering/claude-code-sandboxing (fetched).
- Quote: "In our internal usage, we've found that sandboxing safely reduces permission prompts by 84%."
- Quote: "Constantly clicking "approve" slows down development cycles and can lead to 'approval fatigue'..." (truncated by the fetch tool).
- Conditions: vendor internal usage, no sample size, not peer reviewed. Relevant point: the prompt volume was reduced by moving the boundary (what is pre-authorised), not by asking better.

### Finding 3. Browser security warnings: click-through varies 10% to 70% by warning design

- Source: Akhawe and Felt, "Alice in Warningland: A Large-Scale Field Study of Browser Security Warning Effectiveness", USENIX Security 2013, https://www.usenix.org/conference/usenixsecurity13/technical-sessions/presentation/akhawe (fetched).
- Quote: "We used Mozilla Firefox and Google Chrome's in-browser telemetry to observe over 25 million warning impressions in situ."
- Quote: "In contrast to the other warnings, users continued through 70.2% of Google Chrome's SSL warnings."
- Quote: "users continued through a tenth of Mozilla Firefox's malware and phishing warnings" (fetched; the other warning types ranged up to a third).
- Conditions: peer-reviewed field telemetry, millions of impressions, opt-in telemetry users. The authors argue warning design changes behaviour; secondary coverage (search snippet) reports they could not determine whether habituation explains the 70.2% outlier.

### Finding 4. On-call paging: frequent pages make people skim or ignore, and good pages are actionable and non-rote

- Source: Google, "Site Reliability Engineering" book, chapter "Monitoring Distributed Systems", https://sre.google/sre-book/monitoring-distributed-systems/ (fetched).
- Quote: "When pages occur too frequently, employees second-guess, skim, or even ignore incoming alerts."
- Quote: "Every page should be actionable."
- Quote: "Every page response should require intelligence."
- Quote: "Pages with rote, algorithmic responses should be a red flag."
- Quote: "if such resolution isn't possible, the alert response deserves to be fully automated."
- Conditions: practitioner book from one company, not a controlled study; the strongest primary statement of "interrupt a human only for what needs judgment, automate the rest".

### Finding 5. Clinical decision-support alerts: very high override rates, causal role of volume contested

- Source A: study of outpatient medication-order alerts, JAMIA (PMC4187095; page blocked on fetch), https://pmc.ncbi.nlm.nih.gov/articles/PMC4187095 (search snippet).
- Figure: 157,483 alerts on 2,004,069 orders; 82,889 (52.6%) overridden; "An average of 53% of overrides were classified as appropriate, with appropriateness varying by alert type from 12% for renal recommendations to 92% for patient allergies." (snippet wording).
- Source B: inpatient alert study, JAMIA 2017, one 793-bed hospital: "Almost three-quarters of alerts were overridden, and 40% of the overrides were not appropriate." (search snippet; primary page not retrieved).
- Source C: four-day study of drug-interaction alerts, https://www.pubmed.ncbi.nlm.nih.gov/24166725/ (search snippet): 461 physicians, 2,455 visible alerts, 2,280 (93%) overridden; alerts per physician "was not significantly correlated with override rate", so the authors concluded alert fatigue does not seem to contribute.
- Conditions: single-institution observational studies; appropriateness judged by the authors' own criteria. Takeaway: a high override rate shows low alert precision; whether volume causes worse judgement is not settled by these data. Alert types with high appropriateness (allergy) differ from low (renal), so precision per class matters.

### Finding 6. Experienced agent users shift from per-action approval to monitoring

- Source: Anthropic Research, "Measuring agent autonomy", https://www.anthropic.com/research/measuring-agent-autonomy (fetched).
- Quote: "by 750 sessions, this increases to over 40% of sessions." (share of sessions with full auto-approve, versus roughly one in five for users under 50 sessions).
- Quote: "Experienced users interrupt Claude more often, not less."
- Quote: "On the most complex tasks, Claude Code stops to ask for clarification more than twice as often as humans interrupt it."
- Quote: "effective oversight doesn't require approving every action but being in a position to intervene when it matters."
- Conditions: vendor-published usage analysis of one product; the authors caution the agent may sometimes ask unnecessary questions.

### Finding 7. Humans under automation: complacency and automation bias do not go away with expertise or instruction

- Source: Parasuraman and Manzey, "Complacency and Bias in Human Use of Automation: An Attentional Integration", Human Factors 52(3), 2010, https://depositonce.tu-berlin.de/items/0c787d91-6021-480b-a333-009e0d1d0092/full (fetched abstract).
- Quote: "Automation complacency is found in both naive and expert participants and cannot be overcome with simple practice."
- Quote: "Automation bias results in making both omission and commission errors when decision aids are imperfect."
- Quote: "Automation bias occurs in both naive and expert participants, cannot be prevented by training or instructions."
- Conditions: peer-reviewed review of many empirical studies (aviation, process control, decision aids), mostly under multi-task load.

### Finding 8. Reversibility as the triage criterion: one-way versus two-way doors

- Source: Amazon 2015 shareholder letter, https://www.sec.gov/Archives/edgar/data/1018724/000119312516530910/d168744dex991.htm (fetched; note the letter is the 2015 letter filed in 2016).
- Quote: "Some decisions are consequential and irreversible or nearly irreversible – one-way doors –"
- Quote: "these decisions must be made methodically, carefully, slowly, with great deliberation and consultation."
- Quote: "But most decisions aren't like that – they are changeable, reversible – they're two-way doors."
- Quote: "Type 2 decisions can and should be made quickly by high judgment individuals or small groups."
- Conditions: executive essay, no empirical test. The often-cited "70% of information" line is not in this letter (checked); it is attributed to a later letter and was not verified here.

### Finding 9. Batching notifications: randomized field experiment

- Source: Fitz et al., "Batching smartphone notifications can improve well-being", Computers in Human Behavior, 2019 (DOI 10.1016/j.chb.2019.07.016), https://scholars.duke.edu/publication/1402953 (fetched abstract).
- Quote: "conducted a randomized field experiment (n = 237)."
- Quote: "randomly assigned to treatment groups to either receive notifications as usual, batched, or never."
- Quote: batched (three times a day) participants "felt more attentive, productive, in a better mood" than the control group; the no-notification group had "higher levels of anxiety and 'fear of missing out' (FoMO)."
- Conditions: peer-reviewed, smartphone notifications of general users, wellbeing outcomes, no measure of decision quality. Indirect evidence only: it supports batching interruptions on a schedule, and shows that removing all notifications has its own cost (anxiety about missing something), which parallels an agent that never reports.

### Finding 10. Choice overload: many options hurt on average little; moderators matter

- Source: Scheibehenne, Greifeneder and Todd, "Can there ever be too many options? A meta-analytic review of choice overload", Journal of Consumer Research 2010, https://edoc.unibas.ch/48789 (fetched abstract).
- Quote: "a mean effect size of virtually zero" across 50 experiments, 63 conditions, 5,036 participants (the page states these figures); "several potentially important preconditions for choice overload" but no sufficient conditions.
- Corroborating, search snippet: the original jam study (Iyengar and Lepper 2000) found 30% bought with 6 jams versus 3% with 24; replications were mixed. Secondary summaries add that overload is stronger when options are hard to compare, stakes are high and the chooser lacks expertise.
- Conditions: consumer-choice experiments, not supervisory approvals. Takeaway: a short option list is not proven necessary, but the conditions listed (hard to compare, high stakes, non-expert) describe exactly an owner reading unfamiliar technical forks.

### Finding 11. Deciding when to ask: selective clarification outperforms random

- Source: arXiv 2311.09469, "Clarify When Necessary: Resolving Ambiguity Through Interaction with LMs", https://arxiv.org/abs/2311.09469 (fetched abstract).
- Quote: "proposing a task-agnostic framework for resolving ambiguity by asking users clarifying questions."
- Quote: "our system is able to double the performance gains over randomly selecting examples to clarify" when limited to asking on 10% of examples.
- Conditions: preprint, three NLP benchmarks, simulated users; a question budget is an explicit design parameter. Search snippets add that other work finds models rarely ask when they should (arXiv 2410.13788) and that asking unnecessarily is a failure too.

### Finding 12. Mixed initiative: act only when expected value beats inaction; weigh the cost of bothering

- Source: Horvitz, "Principles of Mixed-Initiative User Interfaces", CHI 1999, https://www.microsoft.com/en-us/research/publication/principles-mixed-initiative-user-interfaces/ and https://www.erichorvitz.com/chi99horvitz.pdf. The PDF could not be read by the fetch tool, so the following is from search snippets only: autonomous actions should be taken only when an agent believes they have greater expected value than inaction for the user; the designer should consider "costs of bothering user needlessly" (lecture-notes paraphrase).
- Conditions: peer-reviewed position paper with a worked prototype; exact wording unverified.

### Finding 13. Decision records: short, status-bearing, never deleted, superseded by link

- Source: Michael Nygard, "Documenting Architecture Decisions", https://www.cognitect.com/blog/2011/11/15/documenting-architecture-decisions (fetched).
- Quote: "A decision may be "proposed" if the project stakeholders haven't agreed with it yet, or "accepted" once it is agreed."
- Quote: "If a decision is reversed, we will keep the old one around, but mark it as superseded."
- Quote: "All consequences should be listed here, not just the "positive" ones."
- Quote: "The whole document should be one or two pages long." and "We will use a format with just a few parts, so each document is easy to digest."
- Conditions: practitioner essay, widely adopted; no measurement of audit effectiveness. UK government guidance (search snippet, https://gds-way.digital.cabinet-office.gov.uk/standards/architecture-decisions.html) places "Status: superseded" directly under the heading and links the replacement.

### Finding 14. Delegation scales separate "decide then inform" from "decide, justify on request"

- Source: Management 3.0, "Seven levels of delegation", https://management30.com/empower-teams/delegation-empowerment/ (search snippet; page not fetched).
- Levels as summarised: Tell (decides alone and informs), Sell, Consult, Agree, Advise, Inquire ("lets his colleagues make the initial decision while offering them the option to convince him of the merits of their decision in a second step"), Delegate ("without even wanting to be informed of the details").
- Conditions: practitioner framework, no empirical validation; useful as a vocabulary: the rule under revision sits near Inquire (decide, record, report, reversible on challenge).

### Finding 15. Approval policy as a separate layer from the technical boundary

- Source: OpenAI Codex docs, "Agent approvals and security", https://learn.chatgpt.com/docs/agent-approvals-security (fetched; redirected from developers.openai.com).
- Quote: sandbox controls "What Codex can do technically (for example, where it can write and whether it can reach the network)."; approval policy controls "When Codex must ask you before it executes an action."
- Quote: the Auto preset lets Codex edit and run commands in the working directory "without asking" and asks before leaving the workspace or using the network; granular policies "keep selected approval categories interactive and automatically reject the others."
- Conditions: product documentation. Shows the same two-layer design as findings 1, 2: ask only at the boundary, and make the categories configurable.

## 3. Implications for a delegation rule

Each item is a design consideration drawn from the cited finding, not a verdict on any text.

1. Keep the owner's question count low and each question high-signal; an approval given on reflex is not evidence of review (findings 1, 3, 4, 7).
2. Define "ask" by a boundary, not by case-by-case discretion: pre-authorise a class of decisions and gate only at its edge, since moving the boundary removed 84% of prompts (findings 2, 15).
3. Triage by reversibility first: irreversible or costly-to-reverse forks go to the human, reversible ones are ruled by the session and reported (finding 8; it matches the rule's split of "costly to reverse" versus the rest).
4. Every question that does reach the human should be one the session cannot resolve by research: actionable, requiring judgment, not rote (finding 4), and an explicit question budget is a legitimate design parameter (finding 11).
5. Ask one item at a time but sequence by expected value; a batch is acceptable for notification-style information (a report) and is better than an unbounded stream, but there is no direct evidence on batched approvals, so treat "one at a time" as a hypothesis about decision quality, not a finding (findings 9, 10).
6. Give the human a recommendation and a short comparable option list for hard, high-stakes, non-expert choices, the conditions under which overload shows up (finding 10).
7. Do not rely on the human's per-ruling attention as the safety mechanism for self-taken decisions; make the audit a property of the record (status, consequences, supersede link) so a reversal is a cheap, explicit act (findings 7, 13).
8. Keep the old ruling when it is reversed and link the replacement; list negative consequences too, so the owner can audit what the session gave up (finding 13).
9. Make the "no news" channel non-silent: a total absence of reports raised anxiety in the notification study; a scheduled, bounded report is the analogue (findings 9, 14).
10. Escalate by pattern, not only by item: repeated blocks or repeated rulings in the same class are a signal to stop and involve the human (finding 1, the 3-consecutive/20-total rule).
11. Track the share of rulings the owner reverses or edits after the report; it is the only direct measure of whether the delegation boundary is in the right place (findings 6, 14).

## 4. Not checked

- Primary pages for the clinical alert studies (findings 5A to 5C) and the Management 3.0 levels (14) were not read; those entries rest on search-result summaries, including the figures quoted.
- Horvitz 1999 (finding 12): the PDF could not be parsed; the quoted principle is from snippets and should be verified against the paper.
- The Iyengar and Lepper jam study and the "hungry judge" parole study (Danziger et al., PNAS 2011, with a published re-analysis arguing the effect is overestimated) were seen only as search snippets and are not used for any implication.
- No controlled study of batched versus sequential approval questions to a human supervisor of an AI agent was found; none on how well humans audit a list of agent self-decisions or on the optimal length of such a report.
- Not searched: peer-reviewed agent-supervision studies beyond the vendor reports in findings 1, 2, 6; the "meaningful human control" and "human-in-the-loop" governance literature; Bainbridge, "Ironies of Automation"; RACI/RAPID decision-rights frameworks; "consent fatigue" in privacy research; the Felisberto et al. 2024 override meta-analysis (seen only through a vendor blog).
- The 93% versus 97% discrepancy between the primary page and one secondary article was not resolved beyond preferring the primary page.
