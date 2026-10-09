package telemetry

import (
	"bufio"
	"bytes"
	"compress/flate"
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

// TailResult is what `telemetry tail` prints: the record lines, and the
// files that held data the reader could not decode. The package itself
// never prints; the verb names each damaged file on stderr (§6.2).
type TailResult struct {
	Lines []string
	// Damaged names each such file as Dir() forms paths: relative.
	Damaged []string
}

// errUndecodable marks a read that salvaged what came before damaged data,
// or skipped a line that is no JSON, as opposed to one that could not open
// the file at all.
var errUndecodable = errors.New("undecodable journal data")

// errPastCap is the damage a member walk meets at archiveCapBytes.
var errPastCap = errors.New("decompresses past the archive cap")

// Tail returns up to Limit raw record lines, oldest first, having read the
// journal from its NEWEST day backwards and stopped as soon as the limit was
// met. §6.2's rule is that the journal is never read whole: a tracker with a
// year of history answers a default `tail` by opening one file.
func Tail(o TailOptions) (TailResult, error) {
	since, err := sinceDay(o.Since)
	if err != nil {
		return TailResult{}, err
	}
	days, err := dayFiles(since)
	if err != nil {
		return TailResult{}, err
	}
	var res TailResult
	for _, path := range days {
		if mergedClaim(path) {
			continue
		}
		lines, damaged := matchingLines(path, o.Verb, o.Limit-len(res.Lines))
		res.Lines = append(res.Lines, lines...)
		if damaged {
			res.Damaged = append(res.Damaged, path)
		}
		if len(res.Lines) >= o.Limit {
			break
		}
	}
	// Collected newest-first, printed newest-last: a reader's eye ends on
	// the most recent record, as every `tail` on this machine does.
	slices.Reverse(res.Lines)

	return res, nil
}

// mergedClaim reports whether path is a claim whose member its day's archive
// already holds whole — what a close killed between its archive rename and
// its claim removal leaves — so the claim's records are read once, from the
// archive. Only a claim the reader reaches pays for the archive walk.
func mergedClaim(path string) bool {
	day, id, ok := claimParts(filepath.Base(path))
	if !ok {
		return false
	}
	f, err := openJournal(filepath.Join(Dir(), day+dataSuffix+gzipSuffix), os.O_RDONLY, 0)
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	found, whole := hasMember(bufio.NewReader(f), id)

	return found && whole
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
// names carry their own dates, so the order is dayOrder's reversed and no
// file is opened to establish it.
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
	slices.SortFunc(names, func(a, b string) int { return strings.Compare(dayOrder(a), dayOrder(b)) })
	slices.Reverse(names)
	paths := make([]string, 0, len(names))
	for _, n := range names {
		paths = append(paths, filepath.Join(Dir(), n))
	}

	return paths, nil
}

// dayOrder is a name's sort key, oldest data first: by day, and within a
// day the archive, then the claims by id, then the plain file still being
// appended to.
func dayOrder(name string) string {
	if day, id, ok := claimParts(name); ok {
		return day + "\x01" + id
	}
	if day, ok := plainDay(name); ok {
		return day + "\x02"
	}
	day, _ := anyDay(name)

	return day + "\x00"
}

// matchingLines reads one day file and returns up to `want` matching lines,
// newest first, and whether the file held data that could not be decoded.
// A file that cannot be read yields none, and a damaged archive yields the
// complete lines before the damage: a reader of a journal degrades, it does
// not refuse.
func matchingLines(path, verb string, want int) ([]string, bool) {
	if want <= 0 {
		return nil, false
	}
	lines, err := readLines(path)
	damaged := errors.Is(err, errUndecodable)
	if err != nil && !damaged {
		return nil, false
	}
	out := make([]string, 0, want)
	for i := len(lines) - 1; i >= 0 && len(out) < want; i-- {
		if verb == "" || verbOf(lines[i]) == verb {
			out = append(out, lines[i])
		}
	}

	return out, damaged
}

// readLines returns a day file's records, in file order, blank lines
// dropped. Both storage forms are read through one function so a caller can
// never have to know which one a day is in. A line that is no JSON — the
// fragment a short write left — is no record: it is skipped and the file
// reported as damaged (task #489). On errUndecodable the lines salvaged are
// returned with it.
func readLines(path string) ([]string, error) {
	raw, err := readWhole(path)
	var out []string
	skipped := false
	for line := range strings.SplitSeq(string(raw), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if !json.Valid([]byte(line)) {
			skipped = true

			continue
		}
		out = append(out, line)
	}
	if err == nil && skipped {
		err = errUndecodable
	}

	return out, err
}

func readWhole(path string) ([]byte, error) {
	f, err := openJournal(path, os.O_RDONLY, 0)
	if err != nil {
		return nil, fmt.Errorf("open a journal file: %w", err)
	}
	defer func() { _ = f.Close() }()

	if !strings.HasSuffix(path, gzipSuffix) {
		b, err := io.ReadAll(f)
		if err != nil {
			return nil, fmt.Errorf("read a journal file: %w", err)
		}

		return b, nil
	}
	var out []byte
	err = eachMember(bufio.NewReader(f), func(_ string, body []byte) bool {
		out = append(out, body...)
		// A member whose last line has no newline must not run into the
		// first line of the next one.
		if len(body) > 0 && body[len(body)-1] != '\n' {
			out = append(out, '\n')
		}

		return true
	})

	return out, err
}

// eachMember walks a gzip file member by member, handing fn each member's
// header name and decompressed bytes until fn returns false. At the first
// member that cannot be fully decoded it hands fn the complete lines decoded
// before the damage — a partial last line is the damage itself — and
// returns errUndecodable. The walk decompresses at most archiveCapBytes, the
// members together, and what lies past it is damage too: a small file that
// inflates without end costs a bounded read. src must not buffer past a
// member's end, which a flate.Reader guarantees.
func eachMember(src flate.Reader, fn func(name string, body []byte) bool) error {
	zr, err := gzip.NewReader(src)
	if err != nil {
		return fmt.Errorf("%w: %w", errUndecodable, err)
	}
	defer func() { _ = zr.Close() }()
	budget := archiveCapBytes
	for {
		zr.Multistream(false)
		body, rerr := io.ReadAll(io.LimitReader(zr, int64(budget)+1))
		if rerr == nil && len(body) > budget {
			body, rerr = body[:budget], errPastCap
		}
		if rerr != nil {
			fn(zr.Name, body[:bytes.LastIndexByte(body, '\n')+1])

			return fmt.Errorf("%w: %w", errUndecodable, rerr)
		}
		budget -= len(body)
		if !fn(zr.Name, body) {
			return nil
		}
		if err := zr.Reset(src); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}

			return fmt.Errorf("%w: %w", errUndecodable, err)
		}
	}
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
