package verb

import "github.com/Spoloborota/selftracked/internal/cli"

// The session, gate and journal subs' help (§6.1, the help surface). The
// telemetry family writes only gitignored journal state, so none of it
// carries the write marker; neither does gate skip-mark, whose marker file is
// gitignored too.

var helpPrime = cli.Help{
	Summary:  "the session-start read: state, ready work, warnings",
	Group:    cli.GroupSession,
	Writes:   cli.WritesNo,
	Examples: []cli.Example{{Cmd: "strk prime"}, {Cmd: "strk prime --json"}},
}

var helpStale = cli.Help{
	Summary: "linked files that changed under unfinished work",
	Group:   cli.GroupSession,
	Writes:  cli.WritesNo,
	Notes: "  Without --since the diff is against HEAD, so uncommitted changes count.\n" +
		"  With --quiet nothing is printed, and anything stale exits 1.\n",
	Examples: []cli.Example{{Cmd: "strk stale"}, {Cmd: "strk stale --since HEAD~3 --quiet"}},
}

var helpState = cli.Help{
	Summary:  "regenerate the tracked STATE.md (no row changes)",
	Group:    cli.GroupSession,
	Writes:   cli.WritesYes,
	What:     "STATE.md only; no tracker row",
	Examples: []cli.Example{{Cmd: "strk state", Out: "wrote .selftracked/STATE.md"}},
}

var helpGateSkipMark = cli.Help{
	Summary: "record that the pre-commit gate was skipped",
	Group:   cli.GroupRepo,
	Writes:  cli.WritesNo,
	Notes: "  The pre-commit hook runs it when STRK_SKIP=1. It writes the gitignored\n" +
		"  .selftracked/skip-pending marker and never opens the database; the next\n" +
		"  write verb, or load, converts the marker into a gate-skip event.\n",
	Examples: []cli.Example{
		{Cmd: "strk gate skip-mark", Out: "gate skip recorded; the next write converts it to a gate-skip event"},
	},
}

var helpTelemetryStatus = cli.Help{
	Summary: "whether the journal is on, writable and capped",
	Group:   cli.GroupJournal,
	Writes:  cli.WritesNo,
	Notes: "  Prints enabled, disabled_by, writable, capped, dropped (records the\n" +
		"  writer could not append, today and since the journal was cleared), path\n" +
		"  and claude_without_trace, one per line; a trace_warning line follows when\n" +
		"  the journal is on, this call carries a trace context, today's file holds\n" +
		"  caller=claude records and none of them carries one.\n",
	Examples: []cli.Example{
		{Cmd: "strk telemetry status"},
		{Cmd: "strk telemetry status --json"},
	},
}

var helpTelemetryOn = cli.Help{
	Summary: "turn the invocation journal on",
	Group:   cli.GroupJournal,
	Writes:  cli.WritesNo,
	Notes: "  DO_NOT_TRACK or STRK_NO_JOURNAL in the environment still keeps the\n" +
		"  journal off; the text form then adds a disabled_by line naming it,\n" +
		"  and --json answers enabled: false.\n",
	Examples: []cli.Example{{Cmd: "strk telemetry on", Out: "telemetry: on"}},
}

var helpTelemetryOff = cli.Help{
	Summary:  "turn the invocation journal off",
	Group:    cli.GroupJournal,
	Writes:   cli.WritesNo,
	Notes:    "  The switch is a gitignored marker inside the journal directory.\n",
	Examples: []cli.Example{{Cmd: "strk telemetry off", Out: "telemetry: off"}},
}

var helpTelemetryPath = cli.Help{
	Summary:  "print the journal directory, relative",
	Group:    cli.GroupJournal,
	Writes:   cli.WritesNo,
	Examples: []cli.Example{{Cmd: "strk telemetry path", Out: ".selftracked/journal"}},
}

var helpTelemetryClear = cli.Help{
	Summary: "delete the journal's data files, naming each one",
	Group:   cli.GroupJournal,
	Writes:  cli.WritesNo,
	Notes:   "  The off marker and the journal directory stay.\n",
	Examples: []cli.Example{
		{Cmd: "strk telemetry clear"},
		{Cmd: "strk telemetry clear --json"},
	},
}

var helpTelemetryTail = cli.Help{
	Summary: "print recent journal records, filtered",
	Group:   cli.GroupJournal,
	Writes:  cli.WritesNo,
	Notes:   "  Records print as the JSON lines they are stored as, oldest first.\n",
	Examples: []cli.Example{
		{Cmd: "strk telemetry tail --since 2026-09-01 --verb prime --limit 5"},
		{Cmd: "strk telemetry tail --json"},
	},
}
