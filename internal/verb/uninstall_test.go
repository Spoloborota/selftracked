package verb

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// gitScratch makes dir a git repository and chdirs the test into it.
func gitScratch(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	if out, err := exec.Command("git", "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
}

func gitConfig(t *testing.T, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"config"}, args...)...).CombinedOutput()
	if err != nil && !strings.Contains(strings.Join(args, " "), "--get") {
		t.Fatalf("git config %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func runUninstall(t *testing.T, dryRun, asJSON bool) (string, error) {
	t.Helper()
	var out, errb strings.Builder
	e := &cli.Env{Stdout: &out, Stderr: &errb, JSON: asJSON}
	err := uninstallRun(e, dryRun)
	return out.String(), err
}

// TestUninstallUnsetsOnlyTheGeneratedHooksPath pins the verb's one action
// (amendment exit-has-a-verb-and-the-trail-keeps-a-prefix, #419): a
// core.hooksPath naming .selftracked/hooks is unset, in any spelling that
// cleans to it; a dry run reports and keeps it; any other value is left as
// it is; an unset key is nothing to do.
func TestUninstallUnsetsOnlyTheGeneratedHooksPath(t *testing.T) {
	gitScratch(t)
	gitConfig(t, "core.hooksPath", "./.selftracked/hooks")

	out, err := runUninstall(t, true, false)
	if err != nil || !strings.Contains(out, "core.hooksPath: ./.selftracked/hooks — would unset") {
		t.Fatalf("dry run: err=%v out=%q", err, out)
	}
	if got := gitConfig(t, "--get", "core.hooksPath"); got != "./.selftracked/hooks" {
		t.Fatalf("a dry run changed core.hooksPath to %q", got)
	}

	out, err = runUninstall(t, false, false)
	if err != nil || !strings.Contains(out, "core.hooksPath: ./.selftracked/hooks — unset") {
		t.Fatalf("unset: err=%v out=%q", err, out)
	}
	if got := gitConfig(t, "--get", "core.hooksPath"); got != "" {
		t.Fatalf("core.hooksPath survived the unset: %q", got)
	}

	out, err = runUninstall(t, false, false)
	if err != nil || !strings.Contains(out, "core.hooksPath: unset — nothing to do") {
		t.Fatalf("already unset: err=%v out=%q", err, out)
	}

	gitConfig(t, "core.hooksPath", ".githooks")
	out, err = runUninstall(t, false, false)
	if err != nil || !strings.Contains(out, "core.hooksPath: .githooks — not the tracker's hooks, left as it is") ||
		!strings.Contains(out, "delete that line by hand") {
		t.Fatalf("elsewhere: err=%v out=%q", err, out)
	}
	if got := gitConfig(t, "--get", "core.hooksPath"); got != ".githooks" {
		t.Fatalf("a foreign core.hooksPath was changed to %q", got)
	}
}

// TestUninstallListsWhatIsPresentHere: the report names the instance, the
// projection at either location and a settings file naming the tool, and
// says so when nothing of the tracker's is here; the JSON carries the same.
func TestUninstallListsWhatIsPresentHere(t *testing.T) {
	gitScratch(t)
	out, err := runUninstall(t, true, false)
	if err != nil || !strings.Contains(out, "present here: nothing of the tracker's") {
		t.Fatalf("empty clone: err=%v out=%q", err, out)
	}
	if err := os.MkdirAll(filepath.Join(instanceDir, "hooks"), 0o750); err != nil {
		t.Fatal(err)
	}
	for p, body := range map[string]string{
		stateFile:                                 "# s\n",
		filepath.Join(instanceDir, stateFile):     "# s\n",
		filepath.Join(".claude", "settings.json"): `{"hooks":{"SessionStart":[{"hooks":[{"command":"strk prime"}]}]}}`,
	} {
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	out, err = runUninstall(t, true, false)
	wantPresent := "present here: .selftracked/, STATE.md, .selftracked/STATE.md, " +
		".claude/settings.json (names strk or selftracked)"
	if err != nil || !strings.Contains(out, wantPresent) {
		t.Fatalf("populated clone: err=%v out=%q", err, out)
	}
	// From a subdirectory the list is the same: it is resolved against the
	// work tree's top level, not the working directory.
	if err := os.MkdirAll("sub/deeper", 0o750); err != nil {
		t.Fatal(err)
	}
	t.Chdir("sub/deeper")
	out, err = runUninstall(t, true, false)
	if err != nil || !strings.Contains(out, wantPresent) {
		t.Fatalf("from a subdirectory: err=%v out=%q", err, out)
	}
	t.Chdir("../..")
	js, err := runUninstall(t, true, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"action":"uninstall"`, `"dry_run":true`, `"hooks_path":""`, `"unset":false`,
		`"present":[".selftracked/","STATE.md",".selftracked/STATE.md",`,
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("JSON lacks %s:\n%s", want, js)
		}
	}
}

// TestUninstallOutsideARepositoryIsTheGitRefusal: a directory git does not
// recognise is git's own refusal (exit 1, §6.1), never a silent report.
func TestUninstallOutsideARepositoryIsTheGitRefusal(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(t.TempDir()))
	_, err := runUninstall(t, true, false)
	var coded *cli.CodedError
	if err == nil || !errors.As(err, &coded) || coded.Code != "git" || coded.Status != refusal {
		t.Fatalf("outside a repository: err=%v", err)
	}
}

// TestCreateDetailBoundsBothOperands (amendment
// exit-has-a-verb-and-the-trail-keeps-a-prefix, #419): the create event's
// detail keeps the 40-rune prefix edit keeps on the title and on the note,
// so an edited note leaves at most a prefix at HEAD; a short pair rides
// whole, and a missing note leaves the bounded title alone.
func TestCreateDetailBoundsBothOperands(t *testing.T) {
	long := strings.Repeat("é", editPrefix+5)
	want := strings.Repeat("é", editPrefix) + "…"
	if got := createDetail(long, long); got != want+"; note: "+want {
		t.Fatalf("createDetail(long, long) = %q", got)
	}
	if got := createDetail("short title", "short note"); got != "short title; note: short note" {
		t.Fatalf("createDetail(short, short) = %q", got)
	}
	if got := createDetail(long, ""); got != want {
		t.Fatalf("createDetail(long, \"\") = %q", got)
	}
}

// TestUninstallRefusesWhereThereIsNoWorkTree: inside the .git directory git
// names no top level (exit 128), so the verb is the git refusal, exit 1;
// with no git on PATH nothing ran, the infrastructure class, exit 2.
func TestUninstallRefusesWhereThereIsNoWorkTree(t *testing.T) {
	gitScratch(t)
	t.Chdir(".git")
	_, err := runUninstall(t, true, false)
	var coded *cli.CodedError
	if err == nil || !errors.As(err, &coded) || coded.Code != "git" || coded.Status != refusal {
		t.Fatalf("inside .git: err=%v", err)
	}
	t.Chdir("..")
	t.Setenv("PATH", t.TempDir())
	_, err = runUninstall(t, true, false)
	if err == nil || !errors.As(err, &coded) || coded.Code != "git" || coded.Status != infra {
		t.Fatalf("no git on PATH: err=%v", err)
	}
}
