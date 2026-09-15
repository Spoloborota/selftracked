//go:build !(darwin || dragonfly || freebsd || linux || netbsd || openbsd)

package telemetry

import (
	"os"
)

// openJournal has no O_NOFOLLOW in the standard library off platforms with
// flock, so it refuses a path that is not a regular file — a symbolic link
// above all — before opening it. A link planted between that check and the
// open is still followed, and a hard link is opened, its link count unread
// here — which is why no caller opens a journal name to truncate it
// (writeJournal renames over the name instead); v0 targets POSIX (§9).
func openJournal(path string, flag int, perm os.FileMode) (*os.File, error) {
	if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
		return nil, errNotRegular
	}

	return os.OpenFile(path, flag, perm) //nolint:gosec,wrapcheck // a journal path; os.OpenFile's own error
}
