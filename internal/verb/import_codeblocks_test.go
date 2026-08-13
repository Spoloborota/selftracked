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

// requireHiddenRecordRefusal is the shared oracle: the reader refuses at the
// pre-pass, with `format` at exit 1, and the message names the construct, the
// side of the pair (heading or row) and the 1-based line.
func requireHiddenRecordRefusal(t *testing.T, err error, want ...string) {
	t.Helper()

	if err == nil {
		t.Fatal("a record hidden in a code block must be refused")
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

// TestImportRefusesHiddenRecords walks the four shapes the ruling names, plus
// the two the state machine's own termination behaviour turns on, at the unit
// level where the message shape is the assertion.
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
	body := `{"tasks":[{"title":"a task quoting ` + "```" + ` and a\n    four-space line"}]}`
	c, err := parseJSON([]byte(body))
	if err != nil {
		t.Fatalf("the JSON reader must be untouched by the md-table rule: %v", err)
	}
	if len(c.Tasks) != 1 || !strings.Contains(c.Tasks[0].Title, "```") {
		t.Fatalf("the JSON value did not survive verbatim: %+v", c.Tasks)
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
