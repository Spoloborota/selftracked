//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd

package telemetry

import (
	"os"
	"syscall"
)

// openJournal is the one open of a journal path. Every journal name is
// predictable, so a symbolic link planted under one must never turn a read,
// an append, a lock or a truncation onto a file outside the journal:
// O_NOFOLLOW refuses a link at the last component, and what the open reached
// is refused unless it is a regular file. The open error is returned as
// os.OpenFile produced it, so os.IsNotExist still reads it.
func openJournal(path string, flag int, perm os.FileMode) (*os.File, error) {
	f, err := os.OpenFile(path, flag|syscall.O_NOFOLLOW, perm) //nolint:gosec // a journal path, never through a link
	if err != nil {
		return nil, err //nolint:wrapcheck // os.OpenFile's own error, verbatim
	}
	if info, err := f.Stat(); err != nil || !info.Mode().IsRegular() {
		_ = f.Close()

		return nil, errNotRegular
	}

	return f, nil
}
