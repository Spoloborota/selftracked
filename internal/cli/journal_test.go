package cli_test

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// journalRegistry is the frame's fixture: one verb that succeeds and one
// that panics. Both exist only in the test binary.
func journalRegistry(t *testing.T) *cli.Registry {
	t.Helper()

	r := &cli.Registry{}
	verbs := []cli.Verb{
		{Name: "calm", Subs: []cli.Sub{{
			Arity: 0, Usage: "calm [--json]",
			Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
				_, _ = fmt.Fprintln(e.Stdout, "calm")

				return nil
			},
		}}},
		{Name: "boom", Subs: []cli.Sub{{
			Arity: 0, Usage: "boom [--json]",
			Run: func(_ *cli.Env, _ []string, _ *flag.FlagSet) error { panic("kaboom") },
		}}},
	}
	for _, v := range verbs {
		if err := r.Register(v); err != nil {
			t.Fatal(err)
		}
	}

	return r
}

// journalTracker makes a scratch tracker the process's working directory
// and neutralises the two environment switches, so a developer's own
// DO_NOT_TRACK cannot turn these assertions into no-ops.
func journalTracker(t *testing.T) {
	t.Helper()

	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.MkdirAll(filepath.Join(dir, ".selftracked"), 0o750); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DO_NOT_TRACK", "")
	t.Setenv("STRK_NO_JOURNAL", "")
}

func journalDir() string { return filepath.Join(".selftracked", "journal") }

// journalDay names today's record file, the one the writer appends to.
func journalDay() string {
	return filepath.Join(journalDir(), time.Now().UTC().Format("2006-01-02")+".jsonl")
}

// journalLines returns today's journal records, or none.
func journalLines(t *testing.T) []string {
	t.Helper()

	b, err := os.ReadFile(journalDay())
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

// TestAPanickingVerbExitsTwoAndIsJournalledAtError is the dispatcher's
// recover frame: a panic leaves through §6.1's error envelope with the
// mapper's unclassified code, exits 2, and is recorded like any other
// exit-2 invocation rather than taking the journal down with it.
func TestAPanickingVerbExitsTwoAndIsJournalledAtError(t *testing.T) {
	journalTracker(t)
	var out, errb strings.Builder

	code := cli.Run(journalRegistry(t), &cli.Env{Stdout: &out, Stderr: &errb}, []string{"boom"})

	if code != 2 {
		t.Fatalf("a panicking verb exited %d; want 2", code)
	}
	if out.String() != "" {
		t.Fatalf("stdout carries %q; a failure writes nothing there", out.String())
	}
	// The envelope is the FIRST line; the recovered stack follows it, so an
	// agent parsing the failure still reads one JSON object and an operator
	// still keeps the trace.
	first, stack, found := strings.Cut(errb.String(), "\n")
	var envelope struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(first), &envelope); err != nil {
		t.Fatalf("stderr does not open with the §6.1 error object: %v\n%s", err, errb.String())
	}
	if envelope.Error.Code != "error" || !strings.Contains(envelope.Error.Message, "panic: kaboom") {
		t.Fatalf("envelope = %+v", envelope.Error)
	}
	if !found || !strings.HasPrefix(stack, "goroutine ") {
		t.Fatalf("the recovered stack does not follow the envelope on stderr: %q", stack)
	}

	lines := journalLines(t)
	if len(lines) != 1 {
		t.Fatalf("want one journal record, got %d", len(lines))
	}
	var rec struct {
		Level  string `json:"level"`
		Result struct {
			Exit    int    `json:"exit"`
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &rec); err != nil {
		t.Fatal(err)
	}
	if rec.Level != "ERROR" || rec.Result.Exit != 2 || !strings.Contains(rec.Result.Message, "panic: kaboom") {
		t.Fatalf("the panicked invocation was journalled as %+v", rec)
	}
	// The stack is the operator's, not the journal's: it names absolute
	// paths, which §14 keeps out of a record.
	if strings.Contains(rec.Result.Message, "goroutine ") {
		t.Fatalf("the record carries the stack: %q", rec.Result.Message)
	}
}

// TestABrokenJournalChangesNothing is §6.1's fail-open rule at the surface
// it protects: with the journal unwritable, the verb's exit code and its
// stdout are byte-identical to the healthy run, and the broken run appends
// nothing.
func TestABrokenJournalChangesNothing(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores the directory permission bits this case depends on")
	}
	journalTracker(t)

	var healthy, healthyErr strings.Builder
	healthyEnv := &cli.Env{Stdout: &healthy, Stderr: &healthyErr}
	healthyCode := cli.Run(journalRegistry(t), healthyEnv, []string{"calm"})
	if n := len(journalLines(t)); n != 1 {
		t.Fatalf("the healthy run wrote %d record(s); want 1", n)
	}

	// Breaking the journal means breaking the APPEND, and on POSIX a
	// directory's write bit governs only the creation and removal of
	// entries: with the day file already made by the healthy run above, a
	// read-only DIRECTORY leaves `O_APPEND` on that existing file perfectly
	// legal. So both bits are taken away — the file, which stops today's
	// append, and the directory, which stops the writer from making a new
	// day file around a UTC midnight.
	if err := os.Chmod(journalDay(), 0o400); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(journalDir(), 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(journalDir(), 0o750)
		_ = os.Chmod(journalDay(), 0o600)
	})

	var broken, brokenErr strings.Builder
	brokenEnv := &cli.Env{Stdout: &broken, Stderr: &brokenErr}
	brokenCode := cli.Run(journalRegistry(t), brokenEnv, []string{"calm"})

	if healthyCode != brokenCode {
		t.Fatalf("exit %d with a journal, %d without one", healthyCode, brokenCode)
	}
	if healthy.String() != broken.String() {
		t.Fatalf("stdout differs: %q with a journal, %q without one", healthy.String(), broken.String())
	}
	if n := len(journalLines(t)); n != 1 {
		t.Fatalf("the broken run appended anyway: %d record(s)", n)
	}
}
