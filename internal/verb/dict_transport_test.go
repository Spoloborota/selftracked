package verb

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// The transport table for paths move --with-files (§6.2, amendment
// git-mv-needs-a-tracked-file). moveFiles decides between two transports,
// and before the amendment it decided on inGitRepo alone — so a root whose
// files the index had never heard of reached git mv, which reads the INDEX
// and refuses such a root as an empty source directory. The condition is now
// two conjuncts, and this table is one row per state that distinguishes
// them, including the two the change must NOT touch.
//
// Row 4 (no repository) is not decoration: it is the arm that already
// worked, and a table without it cannot tell a correctly-scoped fix from one
// that routed every move to os.Rename. Row 5 is the other guard: a git mv
// that fails AFTER a truthful precheck stays a git refusal, and the row
// proves the induced failure is what refused it by removing the induced
// failure and re-running the same call.

type transportArm int

const (
	armGitMv transportArm = iota
	armPlainRename
	armGitRefusal
)

const (
	transportOldRoot = "d"
	transportNewRoot = "e"
)

func TestPathsMoveTransport(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T) (dir string, files []string)
		arm   transportArm
	}{
		{"tracked-file-under-the-root", setupTrackedRoot, armGitMv},
		{"untracked-files-only", setupUntrackedRoot, armPlainRename},
		{"gitignored-root-in-a-repository-with-commits", setupIgnoredRoot, armPlainRename},
		{"no-git-repository", setupNoRepository, armPlainRename},
		{"tracked-root-whose-index-is-locked", setupLockedIndex, armGitRefusal},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir, files := tc.setup(t)
			err := moveFiles(context.Background(), transportOldRoot, transportNewRoot)
			switch tc.arm {
			case armGitRefusal:
				requireGitRefusal(t, dir, files, err)
			case armGitMv:
				if err != nil {
					t.Fatalf("a tracked root must move: %v", err)
				}
				requireMoved(t, dir, files)
				requireStagedRename(t, dir, true)
			case armPlainRename:
				if err != nil {
					t.Fatalf("a root with nothing tracked under it must plain-rename: %v", err)
				}
				requireMoved(t, dir, files)
				if _, statErr := os.Stat(filepath.Join(dir, ".git")); statErr == nil {
					requireStagedRename(t, dir, false)
				}
			}
		})
	}
}

// requireGitRefusal asserts the refusal class and then proves the induced
// failure is what caused it: with the lock removed the same call succeeds.
func requireGitRefusal(t *testing.T, dir string, files []string, err error) {
	t.Helper()

	var coded *cli.CodedError
	if !errors.As(err, &coded) || coded.Code != "git" {
		t.Fatalf("a git mv failure after a truthful precheck must stay a git refusal; got %v", err)
	}
	for _, name := range files {
		if _, statErr := os.Stat(filepath.Join(dir, transportOldRoot, name)); statErr != nil {
			t.Fatalf("the refused move must leave the source in place: %v", statErr)
		}
	}
	if _, statErr := os.Stat(filepath.Join(dir, transportNewRoot)); statErr == nil {
		t.Fatal("the refused move left a destination behind")
	}
	if rmErr := os.Remove(filepath.Join(dir, ".git", "index.lock")); rmErr != nil {
		t.Fatal(rmErr)
	}
	if again := moveFiles(context.Background(), transportOldRoot, transportNewRoot); again != nil {
		t.Fatalf("the same call must succeed once the induced failure is gone: %v", again)
	}
	requireMoved(t, dir, files)
	requireStagedRename(t, dir, true)
}

func requireMoved(t *testing.T, dir string, files []string) {
	t.Helper()

	for _, name := range files {
		if _, err := os.Stat(filepath.Join(dir, transportNewRoot, name)); err != nil {
			t.Fatalf("%s did not reach the destination: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, transportOldRoot)); err == nil {
		t.Fatal("the source root is still there after the move")
	}
}

// requireStagedRename reads git status --porcelain and asserts whether the
// index carries a staged rename — the observable that tells the two
// transports apart, the plain rename staging nothing by construction.
func requireStagedRename(t *testing.T, dir string, want bool) {
	t.Helper()

	status := runGit(t, dir, "status", "--porcelain")
	staged := false
	for line := range strings.SplitSeq(status, "\n") {
		if strings.HasPrefix(line, "R") && strings.Contains(line, "->") {
			staged = true
		}
	}
	if staged != want {
		t.Fatalf("staged rename = %v, want %v; git status --porcelain:\n%s", staged, want, status)
	}
}

func setupTrackedRoot(t *testing.T) (string, []string) {
	t.Helper()

	dir := gitRepo(t)
	seedTrackedDir(t, dir, transportOldRoot)
	runGit(t, dir, "commit", "-q", "-m", "base")
	writeUnder(t, dir, "untracked.md")
	return dir, []string{"note.md", "untracked.md"}
}

func setupUntrackedRoot(t *testing.T) (string, []string) {
	t.Helper()

	dir := gitRepo(t)
	writeUnder(t, dir, "untracked.md")
	if out := runGit(t, dir, "ls-files"); out != "" {
		t.Fatalf("the row needs an index that knows nothing; git ls-files printed %q", out)
	}
	return dir, []string{"untracked.md"}
}

func setupIgnoredRoot(t *testing.T) (string, []string) {
	t.Helper()

	dir := gitRepo(t)
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"),
		[]byte(transportOldRoot+"/\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "--", ".gitignore")
	runGit(t, dir, "commit", "-q", "-m", "ignore")
	writeUnder(t, dir, "a.md")
	if out := runGit(t, dir, "ls-files", "--", transportOldRoot); out != "" {
		t.Fatalf("an ignored root must hold nothing tracked; git ls-files printed %q", out)
	}
	return dir, []string{"a.md"}
}

func setupNoRepository(t *testing.T) (string, []string) {
	t.Helper()

	dir := t.TempDir()
	t.Chdir(dir)
	if inGitRepo(context.Background()) {
		t.Skipf("the scratch directory %s is itself inside a git work tree", dir)
	}
	writeUnder(t, dir, "a.md")
	return dir, []string{"a.md"}
}

func setupLockedIndex(t *testing.T) (string, []string) {
	t.Helper()

	dir, files := setupTrackedRoot(t)
	lock, err := os.OpenFile(filepath.Join(dir, ".git", "index.lock"),
		os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := lock.Close(); err != nil {
		t.Fatal(err)
	}
	// The precheck must still answer TRUE here: the row is about a git mv
	// that fails after a truthful precheck, not about one the precheck
	// steered away from.
	if !hasTrackedFiles(context.Background(), transportOldRoot) {
		t.Fatal("the locked-index row needs a root the precheck reports as tracked")
	}
	return dir, files
}

func writeUnder(t *testing.T, dir, name string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Join(dir, transportOldRoot), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, transportOldRoot, name), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestHasTrackedFilesReadsTheIndexAndNotTheDisk pins the two properties the
// predicate rests on: non-empty OUTPUT decides, not the exit code, and any
// error answers false.
func TestHasTrackedFilesReadsTheIndexAndNotTheDisk(t *testing.T) {
	dir := gitRepo(t)
	writeUnder(t, dir, "untracked.md")

	// A real directory full of real files, and an index that has never
	// heard of it: git ls-files exits 0 and prints nothing.
	cmd := exec.CommandContext(t.Context(), "git", "ls-files", "--", transportOldRoot)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil || len(out) != 0 {
		t.Fatalf("git ls-files over an untracked directory must exit 0 and print nothing: %v %q", err, out)
	}
	if hasTrackedFiles(context.Background(), transportOldRoot) {
		t.Fatal("an untracked root must not be reported as tracked")
	}

	runGit(t, dir, "add", "--", transportOldRoot)
	if !hasTrackedFiles(context.Background(), transportOldRoot) {
		t.Fatal("a staged path under the root must be reported as tracked")
	}

	// Outside a work tree git ls-files exits 128, and the answer is false.
	outside := t.TempDir()
	t.Chdir(outside)
	if inGitRepo(context.Background()) {
		t.Skipf("the scratch directory %s is itself inside a git work tree", outside)
	}
	if hasTrackedFiles(context.Background(), ".") {
		t.Fatal("a check that cannot run must not report success")
	}
}
