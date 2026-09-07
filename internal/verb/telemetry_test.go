package verb

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/telemetry"
)

// journalHome seeds a tracker, makes it the working directory and returns
// the journal directory as the verbs name it.
func journalHome(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	t.Setenv("DO_NOT_TRACK", "")
	t.Setenv("STRK_NO_JOURNAL", "")
	if err := os.MkdirAll(telemetry.Dir(), 0o750); err != nil {
		t.Fatal(err)
	}

	return telemetry.Dir()
}

// writeDay plants one day file, the shape the writer would have appended.
func writeDay(t *testing.T, day string, lines ...string) {
	t.Helper()

	body := strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(telemetry.Dir(), day+".jsonl"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func journalRecord(verbName string) string { return `{"cmd":{"verb":"` + verbName + `"}}` }

// runSubverb runs one telemetry sub against a buffer and returns its stdout.
func runSubverb(t *testing.T, body func(e *cli.Env) error) string {
	t.Helper()

	var out strings.Builder
	if err := body(&cli.Env{Stdout: &out, Stderr: &out}); err != nil {
		t.Fatalf("the subverb refused: %v", err)
	}

	return out.String()
}

// TestTelemetryStatusReportsTheWriterState is §6.2's status row: the four
// fields, and `writable` probed at the moment of asking.
func TestTelemetryStatusReportsTheWriterState(t *testing.T) {
	journalHome(t)

	got := runSubverb(t, telemetryStatus)

	for _, want := range []string{
		"enabled: true", "disabled_by: -", "writable: true", "path: " + telemetry.Dir(),
	} {
		if !strings.Contains(got, want) {
			t.Errorf("status omits %q:\n%s", want, got)
		}
	}
}

// TestTelemetryStatusNamesTheSwitchThatDisabledIt: the report says WHAT
// disabled the writer, which is the whole difference between a broken
// journal and a switched-off one.
func TestTelemetryStatusNamesTheSwitchThatDisabledIt(t *testing.T) {
	journalHome(t)
	t.Setenv("DO_NOT_TRACK", "1")

	got := runSubverb(t, telemetryStatus)

	if !strings.Contains(got, "enabled: false") || !strings.Contains(got, "disabled_by: DO_NOT_TRACK") {
		t.Fatalf("status does not name the switch:\n%s", got)
	}
}

// TestTelemetryOffAndOnMoveTheMarker is the persisted switch: `off` writes
// the marker inside the journal directory (covered by §9's anchored
// gitignore pattern), `on` removes it.
func TestTelemetryOffAndOnMoveTheMarker(t *testing.T) {
	dir := journalHome(t)
	marker := filepath.Join(dir, "off")

	off := runSubverb(t, func(e *cli.Env) error { return telemetrySwitch(e, false) })
	if !strings.Contains(off, "telemetry: off") {
		t.Fatalf("off printed %q", off)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("off wrote no marker: %v", err)
	}
	on := runSubverb(t, func(e *cli.Env) error { return telemetrySwitch(e, true) })
	if !strings.Contains(on, "telemetry: on") {
		t.Fatalf("on printed %q", on)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("on left the marker behind (stat err: %v)", err)
	}
}

// TestTelemetryPathPrintsTheRelativeDirectory: §14 keeps an absolute path
// off this surface.
func TestTelemetryPathPrintsTheRelativeDirectory(t *testing.T) {
	journalHome(t)

	got := strings.TrimSpace(runSubverb(t, telemetryPath))

	if got != telemetry.Dir() || filepath.IsAbs(got) {
		t.Fatalf("path printed %q; want the relative %q", got, telemetry.Dir())
	}
}

// TestTelemetryClearNamesThenDeletesAndKeepsTheMarker is §6.2's clear row:
// the owner's records are named before they are destroyed, and the switch
// they set survives.
func TestTelemetryClearNamesThenDeletesAndKeepsTheMarker(t *testing.T) {
	dir := journalHome(t)
	today := time.Now().UTC().Format("2006-01-02")
	writeDay(t, today, journalRecord("prime"))
	if err := telemetry.TurnOff(); err != nil {
		t.Fatal(err)
	}
	day := filepath.Join(dir, today+".jsonl")

	got := runSubverb(t, telemetryClear)

	if !strings.Contains(got, day) {
		t.Fatalf("clear deleted %s without naming it:\n%s", day, got)
	}
	if _, err := os.Stat(day); !os.IsNotExist(err) {
		t.Fatalf("clear left the day file (stat err: %v)", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "off")); err != nil {
		t.Fatalf("clear removed the off marker: %v", err)
	}
}

// TestTelemetryTailFiltersAndOrders is §6.2's tail row: newest days first,
// the limit honoured, the verb filter applied, the `--since` bound
// selecting which days are opened, and the output oldest-first so the most
// recent record is the last line read.
func TestTelemetryTailFiltersAndOrders(t *testing.T) {
	journalHome(t)
	now := time.Now().UTC()
	today, yesterday := now.Format("2006-01-02"), now.AddDate(0, 0, -1).Format("2006-01-02")
	writeDay(t, yesterday, journalRecord("prime"))
	writeDay(t, today, journalRecord("prime"), journalRecord("list"), journalRecord("show"))

	limited := outLines(runSubverb(t, func(e *cli.Env) error { return telemetryTail(e, "", "", 2) }))
	if len(limited) != 2 || limited[0] != journalRecord("list") || limited[1] != journalRecord("show") {
		t.Fatalf("--limit 2 returned %v", limited)
	}

	filtered := outLines(runSubverb(t, func(e *cli.Env) error { return telemetryTail(e, "", "prime", 10) }))
	if len(filtered) != 2 {
		t.Fatalf("--verb prime returned %v", filtered)
	}

	bounded := outLines(runSubverb(t, func(e *cli.Env) error { return telemetryTail(e, today, "prime", 10) }))
	if len(bounded) != 1 {
		t.Fatalf("--since %s --verb prime returned %v", today, bounded)
	}
}

// TestTelemetryTailRefusesAMalformedSince: a reference that names no day is
// a shape violation, not an empty result.
func TestTelemetryTailRefusesAMalformedSince(t *testing.T) {
	journalHome(t)

	err := telemetryTail(&cli.Env{Stdout: os.Stderr, Stderr: os.Stderr}, "last tuesday", "", 10)

	var coded *cli.CodedError
	if !errors.As(err, &coded) || coded.Code != "usage" {
		t.Fatalf("want a usage refusal, got %v", err)
	}
}

// TestTelemetryRefusesOutsideATracker: the journal lives inside
// `.selftracked/`, so a directory without one has no journal to report on.
func TestTelemetryRefusesOutsideATracker(t *testing.T) {
	t.Chdir(t.TempDir())

	err := telemetryStatus(&cli.Env{Stdout: os.Stderr, Stderr: os.Stderr})

	var coded *cli.CodedError
	if !errors.As(err, &coded) || coded.Code != codeNotFound {
		t.Fatalf("want a not-found refusal, got %v", err)
	}
}

// TestNoTelemetrySubWritesATrackerRow is §6.2's "none writes a tracker
// row": the events count is the ground truth, and it does not move.
func TestNoTelemetrySubWritesATrackerRow(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	t.Setenv("DO_NOT_TRACK", "")
	t.Setenv("STRK_NO_JOURNAL", "")

	before := eventCount(t, dir)
	subs := []func(e *cli.Env) error{
		telemetryStatus,
		telemetryPath,
		func(e *cli.Env) error { return telemetrySwitch(e, false) },
		func(e *cli.Env) error { return telemetrySwitch(e, true) },
		telemetryClear,
		func(e *cli.Env) error { return telemetryTail(e, "", "", 5) },
	}
	for _, sub := range subs {
		_ = runSubverb(t, sub)
	}
	if after := eventCount(t, dir); after != before {
		t.Fatalf("a telemetry sub wrote to the database: events %d → %d", before, after)
	}
}

func outLines(out string) []string {
	var got []string
	for line := range strings.SplitSeq(out, "\n") {
		if strings.TrimSpace(line) != "" {
			got = append(got, line)
		}
	}

	return got
}
