# Three risks named after the S3 cutover: validation

**Question.** The session that landed phases 2 and 3 of the plugin epic
(commits `eba5736` … `864d99a`, spec 3.169–3.171) named three
architectural risks outside its scope. On the owner's word of 2026-10-03,
three fresh-context researchers validated them, one per risk, each given
the risk as a claim to test and free to answer "deliberate", "already
guarded" or "drop". The key facts below were re-checked in the main
session against the cited source at `864d99a00670`. The owner ruled on
2026-10-03; the last section records what was filed.

## Risk 1: `claude_md` names the root file only

**Verdict: real; nothing shows it was decided.** R18 reads
`adopt.instruction_host` as "the file its value names exists and carries
the selftracked section" (`docs/v0-spec.md:3428`); the spec names no file
for `claude_md`. The code maps the value to the repository-root file
alone (`internal/verify/install.go:206-210`, `"claude_md": "CLAUDE.md"`),
while the adoption skill offers either home — "append to the
repository's `CLAUDE.md` (or `.claude/CLAUDE.md`)"
(`plugin/skills/init-tracker/SKILL.md:241`) — and its closing `git add`
names the root file only (`plugin/skills/init-tracker/SKILL.md:424`).
`internal/verify/install_test.go` holds no `claude_md` case. No
proposal, ADR or research document weighs the two paths.

**What an adopter gets** (derived from `install.go:218-231`, not run):
with the section in `.claude/CLAUDE.md` and `claude_md` recorded, R18 is
red with "CLAUDE.md is missing or unreadable", and re-running the stage
does not cure it; recording `plugin_only` instead is green, misstates
where the instructions are, and takes the file out of R18's sight. This
repository is in the second state.

**Options.** (A) `claude_md` accepts either path — about ten lines in
`install.go`, test cases for root only, `.claude/` only, both, neither
and no section, and the skill's `git add` staging the file that was
written; no vocabulary or schema change. Naming the two files in R18's
row is a spec sentence, so a full-class proposal (a light one may not
touch code, `openspec/README.md`). (B) A separate vocabulary value —
widens a closed vocabulary. (C) The skill offers the root file only —
the cheapest, and it leaves this repository on `plugin_only`. (D) Leave.

**Recommendation.** (A), before v0.1.0. The defect lies inside the
object of the story's critic round (task #386 — the FULL round over
story S3, which reviews the skill, R18's code and the applied text), so
it is put to that round as a question rather than fixed ahead of it.

## Risk 2: the schema's seed comment names the old roots

**Verdict: real, narrower than named, and a home exists.** The comment
`internal/schema/ddl.sql:36-40` and its copy in the spec
(`docs/v0-spec.md:2319-2323`) list the seeded roots as `docs/research`,
`docs/decisions`, `work`, `work/runs`, `work/reports`; since `eba5736`
`init` seeds them under the instance (`internal/scaffold/scaffold.go:51-60`).
"documented in PROMPT.md" is imprecise rather than false: `init` no
longer generates that file, the plugin carries it.

The file is byte-pinned comments included: `TestDDLIsByteStable`
(`internal/schema/schema_test.go:114`) pins its digest, and the loader
compares the dump's DDL block byte for byte, so editing the comment now
is a schema version in disguise. The schema-fence gate strips comments,
so the spec's copy alone could be edited — and would then differ from
the file it quotes, with nothing gained.

Task #396 — the open list of `ddl.sql` comment corrections that wait
for the next schema version (epic `schema-review`, story S4) — is the
home; its note lists six items and not this one. Two unpinned texts
carry the same five arrows: the path-dictionary card of the entity-state
reference (`docs/v0-entity-state-reference.md:2999-3003`) and test case
TC-PATH-01 (`docs/v0-test-design.md:2897`).

**Recommendation.** Add the comment to #396 as its seventh item; no
edit before the bump. The two unpinned texts are correctable at any
time: the test-design row lies inside the round's object (the riders),
the reference card rides Risk 3's pass.

## Risk 3: the E-SCAFFOLD card models the pre-plugin scaffold

**Verdict: real and declared.** The reference's Revision 49 entry says
the plugin amendments 3.166–3.171 "are **not carried by this pass** —
the E-SCAFFOLD card still models the pre-plugin member set"
(`docs/v0-entity-state-reference.md:880-881`). The researcher counted
about 120 of the card's 162 lines (from `:4072`) as contradicting the
current spec, and about five stale passages outside the card; those
counts were not re-derived in the main session. The reference is a
derived document that states the revision it is read against, so it may
lag; no gate, script or plugin file reads it. The test design does:
its section 5.7 cites the reference's §7.7 (`docs/v0-test-design.md:3585`)
while its revision 102 already re-points the TC-SCAF rows at the plugin,
so the two disagree today.

No open task holds the work. #400 (version enumerations that stop at 2),
#401 (test-design rows citing a section the reference lacks) and #402
(no card for the journal and the telemetry verb) touch the same file and
not this card.

**Cost.** The pass for #403 changed 57 lines of the reference (`864d99a`); the
pass for #394 changed 513 (`e5fe220`). "About an hour" holds for shrinking the card to the
members `init` still writes (the instance's roots, its ignore file); a
rewrite that also models the plugin's files is larger. Which of the two
the card becomes changes what the oracle covers, which is a choice.

**Recommendation.** A task now; the pass after round #386 closes (the
round may change the 3.166–3.171 texts, and a pass before it risks a
second one), taken together with #400 and #402.

## What was filed (owner's rulings of 2026-10-03)

- Risk 1: nothing filed — carried to round #386 as a question.
- Risk 2: appended to #396's note as its seventh item.
- Risk 3: #427 — the E-SCAFFOLD pass, run after round #386 closes. The
  owner chose the shrunk card: it models what `init` still writes, and
  the reference does not model the plugin's files.

## Not checked

- Risk 1's two verify outputs were derived from the code, not run.
- That `strk verify` ignores the DDL comment is inferred from the
  comment sitting between statements.
- The 120-line and five-passage counts of Risk 3; the wall-clock cost of
  either earlier pass.
