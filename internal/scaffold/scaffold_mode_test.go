package scaffold

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestBuildDatabaseFileMode0600 pins init's database mode (task #329): the
// fresh db.sqlite lands at 0600 whatever the process umask, because
// buildDatabase creates the file itself before SQLite opens it.
func TestBuildDatabaseFileMode0600(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("Unix permission bits are not meaningful on Windows")
	}

	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, instanceDir), dirMode); err != nil {
		t.Fatal(err)
	}
	if err := buildDatabase(t.Context(), root); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(root, instanceDir, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("init's database mode is %#o, want 0600", got)
	}
}
