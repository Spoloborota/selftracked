package cli_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/rogpeppe/go-internal/testscript"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/load"
	"github.com/Spoloborota/selftracked/internal/migrate"
	"github.com/Spoloborota/selftracked/internal/scaffold"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/state"
	"github.com/Spoloborota/selftracked/internal/verb"
	"github.com/Spoloborota/selftracked/internal/verify"
)

// TestMain installs the real entrypoint under BOTH of its §6.1 names —
// selftracked and the strk alias — so every script drives the actual
// dispatcher end to end. The registry the scripts see is the fixture one:
// the shipped catalog is empty until S5a, and the scripts exercise the
// dispatcher's contract, which no future verb changes.
func TestMain(m *testing.M) {
	entry := func() {
		// Fixture verbs for the dispatcher scenarios, plus the real catalog
		// verbs as their stages land them — same wiring main.go uses,
		// version gate included (a script must meet the gate exactly as a
		// shipped binary's caller would).
		cli.VersionGate = migrate.CLIGate
		r := fixtureRegistry()
		base := []cli.Verb{dump.Verb(), load.Verb(), verify.Verb(), scaffold.Verb()}
		catalog := make([]cli.Verb, 0, len(base)+len(verb.Verbs()))
		catalog = append(catalog, base...)
		catalog = append(catalog, verb.Verbs()...)
		for _, v := range catalog {
			if err := r.Register(v); err != nil {
				panic(err)
			}
		}
		e := &cli.Env{Stdout: os.Stdout, Stderr: os.Stderr}
		os.Exit(cli.Run(r, e, os.Args[1:]))
	}
	testscript.Main(m, map[string]func(){
		"selftracked": entry,
		"strk":        entry,
	})
}

func TestScripts(t *testing.T) {
	t.Parallel()
	testscript.Run(t, testscript.Params{
		Dir: "testdata",
		Cmds: map[string]func(ts *testscript.TestScript, neg bool, args []string){
			// expectexit N cmd args… — the DoD demands EXACT exit codes,
			// and testscript's own ! only distinguishes zero from nonzero.
			"expectexit": func(ts *testscript.TestScript, neg bool, args []string) {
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
			},
			// dumpdiff old new R A asserts the set-difference between two
			// dump snapshots: exactly R lines removed and A lines added —
			// the §8.2 review-surface shapes are counted, not vibed.
			"dumpdiff": func(ts *testscript.TestScript, neg bool, args []string) {
				if neg || len(args) != 4 {
					ts.Fatalf("usage: dumpdiff <old> <new> <removed> <added>")
				}
				oldLines := strings.Split(ts.ReadFile(args[0]), "\n")
				newLines := strings.Split(ts.ReadFile(args[1]), "\n")
				oldSet := map[string]int{}
				for _, l := range oldLines {
					oldSet[l]++
				}
				newSet := map[string]int{}
				for _, l := range newLines {
					newSet[l]++
				}
				var removed, added int
				for l, n := range oldSet {
					if d := n - newSet[l]; d > 0 {
						removed += d
					}
				}
				for l, n := range newSet {
					if d := n - oldSet[l]; d > 0 {
						added += d
					}
				}
				wantR, err1 := strconv.Atoi(args[2])
				wantA, err2 := strconv.Atoi(args[3])
				if err1 != nil || err2 != nil {
					ts.Fatalf("dumpdiff: numeric args required")
				}
				if removed != wantR || added != wantA {
					ts.Fatalf("dump diff: removed=%d added=%d; want removed=%d added=%d",
						removed, added, wantR, wantA)
				}
			},
			// symlink a -> b creates a symbolic link (testscript has no builtin).
			"symlink": func(ts *testscript.TestScript, neg bool, args []string) {
				if neg || len(args) != 3 || args[1] != "->" {
					ts.Fatalf("usage: symlink <link> -> <target>")
				}
				ts.Check(os.Symlink(args[2], ts.MkAbs(args[0])))
			},
			// sessionstart runs the SessionStart hook command exactly as it
			// ships in the generated .claude/settings.json — extracted from
			// that file, not transcribed — so the three-branch behavior test
			// (INV-454–457) is tied to the shipped artifact. Its stdout/stderr
			// flow into the script's captured output for assertion.
			"sessionstart": func(ts *testscript.TestScript, neg bool, args []string) {
				if neg || len(args) != 0 {
					ts.Fatalf("usage: sessionstart")
				}
				var cfg struct {
					Hooks struct {
						SessionStart []struct {
							Hooks []struct {
								Command string `json:"command"`
							} `json:"hooks"`
						} `json:"SessionStart"` //nolint:tagliatelle // Claude Code's key is PascalCase, not ours
					} `json:"hooks"`
				}
				ts.Check(json.Unmarshal([]byte(ts.ReadFile(".claude/settings.json")), &cfg))
				if len(cfg.Hooks.SessionStart) != 1 || len(cfg.Hooks.SessionStart[0].Hooks) != 1 {
					ts.Fatalf("SessionStart must be a single command hook (INV-454)")
				}
				cmd := cfg.Hooks.SessionStart[0].Hooks[0].Command
				// The stored command is itself `sh -c '...'`; run it through a
				// shell so the nested selftracked resolves on the script PATH.
				if err := ts.Exec("sh", "-c", cmd); err != nil {
					ts.Fatalf("sessionstart hook exited nonzero (the hook must always exit 0): %v", err)
				}
			},
			// nogitpath rewrites the script's PATH to drop every directory
			// holding an executable `git`, so a following run meets the
			// environment §6.1 calls infrastructure: the subprocess cannot be
			// executed at all. Rewriting the variable is the only way a
			// script reaches that state — testscript installs the registered
			// commands as real files on PATH (go-internal's exe.go), so
			// clearing it outright would take `selftracked` with it.
			// On a merged-/usr layout (Ubuntu) the directory that holds git
			// also holds sh, which the sessionstart command and the stored
			// hook both need; a shim directory keeps that one executable
			// reachable through a symlink, git stays unreachable.
			"nogitpath": func(ts *testscript.TestScript, neg bool, args []string) {
				if neg || len(args) != 0 {
					ts.Fatalf("usage: nogitpath")
				}
				var kept []string
				var droppedSh string
				for _, dir := range filepath.SplitList(ts.Getenv("PATH")) {
					if dir == "" {
						continue
					}
					if holdsGit(dir) {
						if sh := filepath.Join(dir, "sh"); droppedSh == "" {
							if _, err := os.Stat(sh); err == nil {
								droppedSh = sh
							}
						}
						continue
					}
					kept = append(kept, dir)
				}
				if droppedSh != "" {
					shim := ts.MkAbs("nogit-bin")
					ts.Check(os.MkdirAll(shim, 0o755))
					ts.Check(os.Symlink(droppedSh, filepath.Join(shim, "sh")))
					kept = append([]string{shim}, kept...)
				}
				ts.Setenv("PATH", strings.Join(kept, string(filepath.ListSeparator)))
			},
			// seeddb builds .selftracked/db.sqlite with one of everything —
			// there are no creating verbs until S5a, and the dump scenarios
			// need data to serialize.
			"seeddb": func(ts *testscript.TestScript, neg bool, args []string) {
				if neg || len(args) != 0 {
					ts.Fatalf("usage: seeddb")
				}
				dir := ts.MkAbs(".selftracked")
				ts.Check(os.MkdirAll(dir, 0o750))
				db, err := schema.Open(filepath.Join(dir, "db.sqlite"))
				ts.Check(err)
				defer func() { _ = db.Close() }()
				ctx := context.Background()
				ts.Check(schema.Create(ctx, db))
				for _, stmt := range []string{
					// Every date column carries a real §5 stamp, not the `d`
					// placeholder the neighbouring columns use: R17 judges
					// these columns' SHAPE (amendments
					// epics-created-at-is-bounded-and-shaped and
					// the-timestamp-form-is-judged-in-every-column-that-holds-it),
					// so a seeded placeholder would make every scenario's
					// verify red.
					`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e', 'goal', 'ACTIVE', '2999-01-01T00:00:00Z')`,
					`INSERT INTO tasks (title, epic, created_at, updated_at) ` +
						`VALUES ('t', 'e', '2999-01-01T00:00:00Z', '2999-01-01T00:00:00Z')`,
					`INSERT INTO events (at, entity, event) VALUES ('2999-01-01T00:00:00Z', '#1', 'create')`,
				} {
					_, err := db.ExecContext(ctx, stmt)
					ts.Check(err)
				}
				// Write verbs run the §8.4 divergence core, so a seeded
				// instance carries its dump and sidecar like init's would.
				text, err := dump.Serialize(ctx, db)
				ts.Check(err)
				ts.Check(dump.WriteFiles(dir, text))
				// A real tracker also carries STATE.md at the repo root; R1
				// check 3 (the folded R14, S8c) asserts it matches its render.
				stateMD, err := state.Render(ctx, db)
				ts.Check(err)
				ts.Check(os.WriteFile(ts.MkAbs("STATE.md"), stateMD, 0o644))
			},
		},
	})
}

// holdsGit reports whether dir holds anything called `git`. The test is by
// NAME and not by mode, deliberately: dropping a directory os/exec would
// have skipped anyway costs the scenario nothing, while keeping one it would
// have used leaves git reachable and the scenario silently asserts the wrong
// state — the two mistakes are not symmetric. The `.exe` spelling rides
// along so the drop means the same thing on a Windows runner.
func holdsGit(dir string) bool {
	for _, name := range []string{"git", "git.exe"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return true
		}
	}

	return false
}
