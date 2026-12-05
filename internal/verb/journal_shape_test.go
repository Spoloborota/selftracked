package verb_test

import (
	"encoding/json"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/telemetry"
)

// §6.1's write markers and typed touched ids, held against the shipped verbs
// (amendment `the-journal-record-names-its-shape`): each case runs one verb
// through the dispatcher and reads the one record it left. The classes are
// the ones a single boolean could not tell apart — a reader, a write verb,
// `state` and `dump` (a file, no row), `load` (the database file on every
// run, a row only when it converts a pending gate-skip marker) and
// `criteria check` on a terminal epic (nothing at all).

// shapeResult is the slice of one record's `result` group these cases read.
type shapeResult struct {
	Exit      int                   `json:"exit"`
	WroteRow  *bool                 `json:"wrote_row"`
	WroteFile *bool                 `json:"wrote_file"`
	Touched   []telemetry.TouchedID `json:"touched"`
}

// journalledRun dispatches one invocation against the catalog `cmd/strk`
// installs (catalog.Verbs) — the verbs plus `dump`, `load`, `verify` and
// `init`, whose file writes are among the classes under test — and returns
// the record it appended.
func journalledRun(t *testing.T, argv ...string) shapeResult {
	t.Helper()

	reg := shippedRegistry(t)
	day := filepath.Join(telemetry.Dir(), time.Now().UTC().Format("2006-01-02")+".jsonl")
	before := journalCount(t, day)
	var out, errOut strings.Builder
	if code := cli.Run(reg, &cli.Env{Stdout: &out, Stderr: &errOut}, argv); code != 0 {
		t.Fatalf("%v exited %d: %s", argv, code, errOut.String())
	}
	lines := journalRecords(t, day)
	if len(lines) != before+1 {
		t.Fatalf("%v: the journal holds %d record(s) after it, %d before; want one more", argv, len(lines), before)
	}
	var rec struct {
		Result shapeResult `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &rec); err != nil {
		t.Fatalf("%v: the record does not decode: %v", argv, err)
	}
	if rec.Result.WroteRow == nil || rec.Result.WroteFile == nil {
		t.Fatalf("%v: a write marker is absent; §6.1 makes both present on every record", argv)
	}

	return rec.Result
}

// closedTouchTypes is §6.1's closed vocabulary for `result.touched[].t`,
// named member by member, so no producer-side type outside it passes.
var closedTouchTypes = []string{
	telemetry.TouchTask, telemetry.TouchStory, telemetry.TouchEpic,
	telemetry.TouchPath, telemetry.TouchArtifact, telemetry.TouchConfig,
}

// journalRecords reads one day file's records; an absent file holds none.
func journalRecords(t *testing.T, day string) []string {
	t.Helper()

	b, err := os.ReadFile(day)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for line := range strings.SplitSeq(string(b), "\n") {
		if strings.TrimSpace(line) != "" {
			out = append(out, line)
		}
	}

	return out
}

func journalCount(t *testing.T, day string) int {
	t.Helper()

	return len(journalRecords(t, day))
}

// TestEachVerbClassJournalsItsWritesAndTypedIDs walks one scratch tracker
// through every class, in the order a session would meet them, and asserts
// both axes and the typed touched entities of each.
func TestEachVerbClassJournalsItsWritesAndTypedIDs(t *testing.T) {
	escTracker(t)
	t.Setenv("DO_NOT_TRACK", "")
	t.Setenv("STRK_NO_JOURNAL", "")
	// The artifact `link` resolves must exist under the root `paths set`
	// registers below.
	if err := os.MkdirAll(filepath.Join("work", "zz"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("work", "zz", "note.md"), []byte("note\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name    string
		argv    []string
		row     bool
		file    bool
		touched []telemetry.TouchedID
	}{
		{
			"an epic create",
			[]string{"epic", "create", escEpic, "--goal", "a lawful goal"},
			true, true,
			[]telemetry.TouchedID{{T: telemetry.TouchEpic, ID: "epic:" + escEpic}},
		},
		{"an epic activate", []string{"epic", "activate", escEpic}, true, true, nil},
		{
			"a story add",
			[]string{"story", "add", escEpic, "--title", "the story"},
			true, true,
			[]telemetry.TouchedID{{T: telemetry.TouchStory, ID: "epic:" + escEpic + "/S1"}},
		},
		{"a criterion add", []string{"criteria", "add", escEpic, "--text", "$ true"}, true, true, nil},
		{"criteria check on a live epic", []string{"criteria", "check", escEpic}, true, true, nil},
		{
			"a task create",
			[]string{"create", "--title", "one", "--status", "OPEN"},
			true, true,
			[]telemetry.TouchedID{{T: telemetry.TouchTask, ID: "#1"}},
		},
		{
			"a config set",
			[]string{"config", "set", "idle_days", "7"},
			true, true,
			[]telemetry.TouchedID{{T: telemetry.TouchConfig, ID: "idle_days"}},
		},
		{
			"a paths set",
			[]string{"paths", "set", escClass, "work/zz"},
			true, true,
			[]telemetry.TouchedID{{T: telemetry.TouchPath, ID: escClass}},
		},
		{
			"a link",
			[]string{"link", "#1", escClass + ":note.md", "--role", "evidence"},
			true, true,
			[]telemetry.TouchedID{{T: telemetry.TouchTask, ID: "#1"}},
		},
		{
			"a link archive",
			[]string{"link", "archive", escClass + ":note.md"},
			true, true,
			[]telemetry.TouchedID{{T: telemetry.TouchArtifact, ID: escClass + ":note.md"}},
		},
		{
			"a link unarchive",
			[]string{"link", "unarchive", escClass + ":note.md"},
			true, true,
			[]telemetry.TouchedID{{T: telemetry.TouchArtifact, ID: escClass + ":note.md"}},
		},
		{"a reader", []string{"list"}, false, false, nil},
		{"state", []string{"state"}, false, true, nil},
		{"dump", []string{"dump"}, false, true, nil},
		{"a load with no marker pending", []string{"load", "--force"}, false, true, nil},
		{"the skip marker's own verb", []string{"gate", "skip-mark"}, false, false, nil},
		{"a load that converts the marker", []string{"load", "--force"}, true, true, nil},
		{"a second epic", []string{"epic", "create", "zz-gone", "--goal", "a lawful goal"}, true, true, nil},
		{"its criterion", []string{"criteria", "add", "zz-gone", "--text", "$ true"}, true, true, nil},
		{"its dissolve", []string{"epic", "dissolve", "zz-gone", "--why", "not needed"}, true, true, nil},
		{"criteria check on a terminal epic", []string{"criteria", "check", "zz-gone"}, false, false, nil},
	} {
		got := journalledRun(t, tc.argv...)

		if *got.WroteRow != tc.row || *got.WroteFile != tc.file {
			t.Errorf("%s: wrote_row %v, wrote_file %v; want %v, %v",
				tc.name, *got.WroteRow, *got.WroteFile, tc.row, tc.file)
		}
		// A nil want asserts only what every record must hold: no entry
		// outside the vocabulary, and never the skip marker.
		for _, id := range got.Touched {
			if !slices.Contains(closedTouchTypes, id.T) {
				t.Errorf("%s: touched entry %+v is typed outside §6.1's closed set", tc.name, id)
			}
			if id.ID == "skip-pending" {
				t.Errorf("%s: the pending skip marker is listed as touched: %+v", tc.name, got.Touched)
			}
		}
		if tc.touched == nil {
			continue
		}
		if len(got.Touched) != len(tc.touched) {
			t.Errorf("%s: touched %+v; want %+v", tc.name, got.Touched, tc.touched)

			continue
		}
		for i := range tc.touched {
			if got.Touched[i] != tc.touched[i] {
				t.Errorf("%s: touched %+v; want %+v", tc.name, got.Touched, tc.touched)
			}
		}
	}
}

// TestALoadThatConvertsTheMarkerListsNoEntity: the conversion's only events
// row is the marker's, a file flag and not an entity (§6.1), so the record
// carries a row and no `touched` at all.
func TestALoadThatConvertsTheMarkerListsNoEntity(t *testing.T) {
	escTracker(t)
	t.Setenv("DO_NOT_TRACK", "")
	t.Setenv("STRK_NO_JOURNAL", "")

	journalledRun(t, "gate", "skip-mark")
	got := journalledRun(t, "load", "--force")

	if !*got.WroteRow || !*got.WroteFile {
		t.Fatalf("wrote_row %v, wrote_file %v; want true, true", *got.WroteRow, *got.WroteFile)
	}
	if len(got.Touched) != 0 {
		t.Fatalf("touched = %+v; the skip marker is never an entity", got.Touched)
	}
}

// journalledState dispatches one invocation against the shipped catalog and
// returns the `state` group of the record it appended.
func journalledState(t *testing.T, argv ...string) map[string]json.RawMessage {
	t.Helper()

	journalledRun(t, argv...)
	day := filepath.Join(telemetry.Dir(), time.Now().UTC().Format("2006-01-02")+".jsonl")
	lines := journalRecords(t, day)
	var rec struct {
		State map[string]json.RawMessage `json:"state"`
	}
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &rec); err != nil {
		t.Fatal(err)
	}

	return rec.State
}

// TestPrimeAloneRecordsDivergenceAndStale is §6.1's "which prime alone
// records" (task #483): `prime`'s record carries `state.divergence` and
// `state.stale` with the values it measured, and another reader's record
// carries neither.
func TestPrimeAloneRecordsDivergenceAndStale(t *testing.T) {
	escTracker(t)
	t.Setenv("DO_NOT_TRACK", "")
	t.Setenv("STRK_NO_JOURNAL", "")
	note := filepath.Join("work", "zz", "note.md")
	if err := os.MkdirAll(filepath.Dir(note), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(note, []byte("note\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	journalledRun(t, "paths", "set", escClass, "work/zz")
	journalledRun(t, "create", "--title", "one", "--status", "OPEN")
	journalledRun(t, "link", "#1", escClass+":note.md", "--role", "evidence")
	// The staleness scan compares with HEAD, so the linked file is committed
	// and then changed.
	for _, args := range [][]string{{"add", note}, {"commit", "-q", "-m", "base"}} {
		base := []string{"-C", ".", "-c", "user.email=t@example.invalid", "-c", "user.name=t", "-c", "commit.gpgsign=false"}
		if out, err := exec.Command("git", append(base, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if err := os.WriteFile(note, []byte("a changed note\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	prime := journalledState(t, "prime")
	if string(prime["divergence"]) != "false" {
		t.Errorf("prime's state.divergence = %s; want false on a tracker whose dump matches", prime["divergence"])
	}
	if string(prime["stale"]) != "1" {
		t.Errorf("prime's state.stale = %s; want 1 with one linked file changed", prime["stale"])
	}
	list := journalledState(t, "list")
	for _, key := range []string{"divergence", "stale"} {
		if _, ok := list[key]; ok {
			t.Errorf("list's record carries state.%s, which prime alone records", key)
		}
	}

	dumpPath := filepath.Join(escInstanceDir, "dump.sql")
	tracked, err := os.ReadFile(dumpPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dumpPath, append(tracked, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
	if prime := journalledState(t, "prime"); string(prime["divergence"]) != "true" {
		t.Errorf("prime's state.divergence = %s; want true once the tracked dump changed", prime["divergence"])
	}
}

// TestPrimeRecordsNoStaleCountItDidNotMeasure: in a repository with no commit
// git cannot answer the staleness scan, so `prime`'s record carries no
// `state.stale` rather than a zero nobody counted.
func TestPrimeRecordsNoStaleCountItDidNotMeasure(t *testing.T) {
	escTracker(t)
	t.Setenv("DO_NOT_TRACK", "")
	t.Setenv("STRK_NO_JOURNAL", "")

	prime := journalledState(t, "prime")

	if _, ok := prime["divergence"]; !ok {
		t.Error("prime's record carries no state.divergence")
	}
	if stale, ok := prime["stale"]; ok {
		t.Errorf("prime's state.stale = %s although git could not answer the scan; want it absent", stale)
	}
}

// TestAReadersRecordCarriesTheTrackersFigures holds the `state` group's
// values to a tracker whose counts all differ, so a swapped or constant
// figure shows.
func TestAReadersRecordCarriesTheTrackersFigures(t *testing.T) {
	escTracker(t)
	t.Setenv("DO_NOT_TRACK", "")
	t.Setenv("STRK_NO_JOURNAL", "")
	for _, group := range []struct {
		status string
		n      int
	}{{"OPEN", 5}, {"NEEDS-TRIAGE", 2}, {"IN-REVIEW", 3}} {
		for range group.n {
			journalledRun(t, "create", "--title", "a task", "--status", group.status)
		}
	}
	journalledRun(t, "park", "1", "--why", "waiting on the owner")
	journalledRun(t, "epic", "create", escEpic, "--goal", "a lawful goal")
	journalledRun(t, "epic", "activate", escEpic)

	state := journalledState(t, "list")

	db, err := os.Stat(filepath.Join(escInstanceDir, escDatabase))
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"ready":          "4",
		"triage":         "2",
		"in_review":      "3",
		"parked":         "1",
		"epics_active":   `["` + escEpic + `"]`,
		"schema_version": strconv.Itoa(schema.Version),
		"db_bytes":       strconv.FormatInt(db.Size(), 10),
	} {
		if got := string(state[key]); got != want || got == "0" {
			t.Errorf("state.%s = %s; want %s, and never 0 here", key, got, want)
		}
	}
}

// TestPrimeRecordsADivergedDump: `prime` on a tracker whose tracked dump
// moved under the database (a pull) records `state.divergence` true — the
// value its own divergence check found, never a constant.
func TestPrimeRecordsADivergedDump(t *testing.T) {
	inst := escTracker(t)
	t.Setenv("DO_NOT_TRACK", "")
	t.Setenv("STRK_NO_JOURNAL", "")
	reg := shippedRegistry(t)
	day := filepath.Join(telemetry.Dir(), time.Now().UTC().Format("2006-01-02")+".jsonl")

	// Move the tracked dump out from under the database: a leading line makes
	// it differ from both the sidecar and the database's serialization.
	dumpP := filepath.Join(inst, "dump.sql")
	orig, err := os.ReadFile(dumpP)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dumpP, append([]byte("-- pulled a newer dump\n"), orig...), 0o600); err != nil {
		t.Fatal(err)
	}

	var out, errOut strings.Builder
	if code := cli.Run(reg, &cli.Env{Stdout: &out, Stderr: &errOut}, []string{"prime"}); code != 0 {
		t.Fatalf("prime exited %d: %s", code, errOut.String())
	}
	lines := journalRecords(t, day)
	if len(lines) == 0 {
		t.Fatal("prime left no record")
	}
	var rec struct {
		State map[string]json.RawMessage `json:"state"`
	}
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &rec); err != nil {
		t.Fatal(err)
	}
	if string(rec.State["divergence"]) != "true" {
		t.Errorf("prime's state.divergence = %s; want true on a tracker whose dump diverged", rec.State["divergence"])
	}
}

// freeTextFlags are the shipped flags whose values §6.1 records as length
// and digest. With telemetry.IsStructuredFlag and the boolean flags they
// cover every flag the catalog registers, so a flag added later must be
// classed here or there before this test passes (task #422).
var freeTextFlags = map[string]bool{
	"append-note": true, "consumes": true, "criterion": true, "dod": true, "evidence": true,
	"gate": true, "goal": true, "note": true, "produces": true, "reason": true,
	"resolution": true, "review": true, "text": true, "title": true,
	"why": true,
}

// TestEveryShippedFlagHasAJournalClass walks every sub of the catalog and
// asserts each non-boolean flag is either structured (recorded as typed) or
// a known free-text flag (recorded as length and digest), never both.
func TestEveryShippedFlagHasAJournalClass(t *testing.T) {
	seen := 0
	// A refused call's argv reads a flag as boolean by its name alone, so a
	// name must be boolean everywhere or nowhere.
	boolean, valued := map[string]bool{}, map[string]bool{}
	for _, v := range shippedRegistry(t).Verbs() {
		for _, sub := range v.Subs {
			if sub.Flags == nil {
				continue
			}
			fs := flag.NewFlagSet(v.Name+" "+sub.Name, flag.ContinueOnError)
			sub.Flags(fs)
			fs.VisitAll(func(f *flag.Flag) {
				if b, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && b.IsBoolFlag() {
					boolean[f.Name] = true

					return
				}
				valued[f.Name] = true
				seen++
				structured, free := telemetry.IsStructuredFlag(f.Name), freeTextFlags[f.Name]
				if structured == free {
					t.Errorf("%s %s --%s: structured %v, free text %v; class it in exactly one list",
						v.Name, sub.Name, f.Name, structured, free)
				}
			})
		}
	}
	for name := range boolean {
		if valued[name] {
			t.Errorf("--%s is boolean in one sub and takes a value in another", name)
		}
	}
	// The walk must have met the catalog's flags, or it proved nothing.
	if seen < 40 {
		t.Fatalf("the walk met %d non-boolean flags; the catalog declares more than 40", seen)
	}
}
