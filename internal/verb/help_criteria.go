package verb

import "github.com/Spoloborota/selftracked/internal/cli"

// The criteria subs' help (§6.1, the help surface).

// criterionPairArgs are the SLUG SEQ positionals of criteria met and edit.
var criterionPairArgs = []cli.Arg{{Name: argSlug, Gloss: glossSlug}, {Name: argSeq, Gloss: glossSeq}}

var helpCriteriaAdd = cli.Help{
	Summary: "add a criterion to an epic",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "one epic_criteria row at the epic's next seq",
	Args:    []cli.Arg{{Name: argSlug, Gloss: glossSlug}},
	Notes: "  A criterion that starts with '$ ' is runnable: criteria check runs the\n" +
		"  command. Any other criterion is owner-attested through criteria met.\n",
	Examples: []cli.Example{
		{Cmd: "strk criteria add my-epic --text '$ make test'", Out: "criterion added to epic:my-epic"},
		{
			Cmd: `strk criteria add my-epic --criterion "the owner signs the review"`,
			Out: "criterion added to epic:my-epic",
		},
	},
}

var helpCriteriaMet = cli.Help{
	Summary: "attest a non-runnable criterion met, with evidence",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "the criterion's met flag, evidence and cited commits",
	Args:    criterionPairArgs,
	Notes: "  A runnable criterion is refused: criteria check is its only judge.\n" +
		"  --commits is optional and takes the RANGE forms story done takes.\n",
	Examples: []cli.Example{
		{Cmd: `strk criteria met my-epic 2 --evidence "signed in the review"`, Out: "criterion 2 met"},
	},
}

var helpCriteriaCheck = cli.Help{
	Summary: "run the runnable criteria and record the results",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "each runnable criterion's evidence, and one events row",
	Args:    []cli.Arg{{Name: argSlug, Gloss: glossSlug}},
	Notes: "  Each runnable criterion runs through sh -c; its PASS or FAIL line becomes\n" +
		"  its evidence, and a failure exits 1. Owner-attested criteria are counted,\n" +
		"  not judged. On a CLOSED or DISSOLVED epic the commands still run and\n" +
		"  nothing is recorded.\n",
	Examples: []cli.Example{{Cmd: "strk criteria check my-epic"}},
}

var helpCriteriaEdit = cli.Help{
	Summary: "replace a criterion's text and clear its attestation",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "the criterion's text; its met flag, evidence and commits are cleared",
	Args:    criterionPairArgs,
	Examples: []cli.Example{
		{
			Cmd: "strk criteria edit my-epic 1 --text '$ make test-e2e'",
			Out: "criterion 1 edited; met and evidence cleared",
		},
	},
}
