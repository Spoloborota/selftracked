package verb

import (
	"errors"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// The amendment `a-corpus-is-data-not-documentation`. The md-table reader does
// not read markdown: it reads lines, and it strips leading whitespace before
// deciding what each one is, so a document that DOCUMENTS the corpus format
// imported as a corpus — an illustration became a row, at exit 0, with a
// counts line that agreed with itself. In the worklog those rows cannot be
// withdrawn by any verb, which is why the door closes rather than warns.
//
// Every hostile corpus below is built at run time, so no tracked file in this
// repository holds a shape the reader must refuse.

// fencedCorpus is shape 1 of the ruling: a document of prose whose single
// fenced block holds a heading and a data row. Measured to import at exit 0
// with `1 task(s)` before the pre-pass landed.
const fencedCorpus = "How to write a corpus.\n" +
	"\n" +
	"```markdown\n" +
	"## tasks\n" +
	"| title | status |\n" +
	"| --- | --- |\n" +
	"| an illustrative task | OPEN |\n" +
	"```\n"

// lawfulCorpus is fencedCorpus with the fence removed and nothing else: the
// control that proves the fence, and not the prose, is the discriminator.
const lawfulCorpus = "How to write a corpus.\n" +
	"\n" +
	"## tasks\n" +
	"| title | status |\n" +
	"| --- | --- |\n" +
	"| an illustrative task | OPEN |\n"

// The amendment an-html-comment-is-data-to-the-reader. A renderer prints a
// fenced block and prints an indented one; for an HTML comment it prints
// nothing at all, which makes it the strongest of the three ways an author
// says "this is not content" — and the reader had no concept of it, so the
// invisible block imported as data at exit 0.
//
// commentCorpus is the ruling's own shape and the comment twin of
// fencedCorpus: the same document with the fence swapped for a comment.
// Measured to import at exit 0 with 1 task(s) before this arm landed.
const commentCorpus = "How to write a corpus.\n" +
	"\n" +
	"<!--\n" +
	"## tasks\n" +
	"| title | status |\n" +
	"| --- | --- |\n" +
	"| an illustrative task | OPEN |\n" +
	"-->\n"

// requireHiddenRecordRefusal is the shared oracle: the reader refuses at the
// pre-pass, with `format` at exit 1, and the message names the construct, the
// side of the pair (heading or row) and the 1-based line.
func requireHiddenRecordRefusal(t *testing.T, err error, want ...string) {
	t.Helper()

	if err == nil {
		t.Fatal("a record hidden in a code block or an HTML comment must be refused")
	}
	var coded *cli.CodedError
	if !errors.As(err, &coded) || coded.Status != refusal {
		t.Fatalf("§6.1 makes this a domain refusal at exit 1, got %v", err)
	}
	if coded.Code != "format" {
		t.Errorf("code = %q, want \"format\" — the token every reader-level fault carries", coded.Code)
	}
	for _, w := range want {
		if !strings.Contains(coded.Message, w) {
			t.Errorf("the refusal must read %q, got %q", w, coded.Message)
		}
	}
}

// TestImportRefusesHiddenRecords walks the hostile shapes the rulings name,
// plus the ones the state machine's own termination behaviour turns on, at
// the unit level where the message shape is the assertion. The comment
// shapes arrived with the amendment an-html-comment-is-data-to-the-reader;
// the fenced and indented ones with a-corpus-is-data-not-documentation.
func TestImportRefusesHiddenRecords(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		doc  string
		want []string
	}{
		// Shape 1: the fenced-only document.
		"a fenced heading": {
			fencedCorpus,
			[]string{
				`section heading "## tasks" at line 4 is inside a fenced code block`,
				"so a fenced example imports as data",
			},
		},
		// Shape 2: a fenced row inside a real section. The lawful heading is
		// read first, so the pipe row is what the refusal names.
		"a fenced row inside a real section": {
			"## tasks\n" +
				"| title | status |\n" +
				"| --- | --- |\n" +
				"| a real task | OPEN |\n" +
				"\nThe row below is only an example of the shape.\n\n" +
				"```\n" +
				"| an example row | OPEN |\n" +
				"```\n",
			[]string{`pipe row "| an example row | OPEN |" at line 9 is inside a fenced code block`},
		},
		// Shape 4: the indented block, and its tab variant — the reader's
		// TrimSpace treats the two alike.
		"a four-space-indented heading": {
			"Prose.\n\n    ## tasks\n    | title | status |\n    | --- | --- |\n    | an indented example | OPEN |\n",
			[]string{
				`section heading "## tasks" at line 3 is inside an indented code block`,
				"so an indented example imports as data",
			},
		},
		"a tab-indented heading": {
			"Prose.\n\n\t## tasks\n\t| title | status |\n\t| --- | --- |\n\t| a tabbed example | OPEN |\n",
			[]string{`section heading "## tasks" at line 3 is inside an indented code block`},
		},
		// The fence that never closes: everything after it is inside the block.
		"an unclosed fence": {
			"```markdown\nnot closed\n\n## tasks\n| title |\n| --- |\n| a task |\n",
			[]string{`section heading "## tasks" at line 4 is inside a fenced code block`},
		},
		// The close-LENGTH rule: a three-backtick line inside a four-backtick
		// block is content, so the outer block never closed. Reading any run of
		// three or more as a toggle would let this import green.
		"a shorter inner run does not close the fence": {
			"````\n```\n## tasks\n| title |\n| --- |\n| a task |\n````\n",
			[]string{`section heading "## tasks" at line 3 is inside a fenced code block`},
		},
		// The close-CHARACTER rule, the other dimension of the same close.
		"a backtick run does not close a tilde fence": {
			"~~~\n```\n## tasks\n| title |\n| --- |\n| a task |\n~~~\n",
			[]string{`section heading "## tasks" at line 3 is inside a fenced code block`},
		},
		// The comment shapes. The ruling's own: a document of prose whose
		// single HTML comment holds a heading and a data row.
		"a commented heading": {
			commentCorpus,
			[]string{
				`section heading "## tasks" at line 4 is inside an HTML comment`,
				"so a commented-out example imports as data",
			},
		},
		// A lawful section read first, so the commented illustration below it
		// is what the refusal names.
		"a commented row inside a real section": {
			"## tasks\n" +
				"| title | status |\n" +
				"| --- | --- |\n" +
				"| a real task | OPEN |\n" +
				"\n<!--\n" +
				"| an example row | OPEN |\n" +
				"-->\n",
			[]string{`pipe row "| an example row | OPEN |" at line 7 is inside an HTML comment`},
		},
		// The comment that never closes runs to the end of the file, exactly
		// as an unclosed fence does.
		"an unclosed comment": {
			"Prose.\n\n<!--\nnever closed\n\n## tasks\n| title |\n| --- |\n| a task |\n",
			[]string{`section heading "## tasks" at line 6 is inside an HTML comment`},
		},
		// The closing line is INSIDE the block it closes: a close tested
		// before the line was checked would import this row.
		"the closing line is itself a pipe row": {
			"<!--\nHow a row is written:\n| a task | OPEN | -->\n" +
				"\n## tasks\n| title | status |\n| --- | --- |\n| a real task | OPEN |\n",
			[]string{`pipe row "| a task | OPEN | -->" at line 3 is inside an HTML comment`},
		},
		// The indentation boundary's admitting side: three spaces still open
		// the comment. Its four-space twin belongs to the precedence test,
		// where it names the indented block instead.
		"a three-space-indented comment opener": {
			"Prose.\n\n   <!--\n## tasks\n| title | status |\n| --- | --- |\n| a task | OPEN |\n   -->\n",
			[]string{`section heading "## tasks" at line 4 is inside an HTML comment`},
		},
		// Line endings decide nothing: the opener's prefix test and the
		// closer's substring test cannot see a trailing \r, and the
		// recognizers' TrimSpace erases it. Its own subtest rather than a
		// variation on a comment shape, so a failure is unambiguous.
		"a CRLF comment-wrapped heading": {
			strings.ReplaceAll(commentCorpus, "\n", "\r\n"),
			[]string{`section heading "## tasks" at line 4 is inside an HTML comment`},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := parseMdTable([]byte(tc.doc))
			requireHiddenRecordRefusal(t, err, tc.want...)
		})
	}
}

// TestHiddenRecordPrecedenceRunsBothWays pins the interaction in both
// directions at once, so neither an early state exit nor a stuck-open state is
// discovered after the fact: whichever construct opened first owns the lines,
// and the construct the message names is the one the author must go and find.
func TestHiddenRecordPrecedenceRunsBothWays(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ doc, want string }{
		// The indent opened first; the fence line inside it opened nothing.
		"a fence inside an indented block": {
			"Prose.\n\n    ```\n    ## tasks\n    | title |\n    | --- |\n    | a task |\n",
			`section heading "## tasks" at line 4 is inside an indented code block`,
		},
		// The fence opened first; the indented lines inside it are fence
		// content, and the refusal fires at the fence's close rule rather than
		// at a dedent.
		"an indent inside a fenced block": {
			"```\n    indented, and still fence content\n## tasks\n| title |\n| --- |\n| a task |\n```\n",
			`section heading "## tasks" at line 3 is inside a fenced code block`,
		},
		// The fence opened first; the comment marker inside it opened nothing.
		// A comment state that opened here would name the comment instead.
		"a comment marker inside a fenced block": {
			"```\n<!--\n## tasks\n| title |\n| --- |\n| a task |\n```\n",
			`section heading "## tasks" at line 3 is inside a fenced code block`,
		},
		// The comment opened first; the fence line inside it is comment text.
		"a fence marker inside a comment": {
			"<!--\n```\n## tasks\n| title |\n| --- |\n| a task |\n-->\n",
			`section heading "## tasks" at line 3 is inside an HTML comment`,
		},
		// The comment opened first; a four-space line inside it is comment
		// text and not an indented block of its own.
		"an indented line inside a comment": {
			"<!--\n    ## tasks\n    | title |\n    | --- |\n    | a task |\n-->\n",
			`section heading "## tasks" at line 2 is inside an HTML comment`,
		},
		// The indent opened first: at four spaces the marker is indented
		// content, so the new start condition never steals that door.
		"a comment opener inside an indented block": {
			"Prose.\n\n    <!--\n    ## tasks\n    | title |\n    | --- |\n    | a task |\n",
			`section heading "## tasks" at line 4 is inside an indented code block`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := parseMdTable([]byte(tc.doc))
			requireHiddenRecordRefusal(t, err, tc.want)
		})
	}
}

// TestHiddenRecordRefusalIsBounded: the quoted line is corpus-supplied text,
// so it is clipped at the door's 40-rune bound. The expectation is spelled by
// the independent oracle, never by calling the function under test.
func TestHiddenRecordRefusalIsBounded(t *testing.T) {
	t.Parallel()
	row := "| " + strings.Repeat("q", 500) + echoPayloadTail + " |"
	_, err := parseMdTable([]byte("```\n" + row + "\n```\n"))
	requireHiddenRecordRefusal(t, err, `pipe row "`+boundedCut(row)+`" at line 2`)
	if strings.Contains(err.Error(), echoPayloadTail) {
		t.Error("the echoed line arrived whole: the payload past the bound reached the message")
	}
}

// TestLawfulCorporaStillImport is the over-detection regression. The rule is
// about a line's POSITION in a block, never about its content, so a table
// whose cells hold backticks or the word `code` is untouched — and one to
// three spaces of leading whitespace stay admitted, which is CommonMark's own
// ATX allowance and what the existing fixtures rely on.
func TestLawfulCorporaStillImport(t *testing.T) {
	t.Parallel()
	for name, doc := range map[string]string{
		"the control the fenced shape was cut from": lawfulCorpus,
		"backticks and the word code inside cells": "## tasks\n" +
			"| title | note |\n| --- | --- |\n| a `code` task | see ``` in the guide |\n",
		"three spaces of leading whitespace": "   ## tasks\n" +
			"   | title | status |\n   | --- | --- |\n   | a task | OPEN |\n",
		"a fence carrying no record at all": "```go\nfmt.Println(\"hi\")\n```\n\n" +
			"## tasks\n| title | status |\n| --- | --- |\n| a task | OPEN |\n",
		// The comment's over-detection guard. A closed one-line comment owns
		// only its own line.
		"a closed one-line comment before the section": "<!-- a note -->\n\n" +
			"## tasks\n| title | status |\n| --- | --- |\n| a task | OPEN |\n",
		"a comment carrying no record at all": "<!--\na note about the format,\nspanning two lines\n-->\n\n" +
			"## tasks\n| title | status |\n| --- | --- |\n| a task | OPEN |\n",
		// A close marker with nothing open closes nothing, in prose and in a
		// cell alike: the rule is about a line's position in a block, never
		// about a string appearing in it.
		"an arrow in prose": "A note about --> arrows.\n\n" +
			"## tasks\n| title | status |\n| --- | --- |\n| a task | OPEN |\n",
		"an arrow inside a lawful cell": "## tasks\n" +
			"| title | status |\n| --- | --- |\n| a --> b | OPEN |\n",
		// The start condition's anchoring: opensComment tests the line's
		// first non-space bytes, so a marker arriving mid-cell opens nothing.
		// An unanchored Contains would refuse this lawful row.
		"an opener inside a lawful cell": "## tasks\n" +
			"| title | status |\n| --- | --- |\n| a <!-- b | OPEN |\n",
		// Precedence's green half: the fence owned the marker, so nothing is
		// open once the fence closes. This is the one shape where a wrong
		// precedence turns a lawful corpus into a refusal.
		"a comment marker inside a fence that closes": "```\n<!--\n```\n\n" +
			"## tasks\n| title | status |\n| --- | --- |\n| a task | OPEN |\n",
		// A corpus a Windows editor wrote is still a corpus: the green half
		// of the line-ending pin whose red half is in the refusal table.
		"a lawful CRLF corpus": strings.ReplaceAll(lawfulCorpus, "\n", "\r\n"),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c, err := parseMdTable([]byte(doc))
			if err != nil {
				t.Fatalf("a lawful corpus must still parse: %v", err)
			}
			if len(c.Tasks) != 1 {
				t.Fatalf("tasks = %d, want 1: %+v", len(c.Tasks), c.Tasks)
			}
		})
	}
}

// TestListContinuationRefusesLoudly is the accepted false positive, asserted
// rather than avoided: a four-space list continuation is an indented code
// block to any block-level parser that does not become a markdown parser, so
// the ruling's cost is a corpus that used to import at `2 task(s)` and now
// refuses. What the test pins is the refusal's QUALITY — the construct and the
// line number that point the author at the single dedent that repairs it.
func TestListContinuationRefusesLoudly(t *testing.T) {
	t.Parallel()
	doc := "## tasks\n" +
		"| title | status |\n" +
		"| --- | --- |\n" +
		"| a real task | OPEN |\n" +
		"\n- and the rest of the backlog:\n\n" +
		"    | a continuation task | OPEN |\n"
	_, err := parseMdTable([]byte(doc))
	requireHiddenRecordRefusal(t, err,
		`pipe row "| a continuation task | OPEN |" at line 8 is inside an indented code block`)
}

// TestJSONReaderIgnoresCodeBlocks: the rule sits INSIDE the md-table reader
// and not above the reader selection, which is the opposite of the empty-corpus
// and UTF-8 file checks — a code block is a markdown construct the JSON reader
// has no concept of, so a check above the selection would be a rule about a
// format only one reader parses.
func TestJSONReaderIgnoresCodeBlocks(t *testing.T) {
	t.Parallel()
	body := `{"tasks":[{"title":"a task quoting ` + "```" + `, <!-- and --> and a\n    four-space line"}]}`
	c, err := parseJSON([]byte(body))
	if err != nil {
		t.Fatalf("the JSON reader must be untouched by the md-table rule: %v", err)
	}
	if len(c.Tasks) != 1 {
		t.Fatalf("the JSON value did not survive verbatim: %+v", c.Tasks)
	}
	// An HTML comment is a construct the JSON reader has no concept of either,
	// so its markers ride through the value like the backticks beside them.
	for _, marker := range []string{"```", "<!--", "-->"} {
		if !strings.Contains(c.Tasks[0].Title, marker) {
			t.Errorf("the JSON value lost %q: %+v", marker, c.Tasks)
		}
	}
}

// TestImportRefusesHiddenRecordsWholeBatch is the assertion the exit code
// cannot make. A refusal that fired after a partial insert would leave exactly
// the unwithdrawable worklog rows this rule exists to prevent, so each shape is
// run against a real instance and the serialized store is compared byte for
// byte — which covers every column the verb would have touched without naming
// them one by one.
func TestImportRefusesHiddenRecordsWholeBatch(t *testing.T) {
	for name, tc := range map[string]struct {
		body string
		want []string
	}{
		"the fenced-only document": {
			fencedCorpus,
			[]string{`section heading "## tasks" at line 4 is inside a fenced code block`},
		},
		// Both rows are rejected, the lawful one included: the batch is
		// refused whole.
		"a fenced row beside a lawful one": {
			"## tasks\n| title | status |\n| --- | --- |\n| a real task | OPEN |\n" +
				"\n```\n| an example row | OPEN |\n```\n",
			[]string{`pipe row "| an example row | OPEN |" at line 7`},
		},
		// Shape 3, the unwithdrawable case: a genuine IN-PROGRESS episode for
		// S1 and a fenced illustration of "how a DONE episode is written",
		// which §6.2's materialization rule read as the story's LAST episode
		// and settled the status on.
		"a fenced worklog row": {
			"## epics\n| slug | goal |\n| --- | --- |\n| demo | a goal |\n" +
				"\n## worklog\n| epic | story | state | note |\n| --- | --- | --- | --- |\n" +
				"| demo | S1 | IN-PROGRESS | started |\n" +
				"\nHow a DONE episode is written:\n\n```\n" +
				"| demo | S1 | DONE | finished |\n```\n",
			[]string{`pipe row "| demo | S1 | DONE | finished |" at line 14`},
		},
		// The same unwithdrawable shape through the comment door: the block a
		// renderer prints nothing for settled the story's status.
		"a commented worklog row": {
			"## epics\n| slug | goal |\n| --- | --- |\n| demo | a goal |\n" +
				"\n## worklog\n| epic | story | state | note |\n| --- | --- | --- | --- |\n" +
				"| demo | S1 | IN-PROGRESS | started |\n" +
				"\nHow a DONE episode is written:\n\n<!--\n" +
				"| demo | S1 | DONE | finished |\n-->\n",
			[]string{`pipe row "| demo | S1 | DONE | finished |" at line 14 is inside an HTML comment`},
		},
		// Both rows are rejected, the lawful one included.
		"a commented row beside a lawful one": {
			"## tasks\n| title | status |\n| --- | --- |\n| a real task | OPEN |\n" +
				"\n<!--\n| an example row | OPEN |\n-->\n",
			[]string{`pipe row "| an example row | OPEN |" at line 7 is inside an HTML comment`},
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := gitRepo(t)
			seedImportTarget(t, dir)
			wantDump, wantState := derivedPair(t, dir)

			requireHiddenRecordRefusal(t, importCorpus(t, dir, "corpus.md", tc.body, true), tc.want...)
			requireUnchanged(t, dir, wantDump, wantState)
			// Shape 3's own assertions beyond the exit code, read off the
			// store as the refusal left it: no worklog row, and no story the
			// illustration could have materialized.
			gotDump, _ := derivedPair(t, dir)
			if strings.Contains(gotDump, "'S1'") || strings.Contains(gotDump, "INSERT INTO worklog") {
				t.Error("a row the corpus only illustrated reached the store")
			}
		})
	}
}

// The control the whole-batch test needs: the same document without its fence
// imports, so the refusals above are the pre-pass speaking and not a corpus
// that was malformed anyway.
func TestTheDefencedCorpusStillImports(t *testing.T) {
	dir := gitRepo(t)
	seedImportTarget(t, dir)

	if err := importCorpus(t, dir, "corpus.md", lawfulCorpus, true); err != nil {
		t.Fatalf("the de-fenced control must import: %v", err)
	}
	dumpText, _ := derivedPair(t, dir)
	if !strings.Contains(dumpText, "an illustrative task") {
		t.Error("the control corpus inserted no task")
	}
}
