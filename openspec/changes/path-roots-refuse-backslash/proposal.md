# Change: a path root containing a backslash is refused at every door

Status: **accepted** · accepted by delegated ruling under the PO #139
autonomous regime 2026-08-10, overridable until push · raised 2026-08-09 by
the S2 close round's mutation-proof work and filed as task #149 (epic
`hardening`) · applied the same day (spec rev 3.71 → 3.72; code and tests
ride the same landing) · review tier FULL (plan §5, D-EP7)

## Proposal

Target: `docs/v0-spec.md` §5.2's root-bound clause — the sentence the
amendment `path-roots-are-bounded-to-the-repository` added, which enumerates
the shapes every door writing `path_dictionary.root` refuses (absolute,
`..`-escaping, cleaning to `.`) — with the same enumeration in §6.2's `paths`
row extended to match, because the two are one list in two places and a spec
that contradicts itself is worse than a spec that is silent. The mirror into
`docs/v0-entity-state-reference.md` §6.1/§6.3 travels separately, as rev
3.51's own mirror did.

Delta, one sentence: a root containing a **backslash anywhere** is refused at
every door as well. `\` is a path separator on Windows and a legal byte
inside a file name on unix, so one stored row names one directory on one
platform and a different one on another — and the column's forward-slash
normal form cannot tell the two readings apart, because `filepath.Clean` on
unix leaves the byte alone while on Windows it has already become a
separator. A byte whose meaning flips with the platform cannot enter a
portable dictionary.

The fork this closes was stated by #149 as two options: refuse at the doors
(portable-strict), or state the platform-local reading in §5.2. The refusal
is chosen because the column's other three shapes are already refusals rather
than documented quirks, and because a documented quirk is not enforceable —
`verify` R2 would have no way to report a row whose meaning is correct on the
machine that wrote it and wrong on the machine that reads it.

The bound lives in `internal/pathroot`, which `paths set`, `paths move` and
`import` share through `boundRoot`, so the refusal reaches all three doors as
one predicate and `verify` R2 reports a legacy row carrying the byte the same
way it reports the other three shapes. The refusal is lexical and tests the
RAW argument, before cleaning: a cleaned value has already lost the
distinction on Windows.

## Evidence anchor

Reproduced against the pre-fix binary in a scratch instance, 2026-08-10, all
three doors at exit 0:

    $ selftracked paths set bs 'a\b'
    bs -> a\b
    $ selftracked paths move bs2 'x\y'
    bs2: work/ok -> x\y
    $ selftracked import --file corpus.json --legacy      # root "p\\q"
    imported 1 path(s), ...
    $ grep 'INSERT INTO path_dictionary' .selftracked/dump.sql
    ... VALUES ('bs', '', 'a\b', 0, '');
    ... VALUES ('bs2', '', 'x\y', 0, '');
    ... VALUES ('impbs', '', 'p\q', 0, '');

Code, read this pass: `internal/pathroot/pathroot.go` — `Clean` is
`filepath.ToSlash(filepath.Clean(raw))`, and `Bound` switches on the cleaned
value over `.`, absolute and `../` only, so no shape in the package examines
a backslash. `internal/verb/dict.go`'s `boundRoot` is the single call site
the three doors share (`pathsSet`, `pathsMove`, `insertPaths`).
