# Named risks assessment (R1-R4), 2026-10-09

Read-only research. Standing principle applied: prove the risk is real and matters; reject complex mechanics for rare hypothetical cases. No other researcher's text was in the brief.

## R1. Entity-state reference says a status flip "diffs as two lines"

**Verdict: FIX (mechanical, small), no openspec proposal for the spec; the reference is derived.**

Evidence:
- `docs/v0-entity-state-reference.md:3424`: "status flip diffs as two lines — state row plus events row `spec:§8.2`". Line 4586: "a status flip diffs as two lines, `story done` as three, and **`story unblock` as the two-line shape ...**".
- `docs/v0-spec.md:3825-3831` (section 8.2): "A status flip diffs as three lines: the header ... the state row and the events row ... `create` is three lines too; `story done` is four (header, story, worklog, events); `story unblock` is the three-line shape". So the reference is stale on three counts (flip 2 vs 3, done 3 vs 4, unblock 2 vs 3).
- Nature: `docs/v0-entity-state-reference.md:3` "Revision 53, 2026-10-09."; header says "spec-derived oracle". It carries its own revision number (separate from the spec's 3.xxx). It is maintained by hand: git log shows commits such as "the reference follows in revision 53 (#400)" and "reference revision 52 (#402)".
- Gate: `grep -rn "entity-state\|v0-entity"` over Makefile, scripts, test, internal, cmd, .github, .claude returned nothing. No gate compares the reference with the spec. `scripts/check-citations.py` only checks citation resolution, not content.

Consequence: the reference is the oracle a later audit compares the implementation against; a wrong line count there misleads an auditor only if they test diff size. Low frequency, but it is a plain factual contradiction of the spec it claims to derive from. Reference drift is probably wider than these two lines (header still says "derived from ... revision 3.44"), so this is one instance, not the whole class.

Minimal fix scope: edit two lines in `docs/v0-entity-state-reference.md` (3424, 4586) to the spec's counts, bump the reference's revision (54) and add a revision paragraph near line 951 (house style). Not a normative spec change, so no openspec proposal; the reference's own revision discipline applies.

Tests/pins: none found for these sentences (no test reads the reference).

Not checked: other stale claims in the reference; whether the reference's revision paragraphs require a tracker task (one exists in practice: #426-related, not looked up).

## R2. rule.txt says "End every session with a bookkeeping commit"

**Verdict: NO-FIX (the text is deliberately kept; the cost is nil). DEFER only if the owner wants the wording harmonised.**

Evidence:
- `plugin/hooks/rule.txt:5`: "End every session with a bookkeeping commit so the dump refreshed by your last write reaches git: `git add ... && git commit`".
- Narrowed texts: `plugin/skills/selftracked/SKILL.md:70` "End every session that wrote the tracker with a bookkeeping commit"; `plugin/skills/selftracked/references/PROMPT.md:67` same; spec `docs/v0-spec.md:3887` "ends every session that wrote the tracker"; `docs/v0-spec.md:5569-5571` "a session that wrote nothing owes none".
- But spec section 11.2 itself still says (`docs/v0-spec.md:5534`) "Every session ends with a bookkeeping commit (§8.3, §11.3)" and `internal/scaffold/rule_section_test.go:91-94` pins rule.txt's "End every session with a bookkeeping commit" against the spec phrase "Every session ends with a bookkeeping commit"; line 239-241 pins it again (rule vs variants A/B). Test names: `TestRuleTextIsHeldToItsSection` (line 49), `TestInstructionTextsFollowTheRule` (line 186).
- The ratified proposal `openspec/changes/the-working-loop-narrows-to-the-tracker/proposal.md:105-109` already decided this: "The rule text the session hook prints (§11.2, `plugin/hooks/rule.txt`) keeps 'End every session with a bookkeeping commit so the dump refreshed by your last write reaches git': it is pinned with §11.2's quote, and a session with no write has no refreshed dump to carry." So the question is pre-answered: the text was left on purpose, and its own subordinate clause ("the dump refreshed by your last write") already limits it to sessions with a write.
- `plugin/skills/init-tracker/SKILL.md:325` and `:351` carry the same unnarrowed sentence (the generated host-instruction text and a list item). Not covered by that proposal's sentence; those are plugin docs for init, same pins as above (rule_section_test line 186+ covers instruction texts: variants A and B).

Consequence: a read-only session that obeys literally runs `git add ... && git commit`; with nothing to commit git exits 1 with "nothing to commit" (no empty commit is created without `--allow-empty`; I did not run it). It is an over-ask with no state damage; printed every session, cost is a few tokens and one no-op command. Real contradiction only in the strict reading; the spec contradicts itself between 5534 and 5569-5571.

Minimal fix scope if ever wanted: change rule.txt:5, spec 11.2 sentence at 5534 and its quoted phrase, init-tracker SKILL.md 325/351, and the paired phrases in rule_section_test.go (91-94, 239-241); it is a normative text change (spec section 11.2) so a full openspec proposal plus the test edits in the same commit. Four files plus a proposal for a no-op command: not proportionate.

Not checked: whether a model actually behaves literally on a read-only session (no transcript sample); `git commit` no-op exit was not executed.

## R3. safe_load would miss events removed by future archiving

**Verdict: NO-FIX (hypothetical today); revisit when `events archive` is built.**

Evidence:
- `grep -rniE "archiv|DELETE FROM" --include='*.go'` excluding tests: only `DELETE FROM` hits are `meta` active_verb (`internal/verb/epics.go:683`), `task_links` (`tasks_status.go:281,414`, `relations.go:266`) and link tables (`artifacts.go:146,154,164`). No `DELETE FROM events` anywhere; no `events archive` verb. Spec lists it as deferred: `docs/v0-spec.md:3453` "Deferred verbs (§17): ... `events archive`", and `:3837` "bounded later by `events archive` (§17)".
- Only the dump boundary is reserved: `internal/dump/serialize.go:96-97` ("activating `events archive` later changes no dump grammar") and `:192` reads `meta.events_archived_through` (default 0, `internal/schema/schema.go:187`).
- `internal/verb/safeload.go:12-24` compares `regen`, the database's own dump serialization (which is boundary-bounded), against the dump blob at each ref via `git hash-object` and `cat-file --batch-check`. Test `test/surface/safe_load_test.go:44-80` covers commit vs no-commit divergence only; no archive case.
- Mechanism of the concern: after archiving, the serialization omits archived events, so an equality with a ref that still has them would fail (false "not safe", conservative direction) rather than miss a loss. A write lost in archived events could not be detected because the dump never holds it either, by design of the boundary. Neither direction is exercised today.

Consequence: none today; no code path deletes or archives events. The concern belongs to the design of `events archive` (section 17), not to safe_load.

Minimal fix scope: none now. When `events archive` lands, its proposal should state how the safe-load comparison treats the boundary (one question for that proposal).

Not checked: the full `verify`/`load` behaviour under a non-zero `events_archived_through` set by hand; whether other readers beside safe-load assume boundary 0.

## R4. Held proposal (#279) over the full ceiling and citing moved paths

**Verdict: FIX (already ruled for task #309; mechanical).**

`wc -c openspec/changes/the-hook-prints-the-contract-sections/proposal.md` = 16415 bytes; ceiling 16384 (`openspec/README.md`, "Size class"): trim at least 31 bytes (aim for a margin of about 100-200 once paths are rewritten, since replacement paths are longer or shorter by a few bytes; recount after).

`python3 scripts/check-citations.py` failure list for this proposal (the same run lists 8 other failures outside it, below):
- :1 size: "16415 bytes exceed the full ceiling of 16384"
- :20 `internal/scaffold/templates/PROMPT.md:194-276`
- :44 and :188 `cmd/selftracked/catalog_doc_test.go:22-60`; :62 `...catalog_doc_test.go:28`
- :123 `internal/scaffold/templates/claude_settings.json:13`
- :124 `internal/scaffold/testdata/golden/.claude/settings.json:13`
- :156 `internal/scaffold/templates/claude_rule.md:14-17`
- :179 `.claude/rules/selftracked.md:14-17`
- :186 `internal/scaffold/templates/PROMPT.md:250-255`

Stale paths and present-day equivalents (verified by `ls`/git log):
- `internal/scaffold/templates/PROMPT.md` (deleted in eba5736, spec 3.169) -> `plugin/skills/selftracked/references/PROMPT.md` (exists). Section headings now: `## Verbs` at line 226, `## Status vocabulary` at 337, next heading at 355; so the cited range 194-276 is now about 226-354; the "Maintenance & state" bullet (250-255) must be re-found in that file, line numbers are not transferable.
- `cmd/selftracked/catalog_doc_test.go` (deleted in c3db8b9) -> `cmd/strk/catalog_doc_test.go` (exists; `TestGeneratedPromptListsEveryVerb` near line 22). Line ranges to re-find.
- `internal/scaffold/templates/claude_settings.json:13` -> the SessionStart command now lives in `plugin/hooks/hooks.json` (exists; line 10 is `"command": "/bin/sh \"${CLAUDE_PLUGIN_ROOT}/scripts/session-start.sh\""`), delegating to `plugin/scripts/session-start.sh` (not opened). Meaning changed: the command is no longer "one string held equal in three places"; this is a change of meaning, not a pure path swap.
- `internal/scaffold/testdata/golden/.claude/settings.json:13` -> no equivalent (golden retired in eba5736; goldens now only under `internal/scaffold/testdata/golden/.selftracked/`).
- `internal/scaffold/templates/claude_rule.md:14-17` and `.claude/rules/selftracked.md:14-17` (deleted in eba5736 / e8700a8) -> `plugin/hooks/rule.txt` (exists; the read-only-verbs list is line 3 now). No `scripts/check-installed-copies.sh`-pair exists anymore for it (not verified).
Caveat for #309: edits 3-5 (the three-copy settings-fence, the installed copy of the rule) have no present-day counterpart, so a purely mechanical repair is not possible for those blocks; they need a removal or restatement, i.e. the meaning edge of "no change of meaning". Also the proposal body mentions revisions 3.134/3.135 as its own state lines (`:279,:285`).

Other failures of the same script run (outside R4, listed for the caller): `docs/v0-entity-state-reference.md:1593,4739,4750` (`epics.go:447-452`, `tasks_status.go:403`: basename-only), `docs/v0-spec.md:1167` (`prime_test.go:279,282`), `openspec/changes/citations-and-proposal-sizes-are-gated/proposal.md:61,188` (`PROMPT.md:360-364`, `prime_test.go:279,282`). Total 16 failures.

Tests/pins: `scripts/check-citations.py` is untracked (git status at session start: `?? scripts/check-citations.py`); proposal text is not pinned by Go tests.

Not checked: whether the proposal's Before blocks still match the spec at HEAD (README "Before text" rule); contents of `plugin/scripts/session-start.sh`; exact byte count after path rewrite.

## Noticed, out of scope
- `docs/v0-spec.md:5534` ("Every session ends with a bookkeeping commit") and `:5569-5571` disagree inside one section 11.2/11.3 pair.
- The reference header (`docs/v0-entity-state-reference.md:~9`) still says "DRAFT revision 3.44" as its derivation base; no content-drift gate exists for it.
