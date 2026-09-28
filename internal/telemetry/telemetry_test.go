package telemetry

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Spoloborota/selftracked/internal/instance"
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
// `record_shape` scalar naming shape 3, eight groups — `corr` among them
// once a hook injected an id — and nothing outside them but slog's own
// framing.
func TestRecordCarriesTheEightGroups(t *testing.T) {
	t.Setenv(envTraceparent, "")
	r := sample()
	r.Corr.Call = digest12("a-tool-use-id")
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
	if shape != 3 {
		t.Fatalf("record_shape = %d; want 3", shape)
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
// marker's name each read as off, unlike the correlation marker, which only
// a regular file turns on.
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

	// §11.4's `telemetry hook` is what digests a raw id, and the dispatcher's
	// parser refuses anything but a digest; by the time Close is reached,
	// Corr already carries the digest, so this plants that digest, never the
	// raw form, and checks it lands unchanged — a raw id never reaches the
	// command in the first place.
	const rawCorrID = "a-raw-tool-use-id-nobody-may-read"
	r := sample()
	r.Corr.Call = digest12(rawCorrID)
	r.Close(1, "constraint", "#1 → DONE needs a closing note")

	got := records(t)
	if len(got) != 1 {
		t.Fatalf("want one record, got %d", len(got))
	}
	for _, forbidden := range []string{salt, dir, "a-session-id-nobody-may-read", rawCorrID, rawTraceID, rawSpanID} {
		if strings.Contains(got[0], forbidden) {
			t.Fatalf("the record carries %q:\n%s", forbidden, got[0])
		}
	}
	if !strings.Contains(got[0], filepath.Base(dir)) {
		t.Fatalf("the record carries no repository basename:\n%s", got[0])
	}
	if !strings.Contains(got[0], digest12(rawCorrID)) {
		t.Fatalf("the record carries no digest of the injected correlation id:\n%s", got[0])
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

// TestCorrGroupIsPresentOnlyWithAnInjectedID is §11.4's `corr`: absent when
// no hook injected an id, and — once one is — present with only the keys
// that were actually given, each holding exactly the digest `telemetry
// hook` already computed, never re-digested here.
func TestCorrGroupIsPresentOnlyWithAnInjectedID(t *testing.T) {
	t.Setenv(envTraceparent, "")
	r := sample()
	if _, ok := decode(t, marshal(r))["corr"]; ok {
		t.Fatal("the corr group is present with no injected id")
	}

	r.Corr.Call = digest12("raw-call-id")
	r.Corr.Turn = digest12("raw-turn-id")
	corr := groupOf(t, r, "corr")
	if len(corr) != 2 {
		t.Fatalf("corr = %v; want exactly call and turn", corr)
	}
	var call string
	if err := json.Unmarshal(corr["call"], &call); err != nil || call != digest12("raw-call-id") {
		t.Fatalf("corr.call = %s; want the digest the parser already computed, unchanged", corr["call"])
	}
	if _, ok := corr["agent"]; ok {
		t.Fatal("corr.agent is present without an injected agent id — the main-loop case")
	}
}

// TestCorrGroupPresentOnRoleAlone is §11.4's presence rule: a valid
// `--x-corr` that carried only `role` still produces the group, not just an
// invocation that gave one of `call`/`turn`/`agent`.
func TestCorrGroupPresentOnRoleAlone(t *testing.T) {
	t.Setenv(envTraceparent, "")
	r := sample()
	r.Corr.Role = "Explore"
	corr := groupOf(t, r, "corr")
	if len(corr) != 1 {
		t.Fatalf("corr = %v; want exactly role", corr)
	}
	var role string
	if err := json.Unmarshal(corr["role"], &role); err != nil || role != "Explore" {
		t.Fatalf("corr.role = %s; want %q", corr["role"], "Explore")
	}
}

// TestCorrelationSwitch is §11.4's switch: STRK_CORRELATION=1 or the
// persisted marker turn correlation on, OR'd, and any §6.1 off switch
// silences it too.
func TestCorrelationSwitch(t *testing.T) {
	tracker(t)
	if CorrelationEnabled() {
		t.Fatal("correlation reports enabled with neither the variable nor the marker set")
	}

	t.Setenv(envCorrelation, "1")
	if !CorrelationEnabled() {
		t.Fatal("STRK_CORRELATION=1 did not enable correlation")
	}
	t.Setenv(envCorrelation, "")
	if CorrelationEnabled() {
		t.Fatal("correlation stayed enabled after the variable was unset")
	}

	if err := TurnCorrelationOn(); err != nil {
		t.Fatal(err)
	}
	if !CorrelationEnabled() {
		t.Fatal("the persisted marker did not enable correlation")
	}

	if err := TurnOff(); err != nil {
		t.Fatal(err)
	}
	if CorrelationEnabled() {
		t.Fatal("the journal-wide off switch did not silence correlation")
	}
	if err := TurnOn(); err != nil {
		t.Fatal(err)
	}

	if err := TurnCorrelationOff(); err != nil {
		t.Fatal(err)
	}
	if CorrelationEnabled() {
		t.Fatal("telemetry correlation off did not remove the marker")
	}
}

// TestDataFilesListsTheObserverCounter: `telemetry clear` deletes the
// PermissionRequest observer's own counter file exactly as it deletes every
// other piece of journal data — unlike the off markers, which persist.
func TestDataFilesListsTheObserverCounter(t *testing.T) {
	tracker(t)
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ObserverCounterPath(), []byte("1"), fileMode); err != nil {
		t.Fatal(err)
	}

	files, err := DataFiles()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(files, ObserverCounterPath()) {
		t.Fatalf("DataFiles = %v; want the observer counter listed", files)
	}
}

// TestIncrementObserverCountCreatesNothingWithoutATracker is write's own
// "no tracker here means no journal here" rule, held against the observer
// counter too: a directory with no `.selftracked` gets no journal directory
// created under it just because a PermissionRequest was observed there.
func TestIncrementObserverCountCreatesNothingWithoutATracker(t *testing.T) {
	t.Chdir(t.TempDir())

	IncrementObserverCount()

	if _, err := os.Stat(instanceDirName); !os.IsNotExist(err) {
		t.Fatalf("stat %s: %v; want the tracker directory absent", instanceDirName, err)
	}
	if ObserverCount() != 0 {
		t.Fatalf("ObserverCount = %d; want 0 with no tracker here", ObserverCount())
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

// TestProbeSkipsTheRemoveWhileAnAppendHoldsTheLock: the probe's cleanup is
// an unlink, and an unlink beside a running append would leave that append
// writing into an inode no name points at. The removal therefore runs only
// under the exclusive lock, and a file another call holds is left where it
// is — with the probe still answering writable.
func TestProbeSkipsTheRemoveWhileAnAppendHoldsTheLock(t *testing.T) {
	tracker(t)
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	requireLocks(t)
	path := dayPath(pinClock(t))

	appender, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, fileMode)
	if err != nil {
		t.Fatal(err)
	}
	if got := tryLockShared(appender); got != lockHeld {
		t.Skipf("the appender could not take its shared lock: %v", got)
	}

	if !Probe() {
		t.Fatal("the probe reported the journal unwritable")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("the probe removed a day file an append holds (stat err: %v)", err)
	}

	// The cleanup itself, on the descriptor the probe would have written
	// through: refused while the append holds the file, taken once it is
	// released. It closes the descriptor it was handed, so the second call
	// gets its own.
	probe, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	_ = removeProbeFile(probe, path)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("the cleanup unlinked a locked day file (stat err: %v)", err)
	}
	_ = appender.Close()
	probe, err = os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	_ = removeProbeFile(probe, path)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("the cleanup left the empty day file behind (stat err: %v)", err)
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
// probe read, create, truncate or append to the file the link names, and a
// hard link planted under a claim name never reaches the archive.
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
	t.Run("hard-link", func(t *testing.T) {
		// The link count is read where flock is (open_unix.go shares
		// lock_unix.go's build constraint), so the case is skipped where locks
		// are unavailable — and, over-cautiously, on a filesystem refusing them.
		requireLocks(t)
		at := journal(t)
		yesterday := at.AddDate(0, 0, -1).Format(dayLayout)
		target := scratch(t)
		if err := os.Link(target, filepath.Join(Dir(), yesterday+dataSuffix+".x"+claimSuffix)); err != nil {
			t.Skipf("hard links are unavailable here: %v", err)
		}
		plant(t, filepath.Join(Dir(), yesterday+dataSuffix+".00000000000000ff-1-1"+claimSuffix), "{\"n\":1}\n")

		closeFinishedDays(at)

		unchanged(t, target)
		if got, want := archiveLines(t, yesterday), []string{`{"n":1}`}; !slices.Equal(got, want) {
			t.Fatalf("the archive holds %v; want only the journal's own claim %v, never a hard-linked claim's target", got, want)
		}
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
// digests of a valid TRACEPARENT's ids beside any `--x-corr` key, absent for
// a rejected value, and `env` stating the variable's presence either way, so
// a rejected value shows as present with no span.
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
			r.Corr.Role = "Explore"
			corr := groupOf(t, r, "corr")
			var span, trace string
			_ = json.Unmarshal(corr["span"], &span)
			_ = json.Unmarshal(corr["trace"], &trace)
			if tc.wantSpan && (span != digest12(rawSpanID) || trace != digest12(rawTraceID)) {
				t.Fatalf("corr = %v; want the digests of the trace and span ids", corr)
			}
			if !tc.wantSpan && (corr["span"] != nil || corr["trace"] != nil) {
				t.Fatalf("corr = %v; want no trace context", corr)
			}
			if _, ok := corr["role"]; !ok {
				t.Fatalf("corr = %v; the --x-corr key was lost beside the trace context", corr)
			}
			var present bool
			if err := json.Unmarshal(groupOf(t, r, "env")[envTraceparent], &present); err != nil || present != tc.wantPresence {
				t.Fatalf("env.%s = %v (%v); want %v", envTraceparent, present, err, tc.wantPresence)
			}
		})
	}
}

// TestCorrIsPresentOnTheTraceContextAlone is §6.1's presence rule read the
// other way: an invocation no hook rewrote still carries `corr` once it
// inherited a valid trace context, with the two trace keys only.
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
	r.Corr.Call = digest12("a-tool-use-id")
	added := `{"caller":{"kind":"claude"},"corr":{"call":"aaaaaaaaaaaa","depth":2,"hops":[1]}}` + "\n"
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	plant(t, dayPath(now().UTC()), string(marshal(r))+added)

	got := TodayCorrelationSummary()
	want := CorrelationSummary{HasCorr: true, ClaudeTotal: 2, ClaudeWithoutCorr: 0, ClaudeWithoutTrace: 1}
	if got != want {
		t.Fatalf("summary = %+v; want %+v", got, want)
	}
}
