package verb

import (
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// md-table section headers (§6.2): one H2 per entity kind, each followed by
// exactly one GFM pipe table. The nested criteria/increments arrays are
// JSON-only, so md-table omits them.
const (
	secPaths   = "paths"
	secEpics   = "epics"
	secStories = "stories"
	secTasks   = "tasks"
	secWorklog = "worklog"

	// minPipeRows is the smallest table that carries data columns: a header
	// row and its `--- | ---` separator. Fewer means no table.
	minPipeRows = 2

	// minFenceRun is CommonMark's shortest code fence, indentLead its
	// indented-code-block trigger, and commentOpen/commentClose the two
	// markers of an HTML comment — the three constructs the pre-pass
	// tracks.
	minFenceRun  = 3
	indentLead   = "    "
	commentOpen  = "<!--"
	commentClose = "-->"
)

// hiddenConstruct names one of the three constructs a corpus can hide a
// record in: a fenced code block, an indented one, or an HTML comment.
// Both fields carry their article, the refusal being a sentence.
type hiddenConstruct struct{ block, example string }

var (
	fencedBlock   = hiddenConstruct{"a fenced code block", "a fenced example"}
	indentedBlock = hiddenConstruct{"an indented code block", "an indented example"}
	commentBlock  = hiddenConstruct{"an HTML comment", "a commented-out example"}
)

// mdTable is one parsed pipe table: the header column names and the data
// rows, cells already trimmed.
type mdTable struct {
	cols []string
	rows [][]string
}

// section is one `## <kind>` header with the raw lines that follow it, kept
// ordered so duplicate headers and unknown kinds can be refused (A9).
type section struct {
	kind  string
	block []string
}

// sepCell matches one GFM separator cell: dashes with optional leading/
// trailing alignment colons. Every cell of the separator row must match.
var sepCell = regexp.MustCompile(`^:?-+:?$`)

// parseMdTable reads a markdown corpus: `## <kind>` headers, each followed by
// one pipe table whose header row names the columns (the JSON field names).
// Whitespace is lenient. Every malformed structure is a loud refuse, never a
// silent drop (A9): an unknown or duplicate section, a missing/invalid
// separator row, a data row whose cell count does not match the header, an
// unknown column, an unparseable dup_of. A blank/omitted known section is
// allowed. GFM `\|` escaped pipes are deferred to S10 (the strict cell-count
// check turns their misalignment into a loud error meanwhile).
func parseMdTable(data []byte) (corpus, error) {
	if looksJSON(data) {
		return corpus{}, refuse("format", "--format md-table but the file begins with a JSON object")
	}
	doc := string(data)
	if err := refuseHiddenRecords(doc); err != nil {
		return corpus{}, err
	}
	var c corpus
	seen := map[string]bool{}
	for _, sec := range splitSections(doc) {
		if _, ok := knownColumns[sec.kind]; !ok {
			return corpus{}, refuseUnknownSection(sec.kind)
		}
		if seen[sec.kind] {
			return corpus{}, refuse("format", "duplicate section %q", bounded(sec.kind))
		}
		seen[sec.kind] = true
		tbl, err := parseTable(sec.kind, sec.block)
		if err != nil {
			return corpus{}, err
		}
		if err := c.absorb(sec.kind, tbl); err != nil {
			return corpus{}, err
		}
	}
	return c, nil
}

// refuseUnknownSection is the reader's answer to a heading it does not know
// (amendment `unknown-section-refusals-name-the-vocabulary`, spec:§6.2): the
// message names the stranger, the format that read the file, and the closed
// heading vocabulary that format accepts — a refusal naming only the stranger
// sends its reader to guess at a list the binary already holds. This is the
// stated home for a mis-cased heading, which therefore never reaches the
// verb's empty-corpus branch. The echo is bounded, like every corpus-supplied
// value a message quotes (#112).
//
// Both unknown-section sites call it — the reader's own check and the absorb
// switch's default arm, unreachable behind that check — because two doors
// wording one rule differently is how the rule stops being one rule.
func refuseUnknownSection(kind string) error {
	return refuse("format", "unknown section %q; %s", bounded(kind), mdTableVocabulary())
}

// mdTableVocabulary spells the headings the md-table reader accepts, derived
// from `knownColumns` — the very map the unknown-section check consults, so
// the message cannot name a vocabulary the check does not enforce. Sorted,
// because a map's iteration order is not an order and a refusal is read by a
// person. The wording is `sectionVocabulary`'s md-table arm (import.go), which
// the empty-corpus refusal quotes: the two doors that redirect a corpus author
// speak one sentence.
func mdTableVocabulary() string {
	return `md-table reads the lowercase headings "## ` +
		strings.Join(slices.Sorted(maps.Keys(knownColumns)), `", "## `) +
		`", each followed by one pipe table`
}

// refuseHiddenRecords is the pre-pass ahead of splitSections (amendment
// `a-corpus-is-data-not-documentation`, spec:§6.2): a code block is data to
// this reader, so a known section heading or a pipe row inside a fenced or an
// indented one is refused rather than imported. It is the loud-refusal
// contract's mirror case — A9 makes the reader refuse rather than read LESS
// than the file says, this makes it refuse rather than read MORE — and it
// refuses instead of skipping because a detector bug then refuses a lawful
// corpus loudly rather than dropping a lawful row silently.
//
// A pre-pass rather than a check inside the walkers, for two reasons: the
// refusal is deterministic in document order, the first offending construct in
// the file being the one named; and it asks the walkers' own two recognizers,
// so the two cannot disagree about what a heading is.
//
// The three states do not overlap — whichever construct opened first owns
// the lines until its own close condition, which is the rule hiddenScan
// carries. A state that exited early would put an illustration back in
// front of the recognizers, silent and green, which is this defect
// re-created inside its own repair.
func refuseHiddenRecords(doc string) error {
	var s hiddenScan
	var num int
	for line := range strings.SplitSeq(doc, "\n") {
		num++
		if err := s.read(line, num); err != nil {
			return err
		}
	}
	return nil
}

// hiddenScan carries the pre-pass's ONE open construct across lines.
// The three states do not overlap: a state opens only from the fall-
// through below, which runs when none is open.
type hiddenScan struct {
	fence    byte
	fenceLen int
	comment  bool
}

// read judges one line against the open construct, opening a new one only
// when none is. The comment's two halves share an arm because opensComment
// carries its own indent guard: an open comment owns an indented line, while
// a four-space marker opens nothing and falls to the indented block's door.
// The close is computed before the refusal is returned, which changes no
// outcome — a refusal ends the scan either way.
func (s *hiddenScan) read(line string, num int) error {
	switch {
	case s.fenceLen > 0:
		if closesFence(line, s.fence, s.fenceLen) {
			s.fenceLen = 0
			return nil
		}
		return refuseHidden(line, num, fencedBlock)
	case s.comment || opensComment(line):
		s.comment = !strings.Contains(line, commentClose)
		return refuseHidden(line, num, commentBlock)
	case indentedLine(line):
		return refuseHidden(line, num, indentedBlock)
	}
	if char, run, _, ok := fenceMarker(line); ok {
		s.fence, s.fenceLen = char, run
	}
	return nil
}

// refuseHidden asks the two recognizers whether one line inside a hidden
// construct — a code block, or an HTML comment — would be read as a
// record. The heading arm is scoped to a KNOWN heading: a
// fenced `## Tasks` keeps the unknown-section refusal, which is its stated
// home. Both echoes are bounded, like every corpus-supplied token this door
// quotes, and both carry the 1-based line number — a 40-rune clip of a pipe
// row often ends inside the second cell, and the author has to find the place.
func refuseHidden(line string, num int, in hiddenConstruct) error {
	if kind, ok := mdHeading(line); ok {
		if _, known := knownColumns[kind]; known {
			return refuse("format",
				`section heading "## %s" at line %d is inside %s; md-table reads `+
					`every line of the corpus, so %s imports as data`,
				bounded(kind), num, in.block, in.example)
		}
	}
	if mdPipeRow(line) {
		return refuse("format",
			"pipe row %q at line %d is inside %s; md-table reads every line of "+
				"the corpus, so %s imports as data",
			bounded(strings.TrimSpace(line)), num, in.block, in.example)
	}
	return nil
}

// closesFence applies CommonMark's close rule in BOTH dimensions: the same
// character as the opening run AND a run at least as long, with nothing but
// whitespace after it. The naive reading — any run of three or more toggling
// the state — pins only the character and lets an inner SHORTER run close the
// outer block: every line after it is still fenced to a renderer but reaches
// the recognizers un-fenced, and imports green.
func closesFence(line string, char byte, length int) bool {
	c, run, info, ok := fenceMarker(line)

	return ok && c == char && run >= length && strings.TrimSpace(info) == ""
}

// fenceMarker reads a code-fence line: a run of three or more backticks or
// tildes at fewer than four spaces of indentation, deeper being indented-code
// content. It returns the run's character, its length and what follows it.
func fenceMarker(line string) (byte, int, string, bool) {
	if indentedLine(line) {
		return 0, 0, "", false
	}
	rest := strings.TrimLeft(line, " ")
	if rest == "" || (rest[0] != '`' && rest[0] != '~') {
		return 0, 0, "", false
	}
	char := rest[0]
	run := len(rest) - len(strings.TrimLeft(rest, string(char)))
	if run < minFenceRun {
		return 0, 0, "", false
	}
	return char, run, rest[run:], true
}

// opensComment reports CommonMark's HTML block type 2 start: `<!--`
// as the line's first non-space characters, below four spaces of
// indentation — deeper is the indented block's door, which refuses
// the same records under its own name.
func opensComment(line string) bool {
	return !indentedLine(line) &&
		strings.HasPrefix(strings.TrimLeft(line, " "), commentOpen)
}

// indentedLine reports CommonMark's indented-code-block lead, which the
// reader's TrimSpace erases in exactly the place CommonMark makes it decisive.
// A tab counts: excluding it would leave a hole shaped like the one being
// closed. One to three spaces stay admitted — CommonMark's own ATX allowance,
// which every existing fixture relies on.
func indentedLine(line string) bool {
	return strings.HasPrefix(line, indentLead) || strings.HasPrefix(line, "\t")
}

// mdHeading and mdPipeRow are the reader's two recognizers, named rather than
// inlined so the pre-pass asks the very predicates the walkers use.
func mdHeading(line string) (string, bool) {
	header, ok := strings.CutPrefix(strings.TrimSpace(line), "## ")
	return strings.TrimSpace(header), ok
}

func mdPipeRow(line string) bool {
	return strings.HasPrefix(strings.TrimSpace(line), "|")
}

// splitSections walks the document, pairing each `## <kind>` header with the
// lines that follow it, preserving order and every occurrence.
func splitSections(doc string) []section {
	var out []section
	var kind string
	var block []string
	flush := func() {
		if kind != "" {
			out = append(out, section{kind: kind, block: block})
		}
		kind, block = "", nil
	}
	for line := range strings.SplitSeq(doc, "\n") {
		if header, ok := mdHeading(line); ok {
			flush()
			kind = header
			continue
		}
		block = append(block, line)
	}
	flush()
	return out
}

// parseTable reads the pipe table in a section block: a header row, a GFM
// separator row, then data rows. A block with no pipe rows is a blank section
// (empty table). Any other malformation refuses, naming the section (A9).
func parseTable(kind string, block []string) (mdTable, error) {
	var pipes []string
	for _, line := range block {
		if mdPipeRow(line) {
			pipes = append(pipes, line)
		}
	}
	if len(pipes) == 0 {
		return mdTable{}, nil // a blank/omitted section is allowed
	}
	if len(pipes) < minPipeRows {
		return mdTable{}, refuse("format", "section %q has a header row but no separator row", bounded(kind))
	}
	cols := splitRow(pipes[0])
	if !isSeparatorRow(pipes[1], len(cols)) {
		return mdTable{}, refuse("format", "section %q row 2 is not a GFM separator (--- | ---)", bounded(kind))
	}
	var rows [][]string
	for _, line := range pipes[minPipeRows:] { // skip header + separator
		cells := splitRow(line)
		if len(cells) != len(cols) {
			return mdTable{}, refuse("format",
				"section %q data row %q has %d cells but the header has %d",
				bounded(kind), bounded(strings.TrimSpace(line)), len(cells), len(cols))
		}
		rows = append(rows, cells)
	}
	return mdTable{cols: cols, rows: rows}, nil
}

// isSeparatorRow reports whether a pipe row is a GFM separator matching the
// header's column count, every cell a dashes-with-optional-colons run.
func isSeparatorRow(line string, ncols int) bool {
	cells := splitRow(line)
	if len(cells) != ncols {
		return false
	}
	for _, cell := range cells {
		if !sepCell.MatchString(strings.TrimSpace(cell)) {
			return false
		}
	}
	return true
}

// splitRow splits one `| a | b |` line into trimmed cells, dropping the
// empty edges the outer pipes create.
func splitRow(line string) []string {
	parts := strings.Split(strings.TrimSpace(line), "|")
	if len(parts) > 0 && strings.TrimSpace(parts[0]) == "" {
		parts = parts[1:]
	}
	if len(parts) > 0 && strings.TrimSpace(parts[len(parts)-1]) == "" {
		parts = parts[:len(parts)-1]
	}
	cells := make([]string, len(parts))
	for i, p := range parts {
		cells[i] = strings.TrimSpace(p)
	}
	return cells
}

// absorb turns one parsed table into corpus rows for its kind, rejecting an
// unknown column name.
func (c *corpus) absorb(kind string, tbl mdTable) error {
	for _, r := range tbl.rows {
		cells, err := zip(kind, tbl.cols, r)
		if err != nil {
			return err
		}
		if len(cells) == 0 {
			continue
		}
		if err := c.appendRow(kind, cells); err != nil {
			return err
		}
	}
	return nil
}

func (c *corpus) appendRow(kind string, cells map[string]string) error {
	switch kind {
	case secPaths:
		c.Paths = append(c.Paths, pathRow{
			Class: cells["class"], Scope: cells["scope"], Root: cells["root"],
			Ephemeral: truthy(cells["ephemeral"]), Note: cells["note"],
		})
	case secEpics:
		c.Epics = append(c.Epics, epicRow{
			Slug: cells["slug"], Goal: cells["goal"], Status: cells["status"],
			StatusNote: cells["status_note"], CloseSweep: cells["close_sweep"],
			CreatedAt: cells["created_at"],
		})
	case secStories:
		c.Stories = append(c.Stories, storyRow{
			Epic: cells["epic"], ID: cells["id"], Title: cells["title"], Status: cells["status"],
			Dod: cells["dod"], Consumes: cells["consumes"], Produces: cells["produces"],
		})
	case secTasks:
		return c.appendTask(cells)
	case secWorklog:
		c.appendWorklogRow(cells)
	default:
		return refuseUnknownSection(kind)
	}
	return nil
}

func (c *corpus) appendTask(cells map[string]string) error {
	var dup int64
	if raw := strings.TrimSpace(cells["dup_of"]); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return refuse("format", "task %q has an unparseable dup_of %q",
				bounded(cells["title"]), bounded(raw))
		}
		dup = v
	}
	c.Tasks = append(c.Tasks, taskRowIn{
		Title: cells["title"], Status: cells["status"], Note: cells["note"], Epic: cells["epic"],
		Date: cells["date"], DupOf: dup, FutureIncrement: truthy(cells["future_increment"]),
		PointerNote: cells["pointer_note"], OwnerSteer: cells["owner_steer"],
	})
	return nil
}

func (c *corpus) appendWorklogRow(cells map[string]string) {
	c.Worklog = append(c.Worklog, worklogRow{
		Epic: cells["epic"], Story: cells["story"], State: cells["state"], Commits: cells["commits"],
		Gate: cells["gate"], Review: cells["review"], Date: cells["date"], Note: cells["note"],
		LegacyReason: cells["legacy_reason"],
	})
}

// zip pairs a data row's cells with the header columns, rejecting a column
// name that is not a known field for the kind. A row of only empty cells is
// treated as blank (returns an empty map).
func zip(kind string, cols, cells []string) (map[string]string, error) {
	known := knownColumns[kind]
	out := map[string]string{}
	filled := false
	for i, col := range cols {
		if _, ok := known[col]; !ok {
			return nil, refuse("format", "%s table has unknown column %q", bounded(kind), bounded(col))
		}
		var v string
		if i < len(cells) {
			v = cells[i]
		}
		if v != "" {
			filled = true
		}
		out[col] = v
	}
	if !filled {
		return map[string]string{}, nil
	}
	return out, nil
}

func truthy(s string) bool { return strings.EqualFold(strings.TrimSpace(s), "true") }

// knownColumns is the closed per-kind column vocabulary the md-table header
// is checked against — same names as the JSON fields.
var knownColumns = map[string]map[string]struct{}{
	secPaths:   columnSet("class", "scope", "root", "ephemeral", "note"),
	secEpics:   columnSet("slug", "goal", "status", "status_note", "close_sweep", "created_at"),
	secStories: columnSet("epic", "id", "title", "status", "dod", "consumes", "produces"),
	secTasks: columnSet("title", "status", "note", "epic", "date", "dup_of",
		"future_increment", "pointer_note", "owner_steer"),
	secWorklog: columnSet("epic", "story", "state", "commits", "gate", "review", "date", "note", "legacy_reason"),
}

func columnSet(names ...string) map[string]struct{} {
	out := make(map[string]struct{}, len(names))
	for _, n := range names {
		out[n] = struct{}{}
	}
	return out
}
