//go:build !unix

package verb

import "os"

// readCorpusFile has no non-blocking variant off unix: FIFO open semantics are
// a unix concern and syscall.O_NONBLOCK is not portable. The platform's plain
// read is what the corpus door has always used and what it keeps, so windows,
// plan9, js and wasip1 behave exactly as they did before the unix half gained
// its non-blocking open.
func readCorpusFile(file string) ([]byte, error) {
	//nolint:gosec,wrapcheck // an explicit operator argument; the error is os.ReadFile's own, verbatim
	return os.ReadFile(file)
}
