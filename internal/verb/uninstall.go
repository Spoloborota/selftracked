package verb

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/statepath"
	"github.com/Spoloborota/selftracked/internal/textrules"
)

// nameUninstall is §6.2's `uninstall`: the per-clone step of leaving
// (amendment exit-has-a-verb-and-the-trail-keeps-a-prefix, task #419).
const nameUninstall = "uninstall"

// hooksPathValue is the one core.hooksPath value the verb unsets: the
// generated hooks directory, as `init` prints the activation (§9).
const hooksPathValue = instanceDir + "/hooks"

// gitConfigCmd is git's configuration subcommand; codeGit is §6.1's class
// for a git failure, as stale's gitFailure spells it.
const (
	gitConfigCmd = "config"
	codeGit      = "git"
)

// UninstallVerb returns §6.2's `uninstall`. It opens no database and writes
// no event: the committed half of leaving is a commit the adopter makes,
// and the verb performs the one step a commit cannot reach — the clone's
// own core.hooksPath — then lists what remains, present or absent here.
func UninstallVerb() cli.Verb {
	var dryRun bool
	return cli.Verb{Name: nameUninstall, Subs: []cli.Sub{{
		Arity: 0,
		Usage: nameUninstall + " [--dry-run] [--json]",
		Flags: func(fs *flag.FlagSet) {
			fs.BoolVar(&dryRun, "dry-run", false, "print the report and change nothing")
		},
		Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
			return uninstallRun(e, dryRun)
		},
		Help: helpUninstall,
	}}}
}

var helpUninstall = cli.Help{
	Summary: "leave: unset this clone's hooksPath, list what remains",
	Group:   cli.GroupRepo,
	Writes:  cli.WritesNo,
	Notes: "  Writes git configuration only (core.hooksPath), no tracker row and no\n" +
		"  file. Unsets core.hooksPath when, and only when, it names\n" +
		"  .selftracked/hooks; any other value is left as it is and reported. Then\n" +
		"  lists what a commit and your own files still hold, from any directory\n" +
		"  of the repository. --dry-run prints the same and changes nothing. Every\n" +
		"  clone that activated the hooks runs it once.",
	Examples: []cli.Example{
		{Cmd: "strk uninstall --dry-run", Out: "core.hooksPath: .selftracked/hooks — would unset"},
		{Cmd: "strk uninstall", Out: "core.hooksPath: .selftracked/hooks — unset"},
	},
}

// uninstallReport is what the verb saw and did, printed as text or JSON.
type uninstallReport struct {
	Action    string   `json:"action"`
	DryRun    bool     `json:"dry_run"`
	HooksPath string   `json:"hooks_path"`
	Unset     bool     `json:"unset"`
	Present   []string `json:"present"`
}

func uninstallRun(e *cli.Env, dryRun bool) error {
	ctx := context.Background()
	root, err := gitTopLevel(ctx)
	if err != nil {
		return err
	}
	value, set, err := gitHooksPathValue(ctx)
	if err != nil {
		return err
	}
	rep := uninstallReport{Action: nameUninstall, DryRun: dryRun, HooksPath: value, Present: presentHere(root)}
	// The value is the adopter's: the text report shows it bounded and with
	// every line-breaking or invisible rune escaped, so it cannot forge a
	// report line; the JSON carries it whole.
	shown := textrules.EscapeInvisible(bounded(value))
	var line string
	switch {
	case !set:
		line = "core.hooksPath: unset — nothing to do"
	case namesGeneratedHooks(value):
		if dryRun {
			line = "core.hooksPath: " + shown + " — would unset"
		} else {
			if err := gitUnsetHooksPath(ctx); err != nil {
				return err
			}
			rep.Unset = true
			line = "core.hooksPath: " + shown + " — unset"
		}
	default:
		line = "core.hooksPath: " + shown + " — not .selftracked/hooks as written, left as it is; " +
			"if it names the tracker's hooks by another spelling or the hooks there chain " +
			".selftracked/hooks/pre-commit, unset it or delete that line by hand"
	}
	if e.JSON {
		return printJSON(e, rep)
	}
	_, _ = fmt.Fprintln(e.Stdout, line)
	_, _ = fmt.Fprintln(e.Stdout, "present here: "+joinOrNone(rep.Present))
	_, _ = fmt.Fprintln(e.Stdout, "still yours: remove the tracked files and commit; "+
		"where the plugin is enabled, claude plugin uninstall selftracked@selftracked --scope project; "+
		"the dump's history stays in git")
	return nil
}

// namesGeneratedHooks reports whether a core.hooksPath value names the
// generated hooks directory, in any spelling that cleans to it.
func namesGeneratedHooks(value string) bool {
	return path.Clean(filepath.ToSlash(value)) == hooksPathValue
}

// presentHere lists, in a fixed order, what leaving still has to remove
// from this clone: the instance, the projection at either location (a root
// STATE.md only when it carries the generated marker, statepath.Generated:
// a marker-less one is the adopter's own file), and a settings file that
// names the tool — resolved against the work tree's top level, so the
// answer is the same from any directory of it.
func presentHere(root string) []string {
	out := []string{}
	if info, err := os.Stat(filepath.Join(root, instanceDir)); err == nil && info.IsDir() {
		out = append(out, instanceDir+"/")
	}
	if statepath.Generated(filepath.Join(root, stateFile)) {
		out = append(out, stateFile)
	}
	if _, err := os.Stat(filepath.Join(root, instanceDir, stateFile)); err == nil {
		out = append(out, instanceDir+"/"+stateFile)
	}
	if settingsNamesTheTool(filepath.Join(root, ".claude", "settings.json")) {
		out = append(out, ".claude/settings.json (names strk or selftracked)")
	}
	return out
}

// settingsReadMax bounds the settings read (1 MiB): a longer file is judged
// by its first settingsReadMax bytes.
const settingsReadMax = 1 << 20

// settingsNamesTheTool reports whether the settings file names strk or
// selftracked. It reads only a regular file — examined without following a
// link, so a symbolic link a clone commits at that path (to a FIFO or a
// device, say), a FIFO or a directory is skipped rather than followed or
// waited on — and at most settingsReadMax bytes of it.
func settingsNamesTheTool(settings string) bool {
	info, err := os.Lstat(settings)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	f, err := os.Open(settings) //nolint:gosec // a fixed path under the work tree git named
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	b, err := io.ReadAll(io.LimitReader(f, settingsReadMax))
	if err != nil {
		return false
	}
	s := string(b)
	return strings.Contains(s, "strk") || strings.Contains(s, "selftracked")
}

func joinOrNone(items []string) string {
	if len(items) == 0 {
		return "nothing of the tracker's"
	}
	return strings.Join(items, ", ")
}

// gitTopLevel is the repository probe and the base of the present list:
// outside a repository `git config --get` exits 1 exactly as an unset key
// does, so the question is asked first and git's own refusal is the answer
// (§6.1, exit 1) — inside .git and in a bare repository too, where there
// is no work tree whose hooks could be the tracker's; git absent is the
// infrastructure class, exit 2.
func gitTopLevel(ctx context.Context) (string, error) {
	args := []string{"rev-parse", "--show-toplevel"}
	out, err := exec.CommandContext(ctx, "git", args...).Output()
	if err != nil {
		return "", gitFailure(args, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// gitHooksPathValue reads the repository's own core.hooksPath (`--local`:
// the scope the activation wrote and the unset below acts on). An unset
// key is git exiting 1 with nothing on stderr — the "unset" answer, not a
// failure; every other git exit is classed as stale's gitFailure does.
func gitHooksPathValue(ctx context.Context) (string, bool, error) {
	args := []string{gitConfigCmd, "--local", "--get", "core.hooksPath"}
	out, err := exec.CommandContext(ctx, "git", args...).Output()
	if err == nil {
		return strings.TrimSpace(string(out)), true, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 && len(strings.TrimSpace(string(exitErr.Stderr))) == 0 {
		return "", false, nil
	}
	return "", false, gitFailure(args, err)
}

func gitUnsetHooksPath(ctx context.Context) error {
	args := []string{gitConfigCmd, "--local", "--unset", "core.hooksPath"}
	if _, err := exec.CommandContext(ctx, "git", args...).Output(); err != nil {
		return gitFailure(args, err)
	}
	return nil
}
