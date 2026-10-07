//go:build unix

package statepath_test

import (
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/Spoloborota/selftracked/internal/statepath"
)

// TestGeneratedNeverOpensAFIFO: a FIFO and a directory are not generated,
// and the answer comes without opening them — opening a FIFO read-only blocks
// until a writer attaches, so a regression fails here on the deadline rather
// than hanging the run. The file carries `//go:build unix` because mkfifo is
// a unix call.
func TestGeneratedNeverOpensAFIFO(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	fifo := filepath.Join(root, statepath.File)
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Skipf("mkfifo is unavailable here: %v", err)
	}
	for name, path := range map[string]string{"a FIFO": fifo, "a directory": root} {
		done := make(chan bool, 1)
		go func() { done <- statepath.Generated(path) }()
		select {
		case got := <-done:
			if got {
				t.Errorf("%s must not be generated", name)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("Generated did not return within 5 s on %s", name)
		}
	}
}
