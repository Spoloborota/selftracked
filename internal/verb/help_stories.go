package verb

import "github.com/Spoloborota/selftracked/internal/cli"

// The story and worklog subs' help (§6.1, the help surface).

// storyArgs are the SLUG SID positionals every story transition takes. The
// gloss of SLUG says that the pair may also be given as one token.
var storyArgs = []cli.Arg{
	{Name: argSlug, Gloss: glossSlug + "; or the whole story as epic:SLUG/SID in place of the pair"},
	{Name: argSID, Gloss: glossSID},
}

var helpStoryShow = cli.Help{
	Summary: "one story: what show epic:SLUG/SID prints",
	Group:   cli.GroupRead,
	Writes:  cli.WritesNo,
	Args:    storyArgs,
	Examples: []cli.Example{
		{Cmd: "strk story show my-epic S1"},
		{Cmd: "strk story show epic:my-epic/S1"},
	},
}

var helpStoryAdd = cli.Help{
	Summary:  "add a story to an epic",
	Group:    cli.GroupWrite,
	Writes:   cli.WritesYes,
	What:     "one PLANNED stories row with the next free story id",
	Args:     []cli.Arg{{Name: argSlug, Gloss: glossSlug}},
	Examples: []cli.Example{{Cmd: `strk story add my-epic --title "Write the sub pages"`}},
}

var helpStoryReady = cli.Help{
	Summary:  "move a PLANNED story to READY",
	Group:    cli.GroupWrite,
	Writes:   cli.WritesYes,
	What:     "the story's status",
	Args:     storyArgs,
	Examples: []cli.Example{{Cmd: "strk story ready my-epic S1", Out: "epic:my-epic/S1 -> READY"}},
}

var helpStoryStart = cli.Help{
	Summary:  "start a READY story",
	Group:    cli.GroupWrite,
	Writes:   cli.WritesYes,
	What:     "the story's status and an IN-PROGRESS worklog row",
	Args:     storyArgs,
	Notes:    "  One story per epic may be IN-PROGRESS at a time.\n",
	Examples: []cli.Example{{Cmd: "strk story start my-epic S1", Out: "epic:my-epic/S1 -> IN-PROGRESS"}},
}

var helpStoryBlock = cli.Help{
	Summary: "block a story, naming what blocks it",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "the story's status and blocked reason, and a BLOCKED-ON-OWNER worklog row",
	Args:    storyArgs,
	Notes:   "  Applies from PLANNED, READY or IN-PROGRESS.\n",
	Examples: []cli.Example{
		{Cmd: `strk story block my-epic S1 --reason "which summary wording?"`, Out: "epic:my-epic/S1 -> BLOCKED"},
	},
}

var helpStoryUnblock = cli.Help{
	Summary: "unblock a story, naming what cleared it",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "the story's status back to READY; the resolution is recorded in its event",
	Args:    storyArgs,
	Notes: "  Applies from BLOCKED. No worklog row is added, so the story's last\n" +
		"  BLOCKED-ON-OWNER row stays: the status is the current state, the worklog\n" +
		"  is history.\n",
	Examples: []cli.Example{
		{
			Cmd: `strk story unblock my-epic S1 --resolution "PO: the shorter wording"`,
			Out: "epic:my-epic/S1 -> READY",
		},
	},
}

var helpStoryDone = cli.Help{
	Summary: "close a story with the evidence that proves it",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "the story's status and a DONE worklog row with its commits, gate and review",
	Args:    storyArgs,
	Notes: "  Applies from IN-PROGRESS. --commits takes one of three forms: a sha of 7-40\n" +
		"  hex digits, <sha>..<sha>, or legacy: <why>.\n",
	Examples: []cli.Example{
		{
			Cmd: `strk story done my-epic S1 --commits a1b2c3d..e4f5a6b --gate "make test"` +
				` --review "review of the sub pages"`,
			Out: "epic:my-epic/S1 -> DONE",
		},
	},
}

var helpStoryDissolve = cli.Help{
	Summary: "dissolve a story, with a reason",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "the story's status and a DISSOLVED worklog row",
	Args:    storyArgs,
	Examples: []cli.Example{
		{Cmd: `strk story dissolve my-epic S2 --why "folded into S1"`, Out: "epic:my-epic/S2 -> DISSOLVED"},
	},
}

var helpWorklogAdd = cli.Help{
	Summary: "record a V-row or a correction row",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "one worklog row at the epic's next seq",
	Args:    []cli.Arg{{Name: argSlug, Gloss: glossSlug}},
	Notes: "  Two forms only: a V-row (--story V-N) on a CLOSED epic, or a correction\n" +
		"  (--story SID --corrects N) that repeats the corrected row's state. Episode\n" +
		"  rows belong to the story verbs.\n",
	Examples: []cli.Example{
		{
			Cmd: `strk worklog add my-epic --story V-1 --state DONE --note "validated after the close"`,
			Out: "worklog row appended to my-epic",
		},
		{
			Cmd: `strk worklog add my-epic --story S1 --state DONE --corrects 4 --note "the gate was make test"`,
			Out: "worklog row appended to my-epic",
		},
	},
}
