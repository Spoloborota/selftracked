package verb

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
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

// hookHome is journalHome plus §11.4's switch on: what every `telemetry
// hook` test needs before it feeds a fixture payload.
func hookHome(t *testing.T) {
	t.Helper()

	journalHome(t)
	t.Setenv("STRK_CORRELATION", "1")
}

// hookMatchPath puts a `strk` on PATH that resolves, by inode, to the test
// binary itself — hookStrkIsThisBuild's own check — so a fixture command
// naming the bare word `strk` is recognised as this build running it.
func hookMatchPath(t *testing.T) {
	t.Helper()

	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Symlink(self, filepath.Join(dir, "strk")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
}

// runHook feeds payload on `telemetry hook`'s own stdin, runs the subverb
// through the dispatcher — which hands it the registry it resolves a
// command against — and returns what it printed. The subverb never refuses
// (§11.4's fail-open rule), so a non-zero exit is itself a defect.
func runHook(t *testing.T, payload string, extra ...cli.Verb) string {
	t.Helper()

	old := hookStdin
	t.Cleanup(func() { hookStdin = old })
	hookStdin = strings.NewReader(payload)

	reg := &cli.Registry{}
	for _, v := range append(Verbs(), extra...) {
		if err := reg.Register(v); err != nil {
			t.Fatalf("register %q: %v", v.Name, err)
		}
	}
	var out, errOut strings.Builder
	if code := cli.Run(reg, &cli.Env{Stdout: &out, Stderr: &errOut}, []string{"telemetry", "hook"}); code != 0 {
		t.Fatalf("telemetry hook exited %d: %s", code, errOut.String())
	}

	return out.String()
}

// hookOtherField is a second tool_input field beside `command`, carried by
// every preToolUsePayload fixture so a test can assert it round-trips
// unchanged through hookRewrite's rewrite (options item 1, Q6: "every other
// field echoed").
const hookOtherField = "options item 1: an unrelated field the hook must echo unchanged"

// preToolUsePayload builds a fixture PreToolUse payload; agentID and
// agentType are omitted (empty) for a main-loop call.
func preToolUsePayload(command, toolUseID, promptID, agentID, agentType string) string {
	b, err := json.Marshal(map[string]any{
		"hook_event_name": hookEventPreToolUse,
		"tool_name":       hookToolBash,
		"tool_input":      map[string]string{"command": command, "description": hookOtherField},
		"tool_use_id":     toolUseID,
		"prompt_id":       promptID,
		"agent_id":        agentID,
		"agent_type":      agentType,
	})
	if err != nil {
		panic(err) // a fixture of plain strings; never reached
	}

	return string(b)
}

// TestTelemetryHookRewritesAMainLoopCall is options item 1's first case: a
// main-loop payload for `strk show 12 --json` yields a command with the flag
// inserted right after the positional, every other field echoed, and no
// `permissionDecision` anywhere.
func TestTelemetryHookRewritesAMainLoopCall(t *testing.T) {
	hookHome(t)
	hookMatchPath(t)

	got := runHook(t, preToolUsePayload("strk show 12 --json", "tool-use-1", "prompt-1", "", ""))

	var env map[string]any
	if err := json.Unmarshal([]byte(got), &env); err != nil {
		t.Fatalf("not valid JSON: %v\n%s", err, got)
	}
	spec, ok := env["hookSpecificOutput"].(map[string]any)
	if !ok {
		t.Fatalf("no hookSpecificOutput:\n%s", got)
	}
	if spec["hookEventName"] != hookEventPreToolUse {
		t.Fatalf("hookEventName = %v", spec["hookEventName"])
	}
	updated, ok := spec["updatedInput"].(map[string]any)
	if !ok {
		t.Fatalf("no updatedInput:\n%s", got)
	}
	cmd, _ := updated["command"].(string)
	wantCall, wantTurn := telemetry.Digest12("tool-use-1"), telemetry.Digest12("prompt-1")
	wantFlag := "--x-corr=call=" + wantCall + ",turn=" + wantTurn
	want := "strk show 12 " + wantFlag + " --json"
	if cmd != want {
		t.Fatalf("command = %q; want %q", cmd, want)
	}
	if desc, _ := updated["description"].(string); desc != hookOtherField {
		t.Fatalf("description = %q; want the untouched field echoed back", desc)
	}
	if strings.Contains(got, "permissionDecision") {
		t.Fatalf("the answer carries a permissionDecision:\n%s", got)
	}
	if strings.Contains(got, "agent=") || strings.Contains(got, "role=") {
		t.Fatalf("a main-loop call was given an agent or role:\n%s", got)
	}
}

// TestTelemetryHookNeverEchoesARawHarnessID is the §14 line pinned at the
// hook (U3): the fixture's raw ids never appear in the answer, only their
// digests.
func TestTelemetryHookNeverEchoesARawHarnessID(t *testing.T) {
	hookHome(t)
	hookMatchPath(t)

	const rawCall, rawTurn, rawAgent = "a-raw-tool-use-id", "a-raw-prompt-id", "a-raw-agent-id"
	got := runHook(t, preToolUsePayload("strk show 12", rawCall, rawTurn, rawAgent, "Explore"))

	for _, raw := range []string{rawCall, rawTurn, rawAgent} {
		if strings.Contains(got, raw) {
			t.Fatalf("the answer carries the raw id %q:\n%s", raw, got)
		}
	}
	digests := []string{telemetry.Digest12(rawCall), telemetry.Digest12(rawTurn), telemetry.Digest12(rawAgent)}
	for _, digest := range digests {
		if !strings.Contains(got, digest) {
			t.Fatalf("the answer omits the digest %q:\n%s", digest, got)
		}
	}
	if !strings.Contains(got, "role=Explore") {
		t.Fatalf("the answer omits the built-in role:\n%s", got)
	}
}

// TestTelemetryHookClassifiesASubagentRole covers a subagent-shaped payload
// for `strk show 12 --json` (options item 1's subagent case): `agent_id`
// present, a custom `agent_type` recorded as `custom` plus a digest key
// rather than as the raw name, and the flag inserted right after the
// positional, ahead of --json, exactly as the main-loop case is.
func TestTelemetryHookClassifiesASubagentRole(t *testing.T) {
	hookHome(t)
	hookMatchPath(t)

	got := runHook(t, preToolUsePayload("strk show 12 --json", "call-1", "turn-1", "agent-1", "my-custom-agent"))

	var env map[string]any
	if err := json.Unmarshal([]byte(got), &env); err != nil {
		t.Fatalf("not valid JSON: %v\n%s", err, got)
	}
	spec, ok := env["hookSpecificOutput"].(map[string]any)
	if !ok {
		t.Fatalf("no hookSpecificOutput:\n%s", got)
	}
	updated, ok := spec["updatedInput"].(map[string]any)
	if !ok {
		t.Fatalf("no updatedInput:\n%s", got)
	}
	cmd, _ := updated["command"].(string)
	wantCall, wantTurn := telemetry.Digest12("call-1"), telemetry.Digest12("turn-1")
	wantAgent, wantKey := telemetry.Digest12("agent-1"), telemetry.Digest12("my-custom-agent")
	wantFlag := "--x-corr=call=" + wantCall + ",turn=" + wantTurn + ",agent=" + wantAgent +
		",role=custom,role_key=" + wantKey
	want := "strk show 12 " + wantFlag + " --json"
	if cmd != want {
		t.Fatalf("command = %q; want %q", cmd, want)
	}
	if strings.Contains(got, "my-custom-agent") {
		t.Fatalf("the raw agent_type leaked into the answer:\n%s", got)
	}
}

// TestTelemetryHookLeavesAloneWhatItCannotResolve is options item 1's second
// case: every one of these yields exit 0 (never an error, checked by
// runHook) and empty stdout.
func TestTelemetryHookLeavesAloneWhatItCannotResolve(t *testing.T) {
	hookHome(t)
	hookMatchPath(t)

	cases := map[string]string{
		"compound command":                   preToolUsePayload("strk show 12 && echo hi", "c", "t", "", ""),
		"pipeline":                           preToolUsePayload("strk show 12 | cat", "c", "t", "", ""),
		"substitution":                       preToolUsePayload("strk show $(id)", "c", "t", "", ""),
		"redirection":                        preToolUsePayload("strk show 12 > out.txt", "c", "t", "", ""),
		"unknown verb":                       preToolUsePayload("strk frobnicate 12", "c", "t", "", ""),
		"help token, too few positionals":    preToolUsePayload("strk show -h", "c", "t", "", ""),
		"help token, no verb-slot ambiguity": preToolUsePayload("strk list --help", "c", "t", "", ""),
		"help short flag after positionals":  preToolUsePayload("strk show 12 -h", "c", "t", "", ""),
		"caller's own double dash":           preToolUsePayload("strk show 12 -- x", "c", "t", "", ""),
		"too few positionals":                preToolUsePayload("strk show", "c", "t", "", ""),
		"malformed JSON":                     `{"hook_event_name": "PreToolUse", `,
		"out-of-charset value":               preToolUsePayload("strk show 12", "not a valid id!", "", "", ""),
		"quoted content, not re-joined":      preToolUsePayload(`strk show "12"`, "c", "t", "", ""),
		"doubled space, not collapsed":       preToolUsePayload("strk  show 12", "c", "t", "", ""),
		"a tab, not collapsed to a space":    preToolUsePayload("strk show\t12", "c", "t", "", ""),
		"over-long value": preToolUsePayload("strk show 12",
			strings.Repeat("a", 200), "", "", ""),
	}
	for name, payload := range cases {
		t.Run(name, func(t *testing.T) {
			got := runHook(t, payload)
			if got != "" {
				t.Fatalf("%s: got %q, want empty stdout", name, got)
			}
		})
	}
}

// TestTelemetryHookSilentUnderAnOffSwitch: an §6.1 off switch silences
// §11.4's hook entirely, whatever the command.
func TestTelemetryHookSilentUnderAnOffSwitch(t *testing.T) {
	hookHome(t)
	hookMatchPath(t)
	t.Setenv("DO_NOT_TRACK", "1")

	got := runHook(t, preToolUsePayload("strk show 12", "c", "t", "", ""))

	if got != "" {
		t.Fatalf("got %q under an off switch, want empty stdout", got)
	}
}

// TestTelemetryHookRefusesAnUnmatchedBuild: §11.4's own PATH-identity check
// — no `strk` resolves at all here, so nothing is rewritten.
func TestTelemetryHookRefusesAnUnmatchedBuild(t *testing.T) {
	hookHome(t)
	t.Setenv("PATH", t.TempDir())

	got := runHook(t, preToolUsePayload("strk show 12", "c", "t", "", ""))

	if got != "" {
		t.Fatalf("got %q with no matching strk on PATH, want empty stdout", got)
	}
}

// TestTelemetryHookRefusesAnotherStrkOnPath: §11.4's PATH-identity check
// reached — `strk` does resolve on PATH, but to a byte-for-byte copy of the
// test binary, a different file from the one running, so nothing is
// rewritten.
func TestTelemetryHookRefusesAnotherStrkOnPath(t *testing.T) {
	hookHome(t)

	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	other := filepath.Join(dir, "strk")
	if err := os.WriteFile(other, body, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	if resolved, err := exec.LookPath("strk"); err != nil || resolved != other {
		t.Fatalf("strk on PATH = %q, %v; want the copy %q", resolved, err, other)
	}

	got := runHook(t, preToolUsePayload("strk show 12", "c", "t", "", ""))

	if got != "" {
		t.Fatalf("got %q with a different strk on PATH, want empty stdout", got)
	}
}

// permissionRequestPayload builds a fixture PermissionRequest payload.
func permissionRequestPayload(command string) string {
	b, err := json.Marshal(map[string]any{
		"hook_event_name": hookEventPermissionRequest,
		"tool_name":       hookToolBash,
		"tool_input":      map[string]string{"command": command},
	})
	if err != nil {
		panic(err) // a fixture of plain strings; never reached
	}

	return string(b)
}

// TestTelemetryHookObservesOnlyRewrittenCommands is §11.4's PermissionRequest
// half: it counts a request whose command already carries the flag, and
// leaves an unrewritten one uncounted.
func TestTelemetryHookObservesOnlyRewrittenCommands(t *testing.T) {
	hookHome(t)

	_ = runHook(t, permissionRequestPayload("strk show 12"))
	if got := telemetry.ObserverCount(); got != 0 {
		t.Fatalf("an unrewritten call was counted: %d", got)
	}

	got := runHook(t, permissionRequestPayload("strk show 12 --x-corr=call=abcdef012345"))
	if telemetry.ObserverCount() != 1 {
		t.Fatalf("a rewritten call was not counted: %d", telemetry.ObserverCount())
	}
	if !strings.Contains(got, "systemMessage") {
		t.Fatalf("no systemMessage in %q", got)
	}
	if strings.Contains(got, "permissionDecision") {
		t.Fatalf("the observer decided something:\n%s", got)
	}
}

// TestTelemetryHookObservesTheFlagNotTheText: the PermissionRequest half
// counts only a command that carries the flag as hookRewrite writes it — the
// text `--x-corr=` inside a compound command, inside another token or as
// another flag's value is not the flag, and is neither counted nor named.
func TestTelemetryHookObservesTheFlagNotTheText(t *testing.T) {
	hookHome(t)

	for name, command := range map[string]string{
		"compound command":     "strk show 12 && echo --x-corr=fake",
		"inside another token": "strk edit 5 --append-note x--x-corr=call=abcdef012345",
		"another flag's value": "strk create --title --x-corr=call=abcdef012345",
	} {
		if got := runHook(t, permissionRequestPayload(command)); got != "" {
			t.Errorf("%s: printed %q, want empty stdout", name, got)
		}
	}
	if got := telemetry.ObserverCount(); got != 0 {
		t.Fatalf("a command that does not carry the flag was counted: %d", got)
	}
}

// TestTelemetryHookIgnoresAnOversizedPayload: a payload past hookStdinCap is
// §11.4's fault — nothing printed, nothing counted — even when the command it
// carries would otherwise be observed; the same payload under the cap is.
func TestTelemetryHookIgnoresAnOversizedPayload(t *testing.T) {
	hookHome(t)

	payload := func(padding int) string {
		b, err := json.Marshal(map[string]any{
			"hook_event_name": hookEventPermissionRequest,
			"tool_name":       hookToolBash,
			"tool_input": map[string]string{
				"command":     "strk show 12 --x-corr=call=abcdef012345",
				"description": strings.Repeat("a", padding),
			},
		})
		if err != nil {
			t.Fatal(err)
		}

		return string(b)
	}

	if got := runHook(t, payload(hookStdinCap)); got != "" {
		t.Fatalf("an oversized payload printed %q, want empty stdout", got)
	}
	if got := telemetry.ObserverCount(); got != 0 {
		t.Fatalf("an oversized payload was counted: %d", got)
	}
	if got := runHook(t, payload(1024)); !strings.Contains(got, "systemMessage") {
		t.Fatalf("the same payload under the cap was not observed: %q", got)
	}
}

// TestTelemetryHookOwnInvocationIsNotJournalled is §6.1's amendment's one
// named exception (§11.4), run through the real dispatcher: `telemetry
// hook`'s own invocation leaves no journal record, unlike every other sub
// (internal/cli's Sub.NoJournal marker on the registered "hook" sub).
func TestTelemetryHookOwnInvocationIsNotJournalled(t *testing.T) {
	hookHome(t)
	hookMatchPath(t)

	reg := &cli.Registry{}
	for _, v := range Verbs() {
		if err := reg.Register(v); err != nil {
			t.Fatal(err)
		}
	}

	old := hookStdin
	t.Cleanup(func() { hookStdin = old })
	hookStdin = strings.NewReader(preToolUsePayload("strk show 12", "c", "t", "", ""))

	var out, errOut strings.Builder
	code := cli.Run(reg, &cli.Env{Stdout: &out, Stderr: &errOut}, []string{"telemetry", "hook"})
	if code != 0 {
		t.Fatalf("telemetry hook exited %d: %s", code, errOut.String())
	}

	day := filepath.Join(telemetry.Dir(), time.Now().UTC().Format("2006-01-02")+".jsonl")
	if b, err := os.ReadFile(day); err == nil && strings.TrimSpace(string(b)) != "" {
		t.Fatalf("telemetry hook's own invocation was journalled:\n%s", b)
	}
}

// TestTelemetryCorrelationOnAndOffMoveTheMarker mirrors
// TestTelemetryOffAndOnMoveTheMarker for §11.4's own switch.
func TestTelemetryCorrelationOnAndOffMoveTheMarker(t *testing.T) {
	dir := journalHome(t)
	marker := filepath.Join(dir, "correlation-on")

	on := runSubverb(t, func(e *cli.Env) error { return telemetryCorrelation(e, "on") })
	if !strings.Contains(on, "correlation: on") {
		t.Fatalf("on printed %q", on)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("on wrote no marker: %v", err)
	}
	off := runSubverb(t, func(e *cli.Env) error { return telemetryCorrelation(e, "off") })
	if !strings.Contains(off, "correlation: off") {
		t.Fatalf("off printed %q", off)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("off left the marker behind (stat err: %v)", err)
	}
}

// TestTelemetryCorrelationMarkerMustBeARegularFile: a link planted under the
// marker's name, pointing at any existing file, does not turn correlation
// on; the regular file `telemetry correlation on` writes does.
func TestTelemetryCorrelationMarkerMustBeARegularFile(t *testing.T) {
	dir := journalHome(t)
	t.Setenv("STRK_CORRELATION", "")
	marker := filepath.Join(dir, "correlation-on")
	target := filepath.Join(t.TempDir(), "unrelated")
	if err := os.WriteFile(target, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, marker); err != nil {
		t.Fatal(err)
	}

	if got := runSubverb(t, telemetryStatus); !strings.Contains(got, "correlation: off\n") {
		t.Fatalf("a linked marker reads as on:\n%s", got)
	}
	if err := os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	_ = runSubverb(t, func(e *cli.Env) error { return telemetryCorrelation(e, "on") })
	if got := runSubverb(t, telemetryStatus); !strings.Contains(got, "correlation: on (marker)\n") {
		t.Fatalf("the regular marker does not read as on:\n%s", got)
	}
}

// TestTelemetryCorrelationRefusesAnUnknownState: the positional is not a
// free-form flag, so anything but "on"/"off" is a usage refusal.
func TestTelemetryCorrelationRefusesAnUnknownState(t *testing.T) {
	journalHome(t)

	err := telemetryCorrelation(&cli.Env{Stdout: os.Stderr, Stderr: os.Stderr}, "maybe")

	var coded *cli.CodedError
	if !errors.As(err, &coded) || coded.Code != "usage" {
		t.Fatalf("want a usage refusal, got %v", err)
	}
}

// TestTelemetryStatusReportsCorrelation is §6.2's correlation line: the
// source, once the switch is on.
func TestTelemetryStatusReportsCorrelation(t *testing.T) {
	journalHome(t)
	t.Setenv("STRK_CORRELATION", "1")

	got := runSubverb(t, telemetryStatus)

	if !strings.Contains(got, "correlation: on (env)") {
		t.Fatalf("status omits the correlation source:\n%s", got)
	}
}

// TestTelemetryHookResolvesAgainstTheDispatchersRegistry: §11.4 leaves alone
// only an unknown verb, and the binary's catalog is larger than this
// package's own list (dump, load, verify and init register beside it), so
// the hook resolves a command against the registry the dispatcher runs. A
// verb registered only there is rewritten like any other.
func TestTelemetryHookResolvesAgainstTheDispatchersRegistry(t *testing.T) {
	hookHome(t)
	hookMatchPath(t)

	var show cli.Verb
	for _, v := range Verbs() {
		if v.Name == "show" {
			show = v
		}
	}
	registryOnly := show
	registryOnly.Name = "registryonly"
	registryOnly.Subs = slices.Clone(show.Subs)
	for i := range registryOnly.Subs {
		h := &registryOnly.Subs[i].Help
		h.Examples = slices.Clone(h.Examples)
		for j := range h.Examples {
			h.Examples[j].Cmd = strings.Replace(h.Examples[j].Cmd, "strk show", "strk registryonly", 1)
		}
	}

	got := runHook(t, preToolUsePayload("strk registryonly 12", "tool-use-1", "prompt-1", "", ""), registryOnly)
	if !strings.Contains(got, "strk registryonly 12 --x-corr=") {
		t.Fatalf("a verb only the dispatcher's registry holds was not rewritten: %q", got)
	}
}

// TestTelemetryHookReplacesACallerTypedFlag is §11.4's "removing any
// caller-typed --x-corr first": a bogus value the caller typed is gone, and
// exactly one flag — the hook's — sits right after the positionals.
func TestTelemetryHookReplacesACallerTypedFlag(t *testing.T) {
	hookHome(t)
	hookMatchPath(t)

	got := runHook(t, preToolUsePayload("strk show 12 --x-corr=bogus --json", "call-1", "turn-1", "", ""))

	want := "strk show 12 --x-corr=call=" + telemetry.Digest12("call-1") +
		",turn=" + telemetry.Digest12("turn-1") + " --json"
	if !strings.Contains(got, want) {
		t.Fatalf("answer %q; want the command %q", got, want)
	}
	if strings.Contains(got, "bogus") {
		t.Fatalf("the caller-typed flag survived the rewrite: %q", got)
	}
}

// TestTelemetryHookMarksAnUncheckableRoleInvalid is §11.4's "a role failing
// it is `invalid`": a role outside the charset is recorded as the word
// `invalid`, with no role_key and nothing of the raw value.
func TestTelemetryHookMarksAnUncheckableRoleInvalid(t *testing.T) {
	hookHome(t)
	hookMatchPath(t)

	got := runHook(t, preToolUsePayload("strk show 12", "call-1", "turn-1", "agent-1", "bad role!"))

	if !strings.Contains(got, ",role=invalid") || strings.Contains(got, "role_key=") {
		t.Fatalf("an uncheckable role was not recorded as invalid alone: %q", got)
	}
	if strings.Contains(got, "bad role") {
		t.Fatalf("the raw role leaked into the answer: %q", got)
	}
}

// TestTelemetryStatusReportsTodaysCorrelationAndTheObserver is §6.2's
// remaining correlation lines: whether today's file holds a corr group, the
// share of today's caller=claude records without one, and the observer
// count with its remedy beside it once it is not zero.
func TestTelemetryStatusReportsTodaysCorrelationAndTheObserver(t *testing.T) {
	journalHome(t)

	quiet := runSubverb(t, telemetryStatus)
	if !strings.Contains(quiet, "permission_requests_correlated: 0\n") || strings.Contains(quiet, "remedy:") {
		t.Fatalf("a zero count printed a remedy or no count:\n%s", quiet)
	}

	if err := os.MkdirAll(telemetry.Dir(), 0o700); err != nil {
		t.Fatal(err)
	}
	day := filepath.Join(telemetry.Dir(), time.Now().UTC().Format("2006-01-02")+".jsonl")
	lines := `{"caller":{"kind":"claude"},"corr":{"call":"aaaaaaaaaaaa"}}` + "\n" +
		`{"caller":{"kind":"claude"}}` + "\n" + `{"caller":{"kind":"tty"}}` + "\n"
	if err := os.WriteFile(day, []byte(lines), 0o600); err != nil {
		t.Fatal(err)
	}
	telemetry.IncrementObserverCount()
	telemetry.IncrementObserverCount()

	got := runSubverb(t, telemetryStatus)
	for _, want := range []string{
		"corr_today: true\n", "claude_without_corr: 1/2\n", "claude_without_trace: 2/2\n",
		"permission_requests_correlated: 2\n", "remedy: ",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("status lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "trace_warning:") {
		t.Errorf("a process without a trace context was warned:\n%s", got)
	}
}

// TestTelemetryStatusSeparatesTheHookFromTheTraceContext is §6.2's two
// coverage measures kept apart: a record carrying only the trace context
// counts for claude_without_trace and never as the hook's corr, and the
// warning appears only when this process carries a valid trace context and
// today holds claude records, none of which does.
func TestTelemetryStatusSeparatesTheHookFromTheTraceContext(t *testing.T) {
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
	for _, want := range []string{"corr_today: false\n", "claude_without_corr: 2/2\n", "claude_without_trace: 1/2\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("status lacks %q:\n%s", want, got)
		}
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

// TestCorrelationRecipePrintsTheMembers: the recipe `telemetry correlation
// on` prints ends with §11.4's two members, byte for byte as the
// specification quotes them (amendment
// execution-paths-disclosed-and-correlation-members-on-demand, #420) — the
// offer a plugin-free repository takes — and the PermissionRequest command
// is the one the plugin ships.
func TestCorrelationRecipePrintsTheMembers(t *testing.T) {
	spec, err := os.ReadFile(filepath.Join("..", "..", "docs", "v0-spec.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, after, ok := strings.Cut(string(spec), "### 11.4 Correlation hooks\n\n```json\n")
	if !ok {
		t.Fatal("§11.4 does not open with its quoted members")
	}
	quoted, _, ok := strings.Cut(after, "```\n")
	if !ok || quoted != correlationMembers {
		t.Fatalf("the recipe's members differ from §11.4's quote:\n%s\nvs\n%s", correlationMembers, quoted)
	}
	if !strings.HasSuffix(correlationRecipe, correlationMembers) {
		t.Fatal("the recipe does not end with the members")
	}
	var got struct {
		Hooks map[string][]struct {
			Hooks []struct {
				Command string `json:"command"`
			} `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal([]byte(correlationMembers), &got); err != nil {
		t.Fatalf("the printed members do not parse: %v", err)
	}
	if len(got.Hooks["PreToolUse"]) != 1 || len(got.Hooks["PermissionRequest"]) != 1 {
		t.Fatalf("the printed object must carry one PreToolUse and one PermissionRequest member: %v", got.Hooks)
	}
	shipped, err := os.ReadFile(filepath.Join("..", "..", "plugin", "hooks", "hooks.json"))
	if err != nil {
		t.Fatal(err)
	}
	var plugin struct {
		Hooks map[string][]struct {
			Hooks []struct {
				Command string `json:"command"`
			} `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(shipped, &plugin); err != nil {
		t.Fatal(err)
	}
	want := plugin.Hooks["PermissionRequest"][0].Hooks[0].Command
	if got.Hooks["PermissionRequest"][0].Hooks[0].Command != want {
		t.Fatalf("the printed PermissionRequest command is not the plugin's:\n%s\nvs\n%s",
			got.Hooks["PermissionRequest"][0].Hooks[0].Command, want)
	}
}
