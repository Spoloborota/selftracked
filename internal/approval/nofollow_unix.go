//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd

package approval

import "syscall"

// noFollow makes openRecord refuse a symbolic link at the record's own name.
const noFollow = syscall.O_NOFOLLOW
