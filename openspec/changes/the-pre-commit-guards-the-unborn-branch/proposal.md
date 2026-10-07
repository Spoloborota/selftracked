# Change: the pre-commit guards the unborn branch

Target: `docs/v0-spec.md` at revision 3.184 — §9's generated `pre-commit`
listing and §1's history (two edits). Revision bump: **the next free
revision** at application. Size class **full** (the hook template, its
golden and installed copy, a hook test). Task **#425**, epic
`plugin-implementation`, story S4.

## Rationale

The first commit of a repository has no `HEAD`, and the generated
pre-commit's last line, `strk stale --since HEAD || true`, then prints the
verb's `git` refusal as one JSON line on stderr — the commit still exits 0
(`docs/research/2026-10-03-three-risks-after-411-validated.md`, "Risk 1";
reproduced 2026-10-05 in a scratch repository: `{"error":{"code":"git",
"message":"git diff --name-only HEAD failed: fatal: ambiguous argument
'HEAD' …`). The verb's refusal is spec-stated and stays (§6.1: git's
failure is the tool's own diagnostic); the gap is the hook, which asks a
question the repository cannot yet answer. The owner's word to file the
risk as #425 was given on 2026-10-03 (the same document, "Risk 1 — filed").

## Inline delta

### Edit 1 — §9, the generated `pre-commit`

Before:

```
echo "strk: staged refreshed dump.sql + STATE.md" >&2
strk stale --since HEAD || true
```

After:

```
echo "strk: staged refreshed dump.sql + STATE.md" >&2
# An unborn branch has no HEAD and no commit range to judge: no stale run.
if git rev-parse --verify -q HEAD >/dev/null 2>&1; then strk stale --since HEAD || true; fi
```

### Edit 2 — §1, revision history

Before:

```
(rev 3.184) → this revision.
```

After:

```
(rev 3.184) → the pre-commit guards the unborn branch: no `stale` run, and
no JSON git error, on a repository's first commit
(`the-pre-commit-guards-the-unborn-branch`, §9; epic
`plugin-implementation`, story S4, task **#425**)
(rev the next free revision) → this revision.
```

## Code and goldens that land with the text

- `internal/scaffold/templates/hooks/pre-commit`: the two lines of Edit 1
  (fenced to §9 by `check-hook-fence`); the scaffold golden and this
  repository's installed copy follow (`check-copies`).
- `internal/scaffold/hookscript_test.go`: the stub's `stale` can leave a
  marker; a test runs the hook on an unborn branch (no marker, exit 0, no
  `ambiguous argument` on stderr) and again after the first commit (the
  marker is there).

## Status

Accepted on the ruling below; applied 2026-10-05 as revision 3.185 by the
commit that carries this proposal, text and code in one commit. Size class
**full**. Tier **FULL** (a generated hook, `.claude/critic-lenses.md` §0),
held as round #461 (round held:
docs/research/2026-10-07-461-critic-round-outcome.md). The applied text
and code were re-derived by an independent verifier before the commit
(outcome in the applying commit's message).

## Ratification

Owner's word, 2026-10-03, by meaning: Risk 1 of the research document is
filed as #425, option (a) — a guard in the hook before the `stale` line,
with the template, the golden, the installed copy and the §9 listing
changing together and a hook test for the unborn case. Beyond that word,
this text decides: the guard is `git rev-parse --verify -q HEAD`, the one
git question that tells an unborn branch from a born one.
