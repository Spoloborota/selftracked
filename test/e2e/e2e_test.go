// Package e2e drives the built selftracked binary through txtar scenarios.
//
// It is the outermost test vehicle, and deliberately not a second copy of
// internal/cli's script suite: that one installs the dispatcher in process
// with a fixture registry, so it proves the dispatcher's contract. This one
// builds cmd/selftracked and executes THAT file, so every scenario meets the
// binary's own wiring — the version gate, the catalog registration, the exit
// codes a caller actually observes — in a fresh work dir with real git
// objects, as §16 mandates.
//
// Coverage: when GOCOVERDIR names a directory the binary is built with
// `go build -cover`, so each scenario's runs drop counter files there and
// `make coverage` merges them with the unit tests' profile into one number.
package e2e

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/rogpeppe/go-internal/testscript"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// binaryName is the §6.1 command name the scenarios call. The strk alias is
// the same main under a second name and is exercised by the dispatcher
// suite; repeating it here would buy a second copy of the same binary.
const binaryName = "selftracked"

func TestMain(m *testing.M) {
	os.Exit(runSuite(m))
}

// runSuite builds the binary once, puts it on PATH, and runs the tests.
// os.Exit lives one frame up so the temp dir's cleanup is not skipped.
func runSuite(m *testing.M) int {
	dir, err := os.MkdirTemp("", "selftracked-e2e-bin")
	if err != nil {
		fmt.Fprintln(os.Stderr, "e2e: temp dir:", err)

		return 1
	}
	defer func() { _ = os.RemoveAll(dir) }()

	if err := buildBinary(dir); err != nil {
		fmt.Fprintln(os.Stderr, "e2e:", err)

		return 1
	}
	// Prepending is what testscript.Main does for its own commands: the
	// scripts resolve `selftracked` the way a shell would, off PATH.
	if err := os.Setenv("PATH", dir+string(filepath.ListSeparator)+os.Getenv("PATH")); err != nil {
		fmt.Fprintln(os.Stderr, "e2e: PATH:", err)

		return 1
	}

	return m.Run()
}

// buildBinary compiles cmd/selftracked into dir. It runs from the module
// root, which is two levels up from this package's own directory — computed
// from the source path rather than from the process's cwd, which `go test`
// sets to the package directory but nothing promises will stay that way.
func buildBinary(dir string) error {
	out := filepath.Join(dir, binaryName)
	if runtime.GOOS == "windows" {
		out += ".exe"
	}
	args := buildArgs(out, os.Getenv("GOCOVERDIR"))
	cmd := exec.Command("go", args...)
	cmd.Dir = moduleRoot()
	if combined, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("go %s: %w\n%s", strings.Join(args, " "), err, combined)
	}

	return nil
}

// buildArgs is the `go build` argv for the suite's binary. The -cover
// instrumentation is added only when GOCOVERDIR names a directory: an
// instrumented binary writes a counter file on every run, and a plain
// `make gates` run has nowhere to put them.
func buildArgs(out, coverDir string) []string {
	args := []string{"build", "-trimpath"}
	if coverDir != "" {
		args = append(args, "-cover")
	}

	return append(args, "-o", out, "./cmd/selftracked")
}

// moduleRoot is this file's directory, two levels up: test/e2e → repo root.
func moduleRoot() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return ".."
	}

	return filepath.Join(filepath.Dir(file), "..", "..")
}

func TestScripts(t *testing.T) {
	t.Parallel()
	testscript.Run(t, testscript.Params{
		Dir: "testdata",
		// The scenarios commit for real, so git needs an identity; and the
		// machine's own git configuration is cut off, because a global
		// core.hooksPath or includeIf would otherwise reach R5 and R11 and
		// make the suite's verdict depend on the developer's dotfiles.
		Setup: func(env *testscript.Env) error {
			env.Vars = append(env.Vars,
				"GIT_AUTHOR_NAME=e2e",
				"GIT_AUTHOR_EMAIL=e2e@example.invalid",
				"GIT_COMMITTER_NAME=e2e",
				"GIT_COMMITTER_EMAIL=e2e@example.invalid",
				"GIT_CONFIG_GLOBAL="+os.DevNull,
				"GIT_CONFIG_SYSTEM="+os.DevNull,
			)

			return nil
		},
		Cmds: map[string]func(ts *testscript.TestScript, neg bool, args []string){
			"expectexit": expectExit,
			"gitsha":     gitSHA,
		},
	})
}

// expectExit runs a command and asserts its exit code LITERALLY: the §6.1
// contract distinguishes 1 (refused) from 2 (usage or infrastructure), and
// testscript's own `!` only distinguishes zero from nonzero.
func expectExit(ts *testscript.TestScript, neg bool, args []string) {
	if neg || len(args) < 2 {
		ts.Fatalf("usage: expectexit <code> <command> [args...]")
	}
	want, err := strconv.Atoi(args[0])
	if err != nil {
		ts.Fatalf("expectexit: %q is not a code", args[0])
	}
	got := 0
	if runErr := ts.Exec(args[1], args[2:]...); runErr != nil {
		var exitErr *exec.ExitError
		if !errors.As(runErr, &exitErr) {
			ts.Fatalf("expectexit: %v", runErr)
		}
		got = exitErr.ExitCode()
	}
	if got != want {
		ts.Fatalf("exit %d, want %d", got, want)
	}
}

// gitSHA resolves a revision in the script's work dir and binds it to a
// script environment variable. A worklog's commits cell must cite an object
// that resolves (R5), and a scenario cannot paste a hash it has not made
// yet — so it makes the commit, then asks git what it is called.
func gitSHA(ts *testscript.TestScript, neg bool, args []string) {
	if neg || len(args) < 1 || len(args) > 2 {
		ts.Fatalf("usage: gitsha <envvar> [rev]")
	}
	rev := "HEAD"
	if len(args) == 2 {
		rev = args[1]
	}
	cmd := exec.Command("git", "rev-parse", rev)
	cmd.Dir = ts.MkAbs(".")
	out, err := cmd.Output()
	ts.Check(err)
	sha := strings.TrimSpace(string(out))
	if sha == "" {
		ts.Fatalf("gitsha: %q resolved to nothing", rev)
	}
	ts.Setenv(args[0], sha)
}

// TestBuildArgsInstrumentsOnlyWhenAskedTo pins the coverage switch: the
// gates run must get a plain binary, and only a GOCOVERDIR-carrying run may
// pay for instrumentation. Everything else about the argv stays identical,
// so the binary under test is the same one either way.
func TestBuildArgsInstrumentsOnlyWhenAskedTo(t *testing.T) {
	t.Parallel()

	plain := buildArgs("/out/selftracked", "")
	require.Equal(t, []string{"build", "-trimpath", "-o", "/out/selftracked", "./cmd/selftracked"}, plain)
	assert.NotContains(t, plain, "-cover")

	instrumented := buildArgs("/out/selftracked", "/cov")
	assert.Contains(t, instrumented, "-cover")
	require.Equal(t, []string{"build", "-trimpath", "-cover", "-o", "/out/selftracked", "./cmd/selftracked"}, instrumented)
}
