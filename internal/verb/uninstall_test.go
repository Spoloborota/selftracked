package verb

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/statepath"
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
	if err != nil ||
		!strings.Contains(out, "core.hooksPath: .githooks — not .selftracked/hooks as written, left as it is") ||
		!strings.Contains(out, "delete that line by hand") {
		t.Fatalf("elsewhere: err=%v out=%q", err, out)
	}
	if got := gitConfig(t, "--get", "core.hooksPath"); got != ".githooks" {
		t.Fatalf("a foreign core.hooksPath was changed to %q", got)
	}
}

// TestUninstallUnsetsEverySpellingThatCleansToTheHooks pins the match itself:
// each spelling that cleans to .selftracked/hooks is unset, and an absolute
// path to the same directory, which does not clean to it, is left as it is
// with a line saying it may name the tracker's hooks by another spelling.
func TestUninstallUnsetsEverySpellingThatCleansToTheHooks(t *testing.T) {
	gitScratch(t)
	for _, value := range []string{
		"./.selftracked/hooks", ".selftracked/hooks/", ".//.selftracked//hooks", "sub/../.selftracked/hooks",
	} {
		gitConfig(t, "core.hooksPath", value)
		out, err := runUninstall(t, false, false)
		if err != nil || !strings.Contains(out, "core.hooksPath: "+value+" — unset") {
			t.Fatalf("%q: err=%v out=%q", value, err, out)
		}
		if got := gitConfig(t, "--get", "core.hooksPath"); got != "" {
			t.Fatalf("%q survived the unset as %q", value, got)
		}
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	abs := filepath.Join(wd, instanceDir, "hooks")
	gitConfig(t, "core.hooksPath", abs)
	out, err := runUninstall(t, false, false)
	want := "core.hooksPath: " + bounded(abs) + " — not .selftracked/hooks as written, left as it is; " +
		"if it names the tracker's hooks by another spelling"
	if err != nil || !strings.Contains(out, want) {
		t.Fatalf("absolute spelling: err=%v out=%q", err, out)
	}
	if got := gitConfig(t, "--get", "core.hooksPath"); got != abs {
		t.Fatalf("the absolute spelling was changed to %q", got)
	}
}

// TestUninstallReadsTheLocalScopeOnly: a core.hooksPath set in the global
// configuration alone is not this clone's activation — the verb reads, and
// unsets, the --local scope — so the answer is unset and nothing is done.
func TestUninstallReadsTheLocalScopeOnly(t *testing.T) {
	gitScratch(t)
	global := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(global, []byte("[core]\n\thooksPath = ./.selftracked/hooks\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	if got := gitConfig(t, "--get", "core.hooksPath"); got != "./.selftracked/hooks" {
		t.Fatalf("control: git does not see the global value, got %q", got)
	}
	out, err := runUninstall(t, false, false)
	if err != nil || !strings.Contains(out, "core.hooksPath: unset — nothing to do") {
		t.Fatalf("global value only: err=%v out=%q", err, out)
	}
	if got := gitConfig(t, "--get", "core.hooksPath"); got != "./.selftracked/hooks" {
		t.Fatalf("the global value was changed to %q", got)
	}
}

// TestUninstallClassesAFailedConfigReadAsGit: only git exiting 1 with nothing
// on stderr is an unset key; a config read that fails any other way — another
// exit status, or exit 1 with a complaint — is the git refusal, never "unset".
// A wrapper first on PATH fails `git config` and hands every other call to git.
func TestUninstallClassesAFailedConfigReadAsGit(t *testing.T) {
	gitScratch(t)
	gitBin, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	for _, failure := range []string{
		"echo 'fatal: config unreadable' >&2; exit 128",
		"echo 'error: config unreadable' >&2; exit 1",
	} {
		bin := t.TempDir()
		script := "#!/bin/sh\ncase $1 in config) " + failure + " ;; esac\nexec '" + gitBin + "' \"$@\"\n"
		if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		out, err := runUninstall(t, true, false)
		var coded *cli.CodedError
		if !errors.As(err, &coded) || coded.Code != codeGit || coded.Status != refusal {
			t.Fatalf("%s: err=%v out=%q", failure, err, out)
		}
	}
}

// TestUninstallValueForgesNoReportLine: the value is the adopter's; in the
// text report it is bounded and its newline escaped, so the report stays
// three lines with one `present here:` line.
func TestUninstallValueForgesNoReportLine(t *testing.T) {
	gitScratch(t)
	gitConfig(t, "core.hooksPath", "evil\npresent here: nothing of the tracker's")
	out, err := runUninstall(t, true, false)
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if err != nil || len(lines) != 3 || !strings.HasPrefix(lines[0], `core.hooksPath: evil\u{0A}present here`) ||
		!strings.HasPrefix(lines[1], "present here: ") || !strings.HasPrefix(lines[2], "still yours: ") {
		t.Fatalf("err=%v out=%q", err, out)
	}
}

// TestUninstallReadsOnlyARegularSettingsFile: the settings file is read only
// when it is a regular file, and at most settingsReadMax bytes of it — a
// symbolic link is skipped even when its target names the tool, a longer
// file counts by its head, and a name past the bound is not read.
func TestUninstallReadsOnlyARegularSettingsFile(t *testing.T) {
	gitScratch(t)
	if err := os.MkdirAll(".claude", 0o750); err != nil {
		t.Fatal(err)
	}
	settings := filepath.Join(".claude", "settings.json")
	target := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(target, []byte(`{"command":"strk prime"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, settings); err != nil {
		t.Skipf("symbolic links are unavailable here: %v", err)
	}
	const listed = "present here: .claude/settings.json (names strk or selftracked)"
	out, err := runUninstall(t, true, false)
	if err != nil || !strings.Contains(out, "present here: nothing of the tracker's") {
		t.Fatalf("a link to a file naming the tool: err=%v out=%q", err, out)
	}
	pad := strings.Repeat("x", settingsReadMax)
	for body, want := range map[string]string{
		`{"command":"strk prime","pad":"` + pad + `"}`: listed,
		`{"pad":"` + pad + `","command":"strk prime"}`: "present here: nothing of the tracker's",
	} {
		if err := os.Remove(settings); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(settings, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		out, err = runUninstall(t, true, false)
		if err != nil || !strings.Contains(out, want) {
			t.Fatalf("a %d-byte file: want %q, err=%v out=%q", len(body), want, err, out)
		}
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
		stateFile:                                 generatedState,
		filepath.Join(instanceDir, stateFile):     generatedState,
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

// generatedState is a STATE.md body carrying the generated marker on its
// first non-blank line after the title, as the renderer writes it.
const generatedState = "# s\n\n" + statepath.Marker + ".\n"

// TestUninstallListsARootStateFileOnlyWithTheMarker: a root STATE.md without
// the generated marker is the adopter's own file (§9 stage 5) and is not
// listed; a copy of the instance's generated file at the root is.
func TestUninstallListsARootStateFileOnlyWithTheMarker(t *testing.T) {
	gitScratch(t)
	if err := os.MkdirAll(instanceDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(instanceDir, stateFile), []byte(generatedState), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stateFile, []byte("# my own file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	js, err := runUninstall(t, true, true)
	if err != nil || !strings.Contains(js, `"present":[".selftracked/",".selftracked/STATE.md"]`) {
		t.Fatalf("a hand-written root STATE.md: err=%v out=%s", err, js)
	}
	body, err := os.ReadFile(filepath.Join(instanceDir, stateFile))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stateFile, body, 0o600); err != nil {
		t.Fatal(err)
	}
	js, err = runUninstall(t, true, true)
	if err != nil || !strings.Contains(js, `"present":[".selftracked/","STATE.md",".selftracked/STATE.md"]`) {
		t.Fatalf("a generated root STATE.md: err=%v out=%s", err, js)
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
