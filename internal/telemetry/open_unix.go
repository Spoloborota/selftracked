//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd

package telemetry

import (
	"os"
	"syscall"
)

// openJournal is the one open of a journal path. Every journal name is
// predictable, so a link planted under one must never turn a read, a write,
// an append or a lock onto a file outside the journal:
// O_NOFOLLOW refuses a symbolic link at the last component, and what the
// open reached is refused unless it is a regular file with no other name — a
// hard link has more than one, while every file the journal creates, and a
// claim renamed from one, has exactly one. O_NONBLOCK keeps a FIFO planted
// under a journal name from holding the open in open(2), because no verb
// ever waits on the journal (§6.1); the flag is cleared once the file is
// known to be regular. The open error is returned as os.OpenFile produced
// it, so os.IsNotExist still reads it.
func openJournal(path string, flag int, perm os.FileMode) (*os.File, error) {
	flags := flag | syscall.O_NOFOLLOW | syscall.O_NONBLOCK
	f, err := os.OpenFile(path, flags, perm) //nolint:gosec // a journal path, never through a link
	if err != nil {
		return nil, err //nolint:wrapcheck // os.OpenFile's own error, verbatim
	}
	if info, err := f.Stat(); err != nil || !info.Mode().IsRegular() || hardLinked(info) {
		_ = f.Close()

		return nil, errNotRegular
	}
	if err := syscall.SetNonblock(int(f.Fd()), false); err != nil {
		_ = f.Close()

		return nil, err //nolint:wrapcheck // the OS error, verbatim
	}

	return f, nil
}

// hardLinked reports whether an open file has a name besides the one it was
// opened by: a hard link planted under a journal name.
func hardLinked(fi os.FileInfo) bool {
	st, ok := fi.Sys().(*syscall.Stat_t)

	return ok && st.Nlink > 1
}
