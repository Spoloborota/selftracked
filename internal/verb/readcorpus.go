package verb

import (
	"errors"
	"io"
	"os"
	"time"
)

// errCorpusStalled is the sentinel readCorpus turns into the timeout refusal
// (§6.1, §6.2). It is a plain error and not a cli.CodedError so that the read
// helpers stay free of refusal classes, exactly as the size bound left them.
var errCorpusStalled = errors.New("the corpus source stopped delivering")

// corpusReadChunk is the read granularity. It is io.Copy's own buffer size:
// large enough that a 64 MiB corpus is ~2048 iterations rather than a syscall
// per line, small enough that the idle bound is checked often enough to mean
// what it says. Nothing in the contract depends on the number and no test
// asserts it.
const corpusReadChunk = 32 << 10

// readCorpusBytes reads f whole under two bounds -- corpusSizeCap bytes and
// corpusReadIdle of silence -- and TAKES OWNERSHIP of f. The reading goroutine
// owns the descriptor and closes it when its read finishes, which is why the
// caller must not defer a Close of its own: closing a descriptor another
// goroutine is parked in read(2) on is how a reused fd number ends up under a
// live reader.
//
// The goroutine closes done AFTER that Close, and on every path where the
// reader has finished -- EOF and a read error alike -- this function waits for
// done before returning. So the descriptor is shut before the caller gets its
// bytes, which is the guarantee a synchronous deferred Close gives and this
// loop must not quietly drop. The give-up path is the one that does not wait:
// the reader is parked in read(2) there and will not reach the Close until the
// process exits.
//
// The loop exists because there is no portable read deadline for this door.
// (*os.File).SetReadDeadline returns os.ErrNoDeadline on the descriptor
// readCorpusFile produces -- measured on this platform for a FIFO, a /dev/fd
// pipe and a regular file alike -- because the runtime deliberately keeps
// files it opened out of the poller for these types (see the darwin/BSD branch
// of newFile in the toolchain's own os/file_unix.go, citing
// golang.org/issue/24164). A goroutine and a timer need no such support and
// behave the same everywhere.
//
// Each chunk is COPIED out before it is sent. The buffer must not be shared
// with the caller: after the idle bound fires the caller returns while this
// goroutine may still be inside Read, and a shared buffer would be a data race
// the race detector would find in the one run that mattered least.
func readCorpusBytes(f *os.File) ([]byte, error) {
	type chunk struct {
		b   []byte
		err error
	}
	ch := make(chan chunk, 1)
	done := make(chan struct{})
	go func() {
		// Closed here and only here: on the give-up path this goroutine is
		// parked in Read and the process is on its way out. done closes after
		// it (LIFO defers), so a receive means the fd is shut.
		defer close(done)
		defer func() { _ = f.Close() }()
		limited := io.LimitReader(f, int64(corpusSizeCap)+1)
		buf := make([]byte, corpusReadChunk)
		for {
			n, err := limited.Read(buf)
			c := chunk{err: err}
			if n > 0 {
				c.b = append([]byte(nil), buf[:n]...)
			}
			// Blocks forever once the caller has given up, which is the
			// disclosed leak: it lasts until the process exits, and the
			// refusal above it is the last thing the process does.
			ch <- c
			if err != nil {
				return
			}
		}
	}()

	var out []byte
	idle := time.NewTimer(corpusReadIdle)
	defer idle.Stop()
	for {
		select {
		case c := <-ch:
			out = append(out, c.b...)
			if c.err != nil {
				// The reader has returned, so this cannot block: it waits
				// only for the deferred Close above it.
				<-done
				if errors.Is(c.err, io.EOF) {
					return out, nil
				}
				return nil, c.err
			}
			// Re-armed on every delivery: that is what makes the bound idle
			// rather than total. Go 1.23 made a Timer's channel synchronous,
			// so Reset needs no drain and cannot deliver a stale tick
			// (time.NewTimer's doc; go.mod says 1.25.0).
			idle.Reset(corpusReadIdle)
		case <-idle.C:
			// Partial bytes are dropped on the floor: a corpus is read whole
			// or not at all. done is NOT waited for here -- the reader is
			// parked in read(2), and waiting is the hang.
			return nil, errCorpusStalled
		}
	}
}
