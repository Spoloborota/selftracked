# Three risks named after the S4 amendments: validation

**Question.** The session that landed the five S4 amendments of
2026-10-05 (tasks #446, #412, #420, #425, #419; spec 3.182-3.186) named
three architectural risks outside their scope. On the owner's word of
2026-10-05 three fresh-context researchers validated them, one per risk,
each given the risk as a claim to attack. The key facts below were
re-checked in the main session against the cited source at
`134fd9b1e9ba`.

**Answer.** None of the three is what it was named as. Risk 1's premise
is wrong: the two numbers are different facts, and the specification
says so. Risk 2 reproduces, but it is a wording ambiguity that has stood
since the phrase was written, not a regression. Risk 3's premise is
partly wrong: journal records do not double, only a diagnostic counter
does, and that doubling is already documented for the sibling case.
Nothing is started: per the owner's ruling of 2026-10-03 the three go
to the closing S4 round as questions, and only a reproduced regression
would be fixed at once. None is one.

## Risk 1: `since` for schema 3 and the plugin's version pin

**Verdict: premise wrong; a small residue, low severity.** The claim
held that `internal/schema/schema.go:36` (`{3: "0.1.0"}`) and
`plugin/.claude-plugin/plugin.json:4` (`"version": "0.1.0"`) keep one
fact in two places with no gate between them.

They are two facts. The specification defines `since` as "the first
`strk` release that compiles that schema" and "a per-schema constant
that changes only with the schema", "read by §8.6's gate and by `prime`
to name a release and for nothing else, it steers no decision"
(`docs/v0-spec.md:3590-3595`). The pin is the manifest's own release
number: "the pin IS the manifest's `version` ... so one number couples
the plugin and the binary and §8.6's comparison couples the binary and
the schema, nothing else coupling anything" (`docs/v0-spec.md:4854-4857`).
They coincide today only because the first release is the first to
carry schema 3. A patch release moves the pin and never `since`; a
schema 4 shipped in a later release adds a map entry and leaves the
entry for 3 alone. An equality test would fail on the first legitimate
release.

What no gate checks is the residue: that `since[Version]` names the
release that actually first carried the schema. `header_test.go:85-90`
asserts only that the compiled schema names a non-empty release and
that v1 names none; `scripts/check-plugin.sh:199-204` ties the tag to
the manifest version and demands a bump when `plugin/` changed. A
typo'd or stale `since` value would reach every dump header and the
upgrade refusal text, with no decision depending on it.

**Options.** (A) An equality test: harmful, asserts a relation the
specification denies. (A') A tag-time check in `check-plugin.sh`: when
`schema.Version` differs from the previous tag's, require
`since[Version]` to equal the tag; about ten shell lines, fires only on
a release tag in CI; plausibly touches the "nothing else coupling
anything" sentence. (B) Accept-and-document: the specification already
states both meanings and the absence of coupling.
**Recommended: (B); (A') only if the owner wants a guard on the
residue.** Not a question for the round unless the owner wants (A').

## Risk 2: the pre-commit's "not bypassable as RED"

**Verdict: reproduces; a wording ambiguity since 2026-07-20, not a
regression; low severity.** The generated pre-commit tests `STRK_SKIP`
first (`internal/scaffold/templates/hooks/pre-commit:6-10`) and runs
`verify` only afterwards (`:11`), so `STRK_SKIP=1` exits 0 for every
verify outcome, including the rc=2 branch whose message ends "not
bypassable as RED" (`:19`, `:21`; the spec's quoted copy
`docs/v0-spec.md:4557`, `:4559`; the golden copy and this repository's
live hook are byte-identical to the template).

Reproduction, in a scratch tracker whose `db.sqlite` was overwritten
with garbage: `strk verify --fast --quiet` exited 2 with a `corrupt`
error; `git commit --allow-empty -m x` printed the rc=2 message and
exited 1; `STRK_SKIP=1 git commit --allow-empty -m x` printed "WARNING
could not record skip marker" and committed, exit 0. In that state
`strk gate skip-mark` itself exits 2, so the skip is not recorded; the
verb stats only the instance directory (`internal/verb/gate.go:53`),
and the cause of its exit 2 with a corrupt database was not traced.

The phrase's origin is `docs/research/2026-07-24-open-questions-fork-analysis.md:282-288`:
"not-bypassable" contrasts the rc∉{0,1} branch with the RED branch,
whose message advertises "STRK_SKIP=1 bypasses ONCE (recorded)". It is
a message-class distinction, not a claim about the variable; the spec
states the variable's reach elsewhere: "`STRK_SKIP=1` bypasses only
selftracked's own gate" (`docs/v0-spec.md:4501`), and the
needs-newer-binary branch added by task #412 already concedes
"STRK_SKIP=1 commits without the gate, and this strk cannot record the
skip" (`:4555`). The phrase and the `STRK_SKIP`-first order landed in
one commit (`a867774`, S8b); later commits only reuse the phrase or
rename the variable.

**Options.** (A) Reword the two messages so they state what is true
(the branch is not RED and carries no recorded bypass; `STRK_SKIP=1`
still commits, unrecorded): template `:19` and `:21`, the golden copy,
spec `:4557` and `:4559`, the test pins `hookscript_test.go:198` and
`:236`; code and tests, so a full-class amendment. (B) Move the
`STRK_SKIP` check after `verify`: makes the rc≠1 branch genuinely
unbypassable, but a corrupt, busy or missing database then allows a
commit only through `git commit -n`, which records nothing and leaves
only the post-commit stale warning (`docs/v0-spec.md:4581`), and it
blocks the upgrade path on the needs-newer-binary branch; it also
changes the rule the golden-hook test pins. (C) Accept-and-document.
**Recommended: (A) as one full-class amendment, queued to the closing
S4 round as a question; never (B).**

## Risk 3: two copies of the correlation hooks

**Verdict: premise partly wrong; minor, diagnostic-only.** The claim
held that a user who enabled the plugin at user scope and accepted the
two §11.4 members into the repository runs two copies whose events
count twice. Stage 7 indeed checks only the repository's own
`enabledPlugins` (`plugin/skills/init-tracker/SKILL.md:414-418`) and
cannot see a user-scope enablement.

Two copies do run then, but the PreToolUse half writes no event: it
strips any `--x-corr` token and inserts one flag computed from the
payload's ids (`internal/verb/telemetry_hook.go:165-184`), so two
copies yield the same rewritten command and the journal record is
written once, by the `strk` call itself. Only the PermissionRequest
observer counter doubles: each copy appends one byte
(`internal/verb/telemetry_hook.go:304-308`,
`internal/telemetry/observer.go:36-38`), and
`permission_requests_correlated` reads twice the truth. That doubling
is already named for the sibling case, two installed copies of the
plugin (`internal/telemetry/storage.go:45-47`; `plugin/README.md:80-82`),
and not for the plugin-plus-committed-members case. No dedupe or lock
exists. This repository enables the plugin at project scope
(`.claude/settings.json:10`) and is not exposed; the specification never
recommends user scope.

**Options.** (A) Stage 7 also reads the user-scope `enabledPlugins`
before offering the pair: a few lines of skill text plus the §9/§11.4
sentence; a partial guard, since a teammate's own user scope is
invisible to the author's run. (B) Runtime dedupe of the counter: the
only complete guard, breaks the one-byte no-coordination design, costs
code, tests and a full amendment for a diagnostic number. (C) Drop the
plugin's members: not viable, §11.5 needs the dispatcher's handler and
task #420's rationale rests on it. (D) Accept-and-document: one sentence
in the stage-7 offer and in `plugin/README.md` naming the
plugin-plus-members case; light class if the rule does not move.
**Recommended: (D), queued to the closing S4 round as a question.**

## Not verified

Risk 1: how `strk --version` is stamped at release and whether the
scaffold golden test runs under `make gates`. Risk 2: the busy-database
and signal-death branches (only the corrupt-database rc=2 was
reproduced); why `gate skip-mark` exits 2 with a corrupt database when
it opens none. Risk 3: how Claude Code merges two parallel PreToolUse
`updatedInput` results (identical here); whether `claude plugin list`
or the harness offers a skill a plugin-active signal. Noticed beside
risk 3: `strk telemetry status` prints `permission_requests_correlated`
without saying the number inflates under two copies.
