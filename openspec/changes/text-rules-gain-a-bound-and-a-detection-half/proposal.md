# Change: the write-time text rules gain a bound and a detection half

Target: `docs/v0-spec.md` §4 (an identifier-bounds paragraph, the story-id
ceiling among it), §8.1 (one class-naming sentence on the
control-character parenthetical), §7 (a new **R17** row plus its fixture
obligation in the closing paragraph), §11.1 (a render-bound paragraph),
and a one-clause pointer in §6.1's error-shape bullet.
`internal/verify` / `internal/rules` — R17 and its fixtures;
`internal/verb` + `internal/cli` + `internal/state` — the render clip and
the two remaining raw-echo sites; `internal/ref` and the write doors —
the §4 bounds. **No schema change, no schema-version bump, no change to
§8.5.**

Status: **accepted** · one **joint** ruling on three tasks, each half
**user-signed 2026-08-13** and recorded in its task's `status_note` —
#72 (the detection half), #73 (the stored-value half, option C), #71
(the ceiling, "follows #73's bound") · review tier FULL (plan §5, D-EP7)
· raised 2026-07-26 by tasks #71/#72/#73 under epic `hardening` ·
**applied rev 3.81 spec-side** (§§4, 6.1, 7, 8.1, 11.1) on 2026-08-13; the
code half — R17 and its fixtures, the render clip, the write-door bounds
and the two remaining raw-echo sites — is routed as its own task; **code
applied 2026-08-13**.

Two halves of the same tasks have **already landed in code** and are
ratified rather than proposed here: #73's refusal-**echo** half
(`be78105`, `5686873` — argv identifiers clipped at ~30 refusal sites)
and #71's **crash** half (`1bfe749` — the next story id computed in Go,
so a saturated stored id no longer dies at exit 2). What is new below is
the stored-value side of both.

## Why

Three findings, one door. §8.5's loader validates a dump's **statement
shape** — table names, column lists, literal token forms — and then, by
§8.5's own ratified scope, stops. It validates no **value domain** that
a verb enforces. So every write-time text rule in this specification is
bypassable by a single `load`, and the values that arrive that way are
rendered verbatim into the one channel an agent reads before it reads
anything else.

1. **A hostile identifier loads and reaches the session** (#72). The
   epic slug's kebab grammar is a Go regexp at one verb
   (`internal/verb/epics.go:88-90`), and the control-character gate is a
   Go loop at the write pipeline
   (`internal/verb/pipeline.go:451-464`, `r < 0x20 || r == 0x7f`).
   Neither exists in the schema — `internal/schema/ddl.sql:41` declares
   `slug TEXT PRIMARY KEY` with no CHECK — and neither exists in the
   loader: `grep -rn "validateText\|0x7f\|slugOK\|control"
   internal/load/*.go` returns **nothing** (run this pass; the package's
   files are `build.go meta.go parse.go steps.go verb.go`). The task
   records the reproduction: a hostile slug loads with **plain `load`**
   in a fresh clone — no `--force` — and reaches the SessionStart
   channel verbatim, and control bytes in a `goal` reach `prime` the
   same way. The rules are therefore **verb-level only**, and this
   specification says nothing about it.

2. **No bound anywhere on what is rendered** (#73). §4 fixes the
   *shape* of an identifier and not its *size*, and §11.1 caps
   list **lengths** (`prime_cap`) while capping no **value**. So the
   flood has three independent doors and closing one closes nothing:
   a 500 KB slug (write door), a 500 KB `goal` under a perfectly lawful
   18-rune slug (no door at all — `goal` is prose by contract), and
   `epics_active[]`, which §2 keeps uncapped. The task's own measurement:
   25 active epics render a ~10 MB `prime`. The echo half of the same
   task measured 200 KB–600 KB stderr floods from single refusals before
   `bounded()` landed. A §4 identifier bound alone is therefore
   **measurably insufficient**, which is the finding that decided the
   ruling's option C.

3. **The story-id ceiling had no stated policy** (#71). The crash is
   fixed: `maxStoryNum` asks SQLite for `MAX(CAST(substr(id,2) AS
   INTEGER))` alone and Go computes the successor
   (`internal/verb/stories.go:118-126`, `stories.go:156`), so a
   saturated stored id no longer returns the float SQLite produces on
   integer overflow. At the absolute int64 top the Go-side `+1` wraps
   negative and the wrapped id is refused by
   `internal/schema/ddl.sql:114`'s `CHECK (id GLOB 'S[0-9]*')` — a
   refusal, not a crash. But **which** behaviour is intended at the
   ceiling — refuse, or admit a big-integer id — was never specified,
   and the ruling routes that question to this amendment.

The three share one shape: a **write-time rule with no detection half**,
against a store that has a door which bypasses write time. That is
exactly R9's situation — `meta.events_archived_through` must be 0 because
no verb can write anything else, so any other value is a raw-SQL tamper
signature — and R9 is the precedent the ruling names.

## What changes

### §4 — identifiers are bounded, and the story-id ceiling refuses

A new paragraph after the `Task ids: AUTOINCREMENT …` block. Proposed
wording:

> **Every identifier is bounded.** An epic slug is 1–64 runes of the
> kebab grammar above; an artifact `class` is 1–64 runes and its `scope`
> 0–64 (the empty default scope included); an artifact relpath and a
> `path_dictionary` root are 1–512 runes. A story id is `S` followed by
> a decimal number in `[1, 2^63-1]` — twenty characters at the ceiling —
> and there is deliberately **no big-integer story id**: `story add`
> against an epic whose highest story number is already at that ceiling
> **refuses**, with a message the tool composes naming the epic and the
> ceiling (amendment `constraint-refusals-compose-their-messages`),
> never a driver CHECK string and never an infrastructure error. Every
> bound is enforced at every write door — the verbs and `import` — and
> **re-checked afterwards by §7's R17**, because §8.5's loader seats
> rows no write door ever saw.

Why these numbers, measured rather than chosen: the longest epic slug in
this tracker is 18 runes and the longest artifact class 8 (measured this
pass, as of dump `e0f5a95e083a`), so 64 clears the observed population
by more than 3×; relpaths are path-shaped and the longest observed
relpath is already 60 runes — four short of the slug bound, in a
population of four artifacts — so their bound is the separate,
larger 512 — one number for both token classes would either refuse
lawful paths or make "bounded" mean nothing for a slug. The int64
ceiling is not chosen at all: it is the domain
`CAST(substr(id,2) AS INTEGER)` already reads, so any wider story number
is a number the existing query cannot compare.

### §8.1 — the write-time text rules are named as a class

One sentence appended inside §8.1's single body paragraph, directly after
the control-character parenthetical (§8.1 has no internal paragraph breaks;
the line anchor, not a paragraph boundary, pins the insertion point).
Proposed wording:

> These **write-time text rules** — this control-character gate and §4's
> identifier grammar and bounds — constrain what a **verb** may write,
> and nothing more. §8.5's loader validates statement shape and literal
> token form, not value domains, so a dump can seat text no verb would
> have accepted; §7's **R17** is this class's detection half. It is
> stated at the class rather than at either rule, because both were
> bypassed through the same door and a detection half written for one of
> them is one the next rule does not inherit.

The class-level statement is the ruling's own scoping: #72 directs the
rule be "scoped to the write-time text rules **as a class** (identifiers
and the control-character gate both bypassed via load)".

### §7 — R17, red, full and `--fast`, never `DBOnly`

R17 is the next free number: `R1`–`R13`, `R15`, `R16` are taken and R14
is folded into R1 (§7); `grep -rn "R17" --include="*.go" --include="*.md"`
finds no tracked use this pass.

Proposed row:

> | R17 | Every **stored** value satisfies the write-time text rule it
> was written under (§8.1): no text column holds a C0 control character
> or DEL — NUL (`0x00`) is a member of that checked set, and it is
> deliberately that set and not the wider Unicode `Cc`
> category, amendment `the-control-character-gate-names-its-set` — and
> every identifier matches §4's grammar **and** its bound: the epic
> slug's kebab shape and 64-rune bound, the story id's `S<decimal>`
> inside the int64 ceiling, the artifact class/scope/relpath and the
> path-dictionary root inside theirs. The rule **fetches raw values in
> SQL and judges them in Go**: SQL selects each text column, and the
> verdict is computed rune-wise by the same predicate family the
> write-time gate uses — control-set membership, §4's grammar regexp,
> rune-count bounds — so the grammar re-check is the write door's own
> predicate rather than a second, weaker one. A **pure-SQL** predicate
> is excluded and the reason is stated so it is not re-invented: on this
> project's driver SQLite's text functions (`LENGTH`, `GLOB`, `LIKE`,
> `substr`) treat a stored TEXT value as NUL-terminated, so a value
> prefixed with `0x00` reads as empty to all of them while the bytes are
> genuinely stored — a SQL scan would report neither its control bytes
> nor its length. The same choice closes the story-id tail: the shape is
> re-checked in Go and not by `ddl.sql`'s `CHECK (id GLOB 'S[0-9]*')`,
> whose `*` constrains nothing after the first digit. **Red.** Runs in
> full `verify`
> **and** in `--fast` — a scan of the text columns — but is
> **not** in the `DBOnly` set, which is R4's placement exactly
> (`internal/rules/rules.go:24-29,48-50`) and is load-bearing in both
> directions: `load` runs `DBOnly` alone (§8.5), and §8.5's door is
> bounded to grammar and execution posture by ratified decision, so R17
> must not enter it; and R1's second conjunct is gated on the `DBOnly`
> members (amendment `r1s-second-conjunct-gate-is-stated`), whose
> loader re-run would re-name a precisely named violation as an
> unhelpful "does not rebuild". **No verb can produce a finding here** —
> that is the rule's subject, and the R9 precedent it is built on: the
> state arrived through `load` or through raw SQL. Each finding says so
> and names the repair **at the source**, per R16's convention that a
> finding states what can and cannot clear it: re-write the value
> through its owning verb where one exists; where none does — a slug is
> permanent (§4) — repair the corpus and re-import, or repair the dump
> and `load --force`. A tracker that already carries such a value
> therefore goes **red on its first `verify` after this rule ships**,
> with the finding stating that no verb wrote it. The finding **bounds
> and escapes what it quotes**: the offending value is clipped to
> §11.1's identifier bound and a control byte is rendered as
> `0x%02x`, never emitted raw — a report that reproduced the flood it
> detects, or that pushed a control byte into the operator's terminal,
> would be the defect's second copy. |

And in §7's closing paragraph ("Every rule ships with a red fixture; a
gate that cannot fail is decoration"), one added sentence:

> **R17's fixture is built the only way its state is reachable**: a
> crafted dump `load`ed into a scratch tracker — plain `load`, no
> `--force`, the shape #72 reproduced — and then verified. One row per
> clause. A fixture that reached the state by raw SQL would test the
> rule against a state the rule's own message says arrives another way.

### §11.1 — a render-time bound on the sink

A new paragraph, placed after the capped-lists paragraph (the one
fixing `prime_cap` and the never-capped `sprint_goals[]`/`epics_active[]`).
Proposed wording:

> **Every rendered value is bounded.** `prime` — both the JSON payload
> and the human digest — the generated `STATE.md`, including its
> Recent-activity section, and every message
> quoting a **stored** value clip what they emit: a prose-class value
> (`epics_active[].goal`, `sprint_goals[].title`, and the `events.detail`
> STATE.md prints verbatim) at **1024 runes**; an
> identifier — slug, story id, class, scope, relpath, path root — at
> **its own §4 bound**, 64 runes for a slug, class or scope and 512 for
> a relpath or a path root; the argv tokens §6.1's refusals already clip
> stay at their landed **40**. Each cut
> falls on a **rune boundary**, never mid-codepoint, and a clipped value
> carries the trailing `…` marker §5.9's `detail` convention already
> uses, so a clipped value is visibly clipped and no consumer mistakes a
> prefix for the whole. The bound sits on the **sink**, not only on the
> write doors, for two reasons that are separately sufficient: §4's
> identifier bound alone is measurably insufficient — a lawful 18-rune
> slug carrying a 500 KB `goal` floods the same channel, and
> `epics_active[]` is uncapped by §2 — and only a sink bound covers the
> values §8.5 seated that no write door ever saw.
>
> Two costs are accepted with it, both stated rather than absorbed.
> **§2's "nothing hides" is traded at the margin**: a goal past 1024
> runes reaches the session truncated, and its full text is one
> `epic show` away. That is the trade this ruling makes deliberately —
> an unbounded channel hides everything by being unreadable, which is
> the worse form of the same failure. And the bound is per **value**,
> not per payload: `prime` stays O(active) in the **number** of entries,
> which §2 requires, so a tracker holding very many ACTIVE epics still
> renders a large payload. That count axis is **not closed here**.

Why 1024 for prose, measured rather than chosen: the longest epic goal
in this tracker is **695 runes** and the middle pair of its six goals
419/468 (measured this pass over the tracked dump, as of
`e0f5a95e083a`), so
1024 clears the observed maximum with headroom while capping one field's
contribution to the session-start channel at about 1 KB — 25 active
epics then cost tens of kilobytes where the task measured ~10 MB. A
bound at the argv 40 would clip **every goal in this repository**, which
is what makes prose a separate tier rather than a second use of the same
constant.

Why identifiers clip at §4's own bound and not at that 40: it makes the
render bound invisible to lawful data — **no value a verb could have
written is ever altered by the renderer**. A §4-legal slug is at most 64
runes, so it always renders whole, and `prime --json` keeps round-
tripping: an agent that reads `epics_active[].slug` and feeds it back to
`epic show` gets a token that still matches its row. Only an over-bound
value clips, and an over-bound value is by construction one no write door
accepted — a load-seated value R17 already reports red. One residue is
accepted with that: two distinct slugs sharing their first 64 runes
still render alike, but such a pair is illegal under §4 in both members,
so the ambiguity exists only on a tracker `verify` is already calling
red. The 40 keeps exactly its landed meaning — the argv tokens a refusal
echoes, `internal/verb`'s `bounded`
(`internal/verb/tasks.go:1071,1087-1092`) and `internal/ref`'s `clip`
(`internal/ref/ref.go:45,58-64`) — and is not extended to stored values,
where a second constant for the same class would be a second convention.

### §6.1 — one pointer clause

§6.1's error-shape bullet fixes a refusal's `code`, its exit and — since
`constraint-refusals-compose-their-messages` — who composes its message.
It gains one clause: **what a message may quote is bounded by §11.1's
render bound**, argv token and stored value alike. Stated here because a
message rule living only under a SessionStart heading is one a reader of
the error convention will not find.

## What implementing this actually touches

Named because the render bound is not the local edit it looks like. The
echo half's fix-queue residue is **inside** this change, not after it:

- `internal/cli/dispatch.go` echoes raw argv at four sites
  (`:85`, `:102`, `:128`, `:148` — read this pass), measured at ~200 KB.
  `bounded` is package-local to `internal/verb`, so this needs its own
  clip against the same constant; the precedent is `internal/ref`'s
  `clip`, which exists for exactly this reason (its own comment: the
  bound "lives HERE rather than at each door").
- `internal/verb/worklog.go:249-251` (`closedEpicRouteClause`)
  interpolates the **stored** slug raw into a route clause — reachable
  through a CLOSED giant-slug epic, derived from source rather than
  measured.
- `internal/verb/terminal_epic.go:152` interpolates the stored slug into
  the terminal-epic refusal — the stored-value class the ruling names by
  example. (The ruling's own anchor; the statement opens at `:152` and
  its format string continues on `:153`.)
- The renderers: `internal/verb/prime.go:591` (human digest) and its
  JSON fill (`prime.go:209-237`, `:428-445`), and, in STATE.md, **both**
  `internal/state/state.go:48-69` (`renderActiveEpics`) and
  `internal/state/state.go:110-138` (`renderRecentActivity`, which
  prints `events.detail` verbatim at `:128`) — the second is a stored-
  value sink of the same class and is easy to miss, since §11.1 names
  STATE.md as a whole while the echo half's queue named only the epics
  section. `detail` clips at the prose bound, per §5.9's own "short
  stated prefix" convention.

## Test obligations

1. **R17 red, one case per clause**: a control byte in a `goal`; a
   **NUL-prefixed** value, which is the case a SQL predicate cannot see
   and therefore the one that proves the verdict is computed in Go; a
   non-kebab slug; an over-bound slug; a story id outside `S<decimal>`,
   including one such as `S1x` that the schema's `GLOB` admits;
   an over-bound class, scope, relpath and path root. Each asserted by
   rule name **and** by message content, each reached by `load`ing a
   crafted dump per the fixture obligation above. The hostile bytes are
   **constructed at test runtime** from escaped Go or txtar literals —
   no tracked file stores a raw control byte, and the fixture stays
   printable, so `cat`, `diff` and a CI log cannot re-emit into a
   terminal the bytes the rule exists to keep out of one.
2. **R17 green on lawful content**: a tracker built entirely by verbs
   yields no R17 finding — including this repository's own dump, whose
   population the bounds were sized against.
3. **R17's own output is safe**: its message emits no raw control byte
   and no value past the identifier bound. Asserted on bytes, not on a
   human reading of the report.
4. **Partition membership, asserted directly, not inferred**: R17 runs
   in `verify` and in `verify --fast`, and is **absent** from
   `rules.DBOnly`. End to end — the joint assertion of #72's
   reproduction — a hostile dump still `load`s at exit 0 and the very
   next `verify` exits non-zero naming R17.
5. **Render bound**: `prime --json`, the human digest and `STATE.md`
   each clip a 500 KB goal to the prose bound, and `STATE.md`'s
   Recent-activity section clips a 500 KB `events.detail` to the same
   bound, with the payload's total
   size asserted under a stated ceiling; a multi-byte value is cut on a
   rune boundary (precedent and place:
   `internal/verb/rune_boundary_test.go`). And the invariant in the
   other direction, asserted rather than assumed: a lawful 64-rune slug
   survives `prime --json` **unclipped** and still resolves through
   `epic show`.
6. **Write-door bounds**: `epic create`, `paths set`, `paths move`,
   `link` and `import` each refuse an over-bound value, with the
   composed message and the exit §6.1 fixes for its code.
7. **The ceiling**: `story add` against an epic whose highest story
   number is `2^63-1` refuses with the composed message and no
   infrastructure error — extending the landed regression
   `TestMaxStoryNumScansASaturatedID`, which today covers the scan and
   not the message.
8. **The residue sites**: `dispatch.go`'s four argv echoes clip through
   the landed 40-rune argv bound, and `worklog.go`'s
   `closedEpicRouteClause` — a **stored** slug — through the identifier
   bound, asserted the way the echo half's landed tests assert theirs
   (`internal/verb/artifacts_test.go:122-132`'s independent
   `boundedCut` oracle — a test that computes its expectation by calling
   the function under test asserts nothing).

## What this change does NOT do

Stated because each was considered and excluded by the rulings' own
scoping, not overlooked:

- **It does not change §8.5.** `load` still admits a dump whose values
  no verb would have written; the door's grammar, its required-rows
  check and its closed `meta` key set are untouched, and no new check
  joins the load battery. Detection is post-hoc **by design** — ratified
  in #72's own filing on the ground that §8.5 bounds execution.
- **It adds no DDL CHECK and no schema version.** A CHECK would enforce
  at `load` by construction — the placement the ruling excludes — and
  would cost an §8.6 version bump for a rule two layers already carry.
- **It does not widen the control-character gate.** C0 + DEL is settled
  (`the-control-character-gate-names-its-set`); R17 re-checks that set
  and not a wider one. A finding to the contrary is a proposal to
  supersede that amendment, not a bug in this one.
- **It does not bound `show`, `log`, `epic show` or `list`.** Those are
  per-entity fetches an operator explicitly asked for. The sinks this
  ruling names are the session-start channel, the generated projection,
  and refusal messages.
- **It does not cap `epics_active[]` or `sprint_goals[]`.** They stay
  uncapped per §2, so `prime` remains O(active) in entry **count** and a
  dump seating very many ACTIVE epics still renders a large payload.
  R17 does not see that either: a count is not a grammar violation. The
  residue is stated in §11.1's text above and is the one axis of #73's
  finding this amendment leaves open. It is not left unowned: the count
  axis is filed as tracker task #191, so the residue has a record of its
  own rather than only a sentence in a change that excludes it.
- **It does not rewrite existing rows.** A tracker already carrying an
  out-of-bound or control-bearing value is reported, never silently
  repaired — `verify` observes, the write pipeline heals.

## Consequences accepted

A repository that ever `load`ed a foreign dump can go red on its first
`verify` after this ships, on a state no verb of its own produced. That
is the intended signal and the R16 convention makes it readable: the
finding says no verb wrote the value and names the repair at the source.
The alternative — leaving the write-time rules with no detection half —
is a specification that states a domain the store does not hold, which
is the shape §1.1's honesty principle exists to refuse.

Agents reading `prime` will occasionally meet a truncated goal. That is
the §2 trade this ruling accepts, and the `…` marker plus `epic show` is
what keeps it honest.

## Evidence anchor

All commands run this pass, in this repository.

- Loader validates no value domain:
  `grep -rn "validateText\|0x7f\|slugOK\|control" internal/load/*.go` —
  **no output**; the package is `build.go meta.go parse.go steps.go
  verb.go` (`ls internal/load/`).
- Write-time rules are verb-local: `internal/verb/epics.go:88-90`
  (`slugShape = regexp.MustCompile("^[a-z0-9]+(-[a-z0-9]+)*$")`,
  `slugOK`), `internal/verb/pipeline.go:451-464` (`validateText`,
  `if r < 0x20 || r == 0x7f`). No schema counterpart:
  `internal/schema/ddl.sql:41` is `slug TEXT PRIMARY KEY,` with no
  CHECK.
- R4's placement, the precedent for R17's:
  `internal/rules/rules.go:24-29` ("DBOnly runs the pure-SQL Stage-1
  subset `load` depends on: R6, R7, R8, R9, R12 … `load` keeps calling
  DBOnly alone") and `:48-50` (R4 "is not in DBOnly").
- The existing 40-rune bound: `internal/verb/tasks.go:1071`
  (`const editPrefix = 40`), `:1087-1092` (`bounded`);
  `internal/ref/ref.go:45` (`const tokenClip = 40`), `:58-64` (`clip`).
- The ceiling as landed: `internal/verb/stories.go:112-126`
  (`maxStoryNum`, and the comment recording why the `+1` moved to Go),
  `:156` (`sid = fmt.Sprintf("S%d", highest+1)`),
  `internal/schema/ddl.sql:114` (`id TEXT NOT NULL CHECK (id GLOB
  'S[0-9]*')`).
- Landed halves: `git log -1 --format="%h %s"` on `be78105`, `5686873`,
  `1bfe749` — the two echo batches and the crash fix, all present.
- Population sizes, as of dump `e0f5a95e083a`
  (`shasum -a 256 .selftracked/dump.sql`), measured this pass by reading
  the tracked dump, replaying it into an in-memory SQLite and taking
  `python3`'s `len()` over each decoded value — rune counts, not the
  byte counts SQL's `LENGTH` would give: epic goals n=6, lengths
  83/391/419/468/512/**695**; story titles n=53, max 147; task titles
  n=193, max 130; epic slugs max **18** (`tracking-integrity`);
  artifact class max **8** (`research`); artifact relpath max **60**,
  scope max 0; path-dictionary roots n=5, max 14.
- R17 is free: `grep -rn "R17" --include="*.go" --include="*.md"` finds
  no tracked use; §7's own table runs R1–R13, R15, R16 with R14 folded
  into R1.
- Rulings, verbatim in the tracker: `tasks.status_note` for #71, #72 and
  #73 in the tracked dump (`grep -o "INSERT INTO tasks (…) VALUES (7[123],…"
  .selftracked/dump.sql`), each recording the 2026-08-13 user-signed
  ruling this proposal implements.

## Application addendum (2026-08-13, spec-side application)

Recorded at application time, when the proposal's wording met the live
document:

1. **§7's `--fast` enumeration edited for self-consistency.** The
   pre-existing sentence defined the fast set as "every pure-SQL Stage-1
   rule (…) + R15"; R17 joins the fast set and is deliberately not
   pure-SQL, so the enumeration gained "…and R17 — which fetches by SQL
   but judges in Go (its own row states why) and joins the fast set on
   the same grounds". Without this the section contradicted its own new
   row. This edit is part of this amendment's application, not a separate
   change.
2. **§8.1 placement.** The control-character parenthetical sits mid-list
   in the serializer's semicolon-joined clause chain; inserting directly
   after it would sever that chain, so the class sentence landed at the
   end of the same single body paragraph.
3. **§6.1 anchor.** No single bullet fixes a refusal's code, exit and
   message composer at once; the pointer clause landed on the literal
   error-shape bullet, so the render bound governs every refusal message.
4. **Accepted style divergences** (veto welcome): the applied R17 row
   keeps its `internal/rules/rules.go` citation with line numbers, and
   the fixture obligation names task #72 in body text — both against the
   document's usual habit (one line-numberless Go citation; task ids only
   in revision history). Kept because the proposal's critic-verified
   wording is quoted verbatim.
5. **R17 row punctuation.** The applied row drops the proposal's
   sentence-final period before the closing `|` — no cell in §7's table
   ends with one.
6. **§11.1's third paragraph.** The "no value a verb could have written
   is ever altered by the renderer" invariant lives in this proposal's
   rationale, not in a quoted block; the application promotes that
   rationale to normative text as a third paragraph, minus its two
   line-numbered code citations (they age; the row's own file citation
   stands), and deliberately does not land the "Why 1024" measurement
   paragraph (population counts anchored to a dump hash age too).
7. **Item 1's inserted clause, full text.** The fast-set insertion ends
   "…and joins the fast set on the same grounds: cheap,
   serialization-free, no filesystem/git access." — the tail clause
   restates the enumeration's own grounds and is part of the applied
   sentence.

## Application addendum, code side (2026-08-13)

Recorded when the code half landed; each item is an implementation
judgment the proposal did not pin, adjudicated by the orchestrator:

1. The shared predicate lives in a new leaf package
   `internal/textrules` (the `internal/pathroot` precedent): write doors,
   R17 and the renderers all call one implementation, so the detection
   half cannot drift from the door it re-checks.
2. `events.entity` in STATE.md clips at a derived 642 (64+1+64+1+512 —
   the largest lawful `class@scope:relpath` composite); `events.at` is
   left unclipped (no §11.1 tier names a timestamp).
3. The worklog route-clause family (`closedEpicRouteClause`,
   `dissolvedEpicRouteClause`, `deadZoneClause`, `storyRouteClause`) now
   quotes STORED slugs/story ids at their §4 bound rather than the 40 the
   echo batches used — §11.1 forbids the argv 40 on stored values.
   `requireClosedEpic` keeps `bounded()`: it echoes the caller's argv.
4. `import` now refuses `S0` and other out-of-range story ids (§4 fixes
   `[1, 2^63-1]` at every write door); leading zeros stay admitted — the
   grammar is the regexp, and the door is not made stricter than §4's
   text.
5. R17's repair clause is one shared sentence covering both branches;
   its finding count is uncapped (each finding individually bounded) —
   no existing rule caps counts, and a cap would be invented behavior.
6. `worklog.story` is not grammar-checked by R17: R4 owns its shape
   bidirectionally, and double-reporting one defect is what R12's story
   half was amended to avoid.
7. TC-REG-18's fixtures adapted: its long-identifier legs (213-rune slug,
   201-rune story id) are now refused by §4's bounds before they reach
   the echo path they used to exercise; the slug leg re-seeded at 61
   runes (past 40, inside 64), the story-id clip assertion moved to
   `TestImportRefusesOverBoundIdentifiers` (a story id long enough to
   clip is past the int64 ceiling by construction). The test-design
   doc's TC-REG-18 row and an R17 row set are routed as a follow-up
   doc task, not silently skipped.
