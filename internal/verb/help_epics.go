package verb

import "github.com/Spoloborota/selftracked/internal/cli"

// The epic subs' help (§6.1, the help surface).

var helpEpicCreate = cli.Help{
	Summary: "open an epic with its goal",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "one epics row in BACKLOG and one events row",
	Args:    []cli.Arg{{Name: argSlug, Gloss: "the new epic's permanent slug, lowercase kebab-case: my-epic"}},
	Examples: []cli.Example{
		{Cmd: `strk epic create my-epic --goal "every sub has a help page"`, Out: "epic:my-epic [BACKLOG]"},
	},
}

var helpEpicActivate = cli.Help{
	Summary:  "make an epic ACTIVE",
	Group:    cli.GroupWrite,
	Writes:   cli.WritesYes,
	What:     "the epic's status",
	Args:     []cli.Arg{{Name: argSlug, Gloss: glossSlug}},
	Examples: []cli.Example{{Cmd: "strk epic activate my-epic", Out: "epic:my-epic -> ACTIVE"}},
}

var helpEpicPause = cli.Help{
	Summary: "pause an epic, with a reason",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "the epic's status and status note",
	Args:    []cli.Arg{{Name: argSlug, Gloss: glossSlug}},
	Examples: []cli.Example{
		{Cmd: `strk epic pause my-epic --why "waiting on the owner"`, Out: "epic:my-epic -> PAUSED"},
	},
}

var helpEpicDissolve = cli.Help{
	Summary: "dissolve an epic and its open stories",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "the epic's status and note, and each dissolved story with its worklog row",
	Args:    []cli.Arg{{Name: argSlug, Gloss: glossSlug}},
	Notes: "  Refused while a story is IN-PROGRESS or an open task is homed here, and on\n" +
		"  a CLOSED or DISSOLVED epic. Every PLANNED, READY or BLOCKED story is\n" +
		"  dissolved with the epic, each with its own worklog row.\n",
	Examples: []cli.Example{
		{Cmd: `strk epic dissolve my-epic --why "the goal moved elsewhere"`, Out: "epic:my-epic -> DISSOLVED"},
	},
}

var helpEpicShow = cli.Help{
	Summary:  "one epic: stories, criteria, artifacts and worklog",
	Group:    cli.GroupRead,
	Writes:   cli.WritesNo,
	Args:     []cli.Arg{{Name: argSlug, Gloss: glossSlug}},
	Examples: []cli.Example{{Cmd: "strk epic show my-epic"}, {Cmd: "strk epic show my-epic --json"}},
}

var helpEpicList = cli.Help{
	Summary:  "the epics, optionally only the ACTIVE ones",
	Group:    cli.GroupRead,
	Writes:   cli.WritesNo,
	Examples: []cli.Example{{Cmd: "strk epic list"}, {Cmd: "strk epic list --active --json"}},
}

var helpEpicClose = cli.Help{
	Summary: "close an ACTIVE or PAUSED epic once nothing blocks it",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "the epic's status and close date, and each runnable criterion's evidence",
	Args:    []cli.Arg{{Name: argSlug, Gloss: glossSlug}},
	Notes: "  The close checks six conditions and refuses with every one that fails:\n" +
		"  (1) every story DONE or DISSOLVED; (2) each story's last episode terminal;\n" +
		"  (3) every runnable criterion is approved on this machine (strk criteria\n" +
		"  approve) and passes now, and every other one is met;\n" +
		"  (4) no open task homed here; (5) every DONE story has a DONE worklog row\n" +
		"  with commits; (6) at least two stories. A BACKLOG epic never ran: dissolve\n" +
		"  it instead.\n",
	Examples: []cli.Example{{Cmd: "strk epic close my-epic"}},
}
