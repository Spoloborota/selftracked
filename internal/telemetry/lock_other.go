//go:build !(darwin || dragonfly || freebsd || linux || netbsd || openbsd)

package telemetry

import (
	"os"
)

// tryLockShared has no portable standard-library call off platforms with
// flock, and v0 targets POSIX (§9): every lock reports itself unavailable,
// so the append proceeds without it, which is the residual loss §6.1 states.
func tryLockShared(*os.File) lockResult { return lockUnavailable }

// tryLockExclusive is the same answer for the closer, which then claims and
// merges without the lock.
func tryLockExclusive(*os.File) lockResult { return lockUnavailable }

// nlinkZero cannot read a link count off platforms with flock; the check is
// skipped.
func nlinkZero(os.FileInfo) bool { return false }
