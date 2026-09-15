package load_test

import (
	"os"
	"runtime"
	"testing"

	"github.com/Spoloborota/selftracked/internal/load"
)

// TestBuildFileMode0600 pins the mode §8.6 claims for the rebuilt database
// (task #329): the temp file Build returns lands at 0600 whatever the
// process umask, because the file CreateTemp made is the one SQLite fills.
// The migration rebuild calls the same Build, so this covers it too.
func TestBuildFileMode0600(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("Unix permission bits are not meaningful on Windows")
	}

	d, err := load.Parse(goodDump(t))
	if err != nil {
		t.Fatal(err)
	}
	path, err := load.Build(t.Context(), t.TempDir(), d)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("built database mode is %#o, want 0600", got)
	}
}
