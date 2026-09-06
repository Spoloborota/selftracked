<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# pilot-rework impact on the adoption/installation surface

Salvaged verbatim from a sonnet subagent's final message (2026-09-02; its Write was refused by the harness). Main-loop note: not yet re-verified line by line.

- Date (UTC): 2026-09-02 20:39:42 (`date -u`)
- Dump anchor: `4eae796` (`git log -1 --format=%h -- .selftracked/dump.sql`)
- Method: read-only — `bin/selftracked epic show pilot-rework`, `bin/selftracked list --epic pilot-rework`, `bin/selftracked show <id>` for every task; `git log --oneline -30` / `git show --stat <sha>`; `ls openspec/changes/`; grep of `docs/v0-spec.md` and `internal/scaffold/*.go` / `internal/scaffold/templates/`. No write verb, no git mutation.

## Bottom line

As of `4eae796`, the only pilot-rework work actually **landed** in git is story S1 (#236, #237), and neither applied amendment touches `init`, the scaffold templates, the SessionStart hook, or `prime`'s output shape — commit `fbff33b`'s own message states "no code, schema, verb or verify-rule change." **Every task that touches the adoption/installation surface (S4's #230/#231, S5's #232/#233, S6's #234/#235) is still NEEDS-TRIAGE / PLANNED, with no draft amendment proposal in `openspec/changes/` yet** — confirmed via `ls openspec/changes/`, which contains only two pilot-rework-authored proposals (`r5-reachable-not-merely-resolvable`, `import-fidelity-is-audited-not-assumed`), both already applied. No proposal directory matches preserve-path, hooksPath, staged-init, or hook-exit-semantics topics.

## Table 1 — stories/tasks with adoption-surface impact

- S1 DONE (#236, #237): applied in `fbff33b`/`cfae103`, docs/verify-rule only, **no adoption-surface impact**.
- S2 IN-PROGRESS (#239, #240, #241, all OPEN): importer internals, **no adoption-surface impact**.
- S3 PLANNED (#238, #242, both NEEDS-TRIAGE, plus #247 parked): import contract/events, **no init/scaffold impact**, relevant only if a plugin offers an import path.
- **S4 PLANNED — directly hits adoption surface:**
  - **#230** NEEDS-TRIAGE: `init` preserve-path drops the template's `permissions.deny`; installed PROMPT.md then falsely asserts it exists. Not yet drafted.
  - **#231** NEEDS-TRIAGE: `core.hooksPath` activation is machine-local, documented in no committed file. Not yet drafted.
- **S5 PLANNED — directly hits adoption surface:**
  - **#232** NEEDS-TRIAGE: `verify` insensitive to install completeness (all install-class rules advisory).
  - **#233** NEEDS-TRIAGE: SessionStart hook exits 0 in every branch; headless `prime` delivery unproven. Task explicitly flags: "a non-zero exit on the failure branch changes adopter-visible behavior and would travel as an amendment." Research not started.
- **S6 PLANNED — largest planned change to the adoption surface:**
  - **#234** NEEDS-TRIAGE: redesign `init` as staged install — (1) everything generated goes inside `.selftracked/` only, nothing lands in target root uninvited; (2) agent-run layout-setup stage using the path dictionary (`paths set`/`move`); (3) integration-decision stage (e.g. absorb AGENTS.md into the target's own CLAUDE.md). Owner-ruled direction 2026-08-31, not designed, not amended. Explicitly notes constraints: STATE.md location wired into pre-commit hook/gitignore; PROMPT.md/AGENTS.md cited by scaffolded rules; relocation must stay verb-driven.
  - **#235** NEEDS-TRIAGE: research extending the path-class taxonomy, feeds #234 stage 2.
- S7 PLANNED (#245 stale confidentiality guard — local only; #246 bounded failure-mode research — none yet, could surface new adoption tasks).
- #250 (parked, NEEDS-TRIAGE): spec's "story DoD is PROMPT.md-enforced" claim doesn't match actual PROMPT.md content — minor, not install mechanics.
- #248 (IN-REVIEW): local checkout missing two git objects in unpushed range; repo-integrity issue in this checkout only, reconstruction prepared but not run per its note; not an adoption-surface defect.

## Table 2 — per scaffolded artifact

| Artifact | Today | Planned change | Landed? |
|---|---|---|---|
| `.claude/settings.json` SessionStart hook | Template `internal/scaffold/templates/claude_settings.json:2-3` (`permissions.deny` block); preserve-path warning logic `internal/scaffold/scaffold.go:336-375` prints only the `SessionStart` member (scaffold.go:361 comment), never the enclosing `permissions.deny` | #230 (print deny block too, or make PROMPT.md conditional); #233 (exit-code semantics) | No |
| `core.hooksPath` activation | `internal/scaffold/activate.go:19-81` (takeover command at :62); spec `docs/v0-spec.md:3234-3237` | #231 (undocumented, machine-local; candidates: name it in PROMPT.md/AGENTS.md, or `init` re-detects) | No |
| `.claude/skills/selftracked/SKILL.md` | Template `internal/scaffold/templates/claude_skill.md` | Not named directly; implicitly swept into #234's relocation | No |
| `.claude/rules/selftracked.md` | Template `internal/scaffold/templates/claude_rule.md` | Same — implicit in #234 | No |
| `PROMPT.md` | Template `internal/scaffold/templates/PROMPT.md`; spec layout `docs/v0-spec.md:3075` | #230 (false deny-list claim); #250 (parked, DoD-enforcement wording); #234 stage 3 (relocate/absorb) | No |
| `AGENTS.md` | Template `internal/scaffold/templates/AGENTS.md`; today dropped at target root per #234's own note | #234 stages 1/3 | No |
| Tracked git hooks `.selftracked/hooks/` | Spec `docs/v0-spec.md:4197` cites `internal/scaffold/templates/hooks/pre-commit` | Not directly named; #232 could raise R11 from advisory to hard gate — no design yet | No |
| `prime` output shape | Spec §11.1, `docs/v0-spec.md:3518-3552` | #233 — headless delivery unproven, research not started, no shape change proposed | No |
| Binary lookup | Not touched by any pilot-rework task read | Out of scope — belongs to sibling epic `plugin-distribution` (#229), which pilot-rework's own epic description defers ("the repeat pilot itself is a separate future epic") | N/A |
| Import/adoption flow | Spec §10, `docs/v0-spec.md:2433`; migration guide `docs/migration-guide.md` §9 (added by `fbff33b`) | S1 landed (docs/verify-rule prose only); #238/#239-242/#247 still open, importer-internal | S1 partial |

## Section 3 — open decisions a plugin design must not pre-empt

1. **#234 staged-init redesign** — direction only, not designed: whether generated files land flat at target root or exclusively under `.selftracked/`, and whether AGENTS.md merges into the target's own CLAUDE.md. A plugin hardcoding today's flat-root layout risks being built against a layout pilot-rework intends to remove. Task itself names #229/plugin-distribution as related.
2. **#233 SessionStart hook exit-code semantics** — whether the hook moves off always-exit-0 is unresolved and explicitly amendment-gated as adopter-visible.
3. **#231 hooksPath activation documentation/detection** — mechanism (committed doc vs. `init` re-detection) undecided.
4. **#230 preserve-path recipe fix shape** — "print more" vs. "make PROMPT.md conditional" undecided; either changes what a plugin should assert to users about install completeness.
5. **#232 verify's install-completeness sensitivity** — whether install-class rules move from advisory to hard gate, affecting whether `verify` is a reliable install-success signal for a plugin.
6. **#235/#234 stage-2 taxonomy** — the five seeded root classes are subject to change; don't hardcode them as final.

## Unverified / not checked

- Whether an uncommitted draft proposal exists outside `openspec/changes/` for any of #230-#235 — UNVERIFIED (only committed state inspected).
- Full content of `claude_skill.md`, `claude_rule.md`, `AGENTS.md`, `PROMPT.md` templates — only existence/paths confirmed via `ls`, not read line-by-line.
- Whether #248's prepared reconstruction has since been run by the owner — UNVERIFIED; status read was IN-REVIEW.
