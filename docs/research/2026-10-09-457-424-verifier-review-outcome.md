# #457 and #424: verifier review of the four wording gaps, and #424's landed text

Date: 2026-10-09. Tasks #457 and #424, epic `plugin-implementation`,
story S6.

## 1. #457

Object: `openspec/changes/four-wording-gaps-after-round-445/proposal.md`
(spec revision 3.205) and option C of the adoption skill. One
independent verifier: ACCEPTABLE, one minor finding. Each Before occurs
once at the parent revision; each edit records what the code, R18 or
the skill already does (§11.1's "every session started at its root";
R18's `.claude/rules/selftracked.md`; the skill sparing `AGENTS.md`
under B and `.claude/rules/selftracked.md` under C); no rule changes;
stage 2 only detects copies by path, so it needed no edit. No gate asks
for a plugin version bump outside a release tag
(`scripts/check-plugin.sh`, the tag comparison).

| Id | Finding | Disposition |
|---|---|---|
| V-1 | Option C's closing bullet is named by reference to the other options, not quoted | Left: options A and B carry the bullet verbatim two screens above |

## 2. #424

The three choices the task names are in the landed text, checked by the
main loop against the files on 2026-10-09:

- stage 7's raw-SQL deny is the path-scoped `Bash(sqlite3 *.selftracked/*)`
  (`plugin/skills/init-tracker/settings-fragment.json`), the skill says
  "Declining is right if your product uses SQLite", and R18 accepts that
  form as the preferred one (§7, R18);
- the fragment's `allow` list names the read verbs and the loop's write
  subverbs, and leaves `load`, `init --force` and the recovery verbs
  prompting;
- stage 5 asks for `production_globs` with a language-shaped suggestion
  and names the empty opt-out (the skill's stage 5; §9 stage 5).

`make gates` exit 0, which includes the settings-fence comparison of the
fragment against the specification.
