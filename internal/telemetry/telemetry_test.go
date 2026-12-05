package telemetry

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/Spoloborota/selftracked/internal/instance"
	"github.com/Spoloborota/selftracked/internal/version"
)

// tracker builds a scratch working directory holding an (empty) tracker and
// makes it the process's own, exactly as every verb test does. The two
// environment switches are neutralised: a developer who exports DO_NOT_TRACK
// must not silently turn these assertions into no-ops. So is the trace
// context a harness hands the test run: a record gains one only when a test
// sets it.
func tracker(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.MkdirAll(filepath.Join(dir, instanceDirName), dirMode); err != nil {
		t.Fatal(err)
	}
	t.Setenv(envDoNotTrack, "")
	t.Setenv(envNoJournal, "")
	t.Setenv(envTraceparent, "")
	t.Cleanup(ResetPublished)

	return dir
}

// records returns today's journal lines, or none when nothing was written.
func records(t *testing.T) []string {
	t.Helper()

	b, err := os.ReadFile(dayPath(time.Now().UTC()))
	if err != nil {
		return nil
	}
	var out []string
	for line := range strings.SplitSeq(string(b), "\n") {
		if strings.TrimSpace(line) != "" {
			out = append(out, line)
		}
	}

	return out
}

func decode(t *testing.T, line []byte) map[string]json.RawMessage {
	t.Helper()

	doc := map[string]json.RawMessage{}
	if err := json.Unmarshal(line, &doc); err != nil {
		t.Fatalf("the record is not JSON: %v\n%s", err, line)
	}

	return doc
}

func sample() *Record {
	r := Begin()
	r.Verb, r.Sub = "story", "done"
	r.Positionals = []string{"demo", "S1"}
	r.Flags = map[string]string{"gate": "make gates"}
	r.Argv = []string{"story", "done", "demo", "S1"}
	r.State = &StateSnapshot{
		Ready: 2, Triage: 1, InReview: 0, Parked: 3,
		ActiveEpics: []string{"demo"}, SchemaVersion: 1, DBSize: 4096,
	}

	return r
}

// TestRecordCarriesTheEightGroups is §6.1's shape: one wide record, the
// `record_shape` scalar naming shape 6, eight groups — `corr` among them
// once a trace context was inherited — and nothing outside them but slog's
// own framing.
func TestRecordCarriesTheEightGroups(t *testing.T) {
	t.Setenv(envTraceparent, "00-"+rawTraceID+"-"+rawSpanID+"-01")
	r := sample()
	doc := decode(t, marshal(r))
	for _, group := range []string{"inv", "sess", "caller", "corr", "cmd", "result", "state", "env"} {
		if _, ok := doc[group]; !ok {
			t.Errorf("the record carries no %q group", group)
		}
	}
	var shape int
	if err := json.Unmarshal(doc["record_shape"], &shape); err != nil {
		t.Fatalf("the record carries no integer record_shape: %v", err)
	}
	if shape != 6 {
		t.Fatalf("record_shape = %d; want 6", shape)
	}
	// slog's own framing keys are the only others admitted: a ninth group
	// would be a field nobody declared.
	known := map[string]bool{
		"inv": true, "sess": true, "caller": true, "corr": true, "cmd": true, "result": true,
		"state": true, "env": true, "time": true, "level": true, "msg": true, "record_shape": true,
	}
	for key := range doc {
		if !known[key] {
			t.Errorf("the record carries an undeclared top-level key %q", key)
		}
	}
}

// groupOf decodes one of the record's groups into its fields.
func groupOf(t *testing.T, r *Record, name string) map[string]json.RawMessage {
	t.Helper()

	var out map[string]json.RawMessage
	if err := json.Unmarshal(decode(t, marshal(r))[name], &out); err != nil {
		t.Fatalf("the %s group does not decode: %v", name, err)
	}

	return out
}

// boolField reads one boolean field, failing when it is absent: §6.1's
// markers are always present, so an absent one is a defect, not a false.
func boolField(t *testing.T, fields map[string]json.RawMessage, key string) bool {
	t.Helper()

	raw, ok := fields[key]
	if !ok {
		t.Fatalf("the field %q is absent", key)
	}
	var got bool
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("the field %q is not a boolean: %s", key, raw)
	}

	return got
}

// TestCmdCarriesTheHelpMarker is §6.1's `cmd.help`: always present, false
// unless the dispatcher marked the invocation as answered by a help page.
func TestCmdCarriesTheHelpMarker(t *testing.T) {
	r := sample()
	if boolField(t, groupOf(t, r, "cmd"), "help") {
		t.Fatal("cmd.help is true on an invocation no help page answered")
	}
	r.Help = true
	if !boolField(t, groupOf(t, r, "cmd"), "help") {
		t.Fatal("cmd.help is false on an invocation a help page answered")
	}
}

// TestResultCarriesTheTwoWriteMarkers is §6.1's two axes: `wrote_row` and
// `wrote_file` are always present and independent of each other.
func TestResultCarriesTheTwoWriteMarkers(t *testing.T) {
	for _, tc := range []struct {
		name     string
		row      bool
		file     bool
		wantRow  bool
		wantFile bool
	}{
		{"a reader", false, false, false, false},
		{"a rebuild", false, true, false, true},
		{"a write verb", true, true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := sample()
			r.WroteRow, r.WroteFile = tc.row, tc.file
			result := groupOf(t, r, "result")
			if got := boolField(t, result, "wrote_row"); got != tc.wantRow {
				t.Errorf("wrote_row = %v; want %v", got, tc.wantRow)
			}
			if got := boolField(t, result, "wrote_file"); got != tc.wantFile {
				t.Errorf("wrote_file = %v; want %v", got, tc.wantFile)
			}
		})
	}
}

// TestTouchedIsTypedFromTheClosedSet is §6.1's `result.touched`: `{t, id}`
// pairs, `t` from the closed vocabulary, an entry typed outside it dropped,
// and the field omitted when nothing is left.
func TestTouchedIsTypedFromTheClosedSet(t *testing.T) {
	r := sample()
	r.Touched = []TouchedID{
		{T: TouchTask, ID: "#1"},
		{T: TouchConfig, ID: "idle_days"},
		{T: "skip-pending", ID: "skip-pending"},
		// The two types shape 5 removed from the vocabulary (task #360).
		{T: "criterion", ID: "epic:demo#1"},
		{T: "link", ID: "#1"},
	}
	var touched []map[string]string
	if err := json.Unmarshal(groupOf(t, r, "result")["touched"], &touched); err != nil {
		t.Fatalf("result.touched does not decode as {t, id} objects: %v", err)
	}
	want := []map[string]string{{"t": "task", "id": "#1"}, {"t": "config", "id": "idle_days"}}
	if len(touched) != len(want) {
		t.Fatalf("result.touched = %v; want %v", touched, want)
	}
	for i := range want {
		if len(touched[i]) != 2 || touched[i]["t"] != want[i]["t"] || touched[i]["id"] != want[i]["id"] {
			t.Fatalf("result.touched[%d] = %v; want %v", i, touched[i], want[i])
		}
	}

	r.Touched = []TouchedID{{T: "skip-pending", ID: "skip-pending"}}
	if _, ok := groupOf(t, r, "result")["touched"]; ok {
		t.Fatal("result.touched is present with no entry of a closed-set type")
	}
}

// TestTheWriteMarkersTravelThroughThePublishChannel: what the verb layer
// publishes reaches the dispatcher, and a reset leaves neither marker set
// for the next invocation.
func TestTheWriteMarkersTravelThroughThePublishChannel(t *testing.T) {
	t.Cleanup(ResetPublished)
	ResetPublished()
	if row, file := PublishedWrites(); row || file {
		t.Fatalf("a reset channel reports wrote_row %v, wrote_file %v", row, file)
	}
	PublishWroteFile()
	if row, file := PublishedWrites(); row || !file {
		t.Fatalf("after a file write: wrote_row %v, wrote_file %v; want false, true", row, file)
	}
	PublishWroteRow()
	if row, file := PublishedWrites(); !row || !file {
		t.Fatalf("after a row commit: wrote_row %v, wrote_file %v; want true, true", row, file)
	}
	ResetPublished()
	if row, file := PublishedWrites(); row || file {
		t.Fatalf("the reset left wrote_row %v, wrote_file %v", row, file)
	}
}

// TestStateGroupOmittedWithoutAConnection: an invocation that opened no
// database records no frontier at all, rather than a frontier of zeros.
func TestStateGroupOmittedWithoutAConnection(t *testing.T) {
	r := sample()
	r.State = nil
	if _, ok := decode(t, marshal(r))["state"]; ok {
		t.Fatal("the state group is present on an invocation that held no connection")
	}
}

// TestStaleIsOmittedUnlessMeasured is V-1: `state.stale` is a fabricated 0
// on every verb but `prime`, which alone runs the staleness scan and sets
// the pointer.
func TestStaleIsOmittedUnlessMeasured(t *testing.T) {
	r := sample()
	doc := decode(t, marshal(r))
	var state map[string]json.RawMessage
	if err := json.Unmarshal(doc["state"], &state); err != nil {
		t.Fatal(err)
	}
	if _, ok := state["stale"]; ok {
		t.Fatal("state.stale is present without a measurement")
	}

	n := 4
	r.State.Stale = &n
	doc = decode(t, marshal(r))
	if err := json.Unmarshal(doc["state"], &state); err != nil {
		t.Fatal(err)
	}
	var got int
	if err := json.Unmarshal(state["stale"], &got); err != nil {
		t.Fatalf("state.stale is absent after measurement: %v", err)
	}
	if got != n {
		t.Fatalf("state.stale = %d; want %d", got, n)
	}
}

// TestLevelIsDerivedFromTheExitAndCode is §6.1's level rule, which is never
// authored: the exit and the refusal code are the authority.
func TestLevelIsDerivedFromTheExitAndCode(t *testing.T) {
	for _, tc := range []struct {
		name  string
		exit  int
		code  string
		level string
	}{
		{"success", 0, "", "INFO"},
		{"refusal", 1, "constraint", "WARN"},
		{"usage on exit 2", 2, CodeUsage, "WARN"},
		{"infrastructure", 2, "busy", "ERROR"},
		{"unclassified", 2, "error", "ERROR"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := sample()
			r.Exit, r.Code = tc.exit, tc.code
			var got string
			if err := json.Unmarshal(decode(t, marshal(r))["level"], &got); err != nil {
				t.Fatal(err)
			}
			if got != tc.level {
				t.Fatalf("exit %d code %q logged at %s; want %s", tc.exit, tc.code, got, tc.level)
			}
		})
	}
}

// TestArgvRidesOnlyShapeViolations is owner ruling J-2: argv reaches the
// record when the code is `usage` or the verb is unknown, and nowhere else.
func TestArgvRidesOnlyShapeViolations(t *testing.T) {
	for _, tc := range []struct {
		name string
		verb string
		code string
		want bool
	}{
		{"a successful verb", "story", "", false},
		{"a refusal", "story", "constraint", false},
		{"a usage refusal", "story", CodeUsage, true},
		{"an unknown verb", UnknownVerb, CodeUsage, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := sample()
			r.Verb, r.Code = tc.verb, tc.code
			var cmd map[string]json.RawMessage
			if err := json.Unmarshal(decode(t, marshal(r))["cmd"], &cmd); err != nil {
				t.Fatal(err)
			}
			if _, ok := cmd["argv"]; ok != tc.want {
				t.Fatalf("argv present = %v; want %v", ok, tc.want)
			}
		})
	}
}

// TestEachSwitchDisablesTheWriter is §6.1's three off switches, OR'd and
// disable-only. The last case is the one that matters: nothing
// force-enables the writer over a switch that is set.
func TestEachSwitchDisablesTheWriter(t *testing.T) {
	for _, tc := range []struct{ name, env, value string }{
		{"DO_NOT_TRACK", envDoNotTrack, "1"},
		{"STRK_NO_JOURNAL", envNoJournal, "1"},
		{"the off marker", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tracker(t)
			if tc.env != "" {
				t.Setenv(tc.env, tc.value)
			} else if err := TurnOff(); err != nil {
				t.Fatal(err)
			}
			if Enabled() {
				t.Fatal("the writer reports itself enabled")
			}
			sample().Close(0, "", "")
			if got := records(t); len(got) != 0 {
				t.Fatalf("a disabled writer appended %d record(s)", len(got))
			}
		})
	}
}

// TestTheOffMarkerIsNotOverriddenByAnEnabledEnvironment: an unset variable
// is not an instruction to write.
func TestTheOffMarkerIsNotOverriddenByAnEnabledEnvironment(t *testing.T) {
	tracker(t)
	if err := TurnOff(); err != nil {
		t.Fatal(err)
	}
	t.Setenv(envDoNotTrack, "")
	t.Setenv(envNoJournal, "")
	sample().Close(0, "", "")
	if got := records(t); len(got) != 0 {
		t.Fatalf("the off marker was overridden: %d record(s)", len(got))
	}
	if Disabled() != ReasonMarker {
		t.Fatalf("disabled_by = %q; want %q", Disabled(), ReasonMarker)
	}
}

// TestAnyEntryUnderTheOffMarkersNameTurnsTheJournalOff: the off switch
// fails toward silence, so a link to nothing and a directory under the
// marker's name each read as off.
func TestAnyEntryUnderTheOffMarkersNameTurnsTheJournalOff(t *testing.T) {
	t.Setenv(envDoNotTrack, "")
	t.Setenv(envNoJournal, "")

	t.Run("a link to nothing", func(t *testing.T) {
		tracker(t)
		if err := os.MkdirAll(Dir(), dirMode); err != nil {
			t.Fatal(err)
		}
		symlink(t, filepath.Join(Dir(), "no-such-file"), markerPath())
		if Disabled() != ReasonMarker {
			t.Fatalf("disabled_by = %q with a dangling link as the off marker; want %q", Disabled(), ReasonMarker)
		}
	})
	t.Run("a directory", func(t *testing.T) {
		tracker(t)
		if err := os.MkdirAll(markerPath(), dirMode); err != nil {
			t.Fatal(err)
		}
		if Disabled() != ReasonMarker {
			t.Fatalf("disabled_by = %q with a directory as the off marker; want %q", Disabled(), ReasonMarker)
		}
	})
}

// TestTurnOnNamesADirectoryAtTheMarkersName pins #367: `telemetry on`
// leaves a directory at the off marker's name in place and refuses naming
// it and the repair, and the journal stays off.
func TestTurnOnNamesADirectoryAtTheMarkersName(t *testing.T) {
	t.Setenv(envDoNotTrack, "")
	t.Setenv(envNoJournal, "")
	tracker(t)
	if err := os.MkdirAll(filepath.Join(markerPath(), "kept"), dirMode); err != nil {
		t.Fatal(err)
	}
	err := TurnOn()
	if !errors.Is(err, errMarkerIsDir) || !strings.Contains(err.Error(), "remove it by hand") {
		t.Fatalf("TurnOn over a directory = %v; want the named refusal", err)
	}
	if _, statErr := os.Stat(filepath.Join(markerPath(), "kept")); statErr != nil {
		t.Fatalf("TurnOn touched the directory's contents: %v", statErr)
	}
	if Disabled() != ReasonMarker {
		t.Fatalf("disabled_by = %q after the refusal; want %q", Disabled(), ReasonMarker)
	}
}

// TestAnUnreadableMarkerNameKeepsTheJournalOff pins #368: a journal
// directory without search permission is no evidence the switch is unset,
// so the journal reads as off, as the switch fails toward silence.
func TestAnUnreadableMarkerNameKeepsTheJournalOff(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("directory search permission is not a mode bit on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root reads a directory without its search bit")
	}
	t.Setenv(envDoNotTrack, "")
	t.Setenv(envNoJournal, "")
	tracker(t)
	if err := TurnOff(); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(Dir(), 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(Dir(), dirMode) })
	if Disabled() != ReasonMarker {
		t.Fatalf("disabled_by = %q over an unsearchable journal directory; want %q", Disabled(), ReasonMarker)
	}
}

// TestWriterFailsOpenOnAReadOnlyDirectory is §6.1's absolute fail-open: the
// write function returns normally, nothing is written, nothing panics.
func TestWriterFailsOpenOnAReadOnlyDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a directory's read-only attribute does not refuse file creation on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root ignores the directory permission bits this case depends on")
	}
	tracker(t)
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(Dir(), 0o500); err != nil {
		t.Fatal(err)
	}
	// Restored before t.TempDir's own cleanup, which cannot remove the
	// directory while it is unwritable.
	t.Cleanup(func() { _ = os.Chmod(Dir(), dirMode) })

	sample().Close(0, "", "")
	if got := records(t); len(got) != 0 {
		t.Fatalf("a read-only journal directory still took %d record(s)", len(got))
	}
}

// TestWriterCreatesNothingWithoutATracker: run in a stranger's directory,
// the binary writes no journal and leaves no directory behind.
func TestWriterCreatesNothingWithoutATracker(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv(envDoNotTrack, "")
	t.Setenv(envNoJournal, "")

	sample().Close(0, "", "")
	if _, err := os.Stat(filepath.Join(dir, instanceDirName)); !os.IsNotExist(err) {
		t.Fatalf("the writer created %s outside a tracker (stat err: %v)", instanceDirName, err)
	}
}

// TestAClosedDayIsGzipped is §6.1's rotation: one file per UTC day, gzipped
// once the day closes, the plain original removed. The clock is pinned past
// the close grace, which a file planted a moment ago would otherwise be
// inside.
func TestAClosedDayIsGzipped(t *testing.T) {
	tracker(t)
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	yesterday := pinClock(t).AddDate(0, 0, -1).Format(dayLayout)
	plain := filepath.Join(Dir(), yesterday+dataSuffix)
	if err := os.WriteFile(plain, []byte("{\"old\":true}\n"), fileMode); err != nil {
		t.Fatal(err)
	}

	sample().Close(0, "", "")

	if _, err := os.Stat(plain); !os.IsNotExist(err) {
		t.Fatalf("yesterday's plain file survived the close (stat err: %v)", err)
	}
	if _, err := os.Stat(plain + gzipSuffix); err != nil {
		t.Fatalf("yesterday was not compressed: %v", err)
	}
}

// TestTheHardCapDropsTheRecord: past the per-file cap the writer drops the
// record rather than growing the file — a runaway loop must not fill a disk,
// and refusing would change the verb's own exit.
func TestTheHardCapDropsTheRecord(t *testing.T) {
	tracker(t)
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	path := dayPath(time.Now().UTC())
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE, fileMode)
	if err != nil {
		t.Fatal(err)
	}
	// Sparse: the cap is about the size the writer sees, not about bytes
	// this test has to produce.
	if err := f.Truncate(fileCapBytes); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	sample().Close(0, "", "")

	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Size() != int64(fileCapBytes) {
		t.Fatalf("the writer appended past the cap: %d bytes", st.Size())
	}
}

// TestADroppedRecordIsCounted: a record the writer cannot append — past the
// cap, or refused by its open — adds one line naming the day to the drop
// file, Dropped reports it, a written record adds nothing, and the drop file
// is among the data `telemetry clear` deletes (§6.1).
func TestADroppedRecordIsCounted(t *testing.T) {
	tracker(t)
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	at := pinClock(t)

	sample().Close(0, "", "")
	if today, total := Dropped(); today != 0 || total != 0 {
		t.Fatalf("a written record counted as dropped: %d today, %d in all", today, total)
	}

	path := dayPath(at)
	if err := os.Truncate(path, fileCapBytes); err != nil {
		t.Fatal(err)
	}
	sample().Close(0, "", "")
	if today, total := Dropped(); today != 1 || total != 1 {
		t.Fatalf("a record past the cap: Dropped = %d today, %d in all; want 1, 1", today, total)
	}

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, dirMode); err != nil {
		t.Fatal(err)
	}
	sample().Close(0, "", "")
	if today, total := Dropped(); today != 2 || total != 2 {
		t.Fatalf("a record refused by its open: Dropped = %d today, %d in all; want 2, 2", today, total)
	}

	files, err := DataFiles()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(files, filepath.Join(Dir(), dropFileName)) {
		t.Fatalf("DataFiles %v leaves out the drop file, so clear would keep the count", files)
	}
}

// TestAFailedWriteIsADroppedRecord is the third drop cause: a write the
// file refuses reports the line as not written, so the writer counts it.
func TestAFailedWriteIsADroppedRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "read-only")
	if err := os.WriteFile(path, nil, fileMode); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if writeWhole(f, []byte("{}\n")) {
		t.Fatal("a write the file refused was reported as written")
	}
}

// TestATornFragmentDoesNotSwallowTheNextRecord is task #487's full-disk
// case: a short write left a fragment with no newline, and the next append
// starts a line of its own, so tail still reads that record whole.
func TestATornFragmentDoesNotSwallowTheNextRecord(t *testing.T) {
	tracker(t)
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	at := pinClock(t)
	plant(t, dayPath(at), `{"time":"2026-01-01T00:00:00Z","msg":"invo`)

	sample().Close(0, "", "")

	got, err := Tail(TailOptions{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	var whole int
	for _, line := range got.Lines {
		if json.Valid([]byte(line)) {
			whole++
		}
	}
	if whole != 1 {
		t.Fatalf("tail read %d whole records after a torn fragment; want the new one: %q", whole, got.Lines)
	}
}

// TestTailSkipsALineThatIsNoJSON is task #489: a plain day file's line that
// does not decode is no record, so tail skips it and reports the file as
// damaged instead of printing it.
func TestTailSkipsALineThatIsNoJSON(t *testing.T) {
	tracker(t)
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	at := pinClock(t)
	plant(t, dayPath(at), "{\"n\":1}\nnot json at all\n{\"n\":2}\n")

	got, err := Tail(TailOptions{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{`{"n":1}`, `{"n":2}`}; !slices.Equal(got.Lines, want) {
		t.Fatalf("tail printed %q; want only the records %q", got.Lines, want)
	}
	if len(got.Damaged) != 1 {
		t.Fatalf("tail reported %v as damaged; want the day file", got.Damaged)
	}
}

// TestStdoutAtTheNullDeviceIsNoTerminal is task #489: output sent to the
// null device is a script's, so the caller is other, not tty.
func TestStdoutAtTheNullDeviceIsNoTerminal(t *testing.T) {
	t.Setenv(envCaller, "")
	t.Setenv(envClaudeCode, "")
	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	saved := os.Stdout
	os.Stdout = null
	t.Cleanup(func() { os.Stdout = saved; _ = null.Close() })

	if got := callerKind(); got != callerOther {
		t.Fatalf("caller with stdout at %s = %q; want %q", os.DevNull, got, callerOther)
	}
}

// TestTheCallerKindIsNamed reads `caller.kind` off the record for the three
// kinds a caller names or shows: the hooks' own variable, which outranks
// Claude Code's, that one alone, and a terminal. The terminal is stood in for
// by a character device that is not the null device.
func TestTheCallerKindIsNamed(t *testing.T) {
	kind := func(t *testing.T) string {
		t.Helper()

		return textField(t, groupOf(t, sample(), "caller"), "kind")
	}
	t.Run("hook", func(t *testing.T) {
		t.Setenv(envCaller, "hook")
		t.Setenv(envClaudeCode, "1")
		if got := kind(t); got != "hook" {
			t.Fatalf("caller.kind = %q under STRK_CALLER=hook; want hook", got)
		}
	})
	t.Run("claude", func(t *testing.T) {
		t.Setenv(envCaller, "")
		t.Setenv(envClaudeCode, "1")
		if got := kind(t); got != "claude" {
			t.Fatalf("caller.kind = %q under CLAUDECODE=1; want claude", got)
		}
	})
	t.Run("tty", func(t *testing.T) {
		t.Setenv(envCaller, "")
		t.Setenv(envClaudeCode, "")
		device, err := os.OpenFile("/dev/zero", os.O_WRONLY, 0)
		if err != nil {
			t.Skipf("no character device to stand in for a terminal: %v", err)
		}
		saved := os.Stdout
		os.Stdout = device
		t.Cleanup(func() { os.Stdout = saved; _ = device.Close() })

		if got := kind(t); got != "tty" {
			t.Fatalf("caller.kind = %q with stdout at a character device; want tty", got)
		}
	})
}

// TestPruneRemovesExpiredDaysAndStamps: retention is enforced at most once
// per UTC day, and the stamp is what makes that true.
func TestPruneRemovesExpiredDaysAndStamps(t *testing.T) {
	tracker(t)
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	old := time.Now().UTC().AddDate(0, 0, -(retentionDays + 10)).Format(dayLayout)
	expired := filepath.Join(Dir(), old+dataSuffix+gzipSuffix)
	if err := os.WriteFile(expired, []byte("stale"), fileMode); err != nil {
		t.Fatal(err)
	}

	sample().Close(0, "", "")

	if _, err := os.Stat(expired); !os.IsNotExist(err) {
		t.Fatalf("an expired day survived the prune (stat err: %v)", err)
	}
	stamp, err := os.ReadFile(filepath.Join(Dir(), pruneStampName))
	if err != nil {
		t.Fatalf("the prune left no stamp: %v", err)
	}
	if strings.TrimSpace(string(stamp)) != time.Now().UTC().Format(dayLayout) {
		t.Fatalf("the stamp reads %q", strings.TrimSpace(string(stamp)))
	}
}

// TestAnOffSwitchStillPrunesExpiredDays: the retention term holds for what
// was recorded before the journal was switched off, whichever switch did it.
// The call removes the expired days and does nothing else: no record, no
// stamp, no packed day, and no directory where there is none.
func TestAnOffSwitchStillPrunesExpiredDays(t *testing.T) {
	for _, tc := range []struct{ name, env string }{
		{"DO_NOT_TRACK", envDoNotTrack},
		{"STRK_NO_JOURNAL", envNoJournal},
		{"the off marker", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tracker(t)
			if err := os.MkdirAll(Dir(), dirMode); err != nil {
				t.Fatal(err)
			}
			at := pinClock(t)
			day := func(age int) string {
				return filepath.Join(Dir(), at.AddDate(0, 0, -age).Format(dayLayout)+dataSuffix)
			}
			plant(t, day(retentionDays+10), "{\"n\":1}\n")
			plant(t, day(retentionDays+11)+gzipSuffix, "stale")
			kept := "{\"n\":2}\n"
			plant(t, day(1), kept)
			want := []string{filepath.Base(day(1))}
			if tc.env != "" {
				t.Setenv(tc.env, "1")
			} else {
				if err := TurnOff(); err != nil {
					t.Fatal(err)
				}
				want = append(want, offMarkerName)
			}

			sample().Close(0, "", "")

			entries, err := os.ReadDir(Dir())
			if err != nil {
				t.Fatal(err)
			}
			got := make([]string, 0, len(entries))
			for _, e := range entries {
				got = append(got, e.Name())
			}
			if !slices.Equal(got, want) {
				t.Errorf("the journal directory holds %v; want %v", got, want)
			}
			if b, err := os.ReadFile(day(1)); err != nil || string(b) != kept {
				t.Errorf("the day inside the term reads %q (err %v); want %q", b, err, kept)
			}
		})
	}
	t.Run("no journal directory", func(t *testing.T) {
		tracker(t)
		t.Setenv(envNoJournal, "1")

		sample().Close(0, "", "")

		if _, err := os.Stat(Dir()); !os.IsNotExist(err) {
			t.Fatalf("a switched-off call created %s (stat err: %v)", Dir(), err)
		}
	})
}

// TestRecordCarriesNeitherTheSaltNorAnAbsolutePath is §14's privacy line,
// asserted on the bytes that reach the disk.
func TestRecordCarriesNeitherTheSaltNorAnAbsolutePath(t *testing.T) {
	dir := tracker(t)
	const salt = "0123456789abcdefdeadbeefcafef00d"
	saltPath := filepath.Join(dir, instanceDirName, "instance.salt")
	if err := os.WriteFile(saltPath, []byte(salt+"\n"), fileMode); err != nil {
		t.Fatal(err)
	}
	t.Setenv(envClaudeSess, "a-session-id-nobody-may-read")
	t.Setenv(envTraceparent, "00-"+rawTraceID+"-"+rawSpanID+"-01")

	r := sample()
	r.Close(1, "constraint", "#1 → DONE needs a closing note")

	got := records(t)
	if len(got) != 1 {
		t.Fatalf("want one record, got %d", len(got))
	}
	for _, forbidden := range []string{salt, dir, "a-session-id-nobody-may-read", rawTraceID, rawSpanID} {
		if strings.Contains(got[0], forbidden) {
			t.Fatalf("the record carries %q:\n%s", forbidden, got[0])
		}
	}
	if !strings.Contains(got[0], filepath.Base(dir)) {
		t.Fatalf("the record carries no repository basename:\n%s", got[0])
	}
	if !strings.Contains(got[0], digest12(rawSpanID)) {
		t.Fatalf("the record carries no digest of the inherited span id:\n%s", got[0])
	}
}

// The raw W3C ids the privacy test plants in TRACEPARENT: §14 lets only
// their digests reach the record.
const (
	rawTraceID = "4bf92f3577b34da6a3ce929d0e0e4736"
	rawSpanID  = "00f067aa0ba902b7"
)

// TestDigestIfSaltedNeverCreatesTheSalt is §11.1's read-without-create
// accessor, the one the journal writer resolves identity through: absent
// salt, no identity, and — the half that matters — no file created.
func TestDigestIfSaltedNeverCreatesTheSalt(t *testing.T) {
	dir := tracker(t)
	saltPath := filepath.Join(dir, instanceDirName, "instance.salt")

	if _, ok := instance.DigestIfSalted(instanceDirName); ok {
		t.Fatal("an identity was reported without a salt")
	}
	if _, err := os.Stat(saltPath); !os.IsNotExist(err) {
		t.Fatalf("the read-without-create accessor created the salt (stat err: %v)", err)
	}

	want, ok := instance.Digest(instanceDirName)
	if !ok {
		t.Fatal("Digest could not create the salt")
	}
	got, ok := instance.DigestIfSalted(instanceDirName)
	if !ok || got != want {
		t.Fatalf("DigestIfSalted = %q, %v; want %q, true", got, ok, want)
	}
}

// TestCorrGroupIsAbsentWithoutATraceContext is §6.1's `corr`: absent when
// the invocation inherited no trace context, its only source.
func TestCorrGroupIsAbsentWithoutATraceContext(t *testing.T) {
	t.Setenv(envTraceparent, "")
	if _, ok := decode(t, marshal(sample()))["corr"]; ok {
		t.Fatal("the corr group is present with no trace context")
	}
}

// pinClock pins the package clock an hour ahead of the wall clock and
// returns the pinned instant. A planted file carries a wall-clock
// modification time, so at the pinned instant it is already past the close
// grace, and every day name a case derives from the instant stays fixed.
func pinClock(t *testing.T) time.Time {
	t.Helper()

	at := time.Now().UTC().Add(time.Hour)
	now = func() time.Time { return at }
	t.Cleanup(func() { now = time.Now })

	return at
}

// requireLocks skips a case that proves the lock handshake where advisory
// locks are unavailable: off unix, or on a filesystem that refuses them.
func requireLocks(t *testing.T) {
	t.Helper()

	f, err := os.Create(filepath.Join(t.TempDir(), "probe"))
	if err != nil {
		t.Fatal(err)
	}
	got := tryLockShared(f)
	_ = f.Close()
	if got == lockUnavailable {
		t.Skip("advisory locks are unavailable here")
	}
}

func plant(t *testing.T, path, body string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(body), fileMode); err != nil {
		t.Fatal(err)
	}
}

// archiveLines decodes a day's archive through the standard reader, every
// member concatenated, independently of the package's own member walk.
func archiveLines(t *testing.T, day string) []string {
	t.Helper()

	f, err := os.Open(filepath.Join(Dir(), day+dataSuffix+gzipSuffix))
	if err != nil {
		t.Fatalf("no archive for %s: %v", day, err)
	}
	defer func() { _ = f.Close() }()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatalf("the archive does not decode: %v", err)
	}
	b, err := io.ReadAll(zr)
	if err != nil {
		t.Fatalf("the archive does not decode to its end: %v", err)
	}
	var out []string
	for line := range strings.SplitSeq(string(b), "\n") {
		if strings.TrimSpace(line) != "" {
			out = append(out, line)
		}
	}

	return out
}

// noLeftovers asserts that a close left no plain file, claim or temporary
// archive for the day behind.
func noLeftovers(t *testing.T, day string) {
	t.Helper()

	entries, err := os.ReadDir(Dir())
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		name := e.Name()
		claimDay, _, claimed := claimParts(name)
		if name == day+dataSuffix || (claimed && claimDay == day) || strings.HasPrefix(name, tmpPrefix) {
			t.Errorf("the close left %s behind", name)
		}
	}
}

// TestALateDayFileJoinsItsArchive is §6.1's "an archived day is never
// overwritten": a plain file that reappears for a day already archived is
// merged into the archive, and the records archived first survive it.
func TestALateDayFileJoinsItsArchive(t *testing.T) {
	tracker(t)
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	at := pinClock(t)
	yesterday := at.AddDate(0, 0, -1).Format(dayLayout)
	plain := filepath.Join(Dir(), yesterday+dataSuffix)

	plant(t, plain, "{\"n\":1}\n")
	closeFinishedDays(at)
	plant(t, plain, "{\"n\":2}\n")
	closeFinishedDays(at)

	if got, want := archiveLines(t, yesterday), []string{`{"n":1}`, `{"n":2}`}; !slices.Equal(got, want) {
		t.Fatalf("the archive holds %v; want %v", got, want)
	}
	noLeftovers(t, yesterday)
}

// TestAClaimLeftByAKilledCloseIsMergedOnce: the next close merges an orphaned
// claim, a further close does not merge it again, and a claim whose member
// already reached the archive — a close killed between its rename and its
// removal — is removed without a duplicate.
func TestAClaimLeftByAKilledCloseIsMergedOnce(t *testing.T) {
	tracker(t)
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	at := pinClock(t)
	yesterday := at.AddDate(0, 0, -1).Format(dayLayout)
	want := []string{`{"n":1}`, `{"n":2}`}
	plant(t, filepath.Join(Dir(), yesterday+dataSuffix), "{\"n\":1}\n")
	closeFinishedDays(at)
	claim := filepath.Join(Dir(), yesterday+dataSuffix+".00000000000000ff-1-1"+claimSuffix)

	plant(t, claim, "{\"n\":2}\n")
	closeFinishedDays(at)
	closeFinishedDays(at)
	if got := archiveLines(t, yesterday); !slices.Equal(got, want) {
		t.Fatalf("after an orphaned claim the archive holds %v; want %v", got, want)
	}

	plant(t, claim, "{\"n\":2}\n")
	closeFinishedDays(at)
	if got := archiveLines(t, yesterday); !slices.Equal(got, want) {
		t.Fatalf("a claim already merged was merged again: %v; want %v", got, want)
	}
	noLeftovers(t, yesterday)
}

// TestAnAppendToAClaimedFileLandsInTheNewDayFile is the handshake: an
// appender whose open file was claimed before it wrote refuses that file,
// and its retry lands in the new day file rather than in the claim a close
// is about to remove. A claim a close holds locked is refused the same way.
func TestAnAppendToAClaimedFileLandsInTheNewDayFile(t *testing.T) {
	tracker(t)
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	requireLocks(t)
	path := dayPath(pinClock(t))
	line := "{\"late\":true}\n"

	stale, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, fileMode)
	if err != nil {
		t.Fatal(err)
	}
	claim := path + "." + claimID() + claimSuffix
	if err := os.Rename(path, claim); err != nil {
		t.Fatal(err)
	}
	held := appendHeld(stale, path)
	_ = stale.Close()
	if held {
		t.Fatal("the handshake accepted a file no longer at the day's name")
	}
	appendLine(path, []byte(line))
	if b, err := os.ReadFile(path); err != nil || string(b) != line {
		t.Fatalf("the retried append did not land in the new day file: %q (err %v)", b, err)
	}
	if b, err := os.ReadFile(claim); err != nil || len(b) != 0 {
		t.Fatalf("the claim took the late line: %q (err %v)", b, err)
	}

	closer, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = closer.Close() }()
	if tryLockExclusive(closer) != lockHeld {
		t.Fatal("the closer could not take its exclusive lock")
	}
	appender, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	held = appendHeld(appender, path)
	_ = appender.Close()
	if held {
		t.Fatal("the handshake accepted a file a close holds locked")
	}
}

// TestConcurrentClosersLeaveOneArchiveWithEveryRecord: calls closing one day
// at once, each after its own late append, leave one decodable archive that
// holds every record. A close that found the lock held left the day to a
// later call; the last call below is that later call.
func TestConcurrentClosersLeaveOneArchiveWithEveryRecord(t *testing.T) {
	tracker(t)
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	requireLocks(t)
	at := pinClock(t)
	yesterday := at.AddDate(0, 0, -1).Format(dayLayout)
	plain := filepath.Join(Dir(), yesterday+dataSuffix)

	const closers = 8
	want := make([]string, 0, closers)
	var wg sync.WaitGroup
	for i := range closers {
		line := fmt.Sprintf(`{"n":%d}`, i)
		want = append(want, line)
		wg.Go(func() {
			appendLine(plain, []byte(line+"\n"))
			closeFinishedDays(at)
		})
	}
	wg.Wait()
	closeFinishedDays(at)

	got := archiveLines(t, yesterday)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("the archive holds %v; want %v", got, want)
	}
	noLeftovers(t, yesterday)
}

// TestAFreshFinishedDayIsNotClaimed is the close grace: a finished day's file
// modified less than closeGrace ago may still have an append arriving across a
// clock step, so a close leaves it where it is, and the close after the grace
// takes it. The modification time is set, not left to the wall clock.
func TestAFreshFinishedDayIsNotClaimed(t *testing.T) {
	tracker(t)
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	at := time.Now().UTC()
	yesterday := at.AddDate(0, 0, -1).Format(dayLayout)
	plain := filepath.Join(Dir(), yesterday+dataSuffix)
	plant(t, plain, "{\"n\":1}\n")
	modified := at.Add(-closeGrace / 2)
	if err := os.Chtimes(plain, modified, modified); err != nil {
		t.Fatal(err)
	}

	closeFinishedDays(at)
	if _, err := os.Stat(plain); err != nil {
		t.Fatalf("a close claimed a day file inside the grace (stat err: %v)", err)
	}
	if _, err := os.Stat(plain + gzipSuffix); !os.IsNotExist(err) {
		t.Fatalf("a close archived a day file inside the grace (stat err: %v)", err)
	}

	closeFinishedDays(at.Add(closeGrace))
	if got, want := archiveLines(t, yesterday), []string{`{"n":1}`}; !slices.Equal(got, want) {
		t.Fatalf("past the grace the archive holds %v; want %v", got, want)
	}
	noLeftovers(t, yesterday)
}

// TestAProbeLosesNoLocklessAppend: an append out of lock retries writes
// without the lock, so nothing it could hold keeps a probe from unlinking the
// file under it; the probe therefore never creates nor unlinks the day's
// file. The race is run many times over a day with no file yet, the one state
// in which a probe needs a file of its own.
func TestAProbeLosesNoLocklessAppend(t *testing.T) {
	tracker(t)
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	path := dayPath(pinClock(t))

	if !Probe() {
		t.Fatal("the probe reads a writable directory with no day file as unwritable")
	}
	if entries, err := os.ReadDir(Dir()); err != nil || len(entries) != 0 {
		t.Fatalf("the probe left %v behind (err %v)", entries, err)
	}

	const rounds = 3000
	line := "{\"lockless\":true}\n"
	lost := 0
	for range rounds {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		start, done := make(chan struct{}), make(chan struct{})
		go func() {
			defer close(done)
			<-start
			Probe()
		}()
		close(start)
		f, err := openJournal(path, os.O_RDWR|os.O_APPEND|os.O_CREATE, fileMode)
		written := err == nil && writeWhole(f, []byte(line))
		<-done
		if !written {
			t.Fatalf("the append beside the probe was not written (open err: %v)", err)
		}
		if b, err := os.ReadFile(path); err != nil || string(b) != line {
			lost++
		}
	}
	if lost != 0 {
		t.Fatalf("%d of %d appends written without the lock were lost to a probe", lost, rounds)
	}
}

// TestJournalTimingConstantsArePinned holds the two numbers the storage
// design was measured with: the grace a finished day's file must sit
// unmodified before a close claims it, and how many times an append offers
// the lock handshake before it writes without it. Neither is a tuning knob:
// §6.1 of docs/v0-spec.md promises only that the retries are bounded, and
// these two values are the ones the storage-integrity design was measured
// with, so changing one travels the amendment flow, not a commit.
func TestJournalTimingConstantsArePinned(t *testing.T) {
	if closeGrace != 2*time.Second {
		t.Errorf("closeGrace is %v; want 2s — the value the storage-integrity design "+
			"was measured with; change it through an amendment, not a commit", closeGrace)
	}
	if appendAttempts != 3 {
		t.Errorf("appendAttempts is %d; want 3 — the value the storage-integrity design "+
			"was measured with; change it through an amendment, not a commit", appendAttempts)
	}
}

// TestAnAppendOutOfRetriesWritesWithoutTheLock is the residual §6.1 states
// in place of a wait: an append that loses the handshake appendAttempts
// times writes its line anyway rather than dropping it. The lock is held for
// the whole call, so every retry meets it.
func TestAnAppendOutOfRetriesWritesWithoutTheLock(t *testing.T) {
	tracker(t)
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	requireLocks(t)
	path := dayPath(pinClock(t))
	line := "{\"unlocked\":true}\n"

	closer, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, fileMode)
	if err != nil {
		t.Fatal(err)
	}
	if got := tryLockExclusive(closer); got != lockHeld {
		t.Skipf("the exclusive lock could not be taken: %v", got)
	}

	appendLine(path, []byte(line))
	_ = closer.Close()

	if b, err := os.ReadFile(path); err != nil || string(b) != line {
		t.Fatalf("the line was dropped rather than written without the lock: %q (err %v)", b, err)
	}
}

// TestUnderCloseLockExcludesAClose: `telemetry clear` lists and deletes as
// one critical section, so its body never runs while a close holds the lock
// — a close that claimed a listed day file in between would leave a claim
// for a later close to merge back into a fresh archive.
func TestUnderCloseLockExcludesAClose(t *testing.T) {
	tracker(t)
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	requireLocks(t)

	lock, err := os.OpenFile(filepath.Join(Dir(), closeLockName), os.O_RDWR|os.O_CREATE, fileMode)
	if err != nil {
		t.Fatal(err)
	}
	if got := tryLockExclusive(lock); got != lockHeld {
		t.Skipf("the close lock could not be taken: %v", got)
	}
	ran := false
	err = UnderCloseLock(func() error {
		ran = true

		return nil
	})
	if ran {
		t.Error("the body ran while a close held the lock")
	}
	if err == nil || err.Error() != "a close is in progress; retry" {
		t.Errorf("UnderCloseLock returned %v; want the close-in-progress refusal", err)
	}
	_ = lock.Close()

	calls := 0
	if err := UnderCloseLock(func() error {
		calls++

		return nil
	}); err != nil {
		t.Fatalf("UnderCloseLock refused an idle journal: %v", err)
	}
	if calls != 1 {
		t.Errorf("the body ran %d times; want once", calls)
	}
}

// TestTailReadsAMergedClaimOnce: a claim whose member already reached the
// archive — a close killed between its archive rename and its claim removal —
// is read once, from the archive, while a claim not yet merged is still read.
func TestTailReadsAMergedClaimOnce(t *testing.T) {
	tracker(t)
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	at := pinClock(t)
	yesterday := at.AddDate(0, 0, -1).Format(dayLayout)
	claimed := func(id string) string {
		return filepath.Join(Dir(), yesterday+dataSuffix+"."+id+claimSuffix)
	}
	plant(t, filepath.Join(Dir(), yesterday+dataSuffix), "{\"n\":1}\n")
	closeFinishedDays(at)
	plant(t, claimed("00000000000000ff-1-1"), "{\"n\":2}\n")
	closeFinishedDays(at)
	plant(t, claimed("00000000000000ff-1-1"), "{\"n\":2}\n")
	plant(t, claimed("0000000000000100-1-1"), "{\"n\":3}\n")

	res, err := Tail(TailOptions{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{`{"n":1}`, `{"n":2}`, `{"n":3}`}; !slices.Equal(res.Lines, want) {
		t.Fatalf("tail read %v; want every record once, %v", res.Lines, want)
	}
}

// bomb is one gzip member named name that inflates past archiveCapBytes: a
// few kilobytes on disk, more than a day's records once decompressed.
func bomb(t *testing.T, name string) []byte {
	t.Helper()

	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	zw.Name = name
	zeros := make([]byte, 1<<20)
	for written := 0; written <= archiveCapBytes; written += len(zeros) {
		if _, err := zw.Write(zeros); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	return buf.Bytes()
}

// TestADecompressionBombIsBounded: an archive inflating past archiveCapBytes
// is damage to every reader of it, so neither a close nor tail decompresses
// it without bound. A close leaves such an archive as it is and the claim
// beside it, where tail still reads the claim's records; tail names the
// archive as damaged.
func TestADecompressionBombIsBounded(t *testing.T) {
	t.Run("close", func(t *testing.T) {
		tracker(t)
		if err := os.MkdirAll(Dir(), dirMode); err != nil {
			t.Fatal(err)
		}
		at := pinClock(t)
		yesterday := at.AddDate(0, 0, -1).Format(dayLayout)
		archive := filepath.Join(Dir(), yesterday+dataSuffix+gzipSuffix)
		planted := bomb(t, "existing-member")
		plant(t, archive, string(planted))
		plant(t, filepath.Join(Dir(), yesterday+dataSuffix+".00000000000000ff-1-1"+claimSuffix), "{\"n\":1}\n")

		closeFinishedDays(at)

		if b, err := os.ReadFile(archive); err != nil || !bytes.Equal(b, planted) {
			t.Fatalf("the close rewrote an archive it could not decode (err %v)", err)
		}
		res, err := Tail(TailOptions{Limit: 10})
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{`{"n":1}`}; !slices.Equal(res.Lines, want) {
			t.Fatalf("after the close tail reads %v; want the claim's records %v", res.Lines, want)
		}
	})
	t.Run("tail", func(t *testing.T) {
		tracker(t)
		if err := os.MkdirAll(Dir(), dirMode); err != nil {
			t.Fatal(err)
		}
		yesterday := time.Now().UTC().AddDate(0, 0, -1).Format(dayLayout)
		archive := filepath.Join(Dir(), yesterday+dataSuffix+gzipSuffix)
		plant(t, archive, string(bomb(t, "existing-member")))

		res, err := Tail(TailOptions{Limit: 10})
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{archive}; !slices.Equal(res.Damaged, want) {
			t.Fatalf("tail named %v as damaged; want %v", res.Damaged, want)
		}
		if len(res.Lines) != 0 {
			t.Fatalf("tail read %d line(s) out of an archive holding no record", len(res.Lines))
		}
	})
}

// symlink plants path as a symbolic link to target, skipping the case where
// links cannot be made.
func symlink(t *testing.T, target, path string) {
	t.Helper()

	if err := os.Symlink(target, path); err != nil {
		t.Skipf("symbolic links are unavailable here: %v", err)
	}
}

// outside is what every file outside the journal a planted link names holds.
const outside = "a file outside the journal\n"

// unchanged asserts that a file outside the journal still holds outside.
func unchanged(t *testing.T, path string) {
	t.Helper()

	if b, err := os.ReadFile(path); err != nil || string(b) != outside {
		t.Fatalf("the file outside the journal reads %q (err %v); want %q", b, err, outside)
	}
}

// journalHolds reports whether a journal file that is not itself a link holds
// needle, in its bytes or in what they decode to as gzip.
func journalHolds(t *testing.T, needle string) bool {
	t.Helper()

	entries, err := os.ReadDir(Dir())
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Type()&os.ModeSymlink != 0 {
			continue
		}
		b, err := os.ReadFile(filepath.Join(Dir(), e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(b, []byte(needle)) {
			return true
		}
		if zr, err := gzip.NewReader(bytes.NewReader(b)); err == nil {
			decoded, _ := io.ReadAll(zr)
			if bytes.Contains(decoded, []byte(needle)) {
				return true
			}
		}
	}

	return false
}

// TestTheJournalNeverFollowsALink: a symbolic link planted under one of the
// journal's predictable names never lets a close, a prune, an append or a
// probe read, create, truncate or append to the file the link names.
func TestTheJournalNeverFollowsALink(t *testing.T) {
	journal := func(t *testing.T) time.Time {
		t.Helper()

		tracker(t)
		if err := os.MkdirAll(Dir(), dirMode); err != nil {
			t.Fatal(err)
		}

		return pinClock(t)
	}
	scratch := func(t *testing.T) string {
		t.Helper()

		target := filepath.Join(t.TempDir(), "outside")
		plant(t, target, outside)

		return target
	}

	t.Run("claim", func(t *testing.T) {
		at := journal(t)
		yesterday := at.AddDate(0, 0, -1).Format(dayLayout)
		target := scratch(t)
		symlink(t, target, filepath.Join(Dir(), yesterday+dataSuffix+".x"+claimSuffix))

		closeFinishedDays(at)

		unchanged(t, target)
		if journalHolds(t, outside) {
			t.Fatal("a close copied a linked claim's target into the journal")
		}
	})
	t.Run("archive", func(t *testing.T) {
		at := journal(t)
		yesterday := at.AddDate(0, 0, -1).Format(dayLayout)
		target := scratch(t)
		symlink(t, target, filepath.Join(Dir(), yesterday+dataSuffix+gzipSuffix))
		plant(t, filepath.Join(Dir(), yesterday+dataSuffix+".00000000000000ff-1-1"+claimSuffix), "{\"n\":1}\n")

		closeFinishedDays(at)

		unchanged(t, target)
		if journalHolds(t, outside) {
			t.Fatal("a close copied a linked archive's target into the journal")
		}
	})
	t.Run("close-lock", func(t *testing.T) {
		at := journal(t)
		yesterday := at.AddDate(0, 0, -1).Format(dayLayout)
		target := filepath.Join(t.TempDir(), "created-here")
		symlink(t, target, filepath.Join(Dir(), closeLockName))
		plant(t, filepath.Join(Dir(), yesterday+dataSuffix), "{\"n\":1}\n")

		closeFinishedDays(at)

		if _, err := os.Lstat(target); !os.IsNotExist(err) {
			t.Fatalf("a close created a file through a linked close lock (stat err: %v)", err)
		}
	})
	t.Run("prune-stamp", func(t *testing.T) {
		journal(t)
		target := scratch(t)
		symlink(t, target, filepath.Join(Dir(), pruneStampName))

		sample().Close(0, "", "")

		unchanged(t, target)
	})
	t.Run("day-file", func(t *testing.T) {
		at := journal(t)
		target := scratch(t)
		symlink(t, target, dayPath(at))

		sample().Close(0, "", "")
		Probe()

		unchanged(t, target)
	})
	t.Run("hard-link-stamp", func(t *testing.T) {
		// Not gated on locks: the stamp is renamed over its name, never
		// truncated through it, on every platform.
		journal(t)
		target := scratch(t)
		if err := os.Link(target, filepath.Join(Dir(), pruneStampName)); err != nil {
			t.Skipf("hard links are unavailable here: %v", err)
		}

		sample().Close(0, "", "")

		unchanged(t, target)
	})
}

// TestAFileWithASecondNameStaysUsable: a file-sync client holds a hard link
// to each file it uploads for a few seconds, so a journal file with a second
// name takes the append, reads as writable, is read by tail and is archived
// by a close, instead of the record being dropped (task #486).
func TestAFileWithASecondNameStaysUsable(t *testing.T) {
	tracker(t)
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	at := pinClock(t)
	sample().Close(0, "", "")
	snapshot := filepath.Join(t.TempDir(), "sync-snapshot")
	if err := os.Link(dayPath(at), snapshot); err != nil {
		t.Skipf("hard links are unavailable here: %v", err)
	}

	sample().Close(0, "", "")

	if !Probe() {
		t.Fatal("the probe reads a day file with a second name as unwritable")
	}
	got, err := Tail(TailOptions{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Lines) != 2 {
		t.Fatalf("tail read %d records from a day file with a second name; want 2", len(got.Lines))
	}

	yesterday := at.AddDate(0, 0, -1).Format(dayLayout)
	claim := filepath.Join(Dir(), yesterday+dataSuffix+".00000000000000ff-1-1"+claimSuffix)
	plant(t, claim, "{\"n\":1}\n")
	if err := os.Link(claim, filepath.Join(t.TempDir(), "claim-snapshot")); err != nil {
		t.Fatal(err)
	}

	closeFinishedDays(at)

	if got, want := archiveLines(t, yesterday), []string{`{"n":1}`}; !slices.Equal(got, want) {
		t.Fatalf("the archive holds %v; want the claim with a second name merged, %v", got, want)
	}
}

// TestProbeReadsAWriteOnlyDayFileAsNotWritable: the probe opens today's file
// as the writer's append does, so a day file the user can write but not read
// — every append's open refused, every record dropped — reads as not
// writable rather than as a journal that works.
func TestProbeReadsAWriteOnlyDayFileAsNotWritable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a write-only file is not a mode bit on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root opens a file whatever its permission bits")
	}
	tracker(t)
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	at := pinClock(t)
	path := dayPath(at)
	plant(t, path, "{\"n\":1}\n")
	if err := os.Chmod(path, 0o200); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, fileMode) })

	if Probe() {
		t.Fatal("the probe reads a write-only day file as writable, while every append's open is refused")
	}
}

// TestShapeFiveBoundsAndFields is what shape 5 adds (§6.1): `start` to the
// millisecond, positionals and flag values held to 200 runes with `clipped`
// set only when one was cut, the message held to 300 runes, `divergence`
// beside `stale` only when measured, and `rev` either absent or a revision.
func TestShapeFiveBoundsAndFields(t *testing.T) {
	long := strings.Repeat("é", valueClip+50)
	r := sample()
	r.Positionals = []string{"demo", long}
	r.Flags = map[string]string{"note": long, "gate": "make gates"}
	r.Message = strings.Repeat("x", messageClip+100)
	stale, diverged := 0, true
	r.State.Stale, r.State.Divergence = &stale, &diverged
	doc := decode(t, marshal(r))

	var inv struct {
		Start string  `json:"start"`
		Rev   *string `json:"rev"`
	}
	if err := json.Unmarshal(doc["inv"], &inv); err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{3}Z$`).MatchString(inv.Start) {
		t.Errorf("inv.start = %q; want UTC to the millisecond", inv.Start)
	}
	if inv.Rev != nil && !regexp.MustCompile(`^[0-9a-f]{1,12}(\+dirty)?$`).MatchString(*inv.Rev) {
		t.Errorf("inv.rev = %q; want a revision prefix, +dirty at most", *inv.Rev)
	}

	var cmd struct {
		Positionals []string          `json:"positionals"`
		Flags       map[string]string `json:"flags"`
		Clipped     *bool             `json:"clipped"`
	}
	if err := json.Unmarshal(doc["cmd"], &cmd); err != nil {
		t.Fatal(err)
	}
	want := strings.Repeat("é", valueClip) + "…"
	if cmd.Positionals[1] != want || cmd.Flags["note"] != want {
		t.Errorf("a long positional or flag value is not held to %d runes with the marker", valueClip)
	}
	if cmd.Positionals[0] != "demo" || cmd.Flags["gate"] != "make gates" {
		t.Error("a short value was altered")
	}
	if cmd.Clipped == nil || !*cmd.Clipped {
		t.Error("cmd.clipped is not true although a value was cut")
	}

	var result struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal(doc["result"], &result); err != nil {
		t.Fatal(err)
	}
	if got := utf8.RuneCountInString(result.Message); got != messageClip+1 {
		t.Errorf("result.message holds %d runes; want %d and the marker", got, messageClip)
	}

	var state map[string]json.RawMessage
	if err := json.Unmarshal(doc["state"], &state); err != nil {
		t.Fatal(err)
	}
	if string(state["divergence"]) != "true" || string(state["stale"]) != "0" {
		t.Errorf("state carries divergence %s and stale %s; want true and 0", state["divergence"], state["stale"])
	}

	plain := decode(t, marshal(sample()))
	var plainCmd, plainState map[string]json.RawMessage
	if err := json.Unmarshal(plain["cmd"], &plainCmd); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(plain["state"], &plainState); err != nil {
		t.Fatal(err)
	}
	if _, ok := plainCmd["clipped"]; ok {
		t.Error("cmd.clipped is present although nothing was cut")
	}
	if _, ok := plainState["divergence"]; ok {
		t.Error("state.divergence is present on a record that did not measure it")
	}
}

// textField reads one string field of a group, failing when it is absent or
// no string.
func textField(t *testing.T, fields map[string]json.RawMessage, key string) string {
	t.Helper()

	var got string
	if err := json.Unmarshal(fields[key], &got); err != nil {
		t.Fatalf("the field %q is no string: %s (%v)", key, fields[key], err)
	}

	return got
}

// TestStartKeepsTheMillisecond: `inv.start` is the clock's own instant to the
// millisecond, not a whole second spelt with three zeros, so two calls within
// one second still order.
func TestStartKeepsTheMillisecond(t *testing.T) {
	at := time.Date(2026, time.January, 2, 3, 4, 5, 123*int(time.Millisecond), time.UTC)
	now = func() time.Time { return at }
	t.Cleanup(func() { now = time.Now })

	if got, want := textField(t, groupOf(t, Begin(), "inv"), "start"), "2026-01-02T03:04:05.123Z"; got != want {
		t.Fatalf("inv.start = %q; want %q", got, want)
	}
}

// TestTheRevisionIsCutAndMarkedDirty is `inv.rev`'s content: a test binary
// carries no version-control stamp, so the settings are given by hand.
func TestTheRevisionIsCutAndMarkedDirty(t *testing.T) {
	revision := debug.BuildSetting{Key: "vcs.revision", Value: "0123456789abcdef0123456789abcdef01234567"}
	modified := func(v string) debug.BuildSetting { return debug.BuildSetting{Key: "vcs.modified", Value: v} }
	for _, tc := range []struct {
		name     string
		settings []debug.BuildSetting
		want     string
	}{
		{"a revision alone", []debug.BuildSetting{revision}, "0123456789ab"},
		{"a modified tree", []debug.BuildSetting{revision, modified("true")}, "0123456789ab+dirty"},
		{"a clean tree", []debug.BuildSetting{revision, modified("false")}, "0123456789ab"},
		{"no revision", []debug.BuildSetting{modified("true")}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := revisionOf(tc.settings); got != tc.want {
				t.Fatalf("revisionOf = %q; want %q", got, tc.want)
			}
		})
	}
}

// TestInvNamesTheBuildTheDurationAndTheInstance reads the three fields off
// the record on disk: the version this binary reports, the time since the
// start, and the instance digest `prime` prints.
func TestInvNamesTheBuildTheDurationAndTheInstance(t *testing.T) {
	tracker(t)
	digest, ok := instance.Digest(instanceDirName)
	if !ok || digest == "" {
		t.Fatal("the scratch tracker could not be salted")
	}
	r := sample()
	r.Start = r.Start.Add(-1500 * time.Millisecond)

	r.Close(0, "", "")

	lines := records(t)
	if len(lines) != 1 {
		t.Fatalf("want one record, got %d", len(lines))
	}
	var inv struct {
		Build    string `json:"build"`
		Duration int64  `json:"duration_ms"`
		Inst     string `json:"inst"`
	}
	if err := json.Unmarshal(decode(t, []byte(lines[0]))["inv"], &inv); err != nil {
		t.Fatal(err)
	}
	if inv.Build != version.Current() {
		t.Errorf("inv.build = %q; want %q", inv.Build, version.Current())
	}
	if inv.Duration < 1500 || inv.Duration >= 60000 {
		t.Errorf("inv.duration_ms = %d; want at least 1500 and below 60000", inv.Duration)
	}
	if inv.Inst != digest {
		t.Errorf("inv.inst = %q; want %q", inv.Inst, digest)
	}
}

// TestTheSessionKeyAndItsSource is §6.1's `sess`: the digest of the exported
// session id, one per session, or the parent pid and the UTC day without one.
func TestTheSessionKeyAndItsSource(t *testing.T) {
	at := pinClock(t)
	session := func(id string) (string, string) {
		t.Helper()
		t.Setenv(envClaudeSess, id)
		sess := groupOf(t, sample(), "sess")

		return textField(t, sess, "key"), textField(t, sess, "source")
	}

	sum := sha256.Sum256([]byte("session-a"))
	want := hex.EncodeToString(sum[:])[:12]
	first, source := session("session-a")
	if first != want || source != "env" {
		t.Errorf("sess = %q from %q; want %q from env", first, source, want)
	}
	if second, _ := session("session-b"); second == first {
		t.Errorf("two sessions share the key %q", first)
	}
	want = fmt.Sprintf("%d-%s", os.Getppid(), at.Format("2006-01-02"))
	if key, source := session(""); key != want || source != "ppid-date" {
		t.Errorf("without a session id sess = %q from %q; want %q from ppid-date", key, source, want)
	}
}

// TestAFreeTextFlagIsJournalledAsLengthAndDigest is shape 6 (task #422): a
// boolean or structured flag keeps its value, a free-text flag becomes its
// rune count, with a salted digest once the instance has a salt, so equal
// values share a digest and the text is gone.
func TestAFreeTextFlagIsJournalledAsLengthAndDigest(t *testing.T) {
	tracker(t)
	parse := func(args ...string) map[string]string {
		t.Helper()
		fs := flag.NewFlagSet("t", flag.ContinueOnError)
		fs.String("note", "", "")
		fs.String("status", "", "")
		fs.Bool("force", false, "")
		if err := fs.Parse(args); err != nil {
			t.Fatal(err)
		}

		return FlagValues(fs)
	}

	unsalted := parse("--note", "pässword", "--status", "OPEN", "--force")
	if unsalted["note"] != "len:8" || unsalted["status"] != "OPEN" || unsalted["force"] != "true" {
		t.Fatalf("without a salt: %v; want note len:8, status OPEN, force true", unsalted)
	}
	if _, err := os.Stat(filepath.Join(instanceDirName, "instance.salt")); !os.IsNotExist(err) {
		t.Fatalf("recording a free-text flag created the salt (stat err %v)", err)
	}

	if _, ok := instance.Digest(instanceDirName); !ok {
		t.Fatal("the scratch tracker could not be salted")
	}
	first, second := parse("--note", "pässword"), parse("--note", "pässword")
	if !regexp.MustCompile(`^len:8 d:[0-9a-f]{12}$`).MatchString(first["note"]) {
		t.Fatalf("with a salt: note = %q; want len:8 and a 12-hex digest", first["note"])
	}
	if first["note"] != second["note"] {
		t.Fatalf("one value digested twice differs: %q, %q", first["note"], second["note"])
	}
	if other := parse("--note", "another")["note"]; other == first["note"] {
		t.Fatal("two different values share a recorded form")
	}
	if strings.Contains(first["note"], "pässword") {
		t.Fatal("the free-text value reached the record")
	}
	salt, err := os.ReadFile(filepath.Join(instanceDirName, "instance.salt"))
	if err != nil {
		t.Fatal(err)
	}
	salt = bytes.TrimRight(salt, "\n") // the salt is the file's content, its newline dropped (§11.1)
	sum := sha256.Sum256(append(append([]byte{}, salt...), "pässword"...))
	if want := "len:8 d:" + hex.EncodeToString(sum[:])[:12]; first["note"] != want {
		t.Fatalf("note = %q; want %q, SHA-256 over the salt's bytes then the value's", first["note"], want)
	}
	legacy := regexp.MustCompile(`^legacy: len:17 d:[0-9a-f]{12}$`)
	if got := StructuredOrDigest("commits", "legacy: imported by hand"); !legacy.MatchString(got) {
		t.Fatalf("a legacy citation is recorded as %q; want its reason digested", got)
	}
	// The verbs accept the prefix behind white space: an ASCII space, a no-break space.
	for _, lead := range []string{" ", string(rune(0xA0))} {
		if got := StructuredOrDigest("commits", lead+"legacy: imported by hand"); !legacy.MatchString(got) {
			t.Fatalf("a legacy citation behind %+q is recorded as %q; want its reason digested", lead, got)
		}
	}
	if got := StructuredOrDigest("commits", "abc1234..def5678"); got != "abc1234..def5678" {
		t.Fatalf("a commit range is recorded as %q; want it as typed", got)
	}
}

// TestParseTraceparent is §6.1's reading of TRACEPARENT: the W3C grammar
// applied as written, nothing trimmed or case-folded, bounded before it is
// read.
func TestParseTraceparent(t *testing.T) {
	const tr, sp = rawTraceID, rawSpanID
	// atCap is a valid higher-version value padded to exactly the cap.
	higher := "01-" + tr + "-" + sp + "-01-"
	atCap := higher + strings.Repeat("a", traceparentCap-len(higher))
	for _, tc := range []struct {
		name, in string
		ok       bool
	}{
		{"empty", "", false},
		{"sampled", "00-" + tr + "-" + sp + "-01", true},
		{"not sampled", "00-" + tr + "-" + sp + "-00", true},
		{"other flag bits are not read", "00-" + tr + "-" + sp + "-1c", true},
		{"version ff", "ff-" + tr + "-" + sp + "-01", false},
		{"a higher version ignores what follows", "01-" + tr + "-" + sp + "-01-more", true},
		{"a higher version still needs a dash after the flags", "01-" + tr + "-" + sp + "-01x", false},
		{"a higher version still needs four fields", "01-" + tr + "-" + sp, false},
		{"version 00 with a fifth field", "00-" + tr + "-" + sp + "-01-", false},
		{"upper case", "00-" + strings.ToUpper(tr) + "-" + sp + "-01", false},
		{"all-zero trace id", "00-" + strings.Repeat("0", 32) + "-" + sp + "-01", false},
		{"all-zero span id", "00-" + tr + "-" + strings.Repeat("0", 16) + "-01", false},
		{"a leading space", " 00-" + tr + "-" + sp + "-01", false},
		{"a trailing newline", "00-" + tr + "-" + sp + "-01\n", false},
		{"a non-hex byte", "00-" + tr[:31] + "g-" + sp + "-01", false},
		{"a misplaced dash", "00-" + tr + sp[:1] + "-" + sp[1:] + "-01", false},
		{"over the cap", "01-" + tr + "-" + sp + "-01-" + strings.Repeat("a", traceparentCap), false},
		{"exactly the cap", atCap, true},
		{"one byte over the cap", atCap + "a", false},
		{"no dash after the version", "00_" + tr + "-" + sp + "-01", false},
		{"no dash before the flags", "00-" + tr + "-" + sp + "_01", false},
		{"a non-hex version", "0g-" + tr + "-" + sp + "-01", false},
		{"a non-hex span id byte", "00-" + tr + "-" + sp[:15] + "g-01", false},
		{"a non-hex flags byte", "00-" + tr + "-" + sp + "-0g", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gotTrace, gotSpan, ok := parseTraceparent(tc.in)
			if ok != tc.ok {
				t.Fatalf("parseTraceparent(%q) ok = %v; want %v", tc.in, ok, tc.ok)
			}
			if ok && (gotTrace != tr || gotSpan != sp) {
				t.Fatalf("parseTraceparent(%q) = %q, %q; want the raw ids", tc.in, gotTrace, gotSpan)
			}
		})
	}
}

// TestCorrCarriesTheTraceContext is §6.1's `corr.trace` and `corr.span`: the
// digests of a valid TRACEPARENT's ids, absent for a rejected value, and
// `env` stating the variable's presence either way, so a rejected value
// shows as present with no span.
func TestCorrCarriesTheTraceContext(t *testing.T) {
	valid := "00-" + rawTraceID + "-" + rawSpanID + "-01"
	for _, tc := range []struct {
		name, value  string
		wantSpan     bool
		wantPresence bool
	}{
		{"unset", "", false, false},
		{"valid", valid, true, true},
		{"rejected", strings.ToUpper(valid), false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(envTraceparent, tc.value)
			r := sample()
			if !tc.wantSpan {
				if _, ok := decode(t, marshal(r))["corr"]; ok {
					t.Fatal("corr is present without a valid trace context")
				}
			} else {
				corr := groupOf(t, r, "corr")
				var span, trace string
				_ = json.Unmarshal(corr["span"], &span)
				_ = json.Unmarshal(corr["trace"], &trace)
				if span != digest12(rawSpanID) || trace != digest12(rawTraceID) {
					t.Fatalf("corr = %v; want the digests of the trace and span ids", corr)
				}
			}
			var present bool
			if err := json.Unmarshal(groupOf(t, r, "env")[envTraceparent], &present); err != nil || present != tc.wantPresence {
				t.Fatalf("env.%s = %v (%v); want %v", envTraceparent, present, err, tc.wantPresence)
			}
		})
	}
}

// TestCorrIsPresentOnTheTraceContextAlone is §6.1's presence rule read the
// other way: an invocation carries `corr` once it inherited a valid trace
// context, with the two trace keys only.
func TestCorrIsPresentOnTheTraceContextAlone(t *testing.T) {
	t.Setenv(envTraceparent, "00-"+rawTraceID+"-"+rawSpanID+"-01")
	corr := groupOf(t, sample(), "corr")
	if len(corr) != 2 || corr["trace"] == nil || corr["span"] == nil {
		t.Fatalf("corr = %v; want exactly trace and span", corr)
	}
}

// TestTheSummaryReadsTheRecordTheWriterWrites joins the day file's writer to
// its reader: CorrelationSummary decodes only dayRecord's sliver of the
// record, and every other test of it plants hand-written lines, so a writer
// change that renamed or retyped a `corr` key would pass them all while
// `telemetry status` miscounted or dropped the record. A key the sliver does not
// name is ignored whatever its type, so a later shape that only adds keys
// keeps being counted.
func TestTheSummaryReadsTheRecordTheWriterWrites(t *testing.T) {
	tracker(t)
	t.Setenv(envCaller, "")
	t.Setenv(envClaudeCode, "1")
	t.Setenv(envTraceparent, "00-"+rawTraceID+"-"+rawSpanID+"-01")
	r := sample()
	added := `{"caller":{"kind":"claude"},"corr":{"call":"aaaaaaaaaaaa","depth":2,"hops":[1]}}` + "\n"
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	plant(t, dayPath(now().UTC()), string(marshal(r))+added)

	got := TodayCorrelationSummary()
	want := CorrelationSummary{ClaudeTotal: 2, ClaudeWithoutTrace: 1}
	if got != want {
		t.Fatalf("summary = %+v; want %+v", got, want)
	}
}
