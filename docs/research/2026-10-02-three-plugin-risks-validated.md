# Three risks named with the 2026-10-02 plugin rulings: validation

**Question.** The session that recorded the rulings of 2026-10-02 on the
plugin (per-project enablement, the exact-pin version gate, no plugin
`bin/`, one version and one tag — tracker tasks #406, #408, #409 and the
dissolved #407 and #410) named three architectural risks outside its
scope. On the owner's word of the same evening, three fresh-context
researchers validated them, one per risk, each given the risk as a claim
to test and free to answer "deliberate", "already guarded" or "drop". The
key quotes and figures below were re-checked in the main session against
the cited source at `9a588c1`. No ruling has been given yet; the last
section says what each risk asks of the owner.

## Risk 1: two normative texts contradict each other until #408 lands

**Claim.** The accepted proposal
`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md` and the
rulings disagree in three places — install scope, the `bin/strk` wrapper,
the update channel — and the proposal is still "accepted, not applied".

**Verdict: partly real; medium.** The claim is wrong on two of its three
places and understates the total.

- *Scope* is a silence, not a contradiction: the proposal names no
  scope anywhere (no `--scope`, `defaultEnabled` or "user scope"); the
  user-scope model is implied only by "a session in an unadopted
  repository is the common case for an installed plugin" (Edit 8,
  `proposal.md:391`). The stage list does conflict: stage 1 is **Detect**
  (`proposal.md:267`), while the ruling makes stage 1 "enable the plugin
  in this repository" (`strk show 408`).
- *The `bin/` wrapper* is not in the proposal at all. Edit 7 names no
  directory for the shim; the wrapper was a design element of the #406
  options research, never accepted text.
- *The channel* is a silence: Edit 11 gives a one-way trigger — "the
  plugin version is bumped whenever the binary's version is"
  (`proposal.md:456-457`) — where the ruling is one version, one
  `vX.Y.Z` tag and a `stable` branch rewound by hand (`strk show 406`).

Real contradictions the claim did not name, each already assigned to
#408 by `docs/research/2026-10-02-plugin-pitfalls-adjudicated-a.md`:

| Proposal text | Ruling it contradicts |
|---|---|
| the shim resolves `strk` "`PATH` first, then the plugin's own data directory" (`proposal.md:347`) | item 35: the data-directory fallback is removed (`adjudicated-a.md:51`) |
| the hook tests `.selftracked` in the cwd and calls bare `strk` (`proposal.md:381-387`) | items 12 and 15: the hook finds the tracker root and calls `strk` through the shim (`adjudicated-a.md:40,43`) |
| stage 2 is skipped "when a compatible `strk` is already on `PATH`" (`proposal.md:273`) | the exact pin admits only the equal version (`strk show 406`) |
| "the plugin carries five things and no sixth" (`proposal.md:344`) | the PreToolUse gate member, the gate script and the pin file of #406 |

**Process facts.** `openspec/README.md` says nothing about a proposal
superseded in part before application. The repository's own precedent
is the status section: this proposal's status already records "Applied
in part 2026-09-07", "Edit 8 corrected by …" and "Edit 7 corrected by …"
(`proposal.md:36-40`), and commit `f878618` wrote the R4 round's pointer
into the same section. The convention is therefore: a later
amendment edits the accepted proposal's own After text in place, with
Before blocks quoting `proposal.md` at HEAD — `the-journal-record-names-its-shape`
(its Edit 7) and `the-journal-record-carries-correlation` (its Edit 9) did
exactly that to this proposal's Edits 8 and 7 — and writes a "corrected
by … under this ratification" line into the status.

**Options.** (a) #408 before #381 conflicts with #408's recorded base
(its note: "#381's Edit 8 and 11 text is the base"); its Before blocks
would not exist in the spec. (b) Annotate the proposal's status now with
a pointer to the rulings and #408 — permitted, with precedent, changes no
Edit text. (c) Fold the rulings into #381's After text — a deviation
without an amendment (non-negotiables 1 and 4) and a duplicate of #408's
scope. A fourth form is already sanctioned by #381's own note for Edit 8:
**apply in part**, leaving the four superseded clauses above out of #381
and recording that in the status section, so #408 adds their
replacements as insertions and no known-false sentence enters the spec.

**Recommendation as first written.** Keep "#408 right after #381" and
apply #381 in part (the four clauses stay out, the status says so and
names #408).

**Decision (2026-10-02, by the session on the owner's delegation, after
a fresh-context critic attacked the recommendation above).** The partial
application is beaten. Withholding is not a clean cut at three of the
four places: `:344` and `:347` sit mid-sentence, so leaving them out
rewrites the sentence without ratified text behind it — variant (c) at a
smaller scale; and stage 1 is not replaced but preceded, since #408's own
items 20 and 23 keep Detect (`adjudicated-b.md:33,36`), so the closed
stage list would be renumbered in #381 and again in #408 — the double
rewrite the owner asked to avoid. The list of four was also short:
`proposal.md:431` (Edit 9, "the only thing an unadopted repository's
session hook points at") and `:391` (Edit 8, "common case for an
installed plugin") assert the user-scope model too. And #408's recorded
base — "#381's Edit 8 and 11 text" — cannot be in the spec when #408 is
drafted, because #381 defers Edit 8 to #382's commit; its Before blocks
can only quote `proposal.md`. The precedent above resolves all of it:
**#408 lands before #381 and targets the accepted proposal's After text
in place**, under the 2026-09-06 ratification plus the 2026-10-02
rulings — the corrections to Edits 4, 7, 8, 9 and 11 and the new
lifecycle clauses in one full-class proposal (split in two if the 16 KB
cap demands); #381 then applies the corrected proposal whole, each
sentence entering the spec once, and the FULL round diffs the spec
against one corrected proposal. The order recorded in #381 and #408 on
2026-10-02 is reversed accordingly; the Before-text rebase of the
proposal to 3.165 precedes both, since it is the applier's duty either
way. The count "five things and no sixth" (`:344`) becomes a member list
that #406's later amendment extends by one row, so that sentence too is
written once.

## Risk 2: the version gate relies on a version stamp that does not exist

**Claim.** The binary prints `0.0.0-dev` in every build, so the gate of
#406 compares against nothing; the stamp is part of #226 and could be
pulled forward so #382 is verifiable live.

**Verdict: partly real; low to medium.** The stamp is indeed absent, but
the gate design already accounts for it and the gate is testable without
a release.

- The version lives in `internal/version/version.go:6`
  (`var Version = "0.0.0-dev"`), with the comment that it "is overridden
  at release time with -ldflags"; the Makefile passes no `-ldflags` and
  nothing reads `debug.ReadBuildInfo`. `strk --version` prints
  `strk 0.0.0-dev` (observed). The spec asks only that `--version` print
  `strk <version>` (`docs/v0-spec.md:2752-2753`); it names neither
  `0.0.0-dev` nor a build recipe, so a stamp needs no amendment.
- `adjudicated-a.md:32` already states the dependency ("Depends on #226
  making release builds report their version: today every build prints
  `0.0.0-dev`") and `adjudicated-a.md:55` already classes the
  `ReadBuildInfo` pseudo-versions (`v0.0.0-<time>-<rev>`, `+dirty`,
  `(devel)`) as unstamped, which the gate passes with one warning line.
- A test build exercises every gate path today: `go build -ldflags "-X
  github.com/Spoloborota/selftracked/internal/version.Version=0.1.0"
  ./cmd/strk` prints `strk 0.1.0` (observed by the researcher), so the
  exact-match, the mismatch-refusal and the unstamped-warning paths can
  all run live at #382; a stub `strk` on `PATH` serves as well, since the
  gate reads only `strk --version`. Only the real channels — `go install`
  at a tag, a release archive — need a release, and those are #226's.
- Pulling the stamp forward has a cost: with a `ReadBuildInfo` fallback
  this repository's own `bin/strk` reports a pseudo-version or `+dirty`,
  and `internal/version/version_test.go:13` changes with it.

**Recommendation.** Leave the stamp in #226 as planned; #382 verifies the
gate with an ldflags test build and records that in its evidence. The
researcher found the sequencing immaterial for the gate script and
observable only at the first tag either way.

## Risk 3: `prime` is unbounded and the hook caps its output

**Claim.** `strk prime` has no upper bound while Claude Code cuts hook
output at 10,000 characters and hands the model a path and a preview;
the fix is a live check in #257, then a cap in `prime` or the order
"state first, then the rule".

**Verdict: partly real; low.** The cap is real and documented; today's
payload is well under it; the proposed order is backwards; the check is
already filed.

- The hooks reference (https://code.claude.com/docs/en/hooks, fetched
  2026-10-02) states: "A hook's `additionalContext`, `systemMessage`, and
  `initialUserMessage` strings, and its plain stdout, are capped at
  10,000 characters", and over the limit "Claude Code saves the output to
  a file in the session directory and replaces it with the file path and
  a preview of up to the first 2,000 characters"; the cap "has no setting
  or environment variable to raise it". The cap keeps the head and drops
  the tail. It applies to the whole hook stdout, not to `prime` alone.
- Measured in this repository: `strk prime | wc -c` → 3333 bytes over
  six lines; the draft rule text of
  `docs/research/2026-09-03-plugin-texts-draft.md` is 867 bytes; the
  planned payload is about 4,200 characters, under half the cap. `prime`
  grows by about 805 bytes per active epic at today's goal lengths, so
  the cap is crossed near 12 active epics (8 with goals at the 1024-rune
  clip).
- The spec's "render boundary" is a per-value clip of 1024 runes, not a
  per-payload bound, and `epics_active[]` and `sprint_goals[]` "are never
  capped" (`docs/v0-spec.md:4645`); their growth with the active epics
  is the owner's ruling of 2026-08-30
  (`openspec/changes/the-payload-grows-with-the-active-epics-by-design/proposal.md`,
  `docs/v0-spec.md:4733-4744`). A cap in `prime` therefore needs a new
  amendment that supersedes that ruling.
- The live check is already item 17 of `adjudicated-a.md:45`, verdict
  VERIFY under #257, with its branches pre-decided: if the overflow lands
  in a file with a preview, ACCEPT with one README sentence; if the output
  is cut silently, add a pointer fallback in the plugin's hook script.

**Recommendation.** Nothing new to file. Keep the rule text first (the
head survives, so the unbounded part goes last — the opposite of the
claim's order), run item 17 in #257, and document the limit. Moving the
rule into the skill would contradict ruling P-D2 (the hook is the only
surface that restates the rule every session).

## What the owner is asked

- Risk 1 — decided by delegation (above): #408 before #381, targeting
  the proposal's After text; #381 and #408 carry the reversed order.
- Risk 2 — nothing; dropped as a sequencing concern that #382's evidence
  closes.
- Risk 3 — nothing; already filed as item 17 under #257.

## Not checked

- Whether the current `claude` build persists plain SessionStart stdout
  with the documented preview (no live run here; #257's item 17).
- The size of the final `rule.txt` — 867 bytes is the 2026-09-03 draft.
- `go install module@tag` and a release archive's reported version (no
  network, no release configuration yet).
- Whether any gate reads a proposal's status section.
