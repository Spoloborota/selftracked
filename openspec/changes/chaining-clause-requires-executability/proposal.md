# Change: R11's chaining clause requires the wrapper to be executable

Status: **accepted** · raised 2026-08-10 by the close critic round of epic
`hardening` story S2 (finding C-3), with the round's empirical
confirmation · continues the addendum of amendment
`r11-requires-the-location-to-exist` (proposal.md:70-74, "mode-blindness,
shared by both predicates"), which the ratified rule narrowed to one
predicate · security-class per the critic protocol §8 (a detection
control that fails open), escalated to the owner accordingly · review
tier FULL (plan §5) · accepted by delegated ruling under the PO #139 autonomous regime 2026-08-10, overridable until push · applied to the spec the same day

## Proposal

Target: `docs/v0-spec.md` §7 (R11's rule text and its variant table).
Delta: the **chaining** clause gains the executable-bit condition the
first clause already carries — a hook file at the effective location
counts as chaining its `.selftracked/hooks/` counterpart only if it is
itself a file git would run, i.e. it carries an executable bit; a
wrapper that references the counterpart without one is reported per hook
exactly like an unchained one, the warning naming the missing mode. The
variant table gains one row: an incumbent location holding both
wrappers, both chaining, both non-executable — must warn.

Why the symmetry is worth a sentence: R11's whole subject is whether the
gate is *live on this machine*, and the executable bit is the only thing
that decides it in either clause. Rev 3.48 already ruled that a
generated hook without the bit "does not satisfy the rule, because git
will not run it" (spec §7 R11); the identical file at an incumbent
location, reached through the chaining clause instead, satisfies the
rule today. The state is not exotic — it is what `cp`, an editor's save,
an unzipped archive, a `git checkout` on a filesystem that lost the mode
bit, or a hand-pasted recipe on a `umask 0022` machine produces — and its
signature is silence: `verify` prints nothing, every commit bypasses the
gate chain, and the operator's only notice was the warning that did not
fire. Fail-open in the direction the rule exists to close, and the fix
is one `Mode().Perm()&0o111` on a path R11 already stats.

The **alternative** is to ratify today's narrowing: state in R11 that
the mode condition is deliberately confined to the location R11 owns
(`.selftracked/hooks`), that an incumbent wrapper's mode is the
operator's business, and record the residue — a non-executable chaining
wrapper reads as an active gate — as accepted, with a named
characterization pin so the silence cannot drift unnoticed. That
alternative has a cost the first does not: it leaves the fail-open state
undetectable by the only control that watches for it, and it does so on
the half of the rule an *operator's own hand* built, which is the half
more likely to carry a mode mistake than the half a verb generates.

Either way the rule should say which it means. Today it says neither:
the ratified text attaches executability to the first clause and is
silent about the second, so both readings are defensible and the code
picked one without a sentence behind it.

Whichever branch is ratified, the pin already exists and travels with
it: `docs/v0-test-design.md`'s `TC-HOOKS-49` (class `char`) records
today's silence, cited to this proposal; on acceptance it is re-pinned
as the amended contract's fixture, and on rejection it stays the
accepted residue's drift guard.

## Evidence anchor

Code: `internal/verify/r11.go:80-91` — `hookFinding`'s `generated`
branch tests `info.Mode().Perm()&execBits == 0` (:81); the else branch,
the chaining clause, reads the file (:88) and asks only
`hookReferences(content, name)` (:89), never the mode. Ratified text:
`docs/v0-spec.md:1162` — "a location that does not exist, exists without
a hook file, or holds one git would not run (no executable bit), is
reported per hook exactly like an unchained one" qualifies the *first*
clause; the chaining disjunct above it says only "contain a hook file
referencing its `.selftracked/hooks/` counterpart".

Empirical, sandboxed 2026-08-10 (temp repositories under `t.TempDir()`,
`GIT_CONFIG_GLOBAL`/`GIT_CONFIG_SYSTEM` redirected to `/dev/null`, no
state outside them): a repository with `core.hooksPath` at an incumbent
`custom-hooks/` holding a `pre-commit` and a `post-commit` that both
`exec .selftracked/hooks/<name> "$@"` at mode 0644, the generated pair
present and executable → R11 returns **zero** findings, though git runs
neither wrapper. Run as
`go test ./internal/verify/ -run TestHookLocationVariantTable` →
subtest `incumbent-chained-wrappers-without-the-executable-bit` PASS
(the case asserts today's silence, so a PASS *is* the confirmation).
The neighbouring subtest `generated-hook-without-the-executable-bit`
warns on the identical mode under the first clause — the asymmetry, in
one table, both directions run.
