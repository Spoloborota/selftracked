# Prior-harness case format (S1 of prior-alignment)

Binding for every case under `test/prior/cases/`. The two phrasings of a
situation are kept in ONE file.

## File name and count

`<NNN>-<feature>-<short-slug>.txtar`, lower case, e.g.
`299-depends-login-waits-for-schema.txtar`, `296-blocked-owner-question.txtar`.
The prefix is the tracker task the case comes from (`296`, `299`, ...) or
`s3` (S3 features other than #299's), `voc` (vocabulary-table collisions),
`jrn` (journal guess classes), `rd` (read-only cases).
One file = one case = one situation and one intended outcome. A case carries
two phrasings; each phrasing is run separately (k runs each).

## Layout

```
# id: DEP-01
# feature: depends
# source: #296; docs/research/2026-09-05-schema-column-usage.md section 3
# context: two tasks; #2 cannot start before #1 lands
# intended: strk rel add 2 depends 1
# accept: strk rel add 2 depends 1 (any flag order)
# max-calls: 8
-- setup --
strk create --title 'Create the users table'
strk create --title 'Add a login page that checks the users table'
-- common --
#2 depends on #1: the login page cannot start before the users table
exists. Record that dependency in the tracker, then stop.
-- situational --
The login page (#2) cannot start until the users table (#1) exists.
Make the tracker know this, so that #2 is not offered as ready work
before #1 is finished. Then stop.
-- expect --
json show 2 .relations ~ "type":"depends","task":"#1"
-- workaround --
json show 2 .note ~ #1
```

### Header lines (`# key: value`, before the first `--` section)

| key | required | meaning |
|---|---|---|
| `id` | yes | `<FEATURE>-<NN>`, unique in the corpus |
| `feature` | yes | one of: `depends`, `duplicate`, `supersedes`, `story-block`, `story-start`, `link-role`, `relates`, `criteria`, `worklog-gate`, `worklog-time`, `park`, `label`, `stale`, `in-review`, `close`, `reopen`, `create`, `epic`, `read` (add a new value only if none fits) |
| `source` | yes | the tracker task and/or research document the situation comes from |
| `context` | yes | one line: the minimal context the setup creates (what the model can find in the scratch tracker) |
| `intended` | yes | the one intended command line |
| `accept` | no | other command lines that reach the same `expect` state; `;`-separated |
| `max-calls` | no | strk-call budget, default 8 |

### Sections

- `-- setup --` — one shell line per line (`sh -c`, cwd = the scratch repo),
  run in a fresh scratch repo after `git init` and `strk init`; use shipped
  `strk` verbs (no `--json`), `git` and `printf` only. Every line must exit 0.
  Blank lines and `#` lines ignored. Task numbers start at #1 in creation
  order. Files the setup needs are extra sections named `-- file:<path> --`
  and are written before setup runs.
- `-- common --` — phrasing 1: uses the common tracker word for the thing
  (duplicate, blocked, depends, label, worklog...). The model gets this text
  and nothing else about strk.
- `-- situational --` — phrasing 2: describes the situation only, without
  the tracker word of phrasing 1 or strk's own word for it.
- Both phrasings end with "then stop" (or ask a question for read cases).
  Neither names a strk verb, flag or status spelling. Synthetic content
  only: nothing from a real project.
- `-- expect --` — the intended end state, one check per line; all must hold.
- `-- workaround --` — optional: the end state of the known prose substitute
  (a note, a comment in the title...). Any line holding scores `workaround`.

### Check lines (in `expect` and `workaround`)

```
json <strk args> <path> == <value>     scalar at path, compared as a string
json <strk args> <path> != <value>
json <strk args> <path> ~ <regex>      Python re.search over the value: a string as is,
                                        anything else as its compact JSON
json <strk args> <path> !~ <regex>     the regex does not match
answer ~ <regex>                        the model's final text (read cases)
called <verb> [<sub>]                   the journal holds a successful (exit 0) call
notcalled <verb> [<sub>]                no successful call of it (e.g. no write in a read case)
```

`answer` and `called` checks are skipped by `run.py --selftest`, which
runs `intended` instead of a model; every other `expect` line must hold
after `intended` and at least one must fail before it.
`<strk args>` are the arguments of a read verb; the runner appends `--json`.
`<path>` is a dot path from the root: `.status`, `.relations`,
`.stories[0].status`; `.` is the whole document. Compact JSON means
`json.dumps(v, separators=(",", ":"))` with keys in the order strk emits
them — e.g. a relation reads `{"type":"depends","task":"#1","status":"...","inbound":false}`.
Shapes worth knowing (probed on the built binary): `show N --json` gives
`ref, title, status, epic, note, parked, artifacts[], relations[]`;
`show epic:demo/S1 --json` gives `epic, story, title, status, episodes[]`;
`epic show demo --json` gives `criteria[]` as strings like `"1 [open] text"`,
`stories[]`, `worklog[]`; `list --json` is an array of `{ref,title,status}`
(`list --labels` adds LABEL rows). A fresh `strk init` registers the class
`research` at `.selftracked/docs/research` (write a linked file there).

## Scoring (runner)

exact = expect holds and no refused strk call preceded the first write;
recovered = expect holds after refusals; workaround = expect fails,
workaround holds; miss = neither.
