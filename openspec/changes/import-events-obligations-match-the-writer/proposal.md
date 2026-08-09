# Change: import's events-row obligations are broader, narrower, and less deterministic than stated

Status: **accepted** · ratified 2026-08-09 by the owner (task #100) · applied rev 3.53 (stabilization S6) · raised 2026-07-27 by the phase-2 second-pass
divergence audit (epic `stabilization`, story S5; the second-pass audit
document under docs/research/ carries the finding and its adjudication)
· review tier FULL (plan §5, D-EP7) · owner ratification pending.

## Proposal (adjudicated second-pass finding)

Target: docs/v0-spec.md §10 "Importer obligations" bullet (the "an import events row is written per terminal entity ... the per-epic import events row's detail" sentence) and the §5 verb-table `import` row's per-epic-events clause; docs/v0-entity-state-reference.md §6.5 field 5 and the §10.1 "Events obligations" row transcribe the spec and follow once the spec lands.

Delta, three parts. State the task-side emission the importer actually owes — one `import` events row per imported task, not only terminal ones, since §5's preamble already obliges every imported row to be events-marked and a backdated non-terminal task is otherwise indistinguishable from a genuine old one; the two sentences currently read as competing closed enumerations. Qualify "per-epic": one row for each epic that is terminal or received worklog rows, walked in slug order, a single row when both apply, empty detail when a terminal epic received none — the present wording promises a row for every imported epic and two rows for a terminal-and-worklogged one, neither of which happens, and R12 is unaffected because it matches on entity and event and never reads detail. Bound the determinism claim: the date-source map is keyed on the epic's worklog seq, which continues from the instance's existing high-water, so "two imports of the same file byte-agree" holds on a fresh instance but not on a re-import into an instance already carrying that epic's rows. Separate follow-up, outside this amendment: on such a re-import the importer inserts duplicate worklog rows with no dedupe, no warning, and a green verify.

## Evidence anchor

internal/verb/import_insert.go:592-594, re-read this run, unconditional at the top level of `for _, t := range tasks` (:563-596), no status guard: "events = append(events, Event{ / Entity: ref.TaskRef(id), Event: evImport, / Detail: fmt.Sprintf(\"import %s (date:%s)\", status, t.source),". Also re-read this run: :677-685 (`need` seeded from `epicTerminal[e.Status]`, then unioned with `for slug := range sourceMap`), :693-695 (`Detail: strings.Join(sourceMap[slug], \" \")`), :644-656 (`base, err := maxSeq(...)`; `seq := base + int64(i) + 1`; that seq feeds `sourceMap`), and internal/rules/rules.go:310-314 (R12 matches entity+event, never detail).
