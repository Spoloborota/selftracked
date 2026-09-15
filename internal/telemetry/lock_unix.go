//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd

package telemetry

import (
	"errors"
	"os"
	"syscall"
)

// tryLockShared is the appender's half of the handshake: a shared flock on
// the file it opened, never waited for. The lock is released by closing the
// file, or by the kernel when the process dies.
func tryLockShared(f *os.File) lockResult { return tryFlock(f, syscall.LOCK_SH) }

// tryLockExclusive is the closer's half, on the close lock and on a claim.
func tryLockExclusive(f *os.File) lockResult { return tryFlock(f, syscall.LOCK_EX) }

// tryFlock takes the lock with LOCK_NB, so no verb ever waits on the journal.
// Only the errors that mean "no advisory locks here" read as unavailable —
// the caller then proceeds without the lock (§6.1's stated residual loss).
// Every other refusal reads as busy: an error this code does not recognise
// is never a licence to read or write a file another call may hold.
func tryFlock(f *os.File, how int) lockResult {
	err := syscall.Flock(int(f.Fd()), how|syscall.LOCK_NB)
	switch {
	case err == nil:
		return lockHeld
	case errors.Is(err, syscall.ENOTSUP), errors.Is(err, syscall.EOPNOTSUPP),
		errors.Is(err, syscall.ENOLCK), errors.Is(err, syscall.EINVAL):
		return lockUnavailable
	default:
		return lockBusy
	}
}

// nlinkZero reports whether an open file has already been unlinked: a claim
// another close merged and removed after this one opened it.
func nlinkZero(fi os.FileInfo) bool {
	st, ok := fi.Sys().(*syscall.Stat_t)

	return ok && st.Nlink == 0
}
