# Change: a closed-vocabulary value is a verb refusal, not a usage exit

Target: two sentences of `docs/v0-spec.md` — §6.1's exit-code bullet
(`docs/v0-spec.md:1312-1319`), whose exit-2 `usage` class gains the
boundary it is missing, and §3.2's positional shape rule (`:781-783`),
whose enumerated positional catalog gains `config set`'s KEY and VALUE —
plus register bookkeeping in `docs/v0-entity-state-reference.md` §12
(four rows, `:3693`, `:3694`, `:3695`, `:3698`) and one corrected row in
`docs/v0-test-design.md` (`:1845`).

Revision bumps: the next free number at application time in each of the
three documents. At drafting the spec is **3.89** (`docs/v0-spec.md:13`,
"Status: **DRAFT, revision 3.89 — for owner review.**"; the history's
last entry ends "(rev 3.89) → this revision." at `:575`), the entity &
state reference is **revision 20** (`docs/v0-entity-state-reference.md:3`)
and the test-case design is **revision 33** (`docs/v0-test-design.md:3`).

Code and files at application time: **none**. This amendment changes zero
lines of Go. Both halves describe behaviour the binary already has, and
the two quotes below are the proof rather than an assurance:

- `internal/verb/tasks.go:255-278` (`createTarget`) — an out-of-domain
  `--status` value falls through the accepting `switch` to
  `refuse("status", "create cannot produce status %q; terminal statuses
  exist only via import", bounded(status))`, a **verb-body** refusal, exit
  1.
- `internal/cli/dispatch.go:288-310` (`splitPositionals`) — a leading-dash
  token offered where a **positional** is expected returns `Usage("%s:
  %q cannot be a positional (positionals never start with '-'); usage:
  %s", …)`, the **dispatcher's** exit-2 path, before any verb body runs.

## Why

### §6.1's exit-2 class reads wider than the binary behaves

§6.1's exit-code bullet enumerates the exit-2 `usage` class as "a
malformed **invocation** the dispatcher refuses — arity, an unknown flag,
leftover tokens, or a flag value no invocation of the verb could make
valid" (`docs/v0-spec.md:1312-1317`). Read literally, that fourth item
claims every out-of-domain flag value. `create --status DONE` is exactly
such a value — no invocation of `create` can make `DONE` valid, terminal
statuses being reachable only through `import` — so the sentence pins
exit 2 on it. The binary exits **1**:

```
$ selftracked create --title t --status DONE --json
{"error":{"code":"status","message":"create cannot produce status \"DONE\"; terminal statuses exist only via import"}}
$ echo $?
1
```

This is the register's `SS-62`, which asks in so many words "which layer
refuses `create --status` with a value outside the stated three-value
domain … §6.1's exit-2 dispatcher class … or a verb-body refusal at exit
1", and observes that "the two candidate classes differ in all three"
(`docs/v0-entity-state-reference.md:3694`). The owner ruled **Option A**
on 2026-08-13: the verb body owns it, exit 1. The ruling has never
reached the spec, so §6.1's sentence still describes the other answer.

The clause is not empty after the narrowing — a **named argv guard** on a
flag's spelling still lives there, and §6.1 already names the one
instance:

```
$ selftracked stale --since -1d --json
{"error":{"code":"usage","message":"--since \"-1d\" is not a revision"}}
$ echo $?
2
```

What separates the two is *not* the leading dash. A leading dash in a
**flag value** reaches the verb body like any other value:

```
$ selftracked create --title t --status -X --json
{"error":{"code":"status","message":"create cannot produce status \"-X\"; terminal statuses exist only via import"}}
$ echo $?
1
```

So the discriminator the spec must state is the **layer that owns the
domain**, not the shape of the token. A third probe shows the same layer
answering under a different `code` token, which is why the narrowing must
be stated at the class and not at one verb — `list --status` carries the
token `usage` and still exits 1, exactly as
`usage-names-a-code-not-an-exit-class` already provides:

```
$ selftracked list --status BOGUS --json
{"error":{"code":"usage","message":"\"BOGUS\" is not a task status; --status takes one of: OPEN, IN-REVIEW, NEEDS-TRIAGE, DONE, WONT-DO, DUPLICATE, LABEL"}}
$ echo $?
1
```

### §3.2's positional catalog does not name the one positional a verb body also owns

§3.2's shape rule reads: "a token starting with `-` is never accepted AS
a positional (no positional domain in the catalog — ids, slugs, S-ids,
statuses, refs, roots — admits a leading `-`)"
(`docs/v0-spec.md:781-783`). The enumerated catalog names six domains and
omits `config set`'s KEY and VALUE, which are positionals — the sub is
registered with `Arity: pairArity` and `Usage: "config set
<production_globs|idle_days|prime_cap> VALUE [--json]"`
(`internal/verb/dict.go:541-543`), and `configSet` reads them as
`key, value := pos[0], pos[1]` (`:615`).

That omission is `SS-66`, which asks "which layer speaks on a `config
set` VALUE that violates the key's stated value domain **while also
starting with `-`** — §3.2's leading-dash positional guard (exit 2,
dispatcher) and §6.2's value-domain refusal (verb body) both claim it and
no order is stated" (`docs/v0-entity-state-reference.md:3698`). The order
half is settled in code: `splitPositionals` counts leading non-dash
tokens and refuses before popping (`internal/cli/dispatch.go:293-307`),
which runs before any `Run` body. The value-domain half is the residue —
§3.2 states the guard's existence but its catalog does not admit that
this positional's domain is *also* owned by a verb body, which is the
whole of the collision `SS-66` describes. Both probes:

```
$ selftracked config set prime_cap -1 --json
{"error":{"code":"usage","message":"config set: \"-1\" cannot be a positional (positionals never start with '-'); usage: config set <production_globs|idle_days|prime_cap> VALUE [--json]"}}
$ echo $?
2
$ selftracked config set prime_cap 0 --json
{"error":{"code":"invalid","message":"\"0\" is not a canonical decimal positive integer — no sign, no leading zero"}}
$ echo $?
1
```

Two exits, one key, one domain — split purely by whether the token starts
with `-`. That is a stated rule after this amendment and an accident
before it.

### Four register rows outlived their answers

`SS-61`, `SS-62`, `SS-63` and `SS-66` were filed together by task #138's
candidate sweep. All four are still live rows carrying no "Withdrawn"
marker (`docs/v0-entity-state-reference.md:3693-3695`, `:3698`), unlike
their immediate neighbours `SS-64` and `SS-65`, which carry one (`:3696`,
`:3697`). Two of the four are answered by this amendment. The other two
were answered by amendments that have already landed, and nobody came
back for the rows:

- **`SS-61`** — `criteria add` given `--text` and `--criterion` both
  present with identical values: whether the equal pair is accepted, and
  which spelling the value is attributed to downstream (`:3693`).
  `one-name-for-the-criterion-field` (rev 3.40, `docs/v0-spec.md:131`)
  made the two spellings **one flag**, and §6.2 states the refusal for
  differing values only (`docs/v0-spec.md:1503`). The equal pair is
  accepted, and the attribution is `--text`:
  `criterionFlag`'s `gotText && gotCriterion` branch returns `text, "--" +
  criterionName` when the values agree (`internal/verb/criteria.go:154-162`).
  Probed on a throwaway tracker — an equal pair carrying a control
  character is refused by the §8.1 gate naming `--text`, while the same
  value given under `--criterion` alone names `--criterion`:

  ```
  $ selftracked criteria add e1 --text $'a\x01b' --criterion $'a\x01b' --json
  {"error":{"code":"control-chars","message":"--text contains a control character (0x01); dump rows are one line each"}}
  $ selftracked criteria add e1 --criterion $'a\x01b' --json
  {"error":{"code":"control-chars","message":"--criterion contains a control character (0x01); dump rows are one line each"}}
  ```

  Both halves of the question are settled; nothing is left open.

- **`SS-63`** — `rel add` of an already-existing `(from, type, to)` edge:
  verb pre-check or PRIMARY KEY abort, with what code and message, and
  whether a differing `--note` re-roots the stored note (`:3695`).
  `constraint-refusals-compose-their-messages` (rev 3.69, owner ruling on
  task #113) names this exact site — "`rel add`'s PRIMARY KEY abort on an
  existing edge" — among the pass-through sites the convention reaches
  (`docs/v0-spec.md:1362-1363`), and the site landed in commit `5ef9cbf`
  ("hardening S6, B5-L2 (#96 #156 #113): the constraint family composes
  its messages") as `refuseExistingEdge`
  (`internal/verb/relations.go:157,172-186`), a verb pre-check with the
  composite PRIMARY KEY kept as the backstop. Probed:

  ```
  $ selftracked rel add '#2' depends '#3' --note first   # exit 0
  $ selftracked rel add '#2' depends '#3' --note second --json
  {"error":{"code":"constraint","message":"#2 already depends #3; rel rm removes that edge, rel add does not rewrite it"}}
  $ echo $?
  1
  $ selftracked rel tree '#2'
  #2 depends #3 first
  ```

  Verb pre-check, code `constraint`, exit 1, message composed by the tool
  naming both endpoints and the type; the second `--note` is **discarded**
  and the stored note stays `first`. All three halves settled.

Leaving four answered questions standing as open silences is not
harmless: the register is the document that says what the specification
does *not* state, and a reader taking `SS-62` at face value today would
conclude the exit class of `create --status DONE` is undecided when the
owner decided it, the code implements it, and this amendment states it.

## What changes

### 1. §6.1 — the exit-2 `usage` class names its boundary

`docs/v0-spec.md:1315-1319` currently reads:

> tokens, or a flag value no invocation of the verb could make valid
> (`stale --since`'s leading-dash guard is this class and already exits 2);
> a verb-body refusal exits **1** whatever JSON `code` token it carries, and
> the token `usage` on such a refusal names the caller's mistake, not the
> exit class (amendment `usage-names-a-code-not-an-exit-class`).

The proposed sentence is inserted immediately after that parenthetical,
before "a verb-body refusal exits **1**":

> That fourth item is **narrower than it reads, and the layer is the
> discriminator, not the token's shape** (amendment
> `a-closed-vocabulary-value-is-a-verb-refusal`): it covers only the argv
> guards the dispatcher owns — the arity and leftover-token rules above,
> §3.2's leading-dash **positional** rule, and a **named per-flag spelling
> guard** a verb registers on the argv itself before it reads any state,
> of which `stale --since` is the one instance. A value that merely falls
> outside a **closed vocabulary or a stated value domain the verb body
> owns** is not in it: `create --status` given a terminal or unknown
> status, `list --status` given a non-status, and a `config set` VALUE
> outside its key's domain are each an invocation the tool understood and
> correctly denied, so each is a verb-body refusal at exit **1** whatever
> `code` token it carries — `status`, `usage` and `invalid` respectively.
> A leading `-` does not move a **flag value** across the line, `create
> --title T --status -X` being a verb-body refusal at exit 1 like any
> other out-of-domain status; only a leading-dash **positional** exits 2,
> and it does so by §3.2's shape rule rather than by its value.

### 2. §3.2 — the positional catalog names `config set`'s KEY and VALUE

`docs/v0-spec.md:781-783` currently reads:

> verified). One more shape rule closes the exact-arity hole: a token
> starting with `-` is never accepted AS a positional (no positional domain
> in the catalog — ids, slugs, S-ids, statuses, refs, roots — admits a
> leading `-`), so `verb --flag value` with the flags mistakenly first
> refuses as a usage error instead of popping flags as positionals.

The catalog gains the two `config set` positionals and one following
sentence states the consequence the omission left open:

> verified). One more shape rule closes the exact-arity hole: a token
> starting with `-` is never accepted AS a positional (no positional domain
> in the catalog — ids, slugs, S-ids, statuses, refs, roots, and `config
> set`'s KEY and VALUE — admits a leading `-`), so `verb --flag value`
> with the flags mistakenly first refuses as a usage error instead of
> popping flags as positionals. `config set`'s VALUE is named explicitly
> because it is the one positional whose domain a **verb body also
> constrains** (§6.2's per-key value domains), and the two guards would
> otherwise both claim the same token: this shape rule runs **first** and
> alone, so a value spelled with a leading `-` — `config set production_globs
> '-src/**'`, a legitimate exclusion glob — is refused **here**, by shape,
> exit 2, and never reaches the key's value-domain check, which owns every
> VALUE that does not start with `-` and refuses at exit **1**. This is the
> residue half of `SS-66` the owner ruled on task **#170** on 2026-08-13:
> "a dash-leading `production_globs` value is admissible at the load door
> but unwritable through the verb — stated, not escaped." A `production_globs`
> glob beginning with `-` is a legitimate value — the load door that reads
> `dump.sql` back into the database applies no such shape rule — but no
> caller can ever *write* one through `config set`: the dispatcher's
> positional guard refuses it before the value domain is consulted, on
> every call, with no escape hatch. This amendment states that consequence
> rather than closing it.

```
$ selftracked config set production_globs '-src/**' --json
{"error":{"code":"usage","message":"config set: \"-src/**\" cannot be a positional (positionals never start with '-'); usage: config set <production_globs|idle_days|prime_cap> VALUE [--json]"}}
$ echo $?
2
```

### 3. The spec revision-history entry

`docs/v0-spec.md:575` currently ends the history with "(rev 3.89) → this
revision."; the new entry is inserted in that place and the closing line
moves to the next free number. Proposed shape, matching the entry above
it (`:558-575`):

> (rev 3.89) → a closed-vocabulary value is a verb refusal, not a usage
> exit: §6.1's exit-2 `usage` class enumerated "a flag value no
> invocation of the verb could make valid" with no boundary, which read
> literally claimed `create --status DONE` for the dispatcher at exit 2
> while the binary has always refused it in the verb body at exit 1. The
> class is narrowed to the argv guards the dispatcher owns — arity,
> leftover tokens, §3.2's leading-dash positional rule, and a named
> per-flag spelling guard (`stale --since`, the one instance) — and a
> value outside a closed vocabulary or a stated value domain the verb
> body owns is stated as a verb-body refusal at exit 1 whatever `code`
> token it carries; a leading `-` moves no **flag** value across the
> line, only a **positional**. Riding with it, §3.2's positional catalog
> gains `config set`'s KEY and VALUE and states the order the two guards
> were both claiming: the shape rule runs first, so a leading-dash VALUE
> is exit 2 by shape and every other VALUE is exit 1 by domain. **No code
> changes** — both halves state what `createTarget` and
> `splitPositionals` already do — and no `verify` rule moves, no schema
> change, no new verb, no new flag, no `--json` document changes
> (`a-closed-vocabulary-value-is-a-verb-refusal`, §3.2, §6.1; owner
> ruling of **2026-08-13** on task #170, Option A, re-derived against the
> current tree at drafting)
> (rev 3.90) → this revision.

### 4. `docs/v0-entity-state-reference.md` §12 — the four register rows

Each row keeps its full question text and gains the register's own
withdrawal clause, whose shape is `SS-64`'s (`:3696`): a bolded
**Withdrawn — answered: §N (rev, amendment)** sentence, the answer stated
in one or two sentences, and the closing "The id is kept for numbering
stability; nothing cites it as live."

**`SS-61`** (`:3693`) — appended after the existing question text:

> **Withdrawn — answered: §6.2 (rev 3.40, amendment
> `one-name-for-the-criterion-field`), with the attribution half at
> `code:`.** The two spellings are **one flag**, so an equal pair is
> accepted and only a differing pair is the stated `usage` refusal; the
> value is attributed to **`--text`** whenever both were supplied, which
> is the spelling a downstream §8.1 refusal then names, and to
> `--criterion` only when `--criterion` was the one supplied
> (`criterionFlag`, `internal/verb/criteria.go`). The id is kept for
> numbering stability; nothing cites it as live

**`SS-62`** (`:3694`) — appended:

> **Withdrawn — answered: §6.1 (rev 3.90, amendment
> `a-closed-vocabulary-value-is-a-verb-refusal`).** The **verb body**
> speaks, at exit **1**, code `status` — the owner's Option A of
> 2026-08-13, which the code has always implemented (`createTarget`) and
> which §6.1's exit-2 class now excludes in terms: a closed vocabulary or
> a stated value domain the verb body owns is never the dispatcher's
> exit-2 class, whatever `code` token the refusal carries and whether or
> not the value starts with `-`. The id is kept for numbering stability;
> nothing cites it as live

**`SS-63`** (`:3695`) — appended:

> **Withdrawn — answered: §6.1 (rev 3.69, amendment
> `constraint-refusals-compose-their-messages`, owner ruling on task
> **#113**), landed at this site in the B5-L2 batch.** A **verb
> pre-check** speaks — `refuseExistingEdge`, `internal/verb/relations.go`
> — with code `constraint` and exit **1**, carrying a message the tool
> composes that names both endpoints and the type and points at `rel rm`;
> the composite PRIMARY KEY stays as the backstop and its raw text is not
> surfaced. A differing `--note` on the repeat is **discarded**, not
> re-rooted: `rel add` INSERTs and never rewrites, so the stored note is
> the one the first call wrote (`code:`). The id is kept for numbering
> stability; nothing cites it as live

**`SS-66`** (`:3698`) — appended. Both halves the entry names are
answered, the order half by text that was already in §3.2 and the
value-domain half by this amendment, so the entry withdraws whole rather
than narrowing as `SS-31` (`:3663`) does:

> **Withdrawn — answered: §3.2 (rev 3.90, amendment
> `a-closed-vocabulary-value-is-a-verb-refusal`).** Both halves. **Order**:
> §3.2's leading-dash positional rule runs **first** and alone
> (`splitPositionals` counts leading non-dash tokens before popping any),
> so a VALUE spelled with a leading `-` is the dispatcher's exit **2** and
> never reaches the verb body. **Domain**: §3.2's positional catalog now
> names `config set`'s KEY and VALUE, and states that every VALUE not
> starting with `-` belongs to §6.2's per-key value domain and refuses at
> exit **1** — so the two guards partition the token instead of both
> claiming it. The id is kept for numbering stability; nothing cites it as
> live

### 5. `docs/v0-entity-state-reference.md` — the revision note

A "**Revision 21** applies …" paragraph is inserted where revision 20's
paragraph ends (`:361`, "**revision 3.89**.") and before "## Provenance
grammar, section references, and contents" (`:363`), in the shape
revision 20's carries. It states: one amendment applied
(`a-closed-vocabulary-value-is-a-verb-refusal`, spec rev 3.90, owner
ruling of 2026-08-13 on task #170); **four §12 entries withdraw and none
opens** — `SS-62` and `SS-66` answered by that amendment, `SS-61` and
`SS-63` by amendments that landed earlier and whose rows were never
carried; **no `SS-n`/`T-n` id is added, removed or renumbered**, no card,
state or invariant moves; and the specification this document is read
against is now **revision 3.90**.

Whether any citing cell elsewhere in the reference points at `SS-61`,
`SS-62`, `SS-63` or `SS-66` as live is checked at application time and
re-pointed if so. At drafting, `grep -n "SS-61\|SS-62\|SS-63\|SS-66"` over
`docs/` returns, besides the four rows themselves, only range mentions
that name no single id as live (`docs/v0-entity-state-reference.md:62`,
`docs/v0-test-design.md:3443`, both writing `SS-60`–`SS-66` as the set the
sweep filed) and two documents outside the tracked-spec set treated below.

### 6. `docs/v0-test-design.md` — TC-META-11 and the revision note

`docs/v0-test-design.md:1845` currently reads:

> | TC-META-11 | E-META / Attributes & constraints | contract | cli | `config set prime_cap -1` → refused, exit 1 | spec:§6.2 |

Its stated exit contradicts change 2 directly — the row would pin a test
asserting exit 1 on the one VALUE spelling that is exit 2 by shape. It is
**rewritten in place**, not added beside, so §13's counts do not move:

> | TC-META-11 | E-META / Attributes & constraints | contract | cli | `config set prime_cap -1` → refused by §3.2's leading-dash positional guard before the value domain is reached, `usage`, exit **2** — the negative spelling is refused by shape, not by the key's domain (`TC-META-10`, `config set idle_days 0`, is the same domain's in-domain refusal at exit 1) | spec:§3.2, spec:§6.2, #179 |

A "Revision 34 records …" paragraph is inserted where revision 33's ends
(`:458`) and before "## 1. How to read this document" (`:460`), stating:
one amendment applied
(`a-closed-vocabulary-value-is-a-verb-refusal`, spec rev 3.90); **one row
is rewritten and none is added or reclassified** — `TC-META-11`, whose
exit and citing cells now match the amended §3.2 and which closes rider
task **#179**; `TC-META-10` (`config set idle_days 0`), the same positive-integer domain refused in-domain at exit 1, is the row it
now points at and is **not** rewritten; §13's counts are recomputed by the
script and are unchanged, the row count being unmoved.

## Test obligations

1. **`TC-META-11` is rewritten before or with the spec sentence, never
   after.** The row is the one artifact in the corpus that currently
   asserts the opposite of change 2; landing §3.2 while it stands would
   leave the test-design red against the spec for the width of the gap.
2. **No new row is added for the `create --status` half.**
   `TC-TASK-139`–`TC-TASK-142` (`docs/v0-test-design.md:1449-1452`)
   already carry the terminal and LABEL classes as "refused", stating no
   exit code, so none of them contradicts change 1 and none needs
   rewriting. Whether to *add* the exit code to those four rows is left
   unpinned below; the obligation here is only that they are not left
   asserting something false, and they do not.
3. **No new row is added for `stale --since`.** The clause survives the
   narrowing unchanged, so nothing about its contract moves.
4. **`python3 scripts/check-test-design.py --manifest
   test/expected-fail.txt` exits 0** after the test-design edit, with §13's
   recomputed counts quoted. A rewrite-in-place must leave every count
   where it was; a count that moves means a row was added by accident.
5. **The four register rows are re-read after the edit** and each carries
   exactly one withdrawal clause. Appending a second clause to a row that
   already has one is the failure mode `SS-64` and `SS-65` make easy to
   miss, both being immediate neighbours of the four.

## What this change does NOT do

- **No code changes.** Not one line of Go. `createTarget`
  (`internal/verb/tasks.go:255-278`) and `splitPositionals`
  (`internal/cli/dispatch.go:292-310`) already implement both halves, and
  the four probe transcripts in the Evidence anchor are the demonstration.
  A spec that describes the binary is the whole product here.
- **It does not touch `dispatch.go`'s comment.** The doc comment above
  `splitPositionals` (`internal/cli/dispatch.go:288-291`) repeats §3.2's
  six-domain catalog verbatim — "ids, slugs, S-ids, statuses, refs, roots"
  — and after change 2 the spec's list is longer than the comment's. That
  is a comment drifting from a document, not behaviour drifting from a
  contract; whether to refresh it is left unpinned below rather than
  smuggled into a zero-code-change amendment.
- **It does not close rider #178.** `#178` reports that `TC-TLINK-01`
  (`docs/v0-test-design.md:1556`) attributes the second `rel add`'s
  refusal to the PRIMARY KEY when `refuseExistingEdge` superseded it in
  commit `5ef9cbf`. That row's exit and class are right and its
  attribution is wrong — a defect in a **different** contract from either
  half of this amendment, touching `spec:§5.6` and not §3.2 or §6.1. This
  proposal reads the same mechanism while withdrawing `SS-63`, so it
  supplies `#178`'s evidence, but it does not stretch to rewrite a row
  neither of its two sentences contradicts. **`#178` is residue**: what is
  still missing is the row rewrite itself, replacing "refused by the
  PRIMARY KEY on `(from_task, to_task, type)`, a `X:check` abort" with the
  composed pre-check refusal, and re-citing it.
- **It does not resolve `SS-60`.** The fifth id from the same #138 sweep
  has its own owning task and is untouched here.
- **It does not edit `docs/v0-residue-spec.md`.** That document's item 12
  (`docs/v0-residue-spec.md:548-581`) reports these four ids as unrouted
  and its "Done when" is "Each of the four has an owning tracker task or a
  recorded answer in the oracle" — which this amendment satisfies, the
  oracle recording all four answers. But the document is a DRAFT register
  of a finished run whose front matter states that no item in it has been
  implemented (`docs/v0-residue-spec.md:3-9`), and its evidence cites
  register line numbers from an older revision (`:3479-3484`, against
  today's `:3693-3698`). Re-numbering a historical register is a separate
  question and is left to the owner below.
- **No `verify` rule moves, no schema change, no new verb, no new flag, no
  `--json` document changes.**

## Consequences accepted

1. **The exit-2 `usage` class becomes small enough to enumerate, and is.**
   After the narrowing, exactly four things are in it: arity, leftover
   tokens, a leading-dash positional, and a named per-flag spelling guard.
   The fourth has one instance (`stale --since`), and a future verb that
   wants a second one must add it deliberately and against a stated rule,
   which is the point. The cost is that a genuinely argv-level flag guard
   added later without noticing this sentence will land at exit 1 by
   default; the benefit is that the default is now the safe one — a
   refusal the tool understood.
2. **`config set`'s VALUE domain stays split across two exit codes.** A
   caller writing `config set idle_days -1` gets exit 2 and `config set
   idle_days 0` gets exit 1, for what a user experiences as the same
   mistake. The amendment **states** that split rather than removing it,
   because removing it would mean teaching `splitPositionals` about
   per-verb value domains — a dispatcher that knows what a verb means,
   which is the coupling §3.2's shape rule exists to avoid. A stated
   surprise is auditable; an unstated one is `SS-66`.
3. **A legitimate `production_globs` value that begins with `-` is
   admissible at the load door but unwritable through `config set`.** A
   dash-leading glob such as `-src/**` is an ordinary exclusion pattern —
   nothing in the dump format or the load path rejects it — but no caller
   can ever write one through the verb: `config set`'s VALUE is a
   positional, and §3.2's leading-dash guard refuses it before the key's
   value domain is consulted, on every call, with no escape hatch (no
   `--` separator, no quoting form the dispatcher exempts). This is the
   owner's ruling on task **#170** (2026-08-13), the residue half of
   `SS-66`: "a dash-leading `production_globs` value is admissible at the
   load door but unwritable through the verb — stated, not escaped." The
   amendment states the gap rather than closing it, for the same reason
   as consequence 2 above — closing it would mean teaching
   `splitPositionals` a per-key value domain.
4. **Four register ids retire in one pass, two of them on evidence this
   proposal gathered rather than on their own amendment.** `SS-61` and
   `SS-63` are withdrawn as bookkeeping riders, not as this amendment's
   subject. That is the same rider shape `cycle-scope-is-stated` used for
   `SS-64`; the accepted risk is that a rider withdrawal gets less scrutiny
   than a subject one, which is why both carry a probe transcript in the
   Evidence anchor rather than a citation alone.
5. **`docs/v0-residue-spec.md` item 12 stays reading as open** until the
   owner decides whether that historical register is maintained. Its
   "Done when" is satisfied in substance and unsatisfied in text.

## Choices this ruling does not pin

1. **Whether `dispatch.go:288-291`'s comment catalog is refreshed to match
   §3.2's amended list.** Recommendation: yes, as a separate one-line
   comment fix outside this amendment, so this proposal's "zero code
   change" claim stays literally true and reviewable.
2. **Whether `TC-TASK-139`–`TC-TASK-142` gain the explicit "exit 1".** They
   say "refused" and are not wrong. Recommendation: leave them, and let
   §6.1's narrowed sentence be the single statement of the exit class;
   four rows repeating an exit code is four places for it to go stale.
3. **Whether a new `TC-META` row pins `config set prime_cap 0` beside the
   rewritten `TC-META-11`.** `TC-META-10` (`docs/v0-test-design.md:1844`) covers
   the identical positive-integer domain through `idle_days` — the two keys
   share `canonicalPositiveInt` (`internal/verb/dict.go:552-554`) — so a
   `prime_cap 0` row would restate it. Recommendation: no new row — §13's counts stay put
   and the rewritten row cites `TC-META-10` for the contrast.
4. **Whether `SS-66` withdraws whole or narrows.** This proposal withdraws
   it whole, both halves being answered. The alternative is `SS-31`'s
   narrowing form, which is for entries where a half genuinely remains.
5. **Whether `docs/v0-residue-spec.md` item 12 is annotated, re-numbered,
   or left as the historical record it is.** Recommendation: left as is —
   it is a dated register of one run, and editing a closed run's findings
   to reflect later work makes the record less useful, not more.
6. **The wording "Answered" vs "Withdrawn — answered".** The brief for
   this amendment describes `SS-62` as "Answered"; the §12 **Silence**
   register's own vocabulary has no bare "Answered" status — a fully
   answered entry reads "**Withdrawn — answered: …**" (`SS-64` at
   `:3696`, `SS-65` at `:3697`, `SS-30` at `:3662`). The §13 **Tension**
   register does use a bare "**Answered**" status on its own entries
   (`T-7` at `docs/v0-entity-state-reference.md:3734`, "**Answered: §6.2
   (rev 3.84).**"), so the claim is scoped to §12, the register these four
   ids live in. This proposal uses the §12 register's form for all
   four, on the rule that a document keeps its own vocabulary.

## Evidence anchor

Every probe below was run on 2026-08-29 against a **throwaway tracker** in
a scratch git work tree, never against this repository's own
`.selftracked/`, and the tracker was removed afterwards. The binary is the
one this repository builds; `$?` follows each call.

| # | Command | `code` | Exit | What it proves |
|---|---|---|---|---|
| 1 | `create --title t --status DONE --json` | `status` | 1 | `SS-62`'s answer: a closed-vocabulary **flag** value is the verb body's, not the dispatcher's |
| 2 | `create --title t --status -X --json` | `status` | 1 | a leading `-` does **not** move a flag value to exit 2 — the layer is the discriminator |
| 3 | `list --status BOGUS --json` | `usage` | 1 | the same layer answers under the token `usage`, so the narrowing must sit at the class |
| 4 | `stale --since -1d --json` | `usage` | 2 | the narrowed clause is not empty: a named per-flag argv guard survives in it |
| 5 | `config set prime_cap -1 --json` | `usage` | 2 | `SS-66`'s order half: the positional shape guard fires before the value domain |
| 6 | `config set prime_cap 0 --json` | `invalid` | 1 | `SS-66`'s domain half: every non-dash VALUE is the verb body's, exit 1 |
| 7 | `rel add '#2' depends '#3' --note second --json` after the same edge with `--note first` | `constraint` | 1 | `SS-63`: a verb pre-check with a composed message; `rel tree` then prints `#2 depends #3 first` — the second note is discarded |
| 8 | `criteria add … --text <ctrl> --criterion <ctrl>` (equal) vs `--criterion <ctrl>` alone | `control-chars` | 1 | `SS-61`: the equal pair is accepted past the one-flag resolver, and the downstream refusal names `--text` for the pair and `--criterion` for the single |

Full transcripts of 1–6 are quoted inline in **Why**; 7 and 8 are quoted
inline in "Four register rows outlived their answers".

Code, re-read at drafting rather than cited from a report:
`internal/verb/tasks.go:255-278`, `internal/cli/dispatch.go:288-310`,
`internal/verb/dict.go:541-543,614-628`,
`internal/verb/criteria.go:127-170`,
`internal/verb/relations.go:157,172-186`.

Spec and register, re-read at drafting: `docs/v0-spec.md:13`, `:131`,
`:558-575`, `:773-785`, `:1312-1330`, `:1362-1363`, `:1503`;
`docs/v0-entity-state-reference.md:3`, `:347-361`, `:3693-3698`;
`docs/v0-test-design.md:3`, `:455-458`, `:1449-1452`, `:1556`,
`:1840-1846`.

## Verification

The commands whose exit 0 closes the story, in order:

1. `make gates` — exit 0. This is the gate of record; it is **not** run at
   drafting, this proposal being read-only outside its own directory. The
   applier runs it, and the standing caveat from the last landing applies:
   commit `2b0ea75`'s message records `make gates` red only at `vuln`, on a
   pre-existing Go stdlib advisory unrelated to any documentation diff. If
   that advisory still stands, the applier records the exact leg and the
   advisory id rather than reporting a green run.
2. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — exit 0, its recomputed §13 counts quoted and **compared to the
   pre-edit counts**, which must be identical: `TC-META-11` is rewritten,
   not added.
3. `./scripts/check-doc-links.sh` — exit 0. Three tracked documents change;
   the new §12 clauses cite sections and amendment slugs, and a mistyped
   internal link is exactly what this gate catches.
4. `grep -n "TC-META-11" docs/v0-test-design.md` — the row asserts **exit
   2** and cites `spec:§3.2`. This is `#179`'s own "Done when" restated.
5. `grep -c "Withdrawn" docs/v0-entity-state-reference.md` — four higher
   than before the edit, and `grep -n "^| SS-6[1236] "` shows each of the
   four rows carrying exactly one withdrawal clause.
6. `git diff --stat` at application time names **three** files —
   `docs/v0-spec.md`, `docs/v0-entity-state-reference.md`,
   `docs/v0-test-design.md` — and **no `.go` file**. A Go file in that list
   contradicts this proposal's central claim and is a reason to stop.
7. The re-run of probes 1–6 of the Evidence anchor against the applying
   commit's binary, on a throwaway tracker, exits and codes matching the
   table. The spec sentence is only true while the binary agrees with it.

Tracker evidence a fresh-context reviewer will look for: task **#170**
moved to its terminal status with a `status_note` naming this amendment
and the applying commit; task **#179** likewise, with `TC-META-11`'s new
text as its evidence; task **#178** left OPEN with a note recording that
W18 supplied its evidence but not its fix; a worklog row whose `gate`
field carries the exit-0 results of 1–3 above and whose `review` field
records the fresh-context re-run; and the three documents' revision lines
(`docs/v0-spec.md:13`, `docs/v0-entity-state-reference.md:3`,
`docs/v0-test-design.md:3`) each reading one revision higher than 3.89, 20
and 33 respectively, with the matching history entries.

## Application addendum (2026-08-29)

Proposal `c3139b4`; applying commit `9809e6d` — three docs, zero code
(`git show --stat 9809e6d`: `docs/v0-entity-state-reference.md`,
`docs/v0-spec.md`, `docs/v0-test-design.md`). Bookkeeping `caa7c85` (#170
and #179 DONE). Citations below are the **landed** ones, re-derived from
the committed files at `9809e6d`.

1. **Spec: status and history.** `docs/v0-spec.md:13` reads "DRAFT,
   revision 3.97"; history entry `:711-731`, ending "(rev 3.97) → this
   revision." (`:731`). §6.1's narrowing sentence landed as drafted before
   "a verb-body refusal exits **1**" (`:1489` region): "That fourth item is
   **narrower than it reads, and the layer is the discriminator, not the
   token's shape**" … "only a leading-dash **positional** exits 2."
2. **§3.2's catalog** (`:936-960` region) now reads "…ids, slugs, S-ids,
   statuses, refs, roots, and `config set`'s KEY and VALUE — admits a
   leading `-`", followed by the `production_globs` consequence, quoting
   the owner's clause verbatim: "a dash-leading `production_globs` value is
   admissible at the load door but unwritable through the verb — stated,
   not escaped" (task #170, 2026-08-13).
3. **Entity-ref: revision 25**, `:3`. Revision 25 paragraph `:363-370`
   names the amendment, spec rev 3.97, the ruling, "four §12 entries
   withdraw and none opens." `SS-61` (`:3753`), `SS-62` (`:3754`), `SS-63`
   (`:3755`), `SS-66` (`:3758`) each carry exactly one `**Withdrawn —
   answered: …**` clause, matching `SS-64`'s shape.
4. **Test-design: revision 41**, `:3`. `TC-META-11` (`:1877`) rewritten:
   before — "`config set prime_cap -1` → refused, exit 1 | spec:§6.2";
   after — "refused by §3.2's leading-dash positional guard … `usage`,
   exit **2** … | spec:§3.2, spec:§6.2, #179". `TC-TLINK-01` (`:1567`)
   untouched. §13 unchanged: **1707 cases** (`:3512`).

**Code truth**, re-derived against the applying binary on a throwaway
tracker: `create --status -X` → `status`, exit 1; `set-status <id> BOGUS`
→ `constraint`, exit 1; `config set prime_cap -1` → `usage`, exit 2;
`config set production_globs '-src/**'` → `usage`, exit 2; `config set
prime_cap 0` → `invalid`, exit 1 — all matching the spec as landed.

**Residue.** `#178` (TC-TLINK-01's stale PRIMARY KEY attribution) stays
open, untouched. `internal/cli/dispatch.go:290`'s comment still lists
§3.2's pre-amendment six-domain catalog, now shorter than the spec's;
left as noted, not filed, per the drafter-fork recommendation.

**Incident, disclosed.** The independent verifier's throwaway probe ran
with an empty `SELFTRACKED_DIR`, landing on the repository's own tracker
and creating a stray task #207. The uncommitted `dump.sql`/`STATE.md`
were reverted to `HEAD` and the database rebuilt with `load --force`
before the applying commit; `verify` reported 0 violations after.

**Verification status.** Independently verified; `make gates` exit 0;
`./scripts/check-doc-links.sh` exit 0.
