//go:build unix

package cli_test

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/telemetry"
)

// pipeHelperEnv marks the process that TestPipeHelper is to be the call in.
const pipeHelperEnv = "STRK_TEST_PIPE_HELPER"

// TestACallCutShortByItsReaderIsJournalled: a call whose stdout reader has
// gone still dies by SIGPIPE, as it would without the journal, and leaves its
// one record, with the exit a shell reports for that death. The call runs in
// a child process, this same test binary, because the signal ends it.
func TestACallCutShortByItsReaderIsJournalled(t *testing.T) {
	journalTracker(t)
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	var errb strings.Builder
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestPipeHelper$")
	// The child's TestMain makes a temporary directory that a process ended by
	// a signal never removes, so it is made inside this test's own.
	cmd.Env = append(os.Environ(), pipeHelperEnv+"=1", "TMPDIR="+t.TempDir())
	cmd.Stdout, cmd.Stderr = w, &errb

	runErr := cmd.Run()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	var exit *exec.ExitError
	if !errors.As(runErr, &exit) {
		t.Fatalf("the call ended with %v; want a death by SIGPIPE (stderr %q)", runErr, errb.String())
	}
	ws, ok := exit.Sys().(syscall.WaitStatus)
	if !ok || !ws.Signaled() || ws.Signal() != syscall.SIGPIPE {
		t.Fatalf("the call ended with %v; want a death by SIGPIPE (stderr %q)", runErr, errb.String())
	}
	lines := journalLines(t)
	if len(lines) != 1 {
		t.Fatalf("want one journal record, got %d", len(lines))
	}
	var rec shapeRecord
	if err := json.Unmarshal([]byte(lines[0]), &rec); err != nil {
		t.Fatal(err)
	}
	if rec.Cmd.Verb != telemetry.HelpVerb || rec.Result.Exit != 141 {
		t.Fatalf("journalled as verb %q exit %d; want %q exit 141", rec.Cmd.Verb, rec.Result.Exit, telemetry.HelpVerb)
	}
}

// TestPipeHelper is the call TestACallCutShortByItsReaderIsJournalled runs in
// a child process; in an ordinary test run it does nothing.
func TestPipeHelper(_ *testing.T) {
	if os.Getenv(pipeHelperEnv) == "" {
		return
	}
	cli.Run(fixtureRegistry(), &cli.Env{Stdout: os.Stdout, Stderr: os.Stderr}, []string{"help"})
}
