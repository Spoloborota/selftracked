//go:build unix

package verb

import (
	"os"
	"syscall"
)

// readCorpusFile opens the corpus without waiting for a writer, then reads it
// whole. The two steps are separate because O_NONBLOCK is wanted for exactly
// one of them: a FIFO with no writer blocks in open(2) forever, while a FIFO
// that HAS a writer must still be read to its end however slowly it is
// filled. Clearing the flag before the read is what buys the second half — a
// descriptor left non-blocking either returns EAGAIN to the caller or, handed
// to the runtime poller, does not wake at all.
//
// Every error below is returned RAW, which is what the wrapcheck directives
// record: os.OpenFile yields the same *os.PathError os.ReadFile does, so the
// caller's not-found refusal keeps its shipped text byte for byte, and any
// wrapping here would reword a message the spec fixes. The read is bounded in
// bytes and in TIME both, at corpusSizeCap and at corpusReadIdle of silence
// (amendment import-gives-up-on-a-source-that-stops), and readCorpusBytes
// OWNS the descriptor from the moment it is handed over: it closes f itself,
// so no Close is deferred here. The two error returns below are not
// symmetric for that reason -- the SetNonblock path has an open f and closes
// it explicitly, while the open path has no descriptor to close.
func readCorpusFile(file string) ([]byte, error) {
	//nolint:gosec // the corpus path is an explicit operator argument
	f, err := os.OpenFile(file, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err //nolint:wrapcheck // os.ReadFile's own open error, verbatim
	}
	if err := syscall.SetNonblock(int(f.Fd()), false); err != nil {
		_ = f.Close()
		return nil, err //nolint:wrapcheck // the refusal quotes the OS error as it is
	}
	return readCorpusBytes(f)
}
