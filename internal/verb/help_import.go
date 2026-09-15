package verb

import "github.com/Spoloborota/selftracked/internal/cli"

// The import verb's help (§6.1, the help surface).

var helpImport = cli.Help{
	Summary: "backfill paths, epics, stories, tasks and worklog rows",
	Group:   cli.GroupRepo,
	Writes:  cli.WritesYes,
	What:    "every row the corpus holds, in one transaction",
	Notes: "  --legacy relaxes three inputs and nothing else: synthesized timestamps,\n" +
		"  legacy: commit values and terminal states.\n",
	Examples: []cli.Example{
		{Cmd: "strk import --file corpus.json"},
		{Cmd: "strk import --file backlog.md --format md-table --legacy"},
	},
}
