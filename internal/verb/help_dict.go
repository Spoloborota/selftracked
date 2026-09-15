package verb

import "github.com/Spoloborota/selftracked/internal/cli"

// The path-dictionary and configuration subs' help (§6.1, the help surface).

var helpPathsLs = cli.Help{
	Summary: "the path dictionary: which class lives where",
	Group:   cli.GroupRead,
	Writes:  cli.WritesNo,
	Examples: []cli.Example{
		{Cmd: "strk paths ls", Out: "research -> docs/research the research notes"},
		{Cmd: "strk paths ls --json"},
	},
}

var helpPathsSet = cli.Help{
	Summary: "register a path class and its root",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "one path_dictionary row and one events row",
	Args: []cli.Arg{
		{Name: argClass, Gloss: glossClass},
		{Name: "ROOT", Gloss: "the repository-relative directory the class lives in"},
	},
	Notes: "  A root that overlaps another class's root, or that is not on disk yet, is\n" +
		"  still written, and stderr says so.\n",
	Examples: []cli.Example{
		{Cmd: `strk paths set research docs/research --note "the research notes"`, Out: "research -> docs/research"},
		{Cmd: "strk paths set scratch work --ephemeral"},
	},
}

var helpPathsMove = cli.Help{
	Summary: "re-root a path class, optionally moving files",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "the class's root; with --with-files, the directory moves too",
	Args: []cli.Arg{
		{Name: argClass, Gloss: glossClass},
		{Name: "NEWROOT", Gloss: "the repository-relative directory the class moves to"},
	},
	Notes: "  Without --with-files only the dictionary row changes, and stderr names\n" +
		"  where the files stayed.\n",
	Examples: []cli.Example{
		{Cmd: "strk paths move research docs/library --with-files", Out: "research: docs/research -> docs/library"},
	},
}

var helpConfigLs = cli.Help{
	Summary: "the configuration rows",
	Group:   cli.GroupRead,
	Writes:  cli.WritesNo,
	Examples: []cli.Example{
		{Cmd: "strk config ls", Out: "idle_days = 14"},
		{Cmd: "strk config ls --json"},
	},
}

var helpConfigSet = cli.Help{
	Summary: "set one configuration row",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "one meta row and one events row",
	Args: []cli.Arg{
		{Name: "<production_globs|...|adopt.hooks_mode>", Gloss: "the key to set; strk help refs lists every key"},
		{Name: "VALUE", Gloss: "the value, held to that key's own vocabulary"},
	},
	Examples: []cli.Example{
		{Cmd: "strk config set idle_days 30", Out: "idle_days = 30"},
		{Cmd: `strk config set production_globs "internal/** cmd/**"`},
	},
}
