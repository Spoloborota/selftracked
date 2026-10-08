# #482: telemetry data quality audit (story S11)

Date: 2026-10-08. Task #482, epic `telemetry`, story S11: how valid and
complete the journal and its trace join are, what the telemetry design
intended and whether each intended function works today, which defects
distort an analysis, and what prior-alignment's story S6 will need.
Method: four fresh-context researchers, one per direction (the twelve
candidate findings of #482; the design's intended functions, run against
throwaway trackers under `TMPDIR`; tracker records and documents whose
premise may have moved; prior-alignment's questions to the data), then
the main loop re-derived every journal figure and every citation below;
the stream figures (findings 4, 5, 9, 10, 11, 12 and the span counts of
section 4) are the first researcher's, from #355's extract method
(`docs/research/2026-10-08-355-journal-second-analysis.md`, Appendix A). Read-only:
no tracker write, nothing opened the tracker database, the local
OpenTelemetry stream was read with identity attributes dropped.

Windows: **W** is #377's record set, 2026-09-28T10:40:51Z to
2026-10-08T19:46:45Z (7782 records); **J** is every journal file on disk,
read between 2026-10-08T23:30Z and 23:35Z (22 day files, 12,298 records
at 23:35Z, shapes 1-4); the open day file grows with every call, so a
rerun moves J's totals by a few dozen.

## 1. Answer

The journal mostly does what its design intended: every function listed
under "Works" in section 3 was run and works, three items differ from the
design, and section 8 lists what was not run. The data
is valid for the questions asked so far, with a handful of measured
defects; four of them are cheap to cure in the record itself and one is
a gap between the specification's wording and the code (section 4).
Nothing in the binary has to change before prior-alignment S6 can run;
what S6 needs first lives on the analysis side (section 6).

## 2. The twelve candidate findings of #482, re-verified

Where a figure differs from #482's note (findings 2, 10, 11 and 12; the
note said "9 of 34 sessions" for 12), the figure below is the revision.

| # | Finding | Verdict | Measured |
|---|---|---|---|
| 1 | A help page's topic is not recorded | TRUE | `strk help create` is recorded as verb `<help>` with no positional (`internal/cli/dispatch.go:168-171`); 5351 `<help>` records in J, none with a positional; `strk create --help` keeps its verb, as §6.1 says |
| 2 | Caller attribution depends on each hook setting `STRK_CALLER` | TRUE, cause found | 247 `caller=claude` `<help>` records on 2026-10-03 between 08:29 and 09:59Z, 2 marked `hook`. Commit 3b4b06b (2026-10-03T10:12:05Z) added the mark to the version gate's `--version` call (`plugin/scripts/version-gate.sh`); every other hook-run call is marked today, but marking stays opt-in per script with no check |
| 3 | The gate's `--version` call is most of the journal | TRUE, ruled | 4406 of 7782 records in W; left as is (`docs/research/2026-10-08-481-verifier-review-outcome.md`, "The named risk") |
| 4 | What an agent typed lives only in the stream | PARTLY | Every record carries verb, subverb, positionals and flag values (§6.1, `docs/v0-spec.md:3129-3130`); only token order, pipes and the compound command around the call are lost, by ruling J-2 (`argv` on refusals only). The stream cuts the `tool_result` text in about 22 % of Bash calls; the span's `full_command` is complete |
| 5 | The stream has no retention rule and carries identity attributes | TRUE, handed off | About 3.5 GB in 15 files since 2026-09-08. The 180-day rule was ruled 2026-09-28 and handed to the receiver's own project (#376, DONE); the installed receiver still deletes nothing; no file is due before 2027-03-07. Analyses drop identity attributes at extraction |
| 6 | Every analysis is ad hoc scripts | TRUE, by decision | §17 defers the built-in loader "until the record shape has stopped moving" (`docs/v0-spec.md:6212-6213`) |
| 7 | One repository, which develops the tool | TRUE | One repository basename in all J records; test traffic of the tool's own development is mixed with use |
| 8 | Workarounds are visible only in the stream | TRUE, inherent | A pipe after `strk`, a read of the dump or `STATE.md` happens outside the binary |
| 9 | The per-turn view depends on each `tool_result` being exported | PARTLY | 133 of 13,833 Bash spans (1.0 %) have no `tool_result` event |
| 10 | Records without trace context or without a span | TRUE, small | 7 bare `<help>` records without `TRACEPARENT`, 6 spans never reached the stream; 13 of 2298 agent records in W (0.6 %); cause not identified |
| 11 | SessionStart records carry no trace context | PARTLY | 37 of 47 sessions' first hook `prime` has none; of 23 records whose session key differs from their span's session, 20 are nested `claude -p` runs |
| 12 | Agents run `prime` themselves although the hook primes | TRUE | In 16 of 35 sessions, always after the hook's; the working contract says "**Start every session with `prime`**" (`plugin/skills/selftracked/references/PROMPT.md:59`) |

## 3. The design's intended functions, run

Run in throwaway trackers under `TMPDIR` with the `strk` of this
repository's working tree at 4658514. **Works:** one shape-4 record per
invocation with all eight groups; the derived level (an `ERROR` record
produced on purpose); the session key's two sources; `corr` digests
recomputed and matched, malformed `TRACEPARENT` values rejected as §6.1
says; fail-open — seven verbs under a read-only journal directory and
under a journal path replaced by a regular file, stdout, stderr and exit
byte-identical to a control run; `DO_NOT_TRACK`, `STRK_NO_JOURNAL` and
`telemetry off` create no directory; day rotation, gzip of finished days,
a merge as an extra gzip member, the 8 MiB per-file cap with `capped` in
`telemetry status`, the 180-day prune, modes 750/600; `telemetry
status|on|off|path|clear|tail`; `argv` clipped to 40 runes on refusals.

**Absent by decision** (§17, `docs/v0-spec.md:6208-6220`): the aggregate
layer (`telemetry export --redact`, `telemetry report`, now epic
`telemetry-aggregate`), the built-in loader, a debug tier, the record of
a call refused before it ran.

**Not as intended:**

- **Recorded values are not bounded.** The design study bounded
  positionals at 120 runes and flag values at 200, with `*_clipped`
  markers (`docs/research/2026-09-03-journal-schema-and-loader.md:232-234`);
  §6.1 says "Every field is bounded by the schema, never by the data"
  (`docs/v0-spec.md:3151-3152`); the code clips only `argv`
  (`internal/cli/dispatch.go:129-130`). In J, 511 recorded values exceed
  200 runes, the longest a `--note` of 15,056. The gap was first named in
  `docs/research/2026-09-14-journal-logging-problems.md:171-176`; story
  S7 took up only the `argv` half.
- **`touched` never lists `criterion` or `link`** (#360). `touchedOf`
  types an entity by its events row (`internal/verb/telemetry.go:395-418`):
  a criteria event's entity is its epic, a link event's is its target.
  465 shape-2+ records carry `touched` pairs: task, story, epic, config;
  `criterion` and `link` 0. No analysis has used the field.
- **`caller` reads `tty` when stdout is `/dev/null`**: the test is "stdout
  is a character device" (`internal/telemetry/detect.go:86`). J holds no
  `tty` record (hook 6855, claude 5430, other 5), so no data is affected.

## 4. Defects found beyond #482's list

| Defect | Measured | Cost to an analysis |
|---|---|---|
| Start time to the second only | 1810 of 2340 agent records of shapes 3-4 share their session and second with another record | Call order inside a burst is unknowable from the journal; section 3 of #355's "next call after a refusal" needed `pid` as a tie-break |
| A development binary names no revision | `inv.build` is `0.0.0-dev` (`internal/version/version.go:6`) on 9529 of the 9530 records of shapes 2+ (the other reads `0.1.0`) | Records cannot be split by the code that wrote them: before and after the help redesign, or a test binary from an installed one |
| Hook records sit under Agent and interaction spans | 2619 and 2373 of 5484 hook records in W | The join must keep Bash-parented spans only; the rule lives in #355's prose, not in any reusable script |
| The first record of a session is the hook's | 39 of 46 session keys in W, in file order | "First call of a session" needs the caller filter |

## 5. Records whose premise moved

- **#356** (a record when a day's file first reaches the cap): parked
  until #355 measured day sizes against the cap. Measured over J: the
  largest day file is 2026-10-03, 1,514,867 bytes, 18.06 % of
  8,388,608 (`internal/telemetry/storage.go:81`). The owner's ruling
  of 2026-09-27, recorded in #356's tracker note, already says "dissolve
  if no real day nears the cap".
- **#360**: section 3; its options are in
  `docs/research/2026-09-27-telemetry-residue-options.md`. Closed by
  question 1(e) below, or WONT-DO with the same evidence (0 of 465) if the
  owner declines (e).
- **#402** (the entity-state reference has no card for the journal): its
  title names revision 49 and amendments 3.147-3.158; the reference is
  now at revision 51 and the specification at 3.194, with 3.148 retired
  and the hook parts of 3.147 and 3.157 gone (spec 3.192-3.194). The pass
  is smaller than its title says: the card describes shape 4, trace
  context alone, no correlation hook.
- §17's deferral "until `PermissionDenied` is observed" was read as stale
  by one researcher; refuted — it waits on the harness event, not on the
  retired hook, and the owner ratified keeping it (#481 outcome,
  "Adjudication").
- The S8 research documents (2026-09-17) and question Q7 of
  `docs/research/2026-09-28-s9-record-shape-options.md` describe a hook
  that no longer exists; they are dated records and stay as written.

## 6. What prior-alignment S6 will ask of the data

| Question | Answerable today | Gap |
|---|---|---|
| Do real refusals fall in the classes the harness's wrong attempts fall in? | Partly: 38 usage refusals in five classes (#355 section 3) | The harness (S1) does not exist; no shared class vocabulary between the corpus and the journal |
| Was a feature unused because its occasion never came, or because it was not found? | No | The journal sees calls, not situations: needs a labelled sample of sessions |
| Which help page did an agent read before a correct call? | Partly | Finding 1 |
| Is a pattern use or the tool's own development? | Partly | Finding 7 and the missing revision (section 4) |
| Workaround signatures | Partly, lower bounds | Inherent to the journal; regex over stream text |
| Other models and repositories | No | One repository until adopters exist; S6 states that scope |

What S6 needs first is analysis-side and belongs to prior-alignment: a
shared vocabulary of situations and guess classes for the corpus and the
journal, a split of development traffic from use, a labelled sample of
sessions, and the intent behind each of the 38 refusals. Findings 1 and
the revision stamp make the split and the help question answerable from
the journal alone.

## 7. Questions put to the owner

1. **One §6.1 amendment, record shape 5**, carrying: (a) the help topic
   recorded as the `<help>` record's positionals; (b) start time in
   milliseconds; (c) a development binary's VCS revision beside `build`;
   (d) positionals and flag values clipped at 200 runes with a clipped
   marker, so §6.1's "bounded by the schema" holds; (e) `criterion` and
   `link` dropped from the `touched` set, closing #360. Recommended: all
   five. The review form follows `.claude/critic-lenses.md` section 0 or
   the owner's verifier option of #481.
2. **A gate that every `strk` call in a plugin hook script or generated
   git hook sets `STRK_CALLER=hook`** — finding 2's 247 misread records
   came from one unmarked call, and the regression is silent.
   Recommended: yes, with question 1's code.
3. **#356**: WONT-DO, reopened when a day file passes 4 MiB (the trigger
   #481 set for the gate's records). Recommended.
4. **#402**: kept, re-worded to the current revisions, done last in S11
   after question 1's amendment so the card is written once. Recommended.
5. **Prior-alignment's prerequisites** (section 6) and finding 12's
   contract sentence: one backlog task under prior-alignment carrying
   them as input, not worked now. Recommended.

Left as is, with the reason: finding 3 (ruled); finding 5 (handed off,
nothing due before 2027-03-07); findings 8, 9, 10 and 11 (inherent to
the stream or under 1 %, filtered in analysis); the `tty` reading of
`/dev/null` (no record affected); the built-in loader (deferred until
the shape stops moving, which question 1 moves once more).

## 8. Not checked

- Concurrent appends, a killed close's stale-claim recovery, a full disk,
  platforms without file locks; the `path` and `artifact` `touched`
  types were not produced in a test run.
- Why 6 spans never reached the stream; why agents re-run `prime` beyond
  the contract's sentence.
- The 2026-10-01 `<help>` burst call by call; transcripts before
  2026-09-27 were not searched for telemetry doubts.
- Signatures S-20 to S-30 of the intended-use catalogue.
