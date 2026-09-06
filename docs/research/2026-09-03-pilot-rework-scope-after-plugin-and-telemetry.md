# pilot-rework S4–S7 after plugin-distribution and telemetry

Date: 2026-09-03 (`date -u` → `Thu Sep  3 11:07:45 UTC 2026`). Repository HEAD
at writing: `87c16c01142c849c89e453f4a53830cfa1ab6bbf`. Spec status at writing:
`docs/v0-spec.md:13`, "DRAFT, revision 3.130 — for owner review."

Method: read-only session. Every task fact below came from `./bin/selftracked
show N` / `epic show <slug>` (read verbs); every code/spec/doc fact came from
`grep -n` or `Read` run in this session; every story DoD quote came from a
`grep` over the tracked `.selftracked/dump.sql` (a read of the tracked file,
not a `sqlite3` query). No `git` mutation, no `sqlite3` against
`.selftracked/db.sqlite`, no file written other than this one.

## 1. What the plugin-era design fixes as given

These rulings are stated in `openspec/changes/the-tracker-arrives-as-a-plugin/
proposal.md` (status: **draft — not accepted**, `proposal.md:29`) and its
grounding research; they bind pilot-rework's remaining stories to the extent
the proposal is ratified, and shape the scoping recommendations below even
while it is not.

- **One binary, `strk`; no alias, no backward compatibility.** `selftracked`
  stays the project/module/directory/plugin name only.
  `proposal.md:102-108` (owner rulings), `proposal.md:129-140` (delta 1);
  echoed as an owner ruling in `docs/research/2026-09-03-plugin-install-
  stages-and-rulings.md:91`.
- **`init` is narrowed to writing inside `.selftracked/` only** — nothing
  lands in the adopter's root uninvited. `proposal.md:183-199` (delta 3);
  Stage 2 in `docs/research/2026-09-03-plugin-install-stages-and-
  rulings.md:33-34`.
- **`PROMPT.md`, `AGENTS.md`, `.claude/rules/selftracked.md` and
  `.claude/skills/selftracked/SKILL.md` leave every adopting repository** and
  ship inside the plugin instead. `proposal.md:328-334` (delta 7 preamble);
  riders at `proposal.md:420-427` name the exact templates retired.
- **Adoption is a closed, interactive, 8-stage list (0 Detect … 7 Verify and
  record)**, conducted by the plugin's adoption skill through the harness's
  own question UI and editing tools, with **no adoption verb** — the binary
  contributes only `init`, `paths set`, `config` and `verify`'s install
  partition. `proposal.md:216-266` (delta 4); Stage model in
  `docs/research/2026-09-03-plugin-install-stages-and-rulings.md:12-60`;
  owner ruling ruling out `adopt detect/apply` verbs at
  `docs/research/2026-09-03-plugin-install-stages-and-rulings.md:94`.
- **The SessionStart hook emits plain text, never JSON** — the measured root
  cause of #233 (Claude Code parses valid-JSON hook stdout as its own
  hook-output protocol and drops unrecognized keys). `proposal.md:336-364`
  (delta 8); experiment cited at `proposal.md:60-70`.
- **`verify`'s install partition is the adoption's detection AND its closing
  gate** — stage 0 probes read-only, stage 8 requires `strk verify` green
  after every choice is recorded. `proposal.md:233-236` (stage 1, "Detect"),
  `proposal.md:256-260` (stage 8); named as the mechanism #232 needs but does
  not yet have in `docs/research/2026-09-03-verify-install-partition.md:117-
  134` (option gamma).
- **`config adopt.*` keys extend the closed configuration-key list** as the
  record of every stage-2–7 choice. `proposal.md:257` ("through `config` (the
  closed key set is the implementing story's to fix")); confirmed the key
  list is closed and does not yet include any `adopt.*` key by reading
  `internal/verb/dict.go:715-721` in this session (refusal message lists only
  `idle_days, prime_cap, production_globs`); round-4 fork ruling at
  `docs/research/2026-09-03-plugin-install-stages-and-rulings.md:98`
  ("extend the closed config key list with `adopt.*` keys in the plugin
  amendment").
- **Telemetry is a full structured journal, worked before plugin
  implementation, and is explicitly out of the plugin proposal's own
  scope.** Owner priority stated in `docs/research/2026-09-03-telemetry-
  epic-brief.md:4` ("this epic precedes the plugin-distribution
  implementation") and `proposal.md:453-454` ("Telemetry… a separate task
  (owner, 2026-09-03) and are not decided here"); journal design in
  `docs/research/2026-09-03-telemetry-two-tiers-and-rulings.md:33-39` (owner
  ruling: `log/slog`, `.selftracked/journal/` untracked, error/warn/info
  levels, one wide event per invocation).

## 2. Per-task disposition

| # | Title (short) | Plugin proposal says | Disposition |
|---|---|---|---|
| 230 | Preserve-path drops `permissions.deny`; PROMPT.md asserts it falsely | **Absorbed** (`proposal.md:471-476`) | DONE-by-absorption *at application*, not yet |
| 231 | `core.hooksPath` activation undocumented for a fresh clone | **Absorbed in part, residue named** (`proposal.md:477-485`) | Still a live fork (residue) |
| 232 | `verify` insensitive to install completeness | **Depended upon, not decided** (`proposal.md:486-493`) | Re-scoped, narrowed to one shape |
| 233 | SessionStart hook masks failure; headless delivery unproven | **Absorbed for shape, left open for the rest** (`proposal.md:494-499`) | Re-scoped; residue moved to #257 |
| 234 | Redesign `init` as a staged install | **Absorbed; this is its design** (`proposal.md:500-506`) | DONE-by-absorption, pending ratification |
| 235 | Extend the path-class taxonomy | **Left, depended upon for content only** (`proposal.md:507-511`) | Unchanged — still owed |
| 245 | Sandbox confidentiality guard is stale | Not mentioned anywhere in the proposal | Unchanged |
| 246 | Bounded failure-mode research | Not mentioned anywhere in the proposal | Research done; task not yet closed |

### #230 — preserve-path drops `permissions.deny`; PROMPT.md asserts it falsely

Today's note (`./bin/selftracked show 230`): triaged for S4, "options research
first: what init's preserve path drops, what the printed recipe and the
scaffolded PROMPT.md assert, candidate fixes." The pilot-rework research
(`docs/research/2026-09-03-install-recipe-and-activation-options.md:132-146`,
§1.5) found the fork **narrowed, not dissolved**: option B (`init`
JSON-merging into the adopter's `settings.json`) is foreclosed by
`docs/v0-spec.md:3432`'s own "writes into no adopter-owned file" posture; A
(extend the printed recipe to cover `permissions.deny` too, fix both
unconditional sentences) is forced over a full C (guide-only documentation of
the manual step) for the same amendment cost.

The plugin proposal calls #230 **absorbed**: "the deny entry becomes stage 6's
explicit merge rather than a silent casualty of the preserve path, and the
false assertion disappears with the scaffolded PROMPT.md itself"
(`proposal.md:472-476`). This is not quite option A revived — it is a third
shape the pre-plugin research never considered, because in the pre-plugin
world the only actor available to merge JSON is the binary (which the spec
forbids for adopter-owned files), whereas the plugin's stage 6 has the
**agent** do the merge, "question first, a diff second, a write third"
(`proposal.md:220-223`), which is exactly the class of operation the
`init`-writes-nothing posture was protecting against, not what it forbids —
the posture is about the *binary* not silently writing, not about the agent
never editing an adopter's file with the user's consent. So B was correctly
ruled foreclosed *for `init` itself*; it is not foreclosed for a
harness-mediated, asked, diffed edit, which is what stage 6 actually is.

**Disposition: DONE-by-absorption, but only *at application*.** The proposal
is still draft (`proposal.md:29`) and its own out-of-scope section states
"the stage set above is a scope addition and needs its implementation story
under a successor epic" (`proposal.md:447-449`) — plugin-distribution's own
criterion 3 forbids CLI code changing under that epic at all. So #230 cannot
be marked DONE by this research; it can be re-noted as "design absorbed by
`the-tracker-arrives-as-a-plugin`, awaiting that proposal's ratification and
implementation" and left OPEN, or the S4 scope can instead land the interim
scaffold-only fix (pilot-rework research's option A) now, since the current
scaffold-based `init` will keep being used by any adopter until the plugin
ships (see §4). That choice is the surviving fork under §5.

### #231 — `core.hooksPath` activation is machine-local, documented nowhere committed

Today's note: triaged for S4, same options-research framing as #230. The
pilot-rework research
(`docs/research/2026-09-03-install-recipe-and-activation-options.md:268-284`,
§2.5) found the fork **survives**: A/C (a one-time PROMPT.md paragraph, cheap,
unenforced) vs. B (`prime` itself warns every session by checking
`core.hooksPath`, reusing R11's own predicate, reaching every session rather
than a document nobody may re-read). The same research's §2.4 checked whether
the plugin design changes this and found it does **not**: the 2026-09-02
plugin draft's SessionStart hook checks only `[ -d .selftracked ]`, "which does
not check `core.hooksPath` at all, so a fresh clone of an already-adopted
repository … reads as 'tracked' and never re-triggers stage 3"
(`install-recipe-and-activation-options.md:255-258`).

The finalized proposal's delta 8 hook script (`proposal.md:342-348`) is
byte-identical in this respect to the draft's logic: it still branches only on
`[ -d .selftracked ]`, never on `core.hooksPath`. The proposal's own verdict
matches: **"absorbed in part, and its residue named"** — stage 7 makes
activation an explicit, asked, recorded step *at first adoption*, answering
the note's first candidate (an undocumented step), but "what this proposal
does not do is decide the note's first candidate — a committed file that
tells the *next* clone to re-activate… That residue stays on #231"
(`proposal.md:479-485`).

**Disposition: still a live fork, unresolved by the plugin design.** The
pilot-rework research's A-vs-B choice is exactly as open after the plugin
proposal as before it — the proposal answers "how does the *first* adopting
agent get told" and leaves "how does the *second* clone, or a teammate's
machine, get told" completely open, which is precisely B's subject. None of
the four standing dissolving principles apply here: this is not a
general-contract-vs-single-pilot question, there is no ambiguity to refuse
on, the stages are already interactive by design (irrelevant to a *later*
clone where no stage runs at all), and the `strk`-everywhere naming rule is
orthogonal. Recommendation in §5: land B now, re-homed onto the SessionStart
hook itself (which #233's fix is rewriting in the same file anyway) rather
than onto a `PROMPT.md` paragraph that the plugin era deletes.

### #232 — `verify` insensitive to install completeness

Today's note already carries the plugin-era framing appended 2026-09-03: R11
is the only install-class rule (advisory), nothing reads
`.claude/settings.json`, and the plugin-era adoption needs `verify` as both
detection and closing gate, reading `adopt.*` meta choices. The pilot-rework
research (`docs/research/2026-09-03-install-gate-and-hook-delivery-
options.md:190-203`, §1.7) found the fork **survives** among (A/C) a new
opt-in stricter mode/flag, (B) promoting R11 alone — ruled out because R11
never checked SessionStart chaining and promoting it breaks the migration
guide's own §6/§7 sequence (`verify` called, expected green, *before* hooks
are chained) — and (D) a guide-only DoD clause with no automatic enforcement.
The dedicated `verify`-partition research
(`docs/research/2026-09-03-verify-install-partition.md:117-134`) independently
arrived at the same shape as the best fit — its **option gamma**, "a dedicated
`verify --install` partition printing a present/missing/unknown checklist,
always exit 0 for detection; full `verify` turns contradictions into
violations" — noting it "naturally satisfies stage 7['s] … stated split: 'as
detection … and as the closing gate.'"

The plugin proposal calls #232 **"depended upon, not decided"**: "Stage 8
makes `strk verify` the adoption's closing gate, which is exactly the use its
note says the rule set cannot currently serve… Whether the fix is an
install-check mode or the promotion of specific advisories is #232's call and
is deliberately left open; this proposal only records that stage 8 needs it"
(`proposal.md:486-493`).

**Disposition: re-scoped, narrowed from a three-way fork to one shape.**
Between this research's own three-way fork (A/C vs B vs D) and the dedicated
partition research's three-way fork (alpha/beta/gamma), gamma/A converge on
the same design — an additive `--install` mode, non-blocking for detection,
promoting only a recorded-choice-vs-disk *contradiction* to a violation in
full `verify` — and it is the one shape both (a) the proposal's stage 8 needs
and (b) does not break the guide's documented §6/§7 sequence the way
promoting R11 outright (option B) would. B and the guide-only D are
effectively ruled out by this convergence, not merely by preference. The
one-line note to write going forward: "`verify --install`: additive detection
mode plus recorded-choice-vs-disk contradiction promoted to violation in full
`verify`, needed for plugin proposal stage 8 (`adopt.*` meta reads); an
amendment, since it is a new flag on a closed-catalog verb."

### #233 — SessionStart hook masks failure; headless delivery unproven

Today's note carries the plugin-era root cause already: the JSON-drop
diagnosis (feasibility doc experiment 02) and "the plugin's draft hook…
emits plain text and #257 lists the delivery test." The pilot-rework research
(`docs/research/2026-09-03-install-gate-and-hook-delivery-options.md:400-419`,
§2.6) found the stdout-shape diagnosis **dissolved** (settled by repo
evidence) but the **replacement shape and exit-code contract survive** as a
fork among (A) plain text, (B) `hookSpecificOutput` wrapper, (C)
file-plus-pointer — and flagged that the DoD's owed four-run experiment
(plain-text/wrapper × headless/interactive) was **not yet run**: "the
headless-JSON-fails half is proven… the plain-text-succeeds half and the
entire interactive-mode half rest on vendor documentation or are simply
unrun" (`install-gate-and-hook-delivery-options.md:415-418`).

The plugin proposal **decides the shape**: plain text (delta 8,
`proposal.md:336-364`), independently arrived at by the plugin design draft
before this research ran (`install-gate-and-hook-delivery-options.md:378-398`,
§2.5, "yes, in intent a single shape fix serves both"). The proposal calls
#233 **"absorbed for the output shape, left open for the rest"**: "the note's
other open half — that interactive-mode delivery was never observed — is not
answered by any amendment and stays on #233 as an observation to make"
(`proposal.md:494-499`). Task #257 (epic plugin-distribution) already lists
"the plain-text SessionStart hook delivers prime into the context (repeat
experiment 02 with a marker)" as its first of ten open verifications.

Two findings from reading the proposal's actual delta 8 script that neither
verdict above states: **(a)** the quoted script (`proposal.md:342-348`) fixes
the left-associativity bug the 2026-09-02 draft had (explicit `{ … }` grouping
around `load && prime`, confirmed by comparing to
`install-gate-and-hook-delivery-options.md:390-394`'s description of the
draft's un-braced, buggy version) — a genuine improvement, not yet credited
anywhere. **(b)** the quoted script has **no third `|| echo …` fallback** for
the irreconcilable-failure branch that the surrounding prose still calls
unchanged "in meaning" (`proposal.md:361-364`, "healthy `prime`, `load` then
`prime` on a fresh clone, **and a printed error naming the recovery**") — as
literally shown, an irreconcilable failure now propagates whatever nonzero
exit `load`/`prime` returned, with **no** printed message at all, which
contradicts the prose's own claim that all three branches are preserved. This
reads as an editorial gap in the still-draft delta (the fallback clause was
likely elided, not deliberately dropped), but it is exactly the sort of thing
a FULL-tier critic diff against the applied text (`proposal.md:538`) exists to
catch — worth flagging now rather than at application. The exit-code question
the pilot-rework research raised independently — "whether Claude Code blocks
or otherwise treats a session differently on a non-zero SessionStart exit is
unknown" (`install-gate-and-hook-delivery-options.md:367-369`) — is **not**
listed among #257's five named verifications in its tracker note, and is not
addressed anywhere in the proposal.

**Disposition: re-scoped.** The shape half is decided (owner ruling via the
proposal) and needs no further pilot-rework research. The residue — the
delivery experiment and the now-newly-spotted missing fallback / unaddressed
exit-code question — is better tracked under #257 (which already owns "does
the plain-text hook deliver") than re-opened under #233; recommend #233 be
noted "absorbed for shape; residual delivery/exit-code verification folded
into #257" and #257's note be extended to explicitly include the exit-code-
blocking experiment and the fallback-branch gap, since as written #257 covers
delivery only, not those two.

### #234 — redesign `init` as a staged install

Today's note (updated 2026-09-03): the plugin proposal "realises this design
as the plugin's adoption skill… it does not pre-empt this task's ruling — the
proposal awaits owner ratification and names #234 as absorbed only on that
ratification." The proposal agrees: **"absorbed; this is its design"** — "the
owner's ruling on that task names three stages; §9's stage set above is the
plugin-shaped realisation of them… The task's stated constraints are honoured:
`STATE.md`'s location stays dictionary-resolved and pre-commit-wired, and
every relocation stays verb-driven so the dump stays deterministic"
(`proposal.md:500-506`).

**Disposition: DONE-by-absorption, conditional on ratification (not yet
given).** No pilot-rework research is owed on #234 — the design question it
posed is answered, in full, by the proposal already on file. The task should
stay open (or move to IN-REVIEW) with a note naming the proposal and be closed
the moment the proposal is ratified, not before — the pre-plugin ruling and
its constraints are a decision only the owner can retire.

### #235 — extend the path-class taxonomy from real project docsystems

Today's note (`./bin/selftracked show 235`): research task, feeding #234's
former stage 2 (offering a layout beyond the five seeded classes), output a
public doc with generic findings plus a private-archive appendix for
consumer-specific observations; any seed change travels as its own amendment.
The proposal's own out-of-scope section confirms the research is untouched:
**"The path-class taxonomy that stage 4 offers: #235's research, below"**
(`proposal.md:465`), and its interaction section: **"left, and depended upon
for content only… This proposal changes no class seed"** (`proposal.md:507-
511`).

**Disposition: unchanged.** #235 is not absorbed, not duplicated, not
re-scoped by anything the plugin epic produced — only its consumer moved
(from #234's stage 2 to the proposal's stage 4, a renumbering, not a scope
change). It remains S6's own outstanding research deliverable and is the one
item under §2 with nothing to reconcile.

### #245 — sandbox confidentiality guard is stale

Today's note: guard hygiene, local/untracked files only, no leaks found in
tracked files. Grepping `proposal.md` for any mention of confidentiality,
denylist, or sandbox naming returns nothing — the plugin proposal does not
touch this surface at all, nor would it: #245 concerns *this project's own
research process* (a local guard against naming a pilot project), not
anything the plugin or telemetry epics produce or consume.

**Disposition: unchanged.** Purely S7's own task; no dependency either
direction.

### #246 — bounded failure-mode research over the adopter journey

Today's note: bounded to two grounded sources, output a public doc, "new
tasks only for risks with a concrete failure scenario." The research doc
already exists and reached its verdict:
`docs/research/2026-09-03-adopter-journey-failure-modes.md` names eight
candidates (C1–C7 plus a contrast pair), of which five (C1, C2, C3, C4, and
the R16 contrast case) already have task ids (#230, #233, #231+#232, #247)
and one — the fidelity audit's statistical floor — has **no** task id yet and
is recommended as a new row (`adopter-journey-failure-modes.md:225-235`). The
proposal does not mention #246 anywhere (grepped) — it is untouched by the
plugin epic, for the same reason as #245: it is about *this project's* residual
risk inventory, not about anything the plugin design decides.

**Disposition: research done, task not yet closed.** File the one
recommended follow-up ("fidelity audit's statistical floor can pass a corpus
with a nonzero real defect rate," `adopter-journey-failure-modes.md:233-235`)
and close #246 with a note naming the landed doc — no further research is
owed here regardless of the plugin/telemetry epics' progress.

## 3. Stories S4–S7 after re-scoping

Every quote below is read from the tracked `.selftracked/dump.sql` (grep,
this session). Changing a story's DoD is the owner's call
(`.claude/CLAUDE.md` non-negotiable #4, "the implementing agent never edits
its own stage's scope or definition of done") — what follows are **proposed**
replacements, not applied changes.

### S4 — "Preserve-path recipe completeness and install activation docs (#230, #231)"

Current DoD (`.selftracked/dump.sql:678`): "A preserve-path install is
complete and truthful: the printed recipe covers the permissions block as
well as the SessionStart member, and the scaffolded PROMPT.md no longer
asserts a deny-list that a preserved settings.json does not carry (#230);
hook activation (core.hooksPath being machine-local) is documented in
committed scaffold output so a fresh clone knows to re-activate (#231).
Amendment flow; make gates exit 0."

Proposed replacement (one sentence): *"The current, pre-plugin scaffold's
preserve-path install is complete and truthful for as long as that scaffold
ships — option A lands for #230 (the recipe prints `permissions.deny`
alongside `SessionStart`; PROMPT.md and spec §11.2 read conditionally, not
unconditionally) — and #231's fresh-clone gap is closed by folding a
`core.hooksPath` check into the SessionStart hook itself (option B, made
cheap because #233's plain-text rewrite touches the same hook script in the
same story); both are superseded, not duplicated, whenever the plugin
proposal is ratified and the scaffold surface they patch is retired."*

### S5 — "Install gate and SessionStart hook semantics (#232, #233)"

Current DoD (`.selftracked/dump.sql:679`): "Install completeness is checkable
and hook failure visible: an install-check mode or promoted rules make an
incomplete install fail loudly instead of advisory-only (#232); the
SessionStart hook's every-branch-exit-0 masking is resolved and
headless-vs-interactive prime delivery semantics are established by
experiment before any hook change (#233). Amendment flow; make gates exit 0."

Proposed replacement: *"`verify --install` ships as an additive detection
mode whose full-`verify` counterpart promotes a recorded-`adopt.*`-choice-
vs-disk contradiction to a violation (#232, the gamma shape both this epic's
and the plugin epic's research converged on, designed to double as the
plugin proposal's stage-8 closing gate); #233's hook-shape fix (plain text)
is decided by owner ruling and applied to the current scaffold template
too, with the headless/interactive delivery experiment and the exit-code-
blocking question tracked to completion under #257 rather than re-run
here."*

### S6 — "Staged init designed from the taxonomy research (#235 feeding #234)"

Current DoD (`.selftracked/dump.sql:680`): "The staged-init redesign reaches
an owner-reviewable proposal: #235's research doc lands (public generic doc;
consumer observations to the private archive) and #234's three stages
(scaffold quarantine under .selftracked/, agent-driven layout setup over the
path dictionary, integration decision for CLAUDE.md/AGENTS.md) are written as
an openspec change proposal with the STATE.md-hook and gitignore constraints
resolved. Proposal only - implementation is a later story after the owner's
sign-off."

Proposed replacement: *"S6's proposal half is satisfied by
`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md`, already filed
under epic plugin-distribution with #234 named as absorbed on ratification —
pilot-rework authors no second, competing staged-init proposal; S6 closes
when #235's taxonomy research lands as a public document feeding that
proposal's stage-4 layout menu, which is the one piece the filed proposal
still depends on it for."*

### S7 — "Bounded failure-mode research and confidentiality-guard hygiene (#246, #245)"

Current DoD (`.selftracked/dump.sql:681`): "#246's bounded research doc lands
(two grounded sources only: verification coverage gaps + adopter-journey
walk; new tasks only for risks with a concrete failure scenario) and #245's
local denylist/guard covers the current sandbox naming - local untracked
files only, nothing committed names any pilot."

Proposed replacement: *"#246's research has landed
(`docs/research/2026-09-03-adopter-journey-failure-modes.md`) with its one
recommended follow-up task filed; #245's local denylist/guard closes with
local, untracked-only files, nothing committed naming any pilot; S7 is
unaffected by the plugin or telemetry epics, neither of which touches
confidentiality hygiene or this bounded research's subject."*

## 4. Ordering and dependencies

**What pilot-rework should land before plugin implementation** (the
proposal's own dependency list, read from its text):

- **#232's `verify --install` partition** — the proposal states plainly that
  stage 8 "depend[s] upon" it (`proposal.md:486-493`); without it, the
  plugin's own closing gate has nothing to call.
- **#235's taxonomy research** — stage 4's layout menu is "depended upon for
  content only" (`proposal.md:507-511`); the proposal ships with the current
  five-class seed until #235 lands.
- **#226 (first tagged release)**, named directly in the proposal's own
  out-of-scope section as the prerequisite for the binary stage's `go
  install`/verified-download channels (`proposal.md:455-459`) — not a
  pilot-rework task, but blocks the same implementation the above two feed.
- **The proposal's own ratification** — nothing in delta 1–11 applies to
  `docs/v0-spec.md` until the owner accepts the five numbered points at
  `proposal.md:513-533`; #230/#231/#234's DONE-by-absorption dispositions
  above all wait on this specifically, not on any further pilot-rework work.

**What #233's residue does NOT block plugin implementation on**: the shape
decision is already made; only the delivery experiment (#257) and the
newly-spotted exit-code/fallback gap (§2 above) remain, and #257 already sits
under plugin-distribution's own tracker, not pilot-rework's — so pilot-rework
S5 does not gate the plugin's implementation on this half, only on #232.

**A coupling not named in either epic's tracker records**: the SessionStart
hook script and the two git hooks are each touched by **two different, not
yet reconciled, in-flight edits** — #233/delta 8's plain-text rewrite (this
epic, or the plugin's own hook once ratified) and #254's `SELFTRACKED_CALLER=
hook` self-marking (telemetry epic, task #254, "Five hook lines call the
binary per commit… the spec quotes the hook script verbatim in section 9 so
this is an amendment"). Both amend the identical generated script text.
Whichever lands second must diff against the first's already-applied text,
not against the pre-#233 script still described in the current
`docs/v0-spec.md:3621-3627` — worth a one-line cross-reference in whichever
amendment applies second, since neither epic's tracker record currently
mentions the other's hook edit.

**Does telemetry's journal change the #233 experiment?** No, only partially.
The journal is written by the binary at its single dispatcher
(`docs/research/2026-09-03-telemetry-two-tiers-and-rulings.md:10-11`,
`internal/cli/dispatch.go:63`) — it can prove **F** (the hook fired) and **P**
(`prime` produced output, exit 0) as a permanent, always-on byproduct of every
invocation, which the #233/experiment-02 methodology otherwise has to
re-derive with a seeded marker each time. It **cannot** prove **D** (the
payload reached the model's context): that step happens entirely inside
Claude Code's own hook-stdout handling, after the binary's process has
already exited, and no journal entry the binary writes can observe it. So the
journal makes future *triage* of "did prime run" cheap and permanent, but it
does not retire the owed headless/interactive delivery experiment (#257) —
that experiment is the only way to observe D, with or without a journal.

## 5. Open questions for the owner

1. **#231's residual fresh-clone gap** — a one-time note wherever
   instructions live (A/C) vs. the SessionStart hook itself warning every
   session when `core.hooksPath` is unset (B, reusing R11's own check).
   Recommend **B**: it is now nearly free, since #233 is rewriting the same
   hook script in the same story anyway, and A's natural home (`PROMPT.md`)
   is exactly the file the plugin era deletes.
2. **#232's exact partition shape** — an additive `verify --install`
   detection mode with contradiction-promoted-to-violation in full `verify`
   (gamma/A) vs. keeping everything advisory forever (alpha) vs. promoting
   R11 outright (B, ruled weaker by both research docs). Recommend
   **gamma/A**: it is the one shape two independent research passes
   converged on and the one the plugin proposal's stage 8 already assumes.
3. **S4's scope while the plugin proposal sits unratified** — land the
   interim, pre-plugin scaffold fixes for #230 (option A)/#231 (option B)
   now, vs. freezing that scaffold work and waiting for the proposal's
   ratification (since #230/#234 are already "absorbed"). Recommend
   **land now**: the current scaffold keeps being what any adopter actually
   gets until the proposal ships, and both fixes are small, additive, and
   not wasted if superseded (the proposal deletes the files they touch
   outright, so there is no migration cost either way).
4. **#233's uncovered residue** — whether the exit-code-blocking unknown and
   the missing third-branch fallback spotted in delta 8's own script (§2
   above) belong inside #257's existing scope or need their own task.
   Recommend **fold into #257**: it is the same experimental apparatus
   (Experiment-02-style marker runs) already commissioned there, and #257
   already owns "does the plain-text hook deliver," which is adjacent enough
   that a second task would only fragment the evidence.

## 6. Research still owed

- **The #257 four-run delivery experiment** (plain text vs. wrapper ×
  headless vs. interactive), already designed in
  `docs/research/2026-09-03-install-gate-and-hook-delivery-options.md:296-
  314`, §2.3 — not yet run.
- **#232's rule-id and `adopt.*` meta-key design** — the gamma/A shape is
  chosen at the options level; nobody has yet written the actual rule ids,
  the exact `adopt.*` key names, or the `--install` partition's report
  format. This is implementation-adjacent design, owed before #232 can be
  amended.
- **#235's taxonomy research itself** — not started; still the one item in
  §2 with nothing yet to reconcile.
- **A small, standalone exit-code-blocking experiment**: does a nonzero
  SessionStart hook exit block, retry, or leave unaffected a Claude Code
  session, in both headless and interactive mode. No research doc in either
  epic addresses this; it is a precondition for legislating the SessionStart
  hook's failure-branch exit code under either #233 or the plugin's own
  delta 8.

## Verification commands

```sh
git rev-parse HEAD
date -u
sed -n '13p' docs/v0-spec.md
./bin/selftracked epic show pilot-rework
./bin/selftracked epic show plugin-distribution
./bin/selftracked epic show telemetry
./bin/selftracked show 230
./bin/selftracked show 231
./bin/selftracked show 232
./bin/selftracked show 233
./bin/selftracked show 234
./bin/selftracked show 235
./bin/selftracked show 245
./bin/selftracked show 246
grep -n "pilot-rework', 'S4\|pilot-rework', 'S5\|pilot-rework', 'S6\|pilot-rework', 'S7" .selftracked/dump.sql
sed -n '1,538p' openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md
sed -n '1,99p' docs/research/2026-09-03-plugin-install-stages-and-rulings.md
sed -n '1,177p' docs/research/2026-09-03-verify-install-partition.md
sed -n '1,319p' docs/research/2026-09-03-install-recipe-and-activation-options.md
sed -n '1,457p' docs/research/2026-09-03-install-gate-and-hook-delivery-options.md
sed -n '1,278p' docs/research/2026-09-03-adopter-journey-failure-modes.md
sed -n '715,721p' internal/verb/dict.go
```
