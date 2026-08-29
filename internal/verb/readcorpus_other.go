//go:build !unix

package verb

import (
	"io"
	"os"
)

// readCorpusFile has no non-blocking variant off unix: FIFO open semantics are
// a unix concern and syscall.O_NONBLOCK is not portable. The read is
// os.ReadFile taken apart — os.Open plus a read to end, which is what
// os.ReadFile itself does — so that the end can carry the same
// one-byte-past-corpusSizeCap limit the unix half carries. The error values
// are the ones os.ReadFile produced, open error and read error alike, so no
// refusal message off unix changes.
func readCorpusFile(file string) ([]byte, error) {
	//nolint:gosec // the corpus path is an explicit operator argument
	f, err := os.Open(file)
	if err != nil {
		return nil, err //nolint:wrapcheck // os.ReadFile's own open error, verbatim
	}
	defer func() { _ = f.Close() }()
	limited := io.LimitReader(f, int64(corpusSizeCap)+1)
	return io.ReadAll(limited) //nolint:wrapcheck // os.ReadFile's own read error, verbatim
}
