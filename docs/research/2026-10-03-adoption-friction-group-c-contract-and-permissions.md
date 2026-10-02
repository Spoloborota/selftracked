# Adoption friction, group C: the agent contract and harness permissions

Date (UTC): 2026-10-03. Status: read-only research for task #411, group C — findings 4, 8, 9, 13a and 13c of
`docs/research/2026-10-02-adoption-friction-review.md`; each is presumed serious, a downgrade needs evidence. Rulings
not reopened: project-only enablement; rule plus state every session in a tracked repository (P-D2), nothing in an
untracked one (P-D1); the raw-SQL deny entry is per-repository (stage 6). Tracker numbers as of dump `4fb924c0b9b4`.
Four headless `claude -p` runs (Claude Code 2.1.288, `--model haiku --max-turns 3 --setting-sources project
--permission-mode manual --output-format json`), each in a scratch git repository under the system temporary directory.

**Answer.** All five are real; three need corrections. (4) Confirmed, but the always-loaded part is the 31-line rule,
not the 3,713-word contract; the shipped rule also carries "research it first", which no spec sentence or proposal
put there — a copy-down gate fix against ADR 0002, removable without an amendment. The rest (story branch stops for
the owner, unmatched work goes to the owner, a commit every session) is §11.3 text: narrowing it is an amendment. (8)
Worse than stated: no allow rule, not even a teammate's personal one, can carve an exception out of the project deny;
a path-scoped deny works on the direct forms. (9) Wider: read verbs prompt too; a plugin cannot ship
`permissions.allow` but can ship a PermissionRequest hook. (13a) Non-blocking; it bites Go-layout repositories and is
a dead check elsewhere. (13c) The cap is crossed at 11–15 active epics by goal length, or by one unbounded goal; the
rule survives the 2,000-character preview, the plugin draft's activation reminder (printed after the state) does not.

## Finding 4 — the working contract governs the whole session

**Verdict:** confirmed with correction. **Severity:** high, not downgraded: the text reaches all ad-hoc work.

**Reproduction (text, no harness run).** `PROMPT.md` 3,713 words / 449 lines; skill 709 / 75; rule 272 words / 31
lines / 1,804 characters (`wc`; all byte-identical to their templates). Correction: only the rule is always loaded
(`.claude/rules/` today; under the plugin the hook text, 863 characters in
`docs/research/2026-09-03-plugin-texts-draft.md:285-290`); `PROMPT.md` is read on demand. Imperatives beyond tracker
writes:

| Imperative | Where | Normative source |
|---|---|---|
| "research it first … goes through an options research first" | `.claude/rules/selftracked.md:18-23` | **none** — §11.2 (`docs/v0-spec.md:4863-4864`) says only "PO decisions go to IN-REVIEW / `story block`; agents never answer them" |
| story branch "stops for the owner … a scope change" | `.claude/skills/selftracked/SKILL.md:26-32`, `PROMPT.md:146-148` | §11.3 `docs/v0-spec.md:4910`, amendment `contract-says-where-new-work-goes` (ratified 2026-07-25) |
| work matching nothing: "the choice put to the owner" before the first write | `PROMPT.md:153-155` | §11.3 `docs/v0-spec.md:4911-4912` ("named out loud"; "put to the owner" is the contract's stronger wording) |
| "End every session with a bookkeeping commit" | rule `:24-28`, skill `:52-56`, `PROMPT.md:65` | §11.3 `docs/v0-spec.md:4903` |
| PO-absent branch: "Stop. Do not pivot to out-of-scope work" | skill `:66-75` | §11.3 `docs/v0-spec.md:4935-4939` |
| durable-prose rules for the adopter's "READMEs, ADRs, research docs, reports" | `PROMPT.md:391-394` | §9 operating sections (Edit 5 keeps them verbatim) |

The research clause came in with `57c26ca` (2026-09-03), whose message calls it a gate fix outside the amendment: the
template "now carries a generic 'research the fork first' wording, copied down". ADR 0002 says what `init` installs
carries "no unstated governance opinion riding along" and "`init` scaffolds a tool, not a methodology"
(`docs/decisions/0002-the-governance-apparatus-is-the-method-not-the-product.md:45-47,59`); the plugin draft's rule
already omits it. Edit 9 (`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md:444`) keeps §11.2/§11.3 and
prints the rule every session (P-D2, `:419`); stage 5 (`:297-300`) picks where the text lives, never which text. The
owner's own chat request is work to classify (skill `:26-27`), so the story branch stops to ask the person who asked.

**Web (citation corrected).** arXiv 2601.20404 (Lulla et al.) found AGENTS.md "lower median runtime (Δ 28.64%) and
reduced output token consumption (Δ 16.58%)" with "comparable task completion behavior". The Upsun 3%/20% figures come
from arXiv 2602.11988 (Gloaguen et al.): no general success gain, "increasing inference cost by over 20%", and
"instructions in the context files are well followed" — the mechanism of this finding. Memory docs: "target under 200
lines … Longer files consume more context and reduce adherence." Beads ships a ~10-line pointer by default and
`bd init --agents-profile=full` as the opt-in — a precedent for option B.

**Options.**
- **A. Remove the research clause (fix).** Template, installed copy and golden return to §11.2 — conformance, no
  amendment. Effort: small (three files, a content test). Residual: the story stop and per-session commit stay.
- **B. Opt-in governance profile at stage 5 (fix).** Core always on: verbs only, no raw SQL, stop on divergence, owner
  questions not decided by the agent. Profile adds the story-branch owner stop, asking before untracked work,
  IN-REVIEW plus `story block` recording, the durable-prose rules. Amendment to §11.2/§11.3, §9 stage 5 and Edit 9;
  the hook prints the chosen text, read from a new `adopt.*` key (a schema step: keys are closed per schema version,
  `docs/v0-spec.md:3178`) or a probe of the instruction host. Effort: medium-large. Residual: two texts in step.
- **C. Narrow the one text (fix).** The owner's chat request is the authorization; ask only for work the agent starts
  itself; unmatched work becomes a `create`; the commit is due "after a session that wrote the tracker". Small
  amendment to §11.3 and `PROMPT.md`. Effort: small-medium. Residual: one methodology still ships to everyone.
- **D. Accept with a documented sentence.** README: "In a tracked repository the agent follows the selftracked working
  loop for all work, including stopping to ask before opening a story." Residual: the full walk-away risk.

**Recommendation:** A now (it is a defect against ADR 0002, not a design choice), then C as the default text. B only
if the owner wants the full method available to adopters. Under B, C is the core and the current text is the profile.

## Finding 8 — the `sqlite3` deny rule is repository-wide

**Verdict:** confirmed, strengthened. **Severity:** high for an adopter whose product uses SQLite, none otherwise.

**Reproduction.** `internal/scaffold/templates/claude_settings.json:3-5` holds `"deny": ["Bash(sqlite3:*)"]`; stage 6
(`proposal.md:301-304`) merges it per repository; the adoption draft says "Recommend **yes**" (`plugin-texts-draft.md:782`).
- *Run 1* (deny `Bash(sqlite3:*)` plus an unrelated empty `app.db`, with an explicit CLI allow `--allowedTools
  "Bash(sqlite3 *)"`): result "Permission to use Bash with command sqlite3 app.db '.tables' has been denied.";
  `permission_denials` lists it. The deny beats an explicit allow.
- *Run 2* (project allow `Bash(sqlite3 *)`, deny `Bash(sqlite3 *.selftracked/*)`; four calls). `sqlite3
  .selftracked/db.sqlite '.tables'` and `sqlite3 -readonly .selftracked/db.sqlite '.tables'` were reported "has been
  denied", the deny-rule wording of run 1. `sqlite3 app.db '.tables'` and `cd .selftracked && sqlite3 db.sqlite
  '.tables'` got only "approval required". The cd form escapes the path-scoped rule. The project allow was ignored:
  stderr said "Ignoring 1 permissions.allow entry from .claude/settings.json: this workspace has not been trusted".
- Incidental: a `sqlite3` call against a scratch file outside this repository was refused in this repository's own
  session, because `.claude/settings.json` here carries the same rule.

Docs (https://code.claude.com/docs/en/permissions): "An allow rule can't carve an exception out of a deny rule"; "if
user settings allow a permission and project settings deny it, the deny rule blocks it" — no teammate can opt out
locally. A Bash rule "isn't a security boundary around the program"; "Bash permission patterns that try to constrain
command arguments are fragile". Read deny rules miss "arbitrary subprocesses", so `Read(...)` cannot cover `sqlite3`.

**What decides it today:** the template above; §11.2 calls the entry "convention" (`docs/v0-spec.md:4860-4862`); R18
checks that the deny array "holds `Bash(sqlite3:*)`" literally (`docs/v0-spec.md:3395`); the vocabulary already has
`adopt.sql_denial` ∈ {`settings`, `declined`} (`:3178`).

**Options.**
- **A. Path-scoped deny `Bash(sqlite3 *.selftracked/*)` (fix).** It loses only forms the current rule already misses
  (`/usr/bin/sqlite3`, `sh -c`, a script), plus the cd form. Changes: the template, the golden, stage 6 text, R18's
  literal predicate and its code (amendment, small). Effort: small-medium. Residual: the cd form, stated beside
  §11.2's "convention backstop".
- **B. A plugin PreToolUse hook (fix).** A handler with `"if": "Bash(*db.sqlite*)"` exits 2. Plugins ship
  `hooks/hooks.json` (hooks docs), and the `if` field uses permission-rule syntax. This would drop stage 6's merge,
  which is an amendment to the stage-6 premise. It adds a code-execution path on every Bash call (finding 11's class).
  Effort: medium.
- **C. Honest opt-in (docs only).** Stage 6 text names the cost: "declining is right if your product uses SQLite".
  `declined` already exists. Effort: trivial. Residual: the backstop is lost for those adopters.
- **D. Accept with a documented sentence.** "The deny blocks every `sqlite3` call in the repository for every
  teammate; remove it if you use SQLite." Residual: the adopter finds out after the agent fails.

**Recommendation:** A with C's wording. The rule is a convention by the spec's own words, so the narrowed pattern
costs no real protection.

## Finding 9 — no allow rule for `strk`

**Verdict:** confirmed, wider. **Severity:** medium-high in manual mode; partly mitigated by "don't ask again"; auto
and bypass modes do not prompt.

**Reproduction.** Scratch tracker from `strk init`. *Run 3*, no allow rule: `strk list` and `strk create --title
'probe task'` both "This command requires approval", both in `permission_denials`. *Run 4*, `--allowedTools
"Bash(strk *)"`: both "ALLOWED", `permission_denials: []`, and `strk list` then shows `#1 probe task [NEEDS-TRIAGE]`.
Correction: read verbs prompt too — Bash needs approval "except a built-in set of read-only commands". Per story cycle
the skill calls `strk prime --json` (`SKILL.md:8`), `story start`, `story done` (`:44-45`) — three — plus one per
triaged task (`:12-15`), drifted idea (`:60-61`), raised question (`:72-75`, two calls) and `epic close` (`:50`):
eight distinct subverbs. Partial downgrade: "Yes, and don't ask again" persists "Permanently per repository and
command" (to `.claude/settings.local.json`), so prompts decay to about one per subverb per person.

**Can a plugin ship it?** Not as a rule: plugin `settings` — "Only `agent` and `subagentStatusLine` take effect"
(plugins-reference). A plugin PermissionRequest hook can "allow or deny a permission request on behalf of the user";
a skill's `allowed-tools` grant "clears when you send your next message". A project-file allow takes effect only
after the workspace trust dialog (permissions docs; run 2's stderr).

**What decides it today:** the template has no `allow` member (`claude_settings.json:2-6`), stage 6
(`proposal.md:301-304`) offers none, and this repository's PermissionRequest hook "decides nothing, only counts"
(`internal/verb/telemetry_hook.go:297`).

**Options.**
- **A. Stage 6 offers an explicit subverb allow list (fix).** Read verbs plus the loop's eight write subverbs. It
  leaves `load`, `init --force`, `epic dissolve` and the other recovery verbs prompting. It goes to
  `settings.local.json` by default, or to `settings.json` by team choice. Changes: stage 6 text and the adoption
  skill; recording the choice would need a new `adopt.*` key (schema step), or none. Effort: small. Residual: rule
  drift as verbs are added.
- **B. A plugin PermissionRequest hook that allows the same list (fix).** No per-repository file. It is a new
  code-execution and auto-approval surface (finding 11). Effort: medium.
- **C. `allowed-tools` in the working-loop skill.** It covers only the invoking turn. Partial; not a fix alone.
- **D. Accept with a documented sentence.** "In manual mode expect one approval per `strk` subverb; choose 'don't ask
  again'." Effort: trivial.

**Recommendation:** A, plus D's sentence for anyone who declines. B only if the owner prefers zero setup to a smaller
trust surface.

## Finding 13a — the untraced-commit warning and Go-shaped globs

**Verdict:** confirmed with correction. **Severity:** low-medium. Downgrade evidence: the hook always exits 0
(`.selftracked/hooks/post-commit:3-5,70`), and an empty value is the sanctioned opt-out (`docs/v0-spec.md:3178`).

**Reproduction** (scratch tracker, hooks active): the default is `production_globs = internal/** cmd/**`
(`internal/schema/schema.go:173`). Commit "touch python" (`app/main.py`, no `#NN`) got no warning. Commit "touch go
package" (`internal/x/x.go`) got `strk: untraced commit: touches a production path with no #NN or epic slug in the
message`. After `config set production_globs "app/** src/**"`, "tweak python" warned, and "tweak python #1" did not.
Correction: outside Go layouts the default does not impose anything; it does nothing. The imposition is on Go-layout
teams, where every hooks-active committer sees it. Also seen: the first commit in a fresh repository printed
`{"error":{"code":"git","message":"git diff --name-only HEAD failed: …"}}` from the pre-commit hook and still
committed. That is outside this group and unexplored.

**What decides it today:** `.selftracked/hooks/post-commit:20,40-48`; spec `docs/v0-spec.md:4258-4259`;
`README.md:114-125` documents the Go-shaped default. No adoption stage offers the key: stages 4 and 8
(`proposal.md:295,308`) record other choices, and the adoption draft never asks for it.

**Options.**
- **A. Ask at stage 4 (fix).** Show the default, a language-shaped suggestion and the empty opt-out. Amendment to §9's
  stage text (small) plus the adoption skill. Effort: small.
- **B. Default to empty, so the warning is opt-in (fix).** Amendment to the §5.1 seed and code at `schema.go:173` and
  the DDL comments. Existing trackers keep their value. Effort: small-medium.
- **C. Accept with a documented sentence.** Extend README with "the warning enforces a `#NN`-in-message convention on
  everyone whose hooks are active; set the key empty to disable".

**Recommendation:** A. It fixes the dead-feature case and makes the convention a visible, recorded choice.

## Finding 13c — the hook payload and the 10,000-character cap

**Verdict:** confirmed with correction. **Severity:** low, except that the activation reminder can be lost (medium if
the plugin draft lands as written).

**Reproduction.** `strk prime`: 3,333 bytes / 3,312 characters, 6 lines; 4 active-epic lines take 3,204 characters
(801 each), base 108. Rule: draft 863 characters, template 1,804; activation reminder 401. Goals of all 15 epics run
83–1,194 characters (mean 595); the column is unbounded (`internal/schema/ddl.sql:48`). Epics fitting under 10,000
characters: 11 with the draft rule at the active mean (crossing at 12), 14 at the all-epic mean; 10 or 13 with the
template rule; one ~9,000-character goal crosses alone. Hooks docs: "its plain stdout, are capped at 10,000 characters
… plain stdout is measured whole"; "Over the limit: Claude Code saves the output to a file … and replaces it with the
file path and a preview of up to the first 2,000 characters … this cap has no setting or environment variable to raise
it" — settling item 17's open point. The draft prints the rule first (`plugin-texts-draft.md:283-291`), so it
survives; the activation reminder prints after the state (`:303-306`) and falls out of the preview — the failure the
draft says "stays invisible" (`:316`).

**Options:** **A.** Item 17's fix: print a `strk prime` pointer instead of the digest once the output is past about
8,000 characters. Also move the reminder before the state. Effort: small (sh in the plugin hook). **B.** Clip each
goal line in the text rendering of `prime`. §11.1 makes the goal a contract field, so this is an amendment; effort
small-medium. **C.** Accept with item 17's README sentence.

**Recommendation:** A, folded into item 17 under #257, plus the reminder reorder.

## Not checked

- The prefix the "don't ask again" dialog saves for a `strk` subverb, and the real per-person prompt count.
- Run 2's denied/approval split rests on error text the model reported; the JSON keeps only the denied calls.
- Plugin PermissionRequest / PreToolUse hooks (options 8B, 9B) were not run; whether an agent under the current
  contract stops on the owner's own request (finding 4) is inferred from the text; the fresh-repository pre-commit
  `git diff HEAD` error was seen once and not traced. WebFetch output is model-summarised; quotes are those it marked
  verbatim.

## Web sources

- Claude Code docs: https://code.claude.com/docs/en/permissions (deny precedence, wildcards, "fragile", Read-rule
  reach, workspace trust; findings 8, 9); https://code.claude.com/docs/en/hooks (cap and preview, plugin hooks,
  PermissionRequest, `if`; 8, 9, 13c); https://code.claude.com/docs/en/plugins-reference (plugin `settings`; 9);
  https://code.claude.com/docs/en/skills (`allowed-tools`; 9); https://code.claude.com/docs/en/memory (finding 4).
- Finding 4: https://arxiv.org/abs/2602.11988 and https://developer.upsun.com/posts/ai/agents-md-less-is-more (the
  3%/20% figures); https://arxiv.org/abs/2601.20404 (the paper the review cited, different results);
  https://beads.gascity.com/cli-reference/onboard (minimal pointer by default, `--agents-profile=full`).
