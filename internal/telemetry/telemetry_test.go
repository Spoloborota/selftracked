package telemetry

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Spoloborota/selftracked/internal/instance"
)

// tracker builds a scratch working directory holding an (empty) tracker and
// makes it the process's own, exactly as every verb test does. The two
// environment switches are neutralised: a developer who exports DO_NOT_TRACK
// must not silently turn these assertions into no-ops.
func tracker(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.MkdirAll(filepath.Join(dir, instanceDirName), dirMode); err != nil {
		t.Fatal(err)
	}
	t.Setenv(envDoNotTrack, "")
	t.Setenv(envNoJournal, "")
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

// TestRecordCarriesTheSevenGroups is §6.1's shape: one wide record, seven
// groups, and nothing outside them but slog's own framing.
func TestRecordCarriesTheSevenGroups(t *testing.T) {
	doc := decode(t, marshal(sample()))
	for _, group := range []string{"inv", "sess", "caller", "cmd", "result", "state", "env"} {
		if _, ok := doc[group]; !ok {
			t.Errorf("the record carries no %q group", group)
		}
	}
	// slog's own framing keys are the only others admitted: an eighth group
	// would be a field nobody declared.
	known := map[string]bool{
		"inv": true, "sess": true, "caller": true, "cmd": true, "result": true,
		"state": true, "env": true, "time": true, "level": true, "msg": true,
	}
	for key := range doc {
		if !known[key] {
			t.Errorf("the record carries an undeclared top-level key %q", key)
		}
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

// TestWriterFailsOpenOnAReadOnlyDirectory is §6.1's absolute fail-open: the
// write function returns normally, nothing is written, nothing panics.
func TestWriterFailsOpenOnAReadOnlyDirectory(t *testing.T) {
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
// once the day closes, the plain original removed.
func TestAClosedDayIsGzipped(t *testing.T) {
	tracker(t)
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	yesterday := time.Now().UTC().AddDate(0, 0, -1).Format(dayLayout)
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

	sample().Close(1, "constraint", "#1 → DONE needs a closing note")

	got := records(t)
	if len(got) != 1 {
		t.Fatalf("want one record, got %d", len(got))
	}
	for _, forbidden := range []string{salt, dir, "a-session-id-nobody-may-read"} {
		if strings.Contains(got[0], forbidden) {
			t.Fatalf("the record carries %q:\n%s", forbidden, got[0])
		}
	}
	if !strings.Contains(got[0], filepath.Base(dir)) {
		t.Fatalf("the record carries no repository basename:\n%s", got[0])
	}
}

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
