package verb

import (
	"strings"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// The relation, trail and artifact subs' help (§6.1, the help surface).

var helpRelAdd = cli.Help{
	Summary: "record a relation between two tasks",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "one relation row between the two tasks",
	Args: []cli.Arg{
		{Name: argID, Gloss: glossRelFrom},
		{
			Name:  "<depends|relates|supersedes>",
			Gloss: "the relation type; 15 depends 14 keeps #15 off ready until #14 is finished",
		},
		{Name: argID, Gloss: glossRelTo},
	},
	// The when-rule (amendment `the-contract-says-when-a-link-is-made`): the
	// page says when the edge is the thing to write, where PROMPT.md's `rel`
	// line says it for the contract.
	Notes: "  depends is ordering: the first id stays off ready until the second is\n" +
		"  finished. Record ordering between tasks as this edge, never as\n" +
		"  \"after #14\" prose in a note. relates is context with no ordering;\n" +
		"  supersedes means the newer task replaces the older one's intent.\n" +
		"  depends reads as \"blocked by\": a parent task depends on each of its\n" +
		"  sub-tasks. There is no blocks type and no parent type.\n",
	Examples: []cli.Example{
		{Cmd: `strk rel add 15 depends 14 --note "needs the audit first"`, Out: "#15 depends #14"},
	},
}

var helpRelRm = cli.Help{
	Summary: "remove a relation between two tasks",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "removes one relation row",
	Args: []cli.Arg{
		{Name: argID, Gloss: glossRelFrom},
		{Name: "<type>", Gloss: "depends, relates or supersedes, as the relation was added"},
		{Name: argID, Gloss: glossRelTo},
	},
	Examples: []cli.Example{{Cmd: "strk rel rm 15 depends 14", Out: "removed #15 depends #14"}},
}

var helpRelTree = cli.Help{
	Summary: "the direct relations of one task, both directions",
	Group:   cli.GroupRead,
	Writes:  cli.WritesNo,
	Args:    []cli.Arg{{Name: argID, Gloss: glossID}},
	Examples: []cli.Example{
		{Cmd: "strk rel tree 15", Out: "#15 depends #14 needs the audit first"},
	},
}

var helpRelCycles = cli.Help{
	Summary:  "every depends or supersedes cycle in the tracker",
	Group:    cli.GroupRead,
	Writes:   cli.WritesNo,
	Examples: []cli.Example{{Cmd: "strk rel cycles", Out: "no cycles"}},
}

var helpLog = cli.Help{
	Summary: "the event trail of one reference",
	Group:   cli.GroupRead,
	Writes:  cli.WritesNo,
	Args:    []cli.Arg{{Name: argRef, Gloss: "one reference: " + refKinds}},
	Examples: []cli.Example{
		{Cmd: "strk log 14 --limit 3"},
		{Cmd: "strk log epic:my-epic/S1 --json"},
	},
}

var helpLink = cli.Help{
	Summary: "attach an artifact, or archive or unarchive one",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "the artifact and its link row, or the artifact's archived flag",
	Args: []cli.Arg{
		{
			Name:  argTarget + " | archive | unarchive",
			Gloss: "the task, epic or story to attach to, or the word that picks the archive form",
		},
		{Name: argArtifact, Gloss: glossArtifact},
	},
	Synopses: []string{
		"link <id|epic:SLUG|epic:SLUG/SID> <class[@scope]:relpath> --role R [--note N] [--json]",
		"link archive <artifact-ref> [--force] [--json]",
		"link unarchive <artifact-ref> [--json]",
	},
	Notes: "  The first argument decides the form: the words archive and unarchive are\n" +
		"  never a reference. --role is required by the first form and refused by\n" +
		"  the other two; --force is accepted only by link archive, where it archives\n" +
		"  an artifact that is still a task's, an epic's or a story's home.\n" +
		"  --note is optional on the first form and refused by the other two: free\n" +
		"  prose about the link, which show prints after the role. It is also kept\n" +
		"  on the artifact when this call registers it; an artifact already\n" +
		"  registered keeps its own note.\n" +
		"  A story's inputs and outputs are links on the story (epic:SLUG/SID):\n" +
		"  inputs grounding, origin-research, evidence; outputs output, report, adr.\n" +
		"  roles: " + strings.Join(linkRoles, ", ") + "\n",
	Examples: []cli.Example{
		{
			Cmd: "strk link 14 " + exampleArtifact + " --role evidence",
			Out: "linked 14 " + exampleArtifact + " (evidence)",
		},
		{
			Cmd: "strk link epic:plugin-distribution/S3 " + exampleArtifact + " --role grounding",
			Out: "linked epic:plugin-distribution/S3 " + exampleArtifact + " (grounding)",
		},
		{
			Cmd: "strk link archive research:2026-01-01-superseded.md --force",
			Out: "archived research:2026-01-01-superseded.md",
		},
		{
			Cmd: "strk link unarchive research:2026-01-01-superseded.md",
			Out: "unarchived research:2026-01-01-superseded.md",
		},
	},
}

var helpUnlink = cli.Help{
	Summary: "detach an artifact from a task, epic or story",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "removes the link row; the artifact row stays",
	Args: []cli.Arg{
		{Name: argTarget, Gloss: glossTarget},
		{Name: argArtifact, Gloss: glossArtifact},
	},
	Examples: []cli.Example{
		{Cmd: "strk unlink 14 " + exampleArtifact, Out: "unlinked 14 " + exampleArtifact},
	},
}
