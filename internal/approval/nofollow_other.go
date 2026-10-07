//go:build !(darwin || dragonfly || freebsd || linux || netbsd || openbsd)

package approval

// noFollow is no flag off these platforms: the standard library has no
// O_NOFOLLOW here. regularOrAbsent's Lstat before every open refuses a link;
// a link planted between that check and the open is still followed, and v0
// targets POSIX (§9).
const noFollow = 0
