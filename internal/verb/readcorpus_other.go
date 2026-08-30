//go:build !unix

package verb

import (
	"os"
)

// readCorpusFile has no non-blocking variant off unix: FIFO open semantics are
// a unix concern and syscall.O_NONBLOCK is not portable. The read is
// os.ReadFile taken apart — os.Open plus a read to end, which is what
// os.ReadFile itself does — so that the end can carry the same bounds the unix
// half carries. The error values are the ones os.ReadFile produced, open error
// and read error alike, so no refusal message off unix changes. The read is
// bounded in bytes and in TIME both, at corpusSizeCap and at corpusReadIdle of
// silence (amendment import-gives-up-on-a-source-that-stops), the idle bound
// being a plain read loop rather than a platform facility and therefore no
// less binding here; readCorpusBytes OWNS the descriptor from the handover and
// closes f itself, so no Close is deferred here. The one error return above it
// is an os.Open failure, so there too nothing is open to close.
func readCorpusFile(file string) ([]byte, error) {
	//nolint:gosec // the corpus path is an explicit operator argument
	f, err := os.Open(file)
	if err != nil {
		return nil, err //nolint:wrapcheck // os.ReadFile's own open error, verbatim
	}
	return readCorpusBytes(f)
}
