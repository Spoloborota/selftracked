package verb

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/textrules"
)

// The argv verb names these fixtures drive, spelled once: the catalog's own
// tokens are literals elsewhere in this package and a second copy per case
// would read as a magic string.
const (
	verbEpic     = "epic"
	verbPaths    = "paths"
	verbLink     = "link"
	verbCreate   = "create"
	verbMove     = "move"
	verbStory    = "story"
	verbCriteria = "criteria"
	subDissolve  = "dissolve"
)

// over builds a value one rune past a §4 bound, out of a filler rune whose
// presence past the bound is what a clip assertion looks for.
func over(limit int) string { return strings.Repeat("q", limit+1) }

// runVerbRefused runs one invocation through the real dispatcher and returns
// the exit code and the §6.1 error document a caller observes. It fails the
// test when the call SUCCEEDS: a bound that does not refuse is the defect.
func runVerbRefused(t *testing.T, argv ...string) (int, string, string) {
	t.Helper()
	reg := &cli.Registry{}
	for _, v := range Verbs() {
		if err := reg.Register(v); err != nil {
			t.Fatalf("register %q: %v", v.Name, err)
		}
	}
	var out, errOut strings.Builder
	code := cli.Run(reg, &cli.Env{Stdout: &out, Stderr: &errOut}, argv)
	if code == 0 {
		t.Fatalf("%v must be refused; it exited 0: %s", argv, out.String())
	}
	var doc struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(errOut.String()), &doc); err != nil {
		t.Fatalf("%v: stderr is not the §6.1 error document: %s", argv, errOut.String())
	}
	return code, doc.Error.Code, doc.Error.Message
}

// TestWriteDoorBoundsRefuse is §4's "every bound is enforced at every write
// door". Each door is driven as a caller drives it, and the refusal is
// asserted on the pair §6.1 fixes: exit 1 and a message the tool composed —
// never a driver CHECK string.
func TestWriteDoorBoundsRefuse(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	runVerb(t, verbEpic, verbCreate, "host", "--goal", "a lawful goal")
	runVerb(t, verbPaths, "set", "zzclass", "docs/zz")
	runVerb(t, verbCreate, "--title", "a task to link from")

	for name, tc := range map[string]struct {
		argv []string
		want string
	}{
		"epic create, an over-bound slug": {
			argv: []string{verbEpic, verbCreate, over(textrules.SlugMax), "--goal", "g"},
			want: "§4 bounds an epic slug to 64",
		},
		"paths set, an over-bound class": {
			argv: []string{verbPaths, "set", over(textrules.ClassMax), "docs/x"},
			want: "the class is 65 runes; §4 bounds it to 64",
		},
		"paths set, an over-bound scope": {
			argv: []string{verbPaths, "set", "zzclass@" + over(textrules.ScopeMax), "docs/x"},
			want: "the scope is 65 runes; §4 bounds it to 64",
		},
		"paths set, an over-bound root": {
			argv: []string{verbPaths, "set", "other", over(textrules.PathRootMax)},
			want: "ROOT is 513 runes; §4 bounds a path-dictionary root to 512",
		},
		"paths move, an over-bound root": {
			argv: []string{verbPaths, verbMove, "zzclass", over(textrules.PathRootMax)},
			want: "ROOT is 513 runes; §4 bounds a path-dictionary root to 512",
		},
		"link, an over-bound relpath": {
			argv: []string{verbLink, "#1", "zzclass:" + over(textrules.RelpathMax), "--role", "home"},
			want: "is 513 runes; §4 bounds it to 512",
		},
		"link, an over-bound class": {
			argv: []string{verbLink, "#1", over(textrules.ClassMax) + ":docs/zz/a.md", "--role", "home"},
			want: "is 65 runes; §4 bounds it to 64",
		},
	} {
		t.Run(name, func(t *testing.T) {
			code, gotCode, msg := runVerbRefused(t, tc.argv...)
			if code != refusal {
				t.Errorf("exit = %d, want %d (§6.1 fixes a domain refusal at 1)", code, refusal)
			}
			if gotCode != "usage" {
				t.Errorf("code = %q, want \"usage\"", gotCode)
			}
			if !strings.Contains(msg, tc.want) {
				t.Errorf("message %q does not carry %q", msg, tc.want)
			}
			// The tool composed it: no driver text, and no unbounded echo of
			// the caller's own flood.
			if strings.Contains(msg, "CHECK") || strings.Contains(msg, "constraint failed") {
				t.Errorf("the refusal leaked a driver string: %q", msg)
			}
			if run := longestFiller(msg); run > editPrefix {
				t.Errorf("the refusal echoed %d filler runes, past the argv bound %d: %q",
					run, editPrefix, msg)
			}
		})
	}
}

// longestFiller counts the longest run of `over`'s filler rune, computed
// independently of every clip under test.
func longestFiller(s string) int {
	best, cur := 0, 0
	for _, r := range s {
		if r == 'q' {
			cur++
			if cur > best {
				best = cur
			}
			continue
		}
		cur = 0
	}
	return best
}

// TestImportRefusesOverBoundIdentifiers: §4's bounds bind `import` too — the
// second write door, and the one an adopter's corpus arrives through.
func TestImportRefusesOverBoundIdentifiers(t *testing.T) {
	for name, tc := range map[string]struct{ corpus, want string }{
		"an over-bound epic slug": {
			corpus: `{"epics":[{"slug":"` + over(textrules.SlugMax) + `","goal":"g"}]}`,
			want:   "1-64 runes",
		},
		"a story id past the ceiling": {
			corpus: `{"epics":[{"slug":"e","goal":"g"}],` +
				`"stories":[{"epic":"e","id":"S9223372036854775808","title":"t"}]}`,
			want: "inside the int64 ceiling",
		},
		"a story id the schema GLOB admits": {
			corpus: `{"epics":[{"slug":"e","goal":"g"}],` +
				`"stories":[{"epic":"e","id":"S1x","title":"t"}]}`,
			want: "inside the int64 ceiling",
		},
		"an over-bound path class": {
			corpus: `{"paths":[{"class":"` + over(textrules.ClassMax) + `","root":"docs/x"}]}`,
			want:   "§4 bounds it to 64",
		},
		"an over-bound path root": {
			corpus: `{"paths":[{"class":"c","root":"` + over(textrules.PathRootMax) + `"}]}`,
			want:   "§4 bounds a path-dictionary root to 512",
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := gitRepo(t)
			err := importFile(t, dir, tc.corpus, true)
			if err == nil {
				t.Fatal("the corpus must be refused")
			}
			var coded *cli.CodedError
			if !errors.As(err, &coded) || coded.Status != refusal {
				t.Fatalf("§6.1 makes this a domain refusal at exit 1, got %v", err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("the refusal %q does not carry %q", err.Error(), tc.want)
			}
		})
	}
}

// TestStoryAddRefusesAtTheCeiling is §4's ceiling clause: there is
// deliberately no big-integer story id, so the verb composes the refusal
// naming the epic and the ceiling. It extends
// TestMaxStoryNumScansASaturatedID, which covers the scan and not the
// message.
func TestStoryAddRefusesAtTheCeiling(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	primeExec(t, dir,
		`INSERT INTO epics (slug, goal, status, created_at) VALUES ('top','g','ACTIVE','d')`,
		`INSERT INTO stories (epic, id, title) VALUES ('top','S9223372036854775807','t')`,
	)

	code, gotCode, msg := runVerbRefused(t, "story", "add", "top", "--title", "one past the top")
	if code != refusal {
		t.Errorf("exit = %d, want %d — the ceiling is a domain refusal, not an infrastructure error", code, refusal)
	}
	if gotCode != "ceiling" {
		t.Errorf("code = %q, want \"ceiling\"", gotCode)
	}
	for _, want := range []string{`"top"`, "S9223372036854775807", "no big-integer story id"} {
		if !strings.Contains(msg, want) {
			t.Errorf("the refusal must name %s; got %q", want, msg)
		}
	}
	// Never the driver's account of ddl.sql's `CHECK (id GLOB 'S[0-9]*')`,
	// which is what the wrapped successor used to reach.
	if strings.Contains(msg, "GLOB") || strings.Contains(msg, "CHECK") {
		t.Errorf("the refusal leaked the driver CHECK string: %q", msg)
	}
}

// ---- §11.1's render bound ----

// floodedTracker seats an ACTIVE epic whose goal is far past the prose bound
// and an IN-PROGRESS story whose title is too, by raw SQL — the state §8.5's
// door seats and no write door ever saw.
func floodedTracker(t *testing.T, dir string, goal, title string) {
	t.Helper()
	primeExec(t, dir,
		`INSERT INTO epics (slug, goal, status, created_at) VALUES ('flood', '`+goal+`', 'ACTIVE', 'd')`,
		`INSERT INTO stories (epic, id, title, status) VALUES ('flood','S1','`+title+`','IN-PROGRESS')`,
	)
}

// TestPrimeClipsProseAtTheRenderBound is §11.1: the JSON payload and the
// human digest both clip a flooded value, the cut is marked, and the whole
// payload lands under a stated ceiling.
func TestPrimeClipsProseAtTheRenderBound(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	const floodRunes = 500_000
	floodedTracker(t, dir, strings.Repeat("g", floodRunes), strings.Repeat("s", floodRunes))

	out := buildFromDB(t, dir)
	got := out.EpicsActive[0].Goal
	if n := utf8.RuneCountInString(got); n != textrules.ProseMax+1 {
		t.Fatalf("the rendered goal is %d runes; want %d plus the clip marker",
			n, textrules.ProseMax)
	}
	if !strings.HasSuffix(got, textrules.ClipMark) {
		t.Fatalf("a clipped value must carry the %q marker: %q", textrules.ClipMark, got[len(got)-8:])
	}
	if title := out.SprintGoals[0].Title; utf8.RuneCountInString(title) != textrules.ProseMax+1 {
		t.Fatalf("the rendered story title is %d runes, want %d",
			utf8.RuneCountInString(title), textrules.ProseMax)
	}

	// The payload as a whole: two flooded values of 500 000 runes each would
	// be a megabyte; the bound puts the whole document in kilobytes.
	const payloadCeiling = 16 << 10
	if n := len(marshal(t, out)); n > payloadCeiling {
		t.Fatalf("the prime payload is %d bytes, past the %d-byte ceiling this bound exists to hold",
			n, payloadCeiling)
	}
	// The human digest renders the same clipped payload, so the flood cannot
	// reach the session through the text channel either.
	var buf strings.Builder
	printPrimeDigest(&cli.Env{Stdout: &buf}, &out)
	if n := len(buf.String()); n > payloadCeiling {
		t.Fatalf("the prime digest is %d bytes, past the %d-byte ceiling", n, payloadCeiling)
	}
}

// TestPrimeCutsAProseValueOnARuneBoundary: the cut never halves a codepoint.
// Every filler rune here is THREE bytes, so a byte-wise slice at the bound
// would land inside one (the precedent is rune_boundary_test.go).
func TestPrimeCutsAProseValueOnARuneBoundary(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	floodedTracker(t, dir,
		strings.Repeat("★", textrules.ProseMax+5), strings.Repeat("◆", textrules.ProseMax+5))

	out := buildFromDB(t, dir)
	for _, v := range []string{out.EpicsActive[0].Goal, out.SprintGoals[0].Title} {
		if !utf8.ValidString(v) {
			t.Fatalf("the render cut a rune in half: %q", v)
		}
		if utf8.RuneCountInString(v) != textrules.ProseMax+1 {
			t.Fatalf("the cut kept %d runes, want %d plus the marker",
				utf8.RuneCountInString(v), textrules.ProseMax)
		}
	}
	if got := marshal(t, out); !utf8.ValidString(got) {
		t.Fatal("the JSON payload is not valid UTF-8")
	}
}

// TestPrimeLeavesALawfulSlugWhole is the invariant in the other direction,
// asserted rather than assumed: no value a verb could have written is ever
// altered by the renderer, so an agent that reads `epics_active[].slug` and
// feeds it back to `epic show` gets a token that still matches its row.
func TestPrimeLeavesALawfulSlugWhole(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	lawful := "a" + strings.Repeat("b", textrules.SlugMax-2) + "c"
	if len(lawful) != textrules.SlugMax {
		t.Fatalf("the fixture slug is %d runes, want exactly the bound %d", len(lawful), textrules.SlugMax)
	}
	runVerb(t, verbEpic, verbCreate, lawful, "--goal", "a lawful goal")
	runVerb(t, verbEpic, "activate", lawful)
	runVerb(t, "story", "add", lawful, "--title", "a lawful title")

	out := buildFromDB(t, dir)
	rendered := out.EpicsActive[0].Slug
	if rendered != lawful {
		t.Fatalf("the renderer altered a §4-legal slug: %q", rendered)
	}
	if strings.Contains(marshal(t, out), textrules.ClipMark) {
		t.Fatal("a lawful payload must carry no clip marker")
	}
	// And it still resolves: the round trip is the contract, not the byte
	// equality alone.
	db, err := schema.OpenRead(filepath.Join(dir, instanceDir, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var one int
	if err := db.QueryRowContext(context.Background(),
		`SELECT 1 FROM epics WHERE slug = ?`, rendered).Scan(&one); err != nil {
		t.Fatalf("the rendered slug no longer names its row: %v", err)
	}
}

// TestStoredSlugRefusalsClipAtTheIdentifierBound is the residue site the
// amendment names: `closedEpicRouteClause` interpolated the STORED slug raw.
// §11.1 puts a message's quotation of a stored identifier at that
// identifier's own §4 bound, which is neither unbounded nor the argv 40.
func TestStoredSlugRefusalsClipAtTheIdentifierBound(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	flood := strings.Repeat("q", 5000)
	primeExec(t, dir,
		`INSERT INTO epics (slug, goal, status, close_sweep, created_at) `+
			`VALUES ('`+flood+`','g','CLOSED','swept','d')`,
		`INSERT INTO stories (epic, id, title, status) VALUES ('`+flood+`','S1','t','PLANNED')`,
	)

	db, err := schema.Open(filepath.Join(dir, instanceDir, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var clause string
	if err := inTx(t, db, func(tx *sql.Tx) error {
		var err error
		clause, err = closedEpicRouteClause(context.Background(), tx, flood)
		return err
	}); err != nil {
		t.Fatalf("closedEpicRouteClause: %v", err)
	}
	if run := longestFiller(clause); run != textrules.SlugMax {
		t.Fatalf("the stored slug rides %d filler runes; §11.1 puts it at %d", run, textrules.SlugMax)
	}
	if !strings.Contains(clause, textrules.ClipMark) {
		t.Fatal("a clipped stored value must be visibly clipped")
	}
}

// TestTerminalEpicRefusalClipsTheStoredSlug is the ruling's own example: the
// refusal names the epic a task is homed to, and that slug comes from a ROW.
func TestTerminalEpicRefusalClipsTheStoredSlug(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	flood := strings.Repeat("q", 5000)
	primeExec(t, dir,
		`INSERT INTO epics (slug, goal, status, status_note, created_at) `+
			`VALUES ('`+flood+`','g','DISSOLVED','why','d')`,
		`INSERT INTO tasks (title, status, status_note, epic, created_at, updated_at) `+
			`VALUES ('t','DONE','done','`+flood+`','d','d')`,
	)

	db, err := schema.Open(filepath.Join(dir, instanceDir, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var got error
	if err := inTx(t, db, func(tx *sql.Tx) error {
		got = refuseTerminalEpicOfTask(context.Background(), tx, 1, "reopen")
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("a task homed to a DISSOLVED epic must be refused")
	}
	if run := longestFiller(got.Error()); run != textrules.SlugMax {
		t.Fatalf("the stored slug rides %d filler runes; §11.1 puts it at %d", run, textrules.SlugMax)
	}
}
