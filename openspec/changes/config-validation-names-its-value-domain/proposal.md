# Change: configuration-value validation accepts spellings and empty values the oracle's cell excludes

Status: **accepted** · ratified 2026-08-09 by the owner (task #100) · applied rev 3.55 spec-side (stabilization S6; code routed as a task) · raised 2026-07-27 by the phase-2 second-pass
divergence audit (epic `stabilization`, story S5; the second-pass audit
document under docs/research/ carries the finding and its adjudication)
· review tier FULL (plan §5, D-EP7) · owner ratification pending.

## Proposal (adjudicated second-pass finding)

Target: docs/v0-spec.md §10 verb table, the `config` row (the clause "values validated: idle_days/prime_cap positive integers, production_globs parseable globs"), with the mirrored sentence in docs/v0-entity-state-reference.md §6.4 field 3 following it. Delta, two sentences the spec currently lacks. First, say what `config set` does with a non-canonical spelling: the validator is Atoi's grammar, so `+5` and `007` are accepted and stored verbatim, and verify's R10 reader cannot distinguish them from `5` and `7` — the spec must either require canonical decimal on write (refusing a sign or a leading zero) or state that the stored spelling is not canonicalized, so that the "no verb could have written that" tamper argument is not silently claimed for configuration values. Second, decide the empty case: an empty or whitespace-only `production_globs` passes validation and disables the post-commit untraced-commit warning entirely, which the reference names as that key's single consumer — the spec must say whether emptiness is a sanctioned opt-out (and if so, that the warning is then silent by configuration) or a refused value. Neither point is a deviation from a written rule; both are silences that the reference's attribute cell reads as already settled.

## Evidence anchor

internal/verb/dict.go:297-303, re-read this run: "n, err := strconv.Atoi(v)" / "if err != nil || n <= 0 {" — Atoi admits a leading sign and leading zeros, and configSet stores the value verbatim (dict.go:342-343, `UPDATE meta SET value = ? WHERE key = ?`). At dict.go:288 the production_globs validator is "for g := range strings.FieldsSeq(v)", which yields zero elements for an empty or whitespace-only value, so path.Match never runs and it returns nil. Oracle cell: docs/v0-entity-state-reference.md:1546-1555; same wording in docs/v0-spec.md:847. internal/verify/rules_fs.go:316 re-parses with the same Atoi.
