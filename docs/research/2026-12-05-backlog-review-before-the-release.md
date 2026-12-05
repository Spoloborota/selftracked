# Backlog review before the first release

Date: 2026-12-05. Object: the tracker and the tree at `63dd9e4`. The owner asked which unfinished functionality could be
taken before the release, in particular what would help follow the results of the work. Every open, parked and triage task,
the unfinished stories of the three active epics and both backlog epics were read. The review proposes; it starts no task
and changes no status. What the owner already ruled on 2026-12-04 (#512, #514, #515) is not reopened.

## What was measured

- **Journal (#508).** The current record shape holds about 7,400 records, 6 days with 100 or more. The task's trigger is
  ten such days or about 15,000 records, so it has not fired. About 6,100 of the records are hook calls; about 1,300 are
  agent calls, and every record comes from this repository, where the tracker is developed. The epic's goal names use "in
  real projects"; this data cannot answer that, however long it accumulates. `strk telemetry status` reports no drops.
- **Divergence refusals (#493).** No journal record of any shape carries the code `diverged`. The trigger has not fired.
- **Wrong guesses.** Agents still pass a story status to `list --status` (6 calls at the current shape) and try
  `story show` or `story list` (4). The refusal lists the legal values but does not say the word is a story status. The
  cost is one repeated call.
- **Slow payload scan (#471).** The trigger, a change to `plugin/scripts/pre-tool-use.sh`, fired on 2026-10-08 (`f2029c8`)
  and nobody picked the task up. Timed now: 0.5 s for a 100 KB command, 1.8 s for 200 KB, against a 5 s limit; a payload
  over the 256 KB bound skips the scan. The largest of 274,397 Bash commands in this machine's transcripts is 96 KB. The
  problem does not occur.
- **Approval line test (#470).** Already written by #511 (`7305658`), for both the add and the edit door; the record is stale.

## Records whose state is out of date

| Task | What is out of date |
|---|---|
| #470 | done by #511, still open and parked |
| #471 | its trigger passed; the measurement above says not to do it |
| #346 | parked until about 2026-11-09; the date has passed |
| #475, #257 | shown by `ready`, although what is left of both waits for the push |
| #507 | the plan is carried out except #351 |
| #282 | its trials are applied, withdrawn or dissolved; the last one waits on #279 |
| README badge | says Go 1.25+, `go.mod` says 1.26.0 |

## Proposal

**Before the release**

1. The vocabulary table (#297) alone, without the rest of `prior-alignment`: the names of verbs, statuses and links against
   GitHub Issues, Jira and Linear. It is the one part that gets dearer later: the README withholds compatibility promises
   only until the first tag, and a renamed status means a data migration. The owner left this epic unstarted on 2026-10-12.
2. A rehearsal of the whole adoption on another repository, including an import of its old records (#476, and the URL check
   of #443). The current plugin has never been taken through it. The record places it after the push because the plugin is
   installed from the published marketplace; doing it earlier needs a local release, which is the owner's decision.
3. The journal analysis (#508) after that use, on its data, not at the volume trigger.
4. The existing release sequence of #226: the sweep (#473), the self-audit (#474), the push, the first CI run (#438), the
   release candidate (#475), the tag.

**After the release:** the rest of `prior-alignment` (#279, #294, #295, #296, #298, #299, #485), led by the guesses real use
shows; dates in `epic show` (#64); the ADR discipline (#228); the import advisory (#249) if an import shows the need; the
anonymised aggregate (`telemetry-aggregate`) once there are other adopters; the interactive protocol (#61); Windows (#15);
the search and statistics verbs of spec section 17. Parked with a live trigger: #465, #477, #478, #493, #512.

**Not at all:** #471 (measured above); #284, a feature of the working environment and not of the tracker; #393, whose
duplicate labels a test already holds together; #310 and #311, risks the owner accepted on 2026-09-09, which as open tasks
only keep `process-review` from closing. #351 is not product work and does not belong in the release queue.

## Not checked

- Whether the adoption works end to end on another repository with the current plugin: that is item 2.
- How a local release would coexist with the development plugin and binary on one machine.
- The wording of the specification and the READMEs, apart from the badge: that is the sweep's object.
