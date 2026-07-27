# Divergence audit, second pass — high-effort re-audit of the oracle vs the implementation

Date: 2026-07-27. Story: `stabilization` S5, opened on the owner's
explicit instruction after S3 closed: repeat the phase-2 model-vs-code
audit with higher-tier reasoning at maximum effort, diff the result
against the first pass, adversarially verify every delta, and adjudicate
by the established scheme. First pass:
`docs/research/2026-07-27-model-vs-code-divergence-audit.md` (this
document supersedes specific first-pass claims only where its §4 says
so; the first-pass document itself is not edited — the same rule that
routed oracle corrections through a task rather than through edits).
Inputs unchanged from the first pass: the oracle
`docs/v0-entity-state-reference.md` revision 1, the spec revision 3.44,
the binary built from the same implementation tree.

## 1. Method

A deterministic workflow ran three stages. (1) Eight BLIND zone audits —
the seven first-pass zones plus a gap zone covering everything the first
pass had listed as unaudited (`internal/verb/import_dates.go` in full,
WONT-DO matrix cells run empirically, R12's predicate, the SS-26 abort
text, the SS-55 race) — each agent denied the first-pass documents and
git history, so anchoring could not substitute for search. (2) A per-zone
diff stage classified the blind reports against the first pass:
new / contradicting / confirming. (3) Every new or contradicting finding
went to a dedicated adversarial refuter with a reproduce-or-refute
mandate. Yield: 152 new findings + 27 contradictions; all 179
adversarially verified — 166 confirmed, 13 refuted, none left
unverified.

Consolidation and adjudication followed a critic-reviewed processing
plan (four read-only critics — governance, data-loss, efficiency,
security-and-leak — reviewed the plan first; all 35 of their findings
were adjudicated and the plan revised before execution): a canonical-key
worksheet (finding ids collide across zones and were re-keyed
mechanically), clustering into 44 root-cause families plus 1
duplicate-of-first-pass and 62 extends-first-pass proposals (a
script-checked partition of all 166 confirmed keys), one
verdict-recommendation card per family, then batched adjudication by the
coordinating agent with an incremental on-disk log.

**Verification-depth disclosure.** Every family verdict, every
dup/extends proposal, and every refuted finding was adjudicated by the
coordinating agent personally. Personal re-verification of the decisive
code claim (file opened, or probe re-run, in-session) was mandatory and
performed for: every code-bug verdict, every spec-gap verdict's decisive
citation, both halves of every upheld correction to the first pass, the
five refuter verdicts produced while the safety-review channel was
degraded, and the duplicate confirmation. Doc-only refinements
(oracle-correction lines, register refinements) carry auditor + refuter
provenance and were sample-checked rather than individually re-executed;
the closing fresh-context review re-checked every code-bug family and
every upheld first-pass correction. This graded depth is stated here
because the first pass re-verified every divergence personally at a
fifteenth of this volume; claiming the same per-item depth at 179 items
would be false precision.

## 2. What the second pass adds — adjudicated verdicts

### 2.1 Code bugs — 23 new tasks (#101–#123)

Grouped by root cause; each task carries its file references and the
adjudicated scope.

Refusal/route composition: `worklog add`'s manual-append refusals name
routes a terminal epic itself refuses (#101 — a regression against the
amended §6.2 clause that refusals name routes valid in the epic's
current state); the artifact-zone constraint refusals return the
driver's raw text, DDL newlines and extended codes included (#113);
`stale`'s git-not-executable path exits 1 in the refusal class instead
of 2 (#111); `criteria met` swallows driver errors into `not-found`
(#120).

Event/trail integrity: story-field `edit` logs `→new` with no old value
against the events detail contract (#102); `reopen` clears `parked`
without the unpark event the rule requires of every clearing transition
(latent — #104); three writers store derived tokens in `events.entity`
(raw un-normalised relpaths on `link archive`/`unarchive`, breaking R8
resolvability; `key=value` composites on `config set`/`paths` — #106);
`bounded()` truncates at a byte offset and can sever a UTF-8 rune into
the dump and STATE.md, undetected by any gate (#107); `criteria check`
on a terminal epic appends a `criteria` events row and regenerates the
derived pair while printing that it recorded nothing — against §6.2's
"records NOTHING" sentence; found independently by three zones (#122).

Input validation: the `paths`/`link` leading positionals never pass the
§8.1 control-character gate — a newline reaches the dump and splits the
one-line-per-row grammar (#105); `paths set`'s class/scope token
validation discards the empty-scope case ("class@" silently re-roots the
default row) and accepts a colon inside the scope, minting a row the
reference grammar cannot address and no verb can delete (#118); `--dup-of`
rejects the canonical `#NN` form the spec declares (#103); import echoes
corpus-supplied titles unbounded into agent-read refusals where the
sibling path deliberately bounds them (#112, security-adjacent).

Import door: materialized stories are written PLANNED regardless of the
episode's state — a DONE episode with commits then violates R6 by
construction, the import exits green, and the verb's own refreshed dump
is refused by `load` (#109); the counts line omits materialized stories
(same task); the placeholder→`legacy:` conversion fires only on DONE
rows, silently dropping other rows' commit-cell text (#117); an `a..b`
citation resolves only its right endpoint, so a resolvable left endpoint
loses to the explicit date with no warning, against "newest RESOLVABLE
cited commit" (#123).

Surface consistency: the `--json` flag is registry-registered and
advertised everywhere but honoured at only twelve call sites (#108);
`show epic:SLUG` omits the artifact listing §6.2 promises for tasks and
epics alike (#110); `status_note` is rewritten unconditionally on
note-less transitions (narrow real scope stated in the task — #115);
`worklog add` accepts `V-abc`/`V-` shapes R4 then flags red on an
append-only table (#116); the runnable-criterion classifier's strict `>`
boundary lets the literal `"$ "` be hand-attested past execution
(#119); `epic close`'s condition (5) carries a correction-row conjunct
outside the spec's closed exclusion list, and condition (2)'s
`S[0-9]*` narrowing is unstated and load-bearing via the import door
(#114); `init`'s activation advice can point `core.hooksPath` away from
a live incumbent `commit-msg`/`pre-push` hook, disabling the host's own
gate (#121, security-class).

Task #94 (first pass) was extended rather than duplicated: the
RowsAffected-unchecked pattern behind its phantom epic events also lives
in `park`/`unpark`, `epicDissolve` and `configSet`, with only five
RowsAffected guards existing across the whole verb surface.

### 2.2 Spec gaps — fifteen new amendment proposals

Under `openspec/changes/`, all status **proposed**, owner ratification
pending (tracked by #100): `epic-dissolve-on-a-terminal-epic-is-stated`,
`edit-flag-presence-and-no-change-are-stated`,
`path-roots-are-bounded-to-the-repository` (security-class),
`load-validates-meta-against-a-closed-key-set` (security-class),
`import-events-obligations-match-the-writer`,
`migration-gate-edge-cases-are-stated`,
`config-validation-names-its-value-domain`,
`divergence-refusals-state-both-directions`,
`staging-files-are-gitignored`,
`the-control-character-gate-names-its-set`,
`r1s-second-conjunct-gate-is-stated`,
`import-worklog-ordering-is-an-operation`,
`unknown-section-refusals-name-the-vocabulary`,
`repeated-flags-are-a-stated-shape-rule`,
`r12-names-what-a-matching-event-is` (security-class).

The four pending first-pass proposals gained visibly-marked second-pass
sections: `r11-requires-the-location-to-exist` (path-comparison
relativity; mode-blindness shared with `init`'s advice),
`init-force-is-defined` (its "non-destructive" claim corrected — hook
scripts ARE rewritten), `init-seeds-the-configuration-defaults` (the
"no fallback needed" consequence weakened — three keys, three
uncoordinated fallbacks), `usage-names-a-code-not-an-exit-class`
(supporting five-case survey, recommendation unchanged).

### 2.3 Deliberate decisions and refuted material

Adjudicated deliberate/no-defect (recorded, no action): the stop-at-
first-failure inside close condition (3) (spec-mandated for `check`);
the two `task_links` writers' differing target guards (each matches its
own spec sentence); the git-derived-date exemption from import's two
bounds (the code comment and §6.2's "bound what it cannot derive" agree);
sub-day git/explicit disagreements staying unrecorded (the spec chose
day-level comparison explicitly).

All 13 refuted findings were personally reviewed; refutations stand.
Five resolve in the first pass's favour outright (its citations and
claims reproduce; the second pass miscounted triggers in one case and
mis-anchored citations in another). Three refutations carry content of
their own — see §4.

### 2.4 Owner escalations (security-class, critic protocol §8)

1. `path_dictionary.root` is cleaned but unbounded — a root can escape
   the repository (`../..`, absolute) and the two resolution bases
   disagree (proposal `path-roots-are-bounded-to-the-repository`).
2. The load door — §10.2's stated security boundary — admits unexpected
   `meta` keys; a crafted dump can plant an unreadable, undumpable
   `active_verb` row that `epic close` then trips over (proposal
   `load-validates-meta-against-a-closed-key-set`).
3. R12 accepts any `epic`-named event as a terminal trail, so a forged
   terminal epic holding only its create event stays green (proposal
   `r12-names-what-a-matching-event-is`).
4. Import echoes unbounded corpus text into agent-read refusals (#112).
5. `init`'s takeover advice can disable a host's incumbent gate (#121).
6. Carried from the first pass, still pending: R11's fail-open dangling
   `core.hooksPath` (now with two further facets).

## 3. Register refinements

The spec-silent and tension registers gain precision, recorded here as
the ratification corpus (the registers themselves stay the single home
once ratified):

- **SS-26 closes.** The events-pair trigger message was verified in the
  first pass; the second pass captured the remaining half: the story
  DoR CHECK's abort is the driver-generic CHECK text (the same shape as
  the DONE-note refusal #96 records), and — correcting the first pass —
  the state IS reachable: not through verbs (every story verb rewrites
  `blocked` consistently; both import readers refuse a `blocked` field)
  but through the §8.5 load door, whose whitelist admits a stories row
  with a non-empty `blocked` alongside IN-PROGRESS. The epic_artifacts
  role CHECK abort was captured as a second instance of the same shape.
- **SS-50's published answer was incomplete**: the stale predicate also
  requires `a.archived = 0` — an archived artifact is excluded from
  staleness regardless of its tasks' statuses; `prime`'s `stale[]`
  shares the same query. Three zones found this independently.
- **SS-32 narrows**: non-empty `blocked` outside BLOCKED is unreachable
  through verbs AND through both import readers; the producers are raw
  SQL and the load door only (which is how SS-26's answer was reached).
- **SS-55 upgrades** from "not forced" to "not reachable in this build":
  with one schema version shipped, the migration branch a write verb
  could race on is unreachable; a third gate branch (neither winner nor
  loser) also exists, unmodelled by the two-branch framing.
- **SS-1's complement** gains sixteen further observed tokens across the
  import, path, task and relation zones; **SS-57** gains three more
  decided precedence sites (reopen's guard order; epic close's and epic
  dissolve's prechecks); **SS-38** gains the double-nonexistent
  resolution order and the explicit re-role answer; **SS-44** gains the
  full failure-direction matrix; **SS-14/SS-7/SS-58/SS-41/SS-48/SS-16/
  SS-22** gain smaller stated refinements (message-subset correction;
  block's detail prefix; the raw-table LABEL exclusion mechanism;
  non-positive `--limit` handling; ready's view-inherited ordering; the
  R2 consequence of the missing mkdir; the silent-digest-change
  consequence of salt replacement).
- **T-4 extends**: R13 counts a dangling ephemeral home as live, so the
  ephemeral carve-out suppresses the exact advisory its own rationale
  says survives. **T-8 extends**: beyond the two contract-pinned
  adjacencies (which hold), a third-point divergence exists between
  `prime`'s field order and the reference's §9 enumeration. **T-17
  gains** a stated downstream consequence.

## 4. Corrections to the first pass

The first-pass document stands; these four claims in it are superseded
by second-pass evidence (each re-verified before acceptance):

1. §4's SS-50 answer omitted the `archived = 0` conjunct (above).
2. §4's SS-32 answer ("only raw SQL or import could produce it") is
   half-wrong in both directions: import cannot; the load door can.
3. §5's coverage claim that every dispatcher shape rule "matched" was
   too strong on rule 1: the arity check is one-directional before
   parsing (too-few); too-many is caught by the leftover-token guard
   after parsing — same refusals, different mechanism than the oracle
   row states.
4. §2.1 C-1's quoted R7 message carried an inverted arrow (corrected in
   place during the S3 review; the second pass's duplicate confirmation
   validated the corrected form).

## 5. Refuted findings (13)

Listed for the record with their adjudicated dispositions: two prime
listing claims (the oracle mandates the observed behaviour); the
PO-prefix enforcement claim (the oracle attributes it to authoring
convention, matching the code); the PRAGMA-optimize claim (its load
half is empirically false); an exhaustive SS-7 mapping claim (failed
verification); a trigger-count contradiction and a citation
contradiction (the first pass's numbers reproduce); the init-re-run
generalization ("every cell unreachable" — false under either reading);
the R11 non-executable-hook claim as a divergence (the oracle prescribes
the observed behaviour; the fact itself rides the R11 amendment); a T-15
contradiction and a prime-field-order contradiction (both first-pass
claims reproduce); the SS-26-unverifiable claim (refuted by producing
the abort text — content moved to §3); a duplicate-restatement of
SS-18's qualifier. Refuter evidence is retained with the audit's working
materials.

## 6. Coverage and cost

Covered beyond the first pass: `import_dates.go` in full (real git
repositories as fixtures), WONT-DO cells empirically, R12's exact
predicates, SS-26 and SS-55 to closure, plus the eight zones' blind
re-walk of every card and table. Not newly covered: crash-window
fault-injection and a real multi-version migration (still unreachable
in a v1-only build); R2/R3 at filesystem-permission edges.

Honest cost line, for deciding whether to repeat this format: the
second pass consumed roughly six times the first pass's agent tokens
and produced 23 tasks, 15 proposals, 4 proposal addenda, ~40 register
refinements and 4 first-pass corrections — against the first pass's 5
tasks and 4 proposals at a seventh of the cost. The marginal value
concentrated in three places: surfaces the first pass never opened
(the import date engine), systematic re-checks of "matches" the first
pass asserted without per-cell probes (WONT-DO, dispatcher rule 1), and
adversarial refutation, which killed 13 findings and two of the first
pass's own claims. A third pass of the same shape would face sharply
diminishing returns; the cheaper standing control is the refuter stage
alone, applied to any future audit's findings.
