# Change: the fence covers the SessionStart command

Target: `docs/v0-spec.md` §16's battery — a new **settings-fence step** beside
the existing spec-fence bullet (`:4709-4759`) — plus the status line (`:13`,
currently revision **3.133**) and the revision history's closing line
(`:1631`). Revision bump: **3.134** — the number is re-derived at
application, since another proposal may land first. New files:
`scripts/check-settings-fence.py` and `scripts/check-settings-fence-fixture.sh`.
Riders: `Makefile` (the fence target at `:131-134`, the `gates` list at
`:170`) and `docs/v0-test-design.md` (revision 80 at drafting, `:3`, → **81**;
four new `TC-OBS` rows after `TC-OBS-159` at `:4045`; §13's figures at
`:4554-4555` and the `TC-OBS` cell at `:4568`). **§11.1's fenced block is not
edited, the generated scaffold is not edited, and there is no schema change,
no new verb, no new flag, no new refusal token and no exit-code change to any
verb.** This amendment adds one gate and nothing else.

## Why

Task **#262** (`.selftracked/dump.sql:653`, read this session) names the gap:
"No gate compares spec §11.1's quoted SessionStart command with the scaffold
template and its golden." Three facts, each re-derived here by command:

- The SessionStart command exists **three** times: `docs/v0-spec.md:3972-3973`
  (the fenced block under `### 11.1`, `:3969`),
  `internal/scaffold/templates/claude_settings.json:13`, and its golden
  `internal/scaffold/testdata/golden/.claude/settings.json:13`. A repository
  sweep for the command's first distinctive token
  (`grep -rln "git rev-parse --git-path hooks"` over `*.md`, `*.json`, `*.go`
  and `*.txtar`, run this session) returns those three plus three proposal documents
  (the two hook amendments and this one) and one comment line in
  `internal/cli/testdata/sessionstart-nogit.txtar:8`
  — the comment names the git call, it does not carry the command. Three
  copies, not four.
- **Nothing holds them equal.** `scripts/check-hook-fence.sh` guards exactly
  one row, `docs/v0-spec.md|Generated \`pre-commit\`:|internal/scaffold/templates/hooks/pre-commit`
  (the `fences` assignment, one line, read in full this session), so §9's
  `pre-commit` quote is covered and §11.1's is not.
  `scripts/check-installed-copies.sh:109-110` names
  `.claude/settings.json` against `internal/scaffold/templates/claude_settings.json`
  as the pair that **must stay unguarded** — this repository's own settings
  legitimately differ from an adopter's scaffold — and that correct exclusion
  is the reason nobody noticed the spec copy was unguarded too.
- The drift has already been paid for twice. Both amendments that touched the
  string this week — `the-hook-warns-when-it-is-not-active` (spec 3.131) and
  `the-hook-speaks-plain-text` (spec 3.133) — had to diff the three copies by
  hand, and both landing verifiers flagged the gap. The first proposal's own
  drafter's note 3 says it outright ("Three copies of one string, gated by
  nothing … a tracker line is the right home for it, filed rather than fixed
  here"), and the S4 worklog row records the verifier's note "#262 still
  open" (`.selftracked/dump.sql:815`).

The failure class is the one §16's spec-fence bullet already names for §9: a
specification describing a hook the tool does not install. It is worse here,
because §11.1's copy is the one an adopter reads when hand-installing the hook
into a settings file the scaffold declines to overwrite.

## What changes

1. **A new gate, `scripts/check-settings-fence.py`**, extracts §11.1's fenced
   block by the **same stated rule** `check-hook-fence.sh` uses, decodes it as
   JSON, and compares the decoded `hooks.SessionStart` member with the same
   member of the template and of the golden. Identity exits 0; any
   disagreement exits 1 naming all three paths and the first differing byte.
2. **A new red fixture, `scripts/check-settings-fence-fixture.sh`**, proves the
   gate can fail: it synthesizes a scratch tree from the gate's own `--list`
   and points the gate at it through a `ROOT` argument, exactly as
   `check-hook-fence-fixture.sh` does, so no tracked file is read, written or
   diffed.
3. **§16 gains a settings-fence bullet** stating the extraction rule, the
   comparison level, the fail-closed classes and the fixture — the three
   normative properties the spec-fence bullet already states for §9.
4. **The `Makefile` gains a `check-settings-fence` target** that runs the
   fixture and then the gate, and that target joins `gates`.

### The comparison level, determined rather than assumed

The obvious design — reuse `check-hook-fence.sh`'s row table and `cmp` the
extracted body against the template file — **cannot work**, and this was
measured. The spec block is a **fragment**: decoded, its only top-level key is
`hooks`, while the template's are `permissions` and `hooks`, so a whole-file
`cmp` is red by construction. The indentation cannot be normalized away
either: the spec's command line (`:3973`) opens at two spaces and **carries
the block's closing `}]}]}}` on the same line**, the template's (`:13`) opens
at twelve and ends at the string's closing quote, and their `lstrip()`ed forms
are **not** equal — so even "compare the line after its indent" is not a
comparison that exists here. What **is** identical is the decoded value:
`hooks.SessionStart` deep-equals across all three copies and the `command`
string is 953 bytes in each (all four facts verified this session). So the
gate decodes; `python3` is already a `gates` dependency (`Makefile:157`), so
this adds no toolchain requirement.

A sibling script rather than a second row in the existing table, because
`scripts/check-hook-fence.sh`'s own header — and §16 after it — states its
contract as "compared with cmp against the template, with NO normalization".
A JSON-decoding row inside that table would either withdraw that sentence or
fork the script into two comparison modes behind a fourth field. The
**extraction** rule, the part worth sharing, is shared instead by being stated
once in §16 and implemented identically in both scripts.

## What does not change

- **§11.1's fenced block, the template and the golden are untouched.** They
  already agree; this amendment gates that agreement. An applier who finds
  them disagreeing has found a defect that predates this change and files it
  rather than absorbing it into this landing.
- **`scripts/check-installed-copies.sh`'s not-compared note stays exactly as
  it is.** Its claim — that `.claude/settings.json` against
  `internal/scaffold/templates/claude_settings.json` must stay unguarded — is
  still true after this lands: the new gate compares the **spec block, the
  template and the golden** and never reads this repository's own installed
  settings file.
- **`prime`, `verify` R11/R18, `init` and the scaffold's behaviour.** No code
  under `internal/` is edited. The gate judges this repository's discipline,
  not the tool's behaviour, and ships no sync command — the same posture §16
  states for the copies, doc-links and spec-fence steps.
- **No row joins `test/expected-fail.txt`**: the four new design rows are green
  at the landing.

## Delta at application (exact text)

### 1. New file `scripts/check-settings-fence.py`

Before: the file does not exist — `ls scripts/` this session lists eleven
files: four gate/fixture pairs (`check-doc-links`, `check-hook-fence`,
`check-installed-copies`, `check-test-design`) plus `check-inventory.py`,
`check-pins.sh` and `probe-gofix.sh`, and no settings gate among them.

After: a `python3` script whose contract is exactly this, and whose header
comment states it the way its siblings do.

- **Usage.** `check-settings-fence.py [ROOT]` compares every guarded member
  under `ROOT` (default `.`, the repository root when `make` runs it);
  `check-settings-fence.py --list` prints the table, one row per line, for the
  fixture to build its scratch tree from.
- **The table, as data, one row today**, `|`-separated in five fields —
  document, lead-in marker, JSON member path, template, golden:

> ````
> docs/v0-spec.md|### 11.1 SessionStart hook + `prime` contract|hooks.SessionStart|internal/scaffold/templates/claude_settings.json|internal/scaffold/testdata/golden/.claude/settings.json
> ````

  The marker occurs in the document **exactly once** (`grep -cxF` returns 1,
  run this session). A row whose field count is not five, or any of whose
  paths carries a `..` component, refuses the whole run before anything is
  read — the fixture builds files from `--list`, so a `..` row would write
  outside its temporary directory.
- **The extraction rule is §16's, implemented without liberties**: the marker
  matched as a whole line and occurring exactly once; the first non-blank line
  after it opening a fenced block; the body every line strictly between that
  fence and the first following closing fence alone. End of file first is a
  failure.
- **The comparison.** Body, template and golden are decoded with
  `json.loads`/`json.load`, the member named by the row's third field is
  selected from each by walking the dotted path, and the three values are
  compared with `==`. Identity prints
  `  ok  docs/v0-spec.md (hooks.SessionStart) == internal/scaffold/templates/claude_settings.json == internal/scaffold/testdata/golden/.claude/settings.json`,
  each named by its full path.
- **A summary line closes a green run**, naming the row count as
  `check-hook-fence.sh:266` does: `check-settings-fence: <n> guarded members identical
  across their three copies`.
- **The failure message names all three paths and the first differing byte.**
  Each disagreeing pair is reported separately — the pairs are
  document⇄template and template⇄golden, so a divergence in any one copy
  names it and the copy it broke away from, with the third named on its own
  line, over a canonical serialization
  (`json.dumps(value, sort_keys=True, ensure_ascii=False, separators=(",", ":"))`
  encoded UTF-8) so that "the first differing byte" is a stable offset and not
  an artifact of authoring order or indentation:

> `check-settings-fence: DRIFT hooks.SessionStart differs between docs/v0-spec.md and internal/scaffold/templates/claude_settings.json`
> `  first difference at byte <n> of the canonical form; docs/v0-spec.md has <a>, internal/scaffold/templates/claude_settings.json has <b>`
> `  the third copy is internal/scaffold/testdata/golden/.claude/settings.json`
> `  read the difference first, then reconcile deliberately: any of the three can be the right one, which is why nothing here copies anything for you. The golden is regenerated with 'go test ./internal/scaffold -update-golden'; the specification's block and the template never are.`

  A value shorter than the other and equal on its whole length reports the
  first byte past its end, named as such rather than as a mismatch.
- **It fails closed on every way the run can fail**, each a separate named
  message at exit 1: an absent marker; a marker occurring more than once, with
  its count; a marker not followed by a fence; a fence never closed; a fenced
  body that is not valid JSON, naming the decoder's line and column; a
  template or golden file that is not valid JSON, named likewise; the member
  path absent from any of the three, naming which; a named file that is not
  there; and **an empty table** — a gate that compared nothing is not green.
- **It writes no file at all**, the property `check-hook-fence.sh`'s header
  claims for itself and which the same shape gives here for free.
- **A not-compared note is printed on every run, green or red**, for the
  reason the copies step names `.claude/settings.json`:

> `check-settings-fence: NOT compared — this repository's own .claude/settings.json,`
> `  which check-installed-copies.sh names as the pair that must stay unguarded:`
> `  local configuration an adopter's scaffold has no business receiving. Nor the`
> `  'permissions' object — §11.1's block quotes the hooks member only, and the`
> `  deny list is verify R18's subject (§7). Green here means the SessionStart`
> `  member matches in the three copies above, not that the settings files do.`

### 2. New file `scripts/check-settings-fence-fixture.sh`

Before: the file does not exist (same `ls`).

After: a POSIX `sh` fixture modelled line-for-line on
`scripts/check-hook-fence-fixture.sh`, which is the house pattern for a fence
fixture: it reads the gate's `--list`, **synthesizes** a scratch document and
scratch template/golden under a `mktemp -d` it removes on `EXIT INT TERM`,
and points the gate at that tree through `ROOT`. It reads, writes and diffs
**no tracked file**, for the reason that fixture's header gives: a fixture
killed between planting a divergence and restoring it would otherwise strand a
mutilated `docs/v0-spec.md`. Every row of the table is exercised, not one
representative row. The assertions, each matched as a **whole line** against
the gate's output, each on every row, and each followed by a restore that must
return the gate to green so no assertion can pass on a previous plant's
residue:

1. identity exits 0 and the summary names the row count, and the not-compared
   note is printed;
2. a **one-byte** divergence planted in the scratch document's command string
   exits non-zero with the `DRIFT` line naming the document and the template,
   the reported offset being the planted byte's;
3. the same one-byte divergence planted in the scratch **golden** instead
   exits non-zero naming the template and the golden — the leg that proves the
   third copy is compared and not merely printed;
4. an absent marker, a doubled marker, a marker not followed by a fence and an
   unclosed fence each exit non-zero naming the failure;
5. an undecodable body and an undecodable template each exit non-zero naming
   the file and the decoder position; the member path removed from each of the
   three copies in turn, and each of the three files removed in turn, likewise
   exit non-zero naming the copy.

### 3. `Makefile`

Before: the `check-hook-fence` target and its five-line comment
(`Makefile:126-134`), unedited by this amendment.

After: that target is unchanged, and this is inserted immediately below it,
before the `check-doc-links` comment at `:136`:

> ```
> # The fixture first, then the check, for the reason above. This gate is the
> # spec-fence step's JSON sibling: section 11.1 quotes a FRAGMENT of the
> # settings template with its own indentation, so there is no byte comparison
> # to make and the decoded hooks.SessionStart member is what the three copies
> # share. The fixture synthesizes its own scratch tree — no tracked file is
> # read, written or diffed, and the gate itself writes no file at all.
> .PHONY: check-settings-fence
> check-settings-fence: ## Fail when section 11.1's quoted SessionStart command differs from the settings template or its golden
> 	./scripts/check-settings-fence-fixture.sh
> 	python3 scripts/check-settings-fence.py
> ```

And the `gates` list (`Makefile:170`):

> `gates: build vet test lint fix-check vuln check-pins check-copies check-hook-fence check-doc-links check-test-design test-e2e binaries ## Everything a stage close needs`

After:

> `gates: build vet test lint fix-check vuln check-pins check-copies check-hook-fence check-settings-fence check-doc-links check-test-design test-e2e binaries ## Everything a stage close needs`

### 4. `docs/v0-spec.md` §16 — the settings-fence bullet

Before (`docs/v0-spec.md:4758-4760`, the spec-fence bullet's closing sentences
and the bullet that follows it):

> ```
>   doc-links steps this judges *this repository's* discipline rather than
>   the tool's behaviour, and it ships no sync command.
> - Implementation-phase re-verification of research-pass findings before
> ```

After — the spec-fence bullet is unedited and a new bullet is inserted between
the two:

> - **Settings-fence step** (amendment `the-fence-covers-the-sessionstart-command`;
>   task **#262**): `make gates` fails when the `SessionStart` command §11.1
>   quotes differs from the one
>   `internal/scaffold/templates/claude_settings.json` carries or from the one
>   its golden `internal/scaffold/testdata/golden/.claude/settings.json`
>   carries. It runs inside `gates`, this section's standing rule applying
>   here as it does above. Three properties are normative. (1) The
>   **extraction rule is §9's, and the comparison past it is over decoded
>   JSON**. The block is located by its lead-in line — the §11.1 heading,
>   which must occur in the specification **exactly once** — the first
>   non-blank line after it must open a fenced block, and the body is every
>   line strictly between that fence and the next closing one: the spec-fence
>   step's rule, word for word, because two extraction rules would be two
>   things to keep true. Past the extraction the comparison **decodes** and
>   does not `cmp`, and the reason is stated rather than left to the script:
>   §11.1 quotes a **fragment** — its only top-level member is `hooks`, while
>   the template carries `permissions` beside it — at its own indentation, so
>   there is no byte comparison between them that could exist, and the one
>   thing the three copies genuinely share is the decoded `hooks.SessionStart`
>   member. That member, and not the whole `hooks` object, is what is
>   compared: §11.1 documents the SessionStart member alone, and a template
>   that later carried a second hook event must not redden a block that never
>   claimed to quote it. A disagreement names **all three paths** and the
>   first differing byte of a canonical serialization, so the report points at
>   a place and not merely at a verdict. (2) The step **fails closed on every
>   way the extraction or the decode can fail, and names what it does not
>   compare**. An absent marker, a marker occurring more than once, a marker
>   not followed by a fence, a fence never closed, a body or a file that is not
>   valid JSON, the member absent from any copy, and an absent file are each a
>   **separate named failure** — never a skip. What it does not compare is
>   **this repository's own `.claude/settings.json`**, which the installed-copy
>   step names as the pair that must stay unguarded, and the **`permissions`**
>   object, whose contract is §7's R18; the step says so on every run. (3) A
>   **red fixture proves it fails**: on a scratch tree it synthesizes under its
>   own temporary directory, identity exits 0 while a one-byte divergence in
>   the document, a one-byte divergence in the **golden**, an absent marker, a
>   doubled marker, a fence never closed, an undecodable body, an absent member
>   and a missing side each exit non-zero **naming the failure**. The golden
>   leg is not decoration: `init` writes the settings file from the embedded
>   template verbatim (`staticFiles`), so `TestInitGolden` holds golden and
>   template equal **today** — and would go on passing if that write ever grew
>   a substitution, the golden being regenerated from the generator rather than
>   from the template. Three copies compared here is what survives that change.
>   The recovery direction differs by copy: a drifted golden is regenerated
>   with `go test ./internal/scaffold -update-golden`, while the specification's
>   block and the template are reconciled deliberately, any of the three being
>   able to be the right one. Like the steps above it this judges *this
>   repository's* discipline rather than the tool's behaviour, and it ships no
>   sync command.

### 5. `docs/v0-spec.md` — status line and revision history

Before (`:13`):

> `Status: **DRAFT, revision 3.133 — for owner review.**`

After:

> `Status: **DRAFT, revision 3.134 — for owner review.**`

Before (`:1630-1631`, the history's closing lines):

> ```
> (`the-hook-speaks-plain-text`, §11.1; task **#233**, epic `pilot-rework`
> story S5) (rev 3.133) → this revision.
> ```

After:

> ```
> (`the-hook-speaks-plain-text`, §11.1; task **#233**, epic `pilot-rework`
> story S5) (rev 3.133) → the fence covers the SessionStart command: §11.1's
> quoted command, the settings template's and the golden's were three copies of
> one string held equal by a session's attention, and two amendments in one week
> diffed them by hand. §16's battery gains a **settings-fence step** — §9's
> extraction rule, then a comparison over the decoded `hooks.SessionStart`
> member, §11.1 quoting a fragment at its own indentation and there being no
> byte comparison to make. No specification text outside §16 changes and no
> generated file changes
> (`the-fence-covers-the-sessionstart-command`, §16; task **#262**, epic
> `pilot-rework`) (rev 3.134) → this revision.
> ```

### 6. `docs/v0-test-design.md`

Revision 80 at drafting (`:3`) → **81** with the landing date. §13's figures
are edited **by hand** and then **compared** by `scripts/check-test-design.py`,
which recomputes but never writes — so the applier edits them and lets the
gate adjudicate, never the other way round. The three figures that move:
`:4554` (`As of revision 80: **1875 cases**` → `As of revision 81: **1879
cases**` — the gate compares that revision with the `:3` line,
`scripts/check-test-design.py:136-143`), `:4555` (`` `contract` 1649 ``
→ `` `contract` 1653 ``) and `:4568` (`| TC-META | 63 | TC-OBS | 159 |` →
`| TC-META | 63 | TC-OBS | 163 |`). The prefix count stays 28. Recent
revisions (78, 79, 80) added **no** `Revision NN records …` history paragraph
— that history ends at revision 77 (`:1296`) — so this amendment adds none
either.

Four rows appended after `TC-OBS-159` (`:4045`), continuing the `TC-OBS`
family every §16 battery entry uses and which already owns the spec-fence
step's `TC-OBS-149`–`TC-OBS-151`:

> | TC-OBS-160 | this reference §16 / `make gates` — the settings-fence step | contract | cli | §11.1's fenced block is extracted by the spec-fence step's rule — the heading lead-in occurring exactly once, the first non-blank line after it opening a fence, the body strictly between that fence and the next closing one — decoded as JSON, and its `hooks.SessionStart` member compared with the same member of `internal/scaffold/templates/claude_settings.json` **and** of `internal/scaffold/testdata/golden/.claude/settings.json`; identity exits 0 and a one-byte difference in the command exits non-zero naming **all three paths** and the first differing byte | spec:§16, `#262` |
> | TC-OBS-161 | this reference §16 / `make gates` — the settings-fence step | contract | cli | the comparison is over the **decoded member**, and both halves of that are asserted: a copy re-indented, re-ordered at the object level, or with the fragment's `permissions` presence changed is **green** — none of that reaches the member — while the same three plants applied *inside* the command string are **red**. The naive design, `cmp` against the template file, is red on the untouched tree, §11.1 quoting a fragment at its own indentation | spec:§16, `#262` |
> | TC-OBS-162 | this reference §16 / `make gates` — the settings-fence step | contract | cli | the step **fails closed**: an absent marker, a marker occurring more than once, a marker not followed by a fence, a fence never closed, a body that is not valid JSON, a template or golden that is not valid JSON, the member absent from any of the three copies, an absent file and an **empty table** are each a separate named failure at exit 1 — never a skip and never a silent match | spec:§16, `#262` |
> | TC-OBS-163 | this reference §16 / `make gates` — the settings-fence step | contract | cli | the step **names what it does not compare**: this repository's own `.claude/settings.json`, which the installed-copy step names as the pair that must stay unguarded, and the `permissions` object, whose contract is §7's R18 — the note printed on every run, green or red; the step is **one step inside** `make gates`, so the target's exit code is not a fence verdict | spec:§16, `#262` |

## Riders — checked rather than assumed

- **`scripts/check-installed-copies.sh:101-116`** — checked, **no change**.
  Its note's claim that `.claude/settings.json` against
  `internal/scaffold/templates/claude_settings.json` "must stay unguarded" is
  still literally true: the new gate reads the spec block, the template and
  the golden, and never this repository's installed settings file. Its
  `unguarded` arithmetic (`installs_from_templates - table_rows`, `:102`) is
  over that script's own pair table and is untouched.
- **`scripts/check-hook-fence.sh`** — checked, **no change**. Its `fences`
  table stays one row and its no-normalization sentence stays true of it. Its
  own not-compared note (§9's `post-commit`) is unaffected.
- **`internal/scaffold/scaffold_test.go:34-66`** (`TestInitGolden`) — checked,
  **no change**. It compares every generated file to its golden, and
  `staticFiles` (`internal/scaffold/scaffold.go:68-79`) writes
  `templates/claude_settings.json` through `templates.ReadFile` (`:309`) with
  no substitution, so golden and template are byte-identical today (`cmp`
  exit 0, run this session). The new gate's golden leg is redundant with that
  **today** and is kept for the case that write ever grows a substitution —
  see §16 delta property (3).
- **`internal/cli/testdata/sessionstart-nogit.txtar:8`** and
  **`docs/migration-guide.md`** — checked by the same repository sweep, **no
  change** and **no fourth copy**: the txtar names the git call in a comment
  explaining leg 1 and transcribes no command (the `sessionstart` builtin
  extracts it from the generated settings file), and the guide carries neither.
- **`test/expected-fail.txt`** — no entry added; the four rows are green at the
  landing. **Placement**: `scripts/` is where every sibling gate and fixture
  already lives, so this creates no new top-level home.

## Evidence

- Task **#262**'s record and its `relates` link to **#231**
  (`.selftracked/dump.sql:653`, `:679`), and the S4 worklog row carrying the
  landing verifier's "#262 still open" note (`:815`) — all read this session
  from the tracked dump, not from a verb run against this repository.
- `openspec/changes/the-hook-warns-when-it-is-not-active/proposal.md`,
  drafter's note 3 (the gap named at the moment it was paid for, and the
  explicit deferral of the §16 question to a tracker line).
- Re-derived here, from commands run in this session: the three copies and
  their line numbers; the marker occurring exactly once
  (a `grep -cxF` for the §11.1 heading returns 1); the
  fence at `docs/v0-spec.md:3971` opening `` ```json ``, its body `:3972-3973`
  and its close `:3974`; `hooks.SessionStart` deep-equal across the three and
  the command 953 bytes in each; the spec block's top-level keys `['hooks']`
  against the template's `['permissions', 'hooks']`; the two command lines
  differing after `lstrip()`; `cmp` finding template and golden byte-identical;
  `check-hook-fence.sh`'s single-row table and its no-normalization header;
  `check-installed-copies.sh:109-110`; the `Makefile` gate targets `:113-170`;
  the highest ids `TC-OBS-159` and `TC-SCAF-63`; and §13's three figures at
  `:4554`, `:4555` and `:4568`.

## Status

Status: **accepted — 2026-09-04** (batched mode: the owner ruled #262 done now, 2026-09-04; independent verifier round 1 ACCEPTABLE WITH EDITS, eight edits applied and read back). Application follows. · applied 2026-09-04 (spec 3.134, test-design 81)

## Drafter's notes

1. **The "extend the existing gate" option was tested and is not available.**
   The brief offered it first, and it dissolved on measurement rather than on
   taste: there is no byte-level comparison between §11.1's block and the
   template file — not whole-file (the block is a fragment), not line-wise
   after stripping indentation (the spec's line carries the block's closing
   braces). Any row added to `check-hook-fence.sh` would have to carry a
   comparison mode, which withdraws the sentence that script and §16 both
   state about itself. A sibling costs one file and keeps one rule per script.
2. **The member, not the object, and not the command string.** Three
   comparison levels were candidates. The whole decoded object is wrong (the
   fragment has no `permissions`). The whole `hooks` object matches today but
   over-claims: §11.1 quotes the SessionStart member, so a second hook event
   in the template would go red with nothing wrong. The `command` **string**
   alone under-claims: it would miss a drift in `"type": "command"` or in the
   nesting, which is part of what the block teaches an adopter installing the
   hook by hand. `hooks.SessionStart` is the level at which the three copies
   make the same claim.
3. **No fork survived for the owner.** The one I expected to survive — whether
   the golden joins the comparison or is left to `TestInitGolden` — dissolved
   when I read the write path: the golden is regenerated **from the
   generator**, so a future substitution in that write would keep
   `TestInitGolden` green while the golden's command diverged from the
   template's. Including the golden costs one decode and closes that case, so
   there is nothing to ask.
4. **The line numbers in every Before block are as of this drafting session**,
   at spec revision 3.133 and test-design revision 80 (HEAD `6148ecc`). An
   applier re-derives them; §16's bullet list in particular shifts whenever a
   sibling amendment lands ahead of this one.
