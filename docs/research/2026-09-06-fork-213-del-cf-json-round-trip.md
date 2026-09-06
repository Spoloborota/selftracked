# Fork research: task #213 — `--json` emits DEL and the `Cf` class raw

Date: 2026-09-06. No tracker write verb was run against the repository; no
state changed; no git command mutated anything.

## The question, in one sentence

When a task/epic/story title (or other stored prose) carries a DEL byte or a
Unicode `Cf` (format) rune — invisible characters that can smuggle hidden or
reversed text, Trojan-Source-style — should `--json` output escape it, should
the write door refuse it outright, or is emitting it raw the faithful-channel
design as already built?

## History

- `#213` was filed by the `text-mode-shows-the-rune-instead-of-obeying-it`
  amendment itself, as its own "Fork 4" (`openspec/changes/text-mode-shows-the-rune-instead-of-obeying-it/proposal.md:797-814`).
  That amendment (applied, spec rev 3.108, tasks #183/#198, commits `2361894`
  and `4cced6b`/`1901cd3`) made every **text-mode** render of stored prose
  escape an enumerated "rendered-invisible set" (invalid UTF-8, C0+DEL,
  §6.1's invisible set, `U+2028`/`U+2029`) as `\u{HHHH}`/`\x{HH}` — closing
  two real bugs: a bidi override reversing a visible title (#183) and a raw
  control byte opening a terminal CSI sequence (#198).
- Fork 4, at drafting time, explicitly measured that `encoding/json` leaves
  the same amendment's target bytes (DEL, `U+202E`, `U+200B`, etc.) raw, and
  explicitly chose **not** to fix that in the same change: "Fixing it inside
  a JSON document means either non-standard escaping (breaking round-trip)
  or a `--json` shape change, which is a much larger contract question than
  this amendment's" — and recommended filing it as a task, which is exactly
  what happened (`6f476ef`, `#213` moved IN-REVIEW as an owner fork,
  2026-08-30, pile 8).
- The note on #213 dated 2026-08-30 restates the measurement and frames
  three options (below), with an orchestrator's non-binding reading
  favoring status quo.
- No later session touched #213 substantively; it is still IN-REVIEW as of
  this research.

## Links

- `docs/v0-spec.md:940-960` — §11.1's text-mode render-escape rule
  (rev 3.107 in the changelog, applied as rev 3.108): "**No write door
  changes**... and **no `--json` document changes**, `--json` and the dump
  staying **the faithful channels a reader falls back to**." This is the
  already-ratified sentence Fork 4's own rationale is built on.
- `docs/v0-spec.md:2531-2560` — §6.1's "Text at a flag door" rule
  (amendment `blank-text-names-its-invisible-set`, owner-adjudicated
  2026-08-13, task #173): enumerates the whole `Cf` class as *admissible*
  and states plainly "it is **not** §8.1's write-time gate... because the
  two protect different claims"; and that this invisible-rune predicate is
  "a **flag-door** rule and stands nowhere else."
- `docs/v0-spec.md:221-227` — amendment `the-control-character-gate-names-its-set`
  (rev 3.58, owner-ratified): the write-time gate (R17, §8.1) is **deliberately**
  scoped to C0 plus DEL, "rather than the whole `Cc` category" — i.e. `Cf`
  admission at write time is a named, ratified choice, not an oversight.
- `docs/v0-entity-state-reference.md:4104` — the spec-derived oracle's `prime`
  row states outright: "It is **not** escaped: §11.1's text-mode render
  escape reaches human surfaces only, and this payload's contract is
  **round-trip fidelity**, so an agent that needs the stored bytes reads
  them here." The same "stored value, the dump and every `--json` payload
  are unaltered" sentence repeats verbatim at `:4105-4110` for the human
  digest, `show`, `list`/`ready`, `epic list`/`epic show`, and `log`.
- `docs/decisions/0001-hostile-clone-filesystem-containment-is-out-of-scope.md`
  — the closest accepted ADR; not a direct match (it is about filesystem/
  git-argv trust, not text encoding), but its reasoning generalizes: an
  operator who runs `load` against a crafted dump has "elected to execute
  repository state," the same trust decision ADR 0001 already places out of
  scope for filesystem attacks.
- The note on #213 dated 2026-08-30 — the pile-8 write-up with the three
  named options and measurements.
- The question as recorded on #213 (`selftracked show '#213'`) — "partly
  dissolvable."
- Tasks #183, #198 (DONE, the amendment that spawned #213), #193 (DONE, the
  one column — `epic_criteria.evidence` — that *does* normalize invisible
  runes at its sink, confirming every other column deliberately does not).

## What's at stake

- **A downstream consumer of `--json`.** If an agent or tool pipes
  `--json` output through a terminal or a UI that obeys bidi overrides or
  hides zero-width content, an invisible/reversed title could mislead a
  human or another agent reading it — the Trojan-Source class of risk. No
  confirmed instance of such a consumer exists in this project (single
  operator, no external adopters yet), and the measured corpus carries
  **zero** rows with either DEL or a Cf rune today (dump `a8ab270d20a6` at
  measurement time).
- **The one-faithful-channel architecture.** The text arm is now
  deliberately *lossy* for safety (it substitutes `\u{HHHH}` for the real
  rune). If `--json` also escaped, no reader-facing surface would return the
  literal stored bytes without decoding an escape — a real cost for
  debugging, forensics, or verifying exactly what a hostile input contained.
  (`dump.sql` also carries the literal bytes, but it is a git-tracked SQL
  file, not one of the tool's read-verb surfaces — an agent would have to
  bypass `selftracked` entirely to reach it.)
- **Engineering cost of option (a).** `encoding/json`'s `safeSet` does not
  escape DEL or general `Cf` runes; Go's stdlib deliberately escapes only
  the JSON-mandatory control chars (`<0x20`) plus `U+2028`/`U+2029` (added
  for JS-embedding safety). Escaping more would require a custom marshaler
  or post-processing pass maintained indefinitely, for a threat with no
  observed instance.
- **Collateral of option (b).** Refusing any `Cf` rune at write doors, not
  just letting all-invisible values fail as today, would refuse a ZWJ-joined
  emoji or an internal ZWNJ in an otherwise ordinary title — legitimate text
  the parent amendment's own Fork 1 already named as collateral.

## Precedent: comparable local-first CLI tools

- **Go's own `encoding/json`** — the language's idiomatic JSON encoder is
  itself the precedent selftracked already inherits: it escapes only what
  the JSON grammar requires plus `U+2028`/`U+2029`, and leaves DEL and every
  `Cf` rune untouched by design. Virtually every Go CLI that emits
  `--json`/`-o json` (kubectl, docker, terraform providers, gh) relies on
  these same unmodified defaults for machine output; none of them apply
  extra Unicode-safety escaping on top.
- **git** — `git log --format=%B`, `git show`, and other plumbing commands
  emit commit messages, author names, and paths verbatim, bidi overrides and
  zero-width characters included. Any Unicode-confusable warning git
  ecosystems apply (e.g. GitHub's web diff/PR UI flagging bidi characters)
  is a **display-layer** feature, never a change to the plumbing/porcelain
  output bytes themselves.
- **npm** — `npm ls --json` and `package.json` field values are re-emitted
  verbatim; npm's registry-side character restrictions target the **package
  name** grammar specifically, not arbitrary text fields, and do not extend
  to escaping invisible characters in machine-readable output.
- **Convention across all three:** safety-motivated Unicode escaping, where
  it exists at all, is applied at the **render/display** layer (a terminal,
  a web UI), never inside the data-interchange format itself. This is
  exactly the split selftracked already built: the text arm renders safely
  (#183/#198), `--json`/dump stay byte-faithful.

## Does the fork dissolve?

**Partly**, narrower than the inventory's own framing suggests once the two
sub-questions are separated:

- **Option (b) — refuse `Cf` at the write door — dissolves fully.** It is
  directly contradicted by two independent, already-ratified amendments:
  `the-control-character-gate-names-its-set` (rev 3.58) deliberately scoped
  the write-time gate to C0+DEL and not the whole `Cc`/`Cf` space, and
  `blank-text-names-its-invisible-set` (task #173, owner-adjudicated
  2026-08-13) explicitly enumerated `Cf` as admissible everywhere except one
  narrow flag-door rule, stating in the spec's own words that this
  invisible-rune predicate "stands nowhere else." Reopening general `Cf`
  refusal at write time would mean overturning two separate rulings, not
  applying either of them.
- **Option (a) vs (c) — escape in JSON vs ratify status quo — does not
  fully dissolve**, because the amendment that created #213 explicitly
  declined to pre-decide this and routed it to a task on purpose ("a much
  larger contract question than this amendment's"). But it narrows sharply
  toward (c): the *already-ratified* rev 3.107/3.108 text states, as its own
  rationale for the current shape, that `--json` and the dump are "the
  faithful channels a reader falls back to" and that this payload's
  "contract is round-trip fidelity" — language now repeated seven times in
  the spec-derived entity reference (`docs/v0-entity-state-reference.md`).
  Adopting (a) would mean revising that already-stated contract across every
  one of those rows, not just adding an encoder. And the requested
  precedent check found no comparable tool (Go stdlib, git, npm) that
  escapes format/invisible characters in its machine-readable output either
  — the convention is universally to push that safety work to the display
  layer, which selftracked has already done.

## Recommendation

**Ratify the status quo — option (c), close #213 as documented**, with one
housekeeping addition: since the current behavior is already stated at
seven places in `docs/v0-entity-state-reference.md` and once in `docs/v0-spec.md`
(rev 3.107), no new spec text is strictly needed; closing #213 with a note
citing those existing sentences (rather than opening a new proposal) matches
the pile-8 owner-queue's own option 2 ("documentation-only... closes #213 as
WONT-DO / 'documented'"). If the owner wants extra prominence, the cheapest
addition is one clause in #213's own closing note quoting `docs/v0-spec.md:949-955`
verbatim, not a spec amendment.

Why (c) over (a): zero stored rows are affected today; Go's own JSON
encoder and every comparable CLI ecosystem surveyed (git, npm) leave this
class of character unescaped in machine-readable output by convention,
reserving safety escaping for the display layer selftracked already built;
and the only architectural alternative to (c) is a change that would
contradict language the spec already ratified in the same amendment that
produced #213, for a risk with no confirmed consumer today. If a concrete
consumer vulnerability is later demonstrated (an agent workflow that
renders `--json` string values in a bidi-obeying surface), that is new
evidence and reopens the question — the recommendation is conditional on
today's zero-instance corpus, not a claim the risk is impossible.

## Dissolution/status summary

**Dissolved: partly.**
**Recommended option: (c) — ratify status quo, close #213 as documented (no
spec amendment needed; cite the existing rev 3.107/3.108 sentences in the
closing note).**
**Decisive fact:** the amendment that created #213 (`text-mode-shows-the-rune-instead-of-obeying-it`,
already applied) already states, as its own ratified rationale, that
`--json` and the dump are "the faithful channels a reader falls back to"
with "round-trip fidelity" as their contract (`docs/v0-spec.md:949-955`,
repeated seven times in `docs/v0-entity-state-reference.md`) — and no
comparable CLI tool surveyed (Go's own `encoding/json`, git, npm) escapes
DEL/format characters in machine-readable output either, so option (a) has
neither ratified spec support nor external precedent, while option (b) is
independently ruled out by two separate already-ratified amendments
(rev 3.58, task #173).
