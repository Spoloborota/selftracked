package verb

import (
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// runVerbEnv dispatches one invocation through the real registry, exactly as
// runVerb does, and hands back the Env the verb filled — the row-list verbs
// (V-2) are asserted through Env.Rows, which only the dispatched call fills.
func runVerbEnv(t *testing.T, argv ...string) *cli.Env {
	t.Helper()

	reg := &cli.Registry{}
	for _, v := range Verbs() {
		if err := reg.Register(v); err != nil {
			t.Fatalf("register %q: %v", v.Name, err)
		}
	}
	var out, errOut strings.Builder
	e := &cli.Env{Stdout: &out, Stderr: &errOut}
	if code := cli.Run(reg, e, argv); code != 0 {
		t.Fatalf("%v exited %d: %s", argv, code, errOut.String())
	}

	return e
}

// TestRowListVerbsPublishTheirCount is V-2: `list`, `ready`, `log` and
// `stale` know their row count at the point they print, and each must leave
// it in Env.Rows for the journal's `result.rows` rather than leaving it
// absent (§6.1).
func TestRowListVerbsPublishTheirCount(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	git(t, dir, "init")
	git(t, dir, "-c", "user.email=t@t", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "seed")
	seedInstance(t, dir)

	runVerbEnv(t, "create", "--title", "one", "--status", "OPEN")
	runVerbEnv(t, "create", "--title", "two", "--status", "OPEN")

	if e := runVerbEnv(t, "list"); e.Rows != 2 {
		t.Fatalf("list: Env.Rows = %d, want 2", e.Rows)
	}
	if e := runVerbEnv(t, "ready"); e.Rows != 2 {
		t.Fatalf("ready: Env.Rows = %d, want 2", e.Rows)
	}
	if e := runVerbEnv(t, "log", "#1"); e.Rows != 1 {
		t.Fatalf("log: Env.Rows = %d, want 1 (the create event)", e.Rows)
	}
	if e := runVerbEnv(t, "stale"); e.Rows != 0 {
		t.Fatalf("stale: Env.Rows = %d, want 0 (nothing changed)", e.Rows)
	}
}
