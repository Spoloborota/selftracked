package verb

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/textrules"
)

// evImport is the events name every import row carries (§5.9). R12 accepts
// it as the terminal-state trail, and the per-epic row's detail is the
// date-source map.
const evImport = "import"

// corpusEntityPrefix opens the entity a committed corpus is recorded under —
// `corpus:` plus the 64 lowercase hex digits of its SHA-256 (§6.2, §7's R8
// carve-out; amendment import-tasks-refuse-a-repeat-corpus). It is a naming
// convention in the append-only trail and not a typed table: nothing but R8's
// clause and §6.2's prose says what the prefix means, and the SQL that finds
// it is an equality on the indexed `events.entity`.
const corpusEntityPrefix = "corpus:"

// corpusFingerprint hashes the corpus bytes AS READ — before either reader
// touches them — so the guard's key is what the operator handed the door and
// never a re-serialization of it. 64 lowercase hex digits, the form §6.2 and
// R8 both state.
func corpusFingerprint(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

const (
	formatJSON    = "json"
	formatMdTable = "md-table"

	// The worklog `state` vocabulary (schema §5.7's CHECK). Three of the
	// four spell a story status; BLOCKED-ON-OWNER is the one that does not,
	// and `story block` writes that same literal when it appends its row.
	wlDone           = statusDone
	wlInProgress     = storyInProgress
	wlBlockedOnOwner = "BLOCKED-ON-OWNER"
	wlDissolved      = storyDissolved

	vRowPrefix = "V-"
)

// ImportVerbs returns the S9 `import` catalog entry — the one sanctioned
// backfill door (§6.2, §10). It does not open a second write path: it reuses
// the shared Write pipeline, doing raw INSERTs in one transaction so every
// schema trigger fires exactly as for a live write. `--legacy` relaxes three
// inputs (synthesized timestamps, `legacy:` commit values, terminal-state
// INSERTs) and nothing else — all three gated by the single legacy bool.
func ImportVerbs() []cli.Verb {
	var file, format string
	var legacy bool
	return []cli.Verb{{Name: evImport, Subs: []cli.Sub{{
		Arity: 0,
		Usage: "import --file F [--format md-table|json] [--legacy] [--json]",
		Flags: func(fs *flag.FlagSet) {
			fs.StringVar(&file, "file", "", "the corpus file to import (required)")
			fs.StringVar(&format, "format", "", "md-table|json (default: inferred from the file)")
			fs.BoolVar(&legacy, "legacy", false, "relax historical inputs: synthesized dates, legacy: commits, terminal states")
		},
		Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
			return runImport(e, file, format, legacy)
		},
		Help: helpImport,
	}}}}
}

// ---- corpus model ----

// corpus is the one internal shape both formats parse into. Field names are
// snake_case, matching the tagliatelle json:snake rule.
type corpus struct {
	Paths   []pathRow    `json:"paths"`
	Epics   []epicRow    `json:"epics"`
	Stories []storyRow   `json:"stories"`
	Tasks   []taskRowIn  `json:"tasks"`
	Worklog []worklogRow `json:"worklog"`
}

type pathRow struct {
	Class     string `json:"class"`
	Scope     string `json:"scope"`
	Root      string `json:"root"`
	Ephemeral bool   `json:"ephemeral"`
	Note      string `json:"note"`
}

// The criterion text carries one name on both doors and one historical
// alias (§6.2 "One field, one name", amendment
// `one-name-for-the-criterion-field`): `text` is the name the `criteria
// add` flag and the corpus field share, `criterion` is the spelling the
// corpus shipped with and keeps accepting. The column stays
// `epic_criteria.criterion` under either — this is a vocabulary change,
// not a schema one.
const (
	criterionName  = "text"
	criterionAlias = "criterion"
)

// criterionRow declares BOTH spellings because the decoder runs
// `DisallowUnknownFields` (parseJSON), which accepts only declared keys.
// They are `*string` rather than `string` because §6.2 makes a row that
// carries both with DIFFERENT values a `usage` refusal, and that refusal
// has to tell an absent key from a key present with an empty value —
// `{"text":"","criterion":"x"}` is a contradiction, `{"criterion":"x"}`
// is not, and two plain strings render the two cases identically.
type criterionRow struct {
	Text      *string `json:"text"`
	Criterion *string `json:"criterion"`
	Met       bool    `json:"met"`
	Evidence  string  `json:"evidence"`
}

// text returns the criterion under whichever spelling carried it.
// `validateCriteriaSpelling` has already refused a row carrying both with
// different values, so the first non-nil pointer is the whole answer.
// Neither present yields the empty string, which the schema's non-empty
// CHECK on `epic_criteria.criterion` refuses — the same refusal an absent
// `criterion` key produced before the alias existed.
func (cr criterionRow) text() string {
	if cr.Text != nil {
		return *cr.Text
	}
	if cr.Criterion != nil {
		return *cr.Criterion
	}
	return ""
}

type epicRow struct {
	Slug       string         `json:"slug"`
	Goal       string         `json:"goal"`
	Status     string         `json:"status"`
	StatusNote string         `json:"status_note"`
	CloseSweep string         `json:"close_sweep"`
	CreatedAt  string         `json:"created_at"`
	Criteria   []criterionRow `json:"criteria"`
}

// storyRow lost `consumes`/`produces` with their columns in schema v3
// (amendment `stories-link-their-artifacts`); a corpus still carrying them
// is refused as an unknown field, as any other stray key is.
type storyRow struct {
	Epic   string `json:"epic"`
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Dod    string `json:"dod"`
}

type taskRowIn struct {
	Title           string            `json:"title"`
	Status          string            `json:"status"`
	Note            string            `json:"note"`
	Epic            string            `json:"epic"`
	Date            string            `json:"date"`
	DupOf           int64             `json:"dup_of"`
	FutureIncrement bool              `json:"future_increment"`
	PointerNote     string            `json:"pointer_note"`
	OwnerSteer      string            `json:"owner_steer"`
	Links           []taskLinkRow     `json:"links"`
	Artifacts       []taskArtifactRow `json:"artifacts"`
}

// taskLinkRow and taskArtifactRow are the two nested arrays a JSON task row
// may carry (amendment `corpus-tasks-carry-links-and-artifacts`, §6.2). They
// are JSON-ONLY by the existing `criteria` precedent: md-table has no
// construct for a nested array on a row, and `knownColumns`
// (import_mdtable.go) therefore defines no heading for either — a task
// authored in md-table cannot carry them, exactly as an epic authored in
// md-table cannot carry `criteria`.
type taskLinkRow struct {
	// Type is one of `depends`, `relates`, `supersedes` — never
	// `duplicates`, which `dup_of` owns exclusively (schema §5.6).
	Type string `json:"type"`
	// Target is either an absolute `#<id>` that existed BEFORE this batch or
	// a same-batch position `tasks[<n>]`, 0-based into this corpus's own
	// `tasks[]`. The two spellings are disjoint id spaces.
	Target string `json:"target"`
}

type taskArtifactRow struct {
	// Path is the §4 artifact reference `link`'s own argument takes —
	// `CLASS[@SCOPE]:RELPATH` — resolved exactly as a live `link` resolves it.
	Path string `json:"path"`
	// Role is one of §5.8's closed vocabulary (`linkRoles`).
	Role string `json:"role"`
}

type incrementRow struct {
	Commits string `json:"commits"`
	Gate    string `json:"gate"`
	Note    string `json:"note"`
}

type worklogRow struct {
	Epic         string         `json:"epic"`
	Story        string         `json:"story"`
	State        string         `json:"state"`
	Commits      string         `json:"commits"`
	Gate         string         `json:"gate"`
	Review       string         `json:"review"`
	Date         string         `json:"date"`
	Note         string         `json:"note"`
	LegacyReason string         `json:"legacy_reason"`
	Increments   []incrementRow `json:"increments"`
}

// importer carries the resolution context: the single import moment (used
// for import-time dates and the future bound), the legacy switch, the source
// file's earliest-commit bound, and the accumulating stderr reports.
type importer struct {
	moment      string
	legacy      bool
	sourceFirst string
	haveBound   bool

	// The corpus's identity, for the repeat guard and for the events row that
	// records it (amendment import-tasks-refuse-a-repeat-corpus): the SHA-256
	// of the bytes as read, the corpus's BASE name — a path would carry a home
	// directory into a published dump — and the format the reader used, a
	// two-value vocabulary a reader needs to reproduce the import.
	fingerprint  string
	corpusName   string
	corpusFormat string
	warnings     []string

	// reachable is R5's reachability predicate for this run (§6.2, amendment
	// import-dates-only-from-a-reachable-commit): the commit objectnames
	// `git rev-list --all` walks. The date ladder's step 1 admits only a
	// cited commit that both resolves AND is in this set, so an orphaned or
	// rewritten-away object dates no row. It is filled by reachableSet at
	// most once per import run — LAZILY, because a zero-valued `&importer{}`
	// must stay usable — and reachableDone, not the map's nilness, is what
	// says the walk has run.
	reachable     map[string]struct{}
	reachableDone bool

	// storiesInserted counts the story rows this import actually wrote —
	// the declared ones AND the materialized ones. The counts line reports
	// rows inserted, and `len(corpus.Stories)` is not that number: a corpus
	// whose worklog references undeclared ids inserts stories the declared
	// section cannot see, so the line used to say 0 while four of its five
	// counters said what they had written (#109). It is written inside the
	// one Write closure, which runs the mutation exactly once, and read
	// after Write returns — a failed import prints no counts line at all.
	storiesInserted int
}

// corpusSizeCap bounds what the corpus door reads (§6.2). It is a var and
// not a const for exactly one reason: the tests lower it, because a test
// that allocated the real bound would allocate 64 MiB to prove an
// off-by-one. Nothing else writes it.
var corpusSizeCap = 64 << 20 // 67108864 bytes

// corpusReadIdle bounds the time the corpus door will wait between two
// successive deliveries of bytes (§6.2). It is IDLE and not total: a source
// that keeps delivering is read to its end however slowly it is filled, which
// §6.2 promises and a total budget could not keep. It is a var and not a const
// for exactly one reason: the tests lower it, because a test that waited the
// real bound would take 30 seconds to prove a refusal. Nothing else writes it.
var corpusReadIdle = 30 * time.Second

// readCorpus reads the corpus file and judges it as BYTES, above the reader
// selection and above the empty-corpus refusal (§6.2, §10). The check cannot
// live inside a reader, because the two fail differently: md-table carries an
// invalid sequence through to the write-time gate, while the JSON decoder has
// already replaced it with U+FFFD by the time it returns — so a check inside
// either one leaves the other's failure standing, and the JSON half is not
// catchable downstream at all, its evidence having been consumed by the
// decoder. The refusal names the file and the byte offset and nothing of the
// content: a message carrying the sequence would be the defect's second copy.
func readCorpus(file string) ([]byte, error) {
	// The open and the read are one call off unix and two on it: a FIFO with
	// no writer blocks in open(2) forever, so readCorpusFile opens without
	// waiting and reads with the descriptor back in blocking mode (amendment
	// import-opens-the-corpus-before-it-reads-it). Zero bytes then fall into
	// the empty-corpus refusal below, and this refusal's text is unchanged
	// because the helper yields os.ReadFile's own error values.
	data, err := readCorpusFile(file)
	// The stall refusal precedes the not-found refusal because the sentinel
	// arrives in the same slot as an OS error and is not one: the file was
	// opened, and read, and simply stopped delivering (amendment
	// import-gives-up-on-a-source-that-stops). The message names the idle
	// bound and the bounded path and nothing of the content -- not even how
	// many bytes had arrived, which is a fact about the source and not about
	// what the operator must do.
	if errors.Is(err, errCorpusStalled) {
		return nil, refuse("timeout",
			"%s delivered no byte for %s, so the corpus read gave up",
			bounded(file), corpusReadIdle)
	}
	if err != nil {
		return nil, refuse("not-found", "cannot read %s: %v", file, err)
	}
	// The size refusal precedes every judgement about content (amendment
	// import-bounds-the-corpus-it-reads): readCorpusFile reads at most
	// corpusSizeCap+1 bytes, so a longer result is the over-bound case, and
	// a corpus past the bound is refused whether or not it would have
	// parsed. The message names the bound and the path and nothing of the
	// content; it cannot name the file's actual size, the read having
	// stopped at the bound.
	if len(data) > corpusSizeCap {
		return nil, refuse("too-large",
			"%s is larger than the %d-byte corpus bound", bounded(file), corpusSizeCap)
	}
	if at, bad := textrules.InvalidUTF8(data); bad {
		return nil, refuse("format",
			"%s is not valid UTF-8 (first invalid byte at offset %d)", file, at)
	}
	return data, nil
}

// runImport parses, resolves dates, then commits the whole batch in one
// Write. Git resolution (read-only, external) happens BEFORE Write, so the
// transaction only INSERTs already-computed rows.
func runImport(e *cli.Env, file, format string, legacy bool) error {
	// Bare `== ""`, deliberately (task #163): `--file` carries a filesystem
	// path, not free text. A path of spaces is a legal name on this
	// platform, so trimming it would refuse a file the operator can actually
	// have; an unreadable one is answered by readCorpus's `not-found`
	// refusal, which names the path and the OS error.
	if file == "" {
		return refuse("usage", "import requires --file")
	}
	data, err := readCorpus(file)
	if err != nil {
		return err
	}
	// The fingerprint is taken here, on the bytes readCorpus returned: after
	// the timeout, too-large and UTF-8 refusals, and before either reader.
	fingerprint := corpusFingerprint(data)
	c, reader, err := parseCorpus(data, format)
	if err != nil {
		return err
	}
	// The empty-corpus refusal (§6.2) sits HERE, above validation and above
	// both readers: each reader can hand back an understood-but-empty corpus
	// (md-table with no recognized heading, json decoding `{}`), so a fix
	// inside one would leave the other standing.
	if c.rows() == 0 {
		return refuseEmptyCorpus(data, reader, file)
	}
	if err := c.validate(legacy); err != nil {
		return err
	}
	ctx := context.Background()
	im := &importer{
		moment: now(), legacy: legacy,
		fingerprint: fingerprint, corpusName: filepath.Base(file), corpusFormat: reader,
	}
	im.sourceFirst, im.haveBound = firstCommitDate(ctx, file)

	episodes, err := im.resolveWorklog(ctx, c.Worklog)
	if err != nil {
		return err
	}
	tasks, err := im.resolveTasks(c.Tasks)
	if err != nil {
		return err
	}

	if err := Write(ctx, func(tx *sql.Tx) ([]Event, error) {
		return im.insert(ctx, tx, c, episodes, tasks)
	}); err != nil {
		return err
	}
	// Warnings/reports (an INV-549 pre-first-commit report, a date
	// disagreement) describe rows that DID commit, so they are flushed only
	// after Write succeeds (A8) — a failed import prints none.
	for _, w := range im.warnings {
		_, _ = fmt.Fprintln(e.Stderr, w)
	}
	// All five kinds, path-dictionary rows included: after the empty-corpus
	// refusal above, a paths-only import is the only remaining green exit,
	// and a four-counter line would report it as four zeros. Every counter
	// reports ROWS INSERTED, not the section it was declared in: the worklog
	// counter already did (episodes, after increment splitting), and the
	// story counter now does too, materialized rows included (#109).
	return reportImport(e, file, importCounts{
		paths: len(c.Paths), epics: len(c.Epics), stories: im.storiesInserted,
		tasks: len(c.Tasks), worklog: len(episodes),
	})
}

// importCounts is the five ROWS-INSERTED numbers the counts line reports
// (#109) — never the corpus's declared section sizes.
type importCounts struct {
	paths, epics, stories, tasks, worklog int
}

// reportImport writes the counts line, or the same five numbers keyed by the
// section each counts plus the file they came from (§6.1, task #108).
func reportImport(e *cli.Env, file string, n importCounts) error {
	if e.JSON {
		return printJSON(e, map[string]any{
			secPaths: n.paths, secEpics: n.epics, secStories: n.stories,
			secTasks: n.tasks, secWorklog: n.worklog, "file": file,
		})
	}
	_, _ = fmt.Fprintf(e.Stdout,
		"imported %d path(s), %d epic(s), %d story(ies), %d task(s), %d worklog row(s) from %s\n",
		n.paths, n.epics, n.stories, n.tasks, n.worklog, file)

	return nil
}

// rows counts every row the corpus would insert, across every section the
// importer writes. The four entity counters are NOT this test: a paths-only
// corpus leaves all four at zero and is a legitimate import.
func (c *corpus) rows() int {
	return len(c.Paths) + len(c.Epics) + len(c.Stories) + len(c.Tasks) + len(c.Worklog)
}

// corpusSections is the closed section vocabulary both readers share, in the
// order the importer writes them. It is quoted back by the empty-corpus
// refusal; `TestCorpusSectionsMatchColumns` pins it against `knownColumns`,
// so a section added to the readers cannot go missing from the message.
var corpusSections = []string{secPaths, secEpics, secStories, secTasks, secWorklog}

// refuseEmptyCorpus states the §6.2 rule that a batch verb's green exit is a
// claim the batch landed. It distinguishes the two reasons a corpus can be
// empty because they call for different actions: a file nothing was
// recognized in carries no heading at all — a bare table, or prose — and the
// reader's own vocabulary is what redirects its author; a file whose sections
// were all found and all empty has no syntax problem to hunt for. A mis-cased
// or otherwise unknown heading never reaches either branch (amendment
// `unknown-section-refusals-name-the-vocabulary`): the md-table reader refuses
// it first, and `refuseUnknownSection` names the same vocabulary this one
// quotes.
func refuseEmptyCorpus(data []byte, reader, file string) error {
	if recognizedSections(data, reader) == 0 {
		return refuse("format",
			"%s: no %s section was recognized, so no row was imported; %s",
			file, reader, sectionVocabulary(reader))
	}
	return refuse("format",
		"%s: every %s section in it is empty, so no row was imported; "+
			"import inserts rows and refuses a corpus that carries none",
		file, reader)
}

// sectionVocabulary spells the reader's accepted section names the way that
// reader spells them, so the refusal shows the exact text a corpus needs.
func sectionVocabulary(reader string) string {
	if reader == formatMdTable {
		return `md-table reads the lowercase headings "## ` +
			strings.Join(corpusSections, `", "## `) +
			`", each followed by one pipe table`
	}
	return `json reads the object keys "` + strings.Join(corpusSections, `", "`) + `"`
}

// recognizedSections counts the sections the reader that ran found in the
// file, whether or not they carried rows. It re-reads the bytes rather than
// being threaded out of the parsers: it runs only on the already-refused
// empty-corpus path, and the readers stay exactly as they are.
func recognizedSections(data []byte, reader string) int {
	if reader == formatMdTable {
		n := 0
		for _, sec := range splitSections(string(data)) {
			if _, ok := knownColumns[sec.kind]; ok {
				n++
			}
		}
		return n
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(data, &keys); err != nil {
		return 0
	}
	n := 0
	for k := range keys {
		if _, ok := knownColumns[k]; ok {
			n++
		}
	}
	return n
}

// parseCorpus selects a parser: an explicit --format is honoured (and a
// content mismatch refused by the parser itself); with no flag the format is
// inferred — a leading `{` means json, else md-table. It returns the reader
// that actually ran: with no --format the file was read as a format nobody
// typed, and the empty-corpus refusal has to name the one it used.
func parseCorpus(data []byte, format string) (corpus, string, error) {
	switch format {
	case formatJSON:
		c, err := parseJSON(data)
		return c, formatJSON, err
	case formatMdTable:
		c, err := parseMdTable(data)
		return c, formatMdTable, err
	case "":
		if looksJSON(data) {
			c, err := parseJSON(data)
			return c, formatJSON, err
		}
		c, err := parseMdTable(data)
		return c, formatMdTable, err
	}
	return corpus{}, "", refuse("usage", "unknown --format %q (want json or md-table)", bounded(format))
}

func looksJSON(data []byte) bool {
	return strings.HasPrefix(strings.TrimSpace(string(data)), "{")
}

// jsonScope is one open container in the duplicate-key pre-pass. An object
// carries the keys seen in it so far and whether the next token is a key; an
// array carries its element counter. Both carry the segment they contribute to
// the refusal's path.
type jsonScope struct {
	object     bool
	keys       map[string]struct{}
	pendingKey string
	wantKey    bool
	index      int
	seg        string
}

// dupKeyScan walks a corpus's tokens keeping a STACK of open containers,
// because the corpus nests objects inside arrays (`epics[].criteria[]`,
// `worklog[].increments[]`) and the same key name in a sibling or a nested
// object is lawful. Only a key repeated inside ONE object is the defect.
type dupKeyScan struct {
	stack []jsonScope
}

func (s *dupKeyScan) top() *jsonScope {
	if len(s.stack) == 0 {
		return nil
	}
	return &s.stack[len(s.stack)-1]
}

// open pushes a container, taking its path segment from the parent it hangs
// under: the pending key under an object, the element index under an array.
func (s *dupKeyScan) open(object bool) {
	seg := ""
	if top := s.top(); top != nil {
		if top.object {
			seg = "." + top.pendingKey
		} else {
			seg = "[" + strconv.Itoa(top.index) + "]"
			top.index++
		}
	}
	sc := jsonScope{object: object, seg: seg}
	if object {
		sc.keys = map[string]struct{}{}
		sc.wantKey = true
	}
	s.stack = append(s.stack, sc)
}

// closeScope pops the finished container and hands the parent back its turn:
// in an object the next token is a key again, in an array the element that
// just closed was counted when it opened.
func (s *dupKeyScan) closeScope() {
	s.stack = s.stack[:len(s.stack)-1]
	if top := s.top(); top != nil && top.object {
		top.wantKey = true
	}
}

// value takes a non-delimiter token and reports the key it repeats, if any.
func (s *dupKeyScan) value(tok json.Token) (string, bool) {
	top := s.top()
	if top == nil {
		return "", false
	}
	if !top.object {
		top.index++
		return "", false
	}
	if !top.wantKey {
		top.wantKey = true
		return "", false
	}
	key, _ := tok.(string)
	if _, seen := top.keys[key]; seen {
		// Keep the key/value phase in step even though only the first hit is
		// reported: a later reader of the walk must not inherit a stale phase.
		top.pendingKey, top.wantKey = key, false
		return key, true
	}
	top.keys[key] = struct{}{}
	top.pendingKey = key
	top.wantKey = false
	return "", false
}

// step advances the walk by one token. It reports the key that token repeats,
// if any, and whether the top-level value has just closed — the walk stops
// where `Decode` stops, so trailing bytes decide nothing here either.
func (s *dupKeyScan) step(tok json.Token) (string, bool, bool) {
	d, isDelim := tok.(json.Delim)
	if !isDelim {
		key, dup := s.value(tok)
		return key, dup, false
	}
	if d == '{' || d == '[' {
		s.open(d == '{')
		return "", false, false
	}
	s.closeScope()
	return "", false, len(s.stack) == 0
}

// path renders the open containers as `tasks[2]` or `epics[0].criteria[1]`.
// The root object has no segment to render, so it is named in words.
func (s *dupKeyScan) path() string {
	var b strings.Builder
	for _, sc := range s.stack {
		b.WriteString(sc.seg)
	}
	p := strings.TrimPrefix(b.String(), ".")
	if p == "" {
		return "the top-level object"
	}
	return p
}

// checkDuplicateJSONKeys walks the corpus once BEFORE it is decoded and
// refuses the first key repeated inside one object (§6.2; amendment
// `corpus-json-refuses-duplicate-keys`). `DisallowUnknownFields` rejects a key
// with NO matching field and says nothing about a KNOWN field written twice,
// which encoding/json resolves last-wins — so a corpus carrying `"title"`
// twice imported its second value at exit 0, the first value reaching no
// column and nothing downstream able to report it.
//
// A tokeniser error is NOT this door's to report: the walk drops whatever it
// found and returns nil, leaving the syntax error to `Decode`, so a malformed
// corpus meets exactly one message and it is the one it already met. The walk
// therefore also stops where `Decode` stops — when the top-level value closes
// — and trailing bytes decide nothing here that they do not decide there.
//
// Both operands ride `bounded` (§11.1): a JSON key has no length limit, and
// the path is built from those same keys, so an unbounded echo would let a
// corpus paste an arbitrary payload into a reading agent's context.
func checkDuplicateJSONKeys(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	var s dupKeyScan
	var dupKey, dupPath string
	found := false
	for {
		tok, err := dec.Token()
		if err != nil {
			//nolint:nilerr // a tokeniser error is the decoder's to report,
			// not this door's: the walk drops what it found so a malformed
			// corpus meets exactly one message, the one `Decode` already gave.
			return nil
		}
		key, dup, done := s.step(tok)
		if dup && !found {
			dupKey, dupPath, found = key, s.path(), true
		}
		if done {
			break
		}
	}
	if !found {
		return nil
	}
	return refuse("format", "invalid import JSON: duplicate key %q in %s",
		bounded(dupKey), bounded(dupPath))
}

func parseJSON(data []byte) (corpus, error) {
	if !looksJSON(data) {
		return corpus{}, refuse("format", "--format json but the file does not begin with a JSON object")
	}
	// The pre-pass runs before the decoder and answers a different question
	// than `DisallowUnknownFields` does; a corpus carrying both faults meets
	// the duplicate-key refusal first (§6.2).
	if err := checkDuplicateJSONKeys(data); err != nil {
		return corpus{}, err
	}
	var c corpus
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		if field, ok := unknownJSONField(err); ok && criteriaOnlyKey(data, field) {
			// §6.2: the corpus's unknown-field refusal names BOTH accepted
			// spellings, for the reader who guessed a third. The generic
			// stdlib message names only the key it rejected, which is the
			// one thing the author already knows.
			//
			// The rejected key is BOUNDED before it rides %q. A JSON key has
			// no character-class restriction and no length limit, and this
			// refusal is read by an agent, not only by a person: an unbounded
			// echo lets a corpus paste an arbitrary payload into that agent's
			// context. Same helper, same reason, as the identifier refusals
			// in `refuseIdentifier`.
			return corpus{}, refuse("format",
				"invalid import JSON: unknown criteria field %q; the criterion text is %q — "+
					"the same name `criteria add --%s` writes it under — and %q, the corpus's "+
					"historical spelling, is still accepted",
				bounded(field), criterionName, criterionName, criterionAlias)
		}
		if field, ok := unknownJSONField(err); ok {
			// The redirect above did not apply — the key is not unique to
			// criteria objects — but the flood door is the same one. The
			// stdlib's message embeds the rejected key whole, so a corpus
			// carrying a 300 KB key anywhere the redirect does not reach
			// still pastes 300 KB into the reader's context; measured at
			// 300086 bytes before this branch existed. Only the
			// unknown-field shape is rebuilt: every other decode error is
			// short and names an offset, and truncating those would cost a
			// diagnostic to buy nothing.
			return corpus{}, refuse("format", "invalid import JSON: unknown field %q", bounded(field))
		}
		return corpus{}, refuse("format", "invalid import JSON: %v", err)
	}
	return c, nil
}

// unknownFieldPrefix is encoding/json's wording for the error
// `DisallowUnknownFields` produces. It is matched as text because the
// stdlib returns a bare `*errors.errorString` there — no typed error, no
// field path — and `TestUnknownJSONFieldMatchesStdlib` pins the wording, so
// a toolchain that reworded it fails a test instead of silently dropping
// the criterion redirect back to the generic message.
const unknownFieldPrefix = `json: unknown field `

// unknownJSONField recovers the rejected key's name from that error.
func unknownJSONField(err error) (string, bool) {
	_, quoted, found := strings.Cut(err.Error(), unknownFieldPrefix)
	if !found {
		return "", false
	}
	name, uerr := strconv.Unquote(quoted)
	if uerr != nil {
		return "", false
	}
	return name, true
}

// criteriaKeyPath is the one place in the corpus the criterion redirect is
// about, written as the key path a generic walk reaches it by, array indices
// elided: an object at `epics[].criteria[]`.
const criteriaKeyPath = "epics.criteria"

// criteriaOnlyKey reports whether `field` — the key encoding/json rejected —
// is carried by some `epics[].criteria[]` object AND by nothing else in the
// document. That conjunction is what scopes the criterion redirect honestly.
//
// Both halves are load-bearing, because the stdlib error carries the rejected
// key's NAME and not its path (see `unknownJSONField`), so the name is the
// only evidence there is. A name that also sits on a task, a story or a
// worklog row does not say which occurrence was rejected — a `titel` typo on
// a task, in a corpus whose criteria rows happen to carry a `titel` too,
// would otherwise be answered with a lecture about the criterion's spellings.
// Where the scope cannot be established the plain refusal is the honest one.
//
// It reads the document GENERICALLY rather than into a criteria-shaped
// value. A shaped decode fails on any unrelated malformation anywhere — one
// epic whose `criteria` entry is a string rather than an object, say — and
// would then drop the redirect from a genuine criteria typo in a different
// epic, which is a defect no reader could attribute to its cause.
func criteriaOnlyKey(data []byte, field string) bool {
	// An accepted spelling that was rejected as unknown was rejected
	// somewhere the criteria vocabulary does not apply — a task row, say —
	// and "unknown criteria field `criterion` … and `criterion` is still
	// accepted" is a sentence that cannot be made true. The plain message is
	// the only correct one here whatever else the document carries.
	if field == criterionName || field == criterionAlias {
		return false
	}
	var doc any
	if err := json.Unmarshal(data, &doc); err != nil {
		return false
	}
	var inCriteria, elsewhere bool
	scanForKey(doc, "", field, &inCriteria, &elsewhere)
	return inCriteria && !elsewhere
}

// scanForKey walks a decoded JSON document and records where `field` occurs
// as an object key: inside an `epics[].criteria[]` object, or anywhere else.
// `path` is the dotted key path of the node being visited, with array levels
// transparent, so every criteria object — and only those — is visited at
// `criteriaKeyPath`.
func scanForKey(node any, path, field string, inCriteria, elsewhere *bool) {
	switch v := node.(type) {
	case map[string]any:
		if _, ok := v[field]; ok {
			if path == criteriaKeyPath {
				*inCriteria = true
			} else {
				*elsewhere = true
			}
		}
		for key, child := range v {
			next := key
			if path != "" {
				next = path + "." + key
			}
			scanForKey(child, next, field, inCriteria, elsewhere)
		}
	case []any:
		for _, child := range v {
			scanForKey(child, path, field, inCriteria, elsewhere)
		}
	}
}
