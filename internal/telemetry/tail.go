package telemetry

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// ErrSinceFormat is `tail --since`'s one refusal: the reference is either an
// RFC3339 timestamp or a YYYY-MM-DD date, and a value that is neither names
// no day the reader could open.
var ErrSinceFormat = errors.New("--since takes an RFC3339 timestamp or a YYYY-MM-DD date")

// TailOptions is what `telemetry tail` asks for: a lower day bound, a verb
// filter and how many records to return.
type TailOptions struct {
	Since string
	Verb  string
	Limit int
}

// Tail returns up to Limit raw record lines, oldest first, having read the
// journal from its NEWEST day backwards and stopped as soon as the limit was
// met. §6.2's rule is that the journal is never read whole: a tracker with a
// year of history answers a default `tail` by opening one file.
func Tail(o TailOptions) ([]string, error) {
	since, err := sinceDay(o.Since)
	if err != nil {
		return nil, err
	}
	days, err := dayFiles(since)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, path := range days {
		out = append(out, matchingLines(path, o.Verb, o.Limit-len(out))...)
		if len(out) >= o.Limit {
			break
		}
	}
	// Collected newest-first, printed newest-last: a reader's eye ends on
	// the most recent record, as every `tail` on this machine does.
	slices.Reverse(out)

	return out, nil
}

// sinceDay reduces the reference to the day file it bounds. Both accepted
// spellings reduce to a UTC date because a day file is the unit the bound
// selects; a timestamp finer than a day narrows which FILES are opened, not
// which records inside one are shown.
func sinceDay(ref string) (string, error) {
	if ref == "" {
		return "", nil
	}
	if at, err := time.Parse(time.RFC3339, ref); err == nil {
		return at.UTC().Format(dayLayout), nil
	}
	if _, err := time.Parse(dayLayout, ref); err == nil {
		return ref, nil
	}

	return "", fmt.Errorf("%w: %q", ErrSinceFormat, ref)
}

// dayFiles lists the day files at or after the bound, NEWEST FIRST. The
// names carry their own dates, so the order is the name order reversed and
// no file is opened to establish it.
func dayFiles(since string) ([]string, error) {
	entries, err := os.ReadDir(Dir())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}

		return nil, fmt.Errorf("read the journal directory: %w", err)
	}
	var names []string
	for _, e := range entries {
		day, ok := anyDay(e.Name())
		if !ok || (since != "" && day < since) {
			continue
		}
		names = append(names, e.Name())
	}
	slices.Sort(names)
	slices.Reverse(names)
	paths := make([]string, 0, len(names))
	for _, n := range names {
		paths = append(paths, filepath.Join(Dir(), n))
	}

	return paths, nil
}

// matchingLines reads one day file and returns up to `want` matching lines,
// newest first. A file that cannot be read or decompressed yields none: a
// reader of a journal degrades, it does not refuse.
func matchingLines(path, verb string, want int) []string {
	if want <= 0 {
		return nil
	}
	lines, err := readLines(path)
	if err != nil {
		return nil
	}
	out := make([]string, 0, want)
	for i := len(lines) - 1; i >= 0 && len(out) < want; i-- {
		if verb == "" || verbOf(lines[i]) == verb {
			out = append(out, lines[i])
		}
	}

	return out
}

// readLines returns a day file's records, in file order, blank lines
// dropped. Both storage forms are read through one function so a caller can
// never have to know which one a day is in.
func readLines(path string) ([]string, error) {
	raw, err := readWhole(path)
	if err != nil {
		return nil, err
	}
	var out []string
	for line := range strings.SplitSeq(string(raw), "\n") {
		if strings.TrimSpace(line) != "" {
			out = append(out, line)
		}
	}

	return out, nil
}

func readWhole(path string) ([]byte, error) {
	f, err := os.Open(path) //nolint:gosec // a name this package listed under .selftracked
	if err != nil {
		return nil, fmt.Errorf("open a journal file: %w", err)
	}
	defer func() { _ = f.Close() }()

	var src io.Reader = f
	if strings.HasSuffix(path, gzipSuffix) {
		zr, zerr := gzip.NewReader(f)
		if zerr != nil {
			return nil, fmt.Errorf("read a compressed journal file: %w", zerr)
		}
		defer func() { _ = zr.Close() }()
		src = zr
	}
	b, err := io.ReadAll(src)
	if err != nil {
		return nil, fmt.Errorf("read a journal file: %w", err)
	}

	return b, nil
}

// verbOf reads one record's `cmd.verb` and nothing else — the filter needs
// that field, and decoding the whole record to reach it would put every
// value the journal holds through a parser on a read path.
func verbOf(line string) string {
	var doc struct {
		Cmd struct {
			Verb string `json:"verb"`
		} `json:"cmd"`
	}
	if err := json.Unmarshal([]byte(line), &doc); err != nil {
		return ""
	}

	return doc.Cmd.Verb
}
