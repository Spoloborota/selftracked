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
	"github.com/Spoloborota/selftracked/internal/telemetry"
)

// journalRegistry is the frame's fixture: one verb that succeeds and one
// that panics. Both exist only in the test binary.
func journalRegistry(t *testing.T) *cli.Registry {
	t.Helper()

	r := &cli.Registry{}
	verbs := []cli.Verb{
		{Name: "calm", Subs: []cli.Sub{{
			Arity: 0, Usage: "calm [--json]",
			Help: cli.Help{
				Summary:  "succeed quietly",
				Group:    cli.GroupRead,
				Writes:   cli.WritesNo,
				Examples: []cli.Example{{Cmd: "strk calm", Out: "calm"}},
			},
			Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
				_, _ = fmt.Fprintln(e.Stdout, "calm")

				return nil
			},
		}}},
		{Name: "boom", Subs: []cli.Sub{{
			Arity: 0, Usage: "boom [--json]",
			Help: cli.Help{
				Summary:  "panic",
				Group:    cli.GroupRead,
				Writes:   cli.WritesNo,
				Examples: []cli.Example{{Cmd: "strk boom"}},
			},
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
// DO_NOT_TRACK cannot turn these assertions into no-ops, and the trace
// context a harness hands the test run, so no record gains one unasked.
func journalTracker(t *testing.T) {
	t.Helper()

	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.MkdirAll(filepath.Join(dir, ".selftracked"), 0o750); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DO_NOT_TRACK", "")
	t.Setenv("STRK_NO_JOURNAL", "")
	t.Setenv("TRACEPARENT", "")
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

// TestHelpAndVersionAreJournalledAsHelp: a help or version request is
// recorded under the help sentinel, served or refused, and a refused one
// keeps the usage result; a bare strk stays the no-verb sentinel.
func TestHelpAndVersionAreJournalledAsHelp(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		verb string
		exit int
	}{
		{"version", []string{"version"}, telemetry.HelpVerb, 0},
		{"--version", []string{"--version"}, telemetry.HelpVerb, 0},
		{"help", []string{"help"}, telemetry.HelpVerb, 0},
		{"a refused help request", []string{"help", "nosuch"}, telemetry.HelpVerb, 2},
		{"a refused version request", []string{"version", "extra"}, telemetry.HelpVerb, 2},
		{"a bare strk", []string{}, telemetry.NoVerb, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			journalTracker(t)
			var out, errb strings.Builder

			code := cli.Run(journalRegistry(t), &cli.Env{Stdout: &out, Stderr: &errb}, tc.args)

			if code != tc.exit {
				t.Fatalf("exit %d; want %d (stderr %q)", code, tc.exit, errb.String())
			}
			lines := journalLines(t)
			if len(lines) != 1 {
				t.Fatalf("want one journal record, got %d", len(lines))
			}
			var rec struct {
				Cmd struct {
					Verb string `json:"verb"`
				} `json:"cmd"`
				Result struct {
					Exit int    `json:"exit"`
					Code string `json:"code"`
				} `json:"result"`
			}
			if err := json.Unmarshal([]byte(lines[0]), &rec); err != nil {
				t.Fatal(err)
			}
			if rec.Cmd.Verb != tc.verb || rec.Result.Exit != tc.exit {
				t.Fatalf("journalled as verb %q exit %d; want %q exit %d", rec.Cmd.Verb, rec.Result.Exit, tc.verb, tc.exit)
			}
			if tc.exit == 2 && rec.Result.Code != telemetry.CodeUsage {
				t.Fatalf("a refused request journalled with code %q; want usage", rec.Result.Code)
			}
		})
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

// journalSalt is the instance salt a tracker's first `prime` would have
// created. The enabled run, and every condition but the salt's own, start
// from a tracker that carries it, so two runs differ in the condition alone.
const journalSalt = "0123456789abcdefdeadbeefcafef00d"

func journalSaltPath() string { return filepath.Join(".selftracked", "instance.salt") }

// journalSalted is journalTracker plus the instance salt.
func journalSalted(t *testing.T) {
	t.Helper()

	journalTracker(t)
	if err := os.WriteFile(journalSaltPath(), []byte(journalSalt+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// journalDataless asserts that the journal holds no record: no day file, no
// gzipped day and no prune stamp, whichever UTC day the writer would have
// used. The off marker is not data, so it does not count.
func journalDataless(t *testing.T) {
	t.Helper()

	files, err := telemetry.DataFiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 0 {
		t.Fatalf("a disabled journal still took data: %v", files)
	}
}

// TestEveryOtherFailOpenPathChangesNothing is §6.1's fail-open rule at the
// surface it protects, for the paths TestABrokenJournalChangesNothing does
// not reach: the three off switches, a working directory without a tracker,
// a tracker without its instance salt, and a day file at the hard cap. Each
// case runs the same invocation through the dispatcher twice — first in a
// salted tracker with the journal enabled, then under the condition in a
// fresh working directory — and requires the exits to be equal and the
// stdouts byte-identical, while the journal shows what the condition leaves.
func TestEveryOtherFailOpenPathChangesNothing(t *testing.T) {
	// capped is the day file the hard-cap case filled, named once so a UTC
	// midnight between its preparation and its check cannot rename it.
	var capped string
	for _, tc := range []struct {
		name string
		// prepare makes the condition's working directory the process's own.
		prepare func(t *testing.T)
		// outcome asserts what the journal holds after the condition's run.
		outcome func(t *testing.T)
	}{
		{
			name: "DO_NOT_TRACK set",
			prepare: func(t *testing.T) {
				t.Helper()
				journalSalted(t)
				t.Setenv("DO_NOT_TRACK", "1")
			},
			outcome: journalDataless,
		},
		{
			name: "STRK_NO_JOURNAL set",
			prepare: func(t *testing.T) {
				t.Helper()
				journalSalted(t)
				t.Setenv("STRK_NO_JOURNAL", "1")
			},
			outcome: journalDataless,
		},
		{
			name: "the persisted off marker",
			prepare: func(t *testing.T) {
				t.Helper()
				journalSalted(t)
				if err := telemetry.TurnOff(); err != nil {
					t.Fatal(err)
				}
			},
			outcome: journalDataless,
		},
		{
			name: "an untracked working directory",
			prepare: func(t *testing.T) {
				t.Helper()
				t.Chdir(t.TempDir())
			},
			outcome: func(t *testing.T) {
				t.Helper()
				if _, err := os.Stat(journalDir()); !os.IsNotExist(err) {
					t.Fatalf("the writer created %s outside a tracker (stat err: %v)", journalDir(), err)
				}
			},
		},
		{
			name:    "a tracker without the instance salt",
			prepare: journalTracker,
			outcome: func(t *testing.T) {
				t.Helper()
				// The record is still written, so the salt's absence below is
				// the writer's restraint and not a writer that never ran.
				if n := len(journalLines(t)); n != 1 {
					t.Fatalf("the unsalted run wrote %d record(s); want 1", n)
				}
				if _, err := os.Stat(journalSaltPath()); !os.IsNotExist(err) {
					t.Fatalf("the journal created the instance salt (stat err: %v)", err)
				}
			},
		},
		{
			name: "a day file at the hard cap",
			prepare: func(t *testing.T) {
				t.Helper()
				journalSalted(t)
				if err := os.MkdirAll(journalDir(), 0o750); err != nil {
					t.Fatal(err)
				}
				capped = journalDay()
				f, err := os.OpenFile(capped, os.O_WRONLY|os.O_CREATE, 0o600)
				if err != nil {
					t.Fatal(err)
				}
				// Sparse: the cap is about the size the writer sees, not about
				// bytes this test has to produce.
				if err := f.Truncate(telemetry.FileCapBytes); err != nil {
					t.Fatal(err)
				}
				if err := f.Close(); err != nil {
					t.Fatal(err)
				}
			},
			outcome: func(t *testing.T) {
				t.Helper()
				st, err := os.Stat(capped)
				if err != nil {
					t.Fatal(err)
				}
				if st.Size() != telemetry.FileCapBytes {
					t.Fatalf("the writer appended past the cap: %d bytes", st.Size())
				}
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			journalSalted(t)
			var enabled, enabledErr strings.Builder
			enabledCode := cli.Run(journalRegistry(t), &cli.Env{Stdout: &enabled, Stderr: &enabledErr}, []string{"calm"})
			if n := len(journalLines(t)); n != 1 {
				t.Fatalf("the enabled run wrote %d record(s); want 1", n)
			}

			tc.prepare(t)
			var got, gotErr strings.Builder
			gotCode := cli.Run(journalRegistry(t), &cli.Env{Stdout: &got, Stderr: &gotErr}, []string{"calm"})

			if gotCode != enabledCode {
				t.Fatalf("exit %d with the journal enabled, %d under %s", enabledCode, gotCode, tc.name)
			}
			if got.String() != enabled.String() {
				t.Fatalf("stdout differs: %q with the journal enabled, %q under %s", enabled.String(), got.String(), tc.name)
			}
			tc.outcome(t)
		})
	}
}
