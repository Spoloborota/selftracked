# Three risks named after #387 landed: validation

**Question.** The session that landed amendment
`the-ignore-file-lives-in-the-instance` (spec 3.164, commits `7ab4e3f`
and `3d9513a`) named three architectural risks outside its scope. On the
owner's word of 2026-10-02, three fresh-context researchers validated
them, one per risk, each given the risk as a claim to test and free to
answer "deliberate", "already guarded" or "drop". The key quotes and
figures below were re-checked in the main session against the cited
source at `3d9513a`; the second risk's finding was reproduced by the
researcher on a throwaway tracker. The owner then ruled on each; the
rulings are recorded here by meaning.

## Risk 1: `make build` leaves `bin/strk` stale

**Verdict: real.** Only the `binaries` target wrote `bin/strk`
(`Makefile:30-31` at `3d9513a`); `build` compiled the packages and wrote
no binary. Every caller of the tool in this checkout — the generated git
hooks, the SessionStart hook, the session's own commands — runs the
`strk` on `PATH`, which is `bin/strk`. No tracked instruction said to
rebuild before testing; the README names `make binaries` only as the
build-from-clone route (`README.md:80`). The session that named the risk
had observed the trap itself: after `make build`, `strk verify` reported
the behaviour of the previous day's binary.

Options weighed: a sentence in the contract or the agent's memory
(cheap, rests on an agent reading it); a Makefile dependency (every
compile rewrites the live binary — which `gates` already does at its
end); a staleness probe in the hook (contradicted: the hooks are
generated for adopters, and a release binary has no source tree beside
it).

**Ruling: the dependency.** A change to functionality rebuilds the
binary by construction, never by an agent's decision. Landed as task
#404 (commit `da2d070`): `build` and `test` depend on `binaries`.

## Risk 2: the `STATE.md` rename crosses a filesystem

**Verdict: real as a failure, not as a gap.** The renderer now stages
inside the instance and renames to the repository root
(`internal/derived/derived.go:263`). With `.selftracked` a symbolic link
to a RAM disk, `strk state` exits 2 with `write STATE.md: rename …
cross-device link` and leaves the previous `STATE.md` in place; a link
on the same filesystem works. But `git` cannot track the dump through
such a link (`git add .selftracked/dump.sql` refuses "beyond a symbolic
link"), so the layout cannot hold a tracked tracker at all, and the
specification already states the one-filesystem precondition and calls
the failure the state stage's ordinary write error
(`docs/v0-spec.md`, §9, "one filesystem, the instance being a directory
of the checkout"). Before `3d9513a` the renderer staged beside its target,
so the exposure is new; nothing it protects is reachable.

**Ruling: none needed** — the specification ratifies the behaviour; the
risk dissolves.

## Risk 3: the `adopt.gitignore` vocabulary drifted from its meaning

**Verdict: partly real.** `merged` now records that the instance's
ignore file is in place, and `declined` is a value no run produces
(`internal/configdomain/configdomain.go:104`). The session's premise
that "a stored value changes only with a schema version" is not a
specification clause: §6.2's "closed list per schema version" governs
the key set, and the value vocabulary is one unversioned map that the
load door applies to dumps of every version (`internal/load/meta.go`,
`validateAdoptValue`). A rename therefore needs per-version value
vocabularies first, then a migration step over stored rows (this
repository stores `merged`; the migration corpora hold only the empty
seed); an alias collides with verbatim storage. Inert values already
exist in these keys (`adopt.binary_channel` has no predicate), so the
drift is a reading problem, not a correctness one.

**Ruling: a light amendment now and a rider later.** §6.2 says what the
two values record (amendment `merged-means-the-instance-file`, spec
3.165, commit `40e129a`); the rename rides the next schema version as
task #405 under story S4 of epic `schema-review`.

## Outcome

Two risks closed in this pass (#404 landed; the light amendment
applied), one dissolved. A fourth question the owner raised the same
day — a plugin updated through the marketplace while the installed
binary stays old — is new scope for the plugin epic and is researched
separately; its document follows.
