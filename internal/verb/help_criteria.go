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
		"  command, and adding one approves its text on this machine (see\n" +
		"  criteria approve). Any other criterion is owner-attested through\n" +
		"  criteria met.\n",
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
		"  its evidence, and a failure exits 1. A runnable criterion this machine has\n" +
		"  not approved stops the check before anything runs (code unapproved, the\n" +
		"  unapproved seqs listed; criteria approve is the door); the record itself\n" +
		"  unusable is code record. Owner-attested criteria are counted, not judged.\n" +
		"  On a CLOSED or DISSOLVED epic the commands still run and nothing is\n" +
		"  recorded.\n",
	Examples: []cli.Example{{Cmd: "strk criteria check my-epic"}},
}

var helpCriteriaEdit = cli.Help{
	Summary: "replace a criterion's text and clear its attestation",
	Group:   cli.GroupWrite,
	Writes:  cli.WritesYes,
	What:    "the criterion's text; its met flag, evidence and commits are cleared",
	Args:    criterionPairArgs,
	Notes:   "  A runnable replacement is approved on this machine as it is stored.\n",
	Examples: []cli.Example{
		{
			Cmd: "strk criteria edit my-epic 1 --text '$ make test-e2e'",
			Out: "criterion 1 edited; met and evidence cleared",
		},
	},
}

var helpCriteriaApprove = cli.Help{
	Summary: "approve a runnable criterion's text on this machine",
	Group:   cli.GroupRepo,
	Writes:  cli.WritesNo,
	Args:    criterionPairArgs,
	Notes: "  A runnable criterion ('$ ' prefix) runs here only once this machine\n" +
		"  approved its exact text. criteria add and criteria edit approve what they\n" +
		"  store; this verb approves a criterion that arrived another way (load,\n" +
		"  import, a teammate's commit). T must byte-equal the stored text, as epic\n" +
		"  show prints it, trailing whitespace included (code mismatch otherwise;\n" +
		"  not-runnable for an owner-attested one; usage for the bare prefix, whose\n" +
		"  door is criteria edit). The approvals live in one plain-text file under\n" +
		"  the git common directory, keyed by the text's digest: never tracked,\n" +
		"  never in the dump, shared by this clone's worktrees. No tracker row and\n" +
		"  no event are written, so a CLOSED epic is no refusal, and a repeat\n" +
		"  answers 'already approved'. Outside git: exit 2 when git is absent,\n" +
		"  code git when it refuses; a record that is not a regular file is code\n" +
		"  record. Never add this verb to a permission allow list: the dialog is\n" +
		"  where a human sees the command.\n",
	Examples: []cli.Example{
		{Cmd: "strk criteria approve my-epic 1 --text '$ make test'", Out: "criterion 1 approved"},
	},
}
