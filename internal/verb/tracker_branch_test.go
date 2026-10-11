package verb

import (
	"os/exec"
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

	// The seed enforces nothing.
	runVerb(t, verbCreate, "--title", "one", "--status", "OPEN")

	runVerb(t, "config", "set", "tracker_branch", home)
	code, errCode, msg := runVerbRefused(t, verbCreate, "--title", "two", "--status", "OPEN")
	if code != 1 || errCode != "wrong-branch" || !strings.Contains(msg, home) || !strings.Contains(msg, "side") ||
		!strings.Contains(msg, `strk config set tracker_branch ""`) {
		t.Errorf("create on side: exit %d, code %q, message %q; want exit 1 wrong-branch naming both", code, errCode, msg)
	}

	// A tag sharing the branch's name does not hide the branch.
	git(t, dir, "checkout", "-q", home)
	git(t, dir, "tag", home)
	runVerb(t, verbCreate, "--title", "two", "--status", "OPEN")
	if out := runVerbJSON(t, "show", "2"); !strings.Contains(out, "#2 two") {
		t.Errorf("the refused write must land nothing and the next id stay #2: %s", out)
	}

	git(t, dir, "checkout", "-q", "--detach")
	if code, errCode, msg := runVerbRefused(t, "set-status", "1", "DONE"); code != 1 ||
		errCode != "wrong-branch" || !strings.Contains(msg, "detached") || !strings.Contains(msg, "rebase") ||
		!strings.Contains(msg, `strk config set tracker_branch ""`) {
		t.Errorf("a write on a detached HEAD: exit %d, code %q, message %q", code, errCode, msg)
	}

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
	runVerb(t, "config", "set", "tracker_branch", "")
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
