package verb

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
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
	t.Setenv("TRACEPARENT", "")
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

// TestTelemetryStatusReportsDroppedRecords is §6.2's `dropped`: the drop
// file's lines counted for today and in all, in text and under --json.
func TestTelemetryStatusReportsDroppedRecords(t *testing.T) {
	journalHome(t)
	today := time.Now().UTC().Format("2006-01-02")
	body := "2000-01-01\n" + today + "\n" + today + "\n"
	if err := os.WriteFile(filepath.Join(telemetry.Dir(), ".dropped"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	if got := runSubverb(t, telemetryStatus); !strings.Contains(got, "dropped: 2 today, 3 since cleared") {
		t.Fatalf("status does not report the drops:\n%s", got)
	}
	doc := runSubverb(t, func(e *cli.Env) error {
		e.JSON = true

		return telemetryStatus(e)
	})
	var status struct {
		Today *int `json:"dropped_today"`
		Total *int `json:"dropped_total"`
	}
	if err := json.Unmarshal([]byte(doc), &status); err != nil || status.Today == nil || status.Total == nil ||
		*status.Today != 2 || *status.Total != 3 {
		t.Fatalf("status --json does not report dropped_today 2 and dropped_total 3 (err %v):\n%s", err, doc)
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

// TestTelemetryOnNamesWhatStillKeepsItOff: the marker is one switch of three,
// so `on` under an environment switch names it as `status` does and its
// `enabled` is the journal's own state.
func TestTelemetryOnNamesWhatStillKeepsItOff(t *testing.T) {
	journalHome(t)
	on := func(asJSON bool) string {
		t.Helper()

		return runSubverb(t, func(e *cli.Env) error {
			e.JSON = asJSON

			return telemetrySwitch(e, true)
		})
	}
	enabled := func() bool {
		t.Helper()

		var doc struct {
			Enabled *bool `json:"enabled"`
		}
		out := on(true)
		if err := json.Unmarshal([]byte(out), &doc); err != nil || doc.Enabled == nil {
			t.Fatalf("on --json carries no enabled (err %v):\n%s", err, out)
		}

		return *doc.Enabled
	}

	if got := on(false); got != "telemetry: on\n" {
		t.Errorf("on with no other switch printed %q; want its one line", got)
	}
	if !enabled() {
		t.Error("on --json says enabled false with no switch set")
	}

	t.Setenv("DO_NOT_TRACK", "1")
	got := on(false)
	if !strings.Contains(got, "telemetry: on\n") || !strings.Contains(got, "disabled_by: DO_NOT_TRACK\n") {
		t.Errorf("on under DO_NOT_TRACK does not name it:\n%s", got)
	}
	if enabled() {
		t.Error("on --json says enabled true under DO_NOT_TRACK")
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

// TestTelemetryClearResetsTheDropCount: the drop file is among the data
// `telemetry clear` deletes, so the count `status` reports "since cleared"
// reads 0 once the journal was cleared, not the count from before.
func TestTelemetryClearResetsTheDropCount(t *testing.T) {
	dir := journalHome(t)
	today := time.Now().UTC().Format("2006-01-02")
	drop := filepath.Join(dir, ".dropped")
	if err := os.WriteFile(drop, []byte("2000-01-01\n"+today+"\n"+today+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := runSubverb(t, telemetryStatus); !strings.Contains(got, "dropped: 2 today, 3 since cleared") {
		t.Fatalf("status does not report the planted drops:\n%s", got)
	}

	runSubverb(t, telemetryClear)

	if _, err := os.Stat(drop); !os.IsNotExist(err) {
		t.Fatalf("clear left the drop file (stat err: %v)", err)
	}
	if got := runSubverb(t, telemetryStatus); !strings.Contains(got, "dropped: 0 today, 0 since cleared") {
		t.Fatalf("status after clear does not read 0 since cleared:\n%s", got)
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

// TestTelemetryTailEscapesWhatATerminalWouldObey: a C1 control, a bidi
// override and a format rune beyond the 16-bit range, stored raw in a record,
// reach the text form only as JSON escapes, and the line still decodes to the
// stored record. The runes are built from their numbers, so no tracked file
// holds them.
func TestTelemetryTailEscapesWhatATerminalWouldObey(t *testing.T) {
	journalHome(t)
	hostile := string([]rune{0x9b, 0x202e, 0xe0001, 0x7f, 0x2028, 0x2029})
	planted := `{"cmd":{"verb":"show","positionals":["a` + hostile + `\\é"]}}`
	writeDay(t, time.Now().UTC().Format("2006-01-02"), planted)

	got := runSubverb(t, func(e *cli.Env) error { return telemetryTail(e, "", "", 10) })

	if strings.ContainsAny(got, hostile) {
		t.Errorf("tail printed a rune a terminal would obey: %+q", got)
	}
	var want, printed any
	if err := json.Unmarshal([]byte(planted), &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(got), &printed); err != nil {
		t.Fatalf("the printed line is no JSON: %v\n%+q", err, got)
	}
	if !reflect.DeepEqual(printed, want) {
		t.Errorf("the printed line decodes to %+q; want %+q", printed, want)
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

// runSubverbSplit is runSubverb with the two streams kept apart, for a case
// that must show which of them a line went to.
func runSubverbSplit(t *testing.T, body func(e *cli.Env) error) (string, string) {
	t.Helper()

	var out, errOut strings.Builder
	if err := body(&cli.Env{Stdout: &out, Stderr: &errOut}); err != nil {
		t.Fatalf("the subverb refused: %v", err)
	}

	return out.String(), errOut.String()
}

// TestTelemetryStatusReportsTheCap is §6.2's `capped`: today's file at the
// per-file cap reads capped in both output forms.
func TestTelemetryStatusReportsTheCap(t *testing.T) {
	dir := journalHome(t)
	day := filepath.Join(dir, time.Now().UTC().Format("2006-01-02")+".jsonl")
	f, err := os.OpenFile(day, os.O_WRONLY|os.O_CREATE, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	// Sparse, as the writer's own hard-cap test plants it.
	if err := f.Truncate(telemetry.FileCapBytes); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	if got := runSubverb(t, telemetryStatus); !strings.Contains(got, "capped: true") {
		t.Fatalf("status does not report the cap:\n%s", got)
	}
	doc := runSubverb(t, func(e *cli.Env) error {
		e.JSON = true

		return telemetryStatus(e)
	})
	var status struct {
		Capped bool `json:"capped"`
	}
	if err := json.Unmarshal([]byte(doc), &status); err != nil || !status.Capped {
		t.Fatalf("status --json does not report the cap (err %v):\n%s", err, doc)
	}
}

// TestTelemetryStatusUnderAnOffSwitchCreatesNoDirectory: asking must not
// create the journal an off switch keeps from existing, and an absent
// directory reads as not writable.
func TestTelemetryStatusUnderAnOffSwitchCreatesNoDirectory(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	t.Setenv("DO_NOT_TRACK", "1")
	t.Setenv("STRK_NO_JOURNAL", "")

	got := runSubverb(t, telemetryStatus)

	if !strings.Contains(got, "writable: false") {
		t.Fatalf("status calls an absent directory writable:\n%s", got)
	}
	if _, err := os.Stat(telemetry.Dir()); !os.IsNotExist(err) {
		t.Fatalf("status created %s under an off switch (stat err: %v)", telemetry.Dir(), err)
	}
}

// TestTelemetryTailSalvagesADamagedArchive is §6.2's damaged-archive
// sentence: the complete records before the damage are printed, stderr
// carries exactly one notice naming the file, and the exit stays 0.
func TestTelemetryTailSalvagesADamagedArchive(t *testing.T) {
	journalHome(t)
	yesterday := time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02")
	whole := gzipMember(t, journalRecord("prime"), journalRecord("list"), journalRecord("show"))
	// The second member is cut two bytes into its compressed data: its
	// header decodes, its record does not.
	const gzipHeaderBytes = 10
	torn := gzipMember(t, journalRecord("done"))[:gzipHeaderBytes+2]
	archive := filepath.Join(telemetry.Dir(), yesterday+".jsonl.gz")
	if err := os.WriteFile(archive, append(whole, torn...), 0o600); err != nil {
		t.Fatal(err)
	}

	stdout, stderr := runSubverbSplit(t, func(e *cli.Env) error { return telemetryTail(e, "", "", 10) })

	want := []string{journalRecord("prime"), journalRecord("list"), journalRecord("show")}
	if got := outLines(stdout); !slices.Equal(got, want) {
		t.Fatalf("tail printed %v; want %v", got, want)
	}
	if wantErr := "telemetry tail: skipped undecodable data in " + archive + "\n"; stderr != wantErr {
		t.Fatalf("stderr = %q; want %q", stderr, wantErr)
	}
}

// gzipMember is one complete gzip member holding the lines.
func gzipMember(t *testing.T, lines ...string) []byte {
	t.Helper()

	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write([]byte(strings.Join(lines, "\n") + "\n")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	return buf.Bytes()
}

// TestTouchedOfTypesEveryProducersSpelling is §6.1's closed vocabulary read
// off the entity spellings the producers write: each class is typed, and
// the two entities with no type — the pending skip marker and a corpus
// fingerprint — are not listed.
func TestTouchedOfTypesEveryProducersSpelling(t *testing.T) {
	for _, tc := range []struct {
		name string
		ev   Event
		want telemetry.TouchedID
		ok   bool
	}{
		{"task entity", Event{Entity: "#7", Event: evCreate}, telemetry.TouchedID{T: telemetry.TouchTask, ID: "#7"}, true},
		{
			"epic entity",
			Event{Entity: "epic:demo", Event: evEpic},
			telemetry.TouchedID{T: telemetry.TouchEpic, ID: "epic:demo"},
			true,
		},
		{
			"story entity",
			Event{Entity: "epic:demo/S2", Event: evStory},
			telemetry.TouchedID{T: telemetry.TouchStory, ID: "epic:demo/S2"},
			true,
		},
		{
			"a configuration key",
			Event{Entity: "idle_days", Event: evConfig},
			telemetry.TouchedID{T: telemetry.TouchConfig, ID: "idle_days"},
			true,
		},
		{
			"a dictionary token",
			Event{Entity: "adr@web", Event: evPaths},
			telemetry.TouchedID{T: telemetry.TouchPath, ID: "adr@web"},
			true,
		},
		{
			"an imported dictionary token",
			Event{Entity: "research", Event: evImport},
			telemetry.TouchedID{T: telemetry.TouchPath, ID: "research"},
			true,
		},
		{
			"an archived artifact",
			Event{Entity: "adr@web:notes/one.md", Event: evArchive},
			telemetry.TouchedID{T: telemetry.TouchArtifact, ID: "adr@web:notes/one.md"},
			true,
		},
		{
			"an unarchived artifact",
			Event{Entity: "research:two.md", Event: evUnarchive},
			telemetry.TouchedID{T: telemetry.TouchArtifact, ID: "research:two.md"},
			true,
		},
		{"the pending skip marker", gateSkipEvent("2020-01-02T03:04:05Z"), telemetry.TouchedID{}, false},
		{
			"a corpus fingerprint",
			Event{Entity: corpusEntityPrefix + "00ff", Event: evImport},
			telemetry.TouchedID{},
			false,
		},
		{"an empty entity", Event{Entity: "", Event: evCreate}, telemetry.TouchedID{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := touchedOf(tc.ev)
			if ok != tc.ok || got != tc.want {
				t.Fatalf("touchedOf(%+v) = %+v, %v; want %+v, %v", tc.ev, got, ok, tc.want, tc.ok)
			}
		})
	}
}

// eventVocabularyCheck reads the events table's allow-list out of its DDL:
// the IN list of `CHECK (event IN (...))`, which spans several lines.
var eventVocabularyCheck = regexp.MustCompile(`CHECK \(event IN\s*\(([^)]*)\)`)

// eventTyping is one spelling a producer of an event writes into
// `events.entity`, and what §6.1's `touched` makes of it: a typed id, or —
// ok false — an entity the record never lists.
type eventTyping struct {
	event  string
	entity string
	want   string
	ok     bool
}

// typedAs is a row whose entity touchedOf lists as type want. The row is
// built by a call, so the event names — which the producers' registrations
// spell too — are not restated as table literals.
func typedAs(event, entity, want string) eventTyping {
	return eventTyping{event: event, entity: entity, want: want, ok: true}
}

// neverListed is a row whose entity §6.1 never lists in `touched`.
func neverListed(event, entity string) eventTyping {
	return eventTyping{event: event, entity: entity}
}

// TestEveryEventTypeHasATypingRule ties touchedOf to the schema's event
// vocabulary: every event name ddl.sql admits has at least one row here
// naming an entity spelling its producers write and the type §6.1's closed
// set gives it, and the table's event set must equal the vocabulary exactly.
// A new event type therefore fails here until someone decides how its entity
// is typed — the silent drop TestTouchedOfTypesEveryProducersSpelling cannot
// see, because it lists only the producers someone remembered.
func TestEveryEventTypeHasATypingRule(t *testing.T) {
	corpus := corpusEntityPrefix + corpusFingerprint([]byte("a corpus"))
	// Every spelling below is the one a producer writes (the §4 grammar, or
	// the verbatim token of the instance-scoped events); the two ok-false
	// rows are §6.1's exclusions — the pending skip marker is a file flag,
	// not an entity, and a corpus fingerprint names no entity (R8).
	typings := []eventTyping{
		typedAs("create", "#1", telemetry.TouchTask),
		typedAs("edit", "#1", telemetry.TouchTask),
		typedAs("edit", "epic:demo", telemetry.TouchEpic),
		typedAs("edit", "epic:demo/S1", telemetry.TouchStory),
		typedAs("set-status", "#1", telemetry.TouchTask),
		typedAs("reopen", "#1", telemetry.TouchTask),
		typedAs("park", "#1", telemetry.TouchTask),
		typedAs("unpark", "#1", telemetry.TouchTask),
		typedAs("rel", "#1", telemetry.TouchTask),
		typedAs("link", "#1", telemetry.TouchTask),
		typedAs("link", "epic:demo", telemetry.TouchEpic),
		typedAs("unlink", "#1", telemetry.TouchTask),
		typedAs("unlink", "epic:demo", telemetry.TouchEpic),
		typedAs("archive", "adr@web:notes/one.md", telemetry.TouchArtifact),
		typedAs("unarchive", "research:two.md", telemetry.TouchArtifact),
		typedAs("story", "epic:demo/S1", telemetry.TouchStory),
		typedAs("worklog", "epic:demo", telemetry.TouchEpic),
		typedAs("worklog", "epic:demo/S1", telemetry.TouchStory),
		typedAs("criteria", "epic:demo", telemetry.TouchEpic),
		typedAs("epic", "epic:demo", telemetry.TouchEpic),
		typedAs("paths", "adr@web", telemetry.TouchPath),
		typedAs("config", "idle_days", telemetry.TouchConfig),
		typedAs("import", "#1", telemetry.TouchTask),
		typedAs("import", "epic:demo", telemetry.TouchEpic),
		typedAs("import", "epic:demo/S1", telemetry.TouchStory),
		typedAs("import", "research", telemetry.TouchPath),
		neverListed("import", corpus),
		neverListed("gate-skip", gateSkipEvent("2020-01-02T03:04:05Z").Entity),
	}

	matches := eventVocabularyCheck.FindAllStringSubmatch(tableDDL(t, "events"), -1)
	if len(matches) != 1 {
		t.Fatalf("ddl.sql declares %d event vocabularies on events, want exactly 1", len(matches))
	}
	toks := statusEnumToken.FindAllStringSubmatch(matches[0][1], -1)
	vocabulary := make([]string, 0, len(toks))
	for _, tok := range toks {
		vocabulary = append(vocabulary, tok[1])
	}
	if len(vocabulary) == 0 {
		t.Fatal("ddl.sql's event CHECK lists no event")
	}
	covered := map[string]bool{}
	for _, c := range typings {
		covered[c.event] = true
	}
	for _, name := range vocabulary {
		if !covered[name] {
			t.Errorf("event %q is in ddl.sql's vocabulary but has no typing rule here", name)
		}
	}
	for _, c := range typings {
		if !slices.Contains(vocabulary, c.event) {
			t.Errorf("event %q has a typing rule but is not in ddl.sql's vocabulary %v", c.event, vocabulary)
		}
		ev := Event{Entity: c.entity, Event: c.event}
		got, ok := touchedOf(ev)
		want := telemetry.TouchedID{}
		if c.ok {
			want = telemetry.TouchedID{T: c.want, ID: c.entity}
		}
		if ok != c.ok || got != want {
			t.Errorf("touchedOf(%+v) = %+v, %v; want %+v, %v", ev, got, ok, want, c.ok)
		}
	}
}

// TestPublishCommittedMarksTheRowAndCollapsesDuplicates: a committed events
// row sets `wrote_row`, two rows about one entity list it once, and the
// skip marker's row sets the row marker without being listed.
func TestPublishCommittedMarksTheRowAndCollapsesDuplicates(t *testing.T) {
	telemetry.ResetPublished()
	t.Cleanup(telemetry.ResetPublished)

	publishCommitted([]Event{
		gateSkipEvent("2020-01-02T03:04:05Z"),
		{Entity: "#1", Event: evCreate},
		{Entity: "#1", Event: evEdit},
	})

	row, file := telemetry.PublishedWrites()
	if !row || file {
		t.Fatalf("wrote_row %v, wrote_file %v; want true, false", row, file)
	}
	_, touched := telemetry.Published()
	want := []telemetry.TouchedID{{T: telemetry.TouchTask, ID: "#1"}}
	if !slices.Equal(touched, want) {
		t.Fatalf("touched = %+v; want %+v", touched, want)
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

// TestTelemetryStatusReportsTheTraceContext is §6.2's coverage measure: a
// record carrying the trace context counts against claude_without_trace,
// and the warning appears only when this process carries a valid trace
// context and today holds claude records, none of which does.
func TestTelemetryStatusReportsTheTraceContext(t *testing.T) {
	journalHome(t)
	day := filepath.Join(telemetry.Dir(), time.Now().UTC().Format("2006-01-02")+".jsonl")
	traced := `{"caller":{"kind":"claude"},"corr":{"trace":"aaaaaaaaaaaa","span":"bbbbbbbbbbbb"}}` + "\n"
	untraced := `{"caller":{"kind":"claude"}}` + "\n"
	valid := "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"

	if err := os.WriteFile(day, []byte(traced+untraced), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TRACEPARENT", valid)
	got := runSubverb(t, telemetryStatus)
	if !strings.Contains(got, "claude_without_trace: 1/2\n") {
		t.Errorf("status lacks the trace count:\n%s", got)
	}
	if strings.Contains(got, "trace_warning:") {
		t.Errorf("a partly traced day was warned:\n%s", got)
	}

	if err := os.WriteFile(day, []byte(`{"caller":{"kind":"tty"}}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := runSubverb(t, telemetryStatus); strings.Contains(got, "trace_warning:") {
		t.Errorf("a day without claude records was warned:\n%s", got)
	}

	if err := os.WriteFile(day, []byte(untraced+untraced), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := runSubverb(t, telemetryStatus); !strings.Contains(got, "claude_without_trace: 2/2\ntrace_warning: ") {
		t.Errorf("a traced call over an untraced day printed no warning after the line:\n%s", got)
	}
	var out strings.Builder
	if err := telemetryStatus(&cli.Env{Stdout: &out, Stderr: &out, JSON: true}); err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(out.String()), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["trace_warning"] == nil || doc["claude_without_trace"] != float64(2) {
		t.Errorf("the JSON form lacks the warning or the count: %v", doc)
	}

	t.Setenv("TRACEPARENT", strings.ToUpper(valid))
	if got := runSubverb(t, telemetryStatus); strings.Contains(got, "trace_warning:") {
		t.Errorf("a rejected trace context counted as evidence:\n%s", got)
	}

	t.Setenv("TRACEPARENT", valid)
	t.Setenv("STRK_NO_JOURNAL", "1")
	if got := runSubverb(t, telemetryStatus); strings.Contains(got, "trace_warning:") {
		t.Errorf("a machine with the journal off was warned:\n%s", got)
	}
}
