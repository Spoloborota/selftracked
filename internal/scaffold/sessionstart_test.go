package scaffold

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The SessionStart hook's hooks-active check (§11.1, task #318), driven the
// way the harness drives it: the command init writes into
// `.claude/settings.json` runs verbatim under /bin/sh, in a real git
// repository, against a `pre-commit` at the location git would run. A stub
// `strk` that prints nothing stands in for the binary, so what the command
// prints is the guard's warning or nothing.

// hooksInactiveWarning opens the guard's one warning line.
const hooksInactiveWarning = "strk: WARNING git hooks are NOT active in this clone"

// silentStub is a `strk` that answers every call with exit 0 and no output,
// so the command's `prime` branch adds nothing to what the guard printed.
const silentStub = "#!/bin/sh\nexit 0\n"

// sessionStartCommand reads the SessionStart command out of the settings
// file init wrote under root.
func sessionStartCommand(t *testing.T, root string) string {
	t.Helper()

	b, err := os.ReadFile(filepath.Join(root, settingsRel))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Hooks struct {
			SessionStart []struct {
				Hooks []struct {
					Type    string `json:"type"`
					Command string `json:"command"`
				} `json:"hooks"`
			} `json:"SessionStart"` //nolint:tagliatelle // the harness's own key
		} `json:"hooks"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("the generated settings do not decode: %v", err)
	}
	if len(doc.Hooks.SessionStart) != 1 || len(doc.Hooks.SessionStart[0].Hooks) != 1 {
		t.Fatalf("want exactly one SessionStart command, got %+v", doc.Hooks.SessionStart)
	}

	return doc.Hooks.SessionStart[0].Hooks[0].Command
}

// gitIn runs one git command in dir, failing the test on error.
func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()

	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

// runSessionStart runs the command in root with the silent stub first on
// PATH and returns what it printed on stdout.
func runSessionStart(t *testing.T, root, command string) string {
	t.Helper()

	// withStub(false) is a PATH whose first entry is an empty bin directory
	// and whose rest carries no real `strk`; the silent stub goes there.
	pathVar := withStub(t, false)
	bin, _, _ := strings.Cut(pathVar, string(os.PathListSeparator))
	if err := os.WriteFile(filepath.Join(bin, "strk"), []byte(silentStub), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("/bin/sh", "-c", command)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "PATH="+pathVar)
	var out, errb strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		t.Fatalf("the SessionStart command failed: %v\nstderr: %s", err, errb.String())
	}

	return out.String()
}

// TestSessionStartDetectsLiveHooksByTheirMarker is #318's ruling: the
// guard is silent for the `pre-commit` init generates, activated as init
// advises, and for a chaining wrapper that calls it; it warns for a
// `pre-commit` generated before the `: strk-gate` marker — one that still
// names `selftracked`, which the old check accepted — and for a marker that
// survives only inside a comment.
func TestSessionStartDetectsLiveHooksByTheirMarker(t *testing.T) {
	generated := string(hookBytes(t, "pre-commit"))
	const markerLine = ": strk-gate pre-commit\n"
	if !strings.Contains(generated, "\n"+markerLine) {
		t.Fatalf("the generated pre-commit declares no %q line", strings.TrimSpace(markerLine))
	}
	premarker := strings.Replace(generated, markerLine, "", 1)
	if !strings.Contains(premarker, "selftracked") {
		t.Fatal("the pre-marker hook must still name selftracked, or this case proves nothing about the old check")
	}
	commented := strings.Replace(generated, markerLine, "# "+markerLine, 1)
	wrapper := "#!/bin/sh\n.selftracked/hooks/pre-commit \"$@\" || exit 1\n"

	for _, tc := range []struct {
		name string
		// hook is the default-location pre-commit to plant; empty means the
		// clone is activated with core.hooksPath instead, as init advises.
		hook  string
		warns bool
	}{
		{"the generated hook, activated", "", false},
		{"a chaining wrapper", wrapper, false},
		{"a hook generated before the marker", premarker, true},
		{"a marker only inside a comment", commented, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			gitIn(t, root, "init", "-q")
			if _, err := writeScaffold(context.Background(), root, false); err != nil {
				t.Fatal(err)
			}
			if tc.hook == "" {
				gitIn(t, root, "config", "core.hooksPath", ".selftracked/hooks")
			} else {
				dir := filepath.Join(root, ".git", "hooks")
				if err := os.MkdirAll(dir, 0o750); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "pre-commit"), []byte(tc.hook), 0o755); err != nil {
					t.Fatal(err)
				}
			}

			out := runSessionStart(t, root, sessionStartCommand(t, root))

			if got := strings.Contains(out, hooksInactiveWarning); got != tc.warns {
				t.Fatalf("warned = %v; want %v\nstdout: %q", got, tc.warns, out)
			}
		})
	}
}
