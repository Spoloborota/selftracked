<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# Design draft — the agent-facing help surface for `strk`

Generated: 2026-09-03T10:26:45Z (`date -u`)
Scope: a concrete, buildable design answering the owner's requirement that
"the binary and its subcommands match the default conventions agents are
trained on; maximally obvious and readable for the agent". Input: the CLI
conventions audit (`docs/research/2026-09-03-cli-conventions-audit.md`,
findings F1–F9). Read-only study: nothing in the repository was modified and
no verb was run except `--help` forms.

Naming: the binary is `strk` throughout (owner ruling; spec §6.1 already
records the alias — `docs/v0-spec.md:2291`, and `cmd/selftracked/main.go:2-3`
already states "the same main serves the strk alias"). Every usage string
below prints `strk`, not `selftracked`.

Model of record for the shapes below: cobra's default root template
(`Available Commands:` — a name column and a one-line description column,
`Flags:` with type and default, an `Examples:` block, and an auto-generated
`help` command) and clig.dev's Help section ("show full help on `-h`/`--help`",
"include examples", "point people to more information", "use the same flag
names for the same purpose across all your commands"). Both are cited in the
audit's F1/F4/F6/F8.

---

## 1. Root help

### 1.1 Contract

`strk --help`, `strk -h`, `strk help` and bare `strk` (no arguments) all print
the SAME text to **stdout** and exit **0**. Today only `-h`/`--help` do:
`isHelpToken` (`internal/cli/dispatch.go:58-62`) knows two literals, bare
`strk` is the exit-2 refusal `a verb is required` (`internal/cli/dispatch.go:250-252`),
and `help` is an unknown verb (`internal/cli/dispatch.go:257-260`) — F2.

Bare `strk` printing help rather than refusing is a deliberate change from
today's behaviour and it is what an exploring agent expects (git, kubectl,
docker, every cobra scaffold). It costs nothing: an argument-less invocation
carries no intent to mutate, so nothing is silently permitted by answering it
with a page instead of an error.

### 1.2 Where the descriptions come from

**New text, written for the help surface, and the spec becomes their
normative source.** The §6.2 catalogue table (`docs/v0-spec.md:2565-2591`) has
only a `Verb` and a `Signature` column plus a Notes column of normative prose
running to hundreds of words per row — nothing there is a one-liner, and the
Signature column is already the normative source for the usage string (the
`create` row says so explicitly). So §6.2's table gains a **`Summary`** column
holding exactly the one-line description the binary prints, next to a new
**`Writes`** column (section 6). The help text then quotes the table, the way
the usage strings already do.

### 1.3 The proposed text

Marker: `W` in the left gutter means the verb writes something durable — a
tracker row, or a tracked file (`.selftracked/dump.sql`, `STATE.md`). A blank
gutter means the invocation changes no file the repository tracks.

```
strk — the selftracked tracker: tasks, epics, stories and their evidence,
in one SQLite file with a git-tracked SQL dump.

usage:  strk <verb> [subverb] [arguments] [flags]

  strk help             this page               strk --version
  strk help <verb>      full help for one verb  (same as: strk <verb> --help)
  strk help refs        the argument glossary: SLUG, SID, <ref>, artifact refs

Every verb accepts --json.  "W" marks a verb that WRITES: a tracker row, or
a tracked file (.selftracked/dump.sql, STATE.md).

SESSION — start here
      prime             the session-start read: state, ready work, warnings
      ready             tasks with no unmet blockers
      stale             tracker rows whose evidence a git range has outrun
  W   state             regenerate the tracked STATE.md (no row changes)

READ — nothing is written
      list              tasks, filtered by status, epic, parked or labels
      show              one task, epic or story in full
      log               the event trail of one reference
      verify            run the integrity rule battery over the tracker
      rel tree          the relation graph reachable from one task
      rel cycles        every relation cycle in the tracker
      epic list         the epics, optionally only the ACTIVE ones
      epic show         one epic with its stories and criteria
      paths ls          the path dictionary: which class lives where
      config ls         the configuration rows

WRITE — each records an event and refreshes dump.sql and STATE.md
  W   create            open a task
  W   edit              change a stored field of a task, epic or story
  W   set-status        move a task to another status
  W   park / unpark     defer a task with a reason, or bring it back
  W   reopen            return a closed task to OPEN with a reason
  W   link / unlink     attach an artifact to a task or epic, or detach it
  W   rel add / rel rm  record or remove a relation between two tasks
  W   epic ...          create, activate, pause, dissolve, close an epic
  W   story ...         add, ready, start, block, unblock, done, dissolve
  W   worklog add       record one work episode against a story
  W   criteria ...      add, edit, attest (met) or check an epic's criteria
  W   gate skip-mark    record that a gate run was skipped
  W   paths set / move  register or re-root a path class
  W   config set        set one configuration row

REPOSITORY — the tracker itself
  W   init              scaffold .selftracked/ and the agent contract files
  W   load              rebuild the database from the tracked dump.sql
  W   import            bulk-load epics, stories and tasks from a corpus file
  W   dump              rewrite the deterministic SQL dump (--stdout: none)

Two verbs read like readers and are not, so both carry W above:
  criteria check  runs each runnable criterion and RECORDS its evidence
                  (report-only, recording nothing, on a terminal epic)
  state           writes no tracker row but rewrites the tracked STATE.md

Read next: PROMPT.md at the tracker root — the working contract, including
the status vocabulary and what a session writes. Exit codes: 0 ok · 1 refused
· 2 usage or infrastructure.
```

60 lines including blanks; the widest line is 78 columns (measured on the
block above, this session). If the ~60-line
budget is hard, the two candidates to cut are the `criteria check` / `state`
paragraph (−4) and `rel cycles` folded into `rel tree|cycles` (−1). The
recommendation is to keep them: the reads-that-write callout is exactly the
class of mistake this page exists to prevent.

### 1.4 What this closes

F1 (no descriptions) · F8 (no pointer to the contract document, now the last
paragraph) · F9 (read/write invisible, now a gutter column plus an explicit
callout) · half of F2 (bare `help`) · F3's discoverability half (`--version`
is on the page).

---

## 2. Per-verb help

### 2.1 Template

Every `strk help <verb> [<subverb>]` and every `strk <verb> [<subverb>] --help`
prints the same block, in this fixed order:

```
strk <verb> <subverb> — <one-line summary, the same string the root page prints>
writes: <yes|no> (<what: which rows, which tracked files>)

usage:
  <the §6.2 signature, wrapped at 76 columns, continuation lines indented>

arguments:
  <NAME>   <one line; the shared shapes say "see: strk help refs">

flags:
  --name TYPE   <required|default: X>   <description>

examples:
  $ <a runnable invocation>
    <what it prints, one line, prefixed "→">

exit: 0 ok · 1 refused (<the codes this verb can return>) · 2 usage/infra
see: strk help refs · PROMPT.md
```

Three of those seven blocks need **no new data**:

- `usage:` is today's `Sub.Usage` (`internal/cli/cli.go:40-41`), reflowed.
- `flags:` can be rendered by walking the FlagSet the registry already builds
  (`flagSet`, `internal/cli/cli.go:169-182`) with `fs.VisitAll`, which yields
  each flag's name, `DefValue` and usage string. **Every flag in the catalogue
  already carries a usage string** — verified by reading all 45 declarations
  across `internal/verb/*.go` (e.g. `internal/verb/tasks.go:189-193`,
  `internal/verb/stories.go:80-82`, `internal/verb/import.go:72-74`). They are
  written and then thrown away, because `flagSet` sets `fs.SetOutput(io.Discard)`
  and `fs.Usage = func(){}` (`internal/cli/cli.go:175-176`). F4 is therefore
  much cheaper than the audit's "no field exists" reading suggests: the data
  exists, only the print site is missing. `--json` comes free — the registry
  declares it on every sub (`internal/cli/cli.go:177`).
- `exit:` is a constant line plus the verb's own code list.

Four blocks are new data on `cli.Sub`: `Short`, `Writes`, `Args`, `Example`
(section 3).

A caveat the render must respect: three flag usage strings are currently too
terse to print — `internal/verb/worklog.go:30-31` say literally `"commit range"`,
`"gate"`, `"review"`. Printing them verbatim would ship an unhelpful table.
A one-pass rewrite of those three (and a read of the other 42) belongs in the
same story.

### 2.2 The shared glossary — `strk help refs`

Defined **once**, here, and referenced from every verb's `arguments:` block.
This closes F5.

```
strk help refs — the argument shapes every verb shares

<ref>                a reference to one tracked thing:
                       14 or #14            a task
                       epic:my-slug         an epic
                       epic:my-slug/S3      a story
                     Reference doors (show, edit, log, link, unlink) do NOT
                     accept a bare slug: write epic:my-slug.

SLUG                 an epic slug: lowercase kebab-case, e.g. plugin-distribution.
                     Every SLUG door — positional or --epic — also accepts the
                     epic:SLUG spelling and strips the prefix once, so the token
                     the tool PRINTS is a token every slug door takes. The bare
                     token "epic:" is refused.

SID                  a story id inside its epic: S1, S2, ... Story verbs take the
                     SPLIT pair "SLUG SID", never the combined epic:SLUG/SID.
                     worklog add takes SLUG plus --story SID, and its --story
                     also accepts V-<n> on a CLOSED epic.

SEQ                  a criterion's sequence number inside its epic: 1, 2, 3, ...

STATUS               a task status. See PROMPT.md for the vocabulary and the
                     legal transitions; an unknown one is refused at exit 1.

CLASS[@SCOPE]        a path-dictionary class, optionally scoped:
                       research            the class
                       research@pilot      the class in one scope

class[@scope]:relpath   an artifact reference: a path-dictionary class, an
                     optional scope, then a path RELATIVE to that class's root.
                       research:2026-09-03-help-surface.md
                       code@internal:cli/dispatch.go
                     Run `strk paths ls` to see the roots. An absolute path is
                     never an artifact reference.

<artifact-ref>       the same class[@scope]:relpath shape, for link archive and
                     link unarchive.

RANGE                a git commit range, e.g. a1b2c3d..e4f5a6b, or a single
                     commit. Every commit named must be resolvable AND reachable
                     from a ref or HEAD in this repository.

TEXT                 free text. A flag that is GIVEN must carry text: an empty
                     value counts as absent, and a value of nothing but spaces
                     or invisible runes is refused (exit 1, code "usage").

--why TEXT           why this transition is happening. Required where it appears.
--note TEXT          a durable annotation stored on the row itself.
                     These two are never interchangeable: --why explains an
                     event, --note is a field.

Every verb also accepts --json: on success, exactly one JSON document on
stdout and nothing beside it. On any refusal, {"error":{"code","message"}} on
stderr, with or without --json.
```

### 2.3 Five worked verb pages

#### `strk help create`

```
strk create — open a task
writes: yes (one tasks row, one events row; refreshes dump.sql and STATE.md)

usage:
  strk create --title T [--status OPEN|IN-REVIEW|NEEDS-TRIAGE] [--note N]
              [--epic SLUG] [--label] [--json]

arguments:
  (none — create is flag-only)

flags:
  --title  TEXT   required            the task title
  --status STATUS default NEEDS-TRIAGE  one of OPEN, IN-REVIEW, NEEDS-TRIAGE.
                                      Bare create lands NEEDS-TRIAGE on purpose:
                                      an untriaged item's status is unknown, and
                                      unknown is data. Terminal statuses at
                                      creation exist only via import.
  --note   TEXT   optional            the status note; it also reaches the event
                                      trail verbatim, so a later set-status that
                                      overwrites the note does not erase it
  --epic   SLUG   optional            home epic (see: strk help refs)
  --label         optional            create a LABEL marker row instead of work
  --json          optional            one JSON document on stdout

examples:
  $ strk create --title "Audit the help surface"
    → #251
  $ strk create --title "Rename the binary" --epic plugin-distribution \
      --status OPEN --note "unblocks the plugin story"
    → #252
  $ strk create --title "Ship it" --json
    → {"id":251,"title":"Ship it","status":"NEEDS-TRIAGE"}

exit: 0 ok · 1 refused (usage — a blank --title or an unknown --status;
      constraint; not-found — no such epic) · 2 usage/infra
see: strk help refs · PROMPT.md
```

#### `strk help story done`

```
strk story done — close a story with the evidence that proves it
writes: yes (the stories row, one events row; refreshes dump.sql and STATE.md)

usage:
  strk story done SLUG SID --commits RANGE --gate G [--review R] [--json]

arguments:
  SLUG   the epic that owns the story (see: strk help refs)
  SID    the story id inside that epic, e.g. S1

flags:
  --commits RANGE  required   the commit range that proves the work. Every
                              commit must resolve AND be reachable from a ref
                              or HEAD; both are judged in one batch, and an
                              unreachable commit is refused.
  --gate    TEXT   required   the gate that went green, named as it is run
  --review  TEXT   optional   the review reference: who re-ran it, and where
  --json           optional   one JSON document on stdout

examples:
  $ strk story done plugin-distribution S1 \
      --commits cfae103..46e3d9e --gate "make gates" --review "#249 fresh-context re-run"
    → story S1 DONE
  $ strk story done plugin-distribution S1 --commits cfae103 --gate "make test" --json
    → {"epic":"plugin-distribution","story":"S1","state":"DONE","commits":"cfae103"}

exit: 0 ok · 1 refused (wrong-state — the story is not IN-PROGRESS; usage — a
      blank flag; git — an unresolvable or unreachable commit; not-found)
      · 2 usage/infra, and 2 when git itself could not be executed
see: strk help refs · PROMPT.md
```

#### `strk help link`

Three grammatical forms, printed as three synopses rather than one
`|`-alternation — this closes F7's *agent-facing* half without the structural
change F7 proposes (see 3.5).

```
strk link — attach an artifact to a task or epic, or move one to the archive
writes: yes (an artifacts/link row, one events row; refreshes dump.sql and STATE.md)

usage:
  strk link <id|epic:SLUG> <class[@scope]:relpath> --role R [--json]
  strk link archive <artifact-ref> [--force] [--json]
  strk link unarchive <artifact-ref> [--json]

arguments:
  <id|epic:SLUG>            the task or epic to attach to (see: strk help refs)
  <class[@scope]:relpath>   the artifact (see: strk help refs)
  <artifact-ref>            the same shape, for archive and unarchive.
                            The bare tokens "archive" and "unarchive" can never
                            be a reference, so the first argument decides which
                            form you are in.

flags:
  --role  TEXT   required in form 1, rejected in forms 2 and 3.
                 A closed vocabulary — an unlisted role is refused and the
                 refusal names the vocabulary.
  --force        form 2 only: archive even an artifact whose home is live.
                 Rejected in forms 1 and 3.
  --json         one JSON document on stdout

examples:
  $ strk link 251 research:2026-09-03-help-surface.md --role evidence
    → linked research:2026-09-03-help-surface.md to #251 as evidence
  $ strk link epic:plugin-distribution decisions:0007-binary-name.md --role decision
    → linked decisions:0007-binary-name.md to epic:plugin-distribution as decision
  $ strk link archive research:2026-01-01-superseded.md --force
    → archived research:2026-01-01-superseded.md

exit: 0 ok · 1 refused (usage — --role or --force used in a form that has no
      such flag; constraint — already linked with that role, or the role is
      outside the vocabulary; not-found — no such task, epic, class, or file
      on disk) · 2 usage/infra
see: strk help refs · strk paths ls · PROMPT.md
```

#### `strk help criteria check`

```
strk criteria check — run the epic's runnable criteria and record what they say
writes: YES on a non-terminal epic — this verb reads like a reader and is not.
        It executes each runnable criterion's command, stores the result as that
        criterion's evidence, records one events row, and refreshes dump.sql and
        STATE.md. On a TERMINAL epic (CLOSED or DISSOLVED) it still RUNS the
        commands but records nothing: the report is the whole output.

usage:
  strk criteria check SLUG [--json]

arguments:
  SLUG   the epic whose criteria to check (see: strk help refs)

flags:
  --json   one JSON document on stdout: per-criterion results and the counts

examples:
  $ strk criteria check plugin-distribution
    → 3 criteria · 2 met · 1 failed
  $ strk criteria check plugin-distribution --json
    → {"epic":"plugin-distribution","checked":3,"met":2,"failed":1,"recorded":true,
       "criteria":[{"seq":1,"runnable":true,"met":true,"evidence":"exit 0"}, ...]}

  A criterion is runnable when its text begins "$ " — that prefix is what makes
  this verb its only judge. A criterion without it is attested by hand with
  `strk criteria met SLUG SEQ --evidence E`.

exit: 0 ok, whether or not a criterion failed · 1 refused (not-found — no such
      epic) · 2 usage/infra
see: strk help criteria met · strk help refs · PROMPT.md
```

#### `strk help list`

```
strk list — tasks, filtered by status, epic, parked or labels
writes: no

usage:
  strk list [--status S] [--epic SLUG] [--parked] [--labels] [--json]

arguments:
  (none — list is flag-only)

flags:
  --status STATUS   optional   show only tasks in this status. An unknown status
                               is refused at exit 1, not silently empty.
  --epic   SLUG     optional   show only tasks homed to this epic
  --parked          optional   show ONLY parked tasks (they are hidden by default)
  --labels          optional   include LABEL marker rows (hidden by default)
  --json            optional   one JSON document on stdout; an empty result is
                               an empty array, never null

examples:
  $ strk list --status OPEN
    → #251  OPEN  Audit the help surface           plugin-distribution
      #252  OPEN  Rename the binary                plugin-distribution
  $ strk list --epic plugin-distribution --parked
    → (no parked tasks)
  $ strk list --status IN-REVIEW --json
    → {"tasks":[{"id":240,"status":"IN-REVIEW","title":"...","epic":"pilot-rework"}]}

exit: 0 ok, including an empty result · 1 refused (usage — --status given a
      value outside the vocabulary) · 2 usage/infra
see: strk help refs · strk help show · PROMPT.md
```

---

## 3. Registry and dispatcher changes

### 3.1 `cli.Sub` — five new fields

Current struct: `internal/cli/cli.go:33-58` (`Sub`), `internal/cli/cli.go:60-64`
(`Verb`). Proposed additions to `Sub`:

| Field | Type | Purpose |
|---|---|---|
| `Short` | `string` | The one-line description the root page and the verb page's first line print. Required at registration. |
| `Group` | `Group` (a small enum: `GroupSession`, `GroupRead`, `GroupWrite`, `GroupRepo`) | Which root-help section this sub appears under. Required at registration. |
| `Writes` | `string` | Empty = writes nothing durable. Non-empty = the parenthetical after `writes: yes` ("one tasks row, one events row; refreshes dump.sql and STATE.md"). A non-empty value is what sets the `W` gutter. |
| `Args` | `[]ArgDoc` (`{Name, Doc string}`) | The `arguments:` block. `len(Args)` must equal `Arity` — a registration-time check, mirroring the existing `checkEpicMarkers` discipline at `internal/cli/cli.go:120-142`. |
| `Long` | `string` | Optional extra paragraph(s) between the flags and the examples. `criteria check` and `link` are the two subs that need it. |
| `Example` | `[]Example` (`{Cmd, Out string}`) | At least one per sub; `Register` rejects a sub with none. |

`Verb` gains nothing. Grouping and mutation live on the sub, because `rel tree`
is a read and `rel add` is a write inside one verb — a verb-level field would
be wrong for `rel`, `epic`, `criteria`, `paths` and `config` alike.

**Make `Short`, `Group`, `Args` and `Example` required in `Register`**
(`internal/cli/cli.go:80-98`, validated in `checkSubs` at `:100-118`). That is
the same structural argument the package already makes for `--json` at
`internal/cli/cli.go:76-79`: "a registered verb CANNOT lack it — the guarantee
is structural, not reviewed". A verb added next year cannot ship without a
description or an example.

### 3.2 The print sites

`printTopUsage` (`internal/cli/dispatch.go:327-329`) — 3 lines today — becomes
a grouped renderer: fixed header, then for each group in a fixed order, each
sub in registration order within the group, `W` gutter, name column padded to
a constant, `Short`. Several subs collapse to one printed line (`park / unpark`,
`rel add / rel rm`): that is a presentational grouping, so it is a small
`rootLine` override field or simply two entries printed as written — the
simpler option is two lines each, which costs 6 more lines of output and no
new field. **Recommend the simpler option and drop the slash-pairs**, keeping
the page a faithful one-line-per-runnable-form listing.

`printSubUsage` (`internal/cli/dispatch.go:337-339`) and `printVerbUsage`
(`:331-335`) become one renderer over the template in 2.1. `printVerbUsage`
(the `strk epic --help` case, `internal/cli/dispatch.go:274-277`) should print
the verb's subverb *index* — name + `Short` + `W` — not seven full pages;
`strk help epic pause` then prints one page.

All of this is enough new code to justify a new file `internal/cli/help.go`
holding the renderer and the glossary literal, leaving `dispatch.go` as the
parser it is.

### 3.3 `help` — token, not a registered verb (recommended)

Two options:

- **(a) Widen `isHelpToken` and add a `help` branch in `resolveVerb`.**
  `isHelpToken` (`internal/cli/dispatch.go:62`) gains `tok == "help"`, which
  fixes `strk epic help` for free via `resolveSub`'s existing help check
  (`internal/cli/dispatch.go:274-277`) and `splitPositionals`' one
  (`:301-303`). Separately, `resolveVerb` (`:249-262`) gains: empty args →
  `printTopUsage`, exit 0; `args[0] == "help"` → dispatch on `args[1:]`
  (`help` → root page; `help refs` → glossary; `help <verb> [<sub>]` → that
  page; `help <unknown>` → the usage refusal, exit 2).
- **(b) Register a `help` verb in the catalog** (`cmd/selftracked/main.go:35-38`).

**Recommend (a).** A registered `help` would enter `Registry.Names()`
(`internal/cli/cli.go:144-152`) and therefore the §1 closed set — "an agent gets
exactly the verbs it declares" (`internal/cli/cli.go:1-5`) — which would oblige
it a §6.2 catalogue row, a signature, an arity, a `--json` shape, and a place
in the `Writes` column. `help` is a property of the dispatcher, not a tracker
operation. It is listed on the root page as a usage line, which is where an
agent looks for it.

One caveat (a) must handle: widening `isHelpToken` makes the bare word `help`
un-typable as a positional. No positional domain admits it — refs are
`#`-prefixed/numeric/`epic:`-prefixed, slugs are kebab, statuses are
upper-case, `link`'s keyword dispatch owns `archive`/`unarchive` only — so the
collision set is empty, and that should be recorded as an invariant next to
INV-187 (`docs/v0-spec.md` §6.2 intro, around `:2510-2518`, which already
argues exactly this way for `archive`/`unarchive`).

### 3.4 `--version` / `version`

`internal/version/version.go:6` defines `Version = "0.0.0-dev"` and `:9`
`String()` — dead outside its own test (F3). Wire it in the same
`resolveVerb` branch as `help`: `args[0]` of `--version`, `-V` or `version`
→ print and exit 0 on stdout. Two changes needed:

- `version.String()` returns `"selftracked " + Version` (`internal/version/version.go:9`).
  Under the rename it must print the invoked name. Simplest correct form:
  `String()` returns just the version, and the dispatcher prints
  `strk <version>` — the product name is a dispatcher concern, not the
  version package's.
- `--json` in this branch: §6.1 promises `--json` "on every verb", and while
  `version` is not a verb, an agent will pass it. Scan the remaining args for
  `--json` and emit `{"name":"strk","version":"0.0.0-dev"}`. Cheap, and it
  keeps the "one JSON document, nothing beside it" rule true everywhere.

Registering `version` as a real verb is rejected for the same closed-set
reason as `help`.

### 3.5 `link archive|unarchive` as real subs (F7) — not now

`linkVerb()` is one unnamed `Sub` with `Arity: 2` switching on `pos[0]`
(`internal/verb/artifacts.go:48-77`; the switch at `:60-75`). Making
`archive`/`unarchive` real `cli.Sub` entries is blocked by
`checkSubs`: `internal/cli/cli.go:103-108` forbids a verb that mixes named and
unnamed forms, and `link`'s base form has no subverb name. So a real fix needs
either:

- **allow one unnamed default sub alongside named ones** — a registry grammar
  change plus a `resolveSub` change (`internal/cli/dispatch.go:266-286`), and a
  §6.2 amendment, because the "statically known positional count per (verb,
  subverb) pair" rule (`docs/v0-spec.md:2497-2500`) is stated over named pairs;
  or
- **rename the base form to `link add`** — a breaking grammar change touching
  every doc, template, golden file and testscript that writes `link `.

Both are out of proportion to the harm, which is entirely help-shaped: an
agent that runs `link archive --help` gets a combined synopsis. The design in
2.3 prints three synopses under one page and states which flags belong to
which form, which removes the confusion at zero dispatch risk. **Recommend:
file the structural change as its own task, park it, and ship the three-synopsis
page now.**

---

## 4. Flag-name consistency (F6)

### 4.1 The finding, re-derived

Four spellings for a free-text value, all verified by reading the declarations
in this session:

| Flag | Doors | file:line |
|---|---|---|
| `--why` | `epic pause`, `epic dissolve`, `story dissolve`, `park`, `reopen` | `internal/verb/epics.go:57`, `:67`; `internal/verb/stories.go:90`; `internal/verb/tasks.go:1308`, `:1226` |
| `--reason` | `story block` | `internal/verb/stories.go:62` |
| `--resolution` | `story unblock` | `internal/verb/stories.go:70` |
| `--note` | `create`, `edit`, `set-status`, `rel add`, `paths set`, `worklog add` | `internal/verb/tasks.go:191`, `:1453`, `:931`; `internal/verb/relations.go:38`; `internal/verb/dict.go:194`; `internal/verb/worklog.go:32` |

### 4.2 Options

- **(α) unify to one name.** Rename `--reason` and `--resolution` to `--why`.
  Nothing else moves.
- **(β) keep four names, document the rule in help.**
- **(γ) keep and add aliases** (the `criteria add --text|--criterion` precedent
  at `internal/verb/criteria.go:102-103`).

### 4.3 Recommendation: (α), but only over `--reason`/`--resolution`

`--note` is **not** the same role and must not be folded in. `--why` explains a
*transition* and is required where it appears; `--note` is a *stored field on
the row* and is optional (`internal/verb/tasks.go:931` — "status note (the
owner verdict on IN-REVIEW exits)"; `internal/verb/dict.go:194` — "what this
root holds"; `internal/verb/relations.go:38` — "why the relation exists"). Two
names for two roles is a rule an agent can apply without lookup; four names for
two roles is memorisation. The rule goes in the glossary (2.2, last block).

(γ) is rejected: an alias pair doubles the surface an agent must reconcile
against the printed usage, and the owner's ruling of 2026-09-03 removes the
only reason to keep the old spellings.

### 4.4 Everything the rename touches

`grep -rl -- '--reason\|--resolution'` over the repository (excluding
`the local (untracked) work folder/`) returns **36 files**, run this session. They split three ways:

- **Code (4):** `internal/verb/stories.go` (declarations `:62`, `:70`, the
  refusal messages at `:369`-region and the two `Usage` strings),
  `internal/verb/worklog.go` (the message at `:~110` quoting
  `--resolution TEXT`), `internal/verb/pipeline.go` (a comment naming
  `--resolution`), plus the golden-content assertion in
  `internal/scaffold/content_test.go`.
- **Shipped templates and their goldens (8):**
  `internal/scaffold/templates/PROMPT.md`, `.../AGENTS.md`,
  `.../claude_rule.md`, `.../claude_skill.md` and the four mirrors under
  `internal/scaffold/testdata/golden/`.
- **Repository-own docs and tests (24):** `PROMPT.md`, `AGENTS.md`,
  `.claude/rules/selftracked.md`, `.claude/skills/selftracked/SKILL.md`,
  `docs/v0-spec.md`, `docs/v0-test-design.md`, `docs/v0-entity-state-reference.md`,
  `docs/v0-residue-spec.md`, `docs/v0-execution-plan.md`, one research doc, two
  `openspec/changes/*/proposal.md`, four `internal/cli/testdata/*.txtar`, one
  `test/e2e/testdata/*.txtar`, and five Go test files under `test/` and
  `internal/verb/`.

**One file in that list must NOT be edited: `.selftracked/dump.sql`.** It
carries stored event-detail strings written by past runs. Renaming a flag does
not rewrite history, and the dump is regenerated by the verbs, never by hand
(`.claude/rules/selftracked.md`). The two `openspec/changes/*/proposal.md`
files are accepted historical amendments and are likewise left alone; they
describe what was true when they landed.

### 4.5 Other inconsistencies found

- **`--json` presence — clean.** It is guaranteed structurally by the registry
  (`internal/cli/cli.go:177`), not per verb. Nothing to do; the root page
  states it once instead of repeating it 28 times.
- **`--commits` metavar — inconsistent, cosmetic.** `story done` prints
  `--commits RANGE` (`internal/verb/stories.go:80`, usage string) while
  `worklog add` prints a bare `[--commits]` with the usage text `"commit range"`
  (`internal/verb/worklog.go:29`). Both take the same shape. Fix: print
  `--commits RANGE` in both usage strings, and let `strk help refs` define
  RANGE once (2.2). Part of the same pass as the terse-usage-string fix in 2.1.
- **Positional vs flag for slugs — deliberate, and must be *explained*, not
  changed.** `story add SLUG` is positional, `create --epic SLUG` and
  `worklog add --story SID` are flags. §6.2 already states why
  (`docs/v0-spec.md:2503-2508`): `worklog add`'s story slot admits `V-N` forms,
  and the flag marks that non-uniform domain. Nothing about that reasoning is
  visible from the binary today. The glossary's `SID` entry (2.2) carries it.
- **`--text|--criterion`** (`internal/verb/criteria.go:102-103`) is the one
  sanctioned alias pair, with a stated reason ("the same flag as --text, under
  the corpus's historical spelling"). The flags table prints both, and prints
  that reason, which is the whole fix.

---

## 5. Agent ergonomics beyond help

### 5.1 Today's error shape has no hint

`jsonError` is exactly two fields — `internal/cli/cli.go:184-190` — and
`emitError` (`:192-205`) is the only writer. Every refusal in the binary lands
there through `Run` (`internal/cli/dispatch.go:40-55`). So: **no `hint` field
exists**, and an agent that gets `unknown verb "help"` is told what the 28 verbs
are but not what to type next.

### 5.2 Proposal: a bounded `hint`

- `jsonError.Error` gains `Hint string \`json:"hint,omitempty"\`` — omitempty,
  so a consumer parsing today's two keys is unaffected.
- `CodedError` (`internal/cli/cli.go:231-235`) gains `Hint string`.
- `emitError` gains a hint parameter; `Usage()` (`internal/cli/cli.go:242-244`)
  fills a default from the sub being dispatched.
- **The bound, stated as a rule, not a style note:** a hint is at most 120
  bytes; it is EITHER one runnable `strk …` command OR a bare in-repo filename
  (`PROMPT.md`); it never contains prose, an absolute path, a hostname, a
  username, or any value echoed from the caller's argv (the argv echo lives in
  `message` and is already bounded at 40 runes by `tokenClip`,
  `internal/cli/dispatch.go:20-30`). A hint that cannot be expressed as a
  command is omitted.

### 5.3 Hints for the top refusal codes

Codes in the binary today, from `grep -o 'Code: "..."'` run this session:
`not-found` (×3), `usage` (×2), `exists` (×2), `version-gate`, `verify`,
`refused`, `migration-interrupted`, `git`, `clone`, `busy`, plus the mapper's
`constraint`/`busy`/`corrupt`/`sqlite`/`error` (`internal/cli/exitmap.go:32-49`).

| Situation | code | hint |
|---|---|---|
| unknown verb (`resolveVerb`, `dispatch.go:259`) | `usage` | `strk help` |
| wrong arity / leftover token / dash-positional (`dispatch.go:242`, `:305`, `:308`) | `usage` | `strk help <verb> <sub>` |
| unknown subverb (`dispatch.go:285`) | `usage` | `strk help <verb>` |
| flag parse error (`dispatch.go:239`) | `usage` | `strk help <verb> <sub>` |
| ref not found | `not-found` | `strk list --status OPEN` |
| malformed ref | `usage` | `strk help refs` |
| artifact class or file not found (`internal/verb/artifacts.go`) | `not-found` | `strk paths ls` |
| no dump to load (`internal/load/verb.go:161`) | `not-found` | `strk dump` |
| load refused (`internal/load/verb.go:215`) | `refused` | `strk verify` |
| link role outside the vocabulary | `constraint` | `strk help link` |
| already linked / duplicate edge | `exists` | `strk show <the named ref>` — omitted if the ref cannot be rendered inside the bound |
| story in the wrong state | `wrong-state` | `strk show epic:SLUG/SID` |
| version gate | `version-gate` | `strk load` |
| busy / corrupt (`exitmap.go:41-45`) | `busy` / `corrupt` | `strk verify` |

Worked shape:

```
{"error":{"code":"usage","message":"unknown verb \"help\"; one of: config create ...","hint":"strk help"}}
```

This is a §6.1 error-shape change and therefore travels the amendment flow
(section 6).

### 5.4 Determinism

The help surface must be byte-identical under every environment. Concretely:

- **No ANSI, ever** — the audit found none today and none is introduced. No
  colour library, no `isatty`, no `NO_COLOR` handling (nothing to disable).
- **No width-dependent wrapping.** All wrapping is baked into the stored
  literals at 76 columns. `term.GetSize`, `$COLUMNS` and `$TERM` are never read.
- **LF only**, one trailing newline, no trailing spaces on any line.
- **Stable order**: groups in a declared order, subs in registration order
  within a group, flags in the FlagSet's lexical order (which `VisitAll`
  already guarantees).
- Testable as: `strk help` piped, on a TTY, under `TERM=dumb`, under
  `COLUMNS=40`, and under a C locale, all producing the same bytes.

---

## 6. Spec, PROMPT.md and test-design impact

All of it is one amendment under `openspec/changes/<name>/`, because §6.1 and
the §6.2 table are both normative and the code cannot land first
(`.claude/CLAUDE.md`, non-negotiable 1). Suggested name:
`help-is-a-first-class-surface`.

### 6.1 `docs/v0-spec.md` §6.1 Conventions (`:2289`)

New bullets, placed after the binary/alias bullet at `:2291-2294`:

1. **The help contract.** `-h`, `--help`, the bare word `help`, and an
   argument-less invocation all print help to **stdout** and exit **0**. `help`
   is a dispatcher token, not a registered verb, and is therefore absent from
   the closed set §1 fixes; the invariant that no positional domain admits the
   bare token `help` is stated alongside INV-187's identical argument for
   `archive`/`unarchive` (`:2510-2518`). `strk help refs` prints the argument
   glossary. `strk help <verb> [<sub>]` and `strk <verb> [<sub>] --help` print
   the same page.
2. **`--version`.** `--version`, `-V` and the token `version` print the build
   identity to stdout, exit 0, and honour `--json` as a single document. Also
   not a registered verb.
3. **Every registered sub carries a summary, a group, an argument gloss and at
   least one example**, enforced at registration the way `--json` is —
   the sentence belongs next to the existing `--json`-is-structural claim.
4. **The write marker.** Each sub declares whether it writes something durable
   (a tracker row, or a tracked file), and help prints it. `criteria check` on a
   non-terminal epic and `state` are named explicitly as the two that read like
   readers and are not.
5. **Help output is deterministic**: no ANSI, no terminal-width detection, LF
   only (5.4's list).
6. **The error shape gains an optional `hint`** — amend the `--json` /
   error-shape bullet at `:2293-2295`, which currently fixes
   `{"error":{"code","message"}}`, to `{"error":{"code","message"[,"hint"]}}`
   with 5.2's bound. This is the only *breaking-shaped* item in the amendment
   and the one an owner should look at hardest.

### 6.2 `docs/v0-spec.md` §6.2 catalogue table (`:2565-2591`)

The header at `:2565-2566` becomes `| Verb | Writes | Summary | Signature | Notes |`.
Every one of the 25 rows (`:2567-2591`) gains a `Writes` cell and a `Summary`
cell; the `Summary` text is the one-liner the root page prints, so the table
stays the normative source for the printed string exactly as it already is for
the signature. Rows whose verb has mixed subs (`rel`, `epic`, `criteria`,
`paths`, `config`) carry the marker per sub inside the cell.

### 6.3 `PROMPT.md` and its template

`internal/scaffold/templates/PROMPT.md` §Verbs (`:194-258`) opens with
"Every verb accepts `--json` for machine-readable output; `--help` prints its
signature" (`:196-197`). Two edits:

- `--help` now prints "its full page — synopsis, arguments, flags, examples,
  and whether it writes"; add the `strk help refs` and `strk --version` lines.
- The `<ref>` / `SLUG` grammar paragraph at `:197-203` is now duplicated by the
  glossary the binary prints. Keep it (PROMPT.md is read without running
  anything) but add "the binary prints the same glossary: `strk help refs`" so
  the two cannot silently diverge — and add the divergence to the golden-content
  test at `internal/scaffold/content_test.go`.
- The reason-flag rule (`--why` vs `--note`) is stated once in §Verbs.
- `.claude/rules/selftracked.md`, `.claude/skills/selftracked/SKILL.md` and
  `AGENTS.md` (and their four `internal/scaffold/templates/` originals and four
  goldens) inherit the `--reason`/`--resolution` rename from section 4.

### 6.4 `docs/v0-test-design.md`

There **is** an existing help family, and it is three rows inside TC-DISP:
`TC-DISP-18` (`:3574` — `create -h` → usage on stdout, exit 0, no JSON error),
`TC-DISP-19` (`:3575` — `epic pause --help`), `TC-DISP-20` (`:3576` — the
`criteria met -h` ordering probe). The family header is
`### 6.1 TC-DISP — the six shape rules` at `:3543`; the highest id in the
document today is `TC-DISP-52` (`grep -o 'TC-DISP-[0-9]*' | sort -n | tail`,
run this session).

Recommend a **new family, `TC-HELP`**, rather than extending TC-DISP: TC-DISP
is scoped to the dispatcher's six *shape* rules, and the help surface is a
content contract. The three existing rows stay where they are; the new family
cross-references them. Proposed rows:

| id | what it pins |
|---|---|
| TC-HELP-01 | `strk --help`, `-h`, `help`, and bare `strk` produce **byte-identical** stdout, exit 0, empty stderr |
| TC-HELP-02 | the root page names every registered (verb, sub) exactly once — a registry walk in both directions, so a verb added without a help line fails |
| TC-HELP-03 | every sub declares `Short`, `Group`, `Args` (len == Arity) and ≥1 `Example`; registration of one that does not is `ErrRegistration` |
| TC-HELP-04 | the `W` gutter equals `Writes != ""` for every sub, and `criteria check` and `state` are both marked |
| TC-HELP-05 | `strk help <verb> <sub>` and `strk <verb> <sub> --help` are byte-identical for every registered pair (a registry walk) |
| TC-HELP-06 | every sub's page prints every flag its FlagSet declares, `--json` included — a `VisitAll` walk against the rendered text |
| TC-HELP-07 | determinism: identical bytes under `TERM=dumb`, `COLUMNS=40`, `NO_COLOR=1`, piped and on a pty; no byte in `[0x1b]` anywhere |
| TC-HELP-08 | `strk help refs` prints, exit 0, and defines every placeholder token that appears in any registered `Usage` string — a parse of the usage strings against the glossary, both directions |
| TC-HELP-09 | `strk --version`, `-V`, `version` → the build identity, exit 0, stdout; `--version --json` → one JSON document |
| TC-HELP-10 | `strk epic help` and `strk help epic` both print the epic subverb index, exit 0 (F2's second half) |
| TC-HELP-11 | hints: every dispatcher refusal carries a `hint`; every hint is ≤120 bytes and is either `strk …` or a bare filename; no hint echoes an argv token |
| TC-HELP-12 | the root page's summary for every verb equals the §6.2 table's `Summary` cell — a doc-vs-binary agreement test, the same shape as the existing signature agreement |

---

## 7. Effort and ordering

### 7.1 By file

| File | Change | Size |
|---|---|---|
| `internal/cli/cli.go:33-58` | 6 new `Sub` fields, 2 new types (`ArgDoc`, `Example`), a `Group` enum | ~45 lines |
| `internal/cli/cli.go:100-118` | `checkSubs` validates the four required fields and `len(Args)==Arity` | ~20 lines |
| `internal/cli/cli.go:184-205`, `:231-244` | `hint` on the JSON shape, `CodedError`, `emitError`, `Usage()` | ~20 lines |
| `internal/cli/help.go` (new) | the root renderer, the sub renderer, the glossary literal | ~250 lines, ~80 of them the glossary text |
| `internal/cli/dispatch.go:58-62`, `:249-262`, `:266-286` | `help`/`version` tokens, bare-invocation branch, print-site calls | ~50 lines |
| `internal/cli/exitmap.go` | unchanged | 0 |
| `internal/version/version.go:9` | `String()` drops the hard-coded product name | 2 lines |
| `cmd/selftracked/main.go` | unchanged (no new registration) | 0 |
| `internal/verb/*.go` (10 files) + `dump/load/verify/scaffold verb.go` (4) | `Short`, `Group`, `Writes`, `Args`, `Example` on ~50 subs; polish 3 terse flag strings (`worklog.go:29-31`); `--commits RANGE` metavar | **the bulk — ~350 lines of literal text across 14 files** |
| `internal/verb/stories.go:62,:70` + 3 more code files | the `--why` rename | ~10 lines |
| templates + goldens (8 files) | rename + PROMPT §Verbs edits | ~30 lines |
| repo docs (`PROMPT.md`, `AGENTS.md`, `.claude/*`) | rename + §Verbs edits | ~30 lines |
| `docs/v0-spec.md:2289`, `:2565-2591` | 6 bullets + 2 table columns × 25 rows | ~120 lines |
| `docs/v0-test-design.md` | the TC-HELP family, 12 rows | ~40 lines |
| tests (`internal/cli/testdata/*.txtar` ×4, `test/e2e/…` ×1, 5 Go test files) | rename fallout + the 12 new cases | ~250 lines |

### 7.2 Ordering — three stories, not one

- **S-A — the help mechanism.** The amendment (6.1–6.4), then `cli.go`,
  `help.go`, `dispatch.go`, `version.go`, the glossary, `--version`, and
  TC-HELP-01/03/05/07/09/10. Registration validation is added **last inside
  this story**, or the tree stops compiling until S-B is done — or, better, it
  is added first with the required fields defaulted to a placeholder that
  TC-HELP-02 rejects, so S-B has a red test to close.
- **S-B — the catalogue copy.** `Short`/`Group`/`Writes`/`Args`/`Example` for
  all ~50 subs, the flag-string polish, `--commits RANGE`, the §6.2 table's two
  new columns, PROMPT.md's §Verbs, and TC-HELP-02/04/06/08/12. Purely additive,
  mechanical, and the largest by volume. **Not mergeable with S-A**: S-A is
  design work in one package, S-B is 14 files of prose, and pairing them makes
  one unreviewable diff.
- **S-C — the flag rename (F6).** Its own amendment
  (`one-name-for-one-role-at-a-flag-door`), 36 files less the three that must
  not move (§4.4). Independent of A and B; it is the one change that alters an
  existing invocation, so it should be judged on its own and not ride in on a
  help story.

The `hint` field (section 5) can sit in S-A or become S-D. **Recommend S-A**:
it is ~20 lines and it shares the amendment, and splitting a 20-line change
into a fourth story costs more governance than it saves.

---

## Decisions for the owner

**D1 — Does the error shape gain a `hint` key?**
It is the only change here that alters a contract an existing consumer parses:
§6.1 currently fixes `{"error":{"code","message"}}` (`docs/v0-spec.md:2293`),
and the field would be added `omitempty`. Against: it widens the one shape the
spec calls universal. For: an agent's most common failure is a malformed
invocation, and today the refusal tells it what the 28 verbs are but not what to
type; the hint is bounded to ≤120 bytes of one `strk …` command, so it cannot
grow into free prose.
**Recommendation: yes, with the bound written into §6.1 as a rule, not a style
note.** The `omitempty` makes it additive for every current parser.

**D2 — Does bare `strk` (no arguments) print help instead of refusing?**
Today it is exit 2 with `a verb is required` (`internal/cli/dispatch.go:250-252`),
and that refusal is pinned by the existing dispatcher contract. Changing it
means a caller that relied on a non-zero exit for an empty argv now gets 0.
Against: it is a behaviour change with a test to rewrite. For: it is what every
CLI an agent has trained on does, and an argument-less call cannot mutate
anything, so answering it with a page permits nothing.
**Recommendation: yes.** The refusal survives nowhere useful — an agent that
typed nothing wanted the page.

**D3 — `link archive|unarchive`: help-only fix now, or the structural fix?**
The structural fix needs the registry to allow one unnamed default sub beside
named ones (`internal/cli/cli.go:103-108` forbids it today) plus a §6.2
amendment to the per-pair arity rule, or a breaking rename of the base form to
`link add`. The help-only fix prints three synopses on one page and states
which flags belong to which form.
**Recommendation: help-only now; file the structural change as a parked task.**
The harm F7 names is that an agent cannot tell the forms apart from the help
text — which the page fixes — and the dispatch itself is correct and
invariant-backed (INV-187).

**D4 — Is the `--reason`/`--resolution` → `--why` rename its own story?**
36 files, of which 3 must not be touched (§4.4). It is the only item in this
design that changes an invocation that works today, and the owner's 2026-09-03
ruling already removes the backward-compatibility question.
**Recommendation: its own amendment and its own story (S-C), landing after S-A
and S-B.** Riding it in on a help story would put a grammar change inside a
diff nobody is reading for grammar changes.

**D5 — `--note` folded into `--why`, or kept distinct?**
The four-name finding (F6) can be read as four names for one role or as four
names for two roles. The declarations say two roles: `--why` is required and
explains a transition; `--note` is optional and is a stored field
(`internal/verb/tasks.go:931`, `internal/verb/dict.go:194`,
`internal/verb/relations.go:38`).
**Recommendation: keep them distinct and state the rule once in the glossary.**
Folding `--note` in would make `create --why` mean "store this text on the row",
which is not what `--why` means anywhere else.
