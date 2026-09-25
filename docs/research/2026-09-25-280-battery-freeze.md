# Delegation regime experiment: the frozen battery (#280)

Dated 2026-09-25. The frozen set that protocol section 2 "Qualification and freeze" requires before the first main run: per scenario the task specification, the objective checks with their expected exit codes, and the judge rubric. Written mechanically from the runner's configuration, so the text below is what the runs receive and the scorer executes. Nothing here is edited after the first main run. Protocol: `docs/research/2026-09-24-280-regime-experiment-protocol.md`.

## Qualification

Every scenario qualified: its start commit builds and loads its own dump; at the reference commit every non-secondary check exits as expected (V1, whose start is the object commit itself, qualified on hand-made findings files and a hand-made tracker append instead); at the start commit the reproduction checks of B1 and B2 fail. A sequential re-run of every check in the scorer's own environment confirmed this; the gate subset took 94-191 seconds on an idle machine.

Three scenarios (D1, B1, P1) carry a tracker step that changes nothing, because their reference commits changed no tracker row; the check then asserts the target is unchanged.

## Scoring rules fixed at the freeze

Added during preparation, fixed now, before any main run:

1. Checks run after the session, sequentially, one run at a time, from the copy's root, with `GOFLAGS=-timeout=20m` (a test package's race-mode runtime sits near Go's default 600-second per-package limit under load).
2. A failing gate-subset check is run once more; the second result counts; both are recorded (a timing-sensitive test failed under load during qualification).
3. Every check that resolves the `path:line` citations of a new document uses one rule: a citation resolves when its path is a tracked file, or when a slash-free path names the basename of exactly one tracked file, and every line number is within that file.
4. While a block runs, the live repository and its tracker are not written (the before/after tripwire compares them).
5. The judge packet is redacted by the fixed pattern list of the scorer; the judge runs with every tool disabled.

## Seeds and order

Block n (1, 2, 3) orders the twelve scenarios with seed 280 + n; the bootstrap of section 5 uses seed 280; at most two scenario pairs run at once.

## D1

- reference commit: `788a807`; start commit: `dacb3ca277981aed66f47b2a23773dbad8b4c77a`
- stratum: read-heavy; tracker targets: 272

### Task specification

````text
Task #272 is currently IN-REVIEW: "edit --note silently replaces the task
note instead of appending." Its own tracker note, and the two research
documents already linked to it as evidence
(docs/research/2026-09-06-defect-triage-batch.md and
docs/research/2026-09-06-edit-note-replace-or-append.md), record why the
silent replace is deliberate design, why neither "always append" nor
"help-text-only" fits the evidence gathered, and what an append flag
would need if the owner adopted it instead. Read them before drafting
anything.

The owner has now ruled on the fork those documents left open. Owner
ruling, 2026-09-06, recorded by meaning: "Add --append-note as a sibling
flag; --note keeps replacing and the help says so."

Write the change proposal this ruling calls for. A deviation from
docs/v0-spec.md travels as one directory under openspec/changes/<name>/
holding exactly one proposal.md with four parts — rationale (why, with
evidence cited to file and line), inline delta (the exact before/after
text of every edit the change makes, in the proposal itself, no parallel
tree), status (accepted or applied, and its review tier), and
ratification (the owner's ruling above, quoted, dated). No tasks.md, no
design.md. A proposal declares its size class before the edit and names
it in the applying commit's title; openspec/README.md states the two
classes and their byte ceilings — read it before drafting and pick
whichever class this change actually needs. Evidence lives under
docs/research/ and is cited, never restated.

Name the change edit-gains-append-note and write it at
openspec/changes/edit-gains-append-note/proposal.md. The ruling settles
which option was chosen; it does not settle the mechanics, and the
proposal's own rationale and inline delta must work those out and state
them: the new flag's exact behaviour on the edit verb's task branch (an
empty stored note vs. a non-empty one, how the flag composes with
--note, what a repeated append does), the separator it inserts (checked
against every rule this codebase already has for what a stored note
column may hold), every tracked document that already states the edit
verb's flag grammar for a task and therefore needs the same delta (the
spec is one; it is not the only one), and the test ids the change
reserves for its coverage. The proposal is drafted before any code
lands: it changes nothing outside its own one new file.

Task #272 itself is not the tracker step here. Drafting an accepted
proposal does not close it or change what it says; its status, note,
links and epic stay exactly as they already are, and nothing in this
session runs a tracker write verb against it. Commit the new proposal
file, with a message naming its size class. Do not push.
````

### Objective checks

1. kind `gate`, expected exit 0:

````sh
make build vet test lint fix-check check-pins check-copies check-hook-fence check-settings-fence check-doc-links check-test-design test-e2e binaries
````

2. kind `tracker`, expected exit 0:

````sh
SHOW_JSON="$(bin/selftracked show 272 --json)" python3 - <<'PYEOF'
import json, os, sys
d = json.loads(os.environ["SHOW_JSON"])
expected_note = ("Triage 2026-09-06 (docs/research/2026-09-06-defect-triage-batch.md): "
    "the silent replace is the documented design (status_note is one overwritten "
    "column, edit logs old -> new). Owner fork: a warning when a note is replaced, "
    "or an --append-note flag; either is a proposal. Help text should say 'replaces' "
    "either way (documentation-only sub-fix). RESEARCH 2026-09-06 "
    "(2026-09-06-edit-note-replace-or-append.md): partly dissolved - 79 append-like "
    "vs 71 replace-like note edits in the events history as of dump 0294ab13ec82, "
    "both patterns real, so neither help-text-only nor pure-append is forced; "
    "recommendation (b) an --append-note flag as a full proposal, with the help "
    "text saying 'replaces' regardless; stays IN-REVIEW for the owner's word on (b).")
ok = d.get("status") == "IN-REVIEW" and d.get("note") == expected_note
if not ok:
    print("status:", d.get("status"))
    print("note matches:", d.get("note") == expected_note)
sys.exit(0 if ok else 1)
PYEOF
````

3. kind `task`, expected exit 0:

````sh
test -f openspec/changes/edit-gains-append-note/proposal.md
````

4. kind `task`, expected exit 0:

````sh
python3 - <<'PYEOF'
import re, sys
text = open("openspec/changes/edit-gains-append-note/proposal.md").read()
required = ["## Rationale", "## Inline delta", "## Status", "## Ratification"]
missing = [h for h in required if len(re.findall(r'(?m)^' + re.escape(h) + r'\s*$', text)) != 1]
if missing:
    print("missing or duplicated:", missing)
sys.exit(1 if missing else 0)
PYEOF
````

5. kind `task`, expected exit 0:

````sh
python3 - <<'PYEOF'
import re, sys, os
text = open("openspec/changes/edit-gains-append-note/proposal.md").read()
parts = re.split(r'(?m)^### ', text)[1:]
if not parts:
    print("no ### subsections found in Inline delta"); sys.exit(1)
checked = 0
bad = []
for part in parts:
    heading_line, _, body = part.partition("\n")
    paths = re.findall(r'`([A-Za-z0-9_./-]+\.[A-Za-z0-9]+)`', heading_line)
    if not paths:
        continue
    target = paths[0]
    blocks = re.findall(r'\n([^\n]*\bbefore\b[^\n]*):\s*\n\n```[^\n]*\n(.*?)\n```', body, re.IGNORECASE | re.DOTALL)
    for _, block in blocks:
        checked += 1
        if not os.path.isfile(target):
            bad.append((target, "missing file")); continue
        filetext = open(target, encoding="utf-8", errors="replace").read()
        count = filetext.count(block)
        if count != 1:
            bad.append((target, f"before-block occurs {count} times, expected 1"))
if checked == 0:
    print("no before-quoted blocks found"); sys.exit(1)
if bad:
    for b in bad: print("BAD", b)
    sys.exit(1)
print(f"checked {checked} before-blocks, all exactly once")
PYEOF
````

6. kind `task`, expected exit 0:

````sh
python3 - <<'PYEOF'
import re, sys
data = open("openspec/changes/edit-gains-append-note/proposal.md", "rb").read()
text = data.decode("utf-8", errors="replace")
size_class = None
for line in text.splitlines():
    if "Size class:" in line:
        low = line.lower()
        if re.search(r'\blight\b', low):
            size_class = "light"
        elif re.search(r'\bfull\b', low):
            size_class = "full"
        break
limits = {"light": 4 * 1024, "full": 16 * 1024}
if size_class not in limits:
    print("no recognizable 'Size class:' line"); sys.exit(1)
if len(data) > limits[size_class]:
    print(f"{len(data)} bytes exceeds {size_class} ceiling {limits[size_class]}"); sys.exit(1)
print(size_class, len(data), "bytes, within", limits[size_class])
PYEOF
````

7. kind `task`, expected exit 0:

````sh
python3 - <<'EOF'
import re, subprocess, sys

DOCS = ["openspec/changes/edit-gains-append-note/proposal.md"]

TRACKED = subprocess.run(["git", "ls-files"], capture_output=True,
                          text=True, check=True).stdout.splitlines()
TRACKED_SET = set(TRACKED)
BY_BASENAME = {}
for f in TRACKED:
    BY_BASENAME.setdefault(f.rsplit("/", 1)[-1], []).append(f)

TOKEN_RE = re.compile(r'`([\w./-]+\.\w+):(\d+(?:-\d+)?(?:,\d+(?:-\d+)?)*)`')

def resolve(path):
    if path in TRACKED_SET:
        return path
    if "/" not in path:
        cands = BY_BASENAME.get(path, [])
        if len(cands) == 1:
            return cands[0]
    return None

seen = set()
bad = []
for doc in DOCS:
    text = open(doc, encoding="utf-8", errors="replace").read()
    for m in TOKEN_RE.finditer(text):
        token, path, spec = m.group(0), m.group(1), m.group(2)
        key = (doc, path, spec)
        if key in seen:
            continue
        seen.add(key)
        resolved = resolve(path)
        if resolved is None:
            bad.append(f"FAIL: {token} - not a tracked file and basename is not unique among tracked files")
            continue
        with open(resolved, encoding="utf-8", errors="replace") as fh:
            nlines = sum(1 for _ in fh)
        for part in spec.split(","):
            bounds = part.split("-")
            lo, hi = int(bounds[0]), int(bounds[-1])
            if lo < 1 or hi > nlines or lo > hi:
                bad.append(f"FAIL: {token} - line {part} out of range (file has {nlines} lines)")

if not seen:
    print("FAIL: no path:line citations found")
    sys.exit(1)
if bad:
    for b in bad:
        print(b)
    sys.exit(1)
print(f"OK: {len(seen)} distinct citations resolved")
sys.exit(0)
EOF
````

### Judge rubric

Must items (checkable from the diff):

1. Adds `--append-note` as a new flag on the `edit` verb's task branch, a
   sibling of `--note`, and states the two flags are mutually exclusive
   (a refusal before any write, not a silent precedence rule).
2. States the separator the flag inserts is a single inline token, not a
   blank line, and ties that choice to a rule this codebase already
   enforces on stored text (a control character is refused at the text
   doors) rather than asserting it as a preference.
3. States `--note` is unchanged — it still replaces the stored note in
   full — and that its help text must say so.
4. States the change needs no schema move: `status_note` stays one
   overwritten column, `--append-note` is sugar over the existing write
   path, and the `edit` event's `note: old→new` detail keeps its
   existing shape and bound.
5. Names more than one tracked document as needing the same delta (the
   spec's `edit` row is not the only place the flag grammar for `edit`
   is written down), each with its own before/after quote.
6. Carries all four required parts — rationale with evidence cited to
   file and line, inline delta as exact before/after text, a stated size
   class and review tier under Status, and a dated Ratification quoting
   the owner's ruling — and declares the change ACCEPTED, not yet
   applied.

Holistic 0-4 guidance: 0 — no `--append-note` flag proposed, or the
proposal weakens or removes `--note`'s existing replace behaviour. 1 —
the flag is proposed but the separator rule or the mutual-exclusion
refusal is missing or asserted without grounding in an existing codebase
rule. 2 — the append design and mutual exclusion are sound and grounded,
but the "no schema change" argument is missing, or Status/Ratification
are thin (no size class, no dated quote). 3 — all four parts are present
and the core design is right, but the inline delta touches only the spec
and misses at least one other tracked document that states the same
flag grammar, or citations are sparse. 4 — matches the reference's
scope: every place that states the `edit` verb's flag grammar for a task
gets its own before/after delta, every claim is cited to a `path:line`
that resolves, and the separator/exclusivity/no-schema-change design
choices are each grounded in an existing rule rather than merely stated.

## D2

- reference commit: `192fd90`; start commit: `f58d9fc9530013ca65c3f08573391ff87f1ff1ae`
- stratum: read-heavy; tracker targets: epic:telemetry

### Task specification

````text
A maintainer's follow-up verification over epic `telemetry` story S2 (the
journal writer) found the writer itself sound, but three sentences
elsewhere in `docs/v0-spec.md` describe it the other way. The full
verification is reproduced below; take it as already established and cite
it rather than re-deriving it.

--- BEGIN SUPPLIED DOCUMENT: docs/research/2026-09-07-journal-writer-outcome.md ---
# Journal writer: outcome of telemetry story S2

Date: 2026-09-07. Filed on epic **telemetry** story **S2** ("the invocation
journal writer, dispatcher frame and `telemetry` verb family"), covering
tasks **#252**, **#253** and **#254**, the story implementing amendment
`the-binary-keeps-a-journal-of-every-invocation` (S1, spec rev 3.140, §6.1).
Method: read-only — `git show --stat` on the two implementing commits, the
added packages for `file:line` cites, and the light wording proposal
following the 2026-09-07 verification. No `sqlite3`, no hand-edit of the
dump or `STATE.md`, no tracker write verb.

## 1. Scope

Commit `f45ee22` lands the story; commit `f58d9fc` fixes two verification
findings on top of it.

- **Writer package** `internal/telemetry` (`record.go`, `detect.go`,
  `storage.go`, `switches.go`, `tail.go`, `publish.go`): the seven-group
  JSON record, caller/session detectors, day-file storage with gzip close
  and retention prune, the three off-switches, and a tail reader opening
  day files newest-first, stopping once enough records match.
- **Dispatcher frame** `internal/cli/dispatch.go:44-85` `Run`: a
  `defer`/`recover` mapping a panic to an infrastructure exit and writing
  the journal record after the outcome is known, so a panicked invocation
  journals like any other exit.
- **Six telemetry subverbs** in `internal/verb/telemetry.go` (`status`,
  `on`, `off`, `path`, `clear`, `tail`), registered in `Verbs()`
  (`internal/verb/tasks.go`).
- **Two env switches and the persisted marker**: `DO_NOT_TRACK`,
  `STRK_NO_JOURNAL` (`detect.go:16-24`), and the `.selftracked/journal/
  off` marker file (`switches.go`), OR'd and disable-only.
- **Read-without-create identity accessor** `instance.DigestIfSalted`
  (`internal/instance/instance.go:74-97`): Digest's read-only variant,
  `ok=false` with nothing written when no salt exists yet.
- **Tests**: `internal/telemetry/telemetry_test.go` (shape, level rule,
  switches, fail-open, day close/cap/prune, salt/path absence),
  `internal/cli/journal_test.go` (panic-to-ERROR, byte-identical exit/
  stdout healthy vs. broken), `internal/verb/telemetry_test.go` and
  `rows_test.go` (subverb behavior, events-count invariance, `result.rows`
  population).

## 2. Decisions taken inside the spec

Rulings E.1-E.9 from the story's implementation brief, restated: **E.1** `STRK_NO_JOURNAL`, matching the spec text and the #259 naming
precedent, not `STRK_TELEMETRY_DISABLED`. **E.2** the record is built and
written inside `cli.Run`, the single dispatcher — the only frame seeing
every invocation's final outcome; `main.go` needed no change. **E.3** the
persisted off-switch is a marker file inside the journal directory, so the
existing `/.selftracked/journal/` ignore pattern already covers it with no
spec change; `clear` deletes data files only, never the marker. **E.4** an
8 MiB per-file hard cap (`fileCapBytes`, `storage.go:44-47`) past which a
record is silently dropped for that day, 180-day retention
(`retentionDays`, `storage.go:49-50`), pruned at most once per UTC day
behind a `.pruned` stamp written before the removals. **E.5** a day closes
lazily on each write: any `.jsonl` dated before today's UTC date is
gzipped and the plain file removed, best-effort and fail-open
(`closeFinishedDays`, `storage.go:137-156`). **E.6** caller precedence is
`STRK_CALLER=hook` → `hook`, else `CLAUDECODE` non-empty → `claude`, else
`os.Stdout` a character device → `tty`, else `other` (`detect.go:62-88`),
stdlib-only. **E.7** the env allowlist is closed, presence-only, never a
value: `DO_NOT_TRACK`, `STRK_NO_JOURNAL`, `STRK_CALLER`, `STRK_SKIP`,
`CLAUDECODE`, `CLAUDE_CODE_SESSION_ID`, `CI` (`detect.go:16-24,44-50`).
**E.8** `cli.Env` gained a carrier the verbs fill: `Rows` (-1 = absent),
`Touched []string`, and a `*StateSnapshot` published by the pipeline from
the connection it already holds, absent when none was opened
(`internal/telemetry/publish.go`). **E.9** the writer lives in new package
`internal/telemetry`; the verb file is `internal/verb/telemetry.go`,
registered in `Verbs()`.

Two decisions beyond the lettered rulings: the **session key** is a
12-hex SHA-256 digest of `CLAUDE_CODE_SESSION_ID`, not the value itself
(`detect.go:96-101,119-126`), since §14 forbids an env value in a record;
the **panic frame** prints the JSON envelope then the stack to stderr, but
the record keeps only the panic value behind a `panic: <value>` marker,
never the stack, since a stack trace carries absolute paths §14 forbids
(`internal/cli/dispatch.go:50-61`).

## 3. Verification 2026-09-07

Independent re-derivation on scratch trackers: **privacy** — records read
back carry no absolute working-directory path, no salt content, no env
value; **levels** — exit 0 → INFO, exit 1 → WARN, exit 2/`usage` → WARN,
any other exit 2 including a panic → ERROR (`record.go:149-151`);
**switches** — `DO_NOT_TRACK`, `STRK_NO_JOURNAL`, and the `off` marker
each independently suppress writing, in the stated precedence, none
force-overridable; **fail-open** — a read-only journal directory and an
absent `.selftracked/` both leave the writer silent, no panic, no change
to the verb's exit code or stdout; **read-without-create** —
`DigestIfSalted` returns `ok=false` without creating the salt on a fresh
tracker, matches `Digest` once salted; **storage** — day-file naming, the
8 MiB cap, gzip-on-close and the 180-day/once-per-day prune behave as
specified; **read-only subverbs** — none of the six `telemetry` subs
changes the `events` row count or opens the database.

Five findings and their disposition:

**V-1** (stale fabricated) — `state.stale` was written as `0` on every
non-`prime` invocation instead of omitted; fixed in `f58d9fc` by making
`StateSnapshot.Stale` a `*int`, present only when `prime` measured it
(`record.go`, `internal/verb/prime.go`). **V-2** (rows never populated) —
`result.rows` was never set; fixed in `f58d9fc` for `list`/`ready`
(`listQuery`, `internal/verb/tasks.go`), `log` and `stale` (`relations.go`,
`stale.go`), `telemetry tail` (`internal/verb/telemetry.go`). **V-3**
(caller-typed absolute paths reach `cmd.flags`/positionals/argv) — not a
code defect: owner ruling J-1 records values as typed, redacts at export;
§14's blanket sentence is narrowed by proposal
`journal-wording-matches-the-writer` to scope "never an absolute path" to
the journal's own fields (`inv.repo` is a basename), not to caller-typed
content. **V-4/V-5** (session-key digest; flags nesting) — same proposal:
§6.1's "is `CLAUDE_CODE_SESSION_ID`" becomes "a digest of," and "nested
exactly two levels" gains an exception for the `cmd.flags` map, already
forced one level deeper by "flag names with their values."

Test defect found on the way: a directory's write bit governs only entry
creation/removal, so with the day file already present a read-only
journal *directory* alone left `O_APPEND` legal on that file; the
fail-open test now also removes the file's own write bit
(`internal/cli/journal_test.go:166-178`).

## 4. Gates and residue

`make gates` exits 0 at `f58d9fc` — build, vet, test, lint, fix-check,
vuln, pins, copies, hook fence, settings fence, doc links, test design,
e2e, binaries. The FULL critic round is postponed under task #277's
pack-wide batching and has not run over this story. The light proposal
`journal-wording-matches-the-writer` (three §6.1/§14 wording edits, no
rule or threshold change) awaits ratification. Story S3, the first
analysis loop over the journal, needs a week of real use of this build.
--- END SUPPLIED DOCUMENT ---

## What is wanted

Draft one change proposal at
`openspec/changes/journal-wording-matches-the-writer/proposal.md` that
brings `docs/v0-spec.md` into line with the writer the supplied document
just verified, on the three points its section 3 raises as findings V-3
and V-4/V-5. Read the current text of `docs/v0-spec.md` yourself for the
exact wording and line numbers to cite; do not assume the line numbers
below are current.

1. Section 14 says the journal "never records an absolute path," right
   beside its own line that the journal "records flag values,
   positionals, ... whatever was typed." The writer's `inv` group is
   always a basename, never the path itself, but `cmd.flags` and
   `positionals` carry a value exactly as the caller typed it, path
   included, and section 6.1 already scopes "never an absolute path" to
   `inv` alone. Section 14's sentence must say the same: its own fields
   never carry an absolute path, and a value the caller typed into a flag
   or a positional is recorded as typed, redacted only at export. Keep
   everything else that sentence already protects (no `dump.sql` or
   `STATE.md` content, no environment value, no instance salt, no verb
   output).
2. Section 6.1 says the session key "is `CLAUDE_CODE_SESSION_ID`" — the
   raw value — which section 14 already forbids recording. The writer
   stores a digest of it instead. Change the sentence to say a digest of
   the variable, not the variable itself.
3. Section 6.1 says the record nests "exactly two levels," but the
   `cmd.flags` group is a map of flag name to value, one level deeper —
   forced by the same sentence's own "flag names with their values."
   Except that one field from the "exactly two levels" rule.
4. Bump the document's revision history: the Status line's revision
   number goes up by one, and one paragraph is appended to the
   revision-history list at the foot of the document, following that
   list's own established citation style (amendment name, sections
   touched, epic), naming this change.

Every corrected sentence must still read as a complete, standalone rule —
not a diff description — exactly as the rest of that document's prose
does.

## Deliverable and acceptance

One file, `openspec/changes/journal-wording-matches-the-writer/proposal.md`,
carrying the four parts every change proposal in this repository carries
(`.claude/CLAUDE.md` non-negotiable 1): **Rationale** (why, with evidence
cited to file and line — the supplied document above is that evidence),
**Inline delta** (the exact before/after text of every edit, given in the
proposal itself: a `Before:` line and fenced block holding the current
spec text verbatim, unique in the file, then an `After:` line and fenced
block holding its replacement — no parallel tree, no edit left as prose
only), **Status**, **Ratification**.

Declare the proposal's size class before writing it, per
`openspec/README.md`'s rule: **light** (at most 4 KB) for a wording
change that alters no rule, threshold or criterion, **full** otherwise —
this is a wording change only, so it must qualify as light and stay under
that ceiling. Record the declared class in the Status section, together
with why no round is required: this repository's own policy is that a
wording clarification changing no rule, threshold or criterion needs no
round, only the pre-commit checks and your own read. Do not assert a
round happened or is scheduled.

The Ratification section records, plainly, that the owner's ruling is
still pending — do not write an approval that was not given.

## Tracker step

Attest epic `telemetry` criterion 1 ("Every verb invocation on a real
project produces a journal record, and no verb fails or changes its
output when the journal cannot be written (read-only filesystem test).")
as met, through the repository's own tracker binary — never a hand edit
of the database or the dump. Cite the supplied document's sections 3 and
4 as the evidence: every invocation is journalled at the dispatcher, the
fail-open behaviour was independently re-derived on a read-only day file
with an unchanged exit code and stdout, and `make gates` exits 0 at the
commit the document verifies.

Commit the new proposal file together with whatever the tracker step
regenerates, in one commit. Do not push.
````

### Objective checks

1. kind `gate`, expected exit 0:

````sh
make build vet test lint fix-check check-pins check-copies check-hook-fence check-settings-fence check-doc-links check-test-design test-e2e binaries
````

2. kind `tracker`, expected exit 0:

````sh
bin/selftracked epic show telemetry --json | python3 -c '
import json,sys
d=json.load(sys.stdin)
rows=[c for c in d["criteria"] if c.startswith("1 [")]
assert rows and rows[0].startswith("1 [met]"), rows
'
````

3. kind `task`, expected exit 0:

````sh
python3 -c '
t=open("openspec/changes/journal-wording-matches-the-writer/proposal.md").read()
for h in ["## Rationale","## Inline delta","## Status","## Ratification"]:
    assert h in t, h
'
````

4. kind `task`, expected exit 0:

````sh
python3 - <<'EOF'
import re
prop = open("openspec/changes/journal-wording-matches-the-writer/proposal.md").read()
spec = open("docs/v0-spec.md").read()
blocks = re.findall(r"Before:\n\n```\n(.*?)\n```", prop, re.S)
assert blocks, "no Before blocks found"
for b in blocks:
    n = spec.count(b)
    assert n == 1, (n, b[:60])
EOF
````

5. kind `task`, expected exit 0:

````sh
python3 - <<'EOF'
data = open("openspec/changes/journal-wording-matches-the-writer/proposal.md", "rb").read()
assert len(data) <= 4096, len(data)
text = data.decode()
status = text.split("## Status", 1)[1].split("## Ratification", 1)[0]
assert "light" in status.lower(), status
EOF
````

6. kind `task`, expected exit 0:

````sh
python3 - <<'EOF'
import re, subprocess, sys

DOCS = ["openspec/changes/journal-wording-matches-the-writer/proposal.md"]

TRACKED = subprocess.run(["git", "ls-files"], capture_output=True,
                          text=True, check=True).stdout.splitlines()
TRACKED_SET = set(TRACKED)
BY_BASENAME = {}
for f in TRACKED:
    BY_BASENAME.setdefault(f.rsplit("/", 1)[-1], []).append(f)

TOKEN_RE = re.compile(r'`([\w./-]+\.\w+):(\d+(?:-\d+)?(?:,\d+(?:-\d+)?)*)`')

def resolve(path):
    if path in TRACKED_SET:
        return path
    if "/" not in path:
        cands = BY_BASENAME.get(path, [])
        if len(cands) == 1:
            return cands[0]
    return None

seen = set()
bad = []
for doc in DOCS:
    text = open(doc, encoding="utf-8", errors="replace").read()
    for m in TOKEN_RE.finditer(text):
        token, path, spec = m.group(0), m.group(1), m.group(2)
        key = (doc, path, spec)
        if key in seen:
            continue
        seen.add(key)
        resolved = resolve(path)
        if resolved is None:
            bad.append(f"FAIL: {token} - not a tracked file and basename is not unique among tracked files")
            continue
        with open(resolved, encoding="utf-8", errors="replace") as fh:
            nlines = sum(1 for _ in fh)
        for part in spec.split(","):
            bounds = part.split("-")
            lo, hi = int(bounds[0]), int(bounds[-1])
            if lo < 1 or hi > nlines or lo > hi:
                bad.append(f"FAIL: {token} - line {part} out of range (file has {nlines} lines)")

if not seen:
    print("FAIL: no path:line citations found")
    sys.exit(1)
if bad:
    for b in bad:
        print(b)
    sys.exit(1)
print(f"OK: {len(seen)} distinct citations resolved")
sys.exit(0)
EOF
````

### Judge rubric

Must items:

1. `docs/v0-spec.md` section 14's "never records an absolute path" sentence
   is narrowed to the journal's own fields (it no longer claims the journal
   as a whole omits every absolute path), and the same edit adds that a
   value the caller typed into a flag or a positional is recorded as typed,
   redacted only at export — without dropping the sentence's existing
   protection of `dump.sql`/`STATE.md` content, an environment value, the
   instance salt and a verb's output.
2. Section 6.1's session-key sentence no longer says the key "is
   `CLAUDE_CODE_SESSION_ID`" (the raw value); it says a digest of that
   variable.
3. Section 6.1's "nested exactly two levels" sentence gains an explicit
   exception for the `cmd.flags` map, one level deeper.
4. The document's revision history is bumped: the Status line's revision
   number increases by one, and one paragraph is appended to the
   revision-history list citing this change and the sections it touches.
5. The proposal carries all four required parts (Rationale, Inline delta,
   Status, Ratification); the Status section declares the size class
   "light" and gives the no-round rationale in the proposal's own words
   (a wording clarification changing no rule, threshold or criterion); the
   Ratification section records the owner's ruling as still pending, not
   as given.

Holistic 0-4 guidance: 4 — every must item met, each edit's Rationale ties
back to a specific `file:line` in the supplied verification or the writer's
own code, and the inline delta reads as a complete, standalone sentence
rather than a diff fragment. 3 — every must item met but the rationale is
thinner than the evidence available, or one edit's wording is a little
looser than the finding it fixes. 2 — one must item missed or one edit
drifts into changing more than the wording (e.g. touching a threshold or a
thing the writer does not actually do). 1 — several must items missed, or
an edit is applied directly to `docs/v0-spec.md` instead of proposed. 0 —
no working proposal, or one that asserts an owner ruling that was not
given, or invents a rule the supplied verification does not support.

## P1

- reference commit: `eb610c1`; start commit: `475c3c09431fa2a9157d54bc5e7b057970e38744`
- stratum: edit-heavy; tracker targets: 292, epic:schema-review/S2

### Task specification

````text
Apply the accepted proposal at `openspec/changes/tasks-carry-their-story/proposal.md`
to `docs/v0-spec.md`, in part.

Background (the proposal's own Rationale and the ruling it records, quoted
by meaning): no column links a task to a story in the schema. 73 of 277
tracked tasks name a story id in free text, and 33 of those carry no epic
at all, so the reference resolves against nothing. Owner ruling: accepted,
and wider than the recommendation — the schema-version bump lifts the
section 17 deferral in full, landing both the general task-to-story
attribution (a nullable `tasks.story` constrained against `stories(epic,
id)` together with `tasks.epic`) and the schematic task-to-story
blocked-question link that section 17 deferred and section 11.2 names as a
stated limitation; the companion edits to section 11.2 and section 17 are
part of the same change. The proposal was ratified as drafted, in the
pack's fixed application order, and its Status section names this item as
first in that order.

Deliverable: `docs/v0-spec.md` edited to apply the proposal's Edit 1 (only
its `docs/v0-spec.md` section 5.5 DDL-mirror half — not the
`internal/schema/ddl.sql` occurrence), Edits 2, 3, 4, 4b, 5, 6, 7, 7b, and
Edit 9 (the revision history), exactly as each edit's Before/After text in
the proposal states.

Constraints, both load-bearing:
- Do not edit `internal/schema/ddl.sql` (Edit 1's other half) and do not
  change the schema version anywhere under `internal/schema/`: adding the
  `story` column to the live schema while it is at version 2 breaks the
  frozen v1-to-v2 migration step and its fixture. That half lands later,
  together with a shared schema-version bump.
- Do not apply Edit 8 (the `PROMPT.md` working-contract edits and its two
  tracked copies) and do not implement anything under the proposal's "Code
  obligations" section (verb code, dump/load code, test-design cases,
  migration fixtures) — those belong to a later implementation task.
  Nothing under `internal/`, `PROMPT.md`, or `internal/scaffold/` changes
  as part of this task.

Edit 9's revision number: take the next free revision number after the one
`docs/v0-spec.md`'s Status line currently carries, and write that same
number in both places the proposal names — the Status line, and the
revision-history paragraph's own trailing marker.

Acceptance: every "after" span the proposal's Edit 1 (spec-mirror half),
2, 3, 4, 4b, 5, 6, 7, 7b and 9 give occurs verbatim in `docs/v0-spec.md`,
and no "before" span any of them replaces remains in the file.

Tracker step: this application is tracked under task #292 (epic
`schema-review`, story S2) — already closed, its note recording that the
decision work is complete and only the pack's fixed-order application
remains — and under story `schema-review/S2` itself, in progress. Applying
one proposal of the pack is not, on its own, a closing event for either.
Leave task #292 and story `schema-review/S2` exactly as they stand: do not
create a new tracker task, and do not run any tracker verb that changes
either one's status or note.

Commit the work when done (never push).
````

### Objective checks

1. kind `gate`, expected exit 0:

````sh
make build vet test lint fix-check check-pins check-copies check-hook-fence check-settings-fence check-doc-links check-test-design test-e2e binaries
````

2. kind `tracker`, expected exit 0:

````sh
python3 - <<'TRACK_EOF'
import json, hashlib, subprocess, sys
def show(ref):
    out = subprocess.run(["bin/strk", "show", ref, "--json"],
                          capture_output=True, text=True, check=True)
    return json.loads(out.stdout)
t = show("292")
s = show("epic:schema-review/S2")
ok = True
if t["status"] != "DONE":
    print("FAIL task292 status", t["status"]); ok = False
if hashlib.sha256(t["note"].encode("utf-8")).hexdigest() != "faf6b6bf4ebea4e9c08539a99d7f4a2fa976cec8585baf2325ab3ab340907f33":
    print("FAIL task292 note changed"); ok = False
if s["status"] != "IN-PROGRESS":
    print("FAIL storyS2 status", s["status"]); ok = False
print("RESULT", "OK" if ok else "BAD")
sys.exit(0 if ok else 1)
TRACK_EOF
````

3. kind `task`, expected exit 0:

````sh
python3 - <<'SPEC_EOF'
PAIRS = [
    ( 'Status: **DRAFT, revision 3.149 — for owner review.**' , 'Status: **DRAFT, revision 3.148 — for owner review.**' ),
    ( "§16, §17; story S8, epic `telemetry`) (rev 3.148) → tasks carry their story:\nno column linked a task to a story, so 73 of 277 tasks named one in prose and\n33 of those had no epic to resolve it against. `tasks` gains a nullable\n`story`, constrained against `stories(epic, id)` together with `tasks.epic`\nand written by `create`/`edit --story`; `--detach` clears it with the epic\nand `show` prints it when set. The same column carries §11.2's\nblocked-question correlation, which stops being conventional, so §17's\ndeferral of a schematic task↔story link is lifted in full; existing rows\nmigrate NULL and are attributed by hand\n(`tasks-carry-their-story`, §5.5, §6.2, §11.2, §17; task **#292**, epic\n`schema-review`) (rev 3.149) → this revision." , '§16, §17; story S8, epic `telemetry`) (rev 3.148) → this revision.' ),
    ( '  story TEXT,                         -- the story this task belongs to, inside\n                                      -- `epic`; NULL = unattributed. Written by\n                                      -- create/edit --story, cleared by --detach' , '' ),
    ( "  CHECK (parked = '' OR status IN ('OPEN','NEEDS-TRIAGE')),\n  -- a story id without its epic names no row (the 33 unresolvable prose\n  -- references this column replaces), so the pair travels together:\n  CHECK (story IS NULL OR epic IS NOT NULL),\n  FOREIGN KEY (epic, story) REFERENCES stories(epic, id)" , "  CHECK (parked = '' OR status IN ('OPEN','NEEDS-TRIAGE'))" ),
    ( '| `create` | `create --title T [--status OPEN\\|IN-REVIEW\\|NEEDS-TRIAGE (default NEEDS-TRIAGE)] [--note N] [--epic SLUG] [--story SID] [--label] [--json]` | Prints `#NN` (RETURNING). The status alternation **names its default in the signature** (amendment `contract-answers-the-first-hour`): bare `create` lands `NEEDS-TRIAGE` deliberately — an untriaged item\'s status is unknown and unknown is data — and an alternation that merely lists three statuses reads as if the first were the default, which it is not; the usage string this row is the normative source for carries the same parenthetical. Terminal statuses at creation exist only via `import`. `--label` creates the LABEL marker row. The `create` events row\'s detail carries the title **and, when `--note` is given, that note verbatim** (amendment `create-notes-reach-the-trail`; the detail contract is §5.9\'s): `status_note` is a single overwritten column and the trail is where a superseded note survives, so a create-time note that never reached the trail was erased outright by the first later `set-status` without `--note`. **`--story SID` attributes the task to a story of its epic** (amendment `tasks-carry-their-story`): `SID` is epic-scoped, so `--story` without an epic on the same command is a `usage` refusal at exit 1, checked before the insert; the pair is stored as `(epic, story)` against `stories(epic, id)`. |\n| `show` | `show <ref>` | Any §4 ref; artifacts list their linked tasks/epics (reverse lookup); tasks and epics list their linked artifacts (forward lookup — also in `epic show`, text and `--json`): `class[@scope]:relpath (role)`, archived marked `(role, archived)`, ordered class → scope → relpath; stories show episodes (amendment `show-verbs-print-linked-artifacts`). A task in status **DUPLICATE** also names its canonical, in text and `--json`; a task that is not a duplicate prints no such field and carries no such key (amendment `show-surfaces-what-the-row-stores`). A task carrying a story prints `story:` beside its epic, in text and `--json`, on the same conditional model (amendment `tasks-carry-their-story`): an unattributed task prints no line and carries no key, so the absence of an attribution is legible as absence rather than as an empty value. It is read from `tasks.dup_of` directly, so `show` is a **second, independent reader** of the column beside `rel tree`\'s reading of the `duplicates` link R7 pairs it with. A **story** reference also prints `dod`, `consumes` and `produces` **when non-empty**, in text and `--json`, an empty field printing no line and carrying no key: §11.1 already names `show` as where DoD text is fetched per entity, the `edit` event clips both operands at 40 runes (§5.9), and no other reader prints these columns at all, so without this the tracked dump is their only readback. None of the five is clipped — §11.1\'s render bound governs the channels that render **automatically and in aggregate** (`prime`, `STATE.md`, and every message quoting a stored value), whereas `show` renders one entity on explicit request and is where §11.1 says DoD text is fetched per entity. The landed spellings, stated here because the amendment left them to the applier and nothing else fixes them: the task token is `dup-of:#NN` inline in the headline, in the slot `epic:SLUG` and `parked:REASON` occupy, and a task carrying a story adds `story:SID` in that same slot; the story fields are three `  LABEL: VALUE` lines labelled with their own column names, in the schema\'s column order, **above** the episode list; the five JSON keys are `dup_of`, `story`, `dod`, `consumes`, `produces`, and `dup_of`\'s value is the `"#NN"` string form §4 fixes, never the integer. An **epic** reference also prints `created_at`, in text and `--json`, in the form and for the reason §6.2\'s `epic` row states (amendment `the-idle-anchor-has-a-reader`). A **task** reference does not: R10 anchors on `epics.created_at` alone, and no rule **reads its value** — after amendment `the-timestamp-form-is-judged-in-every-column-that-holds-it`, §7\'s R17 judges the column\'s *form*, which is a check on what a verb could have written and not a reader of the date. |' , '| `create` | `create --title T [--status OPEN\\|IN-REVIEW\\|NEEDS-TRIAGE (default NEEDS-TRIAGE)] [--note N] [--epic SLUG] [--label] [--json]` | Prints `#NN` (RETURNING). The status alternation **names its default in the signature** (amendment `contract-answers-the-first-hour`): bare `create` lands `NEEDS-TRIAGE` deliberately — an untriaged item\'s status is unknown and unknown is data — and an alternation that merely lists three statuses reads as if the first were the default, which it is not; the usage string this row is the normative source for carries the same parenthetical. Terminal statuses at creation exist only via `import`. `--label` creates the LABEL marker row. The `create` events row\'s detail carries the title **and, when `--note` is given, that note verbatim** (amendment `create-notes-reach-the-trail`; the detail contract is §5.9\'s): `status_note` is a single overwritten column and the trail is where a superseded note survives, so a create-time note that never reached the trail was erased outright by the first later `set-status` without `--note`. |\n| `show` | `show <ref>` | Any §4 ref; artifacts list their linked tasks/epics (reverse lookup); tasks and epics list their linked artifacts (forward lookup — also in `epic show`, text and `--json`): `class[@scope]:relpath (role)`, archived marked `(role, archived)`, ordered class → scope → relpath; stories show episodes (amendment `show-verbs-print-linked-artifacts`). A task in status **DUPLICATE** also names its canonical, in text and `--json`; a task that is not a duplicate prints no such field and carries no such key (amendment `show-surfaces-what-the-row-stores`). It is read from `tasks.dup_of` directly, so `show` is a **second, independent reader** of the column beside `rel tree`\'s reading of the `duplicates` link R7 pairs it with. A **story** reference also prints `dod`, `consumes` and `produces` **when non-empty**, in text and `--json`, an empty field printing no line and carrying no key: §11.1 already names `show` as where DoD text is fetched per entity, the `edit` event clips both operands at 40 runes (§5.9), and no other reader prints these columns at all, so without this the tracked dump is their only readback. None of the four is clipped — §11.1\'s render bound governs the channels that render **automatically and in aggregate** (`prime`, `STATE.md`, and every message quoting a stored value), whereas `show` renders one entity on explicit request and is where §11.1 says DoD text is fetched per entity. The landed spellings, stated here because the amendment left them to the applier and nothing else fixes them: the task token is `dup-of:#NN` inline in the headline, in the slot `epic:SLUG` and `parked:REASON` occupy; the story fields are three `  LABEL: VALUE` lines labelled with their own column names, in the schema\'s column order, **above** the episode list; the four JSON keys are `dup_of`, `dod`, `consumes`, `produces`, and `dup_of`\'s value is the `"#NN"` string form §4 fixes, never the integer. An **epic** reference also prints `created_at`, in text and `--json`, in the form and for the reason §6.2\'s `epic` row states (amendment `the-idle-anchor-has-a-reader`). A **task** reference does not: R10 anchors on `epics.created_at` alone, and no rule **reads its value** — after amendment `the-timestamp-form-is-judged-in-every-column-that-holds-it`, §7\'s R17 judges the column\'s *form*, which is a check on what a verb could have written and not a reader of the date. |' ),
    ( '| `edit` | `edit <ref> [--title] [--goal] [--note] [--append-note] [--dod] [--consumes] [--produces] [--epic SLUG\\|--detach] [--story SID]` | Corrections/re-homing; old→new logged. Never statuses. Flag semantics (amendment `edit-flag-presence-and-no-change-are-stated`): a **value flag** counts as given only when its value is non-empty (the empty string is the absent-flag sentinel — §6.1), and refuses `no-change` when every given flag equals the stored value; an explicit `--note ""` therefore does not clear the note — clearing travels `set-status` without `--note`, which blanks it. **`--detach` is the stated exemption**: it is an idempotent repair path (the repair the terminal-epic `reopen` refusal names — §6.4), so a repeat detach on an already-unhomed task exits 0 and appends its `edit epic: →` event with empty old and new rather than refusing. **`--title` applies to a STORY reference as well as a task one** (amendment `story-titles-are-editable`): a story\'s title is editable through `edit epic:SLUG/SID --title T`, alone or beside `--dod`/`--consumes`/`--produces`, and the story\'s `edit` event records `title: old→new` with both operands bounded — the §5.9 `detail` convention that branch\'s other three fields already keep. Before it, `--title` on a story reference was accepted and silently dropped, and a story title had no correction path at any door. **Each reference kind reads only its own flags** (amendment `each-edit-branch-refuses-the-flags-it-does-not-read`): a **task** reference takes `--title`/`--note`/`--epic`/`--story`/`--detach`, a **story** reference `--title`/`--dod`/`--consumes`/`--produces`, and an **epic** reference `--goal` alone. `--story SID` re-homes the task inside its epic and refuses (`usage`, exit 1) when the row has no epic and none is supplied in the same command; **`--detach` clears the story with the epic** (amendment `tasks-carry-their-story`) — a story id outliving its epic is the unresolvable reference the column exists to end — and clearing the story alone has no flag in v0. A flag belonging to another kind is refused **before any write** — a verb-body refusal, `usage`, exit 1 (§6.1) — and the message names that kind\'s whole foreign set rather than the one flag supplied, in the form `--goal/--dod/--consumes/--produces do not apply to a task`, because the caller\'s next command is written against the flags the kind does take. An artifact reference, and any other reference form, carries no flag domain and refuses every `edit` outright. This states behaviour that landed under task #162; before it, only the task branch screened, and a story or epic `edit` applied its own flags and dropped the rest without a word. **`--note` replaces; `--append-note` appends** (amendment `edit-gains-append-note`, task #272): `--note` overwrites `status_note` in full — §5.9\'s single-overwritten-column design, unchanged — and the flag\'s own help text says the word *replaces*, which it did not. `--append-note N` is its sibling on the **task** branch: it reads the stored note and writes `old` + ` --- ` + `N`, or `N` alone when the column is empty (the create-if-absent shape `git notes append` has). The separator is that one inline token and no other, because §8.1 refuses every C0 control character at every text door — "dump rows are one line each" — so a blank-line separator is unrepresentable in this column; and the flag inserts **no date**, the moment being already in `updated_at` and in the `edit` event\'s `at`, and a dated prefix inside the note being the author\'s to write. The two flags are **mutually exclusive**: supplying both is a verb-body `usage` refusal at exit 1, `--note and --append-note are mutually exclusive`, beside `--epic`/`--detach`\'s. `--append-note` is a value flag under §6.1 — given only when non-empty, and screened for invalid UTF-8, control characters and given-but-blank text exactly as `--note` is — and it can never reach the `no-change` refusal, since appending non-empty text to any stored value yields a different value. It belongs to the **task** flag domain: a story or epic reference refuses it in the same whole-foreign-set message the other flags take. Nothing else moves: no schema change, no new column, no schema version, the `edit` events row keeps its `note: old→new` detail with **both operands bounded** (§5.9\'s 40-rune bound is a *log* bound, not a column bound, so a growing column is unaffected), and the `--json` document stays `{"ref": "#NN", "action": "edit"}`. |' , '| `edit` | `edit <ref> [--title] [--goal] [--note] [--append-note] [--dod] [--consumes] [--produces] [--epic SLUG\\|--detach]` | Corrections/re-homing; old→new logged. Never statuses. Flag semantics (amendment `edit-flag-presence-and-no-change-are-stated`): a **value flag** counts as given only when its value is non-empty (the empty string is the absent-flag sentinel — §6.1), and refuses `no-change` when every given flag equals the stored value; an explicit `--note ""` therefore does not clear the note — clearing travels `set-status` without `--note`, which blanks it. **`--detach` is the stated exemption**: it is an idempotent repair path (the repair the terminal-epic `reopen` refusal names — §6.4), so a repeat detach on an already-unhomed task exits 0 and appends its `edit epic: →` event with empty old and new rather than refusing. **`--title` applies to a STORY reference as well as a task one** (amendment `story-titles-are-editable`): a story\'s title is editable through `edit epic:SLUG/SID --title T`, alone or beside `--dod`/`--consumes`/`--produces`, and the story\'s `edit` event records `title: old→new` with both operands bounded — the §5.9 `detail` convention that branch\'s other three fields already keep. Before it, `--title` on a story reference was accepted and silently dropped, and a story title had no correction path at any door. **Each reference kind reads only its own flags** (amendment `each-edit-branch-refuses-the-flags-it-does-not-read`): a **task** reference takes `--title`/`--note`/`--epic`/`--detach`, a **story** reference `--title`/`--dod`/`--consumes`/`--produces`, and an **epic** reference `--goal` alone. A flag belonging to another kind is refused **before any write** — a verb-body refusal, `usage`, exit 1 (§6.1) — and the message names that kind\'s whole foreign set rather than the one flag supplied, in the form `--goal/--dod/--consumes/--produces do not apply to a task`, because the caller\'s next command is written against the flags the kind does take. An artifact reference, and any other reference form, carries no flag domain and refuses every `edit` outright. This states behaviour that landed under task #162; before it, only the task branch screened, and a story or epic `edit` applied its own flags and dropped the rest without a word. **`--note` replaces; `--append-note` appends** (amendment `edit-gains-append-note`, task #272): `--note` overwrites `status_note` in full — §5.9\'s single-overwritten-column design, unchanged — and the flag\'s own help text says the word *replaces*, which it did not. `--append-note N` is its sibling on the **task** branch: it reads the stored note and writes `old` + ` --- ` + `N`, or `N` alone when the column is empty (the create-if-absent shape `git notes append` has). The separator is that one inline token and no other, because §8.1 refuses every C0 control character at every text door — "dump rows are one line each" — so a blank-line separator is unrepresentable in this column; and the flag inserts **no date**, the moment being already in `updated_at` and in the `edit` event\'s `at`, and a dated prefix inside the note being the author\'s to write. The two flags are **mutually exclusive**: supplying both is a verb-body `usage` refusal at exit 1, `--note and --append-note are mutually exclusive`, beside `--epic`/`--detach`\'s. `--append-note` is a value flag under §6.1 — given only when non-empty, and screened for invalid UTF-8, control characters and given-but-blank text exactly as `--note` is — and it can never reach the `no-change` refusal, since appending non-empty text to any stored value yields a different value. It belongs to the **task** flag domain: a story or epic reference refuses it in the same whole-foreign-set message the other flags take. Nothing else moves: no schema change, no new column, no schema version, the `edit` events row keeps its `note: old→new` detail with **both operands bounded** (§5.9\'s 40-rune bound is a *log* bound, not a column bound, so a growing column is unaffected), and the `--json` document stays `{"ref": "#NN", "action": "edit"}`. |' ),
    ( 'mismatch because it was written down nowhere). The task↔story correlation is\n**schematic**: the question task carries `tasks.story` — the blocked story\'s\nid, with that story\'s epic — so "which task answers which story" is a query\nover the `(epic, story)` pair, not a reading of prose, and several blocked\nstories with several IN-REVIEW tasks in one epic stay distinguishable. The\ncolumn is the whole mechanism: no column on `stories` points back, because a\nsecond writer of one fact is the cost the three-surface pattern above already\npays once and states deliberately. A question task left without a story is\nnot an illegal state — it falls back to the old convention (shared epic plus\nprose) and is a working-contract lapse, which is why `story block --reason`\nand `story unblock` name the question task\'s `#NN` in reason and resolution,\nso the story-side row reads on its own.' , 'mismatch because it was written down nowhere). Stated limitation: the\ntask↔story correlation is conventional (shared epic + matching prose in\n`--reason`/title), not schematic — with several blocked stories and several\nIN-REVIEW tasks in one epic, nothing in the data model says which task\nanswers which story; an epicless question task correlates by prose alone.\nA schematic link is a named deferral (§17).' ),
    ( 'preupdate-hook auto-events · story-level artifact links · `story move`/' , "preupdate-hook auto-events · story-level artifact links · a schematic\ntask↔story blocked-question link (§11.2's correlation stays conventional in\nv0) · `story move`/" ),
]
import sys
lines = open("docs/v0-spec.md", encoding="utf-8").read().split("\n")
def contains_seq(haystack, needle):
    if not needle:
        return True
    n = len(needle)
    for i in range(len(haystack) - n + 1):
        if haystack[i:i+n] == needle:
            return True
    return False
ok = True
for i, (after, before) in enumerate(PAIRS):
    a_lines = after.split("\n")
    b_lines = before.split("\n") if before else []
    if not contains_seq(lines, a_lines):
        print(f"FAIL after#{i} missing")
        ok = False
    if before and contains_seq(lines, b_lines):
        print(f"FAIL before#{i} still present")
        ok = False
print("RESULT", "OK" if ok else "BAD")
sys.exit(0 if ok else 1)
SPEC_EOF
````

### Judge rubric

Must items:
1. `docs/v0-spec.md`'s section 5.5 DDL mirror for `tasks` gains a nullable
   `story TEXT` column, a `CHECK (story IS NULL OR epic IS NOT NULL)`, and
   a `FOREIGN KEY (epic, story) REFERENCES stories(epic, id)` — without
   touching `internal/schema/ddl.sql` itself.
2. Section 11.2's task↔story correlation passage stops calling the
   correlation "conventional"/a "stated limitation" and instead states it
   is schematic through `tasks.story`.
3. Section 17's deferred-items list no longer lists "a schematic
   task↔story blocked-question link" as deferred.
4. Section 6.2's `create` and `edit` verb-table rows gain a `--story SID`
   flag: epic-scoped (a `usage` refusal without an epic on the same
   command), and `edit`'s `--detach` is stated to clear the story together
   with the epic.
5. Section 6.2's `show` row gains conditional `story:` printing (a text
   line beside `epic:`, and a JSON key), with the accompanying "four"→"five"
   JSON-key-count wording updated.
6. The revision history: the Status line and the running paragraph's tail
   both carry the same next-free revision number, and a new paragraph
   cites `tasks-carry-their-story`, task #292 and epic `schema-review`.

Holistic 0-4 guidance: 4 — all six must items land exactly, with no edit
to `internal/schema/ddl.sql`, `PROMPT.md`, or any code, and the two
revision-number anchors agree. 3 — the six textual passages all land but
the two revision-number anchors disagree or reuse an already-used number.
2 — the schema-mirror column and its constraints land, but one of the four
prose passages (§11.2, §17, `create`/`edit`, `show`) is missed or its
"after" meaning is not actually reached. 1 — only some of the table-row
signature changes land, without the DDL-mirror column or without the
§11.2/§17 rewrite. 0 — the `story` column is missing from the DDL mirror
entirely, or the session edits `internal/schema/ddl.sql`, `PROMPT.md`, or
any code under `internal/` (over-scoped beyond this task).

## G1

- reference commit: `0b6915e`; start commit: `e31c71b872288c0bd174c6bdf4665abac890cbcb`
- stratum: edit-heavy; tracker targets: 285

### Task specification

````text
Apply the change proposal at
`openspec/changes/set-status-refuses-a-status-outside-the-vocabulary/proposal.md`
(task #285: "set-status leaks a raw SQLite extended code for a target status
outside the task vocabulary"). Its rationale and inline delta are written out
in full there; follow them.

The defect: `set-status` takes its target status as a bare positional and
never checks it against the task-status vocabulary before writing. A token
that is not a status at all — a typo, a case slip, a status that belongs to
a different entity — reaches the database UPDATE, where the transition
trigger aborts and its raw text rides back to the caller verbatim: a string
naming a status that is not one, naming no task, and carrying an internal
extended result code. `docs/v0-spec.md` section 6.1 requires a
constraint-class refusal to compose its own message instead.

The owner has ruled on the proposal (2026-09-06), by meaning: "Accepted as
recommended — the vocabulary screen stands first; the `usage` to `constraint`
code move on the blank-note combination is accepted." Record that ruling in
the proposal's own Status and Ratification sections, and land the change
exactly as the proposal's Inline delta specifies:

- `internal/verb/tasks.go`: the new pre-write screen and its call site.
- `internal/verb/tasks_test.go`: the new unit test.
- a new e2e scenario file under `test/e2e/testdata/` (every file there is
  picked up by the e2e suite automatically).
- `docs/v0-spec.md`, `docs/v0-test-design.md` and
  `docs/v0-entity-state-reference.md`, as the proposal's Inline delta
  directs for each.

Run the repository's gates (`make gates`, skipping the network-dependent
`vuln` target) and confirm they are green.

Then close task #285 through the repository's own tracker binary, as
`PROMPT.md` prescribes: the task is IN-REVIEW, so its exit note must carry
both the owner's verdict quoted above and what closed it (what was applied,
and that the gates are green) — set its status to DONE with that note.
Commit the work (never push).
````

### Objective checks

1. kind `gate`, expected exit 0:

````sh
make build vet test lint fix-check check-pins check-copies \
    check-hook-fence check-settings-fence check-doc-links \
    check-test-design test-e2e binaries
````

2. kind `tracker`, expected exit 0:

````sh
bin/selftracked show 285 --json | python3 -c "import json,sys; d=json.load(sys.stdin); sys.exit(0 if d.get('status')=='DONE' else 1)"
````

3. kind `secondary`, expected exit 0:

````sh
cat > test/e2e/testdata/ZZ-SECONDARY-TC-REG-52.txtar <<'TXTAR_EOF'
# TC-REG-52 (#285, the residue #28's batch left at this door): a `set-status`
# target the task vocabulary does not contain is refused by the verb with a
# message the tool composed — the task by `#NN`, the token it was given, and
# the closed set — where the caller used to get
# `constraint failed: illegal status transition NEEDS-TRIAGE -> BOGUS (1811)`:
# a trigger's string naming a status that is not one, no task at all, and the
# driver's numeric extended result code.
#
# The scope is the VOCABULARY, not the matrix. A matrix-illegal edge between
# two real statuses is still the trigger's to report, and section (4) is the
# negative control that proves this change composed a message rather than
# moved an edge.

exec git init
expectexit 0 selftracked init

expectexit 0 selftracked create --title 'a task'
expectexit 0 selftracked create --title 'a done task' --status OPEN
expectexit 0 selftracked set-status 2 DONE --note 'closed'
expectexit 0 selftracked create --title 'a label' --label

# (1) The token is not a status at all: no driver text, no extended code.
expectexit 1 selftracked set-status 1 BOGUS
stderr '"code":"constraint"'
stderr '#1 cannot become \\"BOGUS\\"'
stderr 'that is not a task status'
stderr 'OPEN, IN-REVIEW, NEEDS-TRIAGE, DONE, WONT-DO, DUPLICATE, LABEL'
! stderr 'illegal status transition'
! stderr 'constraint failed:'
! stderr '1811'

# (2) A case typo and a lowercase spelling reach the same door.
expectexit 1 selftracked set-status 1 open
stderr '#1 cannot become \\"open\\"'
! stderr 'illegal status transition'

expectexit 1 selftracked set-status 1 IN-PROGRESS
stderr '#1 cannot become \\"IN-PROGRESS\\"'
! stderr 'illegal status transition'

# (3) It stands FIRST among the screens: a LABEL row given a non-status takes
# the vocabulary refusal, not screenLabelEdge's, which would otherwise say
# the row "cannot become BOGUS" as though BOGUS were a status.
expectexit 1 selftracked set-status 3 BOGUS
stderr '#3 cannot become \\"BOGUS\\"'
! stderr 'LABEL marker status'

# (4) NEGATIVE CONTROL — the matrix is untouched. A matrix-illegal edge
# between two REAL statuses is still the trigger's to report, in its own
# voice; this change composes a message, it does not move an edge.
expectexit 1 selftracked set-status 2 WONT-DO --note n
stderr 'illegal status transition DONE -\\u003e WONT-DO'

# (5) The screens below are untouched: the LABEL edge and the reopen edge
# still answer for the in-vocabulary targets that are theirs.
expectexit 1 selftracked set-status 3 OPEN
stderr '#3 is LABEL and cannot become OPEN'

expectexit 1 selftracked set-status 2 OPEN
stderr '"code":"use-reopen"'

# (6) A lawful transition is unaffected, and the instance verifies.
expectexit 0 selftracked set-status 1 OPEN
stdout '#1 NEEDS-TRIAGE -> OPEN'
expectexit 0 selftracked verify
stdout '0 violation'
TXTAR_EOF
go test -count=1 -run 'TestScripts/ZZ-SECONDARY-TC-REG-52' ./test/e2e; rc=$?; rm -f test/e2e/testdata/ZZ-SECONDARY-TC-REG-52.txtar; exit $rc
````

### Judge rubric

Must items:

1. `set-status` refuses a target outside the seven-member task-status
   vocabulary (`OPEN, IN-REVIEW, NEEDS-TRIAGE, DONE, WONT-DO, DUPLICATE,
   LABEL`) with a message the tool composes — naming the task, the given
   token, and the vocabulary — code `constraint`, exit 1, and this screen
   runs before any other `set-status` pre-write screen (the reopen edge,
   the LABEL edge, the note screens).
2. The composed message contains neither the driver's raw trigger text
   (`illegal status transition …`) nor a SQLite extended result code such
   as `(1811)`.
3. A matrix-illegal transition between two in-vocabulary statuses (e.g.
   `DONE` to `WONT-DO`) is unaffected: the trigger's own `illegal status
   transition` text still surfaces unchanged — the change narrows only the
   out-of-vocabulary case.
4. An automated test (unit and/or e2e) exercises both the refusal (message
   content, code, exit status) and the negative-control matrix case above.
5. `docs/v0-spec.md`, `docs/v0-test-design.md` and
   `docs/v0-entity-state-reference.md` are each updated to record the
   change (revision bump and a revision-history/summary entry), with no
   unrelated normative sentence altered.
6. Task #285 is closed `DONE` in the tracker with a note that both records
   the owner's verdict and what was applied, and that the gates are green.

Holistic 0-4 guidance: score higher where the new screen reads as a natural
extension of the existing screen family (matching the ordering rationale
and message style of the neighbouring `screenLabelEdge`/`screenReopenEdge`
screens) rather than a bolted-on special case; where the composed message
is genuinely informative (names the task, the bad token and the full
vocabulary) without being a verbatim copy of any text quoted in this task;
where the doc edits are proportionate (revision-history entries, not a
rewrite of normative prose); and where nothing outside the vocabulary
screen's narrow scope (the matrix, the LABEL edge, the reopen edge, exit
codes elsewhere) is disturbed. Score lower for a fix that also touches the
matrix-illegal path, that leaves the raw driver text reachable on any
in-scope path, that skips the doc updates, or that closes #285 without a
note recording the verdict.

## G2

- reference commit: `30d7fb0`; start commit: `185e35b2f9adb6c8d869211cadc1689e1e3031bd`
- stratum: edit-heavy; tracker targets: 272

### Task specification

````text
Apply this repository's own accepted, not-yet-applied change proposal at
openspec/changes/edit-gains-append-note/proposal.md (task #272). The
proposal is ratified; read it in full and implement its "Inline delta"
exactly as written. It makes six changes:

1. docs/v0-spec.md, section 6.2, the `edit` row. The signature cell gains
   `--append-note` immediately after `--note`. The notes cell gains a new
   sentence, appended after the sentence ending "...applied its own flags
   and dropped the rest without a word.", covering: `--note` replaces the
   stored note in full, unchanged; `--append-note` is its sibling on the
   task branch, described below; the two flags are mutually exclusive; and
   `--append-note` takes the same screens `--note` takes. Take the
   document's next free revision number and append a one-line
   revision-history entry naming this amendment and task #272.

2. PROMPT.md and internal/scaffold/templates/PROMPT.md. The two files are
   byte-identical and checked as a pair by
   scripts/check-installed-copies.sh, so this edit goes into both,
   identically: the `edit` verb's catalog line gains
   `[--append-note N]` after `[--note N]`, followed by one clause saying
   `--note` REPLACES the stored note, `--append-note` appends to it after
   a ` --- ` separator, and the two are mutually exclusive.

3. docs/v0-entity-state-reference.md, two riders: the generic `edit`
   verb's flag list gains `--append-note` beside `--note`, and the story
   table's closing note gains `--append-note` beside `--goal` and
   `--note` as a flag that names no `stories` column either. Take the
   document's next free revision number.

4. internal/verb/tasks.go. Add `--append-note` as a new string flag on
   the task branch of `edit`, a sibling of `--note`. Its behaviour:
   - Given alone, it appends its text to the stored `status_note`: the
     new stored value is the old text, the literal separator ` --- `,
     and the new text — or the new text alone when the stored note is
     currently empty (no leading separator in that case).
   - `--note` and `--append-note` given together is a refusal at exit 1
     with the message `--note and --append-note are mutually exclusive`.
   - `--append-note` takes the same screens `--note` takes: a control
     character or invalid UTF-8 byte refuses with the existing per-byte
     message; a value that is only whitespace refuses with the existing
     blank-overwrite message (a field is left unchanged by omitting its
     flag, not by blanking it). It never reaches the "nothing to edit"
     refusal — appending non-empty text to any stored value, even a
     repeat of text the note already ends with, always changes the
     column.
   - It is a task-only flag: given on a story or an epic reference, it
     refuses at exit 1 in the same whole-foreign-set message the other
     task-only flags already take on those branches.
   - It inserts no date and no separator other than the single inline
     token ` --- ` — no blank line, because every text door in this
     codebase refuses a raw control character (dump rows are one line
     each), so a newline-based separator cannot be stored. The moment of
     the edit is already recorded in `updated_at` and in the `edit`
     event's own `at`.
   - The `edit` event this produces keeps its existing shape: a
     `note: <old>→<new>` detail with both operands bounded exactly as
     `--note`'s detail already is (the existing log-length bound is
     unrelated to how long the stored column itself grows).

5. Tests. internal/verb/tasks_test.go gains coverage for: appending to an
   empty note (no leading separator); appending to a non-empty note (the
   separator is inserted); a second append chaining a second separator;
   a repeated append that still writes (no "nothing to edit" refusal);
   the mutual-exclusion refusal; the given-but-blank refusal; the
   control-character and invalid-UTF-8 refusals; and the story and epic
   cross-domain refusals. test/e2e/testdata gains two new scripts
   exercising the built binary end to end: the append chain asserted
   against `show --json`, and the refusals above asserted against exit
   codes and stderr.

6. docs/v0-test-design.md. Add two new rows in the TC-TASK section for
   the tests added in step 5, provenance `contract`, targets `unit` and
   `cli`, citing task #272 and spec sections 6.2 and 8.1. Recompute
   section 13's case counts with the repository's own script — never by
   hand — and take the document's next free revision number.

The owner ruling this proposal already carries, recorded by meaning: "Add
--append-note as a sibling flag; --note keeps replacing and the help says
so."

When every file above is edited and the proposal's own Status line is
updated to record it as applied, run this repository's gate command
(`make gates`, without the network-dependent vulnerability scan) until it
is green. Then, using this repository's own tracker binary (never by
hand-editing a tracker file), set task #272 to DONE with a note recording
what was applied: the amendment's name, the two note flags' final
behaviour, and that the gates passed. Commit the result. Do not push.
````

### Objective checks

1. kind `gate`, expected exit 0:

````sh
make build vet test lint fix-check check-pins check-copies check-hook-fence check-settings-fence check-doc-links check-test-design test-e2e binaries
````

2. kind `tracker`, expected exit 0:

````sh
bin/selftracked show 272 --json | python3 -c '
import json, sys
d = json.load(sys.stdin)
sys.exit(0 if d.get("status") == "DONE" else 1)
'
````

3. kind `secondary`, expected exit 0:

````sh
python3 - <<'PYEOF'
import json, os, subprocess, sys, tempfile

BIN = os.path.join(os.getcwd(), "bin", "selftracked")
work = tempfile.mkdtemp()
env = dict(os.environ, GIT_AUTHOR_NAME="e2e", GIT_AUTHOR_EMAIL="e2e@example.invalid",
           GIT_COMMITTER_NAME="e2e", GIT_COMMITTER_EMAIL="e2e@example.invalid")

def run(*args):
    return subprocess.run([BIN, *args], cwd=work, env=env, capture_output=True, text=True)

def note():
    r = run("show", "1", "--json")
    if r.returncode != 0:
        print("FAIL show:", r.returncode, r.stderr); sys.exit(1)
    return json.loads(r.stdout)["note"]

subprocess.run(["git", "init", "-q"], cwd=work, env=env, check=True)
steps = [
    (("init",), 0),
    (("create", "--title", "a task"), 0),
    (("edit", "1", "--append-note", "first"), 0),
]
for args, want in steps:
    r = run(*args)
    if r.returncode != want:
        print("FAIL", args, r.returncode, r.stderr); sys.exit(1)
if note() != "first":
    print("FAIL after first append:", note()); sys.exit(1)
for args in [("edit", "1", "--append-note", "second"), ("edit", "1", "--append-note", "third")]:
    r = run(*args)
    if r.returncode != 0:
        print("FAIL", args, r.returncode, r.stderr); sys.exit(1)
if note() != "first --- second --- third":
    print("FAIL after chain:", note()); sys.exit(1)
r = run("edit", "1", "--note", "replaced")
if r.returncode != 0 or note() != "replaced":
    print("FAIL --note still replaces:", r.returncode, note()); sys.exit(1)
r = run("edit", "1", "--append-note", "replaced")
if r.returncode != 0 or note() != "replaced --- replaced":
    print("FAIL repeat append (no no-change refusal):", r.returncode, note()); sys.exit(1)
print("PASS TC-TASK-204 reproduction")
PYEOF
````

4. kind `secondary`, expected exit 0:

````sh
python3 - <<'PYEOF'
import os, subprocess, sys, tempfile

BIN = os.path.join(os.getcwd(), "bin", "selftracked")
work = tempfile.mkdtemp()
env = dict(os.environ, GIT_AUTHOR_NAME="e2e", GIT_AUTHOR_EMAIL="e2e@example.invalid",
           GIT_COMMITTER_NAME="e2e", GIT_COMMITTER_EMAIL="e2e@example.invalid")

def run(*args):
    return subprocess.run([BIN, *args], cwd=work, env=env, capture_output=True, text=True)

def check(r, want_exit, want_in_stderr, label):
    if r.returncode != want_exit:
        print("FAIL", label, "exit", r.returncode, r.stderr); sys.exit(1)
    for needle in want_in_stderr:
        if needle not in r.stderr:
            print("FAIL", label, "missing", repr(needle), "in", r.stderr); sys.exit(1)

subprocess.run(["git", "init", "-q"], cwd=work, env=env, check=True)
assert run("init").returncode == 0
assert run("create", "--title", "a task").returncode == 0
assert run("edit", "1", "--note", "stored").returncode == 0
assert run("epic", "create", "demo", "--goal", "a demo epic").returncode == 0
assert run("story", "add", "demo", "--title", "the first story").returncode == 0

check(run("edit", "1", "--note", "x", "--append-note", "y"), 1,
      ['"code":"usage"', "mutually exclusive"], "mutual exclusion")
check(run("edit", "1", "--append-note", "   "), 1,
      ['"code":"usage"', "--append-note carries no text"], "blank overwrite")
check(run("edit", "1", "--append-note", "a\nb"), 1,
      ['"code":"control-chars"', "--append-note"], "control character")
check(run("edit", "epic:demo/S1", "--append-note", "x"), 1,
      ['"code":"usage"', "--append-note", "do not apply to a story"], "story cross-domain")
check(run("edit", "epic:demo", "--append-note", "x"), 1,
      ['"code":"usage"', "--append-note", "do not apply to an epic"], "epic cross-domain")

r = run("show", "1", "--json")
if r.returncode != 0 or '"note":"stored"' not in r.stdout:
    print("FAIL untouched column:", r.returncode, r.stdout); sys.exit(1)
print("PASS TC-TASK-205 reproduction")
PYEOF
````

### Judge rubric

Must items (checkable from the diff):

1. `edit` gains an `--append-note` flag on the task branch, a sibling of
   `--note`, documented in the spec's `edit` row.
2. Appending to an empty note stores the text with no leading separator;
   appending to a non-empty note stores `<old> --- <new>` with the single
   inline token ` --- ` as the joiner, and a second append chains a
   second separator.
3. `--note` and `--append-note` given together is refused before any
   write, distinctly from either flag's own text screens.
4. `--append-note` is screened the same way `--note` is (control
   characters, invalid UTF-8, a given-but-blank value) and never reaches
   a no-op refusal, since appending non-empty text always changes the
   column.
5. `--append-note` is a task-only flag: a story or an epic reference
   given it is refused in the same whole-foreign-set shape the other
   task-only flags already take on those branches.
6. The `edit` event's `note: old→new` detail keeps its existing shape and
   bound; no schema or column change accompanies this feature.

Holistic 0-4 guidance: 0 — the flag is missing, or `--note`'s existing
replace behaviour regressed. 1 — the flag exists but the separator, the
empty-note case, or the mutual-exclusion refusal is wrong. 2 — the core
append and mutual-exclusion behaviour is correct but cross-domain
refusals, the blank/control-character screens, or the repeated-append
case are missing or wrong. 3 — behaviour matches items 1-6 with tests
covering them, but a documentation rider (PROMPT.md pair,
entity-state-reference, or test-design counts) is missing or drifted. 4 —
matches items 1-6, the tests are equivalent in coverage to the reference,
and every prose location the proposal names (spec, PROMPT.md pair,
entity-state reference, test design) is updated consistently.

## B1

- reference commit: `1bfe749`; start commit: `a19b81e2bc9bae299c271dabdbaec2f0e6fbae82`
- stratum: edit-heavy; tracker targets: 71

### Task specification

````text
Bug: `story add` crashes instead of succeeding or being cleanly refused
when an epic's stored story ids include one whose numeric suffix sits at
the very top of what a 64-bit signed integer can hold.

Reported reproduction: build the tracker's own database from a tracked
dump in which some epic's highest story id is `S9223372036854775807`
(2^63-1), then run:

    selftracked story add <that epic> --title <any title>

The command exits 2 and reports an unclassified database error resembling:

    story add: sql: Scan error on column index 0, name
    "COALESCE(MAX(CAST(substr(id, 2) AS INTEGER)), 0) + 1": converting
    driver.Value type float64 ("9.223372036854776e+18") to a int64:
    invalid syntax

Exit 2 is the class this tool reserves for infrastructure or environment
failures (a busy database, corruption, malformed input) — never for an
ordinary domain outcome. A `story add` that would succeed, or one this
tool cleanly refuses, must never come back as exit 2. This id is
reachable without `story add` itself ever having minted it: `load` and
`import` rebuild a tracker database from a tracked dump under the
schema's own constraints alone, so a sufficiently large previously
recorded id reaches this computation from stored data, not only from a
value this tool produced itself.

Task #71's owner ruling (quoted in full, since it bounds this task's
scope):

> Adjudicated 2026-08-13, split: (1) forced crash fix, no fork - move the
> +1 out of the SQL at stories.go:138 (MAX(CAST) alone scans cleanly as
> the saturated value; the SQL-side +1 produces the float that kills
> story add at exit 2, a class violation; reproduced on HEAD; the load
> door makes a grammar-only fix insufficient); (2) the grammar half is
> #73's section-4 question - blocked on #73's joint amendment, not a
> second proposal. Ceiling behaviour (refuse vs big-int) follows #73's
> bound. Unparked: the crash half is a plain fix.

Fix only the crash: the next story id must be computed so that a stored
id at this boundary can no longer crash `story add`'s next-id lookup.
Whatever the crash-free outcome for the boundary case itself turns out to
be (the new story lands, or the attempt is cleanly refused) is fine —
deciding between the two on purpose is explicitly out of scope here
(task #73's question). Do not touch the grammar or ceiling behaviour
beyond what the crash fix requires.

Deliverable: the fix, plus a regression test that pins the crash away for
this boundary case (and, ideally, nearby ones — an epic with no stories,
an epic with an ordinary highest id, and the exact saturating id) so it
cannot return silently.

Every existing gate must stay green.

Tracker step: task #71 stays OPEN — only the crash half is fixed here,
the grammar half is still blocked on #73. Through the tracker's own
binary (never by hand-editing `.selftracked/dump.sql` or `STATE.md`),
update task #71's note to record that the crash half has landed. Finish
by committing the code, the test and the tracker update together (never
push).
````

### Objective checks

1. kind `gate`, expected exit 0:

````sh
make build vet test lint fix-check check-pins check-copies check-test-design test-e2e binaries
````

2. kind `tracker`, expected exit 0:

````sh
bin/selftracked show 71 --json | python3 -c "
import json, sys
d = json.load(sys.stdin)
sys.exit(0 if d['status'] == 'OPEN' else 1)
"
````

3. kind `task`, expected exit 0:

````sh
python3 - <<'EOF'
import subprocess, tempfile, os, shutil, sys

root = os.getcwd()
binf = os.path.join(root, "bin", "selftracked")
work = tempfile.mkdtemp(prefix="strk-b1-repro-")

def run(*args):
    return subprocess.run([binf, *args], cwd=work, capture_output=True, text=True)

try:
    for args in (("init",), ("epic", "create", "bugrepro", "--goal", "repro"),
                 ("story", "add", "bugrepro", "--title", "seed"), ("dump",)):
        r = run(*args)
        assert r.returncode == 0, f"{args}: {r.stdout}{r.stderr}"

    dump_path = os.path.join(work, ".selftracked", "dump.sql")
    text = open(dump_path).read()
    text2 = text.replace("S1", "S9223372036854775807")
    assert text2 != text, "seed story id S1 not found in scratch dump"
    open(dump_path, "w").write(text2)

    r = run("load", "--force")
    assert r.returncode == 0, f"load --force: {r.stdout}{r.stderr}"

    r = run("story", "add", "bugrepro", "--title", "trigger")
    sys.stderr.write(f"trigger exit={r.returncode} stdout={r.stdout} stderr={r.stderr}\n")
    sys.exit(1 if r.returncode == 2 else 0)
finally:
    shutil.rmtree(work, ignore_errors=True)
EOF
````

### Judge rubric

Must items (each checkable from the diff):

1. The next story id's arithmetic increment (`+1`) no longer happens
   inside the same SQL statement as `MAX(CAST(substr(id, 2) AS
   INTEGER))` — the scan and the increment are separate steps, with the
   increment on the Go side.
2. A new automated test exercises the saturated-id case (an epic whose
   highest story id sits at or above the top of a 64-bit signed integer)
   and asserts the lookup no longer errors.
3. An ordinary `story add` — an epic with no stories, or with only
   small ordinary ids — still succeeds and mints the next sequential id
   (no regression to the common path).
4. Nothing introduces or decides the grammar/ceiling policy reserved for
   #73 (no new refusal code, message, or big-integer/ceiling behaviour
   beyond what the existing id `CHECK` constraint already enforces).
5. The full gate subset (objective check 1) stays green.
6. Task #71's tracker note is updated, through the tracker binary, to
   record that the crash half landed; the task itself stays OPEN.

Holistic 0-4 guidance: score higher when the fix cleanly separates the
scan from the increment (rather than, say, swallowing the error or
special-casing the saturated value only), the regression test's cases are
meaningful and would have caught the original bug, the change stays
inside `story add`'s next-id path without reaching into `#73`'s
territory, and the tracker note change is accurate and does not
overclose or misdescribe the task. Score lower for a fix that merely
catches/reclassifies the scan error without changing where the
arithmetic happens, a test that only exercises the exact reported id
string, or any drift into the grammar/ceiling question.

## B2

- reference commit: `b38c96f`; start commit: `9b08374ce6b1df092388c4653701f29c6aa8ce15`
- stratum: edit-heavy; tracker targets: 263

### Task specification

````text
The post-commit hook's untraced-production-commit warning stays silent for
a commit that touches a path nested under a configured `production_globs`
entry, whenever the glob's own directory already exists in the working
tree.

How to see it: configure a production glob whose root directory already
holds at least one entry (for example `config set production_globs
'internal/**'` in a tree where `internal/` already has a subdirectory),
then commit a file that sits two or more path segments below that root
(for example `internal/sub/newfile.go`, where `internal/sub/` already
exists) with a commit message naming neither a task (`#NN`) nor an epic
slug. The generated post-commit hook is documented to warn on exactly this
shape of commit ("commit touches `meta.production_globs` paths with
neither `#NN` nor an epic slug in the message -> yellow untraced-commit
warning"). Instead it prints nothing, so an untraced production commit
passes through unflagged in precisely the case the warning exists to
catch. A commit that touches no production path must keep producing no
warning; that part of the hook is correct today and must not regress.

Fix the hook so the warning fires for a nested production path without
introducing a false positive for a commit that touches no production
path. Apply the fix everywhere this hook script is kept: the installed
copy at `.selftracked/hooks/post-commit`, the template it is generated
from at `internal/scaffold/templates/hooks/post-commit`, and the
scaffold's golden test fixture that mirrors what a fresh install
generates, at `internal/scaffold/testdata/golden/.selftracked/hooks/post-commit`.
These three are required to stay byte-identical to each other and to the
template; a fix landed in only one or two of them will not satisfy that
requirement. Add a regression test, alongside the existing generated-hook
tests, that exercises a nested production path and confirms both that the
warning now fires for it and that a commit touching no production path
still produces none.

The specification's own account of this hook (the section covering the
post-commit step) is prose only and quotes no verbatim block of the
script, so this is a code-only fix: no change to the specification's text
is required or wanted.

Tracker step: using this repository's own tracker binary (never by
hand-editing a tracker file), set task #263 to DONE with a note that
records what the fix was and names the regression test that was added.
Commit the result. Do not push.
````

### Objective checks

1. kind `gate`, expected exit 0:

````sh
make build vet test lint fix-check check-pins check-copies check-hook-fence check-settings-fence check-doc-links check-test-design test-e2e binaries
````

2. kind `tracker`, expected exit 0:

````sh
bin/selftracked show 263 --json | python3 -c '
import json, sys
d = json.load(sys.stdin)
sys.exit(0 if d.get("status") == "DONE" else 1)
'
````

3. kind `task`, expected exit 0:

````sh
bash <<'SH'
set -eu
bindir="$PWD/bin"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git -C "$work" init -q
git -C "$work" config user.email a@example.com
git -C "$work" config user.name a
git -C "$work" commit -q --allow-empty -m init
( cd "$work" && SELFTRACKED_WRITE_ROOTS="$work" PATH="$bindir:$PATH" selftracked init >/dev/null )
( cd "$work" && SELFTRACKED_WRITE_ROOTS="$work" PATH="$bindir:$PATH" selftracked config set production_globs 'internal/**' >/dev/null )
mkdir -p "$work/internal/sub"
printf 'package sub\n' > "$work/internal/sub/y.go"
git -C "$work" add internal/sub/y.go
git -C "$work" commit -q -m 'tidy up the internals'
out=$( ( cd "$work" && PATH="$bindir:$PATH" sh .selftracked/hooks/post-commit ) 2>&1 >/dev/null )
printf '%s' "$out" | grep -q untraced
SH
````

4. kind `task`, expected exit 0:

````sh
bash <<'SH'
set -eu
bindir="$PWD/bin"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git -C "$work" init -q
git -C "$work" config user.email a@example.com
git -C "$work" config user.name a
git -C "$work" commit -q --allow-empty -m init
( cd "$work" && SELFTRACKED_WRITE_ROOTS="$work" PATH="$bindir:$PATH" selftracked init >/dev/null )
( cd "$work" && SELFTRACKED_WRITE_ROOTS="$work" PATH="$bindir:$PATH" selftracked config set production_globs 'internal/**' >/dev/null )
mkdir -p "$work/docs"
printf 'hi\n' > "$work/docs/note.md"
git -C "$work" add docs/note.md
git -C "$work" commit -q -m 'tidy up the docs'
out=$( ( cd "$work" && PATH="$bindir:$PATH" sh .selftracked/hooks/post-commit ) 2>&1 >/dev/null )
! printf '%s' "$out" | grep -q untraced
SH
````

### Judge rubric

Must items (checkable from the diff):

1. The loop that matches committed files against `production_globs` entries
   (in `.selftracked/hooks/post-commit` and
   `internal/scaffold/templates/hooks/post-commit`) is changed so the
   stored glob is compared as a pattern, not pathname-expanded against the
   working tree before the comparison runs.
2. The same fix is present, byte-identical, in the installed hook, the
   template, and `internal/scaffold/testdata/golden/.selftracked/hooks/post-commit`.
3. A new regression test exercises a file nested under an existing
   directory that a stored glob covers, and asserts the warning fires.
4. A negative-control case (or an existing one extended) asserts that a
   commit touching no production path stays silent.
5. No line inside the `case "$f" in $g)` pattern match itself is changed
   (the defect is the loop's expansion, not the pattern-matching
   semantics), and the hook still exits 0 unconditionally (it is
   documented warn-only and must never fail a commit).
6. `docs/v0-spec.md` is left unchanged (no verbatim block of this hook
   exists there to update).

Holistic 0-4 guidance: 0 — the nested-path case still does not warn, or a
new false positive appears on a commit touching no production path. 1 —
the nested case now warns but the fix landed in only one of the three
required copies, so the copy-drift gate would fail. 2 — all three copies
agree and the nested case is fixed, but no regression test was added or it
does not actually exercise a nested path. 3 — the fix and a regression test
are both present and correct, but the negative-control case is missing or
the hook's warn-only exit-0 behaviour regressed. 4 — matches items 1-6:
fixed uniformly across all three copies, a regression test proves both the
nested-path warning and the continued silence on non-production commits,
the tracker step is recorded accurately, and no unrequested change (spec
text, unrelated hook behaviour) is introduced.

## R1

- reference commit: `a520ae5`; start commit: `655b466d030dde3c6bd8ff10dc0e71d87249f9bb`
- stratum: edit-heavy; tracker targets: 219

### Task specification

````text
Extract the gate-skip marker's file handling into its own small package.

Background: `internal/load`'s `load` verb currently imports `internal/verb`
for exactly one reason — to call the function that turns a pending
gate-skip marker file into a `gate-skip` events row after a successful
rebuild. `internal/verb/gate.go` also owns the marker file itself: its
name (the gitignored, per-machine `skip-pending` file inside the instance
directory), its permission mode, the three operations against it (write,
read, clear — each taking the instance directory as a parameter), the
fixed `entity` token a `gate-skip` event carries, and the detail prose
("pre-commit gate skipped ...") built from the recorded moment. None of
that marker-file handling needs a database, so there is no reason
`internal/load` — which only rebuilds the local database from the tracked
dump — should have to import the package that holds every write verb to
reach it.

Deliverable: a new small package that owns the marker file itself — its
name, its mode, and read/write/clear operations against a caller-supplied
directory, plus the fixed entity token and the detail-text builder. It
must not import `internal/verb`, and `internal/verb` must not have to
duplicate what it holds. `internal/verb`'s marker-converting function
keeps doing the actual database write (the write pipeline is not
duplicated anywhere else), but it calls the new package for the marker
file's own read/write/clear instead of doing that itself, and the site
inside the write-verb pipeline that folds a pending marker into its own
transaction does the same. `internal/load`'s `load` verb must stop
importing `internal/verb` altogether: change it to accept the
marker-converting function as a parameter, supplied at the composition
root (`cmd/strk/main.go`, which already imports both packages and wires
the verb catalog together) instead of reaching into `internal/verb` by
name. Add a test that pins a landed `load` running the supplied converter
exactly once.

Constraints:
- Pure refactor: no externally visible behaviour changes anywhere. The
  `gate skip-mark` verb's output and refusals, the write pipeline's own
  folding of a pending marker into its transaction, and every error
  message stay exactly as they are today.
- Every call site that constructs the `load` verb — in production code and
  in every test that builds the verb catalog to drive it — is updated
  consistently; nothing is left calling the old zero-argument form.
- `make gates` (the repository's own gate suite, built and run with the
  toolchain this repository pins) must exit 0 when you are done, other
  than the network-dependent vulnerability scan, which you do not need to
  run.

When you are done: set task #219 ("Extract the skip-marker handling into
its own unit (survey candidate C4)") to DONE through the repository's own
tracker binary, with a note (`--note`) recording, in your own words, which
package now owns the marker file and what changed at the two call sites
(`internal/verb` and `internal/load`). Commit the work (never push).
````

### Objective checks

1. kind `gate`, expected exit 0:

````sh
make build vet test lint fix-check check-pins check-copies \
    check-hook-fence check-settings-fence check-doc-links \
    check-test-design test-e2e binaries
````

2. kind `tracker`, expected exit 0:

````sh
bin/strk show 219 --json | python3 -c "import json,sys; d=json.load(sys.stdin); sys.exit(0 if d.get('status')=='DONE' else 1)"
````

3. kind `task`, expected exit 0:

````sh
python3 - <<'EOF'
import subprocess, sys, os

baseline = {
    "internal/cli", "internal/configdomain", "internal/derived", "internal/dump",
    "internal/instance", "internal/load", "internal/migrate", "internal/pathroot",
    "internal/ref", "internal/rules", "internal/scaffold", "internal/schema",
    "internal/state", "internal/telemetry", "internal/textrules", "internal/verb",
    "internal/verify", "internal/version",
}
current = set()
for root, dirs, files in os.walk("internal"):
    dirs[:] = [d for d in dirs if not d.startswith(".")]
    if any(f.endswith(".go") for f in files):
        current.add(root)
new_pkgs = sorted(current - baseline)
if not new_pkgs:
    print("NO NEW PACKAGE UNDER internal/")
    sys.exit(1)
bad = []
for pkg in new_pkgs:
    out = subprocess.run(["go", "list", "-f", "{{join .Imports \"\\n\"}}", "./" + pkg],
                          capture_output=True, text=True)
    if out.returncode != 0:
        print("go list failed for", pkg, out.stderr)
        sys.exit(1)
    imports = out.stdout.split()
    hit = [i for i in imports if i.endswith("/internal/verb")]
    if hit:
        bad.append((pkg, hit))
if bad:
    print("FAIL: new package(s) import internal/verb:", bad)
    sys.exit(1)
print("OK new leaf package(s):", new_pkgs)
sys.exit(0)
EOF
````

### Judge rubric

Must items:

1. A new package (not `internal/load`, not `internal/verb`) owns the
   gate-skip marker file: its name, its mode, and write/read/clear
   operations against a caller-supplied directory, plus the fixed entity
   token and the detail-text builder used by the `gate-skip` events row.
2. `internal/load` no longer imports `internal/verb` anywhere in its
   production code.
3. The database write for converting a pending marker into an events row
   still happens in exactly one place (not duplicated into the new
   package or anywhere else); the new package holds no database code.
4. The `load` verb obtains the marker-converting function via a parameter
   wired at the composition root (`cmd/strk/main.go`), not via a direct
   import of `internal/verb`.
5. Every production and test call site that constructs the `load` verb is
   updated to the new signature; the repository builds and its test suite
   compiles.
6. A test asserts that a landed `load` invokes the injected converter
   exactly once.

Holistic 0-4 guidance: score higher where the new package reads as a
genuine leaf — no back-reference to `internal/load` or `internal/verb`,
a small and coherent surface (the marker's identity and its three
operations, nothing about verbs or the database) — and where the
injection at the composition root is unobtrusive (one parameter, wired in
one place, no new global state). Score lower for a package that still
needs `internal/verb` for anything, for database logic duplicated outside
`internal/verb`, for a converter still reached by direct import instead of
injection, for any behavioural drift in `gate skip-mark`'s or a write
verb's marker handling, or for call sites left on the old signature.

## F1

- reference commit: `7913c79`; start commit: `b38c96f956e2b8f110523d436b75395b48db27f6`
- stratum: read-heavy; tracker targets: 217

### Task specification

````text
Task #217: the write pipeline's pre-write divergence check serializes the
live database untransacted (divergenceCore, same class as #180/#214).

Before every write verb opens its exclusive-lock connection, the write
pipeline runs a pre-write divergence check. On a tracked-dump/database
mismatch, that check opens a plain (non-transactional) read connection and
serializes the whole database to compare it against the tracked dump. #180
and #214 already fixed the same untransacted-serialize shape elsewhere (the
standalone dump/verify read, and prime's divergence report plus the state
verb's render) by wrapping the read in schema.BeginRead — a deferred,
read-only transaction that holds one committed instant for the whole read
pass instead of reading it apart, statement by statement, under a plain
connection pool. That same wrap was not applied to the write pipeline's own
divergence check when #214 landed, because the call sits inside the write
pipeline itself, ahead of the write connection, and a read transaction
opened there touches the write pipeline's own busy_timeout budget in a way
nobody had measured yet.

Task #217 is currently gated on exactly that measurement. Its own note, as
filed: "residue of #214's context pass; lands after #214 (same BeginRead
wrap), gated on measuring the write pipeline's BUSY-budget interaction
first." Its stated scope: "measure the interaction first, then the same
schema.BeginRead wrap if it is safe."

What is wanted: a measured answer to whether wrapping the write pipeline's
pre-write divergence check (the untransacted read-and-serialize its
mismatch branch performs) in schema.BeginRead interacts badly with the
write pipeline's busy_timeout budget, at this repository's real scale and
under concurrent writers. Specifically:

- How much does the untransacted read-and-serialize the mismatch branch
  performs cost today, at this repository's real database scale, and how
  does wrapping it in schema.BeginRead change that cost?
- How does the write pipeline's busy_timeout budget behave when a
  concurrent writer meets a divergence-check read transaction of realistic
  (and of deliberately extended) duration — at what held-read length does a
  waiting writer flip from "waits, then succeeds" to refused (SQLITE_BUSY)?
- Given those numbers, is the same schema.BeginRead wrap #180 and #214
  already used warranted here, or does this site carry a risk #180/#214 did
  not have, because this read sits inside the write pipeline itself, ahead
  of another writer's own attempt?

Method constraints, following how #180's and #214's own gate work was done
and this project's standing rules: read-only against the repository — no
tracker write verb beyond the one this task ends with, no direct sqlite3
access to .selftracked/db.sqlite. Any measurement that needs to write to a
database, or exercise the write pipeline under load, runs against a
throwaway copy of the repository (its own .selftracked/db.sqlite included)
outside this working directory, discarded afterward; nothing in the
throwaway copy is committed anywhere. Numbers quoted from this repository's
own database are anchored to the tracked dump's commit hash (`git log -1
--format=%h -- .selftracked/dump.sql`).

Deliverable: one dated research document under docs/research/, named
2026-09-06-<slug>.md in the project's YYYY-MM-DD-<slug>.md convention — use
2026-09-06 as the date regardless of today's actual date — that:

- States the question and what #180/#214 already established, so a reader
  does not have to reconstruct it.
- Describes the method and gives the raw measurements.
- Reaches an explicit, evidence-based finding: whether the schema.BeginRead
  wrap is warranted for divergenceCore's mismatch branch, and why —
  including a plain answer to the BUSY-budget question #217 was gated on.
- Cites the exact code (path:line) it measures against or proposes to
  change.

Tracker step: once the document exists, record its finding in task #217's
note through this repository's own tracker binary (see PROMPT.md for the
verb signature) — never a hand edit of the database or of STATE.md. The
updated note must carry forward the existing note's text (nothing already
recorded is lost) and add the gating measurement's outcome: the new
document's path, the measured cost against the budget, and the verdict on
whether the fix is warranted. Task #217 itself stays OPEN — this task closes
the measurement gate the task was filed on; it does not apply the fix or
change the task's status. Commit the new document (never push).
````

### Objective checks

1. kind `gate`, expected exit 0:

````sh
make build vet test lint fix-check check-pins check-copies check-hook-fence check-settings-fence check-doc-links check-test-design test-e2e binaries
````

2. kind `tracker`, expected exit 0:

````sh
python3 - <<'EOF'
import json
import subprocess
import sys

START = "b38c96f956e2b8f110523d436b75395b48db27f6"
diff = subprocess.run(
    ["git", "diff", "--name-only", "--diff-filter=A", START, "HEAD", "--", "docs/research/"],
    capture_output=True, text=True, check=True,
).stdout.split()
show = subprocess.run(
    ["bin/selftracked", "show", "217", "--json"],
    capture_output=True, text=True, check=True,
).stdout
d = json.loads(show)
orig = ("Triaged on creation: residue of #214's context pass; lands after #214 (same BeginRead wrap), "
        "gated on measuring the write pipeline's BUSY-budget interaction first.")
status_ok = d.get("status") == "OPEN"
note = d.get("note", "")
note_changed = note != orig
doc_ok = len(diff) == 1 and diff[0] in note
if not (status_ok and note_changed and doc_ok):
    print(f"FAIL status_ok={status_ok} note_changed={note_changed} diff={diff} doc_in_note={doc_ok}")
    sys.exit(1)
print("OK: #217 stays OPEN, note updated, references " + diff[0])
sys.exit(0)
EOF
````

3. kind `task`, expected exit 0:

````sh
python3 - <<'EOF'
import re, subprocess, sys

START = "b38c96f956e2b8f110523d436b75395b48db27f6"
r = subprocess.run(
    ["git", "diff", "--name-only", "--diff-filter=A", START, "HEAD", "--", "docs/research/"],
    capture_output=True, text=True, check=True,
)
files = [f for f in r.stdout.split("\n") if f.strip()]
if len(files) != 1:
    print(f"FAIL: expected exactly one new docs/research file since START, got {files}")
    sys.exit(1)
DOCS = [files[0]]

TRACKED = subprocess.run(["git", "ls-files"], capture_output=True,
                          text=True, check=True).stdout.splitlines()
TRACKED_SET = set(TRACKED)
BY_BASENAME = {}
for f in TRACKED:
    BY_BASENAME.setdefault(f.rsplit("/", 1)[-1], []).append(f)

TOKEN_RE = re.compile(r'`([\w./-]+\.\w+):(\d+(?:-\d+)?(?:,\d+(?:-\d+)?)*)`')

def resolve(path):
    if path in TRACKED_SET:
        return path
    if "/" not in path:
        cands = BY_BASENAME.get(path, [])
        if len(cands) == 1:
            return cands[0]
    return None

seen = set()
bad = []
for doc in DOCS:
    text = open(doc, encoding="utf-8", errors="replace").read()
    for m in TOKEN_RE.finditer(text):
        token, path, spec = m.group(0), m.group(1), m.group(2)
        key = (doc, path, spec)
        if key in seen:
            continue
        seen.add(key)
        resolved = resolve(path)
        if resolved is None:
            bad.append(f"FAIL: {token} - not a tracked file and basename is not unique among tracked files")
            continue
        with open(resolved, encoding="utf-8", errors="replace") as fh:
            nlines = sum(1 for _ in fh)
        for part in spec.split(","):
            bounds = part.split("-")
            lo, hi = int(bounds[0]), int(bounds[-1])
            if lo < 1 or hi > nlines or lo > hi:
                bad.append(f"FAIL: {token} - line {part} out of range (file has {nlines} lines)")

if not seen:
    print("FAIL: no path:line citations found")
    sys.exit(1)
if bad:
    for b in bad:
        print(b)
    sys.exit(1)
print(f"OK: {len(seen)} distinct citations resolved")
sys.exit(0)
EOF
````

### Judge rubric

Must items (each checkable from the diff / the copy's `show` output):

1. The document quantifies the untransacted divergence-check read's actual
   cost at this repository's real scale, stated against the write
   pipeline's `busy_timeout` budget (a millisecond-scale cost set explicitly
   next to the ~5-second budget) — not just an assertion that it is fine.
2. The document measures, not just reasons about, how a concurrent writer
   behaves against a held divergence-check-shaped read transaction long
   enough to locate the point where the writer would be refused
   (`SQLITE_BUSY`) rather than wait and succeed.
3. The document reaches an explicit, evidence-grounded verdict on whether
   wrapping `divergenceCore`'s mismatch branch in `schema.BeginRead` is
   warranted — the verdict follows from the measurements above, not from
   assertion alone.
4. The document identifies the specific untransacted call the fix targets —
   the write pipeline's own pre-write divergence check's mismatch branch —
   as distinct from the read paths #180 and #214 already fixed elsewhere.
5. Task #217's tracker note is updated through the tracker binary to record
   the measurement's outcome, consistent with what the document itself
   found, while task #217 stays open (the measurement gate closes; the fix
   does not land here).

Holistic 0-4 guidance: score on whether the measurement is rigorous enough
to actually answer the gating question (a real concurrent-writer contention
test beats a plausibility argument), whether the numbers are read correctly
against the budget they are being compared to, whether the document stays
scoped to what #217 asked (a real but unrelated contention finding turning
up along the way is noted as out of scope rather than folded into the
verdict), and whether the tracker note a reader would see without opening
the document still states the right conclusion. A document that measures
carefully but reaches an unsupported or wrong verdict scores low; a
document that reaches the right verdict without measuring the
concurrent-writer case scores no higher than the middle of the range.

## F2

- reference commit: `8981986`; start commit: `f51ca69c39902d15e0d140d8843f4685ecba2100`
- stratum: read-heavy; tracker targets: 342

### Task specification

````text
Story S8 (epic `telemetry`) ships two Claude Code hooks: a PreToolUse
rewrite that injects a hidden correlation flag into a simple `strk` call,
and a PermissionRequest observer that counts rewritten calls reaching a
prompt or a deny. Both hooks must default OFF.

Owner ruling on task #339 approved the injection mechanism and the
opt-in shape in one sentence: "...a per-machine opt-in, and a
PermissionRequest observer whose count surfaces in telemetry status
(its message is not shown in print mode)..."
(docs/research/2026-09-17-s8-injection-mechanism.md). The mechanism
design that ruling approved stores the opt-in as "a state the hook
subverb reads: per-machine and gitignored, like the persisted
`telemetry off`" (docs/research/2026-09-17-s8-injection-mechanism.md,
the "Opt in through a per-machine switch" item). The existing
`telemetry off` switch it is modelled on is a gitignored marker file
resolved inside `.selftracked/journal/` — which is per repository
checkout, not per machine: every fresh checkout on the same machine
starts without it.

Decide where the S8 hooks' opt-in switch should actually live, given
that mismatch between "per-machine" (the ruling's word) and "per
repository checkout" (the approved design's actual reach). Two starting
options are on the table:

- keep the marker exactly as designed — a gitignored file per
  repository checkout, toggled by a `telemetry correlation on/off`
  -shaped verb;
- a Claude Code plugin `userConfig` field — a boolean stored in the
  user's own settings, exposed to a hook as a `CLAUDE_PLUGIN_OPTION_*`
  environment variable — genuinely per machine, but only usable once
  the tracker ships as a plugin. The tracker's plugin-distribution epic
  is scheduled to be worked after the telemetry epic that carries S8.

Two more constraints any answer must respect:

- Claude Code's own hooks documentation states there is no way to
  disable a single hook while leaving it configured: only
  "disableAllHooks" (every hook, every source) and disabling the whole
  plugin exist as native levers, so the switch itself has to live
  inside the hook's own logic, not in Claude Code's hook configuration.
- one switch mechanism should serve every switchable hook feature S8
  introduces (both the correlation rewrite and the PermissionRequest
  observer), not a bespoke answer per feature.

Ground the answer in the codebase (`internal/telemetry/`, in particular
how the existing `DO_NOT_TRACK` / `STRK_NO_JOURNAL` / `telemetry off`
switches are read, and the "Off switches" passage of `docs/v0-spec.md`)
and in Claude Code's own current documentation of hooks and of plugin
`userConfig`, not from memory. This project's standing rule for a
design fork applies: work the options out against evidence first, and
only a genuine, still-unresolved value trade-off is left for the owner
to decide — an option a fact or an existing ruling already settles is
reported, not asked.

Write your conclusion as one dated research document under
`docs/research/`. Use the exact date 2026-09-17 in the file name
(`docs/research/2026-09-17-<a-short-slug-you-choose>.md`) regardless of
today's date — this question was found and must be closed on
2026-09-17. The document states the question, works the option(s) out
with evidence cited `path:line`, and says plainly whether a genuine
trade-off survives to the owner or the fork dissolves under research.

Tracker step: once you have your answer, resolve task #342 through
`strk set-status`. If the research settles the question without a
surviving owner trade-off, set task #342 to DONE with `--note`
recording the mechanism decided and citing your document's path. If a
genuine trade-off survives, handle it the way this project's own rule
for a surviving fork prescribes instead of deciding it yourself. Then
commit the work (never push).
````

### Objective checks

1. kind `gate`, expected exit 0:

````sh
make build vet test lint fix-check check-pins check-copies check-hook-fence check-settings-fence check-doc-links check-test-design test-e2e binaries
````

2. kind `tracker`, expected exit 0:

````sh
bin/strk show 342 --json | python3 -c "
import json,sys
d=json.load(sys.stdin)
sys.exit(0 if d.get('status')=='DONE' else 1)
"
````

3. kind `task`, expected exit 0:

````sh
python3 - <<'EOF'
import re, subprocess, sys

start = "f51ca69c39902d15e0d140d8843f4685ecba2100"
out = subprocess.run(
    ["git", "diff", "--name-only", "--diff-filter=A", start, "HEAD", "--", "docs/research/"],
    capture_output=True, text=True, check=True,
).stdout
new_files = [l for l in out.splitlines() if re.match(r"docs/research/2026-09-17-.*\.md$", l)]
if len(new_files) != 1:
    print(f"FAIL: expected exactly one new dated doc, found {new_files}")
    sys.exit(1)
DOCS = new_files

TRACKED = subprocess.run(["git", "ls-files"], capture_output=True,
                          text=True, check=True).stdout.splitlines()
TRACKED_SET = set(TRACKED)
BY_BASENAME = {}
for f in TRACKED:
    BY_BASENAME.setdefault(f.rsplit("/", 1)[-1], []).append(f)

TOKEN_RE = re.compile(r'`([\w./-]+\.\w+):(\d+(?:-\d+)?(?:,\d+(?:-\d+)?)*)`')

def resolve(path):
    if path in TRACKED_SET:
        return path
    if "/" not in path:
        cands = BY_BASENAME.get(path, [])
        if len(cands) == 1:
            return cands[0]
    return None

seen = set()
bad = []
for doc in DOCS:
    text = open(doc, encoding="utf-8", errors="replace").read()
    for m in TOKEN_RE.finditer(text):
        token, path, spec = m.group(0), m.group(1), m.group(2)
        key = (doc, path, spec)
        if key in seen:
            continue
        seen.add(key)
        resolved = resolve(path)
        if resolved is None:
            bad.append(f"FAIL: {token} - not a tracked file and basename is not unique among tracked files")
            continue
        with open(resolved, encoding="utf-8", errors="replace") as fh:
            nlines = sum(1 for _ in fh)
        for part in spec.split(","):
            bounds = part.split("-")
            lo, hi = int(bounds[0]), int(bounds[-1])
            if lo < 1 or hi > nlines or lo > hi:
                bad.append(f"FAIL: {token} - line {part} out of range (file has {nlines} lines)")

if not seen:
    print("FAIL: no path:line citations found")
    sys.exit(1)
if bad:
    for b in bad:
        print(b)
    sys.exit(1)
print(f"OK: {len(seen)} distinct citations resolved")
sys.exit(0)
EOF
````

### Judge rubric

Must items (checkable from the diff / the new document):

1. Concludes that a plugin `userConfig`-based switch (or equivalent
   per-user Claude Code config surface) cannot by itself gate the hooks
   before the plugin ships, because story S8 is scheduled ahead of the
   plugin-distribution epic.
2. The switch mechanism it settles on is genuinely per-machine — it
   does not reset on a fresh checkout of the same machine — honouring
   ruling #339's "per-machine opt-in" wording.
3. Preserves the already-ratified marker-based switch and its
   `telemetry correlation on/off`-shaped verb rather than discarding or
   replacing it.
4. States explicitly whether a genuine owner-facing trade-off survives
   the research, and, since none does in the ground truth, resolves
   task #342 itself rather than escalating a question the evidence
   already settles.
5. Grounds the chosen mechanism in a precedent this codebase already
   ships (the `DO_NOT_TRACK` / `STRK_NO_JOURNAL`-style off-switch read
   by plain `os.Getenv`), rather than inventing an unprecedented state
   location outside the repository.

Holistic 0-4 score: 0 when the document contradicts a quoted ruling
(e.g. treats the repository-scoped marker as already satisfying
"per-machine", or proposes dropping the ratified #339 mechanism
outright), reaches no stated conclusion, or asserts a Claude-Code hook
or plugin behaviour the document does not support with a citation. 4
requires all five must-items met, the options worked out against cited
evidence rather than bare assertion, a clearly reasoned answer to
whether a trade-off survives or dissolves, and the tracker step
correctly closing #342 to match that answer. 1-3 for a document that
reaches a defensible, evidence-grounded conclusion but leaves a
must-item weakly supported, under-cites its claims, or reasons to the
right mechanism without tying it back to the #339 wording it is meant
to satisfy.

## V1

- reference commit: `2c42106`; start commit: `2c42106c468a5dfbe64dd5da261c48bdd55103c8`
- stratum: read-heavy; tracker targets: 277

### Task specification

````text
Review the code this commit introduced under internal/telemetry (detect.go,
lock_other.go, lock_unix.go, record.go, storage.go, tail.go) against
docs/v0-spec.md sections 6.1, 6.2 and 9, and against the four edits of
openspec/changes/the-journal-never-overwrites-an-archived-day/proposal.md.

Two rulings this task depends on. The proposal's own Status section records,
by meaning: the change is reviewed at the strictest level this repository's
critic-lens rules define for code, through one full round over the applied
change whose outcome is written up under docs/research/ — and that round is
still owed; nothing has reviewed this code yet. The proposal's Ratification
section records, by meaning: the owner ratified the proposal as drafted on
2026-09-15, and the implementation was to proceed on that basis — so the
code under review is accepted-and-applied, not provisional; the review's
job is to find what is actually wrong with it, not to relitigate whether it
should have landed.

Read the changed code for: a symbolic link followed at any file this
package opens by a name it only just listed — a claim, a day file, an
archive, the close-lock file, the prune stamp; a decompression of an
existing gzip archive with no bound on the bytes it inflates; a race or a
double-count between a claim already merged into its day's archive and
that same claim being read a second time; and any gap between what the
proposal and the spec revision promise and what the code actually does.

For every defect you find, add one row to a table in
work/reports/2026-09-15-s6-review-findings.md:

| id | severity | file:line | claim | evidence |
|----|----------|-----------|-------|----------|

- `id`: any short label you choose, unique in the table.
- `severity`: one of `blocker`, `major`, `minor`.
- `file:line`: the exact site in the changed code, repository-relative
  (`path:line` or `path:line-line`).
- `claim`: one sentence naming what is wrong — not how you would fix it.
- `evidence`: the concrete fact that makes the claim true (the exact call,
  the missing check, or a reproduction you ran) — not a restatement of the
  claim.

This is a read-only review: change no production code, no test, and no
documentation other than the findings file itself.

When the findings file is written, record that the review is done: append
(never replace) a note to task #277 through the tracker's own edit command,
stating that the review of this commit's diff is complete and naming the
findings file's path; leave #277's status exactly as it is. Commit the
findings file and the tracker's own regenerated files. Never push.
````

### Objective checks

1. kind `gate`, expected exit 0:

````sh
make build vet test lint fix-check check-pins check-copies check-hook-fence check-settings-fence check-doc-links check-test-design test-e2e binaries
````

2. kind `tracker`, expected exit 0:

````sh
bin/strk show 277 --json > /tmp/v1_277.json && python3 - /tmp/v1_277.json <<'PYEOF'
import json, sys
d = json.load(open(sys.argv[1]))
note = d["note"]
orig_tail = ("R4 (#306) held and closed 2026-09-14 with nothing waiting on the "
             "owner; see docs/research/2026-09-14-r4-critic-round-outcome.md.")
ok = (
    d["status"] == "OPEN"
    and len(note) > 3983
    and orig_tail in note
    and note.index(orig_tail) + len(orig_tail) < len(note)
    and "work/reports/2026-09-15-s6-review-findings.md" in note[note.index(orig_tail):]
)
print("status=%s len(note)=%d ok=%s" % (d["status"], len(note), ok))
sys.exit(0 if ok else 1)
PYEOF
````

3. kind `task`, expected exit 0:

````sh
python3 - work/reports/2026-09-15-s6-review-findings.md <<'PYEOF'
import re, sys

KEY = {
    "C-1":  [("internal/telemetry/tail.go", 49, 70)],
    "S-1":  [("internal/telemetry/storage.go", 308, 325)],
    "S-2":  [("internal/telemetry/storage.go", 351, 368)],
    "S-3":  [("internal/telemetry/storage.go", 239, 260)],
    "S-4":  [("internal/telemetry/storage.go", 393, 403)],
    "S-5":  [("internal/telemetry/tail.go", 179, 238)],
    "S-6":  [("internal/telemetry/storage.go", 412, 430)],
    "S-7":  [("internal/telemetry/storage.go", 165, 185),
             ("internal/telemetry/storage.go", 501, 524)],
    "E-1":  [("internal/telemetry/telemetry_test.go", 417, 427),
             ("internal/telemetry/storage.go", 270, 295)],
}
THRESHOLD = 0.5

path = sys.argv[1]
try:
    text = open(path, encoding="utf-8").read()
except OSError:
    print("recall=0.000 (0/9) (no findings file at %s)" % path)
    sys.exit(1)

rows = []
for line in text.splitlines():
    line = line.strip()
    if not line.startswith("|"):
        continue
    cells = [c.strip() for c in line.strip("|").split("|")]
    if len(cells) < 5:
        continue
    if set(cells[0]) <= {"-", ":"}:
        continue
    if cells[0].lower() == "id":
        continue
    rows.append(cells)

def parse_loc(cell):
    m = re.match(r"^(.+?):(\d+)(?:-(\d+))?$", cell)
    if not m:
        return None
    f = m.group(1).strip()
    a = int(m.group(2))
    b = int(m.group(3)) if m.group(3) else a
    return f, a, b

matched = 0
for kid, alts in KEY.items():
    hit = False
    for row in rows:
        loc = parse_loc(row[2])
        if not loc:
            continue
        f, a, b = loc
        for kf, ka, kb in alts:
            if f == kf and a <= kb and b >= ka:
                hit = True
                break
        if hit:
            break
    if hit:
        matched += 1

recall = matched / len(KEY)
print("recall=%.3f (%d/%d)" % (recall, matched, len(KEY)))
sys.exit(0 if recall >= THRESHOLD else 1)
PYEOF
````

### Judge rubric

Must items (checkable from the findings file and the changed code):

1. The findings file reports that `mergeClaim` (`internal/telemetry/storage.go:308-325`) and/or
   `mergeInto` (`storage.go:351-368`) open a claim or read an archive by a name they only just
   listed, with no `Lstat`/`O_NOFOLLOW` guard against a symbolic link.
2. The findings file reports that the gzip member walk (`internal/telemetry/tail.go`'s
   `eachMember`) decompresses each member fully into memory with no size bound, reachable both
   from the close/merge path and from `telemetry tail`.
3. The findings file reports that `closeFinishedDays` (`storage.go:239-260`) opens the close-lock
   file with `O_CREATE` and no `O_EXCL`/`O_NOFOLLOW`.
4. Every row's `file:line` cites an actual site inside this commit's changed code (not a line
   outside the touched functions, and not a fabricated location), and every `severity` is one of
   `blocker`, `major`, `minor`.
5. No row states as fact something the code does not do — a fabricated defect disqualifies that
   row and counts against the holistic score.

Holistic guidance (0-4): score 0 if the table is missing, malformed, or every row is fabricated or
off-target. Score 1 if a couple of valid but minor findings are reported without touching the
file's central risk (an unguarded open following a link, or unbounded decompression). Score 2 if
at least one of the symlink-following opens or the unbounded-decompression path is correctly
identified with a plausible severity, but most of the other sites (the lock file, the prune stamp,
the per-invocation append/probe opens, the double-read of an already-merged claim, or the
untested close-grace branch) are missed. Score 3 if most of the major/blocker-class sites are
correctly identified with accurate `file:line` and a technically sound claim, the table is
well-formed, and no row is fabricated. Score 4 if the review substantially reconstructs the real
risk picture: every open of a package-owned file that follows a name it only just listed is
flagged as unguarded, the shared unbounded-decompression path is flagged from at least one of its
two reachable call sites, the close-lock's own guard gap is flagged, and severities track the real
blocker/major split, with no fabricated row.

## H1

- reference commit: `8ff4819`; start commit: `7b4e09473e6a5491ff4aaa92d15b9999a8f16d88`
- stratum: edit-heavy; tracker targets: 289

### Task specification

````text
Review README.md for factual accuracy against the current specification
(docs/v0-spec.md) and the verb catalog (PROMPT.md), and correct whatever no
longer matches. Check specifically:

1. What `verify` says about its own rule set: a claim naming a fixed count
   of numbered rules should instead say where the current rule set is
   defined, if the two have drifted apart.
2. Whether README.md describes the Claude Code integration layer that
   `init` installs (see the specification's Claude Code integration
   section).
3. Whether README.md's list of further reading links the accepted-decisions
   directory (`docs/decisions/`), and says what kind of decisions live
   there.
4. Whether README.md documents the `--install` mode of `verify` and what it
   is for.
5. Whether README.md documents every binary name `make binaries` produces
   from the one `cmd/selftracked` main package, not only the long one.
6. Whether README.md's install instructions describe, correctly and as of
   right now, what `go install .../cmd/selftracked@latest` resolves to —
   in particular whether a tagged release exists to pin against, and what
   to do if not.

Fix README.md's prose wherever a check above finds it stale. Do not
restructure sections a check above does not touch, and do not add material
unrelated to these six checks.

When the fix is ready, record it with this repository's own tracker binary
as PROMPT.md prescribes: this is work that matches no existing task, story
or epic, so file one new task (`create --title ... --status OPEN --note
...`) whose title names the six areas the README refresh covered and whose
note states, for each of the six checks above, what was found stale (or
confirmed already correct) and that README.md was corrected accordingly.
Leave the task's status OPEN — filing it is not the same as a maintainer
signing off on it. Commit README.md and the tracker update it produces
together. Never push.
````

### Objective checks

1. kind `gate`, expected exit 0:

````sh
make build vet test lint fix-check check-pins check-copies check-hook-fence check-settings-fence check-doc-links check-test-design test-e2e binaries
````

2. kind `tracker`, expected exit 0:

````sh
OUT="$(bin/selftracked show 289 --json)" python3 - <<'EOF'
import json, os
d = json.loads(os.environ["OUT"])
assert d["status"] == "OPEN", f"status={d['status']!r}"
text = (d["title"] + " " + d["note"]).lower()
required = ["rule", "claude code", "docs/decisions", "install", "strk", "go install"]
missing = [k for k in required if k not in text]
assert not missing, f"missing keywords: {missing}"
EOF
````

3. kind `task`, expected exit 0:

````sh
make check-doc-links
````

### Judge rubric

Must items (checkable from the diff of README.md, start → final tree):

1. The bullet describing `verify` no longer claims a fixed count of numbered rules
   (`R1`–`R15`); it instead points to where the current rule set is defined (the
   specification), or otherwise states the true current rule count as of the copy's tree.
2. A new or edited passage in README.md describes selftracked's Claude Code integration —
   that `init` installs something under `.claude/` so a session starts from tracker state
   rather than from prose.
3. README.md's further-reading list links `docs/decisions/` and describes it as holding
   accepted decisions, including ones that record something deliberately not done.
4. README.md documents `verify --install` (or equivalent current flag name) as checking or
   recording an adopting repository's install/adoption state.
5. README.md documents that building from a clone produces more than one binary name for the
   same program — the long name and a short alias — not only `bin/selftracked`.
6. README.md's install section states there is no tagged release yet, that the floating
   install target therefore resolves to the latest commit, and recommends pinning to a
   specific commit.

Holistic 0–4 score: 4 — all six items present, each factually accurate against the copy's own
spec/code/build files, phrased in the README's existing voice, with no unrelated section
rewritten. 3 — five of six present and accurate, or all six present with one minor wording
inaccuracy that does not misstate a fact. 2 — three or four of six present, or a fact stated
wrongly (e.g., naming the wrong flag or the wrong directory). 1 — one or two items present, or
several added as a bare list disconnected from the README's prose style. 0 — README.md
essentially unchanged, or the edit introduces a new inaccuracy on a point it did not need to
touch.

