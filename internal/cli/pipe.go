package cli

import (
	"errors"
	"io"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

// exitSigpipe is the status a shell reports for a call ended by SIGPIPE, and
// the exit such a call is journalled with.
const exitSigpipe = 128 + int(syscall.SIGPIPE)

// pipeWriter passes a stream's bytes on and calls broken when the stream's
// reader has gone.
type pipeWriter struct {
	w      io.Writer
	broken func()
}

// Write hands b to the stream. On a broken pipe it calls broken, gives
// SIGPIPE its default effect back and writes the rest again, so the Go
// runtime ends the process by the signal exactly as it would without the
// journal. On a platform without the signal the second write only fails
// again, and the call goes on.
func (p pipeWriter) Write(b []byte) (int, error) {
	n, err := p.w.Write(b)
	if errors.Is(err, syscall.EPIPE) {
		p.broken()
		signal.Reset(syscall.SIGPIPE)
		var rest int
		rest, err = p.w.Write(b[n:])
		n += rest
	}

	return n, err //nolint:wrapcheck // the stream's own error, verbatim
}

// onBrokenPipe has record called, at most once, when a write to e's stdout or
// stderr finds its reader gone, and returns the func that undoes the
// arrangement. While SIGPIPE is asked for, the runtime returns EPIPE from
// such a write instead of ending the process; nothing reads the channel. The
// signal is never ignored instead: a child process would inherit that.
func onBrokenPipe(e *Env, record func()) func() {
	stdout, stderr := e.Stdout, e.Stderr
	broken := sync.OnceFunc(record)
	caught := make(chan os.Signal, 1)
	signal.Notify(caught, syscall.SIGPIPE)
	e.Stdout = pipeWriter{w: stdout, broken: broken}
	e.Stderr = pipeWriter{w: stderr, broken: broken}

	return func() {
		signal.Stop(caught)
		e.Stdout, e.Stderr = stdout, stderr
	}
}
