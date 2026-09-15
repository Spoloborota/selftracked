# Critic round S2 — help is a page and a refusal points at it: outcome

Date: 2026-09-15. Run id `2026-09-15-193744-s2-help-page-and-hint`, mode
`impl`. Object: the code state in force at commit range `c148eac^..c148eac`
of this repository (`c148eac^` = `4af735c`) — plugin story S2's application
of the amendment `help-is-a-page-and-a-refusal-points-at-it`
(`openspec/changes/help-is-a-page-and-a-refusal-points-at-it/proposal.md`),
spec revision 3.146, tasks #256 #286 #323 #325: 57 files, 3490 insertions,
179 deletions. The object gives every sub a registered summary, group,
write marker, positional glosses and examples; serves a root page, a
two-level verb index, 55 sub pages and a glossary through `help`, `-h`,
`--help`, `help <verb> [<sub>]` and `help refs`; serves `version` and
`--version`; refuses a bare `strk` at exit 2 after printing the root page;
and adds a bounded, omit-when-empty `hint` field to every dispatcher usage
refusal and to malformed references. Pin `c148eacdd697d4163b089d5b5e170155c737feda`;
HEAD at open was the same commit, no drift (`git log c148eac..HEAD` empty).
Read against `docs/v0-spec.md` §3.2 and §6.1 at HEAD and the sixteen
main-loop rulings on the implementation, reproduced in the round contract
because the implementation plan itself is outside the critics' copy. Five
lenses, one `sonnet` critic each: dispatcher and hints (D), renderers and
catalog truth (R), amendment and rulings conformance (A), empirics — built
binary, determinism, mutation probes (E), and security-and-leak (S, the
declared security lens). The critic-ledger plugin copy used for this round
was the installed snapshot `0.3.0-dev.20260915.cf702b3`, refreshed the same
day before the round opened.

Before adjudication, nine fresh executors ran the critics' own proposed
commands on binaries built from both sides of the range, rather than
resting on the claims' argument alone. X1 reproduced critic E's
built-binary and determinism commands (side-by-side `4af735c`/`c148eac`
binaries, the `abbrevSeenFor` and `env -i`/`HOME`/`TMPDIR` sweeps). X2
reproduced critic R's page-truth commands, including the `config set` page
and the `story done --commits` acceptance test behind R-2. X3 ran the
read-only greps behind critic A's amendment-conformance findings. X4 ran
critic S's reproductions (journal-sentinel behaviour, the gitignored-path
citations behind S-2), spawned before any ruling. X5 reproduced critic D's
dispatch-branch commands against a built binary. X6 ran two orchestrator
follow-up probes: P1, the unbounded flag-name reproduction behind NB-1 at
both `4af735c` and `c148eac`; P2, a mutation of the help-before-arity branch
confirming it is pinned by four existing tests. X7 ran the E-1 criterion's
unmutated and mutated halves against the pre-commit working tree, hand-
carrying the fixer's three changed files onto the `c148eac` baseline. X8
re-ran the same E-1 mutation against the committed fix, `37a567d`. X9
built both binaries again to confirm the printed `help refs` page's RANGE
entry at `37a567d` against `c148eac`. One fix batch, B1, was applied by an
`opus` fixer; one fresh verification pass, V1, followed, by a `sonnet`
verifier.

## What the round found about itself

The five lenses raised fourteen findings — three dispatcher (D), two
renderer (R), two amendment (A), five empirics (E), two security (S) — and
two more rows entered the ledger outside the lenses: NB-1 from an
orchestrator follow-up probe and NB-101 from the fixer's own out-of-batch
observation while applying batch B1, for sixteen rows in all, all terminal
as of ledger closure 2026-09-15.

By terminal status: three verified-landed (R-2, E-1, S-1), five
refuted-with-reason (D-3, A-2, E-2, E-3, E-5), five out-of-scope-by-contract
(NB-1 under NG-3; D-1 under NG-1; D-2, R-1 and E-4 under NG-4), two
accepted-residue (A-1, NB-101), and one refused-user-signed (S-2).

By severity: six major (D-1, D-2, R-2, A-2, E-1, S-1) and ten minor
(NB-101, NB-1, D-3, R-1, A-1, E-2, E-3, E-4, E-5, S-2); no blocker was
raised.

## Row table

| id | sev | claim (neutral summary) | disposition and evidence |
|---|---|---|---|
| NB-101 | minor | A test's doc comment says a glossary term must be used by a registered signature's Usage string, but the same test also reads `Help.Synopses`. | accepted-residue, user-signed 2026-09-15 (contract §10 class C) — fixer-noticed while applying B1, misleads no reader about behaviour |
| NB-1 | minor | A flag-parse refusal quotes the caller's undefined flag name unbounded, producing a roughly 200 KB stderr object. | out-of-scope-by-contract (NG-3) — probe X6 P1 shows the identical unbounded quote at `4af735c`; the defect predates the object; logged as a triage candidate |
| D-1 | major | The bare word "help" in a two-level verb's subverb slot discards every following token instead of refusing, unlike every other help site in the same commit. | out-of-scope-by-contract (NG-1) — probe X5 shows the behaviour matches rulings 4 and 14 as ruled; the claim is that the ruled asymmetry should be otherwise |
| D-2 | major | `serveVersion` does not special-case `flag.ErrHelp`, so `-h`/`--help` on `version` leaks the raw Go stdlib string instead of the commit's own refusal wording. | out-of-scope-by-contract (NG-4) — probe X5 shows the outward contract (code, exit 2, hint) matches ruling 4; only the message wording differs, pinned by no normative sentence |
| D-3 | minor | The hint-carrying fix in `import_insert.go` (ruling 12) is applied but currently unreachable with a non-empty hint from any real caller. | refuted-with-reason — probe X5 item 3 shows the carry-through mechanism works on a synthetic hinted case; absence of a live caller is not a defect in the carry |
| R-1 | minor | `config set`'s Args-section positional token is spelled differently than the same positional's own Usage line on the same page. | out-of-scope-by-contract (NG-4) — probe X2 shows both spellings resolve to the same key and the page points to `strk help refs`; no statement is false |
| R-2 | major | The glossary's RANGE entry omits, and contradicts, one of the three forms `story done --commits` actually accepts. | verified-landed — fix `37a567d`; verifier V1 confirmed the printed page and the story-done/strk-verify division of labor; page confirmed live by probe X9 |
| A-1 | minor | The proposal's "Code, no spec text" list says `Usage()` fills the dispatcher hints; the applied `Usage()` sets no hint, each call site chains `.WithHint(helpHint(...))` instead. | accepted-residue, user-signed 2026-09-15 (contract §10 class C) — probe X3; a record-of-change inaccuracy that misleads no reader about behaviour |
| A-2 | major | Spec Edit 3's registration sentence and TC-HELP-03 under-describe the applied `checkHelp`, which also refuses a sub with an undescribed FlagSet flag. | refuted-with-reason — probe X3 shows the same spec bullet and TC-HELP-06 already require this; no obligation is under-described |
| E-1 | major | `TestEveryGlossaryEntryNamesAPlaceholderInUse` can pass vacuously for a short glossary term because its masking fallback is a raw substring test. | verified-landed — fix `37a567d`; verified unmutated (probe X7, verifier V1 live) and mutated (probes X7 pre-commit, X8 post-commit) |
| E-2 | minor | The `abbrevSeenFor` branch is exercised by exactly one real catalog entry, so a regression there has no second witness. | refuted-with-reason — probe X1 item 5 shows neutralising the branch does fail the test; it is exercised and pinned by the one entry it serves |
| E-3 | minor | `TestHelpIsDeterministic`'s environment sweep omits `env -i` and `HOME`/`TMPDIR` redirection named in the round's own lens-E brief. | refuted-with-reason — probe X1 item 3 shows every page byte-identical under `env -i`, redirected `HOME`/`TMPDIR`, and four other variables (10 of 10 PASS) |
| E-4 | minor | `TestCatalogExamplesParse` silently continues past a malformed example instead of failing loud inside the loop. | out-of-scope-by-contract (NG-4) — the test still fails overall; no assertion outcome or pinned byte changes |
| E-5 | minor | `help.txtar` drives the dispatcher through the in-process test registry, not the built `cmd/strk` binary the round's own lens-E brief names. | refuted-with-reason — the test design's own convention names the in-process harness as the TC-HELP vehicle; built-binary behaviour is proven separately by probes X1 and X4 |
| S-1 | major | A `dispatch.go` comment claims every help/version request journals under the `<help>` sentinel, which is false for the delivered mid-parse help-serving branches. | verified-landed, declassed:security-pii — fix `37a567d`; verifier V1 re-derived the mechanism from the dispatch code, matching probe X4 |
| S-2 | minor | New committed text cites two paths matched by this project's own `.gitignore`. | refused-user-signed 2026-09-14 (pre-signed AR-30), declassed:security-pii — probe X4 item 3 (spawned before the ruling) shows the text documents the tool's own fixed runtime locations, already named in the spec |

## Fix commit

Batch B1 was committed as `37a567d` ("plugin S2 round: batch B1 — S-1 R-2
E-1", 3 files, 26 insertions, 4 deletions), closing three rows:

- **S-1** — the `dispatch.go` invariant comment (lines 145-148) no longer
  claims every help/version request journals under `<help>`; it now names
  the verb-slot tokens (`help`, `-h`, `--help`, `version`, `--version` and
  their refusals) as the ones recorded that way, and states that a help
  token served after a verb or subverb is recorded under that verb. No
  non-comment line of `dispatch.go` changed for this row.
- **R-2** — the glossary's RANGE entry (`internal/cli/help.go:423-426`) now
  names the `legacy: <why>` form and states that `story done` checks the
  shape while `strk verify` checks reachability, replacing the old
  unqualified reachability claim.
- **E-1** — the reverse glossary test's substring fallback
  (`internal/cli/help_catalog_test.go:356`, plus a new `wordIsUsed` helper
  at :414-430) no longer counts a short or all-caps term as used merely
  because its letters occur inside an unrelated signature word.

The batch's own fix cells record `make gates` exit 0, `make lint` exit 0
and `gofmt` clean on the batch tree before the commit. The E-1 criterion
was run both without and with the fixer's mutation: before the commit,
probe X7 hand-carried the three changed files onto the `c148eac` baseline
and ran the unmutated test (exit 0) and the mutated test — renaming every
registered Usage/Synopsis use of the placeholder `G` to `QQG` and of `ST`
to `QQST` across four files — which failed naming both terms; at the
committed fix `37a567d`, probe X8 re-ran the identical mutation and got the
identical result (exit 1, naming `G` and `ST`).

Verification pass 1 covered all three fixed ids over `37a567d`: 3 landed,
0 partial, 0 not landed, no new finding, all 4 of 4 deleted lines judged
(the S-1 comment deletion, two RANGE-entry lines, and the substring-fallback
line — each judged as the fix itself, not a loss). A second pass was
skipped under the round's own threshold: the round raised sixteen findings,
under the mandatory-second-pass floor of twenty, and no row was ever
PARTIAL or NOT LANDED.

## Residue

Two rows closed accepted-residue under the round contract's pre-ratified
class (C) — a comment or record-of-change inaccuracy in a Z3 text that
misleads no reader about behaviour:

- **A-1** — the proposal's own "Code, no spec text" list misstates which
  code fills dispatcher hints.
- **NB-101** — a test's doc comment misstates which fields the same test
  reads.

Both are registered with a review-by date of 2026-10-15.

## Security-class rows

Two rows carried `class:security-pii`: S-1 and S-2. S-1 closed
verified-landed after being declassed — the false claim concerned which
verb name a help call is journalled under, not what argv or data the
journal discloses, so it was fixed as an ordinary comment defect rather
than treated as a disclosure. S-2 closed refused-user-signed on the
pre-signature of 2026-09-14 (AR-30), also declassed: the cited gitignored
paths are the tool's own fixed runtime locations, already named in the
spec at the object's parent commit. Both refutation and declassification
were checked by a blind deterministic re-check run before the ruling
(probe X4 item 3, spawned with no reasoning given), which agrees with the
ruling reached independently. This is stated here for the owner to see: no
further action follows from it in this document.

## What waits on the owner

Reversal candidates — none is a live signature; each is a fact the owner
might reasonably reweigh:

- **S-2** — a pre-signed refusal (AR-30, dated 2026-09-14, one day before
  this round opened); the owner may want to confirm the pre-signature
  still applies to this row's specific text.
- **D-1** and **D-2** — both closed on the ruled-design Non-Goal (NG-1) and
  the wording Non-Goal (NG-4). D-1's asymmetry: a help token followed by
  further tokens is a refusal when it comes after an explicit
  `help <verb> <sub>` request (ruling 4), but the same shape of situation
  is served silently — discarding whatever follows — when the help token
  is bare in a two-level verb's subverb slot or sits among a sub's surplus
  positionals (ruling 14). D-2's asymmetry is narrower: only the refusal's
  wording differs from its siblings ("version: flag: help requested" versus
  the commit's authored phrasing), while the outward contract (code, exit
  2, hint) is identical.
- **NB-1** — a pre-existing unbounded flag name in a flag-parse refusal
  message, reproduced unchanged on both sides of the object's range; a
  triage candidate rather than a defect of this round's object.
- **The verifier's own deviation** — V1 could not run `strk help refs` or
  any `strk help`/`version` invocation itself, because a local environment
  hook on this machine blocks tracker-writing invocations including `help`;
  it substituted a full trace of the rendering and journalling code paths
  the two affected comments describe, and the printed page it could not
  render itself was confirmed live by probe X9 instead.

## Exit family

The round's exit family is recorded as residual-risk, not clean-streak.
Verification pass 1 came back clean (3/0/0, no new finding), but the
round's stopping rule requires two consecutive clean passes for a
clean-streak exit; here the second pass was skipped by design, under the
sixteen-finding count falling below the mandatory-second-pass threshold of
twenty, rather than earned by a second clean run. With A-1 and NB-101
closed as accepted residue and every other row terminal, nothing was left
open for a further batch.

## Retro

The round ran to its designed shape: five lenses raised a mix of dispatch,
rendering, amendment-conformance, empirical and security findings; nine
fresh executors reproduced every empirically checkable claim against built
binaries before any row was ruled; one small fix batch closed the three
upheld findings; one verification pass, independently re-deriving mechanism
rather than trusting the fixer's or the critics' prose, confirmed all three
landed with no regression among the deleted lines. The security-class rows
resolved without needing to wait on the owner, each backed by a
before-the-ruling blind re-check. Not everything went by the book on this
version of the plugin: this was the first round run under the copy
refreshed the same day, and issues met with the round procedure itself on
its first run on that copy were recorded separately, for the plugin's own
maintainers, rather than in this document.
