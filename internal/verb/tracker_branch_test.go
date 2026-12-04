package verb

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// currentBranch is the branch `git init` put HEAD on, whatever the host's
// init.defaultBranch says.
func currentBranch(t *testing.T, dir string) string {
	t.Helper()
	out, err := exec.Command("git", "-C", dir, "symbolic-ref", "--short", "HEAD").Output()
	if err != nil {
		t.Fatalf("git symbolic-ref: %v", err)
	}
	return strings.TrimSpace(string(out))
}

// TC-META-64: the branch guard (amendment `schema-version-4`, task #494).
// The seeded empty `tracker_branch` enforces nothing; a named branch makes
// every write verb refuse `wrong-branch` at exit 1 on another branch and on
// a detached HEAD, writing nothing; `config set tracker_branch` itself
// passes on any branch, so the key can always be moved or cleared.
func TestTrackerBranchGuardsEveryWrite(t *testing.T) {
	dir := homeInstance(t)
	home := currentBranch(t, dir)
	git(t, dir, "checkout", "-q", "-b", "side")

	// What a refused write must leave as it was: the number of tasks and the
	// status of task 1, read from the database.
	db := openInstance(t, dir)
	stored := func(want, after string) {
		t.Helper()
		if got := queryString(t, db,
			`SELECT COUNT(*) || ' ' || (SELECT status FROM tasks WHERE id = 1) FROM tasks`); got != want {
			t.Errorf("after %s the tracker holds %q, want %q", after, got, want)
		}
	}

	// The seed enforces nothing.
	runVerb(t, verbCreate, "--title", "one", "--status", "OPEN")

	runVerb(t, "config", "set", "tracker_branch", home)
	code, errCode, msg := runVerbRefused(t, verbCreate, "--title", "two", "--status", "OPEN")
	if code != 1 || errCode != "wrong-branch" || !strings.Contains(msg, home) || !strings.Contains(msg, "side") ||
		!strings.Contains(msg, `strk config set tracker_branch ""`) {
		t.Errorf("create on side: exit %d, code %q, message %q; want exit 1 wrong-branch naming both", code, errCode, msg)
	}
	stored("1 OPEN", "a create refused on side")

	// A tag sharing the branch's name does not hide the branch.
	git(t, dir, "checkout", "-q", home)
	git(t, dir, "tag", home)
	runVerb(t, verbCreate, "--title", "two", "--status", "OPEN")
	if out := runVerbJSON(t, "show", "2"); !strings.Contains(out, "#2 two") {
		t.Errorf("the refused write must land nothing and the next id stay #2: %s", out)
	}

	git(t, dir, "checkout", "-q", "--detach")
	// The note makes the write one that would land but for the guard.
	if code, errCode, msg := runVerbRefused(t, "set-status", "1", "DONE", "--note", "shipped"); code != 1 ||
		errCode != "wrong-branch" || !strings.Contains(msg, "detached") || !strings.Contains(msg, "rebase") ||
		!strings.Contains(msg, `strk config set tracker_branch ""`) {
		t.Errorf("a write on a detached HEAD: exit %d, code %q, message %q", code, errCode, msg)
	}
	stored("2 OPEN", "a set-status refused on a detached HEAD")

	// The key moves and clears from anywhere, the detached HEAD included.
	runVerb(t, "config", "set", "tracker_branch", "side")
	runVerb(t, "config", "set", "tracker_branch", "")
	runVerb(t, verbCreate, "--title", "three", "--status", "OPEN")

	// With git gone the write is refused, saying why and how to clear the
	// guard, and the clearing write itself still passes.
	git(t, dir, "checkout", "-q", home)
	runVerb(t, "config", "set", "tracker_branch", home)
	t.Setenv("PATH", t.TempDir())
	if code, errCode, msg := runVerbRefused(t, verbCreate, "--title", "four", "--status", "OPEN"); code != 1 ||
		errCode != "wrong-branch" || !strings.Contains(msg, "git is not on PATH") ||
		!strings.Contains(msg, `strk config set tracker_branch ""`) {
		t.Errorf("a write without git: exit %d, code %q, message %q", code, errCode, msg)
	}
	stored("3 OPEN", "a create refused without git")
	runVerb(t, "config", "set", "tracker_branch", "")
}

// scriptAsGit makes an executable file with this whole text (the interpreter
// line included) the only git on PATH.
func scriptAsGit(t *testing.T, text string) {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
}

// A git that runs and cannot answer — any exit but 1, or an exit 1 that
// complains on stderr — or that cannot be started at all (a file named git
// whose interpreter does not exist) refuses the write under its own message,
// never as a detached HEAD and never with the git binary's path, and nothing
// lands.
func TestTrackerBranchRefusesWhenGitCannotAnswer(t *testing.T) {
	dir := homeInstance(t)
	runVerb(t, "config", "set", "tracker_branch", currentBranch(t, dir))
	db := openInstance(t, dir)
	for _, c := range []struct{ script, want string }{
		{"#!/bin/sh\necho 'fatal: not a git repository' >&2; exit 128\n", "(git exited with status 128)"},
		{"#!/bin/sh\necho 'error: cannot read HEAD' >&2; exit 1\n", "(git exited with status 1)"},
		{"#!/no/such/interpreter\n", "(git could not be started)"},
	} {
		scriptAsGit(t, c.script)
		code, errCode, msg := runVerbRefused(t, verbCreate, "--title", "one", "--status", "OPEN")
		if code != 1 || errCode != "wrong-branch" || !strings.Contains(msg, c.want) || strings.Contains(msg, "detached") ||
			strings.Contains(msg, os.Getenv("PATH")) {
			t.Errorf("%s: exit %d, code %q, message %q; want exit 1 wrong-branch saying %q",
				c.script, code, errCode, msg, c.want)
		}
		if n := queryString(t, db, `SELECT COUNT(*) FROM tasks`); n != "0" {
			t.Errorf("%s: the refused create landed: %s tasks", c.script, n)
		}
	}
}

// With the key empty, as seeded, a write does not run git at all.
func TestTrackerBranchEmptyAsksGitNothing(t *testing.T) {
	homeInstance(t)
	ran := filepath.Join(t.TempDir(), "ran")
	scriptAsGit(t, "#!/bin/sh\n: > '"+ran+"'\n")
	runVerb(t, verbCreate, "--title", "one", "--status", "OPEN")
	if _, err := os.Stat(ran); err == nil {
		t.Error("a create with tracker_branch empty ran git")
	}
}

// TC-META-65: `tracker_branch`'s domain — a name git accepts, judged
// lexically, or the empty value. A value outside it is refused `invalid` at
// exit 1. (A leading "-" never reaches the validator from the command
// line — the parser reads it as a flag — and is pinned in configdomain.)
func TestTrackerBranchValueIsABranchName(t *testing.T) {
	homeInstance(t)
	for _, bad := range []string{"two words", "a..b", "trail/", "x.lock", "a@{b", "a~1", ".hidden", "@"} {
		if code, errCode, _ := runVerbRefused(t, "config", "set", "tracker_branch", bad); code != 1 || errCode != "invalid" {
			t.Errorf("config set tracker_branch %q: exit %d, code %q; want exit 1 invalid", bad, code, errCode)
		}
	}
	for _, good := range []string{"main", "feature/x-1", "release-0.1", ""} {
		runVerb(t, "config", "set", "tracker_branch", good)
	}
}

// The branch names the guard compares and prints are read and printed whole
// (amendment `schema-version-4`, task #494): a name past the argv echo's 40
// runes inside the `check out` repair, a name ending in a no-break space beside
// the same name without it, and a name holding an invisible rune, which reaches
// the message as its escape and never as the rune. Each name has an instance of
// its own, and the refusal is read on both sides of the key.
func TestTrackerBranchNamesAreReadAndPrintedWhole(t *testing.T) {
	long := strings.Repeat("b", 70)
	noBreakSpace := "main" + string(rune(0xA0))
	zeroWidthSpace := string(rune(0x200B))
	invisible := "side" + zeroWidthSpace + "branch"
	for _, c := range []struct{ name, branch, shown, home string }{
		{"a long name", long, long, ""},
		{"a no-break space", noBreakSpace, noBreakSpace, "main"},
		{"an invisible rune", invisible, "side" + `\u{200B}` + "branch", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := homeInstance(t)
			if c.home != "" {
				git(t, dir, "branch", "-M", c.home)
			}
			home := currentBranch(t, dir)
			git(t, dir, "checkout", "-q", "-b", c.branch)
			runVerb(t, "config", "set", "tracker_branch", c.branch)
			runVerb(t, verbCreate, "--title", "on the named branch", "--status", "OPEN")

			// Off the named branch, the key names it whole in both places.
			git(t, dir, "checkout", "-q", home)
			code, errCode, msg := runVerbRefused(t, verbCreate, "--title", "off it", "--status", "OPEN")
			if code != 1 || errCode != "wrong-branch" || !strings.Contains(msg, "made on "+c.shown+" (tracker_branch)") ||
				!strings.Contains(msg, "check out "+c.shown+",") || strings.Contains(msg, zeroWidthSpace) {
				t.Errorf("on %q with the key at %q: exit %d, code %q, message %q", home, c.shown, code, errCode, msg)
			}

			// With the key on the first branch and HEAD on the named one, the
			// name git answers is compared whole and printed whole.
			runVerb(t, "config", "set", "tracker_branch", home)
			git(t, dir, "checkout", "-q", c.branch)
			code, errCode, msg = runVerbRefused(t, verbCreate, "--title", "off it again", "--status", "OPEN")
			if code != 1 || errCode != "wrong-branch" || !strings.Contains(msg, "not on "+c.shown+";") ||
				strings.Contains(msg, zeroWidthSpace) {
				t.Errorf("on %q with the key at %q: exit %d, code %q, message %q", c.shown, home, code, errCode, msg)
			}
		})
	}
}
