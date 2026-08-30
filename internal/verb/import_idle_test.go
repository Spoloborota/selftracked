package verb

import (
	"bytes"
	"errors"
	"os"
	"testing"
	"time"
)

// The amendment `import-gives-up-on-a-source-that-stops`. `readCorpusFile`
// bounded the corpus read in bytes and in nothing else, so a source that was
// open and not delivering — a FIFO whose writer attaches and never writes, a
// `<(…)` generator that emits a partial table and then sleeps — held the verb
// inside io.ReadAll forever. The read is now bounded in time as well, at
// corpusReadIdle of no delivery, and readCorpusBytes returns errCorpusStalled
// which readCorpus turns into the `timeout` refusal.
//
// The file carries NO build tag: the loop is a goroutine and a timer, not a
// syscall, a flag or a poller behaviour, so it is exercised wherever the suite
// runs. That is the property the amendment claims and this file is where it is
// pinned.
//
// Every leg lowers corpusReadIdle for its duration, so no test waits the
// shipped 30 s to prove a refusal. That is why none of them is parallel: the
// bound is package-level state.

// testCorpusReadIdle is the lowered bound. It is 1 s and not the ~200 ms the
// legs strictly need, on TC-IMP-84's own stated principle: a row like this is
// a hang detector, not a timing benchmark, and a tight bound goes red on a
// loaded runner for reasons that have nothing to do with the door — doubly so
// under -race, which stretches every gap it schedules.
const testCorpusReadIdle = 1 * time.Second

// testCorpusGuard is the outer test-side bound. A leg that reaches it has
// hung, which is the defect itself and not a slow refusal.
const testCorpusGuard = 5 * time.Second

// lowerCorpusReadIdle lowers corpusReadIdle to testCorpusReadIdle for the
// test's duration and restores it afterwards, whatever the test does —
// lowerCorpusCap's pattern for the other package-level bound of the same door.
// It takes no duration: every leg wants the same lowered bound, and a
// parameter that only ever receives one constant is one `unparam` refuses and
// a reader has to check.
func lowerCorpusReadIdle(t *testing.T) {
	t.Helper()

	prev := corpusReadIdle
	corpusReadIdle = testCorpusReadIdle
	t.Cleanup(func() { corpusReadIdle = prev })
}

// idlePipe returns an os.Pipe whose write end the test controls. Both ends are
// closed at cleanup: a leg that strands a reader in read(2) needs the write
// end closed for that goroutine to see EOF and exit before the test binary
// does, since here — unlike after a verb-body refusal — the process does not
// exit.
func idlePipe(t *testing.T) (*os.File, *os.File) {
	t.Helper()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	t.Cleanup(func() { _ = r.Close() })
	t.Cleanup(func() { _ = w.Close() })
	return r, w
}

// readCorpusBytesWithin runs readCorpusBytes under a test-side guard, so a
// leg whose bound never fires fails with a message rather than hanging the
// package run to its own timeout.
func readCorpusBytesWithin(t *testing.T, f *os.File) ([]byte, error) {
	t.Helper()

	type result struct {
		data []byte
		err  error
	}
	done := make(chan result, 1)
	go func() {
		data, err := readCorpusBytes(f)
		done <- result{data: data, err: err}
	}()
	select {
	case r := <-done:
		return r.data, r.err
	case <-time.After(testCorpusGuard):
		t.Fatalf("readCorpusBytes did not return within %s: the idle bound of %s "+
			"never fired, so a source that stopped delivering still blocks the read",
			testCorpusGuard, corpusReadIdle)
		return nil, nil
	}
}

// TC-IMP-113. The idle bound at the helper, in both directions. A source that
// stops delivering ends the read with errCorpusStalled and no bytes; a source
// that keeps delivering, however slowly, is read to its end. The fourth leg
// pins the ordering between the two bounds of this door: a source that reaches
// the byte bound has by definition not been idle, so the read returns at the
// limit and readCorpus's existing `too-large` branch answers it.
func TestImportCorpusReadIdleBound(t *testing.T) {
	const marker = "ZZ-corpus-content-marker-ZZ"

	t.Run("a writer that never writes gives up at the bound", func(t *testing.T) {
		lowerCorpusReadIdle(t)
		r, _ := idlePipe(t)

		start := time.Now()
		data, err := readCorpusBytesWithin(t, r)
		if !errors.Is(err, errCorpusStalled) {
			t.Fatalf("err = %v, want errCorpusStalled: a source that delivers nothing "+
				"must end the read at the idle bound", err)
		}
		if len(data) != 0 {
			t.Fatalf("len(data) = %d, want 0: the give-up path returns no bytes", len(data))
		}
		if elapsed := time.Since(start); elapsed < corpusReadIdle {
			t.Fatalf("returned after %s, before the %s bound could have fired",
				elapsed, corpusReadIdle)
		}
	})

	t.Run("every delivery re-arms the bound", func(t *testing.T) {
		lowerCorpusReadIdle(t)
		r, w := idlePipe(t)

		// Six gaps of 200 ms under a 1 s bound is a 5x margin per gap, and
		// that ratio is what this leg is built on: it pins that the timer is
		// re-armed on EVERY delivery, so any number of gaps inside the bound
		// is absorbed and the read finishes. The ~1.2 s of total elapsed time
		// sits above the same 1 s, so a TOTAL budget would refuse this leg
		// while the idle bound admits it — which is what lets the leg
		// discriminate idle from total.
		const chunks = 6
		const gap = 200 * time.Millisecond
		want := bytes.Repeat([]byte("slow-but-alive\n"), chunks)
		go func() {
			for range chunks {
				time.Sleep(gap)
				_, _ = w.WriteString("slow-but-alive\n")
			}
			_ = w.Close()
		}()

		data, err := readCorpusBytesWithin(t, r)
		if err != nil {
			t.Fatalf("a source that keeps delivering must be read to its end however "+
				"slowly it is filled: %v", err)
		}
		if !bytes.Equal(data, want) {
			t.Fatalf("data = %q, want %q", data, want)
		}
	})

	t.Run("a partial corpus is discarded", func(t *testing.T) {
		lowerCorpusReadIdle(t)
		r, w := idlePipe(t)

		if _, err := w.WriteString(marker + "\n| id | title |\n"); err != nil {
			t.Fatalf("write the partial corpus: %v", err)
		}

		data, err := readCorpusBytesWithin(t, r)
		if !errors.Is(err, errCorpusStalled) {
			t.Fatalf("err = %v, want errCorpusStalled: a source that delivers part of a "+
				"corpus and then stops must end the read at the idle bound", err)
		}
		if len(data) != 0 {
			t.Fatalf("the bytes already received must be discarded — a corpus is read "+
				"whole or not at all — got %d byte(s): %q", len(data), data)
		}
	})

	t.Run("the byte bound is reached, not the idle one", func(t *testing.T) {
		lowerCorpusReadIdle(t)
		lowerCorpusCap(t, testCorpusCap)
		r, w := idlePipe(t)

		// Delivered and then NOT closed: the writer stalls exactly as leg
		// three's does, and the read still returns — the limit reader has its
		// quota and reports EOF synchronously on the delivery that fills it.
		body := bytes.Repeat([]byte("z"), corpusSizeCap+1)
		go func() { _, _ = w.Write(body) }()

		data, err := readCorpusBytesWithin(t, r)
		if err != nil {
			t.Fatalf("a source that reaches the byte bound has not been idle, so the "+
				"read must return at the limit: %v", err)
		}
		if len(data) != corpusSizeCap+1 {
			t.Fatalf("len(data) = %d, want %d: the over-bound case belongs to readCorpus's "+
				"too-large branch, not to the idle bound", len(data), corpusSizeCap+1)
		}
	})
}
