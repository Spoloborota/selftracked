//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd

package approval

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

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
			_, err := Read(p)
			if !errors.As(err, &rerr) {
				t.Fatalf("Read: err = %v, want *RecordError", err)
			}
			assertRoleNotPath(t, err, p)
			a, err := OpenAppend(p)
			if a != nil {
				_ = a.Close()
			}
			if !errors.As(err, &rerr) {
				t.Fatalf("OpenAppend: err = %v, want *RecordError", err)
			}
			assertRoleNotPath(t, err, p)
		})
	}
	// The symlink's target was never read as approvals.
	raw, err := os.ReadFile(target)
	if err != nil || string(raw) != Digest("$ true")+"\n" {
		t.Fatalf("target changed or unreadable: %q, %v", raw, err)
	}
}

// assertRoleNotPath: a refusal names the record by its role under the git
// common directory and never by the path it examined, which is absolute in
// a linked worktree and would reach the journal through the refusal (§14).
func assertRoleNotPath(t *testing.T, err error, path string) {
	t.Helper()
	msg := err.Error()
	if !strings.Contains(msg, role) || strings.Contains(msg, filepath.Dir(filepath.Dir(path))) {
		t.Fatalf("%q does not name the record by its role alone (examined %s)", msg, path)
	}
}
