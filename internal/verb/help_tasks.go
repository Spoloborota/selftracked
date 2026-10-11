package verb

import "github.com/Spoloborota/selftracked/internal/cli"

// The task-lifecycle subs' help (§6.1, the help surface). The values live
// here, not in the registrations, so a registration function stays short.

var helpCreate = cli.Help{
	Summary: "open a task",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What: "one tasks row and one events row; with --home, the task's home link and its events row;" +
		" with --depends or --relates, one task_links row and one events row each",
	Examples: []cli.Example{
		{Cmd: `strk create --title "Audit the help surface"`, Out: "#14"},
		{
			Cmd: `strk create --title "Rename the binary" --status OPEN --epic my-epic` +
				` --note "unblocks the release"`,
			Out: "#15",
		},
		{
			Cmd: `strk create --title "Survey the importers" --status OPEN --home research:importers.md`,
			Out: "#16",
		},
	},
}

var helpShow = cli.Help{
	Summary: "exactly one reference: a task, epic, story or artifact",
	Group:   cli.GroupRead,
	Writes:  cli.WritesNo,
	Args:    []cli.Arg{{Name: argRef, Gloss: "exactly one reference: " + refKinds}},
	Examples: []cli.Example{
		{Cmd: "strk show 14", Out: "#14 Audit the help surface [OPEN]"},
		{Cmd: "strk show epic:my-epic/S1"},
		{Cmd: "strk show " + exampleArtifact},
	},
}

var helpList = cli.Help{
	Summary: "tasks by status, epic, story, parked or labels",
	Group:   cli.GroupRead,
	Writes:  cli.WritesNo,
	Examples: []cli.Example{
		{Cmd: "strk list --status OPEN", Out: "#14 Audit the help surface [OPEN]"},
		{Cmd: "strk list --epic my-epic --parked"},
		{Cmd: "strk list --epic my-epic --story S1 --json"},
	},
}

var helpReady = cli.Help{
	Summary: "OPEN unparked tasks with no unfinished dependency",
	Group:   cli.GroupSession,
	Writes:  cli.WritesNo,
	Examples: []cli.Example{
		{Cmd: "strk ready", Out: "#15 Rename the binary [OPEN]"},
		{Cmd: "strk ready --epic my-epic --json"},
	},
}

var helpSetStatus = cli.Help{
	Summary: "move a task to another status",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "the task's status and note; with --dup-of, its duplicates link",
	Args: []cli.Arg{
		{Name: argID, Gloss: glossID},
		{Name: "<STATUS>", Gloss: "the status to move to; the agent contract holds the legal transitions"},
	},
	// The last sentence is the when-rule (amendment
	// `the-contract-says-when-a-link-is-made`), where PROMPT.md's `set-status`
	// line says it for the contract.
	Notes: "  DONE and WONT-DO need --note, and so does leaving IN-REVIEW (the owner's\n" +
		"  verdict). DUPLICATE needs --dup-of naming an older task. A terminal task\n" +
		"  goes back to OPEN through reopen, not set-status. A task that restates an\n" +
		"  older open task is DUPLICATE --dup-of <older>, recorded when it is found,\n" +
		"  never a note reading \"same as #14\".\n",
	Examples: []cli.Example{
		{Cmd: "strk set-status 14 OPEN", Out: "#14 NEEDS-TRIAGE -> OPEN"},
		{Cmd: `strk set-status 14 DONE --note "shipped in a1b2c3d"`, Out: "#14 OPEN -> DONE"},
		{Cmd: "strk set-status 16 DUPLICATE --dup-of 14", Out: "#16 OPEN -> DUPLICATE"},
	},
}

var helpReopen = cli.Help{
	Summary: "return a terminal task to OPEN, with a reason",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "the task's status and note; a DUPLICATE loses its duplicates link",
	Args:    []cli.Arg{{Name: argID, Gloss: "a DONE, WONT-DO or DUPLICATE task id: 14 or #14"}},
	Examples: []cli.Example{
		{Cmd: `strk reopen 14 --why "the fix did not hold"`, Out: "#14 reopened"},
	},
}

var helpPark = cli.Help{
	Summary: "defer a task with a reason",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "the task's parked reason",
	Args:    []cli.Arg{{Name: argID, Gloss: "an OPEN or NEEDS-TRIAGE task id: 14 or #14"}},
	Notes: "  A wait on another task is a depends edge (strk rel add), not a park:\n" +
		"  the task stays off ready until the other task is finished.\n",
	Examples: []cli.Example{
		{
			Cmd: `strk park 15 --why "waiting on the owner"`,
			Out: "#15 parked (leaves the ready frontier, keeps its status)",
		},
	},
}

var helpUnpark = cli.Help{
	Summary:  "bring a parked task back",
	Group:    cli.GroupWrite,
	Writes:   cli.WritesYes,
	What:     "clears the task's parked reason",
	Args:     []cli.Arg{{Name: argID, Gloss: glossID}},
	Examples: []cli.Example{{Cmd: "strk unpark 15", Out: "#15 unparked"}},
}

var helpEdit = cli.Help{
	Summary: "change a stored field of a task, epic or story",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "the fields given, on the row the reference names",
	Args: []cli.Arg{{
		Name:  argRef,
		Gloss: "a task 14, an epic epic:SLUG or a story epic:SLUG/SID; an artifact has no fields",
	}},
	Notes: "  Each kind takes its own flags and refuses the others: a task --title,\n" +
		"  --note or --append-note, --epic or --detach, --story; an epic --goal; a\n" +
		"  story --title, --dod. --detach clears the task's story with its epic.\n" +
		"  --consumes and --produces are refused everywhere: a story's inputs and\n" +
		"  outputs are linked artifacts. Statuses are never edited here.\n",
	Examples: []cli.Example{
		{Cmd: `strk edit 14 --title "Audit the help pages"`, Out: "#14 edited"},
		{Cmd: `strk edit epic:my-epic --goal "every sub has a page"`, Out: "epic:my-epic edited"},
		{Cmd: `strk edit epic:my-epic/S1 --dod "$ make test"`, Out: "epic:my-epic/S1 edited"},
	},
}
