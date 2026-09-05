# Options research: `production_globs` for non-Go repositories (#223)

Task `#223`: "Document `production_globs` for non-Go repositories and
consider prompting at init." Origin:
`docs/research/2026-08-30-v0-state-and-direction.md:150-156`, carried into
§3.3 as an adoption barrier (`docs/research/2026-08-30-v0-state-and-direction.md:211-212`).

## 1. What it is today

Seeded at `internal/schema/schema.go:173`: `{"production_globs",
"internal/** cmd/**"}`. Spec states the same default in the DDL comment
(`docs/v0-spec.md:1985`) and says seeding is mandatory, not optional
(`docs/v0-spec.md:3515-3519`: `init` "seeds ... the three configuration
keys at their §5.1 defaults"). Domain: "whitespace-separated parseable
globs, the empty value being the sanctioned opt-out"
(`internal/configdomain/configdomain.go:31`), enforced by
`ParseableGlobs`/`FirstUnparseableGlob`
(`internal/configdomain/configdomain.go:63-78`) at `config set`
(`internal/verb/dict.go:657-668`) and at `load`
(`docs/v0-spec.md:2719`, `:3301-3308`). `selftracked config ls` on this
instance prints `production_globs = internal/** cmd/**`.

**Sole consumer**: the `post-commit` hook, not a `verify` rule (R10 is
unrelated — an epic idle-window check, `internal/verify/rules_fs.go:476-541`).
Matcher (`internal/scaffold/templates/hooks/post-commit:9-40`, quoted at
`docs/v0-spec.md:3743`), `$globs` read from `selftracked config ls`
(`internal/scaffold/templates/hooks/post-commit:19`):

```sh
touched_prod=0
if [ -n "$globs" ] && [ -n "$files" ]; then
  for f in $files; do
    for g in $globs; do
      case "$f" in $g) touched_prod=1 ;; esac
    done
    [ "$touched_prod" = 1 ] && break
  done
fi
```

It warns (yellow, stderr, exit 0 always — `docs/v0-spec.md:3741-3743`,
INV-434 at `internal/scaffold/templates/hooks/post-commit:9`) when a commit
touches a `production_globs` path with neither `#NN` nor an epic slug in
its message. Set via `config set production_globs VALUE`
(`docs/v0-spec.md:2719`); empty/whitespace is the sanctioned opt-out
(`internal/verb/pipeline.go:459-470`, `docs/v0-test-design.md:2775-2776`).

## 2. What breaks for a non-Go adopter

`touched_prod` starts `0` and flips to `1` only inside the `case` match. If
no file in the commit matches any glob, the guard is never entered and the
hook prints nothing, exit 0
(`internal/scaffold/templates/hooks/post-commit:3-4`). **An empty match set
is silent, never over-firing** — matches the origin research's framing
(`docs/research/2026-08-30-v0-state-and-direction.md:154`).

Confirmed experimentally (throwaway `git init`'d directory outside the
tracked tree, deleted after): `selftracked init` in a repo holding
only `src/main.py` and `README.md`, `production_globs` still `internal/**
cmd/**`, then a commit touching only `src/main.py` with message "add python
source, no task ref". `sh .selftracked/hooks/post-commit` printed no
warning and exited 0; `selftracked verify` reported `verify full: 0
violation(s), 0 advisory`. A Python/TypeScript/Rust/docs-only repository
whose paths never match the default gets a permanently, silently disarmed
untraced-production-commit check — the same silence the spec treats as
legitimate for a deliberate opt-out (§6.2), but here it is an accident of
the default.

**Related, distinct, out of scope here**: `#263` (NEEDS-TRIAGE, filed
2026-09-03 from a pilot walkthrough): the unquoted loop `for g in $globs`
(`internal/scaffold/templates/hooks/post-commit:23`) lets the shell
pathname-expand each glob word, so `internal/**` becomes a literal existing
subdirectory name when one exists — also silencing the warning, regardless
of stack, and a separate amendment. Doesn't change this diagnosis (the
vacuous-default case fires even with a correctly quoted matcher) but shows
the matcher's failure modes compound.

## 3. Pilot evidence

`grep -rn -i 'production_globs\|globs' docs/research/*.md .selftracked/dump.sql`
finds no rehearsal report of the non-Go-default going silent — only `#263`
above (`.selftracked/dump.sql:659`, `:2214`), the matcher bug, not the
default-value gap. Neighbours, same origin-research batch
(`docs/research/2026-08-30-v0-state-and-direction.md:187-212`): `#222`
(settings.json merge/warn) is **DONE** (fired live in the S2 rehearsal);
`#224` (single-writer/no-merge-driver disclosure) and `#225`
(uninstall/rollback) are **OPEN**, undecided; `#226` (first tagged release)
is **OPEN**, sequenced after push/adoption, unrelated to globs. None touch
`production_globs`; #223 has no recorded dependency on them.

## 4. Options

**(a) Documentation only** — README/PROMPT.md paragraph with a per-stack
glob-set table (Go, Python, TS/JS, Rust, Java/Kotlin, docs-only) and the
`config set` command. Placement: README.md has no configuration section
today (`grep -n "^## " README.md`: Why/What it is/Quick start/Design
record/Contributing/License); Quick start is `README.md:59-82`, ending
right before `## Design record` at `README.md:84` — a new subsection fits
there. Generated `PROMPT.md`'s config line is
`internal/scaffold/templates/PROMPT.md:249` (mirrored at this repo's own
`PROMPT.md:249` and golden `internal/scaffold/testdata/golden/PROMPT.md:249`);
a per-stack table would sit in a paragraph near it. **Prevents**: an
adopter never being told the default is Go-shaped. **Tier**: docs-only, no
spec text change, no code. **Effort**: small.

**(b) Stack detection at `init`** — write a matching default when
`go.mod`/`pyproject.toml`/`setup.py`/`package.json`/`Cargo.toml`/`pom.xml`/`build.gradle`
is present. Contradicts current spec text directly: `docs/v0-spec.md:3515-3519`
says `init` seeds keys "at their §5.1 defaults" (singular, fixed) —
needs a §5.1/§9 amendment before code lands (full review: changes verified
behavior at `docs/v0-spec.md:3517` and `:1985`). Code: insertion point is
`writeScaffold` (`internal/scaffold/scaffold.go:101-116`), a probe step
beside `buildOrRefresh` (`:142-160`) before `buildDatabase`
(`:207-224`) writes the currently-static `seedRows`
(`internal/schema/schema.go:169-183`); `internal/configdomain` needs no
change. Tests: the golden fixture pins the current default
(`internal/scaffold/testdata/golden/.selftracked/dump.sql:339`) and would
need per-stack variants; fixed-string assertions in
`internal/load/fuzz_meta_test.go:186` and `internal/load/meta_test.go:159`
would need a second case. **Prevents**: the silent-vacuous case with no
adopter action. **Effort**: medium (probe step, multi-stack priority order,
amendment, golden/fuzz updates).

**(c) Interactive prompt at init.** `init` takes only `--force`/`--json`
(`internal/scaffold/verb.go:16-23`), reads no stdin, and is deterministic
by design (`internal/scaffold/scaffold.go:82-116`). Spec reserves
interactivity for a future version: "unenforced ... until the v0.1
interactive protocol" (`docs/v0-spec.md:4367`) — the only hit from `grep -n
-i -E 'interactive|prompt the|stdin|non-interactive' docs/v0-spec.md
docs/decisions/*.md`; no ADR mentions it. **Excluded by spec's stated v0
scope** — not a fork.

**(d) A `verify` warning when the glob set matches zero repository files.**
No such rule exists (`internal/verify/rules_fs.go` has no
`production_globs` reader). New `verify` rule: full-review code plus a
spec amendment adding a rule to §7's catalog. Different mechanism than
(a)/(b): flags an already-configured mismatch after the fact rather than
the unseen default. "Matches zero files" is a *legitimate* state for a
deliberate opt-out (`docs/v0-spec.md:2719`), so the rule must distinguish
opt-out (silent) from configured-but-never-matching (warn) — undecided
design question. **Effort**: medium-to-large.

## What the evidence settles, and what survives

- **(c) excluded by spec** (`docs/v0-spec.md:4367`) — closed, not a fork.
- **(a) is spec-amendment-free and lowest-risk**; nothing argues against
  doing it regardless of what else is chosen.
- **(b) and (d) are independent of (a) and of each other** — (b) fixes the
  unseen default, (d) catches later drift. Both need spec amendments and
  full-review code; neither is contradicted by an ADR or by pilot evidence
  (no live non-Go-default incident found, only the unrelated `#263` bug).
- **Fork surviving for the owner**: do (a) alone (fastest, closes #223 as
  documentation), or pair it with (b) and/or (d) (closes the underlying gap
  at full-review cost and a spec amendment each). The evidence does not
  resolve this scope/cost trade-off. Recommendation: land (a) now against
  #223's stated ask; file (b) as a separate follow-up if the owner wants
  the default itself fixed rather than documented; consider (d) alongside
  a `#263` fix since both touch the same hook/rule surface.
