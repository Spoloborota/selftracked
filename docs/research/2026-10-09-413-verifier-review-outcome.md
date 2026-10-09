# Verifier review outcome: a schema bump is an explicit act (#413)

Date: 2026-10-09. Object: the application of
`openspec/changes/a-schema-bump-is-an-explicit-act/proposal.md` (spec
revision 3.209, test design revision 114, entity-state reference
revision 55) with its code: the `migrate` verb, the version gate's
`needs-migration` refusal, `prime`'s `migrated` field withdrawn, the
SessionStart script, the plugin-free hook and the pre-commit hook.
Review in place of the FULL round, as the owner allowed for this run:
one independent verifier (ws-verifier, opus), two passes.

## Pass 1 — NOT ACCEPTABLE (4 MAJOR, 4 MINOR)

- V-1 (MAJOR, scope): decision 2 of the ruled draft was refined at
  application — `load` keeps building an older dump instead of refusing
  it `needs-migration`. Not re-judged; put to the owner (below).
- V-2 (MAJOR): the plugin-free SessionStart hook of the adoption fragment
  hid the refusal behind "state unavailable". Fixed: both `prime`
  positions print the refusal; spec §9 stage 7 says so; `TC-SCAF-67` and
  two legs of `scripts/check-plugin.sh` pin it.
- V-3 (MAJOR): `TC-DB-50` still called `migrate` an unknown verb. Fixed.
- V-4 (MAJOR): `TC-SIDE-02` and the reference's E-SIDECAR row still let a
  verb heal branch (5). Fixed.
- V-5 (MINOR): spec §3.1, §8.5 and §8.6 still said "the next verb
  re-migrates" or raced "the escalation". Fixed by four further edits.
- V-6 (MINOR): reference passages still described the automatic
  migration. Fixed and listed in revision 55; `SS-55` marked moot.
- V-7 (MINOR): `migrate --json` was unspecified. Fixed in the §6.2 row.
- V-8 (MINOR): three output defects of `migrate`. Fixed and pinned by
  `TestReportNamesEveryOutcome` and the fresh-clone test.

## Pass 2 — V-2 to V-8 confirmed fixed; 3 new MINOR

- N-1: the reference quoted §8.5's removed phrase. Fixed.
- N-2: the fragment's branch had no test. Fixed (`TC-SCAF-67`, the two
  legs; both legs go red when the branch is removed).
- N-3: files of another task in the working tree. Not staged with this
  change.

Deterministic results of pass 2: all 20 edits applied exactly (applying
them to the previous spec reproduces the new one byte for byte);
`check-test-design.py`, `check-hook-fence.sh`, `check-plugin.sh` exit 0;
`go test` ok on six packages. Not checked live: the interrupted-mark
refusal on a real database file (covered by
`TestGateRefusesAnInterruptedMigration`).

## Put to the owner

Two decisions were refined after the ruling of 2026-10-09 and are
recorded in the proposal's Ratification section:

- Decision 2: `load` keeps building an older dump. The ruled text refused
  it, which would leave a clone holding a current database and a pulled
  older dump with `load --force` refused and `migrate` finding nothing to
  migrate in the database.
- Decision 5: the plugin-free hook prints the refusal as the plugin's
  script does.
