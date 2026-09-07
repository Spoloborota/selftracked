package telemetry

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// instanceDirName is the tracker directory, resolved against the working
	// directory as a BARE RELATIVE PATH — exactly as internal/instance
	// resolves it, so the journal can never describe a different tracker
	// from the one the verb operated on.
	instanceDirName = ".selftracked"
	journalDirName  = "journal"

	// offMarkerName is the persisted switch; pruneStampName holds the date
	// of the last prune, so pruning runs at most once per UTC day and never
	// twice on the pre-commit critical path.
	offMarkerName  = "off"
	pruneStampName = ".pruned"

	// dirMode and fileMode are the tracker's own owner-only posture: the
	// journal must never be readable more widely than the database it
	// describes.
	dirMode  = 0o750
	fileMode = 0o600

	// dayLayout names a file: ONE file per UTC day. Day-named files rather
	// than size-rotated ones because a rename-based rotation races with a
	// concurrent appender and a new name each day cannot.
	dayLayout  = "2006-01-02"
	dataSuffix = ".jsonl"
	gzipSuffix = ".gz"

	// fileCapBytes is the per-file hard cap: past it the writer drops the
	// record for that day rather than appending. A runaway loop must not
	// fill a disk, and dropping is the only response that keeps the
	// fail-open rule (a refusal would change a verb's exit).
	fileCapBytes = 8 << 20

	// retentionDays is how long a day file is kept before a prune removes
	// it.
	retentionDays = 180
)

// Dir is the journal directory as every caller names it: relative, so it
// can be printed to a caller (§14 forbids an absolute path on this surface)
// and resolved against the working directory like the tracker itself.
func Dir() string { return filepath.Join(instanceDirName, journalDirName) }

// write is the whole writer: switches, then storage, then one appended
// line. It returns nothing and swallows everything — its own recover is the
// backstop for a failure no error return could describe, and §6.1 makes
// that swallowing absolute rather than best-effort.
func write(r *Record) {
	defer func() { _ = recover() }()

	if !Enabled() {
		return
	}
	// No tracker here means no journal here: nothing is written and — the
	// half that matters — no directory is created in a stranger's
	// working directory.
	if _, err := os.Stat(instanceDirName); err != nil {
		return
	}
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		return
	}
	now := time.Now().UTC()
	closeFinishedDays(now)
	prune(now)
	path := dayPath(now)
	if oversize(path) {
		return
	}
	appendLine(path, marshal(r))
}

// marshal renders the record as ONE line of JSON through log/slog's own
// handler: the level is the handler's, the seven groups are attributes, and
// the top-level time is rewritten to RFC3339 UTC so every timestamp in the
// journal reads the same way.
func marshal(r *Record) []byte {
	var buf bytes.Buffer
	h := slog.NewJSONHandler(&buf, &slog.HandlerOptions{
		AddSource:   false,
		Level:       slog.LevelInfo,
		ReplaceAttr: utcTime,
	})
	slog.New(h).LogAttrs(context.Background(), r.level(), recordMessage, r.attrs()...)

	return buf.Bytes()
}

// utcTime rewrites slog's own timestamp; the groups below it are already
// spelled the way §6.1 asks.
func utcTime(groups []string, a slog.Attr) slog.Attr {
	if len(groups) == 0 && a.Key == slog.TimeKey {
		return slog.String(slog.TimeKey, a.Value.Time().UTC().Format(time.RFC3339))
	}

	return a
}

func dayPath(at time.Time) string {
	return filepath.Join(Dir(), at.Format(dayLayout)+dataSuffix)
}

// appendLine is the append itself: O_APPEND on a file opened per record and
// never fsynced. A record lost to a crash is a record about an invocation
// that crashed; paying a sync per verb to save it would be the one cost
// §6.1 refuses to put on the caller.
func appendLine(path string, line []byte) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, fileMode) //nolint:gosec // fixed .selftracked path
	if err != nil {
		return
	}
	_, _ = f.Write(line)
	_ = f.Close()
}

// oversize reports whether today's file has reached the hard cap.
func oversize(path string) bool {
	st, err := os.Stat(path)

	return err == nil && st.Size() >= fileCapBytes
}

// closeFinishedDays gzips every day file older than today and removes the
// plain original. A day closes LAZILY, at the next write that observes it:
// the binary runs only when it is invoked, so there is no sweeper to run
// the compression on, and the alternative — compressing on read — would put
// the cost on the surface that must stay cheap.
//
// Every step is best effort. A day that cannot be compressed stays plain
// and is compressed by the next write that can.
func closeFinishedDays(now time.Time) {
	entries, err := os.ReadDir(Dir())
	if err != nil {
		return
	}
	today := now.Format(dayLayout)
	for _, e := range entries {
		day, ok := plainDay(e.Name())
		if !ok || day >= today {
			continue
		}
		gzipDay(filepath.Join(Dir(), e.Name()))
	}
}

// gzipDay writes NAME.jsonl.gz beside NAME.jsonl and removes the original
// only once the compressed file is completely written and closed: a partial
// .gz is removed instead, so a reader never meets a truncated day.
func gzipDay(src string) {
	data, err := os.ReadFile(src) //nolint:gosec // a name this package composed under .selftracked
	if err != nil {
		return
	}
	dst := src + gzipSuffix
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, fileMode) //nolint:gosec // as above
	if err != nil {
		return
	}
	zw := gzip.NewWriter(out)
	_, werr := zw.Write(data)
	zerr := zw.Close()
	cerr := out.Close()
	if werr != nil || zerr != nil || cerr != nil {
		_ = os.Remove(dst)

		return
	}
	_ = os.Remove(src)
}

// prune removes day files past the retention window, at most once per UTC
// day. The stamp is written BEFORE the removals: a prune that fails
// half-way must not re-run on every invocation for the rest of the day,
// because the pre-commit hook runs five verbs per commit and this sits on
// that path.
func prune(now time.Time) {
	stamp := filepath.Join(Dir(), pruneStampName)
	today := now.Format(dayLayout)
	if b, err := os.ReadFile(stamp); err == nil && strings.TrimSpace(string(b)) == today { //nolint:gosec // fixed path
		return
	}
	if err := os.WriteFile(stamp, []byte(today+"\n"), fileMode); err != nil {
		return
	}
	cutoff := now.AddDate(0, 0, -retentionDays).Format(dayLayout)
	entries, err := os.ReadDir(Dir())
	if err != nil {
		return
	}
	for _, e := range entries {
		day, ok := anyDay(e.Name())
		if !ok || day >= cutoff {
			continue
		}
		_ = os.Remove(filepath.Join(Dir(), e.Name()))
	}
}

// plainDay reads the date out of an uncompressed day file's name.
func plainDay(name string) (string, bool) {
	base, ok := strings.CutSuffix(name, dataSuffix)
	if !ok {
		return "", false
	}
	if _, err := time.Parse(dayLayout, base); err != nil {
		return "", false
	}

	return base, true
}

// anyDay reads it out of either form — plain or gzipped.
func anyDay(name string) (string, bool) {
	if day, ok := plainDay(strings.TrimSuffix(name, gzipSuffix)); ok {
		return day, true
	}

	return "", false
}

// Probe answers `telemetry status`'s writable field the only way a broken
// writer can be diagnosed: by attempting the very append a record would
// make, at the moment of asking. A zero-length write to today's file
// exercises the directory permissions, the file permissions and the mount,
// and adds nothing to the journal. A file the probe itself created and left
// empty is removed again, so asking twice leaves no trace.
func Probe() bool {
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		return false
	}
	path := dayPath(time.Now().UTC())
	_, statErr := os.Stat(path)
	created := statErr != nil
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, fileMode) //nolint:gosec // fixed path
	if err != nil {
		return false
	}
	_, werr := f.Write(nil)
	cerr := f.Close()
	if created {
		if st, err := os.Stat(path); err == nil && st.Size() == 0 {
			_ = os.Remove(path)
		}
	}

	return werr == nil && cerr == nil
}

// DataFiles lists the journal's DATA — day files, their gzipped
// predecessors and the prune stamp — as relative paths, name-ordered. The
// off marker is deliberately not one of them: `telemetry clear` deletes
// what the journal recorded, never the switch a caller set (a clear that
// silently re-enabled the writer would be the worst kind of surprise).
func DataFiles() ([]string, error) {
	entries, err := os.ReadDir(Dir())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}

		return nil, fmt.Errorf("read the journal directory: %w", err)
	}
	var out []string
	for _, e := range entries {
		name := e.Name()
		if _, ok := anyDay(name); !ok && name != pruneStampName {
			continue
		}
		out = append(out, filepath.Join(Dir(), name))
	}

	return out, nil
}

// Remove deletes one path DataFiles named. Absence is not an error: a
// concurrent invocation may have pruned it between the listing and here.
func Remove(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove a journal file: %w", err)
	}

	return nil
}
