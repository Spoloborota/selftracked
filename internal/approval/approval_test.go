package approval

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
)

// gitInit makes dir a repository with one commit, so a linked worktree can be
// added to it. The identity is passed per call: the test must not depend on,
// or write to, the machine's git configuration.
func gitInit(t *testing.T, dir string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	for _, args := range [][]string{
		{"init", "-q"},
		{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "root"},
	} {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
}

// TestLocateIsSharedByTheWorktreesOfOneClone: the record lives in the git
// COMMON directory, so a linked worktree resolves the same path as the main
// checkout, and a second clone resolves a different one (§6.2).
func TestLocateIsSharedByTheWorktreesOfOneClone(t *testing.T) {
	t.Parallel()
	main := t.TempDir()
	gitInit(t, main)
	wt := filepath.Join(t.TempDir(), "wt")
	cmd := exec.Command("git", "-C", main, "worktree", "add", "-q", "--detach", wt)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git worktree add: %v\n%s", err, out)
	}
	fromMain, err := Locate(t.Context(), main)
	if err != nil {
		t.Fatal(err)
	}
	fromWT, err := Locate(t.Context(), wt)
	if err != nil {
		t.Fatal(err)
	}
	// Compared as real paths: git prints the main checkout's directory
	// relative and a worktree's absolute, and a temp dir may itself sit
	// behind a symlink (macOS's /var). One file is the claim.
	if canonical(t, fromMain) != canonical(t, fromWT) {
		t.Fatalf("main %q and worktree %q resolve different records", fromMain, fromWT)
	}
	wantSuffix := filepath.Join(".git", Dir, File)
	if filepath.Base(filepath.Dir(filepath.Dir(fromMain))) != ".git" || filepath.Base(fromMain) != File {
		t.Fatalf("record %q does not end in %q", fromMain, wantSuffix)
	}
	other := t.TempDir()
	gitInit(t, other)
	fromOther, err := Locate(t.Context(), other)
	if err != nil {
		t.Fatal(err)
	}
	if fromOther == fromMain {
		t.Fatalf("two clones resolve one record %q", fromMain)
	}
}

// canonical resolves every symlink in path's existing directory and keeps
// the record's own (not yet existing) file name.
func canonical(t *testing.T, path string) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(filepath.Dir(filepath.Dir(path)))
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, filepath.Base(filepath.Dir(path)), filepath.Base(path))
}

// TestLocateOutsideARepositoryIsAGitError: git ran and refused, and the
// error carries the *exec.ExitError the verbs class as a refusal.
func TestLocateOutsideARepositoryIsAGitError(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	dir := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	_, err := Locate(t.Context(), dir)
	var gerr *GitError
	if !errors.As(err, &gerr) {
		t.Fatalf("err = %v, want *GitError", err)
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("err = %v does not carry the exit error of a git that ran", err)
	}
}

// TestReadAndAppend: absent reads as empty, an append is one line, a repeat
// read sees it, and the modes are narrowed.
func TestReadAndAppend(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "common", Dir, File)
	if err := os.MkdirAll(filepath.Dir(filepath.Dir(path)), 0o750); err != nil {
		t.Fatal(err)
	}
	set, err := Read(path)
	if err != nil || len(set) != 0 {
		t.Fatalf("absent record: set %v, err %v", set, err)
	}
	a, err := OpenAppend(path)
	if err != nil {
		t.Fatal(err)
	}
	d := Digest("$ true")
	if err := a.Append(d); err != nil {
		t.Fatal(err)
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	set, err = Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if !set[d] || len(set) != 1 {
		t.Fatalf("set = %v, want exactly %q", set, d)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != d+"\n" {
		t.Fatalf("record holds %q, want one line %q", raw, d)
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != fileMode {
		t.Fatalf("record mode %v, want %v", st.Mode().Perm(), fileMode)
	}
	dst, err := os.Stat(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if dst.Mode().Perm() != dirMode {
		t.Fatalf("directory mode %v, want %v", dst.Mode().Perm(), dirMode)
	}
}

// TestDigestIsTheSHA256OfTheBytes pins the key: a known vector, and a
// text that differs by one trailing space has another key.
func TestDigestIsTheSHA256OfTheBytes(t *testing.T) {
	t.Parallel()
	const want = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	if got := Digest(""); got != want {
		t.Fatalf("Digest(\"\") = %s, want %s", got, want)
	}
	if Digest("$ true") == Digest("$ true ") {
		t.Fatal("a trailing space must change the key")
	}
}

// TestNotARegularFileIsARecordError: a symlink at the record or at its
// directory, and a FIFO at the record, are refused on read and on append,
// and nothing is followed.
func TestNotARegularFileIsARecordError(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	target := filepath.Join(base, "target")
	if err := os.WriteFile(target, []byte(Digest("$ true")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := map[string]func(t *testing.T) string{
		"symlink at the record": func(t *testing.T) string {
			t.Helper()
			dir := filepath.Join(t.TempDir(), Dir)
			if err := os.Mkdir(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			p := filepath.Join(dir, File)
			if err := os.Symlink(target, p); err != nil {
				t.Fatal(err)
			}
			return p
		},
		"symlink at the directory": func(t *testing.T) string {
			t.Helper()
			common := t.TempDir()
			if err := os.Symlink(base, filepath.Join(common, Dir)); err != nil {
				t.Fatal(err)
			}
			return filepath.Join(common, Dir, File)
		},
		"fifo at the record": func(t *testing.T) string {
			t.Helper()
			dir := filepath.Join(t.TempDir(), Dir)
			if err := os.Mkdir(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			p := filepath.Join(dir, File)
			if err := syscall.Mkfifo(p, 0o600); err != nil {
				t.Fatal(err)
			}
			return p
		},
	}
	for name, mk := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := mk(t)
			var rerr *RecordError
			if _, err := Read(p); !errors.As(err, &rerr) {
				t.Fatalf("Read: err = %v, want *RecordError", err)
			}
			a, err := OpenAppend(p)
			if a != nil {
				_ = a.Close()
			}
			if !errors.As(err, &rerr) {
				t.Fatalf("OpenAppend: err = %v, want *RecordError", err)
			}
		})
	}
	// The symlink's target was never read as approvals.
	raw, err := os.ReadFile(target)
	if err != nil || string(raw) != Digest("$ true")+"\n" {
		t.Fatalf("target changed or unreadable: %q, %v", raw, err)
	}
}
