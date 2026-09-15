//go:build unix

package telemetry

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// TestAFifoAtTheDayFileDoesNotWait: a FIFO planted at today's day-file name
// is not a journal file, and opening it for writing blocks in open(2) until a
// reader attaches, so a record write and a probe refuse it rather than wait on
// it (§6.1: no verb ever waits on the journal). The bound is a hang detector,
// not a timing benchmark. The file carries `//go:build unix` because mkfifo is
// a unix call; the FIFO is unstuck at cleanup, so a failing run leaves no
// writer parked in open(2).
func TestAFifoAtTheDayFileDoesNotWait(t *testing.T) {
	dir := tracker(t)
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, dayPath(pinClock(t)))
	if err := syscall.Mkfifo(path, fileMode); err != nil {
		t.Fatalf("mkfifo %s: %v", path, err)
	}
	t.Cleanup(func() {
		if r, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0); err == nil {
			_ = r.Close()
		}
	})

	returns := func(name string, call func()) {
		t.Helper()

		done := make(chan struct{})
		go func() {
			defer close(done)
			call()
		}()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatalf("%s did not return within 5s with a FIFO at today's day file: "+
				"the open waits for a reader that never attaches", name)
		}
	}
	returns("a record write", func() { sample().Close(0, "", "") })
	returns("Probe", func() { Probe() })
}
