# Change: a repeated --status flag is silently overwritten with no leftover/usage refusal

Status: **accepted** · ratified 2026-08-09 by the owner (task #100) · applied rev 3.62 (stabilization S6) · raised 2026-07-27 by the phase-2 second-pass
divergence audit (epic `stabilization`, story S5; the second-pass audit
document under docs/research/ carries the finding and its adjudication)
· review tier FULL (plan §5, D-EP7) · owner ratification pending.

## Proposal (adjudicated second-pass finding)

Target: docs/v0-spec.md §3.2, the stdlib parsing obligations that docs/v0-entity-state-reference.md §2.1 renders as the dispatcher's shape rules. Delta: §3.2 commits that leftover tokens are "never silently dropped" but says nothing about a flag supplied twice; because flag.Parse consumes every occurrence, a repeated scalar flag is last-wins and completely silent on every verb, read and write alike — `list --status OPEN --status DONE` yields the DONE row at exit 0, and `create --title first --title second` persists only the second title — while an unknown flag or a stray positional exits 2 with a JSON usage refusal. The amendment adds one sentence fixing the contract, either that a repeated flag is last-wins by stdlib inheritance and deliberately not detected, or that a second occurrence is a usage refusal like any other malformed shape, and adds the matching row to the reference's §2.1 table. SS-58 already registers "whether `--status` accepts more than one value" as unstated, so this closes that half of the register; the SS-58 resolution line in docs/research/2026-07-27-model-vs-code-divergence-audit.md should record the repeated-flag spelling alongside the comma-list one it already covers.

## Evidence anchor

internal/verb/tasks.go:418 — `fs.StringVar(&status, "status", "", "filter by status")` — a single scalar binding; Go's stdlib overwrites the target on every Set, so the last occurrence wins by construction. internal/cli/dispatch.go:84-86 — `if extra := fs.Args(); len(extra) > 0 {` / `return nil, false, Usage("%s: unexpected argument %q; usage: %s", name(verb, sub), extra[0], sub.Usage)` — the only leftover-token guard in the dispatch path, structurally unable to fire on a repeated flag because Parse consumes both occurrences and both their values, leaving fs.Args() empty. Both files opened at the cited lines during this run.
