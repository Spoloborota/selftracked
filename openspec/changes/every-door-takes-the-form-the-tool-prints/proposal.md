# Change: every door takes the form the tool prints

Target: `docs/v0-spec.md` §6.2's signature-conventions paragraph
(`docs/v0-spec.md:1367-1384`), which states the **story** half of the
split — "`story` verbs take the SPLIT positional pair `SLUG SID` (§6.3) —
the §4 combined form `epic:SLUG/SID` is reference grammar for
`show`/`log`/`link`, not the story verbs' argument shape"
(`docs/v0-spec.md:1378-1381`) — and never states the **epic** half: nothing
in any document says whether the `SLUG` positional and the `--epic SLUG`
flag take the bare slug only or also the `epic:SLUG` form §4 fixes as an
epic's reference (`docs/v0-spec.md:745`) and every epic verb prints. Also
§6.2's `list` and `ready` rows (`docs/v0-spec.md:1391`, `:1392`), whose
`--epic` filter answers a slug no epic carries with an empty listing at
exit 0.

Code at application time: the twenty-two slug doors enumerated below —
`internal/verb/epics.go`, `internal/verb/criteria.go`,
`internal/verb/stories.go`, `internal/verb/worklog.go`,
`internal/verb/tasks.go` — plus the seven story-verb print sites
(`internal/verb/stories.go:181`, `:270`, `:326`, `:355`, `:385`, `:425`,
`:460`) and the two filter bodies (`internal/verb/tasks.go:609-644` for
`list`, `:676-691` for `ready`).

Riders at application time: `docs/v0-test-design.md` §10 (heading
`docs/v0-test-design.md:3238`), which gains the regression rows and
recomputes §13's counts by script;
`docs/v0-entity-state-reference.md` §5.3 item 1 (`:1235-1237`), which
today states the story split and inherits the epic silence, §5.1 item 1
(`:794-796`), and §9's `list` / `ready` row (`:3421`);
`internal/scaffold/templates/PROMPT.md` and its two installed copies,
whose reference-form sentence (`internal/scaffold/templates/PROMPT.md:193`)
is the document that teaches `epic:SLUG` twenty-two lines above a catalog
of bare-`SLUG` signatures.

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql` or to the spec's §5 DDL block.** No new verb, no
new flag, no new positional, no change to any verb's arity. No stored value
changes: the strip happens on the argv token before the lookup, and what
reaches `epics.slug`, `events.entity` and the dump is byte-identical to
what reaches them today. Revision bump: the next free number at application
time (3.86 is current at drafting, `docs/v0-spec.md:13`).

Status: **accepted** · two owner rulings, user-signed 2026-08-13 and
recorded verbatim in each task's `status_note` — **#43** ("Ref-prefix
conventions differ per verb", raised 2026-07-25) and **#22** ("`list
--epic` accepts any slug silently: unknown or `epic:`-prefixed slugs return
0 rows, exit 0", raised 2026-07-25) — the #43 ruling directing that they be
carried as **one amendment** and the #22 ruling recording the same joint
adjudication. Review tier FULL (plan §5, D-EP7 — mandatory for anything
touching the spec) · **applied rev 3.87 spec-side** (§6.2's conventions
paragraph and its `list`, `ready` and `story` rows) on 2026-08-13, with
`docs/v0-entity-state-reference.md` rev 18 and `docs/v0-test-design.md`
rev 31 riding along; **code applied 2026-08-13** — the dispatcher's one
normalization point and its respell, the registry's strip markers on all
twenty-two doors, the seven story print sites, the `list`/`ready` existence
check, the reference doors' teaching refusal, and the test shapes below.

Every line citation in the body is a **drafting-time** one, true against
commit `73914f5c1542`; this landing moved some of them, and the landed
locations are named in the two application addenda at the end.

## Why

### The epic half of the split is stated nowhere (#43)

§6.2's conventions paragraph is careful about the story half and silent
about the epic half. It says the story verbs take `SLUG SID` and that
`epic:SLUG/SID` is "reference grammar for `show`/`log`/`link`, not the
story verbs' argument shape" (`docs/v0-spec.md:1378-1381`). It never says
what the `SLUG` in that pair may look like. A grep for a statement that the
slug positional is bare — `bare slug`, `bare SLUG`, "without the `epic:`",
"no `epic:` prefix", `prefix-free`, `unprefixed` — across `docs/v0-spec.md`,
`docs/v0-entity-state-reference.md`, `docs/v0-test-design.md` and
`internal/scaffold/templates/PROMPT.md` returns nothing (command and empty
output in the evidence anchor). The rule exists only in the code, as
twenty-two independent lookups against a column.

### The tool's own output teaches forms its own doors refuse, in both directions

Measured, both directions, on a throwaway tracker:

**Outward.** `epic create demo --goal …` prints `epic:demo [BACKLOG]`;
`epic activate demo` prints `epic:demo -> ACTIVE`; `epic show demo` prints
`epic:demo [ACTIVE] …`. Feed any of those printed tokens back to any epic
door and it refuses: `epic show epic:demo` → `{"code":"not-found"}`, `no
epic "epic:demo"`, exit 1. The tool prints one spelling and accepts the
other.

**Inward.** `story ready demo S1` prints `demo/S1 -> READY`. Feed that
printed token to the surface §6.2 names as the story's reference grammar
and it refuses: `show demo/S1` → `{"code":"usage"}`, `invalid reference:
"demo/S1"`, exit 1. `demo/S1` is not a §4 reference of any kind — the
grammar requires the `epic:` head (`internal/ref/ref.go:86-92`) — so six
story transitions and `story add` print a token no verb in the binary
accepts. Meanwhile the same story is `epic:demo/S1` in `show`
(`internal/verb/tasks.go:476`), in `edit` (`:1403`), and in every
`events.entity` row the story verbs write
(`storyEntity`, `internal/verb/stories.go:111`).

The generated agent contract carries the contradiction in one screen:
`internal/scaffold/templates/PROMPT.md:193` states "`#NN` for a task,
`epic:SLUG` for an epic, `epic:SLUG/SID` for a story", and twenty-two lines
later the catalog lists `epic show SLUG`, `story ready SLUG SID`, `criteria
add SLUG` (`:215-227`). A fresh agent reading it top to bottom learns one
spelling and then meets another.

### §10's rule is extended to the CLI surface, and it prices the alias

The ruling's own ground is that "the spec's own section-10 rule anticipated
this instance by name and the alias cost was weighed" (#43's `status_note`,
user-signed 2026-08-13). That is quoted as the ruling's ground, not
restated as this document's finding, because §10's own text is narrower
than the sentence suggests and the gap is worth naming rather than
inheriting.

What the bullet states (`docs/v0-spec.md:2233-2242`) is a rule about **the
importer's vocabulary**: a field the importer accepts carries "the same
name as the flag that writes it, and where history has left two names for
one field, the importer accepts both and both surfaces' refusals name
both". Its reach past the importer is a parenthetical, and a loose one —
"Stated as a rule rather than as one field's fix because the same defect
exists in other fields (**per-verb ref-prefix conventions**, flags accepted
but ignored)" puts one family label over two unlike members: this task
(#43) and the flag-accepted-but-ignored defect (#29, `--json` silently
ignored by `rel`/`paths ls`, since fixed under #108). So §10 names the
family and makes it findable; it does not state the CLI contract this
amendment writes. **This proposal extends §10's principle from the importer
to the CLI surface** — that extension, not a pre-stated instance of the
rule, is what the reviewer is being asked to weigh.

The same bullet prices what the extension costs: "Aliases are a permanent
cost and accumulate; a second one is the point at which 'the vocabulary is
per-tool' needs a stronger mechanism than goodwill"
(`docs/v0-spec.md:2241-2242`). This is that second alias. The ruling
weighed it and took it.

### Decidability, and why the tolerance is one-directional

A slug is `^[a-z0-9]+(-[a-z0-9]+)*$` (`internal/textrules/textrules.go:51`),
bounded 1–64 runes (`docs/v0-spec.md:761-762`,
`internal/verb/epics.go:88-90`). **A colon can never appear in a lawful
slug**, so the set of tokens beginning `epic:` and the set of lawful slugs
are disjoint: stripping a leading `epic:` can never shadow a real epic and
can never be ambiguous. Measured: `epic create epic:demo2` is refused
`{"code":"usage"}`, `"epic:demo2" is not a kebab-case slug` — a slug
carrying a colon cannot be created in the first place.

The reverse tolerance — ref doors accepting a bare slug — is **not** taken,
and not merely for scope. §6.2 states an invariant that forbids it:
"`link archive|unarchive` keyword dispatch is unambiguous by construction:
the §4 ref grammar cannot produce the bare tokens `archive`/`unarchive`"
(`docs/v0-spec.md:1381-1383`). Both `archive` and `unarchive` match the
kebab grammar above. A ref door that read a bare kebab token as an epic
would make `link archive <ref>` ambiguous between the keyword and an epic
named `archive`, breaking an invariant the specification says the grammar
must preserve. The asymmetry is forced, and this proposal states it as a
finding rather than a preference.

### The silent filter (#22), and the sibling flag that was already fixed

`list --epic SLUG` and `ready --epic SLUG` append `AND epic = ?` /
`WHERE epic = ?` with no existence test (`internal/verb/tasks.go:634-637`,
`:684-687`). Measured: `list --epic epic:demo`, `list --epic no-such-epic`
and even `list --epic 'NOT A SLUG!!'` each print nothing and exit 0 —
indistinguishable from "this epic has no tasks", which is a real and common
state.

The same verb already refuses this on its sibling flag, and the code says
why in its own words. `checkStatusFilter`
(`internal/verb/tasks.go:655-671`) was landed by #98 item (2), and its
comment reads: "The filter is an equality test against a closed column, so
a value no task can carry matches nothing BY CONSTRUCTION — and `list` used
to answer that with an empty listing at exit 0, which reads exactly like
'no task is in this status'." `--epic` is the same shape of filter on the
same verb and was left out of that sweep; `ready`, which has no such guard
at all, is the same flag on the same slug domain and is scoped in as one
unit by the ruling. The #94 precedent settled the direction for the epic
domain specifically — a slug no epic carries refuses `not-found` at exit 1
rather than exiting 0 (`TC-REG-02`, `docs/v0-test-design.md:3266`) — and
the message is already shipped at six sites of the exact not-found shape,
`refuse("not-found", "no epic %q", …)` (`internal/verb/epics.go:148`,
`:420`; `internal/verb/tasks.go:392`, `:1354`;
`internal/verb/terminal_epic.go:125`; `internal/verb/worklog.go:165`).
Six is the count of that shape, not of the substring: a seventh site spells
the same three words in a different message and a different class —
`refuseConstraint("no epic %q to link %s to", …)`, code `constraint`
(`internal/verb/artifacts.go:287`; `refuseConstraint`,
`internal/verb/tasks.go:113-115`; `codeConstraint`,
`internal/verb/pipeline.go:56`) — and is named here, outside the
population, so a reader grepping `no epic %q` finds seven and knows which
one these two flags do not reuse.

The two halves are one change because #22's own ruling says so: the
tolerate-`epic:` ruling is what makes `epic:SLUG` **a correct query** at
these two flags rather than a refusable one, so shipping #22 alone would
land a refusal that #43 immediately has to unland.

## The door population

Re-derived at drafting from the registry, not inherited from the triage
count. Twenty-two doors take an epic slug as a bare token — eighteen as a
positional, four as an `--epic` flag value:

| # | Door | Registration |
|---|---|---|
| 1 | `epic create SLUG --goal G` | `internal/verb/epics.go:32` |
| 2 | `epic activate SLUG` | `internal/verb/epics.go:39` |
| 3 | `epic pause SLUG --why` | `internal/verb/epics.go:45` |
| 4 | `epic dissolve SLUG --why` | `internal/verb/epics.go:55` |
| 5 | `epic show SLUG` | `internal/verb/epics.go:65` |
| 6 | `epic close SLUG` | `internal/verb/epics.go:78` |
| 7 | `criteria add SLUG` | `internal/verb/criteria.go:81` |
| 8 | `criteria met SLUG SEQ` | `internal/verb/criteria.go:96` |
| 9 | `criteria check SLUG` | `internal/verb/criteria.go:103` |
| 10 | `criteria edit SLUG SEQ` | `internal/verb/criteria.go:110` |
| 11 | `story add SLUG --title` | `internal/verb/stories.go:42` |
| 12 | `story ready SLUG SID` | `internal/verb/stories.go:49` |
| 13 | `story start SLUG SID` | `internal/verb/stories.go:55` |
| 14 | `story block SLUG SID` | `internal/verb/stories.go:61` |
| 15 | `story unblock SLUG SID` | `internal/verb/stories.go:68` |
| 16 | `story done SLUG SID` | `internal/verb/stories.go:78` |
| 17 | `story dissolve SLUG SID` | `internal/verb/stories.go:89` |
| 18 | `worklog add SLUG --story` | `internal/verb/worklog.go:23-24` |
| 19 | `create --epic SLUG` | `internal/verb/tasks.go:178` |
| 20 | `edit <ref> --epic SLUG` | `internal/verb/tasks.go:1183` |
| 21 | `list --epic SLUG` | `internal/verb/tasks.go:614` |
| 22 | `ready --epic SLUG` | `internal/verb/tasks.go:679` |

**Twenty-one of these resolve an epic that must already exist. One —
`epic create` — mints the slug and is the only door where an existing epic
is a refusal rather than a precondition.** That partition is what makes the
ruling's number exact: the twenty-one doors it names are this table minus
`epic create`. The count is reported both ways here rather than silently
reconciled, and how `epic create` is treated is an unpinned choice below.

Method, stated so it can be re-run: every `cli.Sub` in the registry was read
for a `SLUG` positional or an `--epic` string flag
(`grep -n 'Usage:' internal/verb/*.go`, then each registration read); each
candidate was then exercised with `epic:demo` against a live tracker and its
refusal recorded (evidence anchor). Doors deliberately excluded and why:
`link`/`unlink` take `<id|epic:SLUG>` — a §4 **reference**, already
requiring the prefix, so they sit on the other side of the divergence;
`show`, `edit` and `log` take `<ref>` for the same reason; `worklog add
--story` takes a story id or `V-N`, not a slug; `import`'s corpus `epic`
cells are a data door, not a CLI one.

## What changes

### The strip rule

The strip operates on the **parsed value** — the `--epic` flag's value
after `fs.Parse` (`internal/cli/dispatch.go:98`), and a positional after
`splitPositionals` has taken it out of argv (`:72`) — at **one shared
normalization point**, not on a raw argv token at twenty-two call sites.
Two things follow, and they are why the rule is worded over the value
rather than over the token:

- **The two flag syntaxes are one invocation.** `--epic epic:demo` and
  `--epic=epic:demo` both yield the value `epic:demo` from the stdlib
  parser, and both are tolerated. A rule written over "an argv token
  beginning with `epic:`" would cover the first and miss the second,
  because the combined form arrives as one token that begins with
  `--epic`; a tolerance that depends on which of two equivalent CLI
  spellings the caller typed is not a tolerance.
- **No door can order its lookup before the strip.** The guarantee below is
  structural only if the normalization happens once, above the verb bodies.
  Twenty-two independent call sites are twenty-two chances to order it
  wrongly and door twenty-three's chance to omit it — and it is what makes
  obligation 1's registry-driven case a test of a rule rather than of
  twenty-two copies of one.

At that point, a value beginning with the exact lower-case literal `epic:`
has that prefix removed **once**, before the §4 shape check and before any
database lookup. Everything downstream — the shape check, the bound, the
lookup, the stored value, the events entity — sees the stripped value and
nothing else. The one thing that does not is the **refusal message**, which
quotes the caller's original spelling; that is a rule of its own, with its
own ground, below.

Precisely:

- **One strip, not a loop.** `epic:epic:demo` becomes `epic:demo`, which is
  not a lawful slug and refuses — quoting `epic:epic:demo`, the spelling
  that was typed. A repeated strip would invent a spelling no surface
  prints.
- **Leading only, exact case.** `demo:epic` and `EPIC:demo` are untouched;
  both then fail the kebab grammar. §4 fixes the reference head as the
  literal `epic`, and a case-folding strip would accept a form the
  reference grammar itself refuses.
- **The result must still be a lawful slug.** `epic:demo/S1` at a story
  verb strips to `demo/S1`, which carries a `/` and is refused. The story
  verbs **keep the split pair**: the combined §4 form is not admitted as a
  single positional, which the dispatcher's arity check already refuses
  before any verb body runs (measured: exit 2).
- **Empty before the strip is the sentinel; empty BY the strip is a
  refusal.** `--epic ""` carries no prefix, is untouched, and remains
  §6.1's absent-flag sentinel (`docs/v0-spec.md:1289-1295`): "no filter" at
  `list`/`ready`, "flag not given" everywhere else. The literal token
  `epic:` is the other case and must not collapse into it. It strips to the
  empty string, and a value that becomes empty **by** stripping is refused
  `usage`, the message naming that `epic:` carries no slug. Without that
  clause `list --epic epic:` and `ready --epic epic:` would take the
  sentinel path and print every task at exit 0
  (`internal/verb/tasks.go:634`, `:684-687`) — the silent-empty answer #22
  exists to remove — while `create --epic epic:` and `edit <ref> --epic
  epic:` would behave as if the flag had not been given. The refusal is
  part of the strip's own definition, not a gate bolted onto two flags, so
  it holds at all twenty-two doors: at the eighteen positionals the bare
  token `epic:` is refused the same way rather than read as a missing
  argument.
- **What a malformed post-strip value refuses with is the door's existing
  answer, not a new uniform one.** `epic create` is the one door that
  shape-checks before it writes (`internal/verb/epics.go:101-106`), so it
  refuses `usage`, `"…" is not a kebab-case slug`; the twenty-one resolving
  doors go straight to a lookup on `epics.slug` and refuse `not-found`. The
  strip changes neither, and this proposal does not paper them into one
  contract: what it adds is the strip and its ordering. The one refusal
  class the strip itself fixes is the stripped-to-empty case above, which
  is `usage` at every door because there is no slug left to look up.
- **No stored value changes.** The prefix never reaches a column. Two
  invocations differing only in the prefix produce byte-identical database
  and dump state.

### §6.2 — the conventions paragraph states the epic half

Proposed wording, appended to the paragraph that today states only the
story half:

> The epic-naming token is the **bare slug** in every signature above, and
> every door that takes one also **accepts the `epic:SLUG` form** §4 fixes
> as an epic's reference and every epic verb prints (amendment
> `every-door-takes-the-form-the-tool-prints`): a leading `epic:` is
> stripped **once** from the **parsed value** — the flag's value after
> parsing, the positional after the dispatcher's split, so `--epic
> epic:SLUG` and `--epic=epic:SLUG` are one invocation — at a single
> normalization point before the §4 shape check and before any lookup, so
> the two spellings are one query and nothing but the token differs. A
> value that becomes **empty by stripping** — the bare token `epic:` — is
> refused `usage` and is never read as §6.1's absent-flag sentinel, which
> remains the value that was empty before the strip. A refusal quotes the
> caller's spelling, not the stripped residue. The strip is decidable by
> construction — §4's kebab grammar admits no colon, so no lawful slug can
> begin `epic:` — and it is **one-directional**: a reference door (`show`,
> `edit`, `log`, `link`, `unlink`) does **not** accept a bare slug, because
> a bare kebab token there would collide with the `link archive|unarchive`
> keyword dispatch this section states as an invariant. The story verbs
> keep the split pair either way: `epic:SLUG/SID` is not admitted as a
> single positional.

### §6.2 — the story verbs print the reference form

The six story transitions and `story add` print `epic:SLUG/SID`, the §4
reference form, where they print `SLUG/SID` today:

    $ selftracked story add demo --title 'first story'
    epic:demo/S1 [PLANNED]
    $ selftracked story ready demo S1
    epic:demo/S1 -> READY

Ground: the printed token becomes a token the reader can paste into the
next command. Today `demo/S1` is accepted by no verb in the binary, while
`show`, `edit` and every `events.entity` row already spell the same story
`epic:demo/S1`. This is the half of the divergence the strip cannot fix,
because the story verbs are not where the combined form is read — they are
where it is written.

**The `--json` documents do not change.** Every story transition emits
`printStoryState`'s three keys — `epic`, `story`, `status`
(`internal/verb/stories.go:134-137`) — and `show` on a story emits the same
two split keys (`internal/verb/tasks.go:468-470`). JSON names the two halves
of the reference; the text line names the reference. §6.1's "keys mirror the
verb's text output" (`docs/v0-spec.md:1235`) is about **which facts** the
document carries, and both halves are carried either way; concatenating them
into one key would make this the only surface in the tool where a story
arrives as a single string.

### §6.2 — `list --epic` and `ready --epic` refuse a slug that names no epic

Both flags gain an existence check before the filter is applied. A value
that (after the strip) names no row in `epics` refuses with the already-
shipped message and code: `{"code":"not-found"}`, `no epic "<slug>"`, exit
1, nothing printed on stdout.

    $ selftracked list --epic no-such-epic
    {"error":{"code":"not-found","message":"no epic \"no-such-epic\""}}   [exit 1]
    $ selftracked list --epic epic:demo
    #1 a task [NEEDS-TRIAGE]                                             [exit 0 — stripped]
    $ selftracked list --epic ''
    (every task — the absent-flag sentinel, unchanged)                   [exit 0]
    $ selftracked list --epic epic:
    {"code":"usage"} — `epic:` carries no slug                           [exit 1]

One rule, not two: **existence**. A malformed slug (`'NOT A SLUG!!'`) names
no epic and takes the same refusal, so no separate shape gate is added at
these two doors — which is what the ruling's "refuse an unknown or
`epic:`-prefixed slug with the already-shipped not-found" states, the
`epic:`-prefixed case having been folded into the strip by the joint
adjudication.

The `--epic epic:` line in the transcript is not a second gate either.
That literal token strips to the empty string, and the strip's definition
refuses that (`usage`, naming that `epic:` carries no slug) rather than
handing it on as §6.1's absent-flag sentinel. The refusal fires at all
twenty-two doors, not two; it is stated here because these are the two
doors where the alternative is silent — an unrefused `epic:` would print
the whole backlog at exit 0 and read as "this epic has no tasks", which is
the exact answer #22 is here to remove.

### The teaching shape of both surfaces' refusals

The two surfaces on which an epic is named are the **slug doors** and the
**reference doors**, and §10's rule for a two-spelling field is that "both
surfaces' refusals name both" (`docs/v0-spec.md:2236-2238`). Applied here:

- **A slug door's refusal quotes the caller's original spelling**, bounded
  as every refusal already bounds it (§11.1) — never the stripped residue.
  `epic show epic:ghost` refuses `no epic "epic:ghost"`, which is what it
  refuses today, so this message does not move at all. The stripped echo
  was drafted first and is rejected on its product with the one-strip rule:
  `epic:epic:demo` strips once to `epic:demo`, is not a lawful slug, and
  would be refused `no epic "epic:demo"` — quoting back a string this very
  amendment makes a **valid accepted spelling**. The reader would be shown a
  spelling that works as the spelling that failed, and the refusal would
  actively mis-teach. Echoing what was typed is the only rule that cannot
  produce that collision. Where the value is not a lawful slug even after
  the strip, the door's `usage` refusal names **both** accepted spellings —
  `SLUG` and `epic:SLUG` — so a reader who guessed a third learns the
  closed list from the binary instead of from a document.
- **A reference door's refusal names the prefixed forms.** `show demo`
  today refuses `invalid reference: "demo"`, which is true and teaches
  nothing; a token that is a lawful kebab slug is refused naming
  `epic:SLUG` for an epic and `epic:SLUG/SID` for a story — the forms that
  door does take. This is the direction that stays strict, so the refusal
  is the only place the reader can learn it.

Reading declared: "both surfaces" is read as the slug doors and the
reference doors, by analogy with §10's own two surfaces (the flag and the
corpus). The competing reading — the two doors in #22's scope, `list` and
`ready` — is narrower and is already satisfied by reusing the shipped
message. Named here because it is an interpretation of the ruling's phrase,
not a quotation of it.

## Test obligations

Rows land in `docs/v0-test-design.md`. §1's rule is one row per case, and
§13's counts are recomputed by `scripts/check-test-design.py`, **never by
hand** (1681 cases, `TC-REG` 30, `TC-DISP` 52 at drafting,
`docs/v0-test-design.md:3388` for the total, `:3406` and `:3400` for the two
prefix rows).

1. **The tolerance is registry-driven, not per-verb.** For **every** door in
   the table above, the same invocation with `SLUG` and with `epic:SLUG`
   produces byte-identical stdout, exit code and resulting dump. Driven off
   the registry the way `TC-REG-14` is driven off it
   (`docs/v0-test-design.md:3278`), so a door added tomorrow is covered
   without anyone remembering to cover it. This is the row that makes
   "all twenty-one" a test rather than a claim. The four `--epic` doors
   carry the same assertion for `--epic=epic:SLUG` as for `--epic
   epic:SLUG`: the strip is defined over the parsed value, so the two flag
   syntaxes must be byte-identical too, and only a case that types the `=`
   form measures it.
2. **One strip, not a loop, and the refusal quotes what was typed**:
   `epic:epic:demo` refuses at every door, and the refusal text contains
   `epic:epic:demo` and **not** the bare `epic:demo` residue — the residue
   is a spelling this amendment makes valid, so an echo of it would print
   an accepted spelling as a refused one. Assert on the message, not only
   on the code.
3. **Leading and exact-case only**: `EPIC:demo` and `demo:epic` are refused;
   neither is treated as a prefixed form. The refusal **class** asserted per
   door is the door's existing one — `usage` at `epic create`, which shape-
   checks before it writes, and `not-found` at the twenty-one resolving
   doors — not one class across all twenty-two. The row states that
   divergence deliberately: it is shipped behaviour the strip does not
   change, and a case asserting a uniform class would fail on it.
4. **The combined form is still not a positional**: `story ready
   epic:demo/S1` refuses on arity (exit 2), and `story ready epic:demo/S1
   S1` refuses because `demo/S1` is not a lawful slug. The split pair
   survives the tolerance.
5. **The prefix does not reach storage**: after `story add epic:demo --title
   T`, `stories.epic` is `demo`, the `events.entity` is `epic:demo/S1`
   (unchanged), and the regenerated `dump.sql` is byte-identical to the one
   the bare invocation produces. Assert on the dump, not on the verb's echo.
6. **The reverse tolerance is absent, deliberately**: `show demo`, `log
   demo`, `edit demo --goal G`, `link demo <artifact> --role R` each still
   refuse, and `link archive <artifact-ref>` still dispatches on the keyword
   with an epic named `archive` present in the tracker. This is the
   negative control that pins the one-directionality; without it a later
   "symmetry" fix breaks §6.2's keyword invariant silently.
7. **The story verbs print the reference form**: each of the seven print
   sites emits `epic:SLUG/SID`, and the emitted token is then fed to `show`
   in the same case and accepted. The round trip closing is the contract,
   not the string.
8. **The story transitions' `--json` is unchanged**: the three split keys,
   same spellings, no combined key.
9. **`list --epic` / `ready --epic` refuse**, per the ruling **as a
   regression row**: unknown slug → `not-found`, exit 1, empty stdout;
   `epic:<existing>` → the same rows the bare form returns, exit 0;
   `--epic ""` → unfiltered, exit 0 (the sentinel's negative control);
   `--epic epic:` → `usage`, exit 1, empty stdout — the case that pins
   stripped-to-empty apart from the sentinel, and the one whose regression
   is silent (an unrefused `epic:` prints the whole backlog at exit 0, the
   defect this row exists to catch); malformed slug → `not-found`, not a
   second refusal class.
10. **Placement of the regression rows.** §10 derives its population by
    construction — "one case per adjudicated defect task" over #93–#98 and
    #101–#123, with #163 named explicitly as the one row joining from
    outside (`docs/v0-test-design.md:3240-3261`). #22 and #43 are likewise
    outside that population, so the applier extends that naming paragraph
    for both rather than leaving the derivation rule looking violated.
11. **Existing rows that must stay green and are NOT rewritten**:
    `TC-REG-02` (`docs/v0-test-design.md:3266`, the #94 `not-found` sweep —
    the direction this change extends, not alters), `TC-TASK-181`
    (`:1452`, `ready --epic` filters to one epic), `TC-DIM-24` (`:2737`,
    both flags filter on `tasks.epic`), and `TC-OBS-115`/`TC-OBS-119`
    (`:2884`, `:2888`), whose `show` assertions already pin the
    `epic:SLUG/SID` form the story verbs are moving to.
12. **Fixtures this landing edits rather than leaves to fail** — measured,
    four lines: `test/e2e/testdata/commits-shape-is-gated-at-both-doors.txtar:67`,
    `:74`, `:80` (`shapes/S1 -> DONE` and siblings) and
    `test/e2e/testdata/TC-REG-03-story-titles-are-editable.txtar:22`
    (`ep/S1 [PLANNED]`). No Go source asserts either form, so the whole
    blast radius is those four txtar lines; the two neighbouring fixture
    lines that already assert `epic:SLUG/SID` (`TC-REG-03:28`,
    `TC-OBS-115:28`) are NOT edited and must stay green — they are the
    control that the new spelling is the one `show` already emits.
13. **The literal token `epic:` is refused at every door**, positional and
    flag alike, and is never read as an absent flag or a missing argument:
    `epic show epic:`, `criteria add epic:`, `story add epic: --title T`,
    `worklog add epic: --story S1`, `create --epic epic:` and `edit <ref>
    --epic epic:` each refuse `usage` at exit 1 and write nothing — asserted
    against the dump at the write doors, because there the failure mode is a
    row that lands with no epic rather than a wrong message. Driven off the
    same registry walk as obligation 1, for the same reason: the clause
    belongs to the strip, so door twenty-three inherits it.

## What this change does NOT do

- **It does not touch `log`.** `log <ref>` answering an unknown ref with
  silence at exit 0 is the same defect class and is **split out as task
  #182** by the #22 ruling — "`log` is a trail reader, weaker member,
  separable". `log epic:ghost` and `log '#9999'` stay exit 0 after this
  lands. Named so the gap is a decision, not an oversight.
- **It does not make reference doors accept a bare slug.** One-directional,
  for the `link archive` reason above.
- **It does not change `prime`'s human digest**, which prints an epic's
  slug bare (`demo — a demo epic …`). §11.1 governs that payload and states
  it is explicitly outside the stable contract; a rendering change there
  travels §11.1, not §6.2.
- **It does not touch `import`.** A corpus's `epic` cells keep their present
  domain (`checkEpicSlug`, `internal/verb/import_insert.go:229`). §10's rule
  is about the importer accepting the **flag's** name for a field, and the
  slug is not a two-named field on the corpus side; extending the strip to a
  file format is a separate decision with a separate blast radius.
- **It does not add a shape gate to `list --epic`/`ready --epic`.** One
  rule, existence, per the ruling. The stripped-to-empty refusal is not
  that gate: it belongs to the strip's own definition and fires at all
  twenty-two doors, on the one value the strip itself destroys.
- **It does not touch the absent-flag sentinel** (§6.1,
  `docs/v0-spec.md:1289-1295`), at these two flags or anywhere else. `--epic
  ""` keeps meaning exactly what it means today. What changes is that a
  value which becomes empty **by** stripping never reaches the sentinel: it
  is refused first, so the sentinel keeps its present population rather than
  quietly gaining `epic:` as a second spelling of "flag not given".
- **It changes no `--json` document.** Not the story transitions', not
  `show`'s, not any error object's shape — only one error object's
  `message` text, at doors that already emit that code.
- **It adds no new refusal code.** `not-found` and `usage` are both shipped;
  `list`/`ready` gain their first `not-found`, and `ready` its first
  refusal of any kind from its own body (the stripped-to-empty `usage`),
  but no new class.
- **It does not change any verb's arity, positional count or flag set**, so
  §3.2's dispatcher is untouched.
- **No schema change, no schema-version bump, no dump migrates.**

## Consequences accepted

- **`list --epic` and `ready --epic` gain a query.** Both are read verbs
  that today issue exactly one statement; the existence check makes it two
  (`SELECT 1 FROM epics WHERE slug = ?` against the primary key). That is
  the cost actually paid, and it is the cost `checkStatusFilter` did not
  pay because its vocabulary is a compile-time slice
  (`internal/verb/tasks.go:651-653`) while an epic's domain lives in the
  database.
- **Two shipped exit codes change.** `list --epic <unknown>` and `ready
  --epic <unknown>` move from 0 to 1. The ruling records that nothing
  consumes the current exit 0; re-derived at drafting, a repository-wide
  grep for `list --epic` / `ready --epic` returns eight lines, all of them
  documentation or tracker rows and none a script, hook, skill or test
  (command and output in the evidence anchor). A caller outside this
  repository that scripted the silent-empty behaviour breaks, loudly, which
  is the direction the #94 and #98 precedents chose.
- **Seven shipped stdout lines change shape.** Any harness pinning the bare
  `SLUG/SID` form is edited by this landing rather than left to fail — four
  lines, enumerated above.
- **A second alias is bought, and §10 says what that costs.** After this,
  the tool accepts two spellings for an epic at twenty-one or twenty-two
  doors. §10's own sentence — "a second one is the point at which 'the
  vocabulary is per-tool' needs a stronger mechanism than goodwill"
  (`docs/v0-spec.md:2241-2242`) — is the standing invitation to build that
  mechanism, and this amendment does not build it. Recorded so the next
  alias meets a written precedent rather than a fresh argument.
- **The strip is a permanent surface.** It cannot be withdrawn without
  breaking callers that adopt it, and it is not gated behind a flag. That
  is what "tolerate" means and it is what was ruled.
- **A refusal keeps echoing the caller's own token, and that echo is now
  load-bearing.** A caller who typed `epic:ghost` is told `no epic
  "epic:ghost"`, exactly as today — the strip moves the lookup, not the
  message. The cost accepted is the reading it invites: the quoted token
  carries a prefix that WAS accepted, so the message alone does not tell the
  reader which half failed. That is paid deliberately, because the
  alternative — echoing the searched-for residue — prints a spelling this
  amendment makes **valid** as the spelling that was refused (`epic:epic:demo`
  → `no epic "epic:demo"`), and a message that misnames a working spelling
  is worse than one that is merely terse.
- **Publication: nothing new is exposed.** No new value is stored, printed
  from storage, or written to the dump; the only new text on any surface is
  a slug the caller supplied, already bounded by `bounded` at every refusal
  site it reaches (§11.1).
- **`verify` is untouched.** No rule gains or loses a check: R8's entity
  resolution reads `events.entity`, which this change leaves byte-identical.

## Choices this ruling does not pin

Listed so the applier does not read a drafting decision as a ruled one.
Each carries this proposal's recommendation; all are cheap to overturn
before the code lands. One exception, marked in place: **item 3 was
resolved in review** and its resolution is normative in "The strip rule"
above — it is kept here, under its number, so a reference to "choice 3"
lands on the answer.

1. **Whether `epic create` joins the tolerance** — the door the ruling's
   count of 21 excludes. Recommended: **yes, all twenty-two**, so the rule
   is "every door that takes a slug" rather than "every door except the one
   that mints it", and `epic create epic:demo` creates `demo` instead of
   refusing a form the very next command prints. Nothing is lost: a slug
   containing a colon is unconstructible, so the strip removes no
   expressible name. If the owner reads the 21 as exact, `epic create`
   keeps today's `usage` refusal and the difference is one door and one
   test row.
2. **Whether `story add`'s creation line joins the six transitions** in the
   printed-form change. The ruling says "story transitions"; `story add`
   prints the same `SLUG/SID [PLANNED]` shape
   (`internal/verb/stories.go:181`). Recommended: **yes** — one shape, one
   spelling; a `story add` that printed a token `show` refuses would leave
   the defect alive at the one door a reader meets first.
3. **Where the strip is implemented — no longer open; resolved in review
   and stated in "The strip rule" above.** The drafted fork was a shared
   helper called at each door's `Run` versus a declarative marker on
   `cli.Sub` applied before `Run`. It is settled against the per-door
   helper, on two grounds the fork's own wording missed: the strip is
   defined over the **parsed value**, so `--epic=epic:SLUG` and `--epic
   epic:SLUG` cannot diverge; and it is applied at **one shared
   normalization point** above the verb bodies, so no door can order its
   lookup before the strip and obligation 1's registry-driven case tests a
   rule instead of twenty-two copies of one. What remains genuinely open is
   only the mechanism that reaches that one point — a `cli.Sub` marker the
   dispatcher honours (recommended: it is where the registry already
   declares a door's shape) versus a single normalizer the verb layer calls
   on the parsed value before dispatch hands off. Either satisfies the
   contract; a per-door call site does not, and is out of scope for the
   applier to reintroduce. Left in this list, with its number, so a reader
   who was pointed at "choice 3" finds the resolution rather than silence.
4. **Whether the `usage` refusal at a slug door names both spellings
   inline or only where the token is prefix-shaped.** Recommended: **always
   both**, per §10's "both surfaces' refusals name both"; the cost is a
   longer message on a path already refusing.
5. **The exact wording of the reference doors' teaching refusal.** The
   present text is `invalid reference: %q` from `internal/ref/ref.go:88`, a
   leaf package with five callers. Recommended: extend the message **in
   `ref`**, not at the five doors, for the reason that package's own comment
   already gives about bounding (`internal/ref/ref.go:47-56`) — a fix at one
   door leaves the same text reaching a caller through the next four.
6. **Whether `PROMPT.md` gains a sentence.** Recommended: **yes, one**, at
   `internal/scaffold/templates/PROMPT.md:193` where the reference forms are
   already stated, since that is the document whose two halves contradict
   each other today. It costs the three-copy regeneration `make
   check-copies` guards and the golden fixture; the alternative is a
   generated contract that still teaches one spelling and lists another.
7. **The new `TC-REG` and `TC-DISP`/`TC-OBS` ids.** `TC-REG-31` onward at
   drafting (the maximum is `TC-REG-30`); the applier takes the next free
   ids at application time and lets `scripts/check-test-design.py` recount.
8. **Whether obligation 1's registry-driven case is one row or one row per
   door.** Recommended: **one row**, cited to both tasks, following
   `TC-REG-14`'s precedent of a single registry-walking case; twenty-two
   near-identical rows would state the same contract twenty-two times and
   still miss door twenty-three.
9. **Whether the two regression rows are one row or two.** The #22 ruling
   asks for "a regression row"; #43's does not ask for one at all.
   Recommended: **two rows**, one per task, because §10's stated derivation
   is one case per adjudicated defect task and a shared row would leave one
   task id untraceable in §13.

## Evidence anchor

Measured 2026-08-13 against a binary built from this working tree at commit
`73914f5c1542`, in a throwaway tracker in a scratch directory outside this
repository. **No command in this transcript ran against this repository's
own `.selftracked/`**; the two task rulings were read from the tracked
`dump.sql` as text.

Premise 1 — a door refuses the form the tool just printed:

    $ selftracked epic create demo --goal 'a demo epic'
    epic:demo [BACKLOG]
    $ selftracked epic show epic:demo
    {"error":{"code":"not-found","message":"no epic \"epic:demo\""}}     [exit 1]
    $ selftracked epic show demo
    epic:demo [BACKLOG] a demo epic                                      [exit 0]

Reproduced at every resolving door, each `{"code":"not-found"}` at exit 1:
`epic activate`, `epic pause`, `epic close`, `epic dissolve`, `criteria
add`, `criteria met`, `criteria check`, `criteria edit`, `story add`,
`story ready`, `story block`, `story unblock`, `story done`, `story
dissolve`, `worklog add`, `create --epic`, `edit --epic`. `epic create` is
the one different answer — `{"code":"usage"}`, `"epic:demo2" is not a
kebab-case slug` — which is also the measurement behind "a slug carrying a
colon cannot be created".

Premise 2 — the story verbs print a token no verb accepts:

    $ selftracked story add demo --title 'first story'
    demo/S1 [PLANNED]
    $ selftracked story ready demo S1
    demo/S1 -> READY
    $ selftracked show demo/S1
    {"error":{"code":"usage","message":"invalid reference: \"demo/S1\""}} [exit 1]
    $ selftracked show epic:demo/S1
    epic:demo/S1 [PLANNED] first story                                   [exit 0]

Premise 3 — the filter is silent, and its sentinel is not:

    $ selftracked list --epic demo
    #1 a task [NEEDS-TRIAGE]                                             [exit 0]
    $ selftracked list --epic epic:demo
    (nothing)                                                            [exit 0]
    $ selftracked list --epic no-such-epic
    (nothing)                                                            [exit 0]
    $ selftracked list --epic 'NOT A SLUG!!'
    (nothing)                                                            [exit 0]
    $ selftracked ready --epic epic:demo
    (nothing)                                                            [exit 0]
    $ selftracked ready --epic no-such-epic
    (nothing)                                                            [exit 0]
    $ selftracked list --epic ''
    #1 a task [NEEDS-TRIAGE]                                             [exit 0 — sentinel]

All three premises reproduce.

Premise 4 — the reference doors refuse a bare slug, which is the direction
this change leaves strict:

    $ selftracked show demo      → {"code":"usage"} invalid reference: "demo"        [exit 1]
    $ selftracked log demo       → {"code":"usage"} invalid reference: "demo"        [exit 1]
    $ selftracked edit demo --goal g2
                                 → {"code":"usage"} invalid reference: "demo"        [exit 1]
    $ selftracked link demo research:x.md --role r
                                 → {"code":"usage"} "demo" is not a linkable target: …[exit 1]

Negative claim, with its command. The statement that no document says the
slug positional is bare:

    $ grep -n 'bare slug\|bare SLUG\|without the `epic:`\|no `epic:` prefix\|prefix-free\|unprefixed' \
        docs/v0-spec.md docs/v0-entity-state-reference.md docs/v0-test-design.md \
        internal/scaffold/templates/PROMPT.md
    (no output)

Negative claim, with its command. The statement that nothing consumes the
current exit 0:

    $ grep -rn 'list --epic\|ready --epic' . --exclude-dir=.git \
        | grep -v 'openspec/changes/every-door-takes-the-form-the-tool-prints/' | wc -l
    8

The self-exclusion is load-bearing: this proposal's own prose names both
flags many times, so the bare command no longer reproduces the 8 once the
file is on disk.

All eight are prose: two tracker rows and two `events` rows in
`.selftracked/dump.sql` (tasks #22 and #182), one row of
`docs/v0-entity-state-reference.md` (`:3389`), and three rows of
`docs/v0-test-design.md` (`:1452`, `:2691`, `:2737`). No script, hook,
skill, template or test invokes either flag.

Blast radius of the printed-form change, measured. The fixtures are txtar
scripts whose `stdout` patterns are regexes, so a bracket is escaped in the
file and the pattern must escape it twice:

    $ grep -rn -- '/S[0-9]* -> \|/S[0-9]* \\\[PLANNED\\\]' test/ internal/
    test/e2e/testdata/TC-REG-03-story-titles-are-editable.txtar:22:stdout 'ep/S1 \[PLANNED\]'
    test/e2e/testdata/TC-REG-03-story-titles-are-editable.txtar:28:stdout 'epic:ep/S1 \[PLANNED\] the original title'
    test/e2e/testdata/TC-OBS-115-show-prints-a-storys-stored-fields.txtar:28:stdout '^epic:demo/S1 \[PLANNED\] the first story$'
    test/e2e/testdata/commits-shape-is-gated-at-both-doors.txtar:67:stdout 'shapes/S1 -> DONE'
    test/e2e/testdata/commits-shape-is-gated-at-both-doors.txtar:74:stdout 'shapes/S2 -> DONE'
    test/e2e/testdata/commits-shape-is-gated-at-both-doors.txtar:80:stdout 'shapes/S3 -> DONE'

Six hits, of which **four** assert the bare form this change replaces —
`TC-REG-03:22` and the three `commits-shape` lines. The other two already
assert `epic:SLUG/SID` on `show`'s output (`TC-REG-03:28`,
`TC-OBS-115:28`) and stay green untouched; they are the measurement behind
obligation 11's claim that the `show` surface already pins the form the
story verbs are moving to. No Go source asserts either form:

    $ find internal test -name '*.go' -print0 | xargs -0 grep -n -- \
        '/S[0-9]* -> \|/S[0-9]* \\\[PLANNED\\\]'
    (no output, exit 1)

Code read this pass: `internal/cli/dispatch.go` (whole file — arity,
positional split, leading-dash rule); `internal/ref/ref.go` (`Parse`
`:79-94`, `parseEpicOrStory` `:128-140`, `clip` `:47-65`);
`internal/textrules/textrules.go` (`slugShape` `:51`, `SlugShape` `:60`,
`SlugMax` `:29`); `internal/verb/epics.go` (`slugOK` `:88-90`,
`refuseSlugBound` `:95-98`, `epicCreate` `:100-131`, `epicTransition`
`:133-167`, the sub registrations `:30-84`); `internal/verb/stories.go`
(the seven print sites, `printStoryState` `:130-139`, `storyEntity` `:111`,
the sub registrations `:40-95`); `internal/verb/tasks.go` (`listVerb`
`:609-644`, `readyVerb` `:676-691`, `checkStatusFilter` `:655-671`,
`showStory` `:451-486`, `epicHeader` `:388-399`, the `--epic` flag
registrations `:178`, `:1183`); `internal/verb/worklog.go` (`worklogVerb`
`:19-38`, the `not-found` site `:165`); `internal/verb/criteria.go` (the
sub registrations `:79-124`); `internal/verb/terminal_epic.go`
(`epicIsTerminal` `:119-131`); `internal/verb/import_insert.go`
(`checkEpicSlug` `:229`); `internal/scaffold/templates/PROMPT.md`
(`:193`, `:198-227`).

## Application addendum (2026-08-13, spec-side application)

Recorded at application time, when the proposal's wording met the live
documents. Every judgment call the proposal did not pin is declared here.

1. **Revision 3.86 → 3.87**, the status line (`docs/v0-spec.md:13`) and the
   history entry (`:511`) both. The entry states the premise — one entity
   named in two spellings, each surface accepting the other one — what §6.2
   now says on all three halves (the strip, the printed form, the two
   filters), the one-directionality and its `link archive` ground, and the
   cost actually paid: two shipped exit codes, seven shipped stdout lines,
   no schema change, no new verb, no new flag, no change to any verb's
   arity.
2. **§6.2's conventions paragraph landed close to the proposal's wording**
   (`docs/v0-spec.md:1415`), appended to the sentence about `link
   archive|unarchive` the paragraph already ended on. Two departures from
   the quoted text, both additions rather than changes: the "both accepted
   spellings" clause of unpinned choice 4 is folded into the refusal
   sentence, since the proposal states it in a later section and §6.2 is
   where a reader looks for it; and the reference-door half names the forms
   that door's refusal now prints, which the proposal states in "The
   teaching shape of both surfaces' refusals" and nothing else in the
   specification would then fix. The proposal's markdown emphasis was kept
   as `**…**`, §6.2's cells using it throughout.
3. **The `list` and `ready` rows carry ONE note, spelled identically**
   (`:1443`, `:1444`), rather than one row stating the rule and the other
   pointing at it. The two flags are the same filter on the same domain and
   are read one at a time; a cross-reference between adjacent rows would
   save four lines and cost the reader the lookup. `ready`'s row adds one
   sentence the `list` row cannot carry — this is that verb's first refusal
   of any kind from its own body.
4. **The `story` row states the printed form and the unchanged `--json`**
   (`:1453`), ahead of the sentence about which transitions append a
   worklog row. Unpinned choice 2 is taken as recommended: `story add`
   joins the six transitions, so the shape is one shape.
5. **§4, §5, §6.1, §6.3, §6.4, §10, §11.1 and §14 are untouched**, as the
   proposal excludes, and so is `internal/schema/ddl.sql`. No schema change,
   no schema-version bump, no dump migrates.
6. **`docs/v0-entity-state-reference.md` rev 17 → 18, three places, and no
   entry opens or closes.** E-EPIC's **Identity** field states the epic half
   of the naming convention this document had inherited the specification's
   silence on; E-STORY's **Identity** field states what the split pair does
   with the tolerance and what the story verbs print; §9's `list` / `ready`
   row states the refusal, in its "what it is" cell rather than its
   "Ordering / caps" cell — a refusal is not an ordering. The revision note
   is at `:316`. No `SS-n`/`T-n` id is added, removed or renumbered.
7. **`docs/v0-test-design.md` rev 30 → 31, two rows added
   (`TC-REG-31` `:3321`, `TC-REG-32` `:3322`), none rewritten and none
   reclassified.** Two rather than the proposal's ten obligations because
   §10's derivation is one case per adjudicated defect task and unpinned
   choice 9 takes two rows for the two tasks; obligation 1's registry-driven
   case is one row inside `TC-REG-31`, per unpinned choice 8, and the other
   eight obligations are its checklist items — the shape `TC-REG-06` already
   uses for a bundle. Obligations 10, 11 and 12 are instructions to the
   applier, not cases: 10 is discharged by the naming paragraph of §10
   (`:3280`), 11 by leaving five rows untouched, 12 by editing four fixture
   lines. §13's counts were recomputed by `scripts/check-test-design.py`,
   never by hand: 1683 cases, `TC-REG` 30 → 32, `regression` 30 → 32;
   `contract` and `char` unmoved. The revision-history entry is at `:406`.
8. **`internal/scaffold/templates/PROMPT.md` gains three sentences, not
   one** (`:194`), unpinned choice 6 taken as recommended and slightly
   widened. One sentence states the tolerance; the second says the token
   every epic verb prints is a token every slug door takes, which is the
   fact the contradiction cost the reader; the third states the
   one-directionality, without which an agent reading the tolerance would
   try `show demo` next. The two installed copies were regenerated by
   copying the template, and `make check-copies` is green.

## Application addendum, code side (2026-08-13)

Each item is an implementation judgment the proposal did not pin.

1. **Unpinned choice 3's remaining fork is taken as recommended: a
   declarative marker on `cli.Sub`, honoured by the dispatcher.** `Sub`
   gains `EpicSlug bool` and `EpicFlags []string`
   (`internal/cli/cli.go:56-57`), and `normalizeEpicTokens`
   (`internal/cli/dispatch.go:119`) applies the strip to every marked value
   of one invocation at a single point in `runSub` (`:97`), between the
   version gate and `sub.Run`. The registry is where a door already declares
   its shape, and the marker makes the tolerance structural: a door that
   marks nothing is not stripped, and one that marks a positional it does
   not take, or a flag it does not declare, is refused at REGISTRATION
   (`checkEpicMarkers`, `internal/cli/cli.go:125`) rather than silently
   never stripped. Twenty-two markers, eighteen positional and four flag.
2. **The strip's refusal sits AFTER the version gate, not with the §3.2
   shape work.** Arity and flag-parse refusals precede the gate because they
   are shape; this one is a value-domain refusal at exit 1, and §6.1's rule
   that every verb begins with the version gate is what puts it below.
3. **The refusal's other half is `respell`
   (`internal/cli/dispatch.go:209`), and it is the one part of this landing
   the proposal's structure did not supply.** The proposal requires both
   that every door below the strip see only the stripped value and that a
   refusal quote the caller's own spelling; those two cannot both hold
   inside a verb body that was handed the stripped value. So the
   de-normalization sits at the same single point as the normalization: on
   the way out, the `%q`-quoted stripped token is replaced by the `%q`-quoted
   typed one, after the same 40-rune clip every echoing door already applies
   (`bounded`, `internal/verb/tasks.go`; `clip`, `internal/cli/dispatch.go`).
   Only the quoted form is substituted — a message naming the epic in the
   prefixed `epic:%s` shape is already correct — and nothing happens at all
   when no strip fired. The alternative considered and rejected was
   threading the typed spelling through every refusal site below: eight
   functions across five files would have carried a parameter used only for
   a message, and the `%q` sites are already a single funnel by convention.
   Two consequences are recorded rather than discovered later. First, the
   substitution reaches a quoted slug ANYWHERE in the message, including the
   route advice `worklog add`'s refusals compose — `story ready "epic:demo"
   "S1"` where the caller typed the prefix — which is the wanted answer,
   the advice then being a command the caller can run as typed. Second, its
   bound: a message quoting some OTHER value that happens to equal the
   stripped slug is respelled too. No ordinary CLI path reaches this — a
   verb-created slug is lowercase kebab and a story id is `S`+digits, two
   disjoint lexical domains — so the collision needs a `load`-seated slug
   outside the verbs' grammar (the loophole `internal/verb/worklog.go`'s
   own comment records: `epics.slug` carries no DB CHECK). Cosmetic,
   confined to a refusal, and cheaper than the alternative — a message
   that names a working spelling as the one that failed. (This paragraph's
   earlier draft used a same-name example no writing verb can construct;
   corrected by the verification pass.)
4. **The strip's own refusal names the door**
   (`stripEpicPrefix`, `internal/cli/dispatch.go:181`): `epic show: "epic:"
   carries no slug; an epic is named SLUG or epic:SLUG`. The door prefix
   follows every other dispatcher-composed refusal; the code is `usage` and
   the status is 1, as the proposal's transcript states, which is why the
   error is built literally rather than through `Usage` (that helper is the
   exit-2 shape refusal).
5. **Unpinned choice 4 is taken as recommended, with one exclusion.**
   `epic create`'s kebab refusal names both spellings
   (`internal/verb/epics.go:108`); `refuseSlugBound` does not. That refusal
   names a LENGTH, not a spelling — a caller who broke the 64-rune bound did
   not guess a third form — and appending the closed list there would
   answer a question the caller did not ask.
6. **Unpinned choice 5 is taken as recommended: the reference doors'
   teaching refusal is extended in `ref`** (`prefixedForms`,
   `internal/ref/ref.go:110`), so all five doors that quote that package's
   text improve together. It fires only where the token is a lawful kebab
   slug — the case the proposal names — so `show 'a b'` still gets the bare
   `invalid reference`. `internal/ref` gains one import,
   `internal/textrules`, rather than a second copy of §4's grammar; that
   package is a leaf of the same kind and imports nothing of `ref`'s.
7. **Unpinned choices 1 and 2 are taken as recommended.** `epic create`
   joins the tolerance, so the rule is "every door that takes a slug"; and
   `story add` joins the six transitions in the printed form
   (`internal/verb/stories.go:181`, `:270`, `:326`, `:355`, `:385`, `:425`,
   `:460`).
8. **`checkEpicFilter` (`internal/verb/tasks.go:695`) is one function on both
   doors**, called inside each verb's `Read` body before its query. It is
   `checkStatusFilter`'s argument on the sibling flag and says so in its own
   comment, including the difference that makes it cost a query: an epic's
   domain lives in the database, not in a compile-time slice.
9. **The registry-driven obligations live in a new suite,
   `test/epicslug`**, beside `test/jsonsweep` for the same reason that one
   exists: it drives the SHIPPED catalog through `test/scratch` and asserts
   a contract over the whole registry. The positive case runs one script
   twice — once bare, once prefixed — and requires the two runs to agree
   step by step on stdout and exit code and to leave the same tracked dump.
   Timestamps are normalized away before that comparison and nothing else
   is: two runs are two moments, and the alternative (a fixed clock) would
   be a test hook in production code. The refusal sweep reuses the same
   step table, so the two tables cannot drift.
10. **The surface obligations live in two e2e fixtures**, named for their
    lead ids: `TC-REG-31-story-verbs-print-the-reference-form.txtar` carries
    the printed form, the round trip, the unchanged `--json`, the split pair
    and the reverse tolerance's negative control; and
    `TC-REG-32-epic-filters-refuse-an-unknown-slug.txtar` carries the two
    filters. They are e2e rather than in-process because what they assert is
    what a caller SEES — stdout shape and exit code — and because the
    `link archive` control needs a real artifact on a real path root.
11. **Obligation 12's four fixture lines were edited, and they were not
    failing.** `stdout` patterns in txtar are unanchored regexes, so
    `shapes/S1 -> DONE` still matched inside `epic:shapes/S1 -> DONE`; the
    lines were edited anyway, because a pattern that matches a substring of
    the new spelling pins nothing. The two neighbouring lines that already
    assert `epic:SLUG/SID` (`TC-REG-03:28`, `TC-OBS-115:28`) are untouched
    and green.
12. **`internal/cli`'s `Register` and `dispatch` each lost a branch to a new
    helper** (`checkSubs`, `internal/cli/cli.go:102`; `runSub`,
    `internal/cli/dispatch.go:97`). This is a measured gate requirement, not
    a preference: both reached cyclomatic complexity 11 against the `cyclop`
    ceiling of 10. Both extractions are behaviour-preserving.
13. **No schema change, no schema-version bump, no dump migrates**;
    `internal/schema/ddl.sql`, `internal/rules/rules.go` and
    `internal/verb/import_insert.go` are untouched, and no stored value
    moves. `make gates` exits 0.
