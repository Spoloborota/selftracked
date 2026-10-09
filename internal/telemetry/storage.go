package telemetry

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Spoloborota/selftracked/internal/instance"
)

const (
	// instanceDirName is the tracker directory, resolved against the working
	// directory as a BARE RELATIVE PATH — exactly as internal/instance
	// resolves it, so the journal can never describe a different tracker
	// from the one the verb operated on.
	instanceDirName = instance.DirName
	journalDirName  = "journal"

	// offMarkerName is the persisted switch; pruneStampName holds the date
	// of the last prune, so pruning runs at most once per UTC day and never
	// twice on the pre-commit critical path.
	offMarkerName  = "off"
	pruneStampName = ".pruned"

	// dropFileName counts the records the writer could not append (§6.1):
	// one line naming the UTC day per dropped record, appended with
	// O_APPEND so concurrent drops never lose a count to a read-modify-write.
	// dropCapBytes bounds it; past the bound drops go uncounted.
	dropFileName = ".dropped"
	dropCapBytes = 1 << 20

	// dirMode and fileMode are the tracker's own owner-only posture: the
	// journal must never be readable more widely than the database it
	// describes. Every journal file is created 0600 whatever the directory's
	// mode, and the mode of a directory that already exists is never changed:
	// a widened directory exposes file names — activity dates — never content.
	dirMode  = 0o750
	fileMode = 0o600

	// dayLayout names a file: ONE file per UTC day. Day-named files mean an
	// append never needs a rotation to find its file, and a close takes a
	// finished day by renaming it to a claim first (closeFinishedDays), so a
	// late append opens a new day file instead of being lost to the close.
	dayLayout  = "2006-01-02"
	dataSuffix = ".jsonl"
	gzipSuffix = ".gz"

	// claimSuffix ends a claimed day file, `<day>.jsonl.<id>.claim`;
	// tmpPrefix starts an archive, or a file writeJournal replaces, being
	// rewritten, `.tmp-<id>`; closeLockName
	// is the lock a close runs under.
	claimSuffix   = ".claim"
	tmpPrefix     = ".tmp-"
	closeLockName = ".close.lock"

	// closeGrace is how long a finished day's plain file must sit unmodified
	// before a close claims it; tmpMaxAge is how old a temporary archive must
	// be before prune sweeps it as the remains of a killed close.
	closeGrace = 2 * time.Second
	tmpMaxAge  = time.Hour

	// appendAttempts bounds the append's lock handshake before it writes
	// without the lock.
	appendAttempts = 3

	// closeLockTries and closeLockPause bound the ONE wait this package
	// takes on the close lock (UnderCloseLock). A close leaves a held lock
	// to a later call because there always is one; a caller that must
	// exclude a close — the owner's `telemetry clear` — has no later call to
	// leave it to, so it waits about a second and then refuses.
	closeLockTries = 20
	closeLockPause = 50 * time.Millisecond

	// fileCapBytes is the per-file hard cap: past it the writer drops the
	// record for that day rather than appending. A runaway loop must not
	// fill a disk, and dropping is the only response that keeps the
	// fail-open rule (a refusal would change a verb's exit).
	fileCapBytes = 8 << 20

	// archiveCapBytes bounds what a reader decompresses from one day's
	// archive, its members together: data past it is read as damage, so an
	// archive that inflates without end costs a bounded read. A day's
	// records come from its day file, which stops taking them at
	// fileCapBytes; the mebibyte above that is room for the lines that raced
	// the cap check.
	archiveCapBytes = fileCapBytes + 1<<20

	// retentionDays is how long a day file is kept before a prune removes
	// it.
	retentionDays = 180
)

// FileCapBytes is the per-file hard cap, exported for tests at the package
// boundary.
const FileCapBytes = fileCapBytes

// CloseLockName is the close lock's base name, exported so a caller deleting
// the journal's files can recognise it and unlink it last.
const CloseLockName = closeLockName

// Dir is the journal directory as every caller names it: relative, so it
// can be printed to a caller (§14 forbids an absolute path on this surface)
// and resolved against the working directory like the tracker itself.
func Dir() string { return filepath.Join(instanceDirName, journalDirName) }

// now is the package's one clock, a variable so a test can pin the day a
// close or a record sees.
var now = time.Now

// claimCounter separates claims one process makes within one nanosecond.
var claimCounter atomic.Uint64

// errNotRegular is openJournal's refusal of a journal path that is not a
// regular file with one name: a link planted under a predictable name above
// all, symbolic or hard.
var errNotRegular = errors.New("not a regular journal file")

// ErrCloseInProgress is what UnderCloseLock returns when another call held
// the close lock for every try: the caller's action is refused, not delayed
// further, and the user is told to retry.
var ErrCloseInProgress = errors.New("a close is in progress; retry")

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
	at := now().UTC()
	closeFinishedDays(at)
	prune(at)
	path := dayPath(at)
	if oversize(path) || !appendLine(path, marshal(r)) {
		countDrop(at)
	}
}

// countDrop appends one line naming the day to the drop file, unless the
// file has reached dropCapBytes. Its own failure is swallowed: a writer that
// cannot append a record often cannot append its count either.
func countDrop(at time.Time) {
	path := filepath.Join(Dir(), dropFileName)
	f, err := openJournal(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, fileMode)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()
	if st, err := f.Stat(); err != nil || st.Size() >= dropCapBytes {
		return
	}
	_, _ = f.WriteString(at.Format(dayLayout) + "\n")
}

// Dropped answers `telemetry status`'s dropped field: the records the
// writer could not append today and since the journal was last cleared. An
// absent or unreadable drop file counts none.
func Dropped() (int, int) {
	b, err := readJournal(filepath.Join(Dir(), dropFileName))
	if err != nil {
		return 0, 0
	}
	day := now().UTC().Format(dayLayout)
	today, total := 0, 0
	for line := range strings.SplitSeq(string(b), "\n") {
		if line == "" {
			continue
		}
		total++
		if line == day {
			today++
		}
	}

	return today, total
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

// readJournal reads one journal file whole, opened through openJournal.
func readJournal(path string) ([]byte, error) {
	f, err := openJournal(path, os.O_RDONLY, 0)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	b, err := io.ReadAll(f)
	if err != nil {
		return nil, fmt.Errorf("read a journal file: %w", err)
	}

	return b, nil
}

// writeJournal replaces one journal file's content: the new content is
// written beside it under tmpPrefix, opened through openJournal, and renamed
// over path. A rename replaces a link's name, never the file the link names,
// so no existing journal name is ever truncated — which matters where
// openJournal cannot read a link count. A write killed before its rename
// leaves a temporary that prune sweeps.
func writeJournal(path string, data []byte) error {
	tmp := filepath.Join(filepath.Dir(path), tmpPrefix+claimID())
	f, err := openJournal(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, fileMode)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		_ = os.Remove(tmp)

		return fmt.Errorf("write a journal file: %w", err)
	}

	return nil
}

// lockResult is what a non-blocking lock attempt found: the lock taken,
// the lock held by another call, or no advisory locks at all here.
type lockResult int

const (
	lockHeld lockResult = iota
	lockBusy
	lockUnavailable
)

// appendLine is the append itself: O_APPEND on a file opened per record and
// never fsynced. A record lost to a crash is a record about an invocation
// that crashed; paying a sync per verb to save it would be the one cost
// §6.1 refuses to put on the caller.
//
// The append meets a close on a shared lock (appendHeld), retried
// appendAttempts times and never waited on. When the retries run out the
// line is written without the lock — the residual loss §6.1 accepts —
// rather than dropped. It reports whether the line was written whole, so
// the writer can count a record it dropped.
func appendLine(path string, line []byte) bool {
	for range appendAttempts {
		f, err := openJournal(path, os.O_RDWR|os.O_APPEND|os.O_CREATE, fileMode)
		if err != nil {
			return false
		}
		if appendHeld(f, path) {
			return writeWhole(f, line)
		}
		_ = f.Close()
	}
	f, err := openJournal(path, os.O_RDWR|os.O_APPEND|os.O_CREATE, fileMode)
	if err != nil {
		return false
	}

	return writeWhole(f, line)
}

// writeWhole writes the line and closes the file, reporting whether the
// whole line was written: a short or failed write is a dropped record. A
// file whose last byte is not a newline holds the fragment an earlier short
// write left (a full disk); the line then starts with a newline of its own,
// so the fragment stays one undecodable line instead of swallowing this
// record.
func writeWhole(f *os.File, line []byte) bool {
	if endsTorn(f) {
		line = append([]byte{'\n'}, line...)
	}
	n, err := f.Write(line)
	_ = f.Close()

	return err == nil && n == len(line)
}

// endsTorn reports whether the open file is non-empty and does not end in a
// newline. pread ignores O_APPEND, so the append descriptor reads its own
// last byte.
func endsTorn(f *os.File) bool {
	st, err := f.Stat()
	if err != nil || st.Size() == 0 {
		return false
	}
	last := make([]byte, 1)
	if _, err := f.ReadAt(last, st.Size()-1); err != nil {
		return false
	}

	return last[0] != '\n'
}

// appendHeld reports whether the opened file may take the line now: the
// shared lock is held and the file is still the one at the day's name, so
// no close has claimed it — or locks are unavailable and there is nothing to
// wait for. A close that claimed the file first makes the check fail, and
// the retry opens the new day file.
func appendHeld(f *os.File, path string) bool {
	switch tryLockShared(f) {
	case lockHeld:
		return stillAt(f, path)
	case lockUnavailable:
		return true
	case lockBusy:
		return false
	}

	return false
}

// stillAt reports whether an open file is still the file named path.
func stillAt(f *os.File, path string) bool {
	opened, err := f.Stat()
	if err != nil {
		return false
	}
	named, err := os.Stat(path)

	return err == nil && os.SameFile(opened, named)
}

// oversize reports whether today's file has reached the hard cap.
func oversize(path string) bool {
	st, err := os.Stat(path)

	return err == nil && st.Size() >= fileCapBytes
}

// closeFinishedDays gzips every day file older than today into its day's
// archive. A day closes LAZILY, at the next write that observes it: the
// binary runs only when it is invoked, so there is no sweeper to run the
// compression on, and the alternative — compressing on read — would put the
// cost on the surface that must stay cheap.
//
// An archived day is never overwritten (§6.1). The day file is first
// CLAIMED by a rename, so an append that starts afterwards creates a new day
// file instead of writing into the one being read, and the claim is merged
// into the archive as one more gzip member. The whole close runs under a
// lock no call waits for: a call that finds it held leaves the close to a
// later call. When nothing needs closing the lock is never touched, which
// keeps the common invocation at one directory read.
//
// Every step is best effort. A claim that cannot be merged stays on disk and
// is merged by the next close that can.
func closeFinishedDays(at time.Time) {
	plains, claims := closeCandidates(at)
	if len(plains) == 0 && len(claims) == 0 {
		return
	}
	lockPath := filepath.Join(Dir(), closeLockName)
	lock, err := openJournal(lockPath, os.O_RDWR|os.O_CREATE, fileMode)
	if err != nil {
		return
	}
	defer func() { _ = lock.Close() }()
	if tryLockExclusive(lock) == lockBusy {
		return
	}
	for _, name := range plains {
		day, _ := plainDay(name)
		claim := day + dataSuffix + "." + claimID() + claimSuffix
		if err := os.Rename(filepath.Join(Dir(), name), filepath.Join(Dir(), claim)); err != nil {
			continue
		}
		claims = append(claims, claim)
	}
	for _, name := range claims {
		mergeClaim(name)
	}
}

// closeCandidates lists what a close has to do: the plain files of finished
// days untouched for closeGrace — a file written a moment ago may still have
// an append arriving across a clock step — and every claim on disk, which is
// what a killed close leaves behind.
func closeCandidates(at time.Time) ([]string, []string) {
	entries, err := os.ReadDir(Dir())
	if err != nil {
		return nil, nil
	}
	today := at.Format(dayLayout)
	var plains, claims []string
	for _, e := range entries {
		name := e.Name()
		if _, _, ok := claimParts(name); ok {
			claims = append(claims, name)

			continue
		}
		day, ok := plainDay(name)
		if !ok || day >= today {
			continue
		}
		if info, err := e.Info(); err != nil || at.Sub(info.ModTime()) < closeGrace {
			continue
		}
		plains = append(plains, name)
	}

	return plains, claims
}

// claimID names one claim: the claim time in nanoseconds as 16 hex digits,
// so ids sort in time order, then the pid and a process-local counter, so
// two claims in one nanosecond still differ.
func claimID() string {
	return fmt.Sprintf("%016x-%d-%d", now().UnixNano(), os.Getpid(), claimCounter.Add(1))
}

// mergeClaim folds one claim into its day's archive and removes it. A claim
// another call holds locked — an append still writing into it — is left for
// a later close, as is one already unlinked by a close that merged it after
// this one opened it.
func mergeClaim(name string) {
	day, id, ok := claimParts(name)
	if !ok {
		return
	}
	path := filepath.Join(Dir(), name)
	f, err := openJournal(path, os.O_RDWR, 0)
	if err != nil {
		return
	}
	data, ok := readClaim(f)
	_ = f.Close()
	if !ok {
		return
	}
	if len(data) == 0 || mergeInto(day, id, data) {
		_ = os.Remove(path)
	}
}

// readClaim reads a claim whole under its exclusive lock, or reports that it
// must be left alone.
func readClaim(f *os.File) ([]byte, bool) {
	if tryLockExclusive(f) == lockBusy {
		return nil, false
	}
	info, err := f.Stat()
	if err != nil || nlinkZero(info) {
		return nil, false
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, false
	}

	return data, true
}

// mergeInto appends a claim to `<day>.jsonl.gz` as a gzip member named by
// the claim id. The archive is rewritten beside itself and renamed over the
// original, so a reader never meets a half-written archive, and a member
// already carrying the id — a close killed after its rename and before its
// removal — is not merged twice. An archive that does not decode whole — torn,
// or inflating past archiveCapBytes — is never rewritten: the claim stays
// beside it, where a reader still finds its records.
func mergeInto(day, id string, data []byte) bool {
	archive := filepath.Join(Dir(), day+dataSuffix+gzipSuffix)
	existing, err := readJournal(archive)
	switch {
	case err == nil:
		found, whole := hasMember(bytes.NewReader(existing), id)
		if !whole {
			return false
		}
		if found {
			return true
		}
	case !os.IsNotExist(err):
		return false
	}
	tmp := filepath.Join(Dir(), tmpPrefix+id)
	if !writeArchive(tmp, existing, id, data) {
		_ = os.Remove(tmp)

		return false
	}
	if err := os.Rename(tmp, archive); err != nil {
		_ = os.Remove(tmp)

		return false
	}

	return true
}

// writeArchive writes the existing archive's bytes verbatim followed by one
// new member holding data, and reports whether every byte reached the file.
func writeArchive(tmp string, existing []byte, id string, data []byte) bool {
	out, err := openJournal(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, fileMode)
	if err != nil {
		return false
	}
	_, werr := out.Write(existing)
	zw := gzip.NewWriter(out)
	zw.Name = id
	_, zwerr := zw.Write(data)
	zerr := zw.Close()
	cerr := out.Close()

	return werr == nil && zwerr == nil && zerr == nil && cerr == nil
}

// hasMember reports whether an archive already holds a member named id, and
// whether the walk decoded every member it read: an archive torn, or
// inflating past archiveCapBytes, answers neither question reliably.
func hasMember(src flate.Reader, id string) (bool, bool) {
	found := false
	err := eachMember(src, func(name string, _ []byte) bool {
		found = name == id

		return !found
	})

	return found, err == nil
}

// prune removes day files past the retention window, at most once per UTC
// day. The stamp is written BEFORE the removals: a prune that fails
// half-way must not re-run on every invocation for the rest of the day,
// because the pre-commit hook runs five verbs per commit and this sits on
// that path. A temporary archive older than tmpMaxAge is swept here too: it
// is what a close killed between writing and renaming it leaves behind.
func prune(at time.Time) {
	stamp := filepath.Join(Dir(), pruneStampName)
	today := at.Format(dayLayout)
	if b, err := readJournal(stamp); err == nil && strings.TrimSpace(string(b)) == today {
		return
	}
	if err := writeJournal(stamp, []byte(today+"\n")); err != nil {
		return
	}
	cutoff := at.AddDate(0, 0, -retentionDays).Format(dayLayout)
	entries, err := os.ReadDir(Dir())
	if err != nil {
		return
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), tmpPrefix) {
			sweepTmp(e, at)

			continue
		}
		day, ok := anyDay(e.Name())
		if !ok || day >= cutoff {
			continue
		}
		_ = os.Remove(filepath.Join(Dir(), e.Name()))
	}
}

// sweepTmp removes a temporary archive named tmpPrefix once it is older than
// tmpMaxAge: it is what a close killed between writing and renaming it leaves
// behind.
func sweepTmp(e os.DirEntry, at time.Time) {
	if info, err := e.Info(); err == nil && at.Sub(info.ModTime()) > tmpMaxAge {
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

// anyDay reads it out of every form that holds a day's records — plain,
// gzipped or claimed — so a claim is aged, listed and read as day data.
func anyDay(name string) (string, bool) {
	if day, ok := plainDay(strings.TrimSuffix(name, gzipSuffix)); ok {
		return day, true
	}
	if day, _, ok := claimParts(name); ok {
		return day, true
	}

	return "", false
}

// claimParts reads a claim's name, `<day>.jsonl.<id>.claim`, into its day
// and its id.
func claimParts(name string) (string, string, bool) {
	rest, ok := strings.CutSuffix(name, claimSuffix)
	if !ok {
		return "", "", false
	}
	day, id, ok := strings.Cut(rest, dataSuffix+".")
	if !ok || id == "" {
		return "", "", false
	}
	if _, err := time.Parse(dayLayout, day); err != nil {
		return "", "", false
	}

	return day, id, true
}

// Probe answers `telemetry status`'s writable field the only way a broken
// writer can be diagnosed: by attempting the very append a record would
// make, at the moment of asking. A zero-length write to today's file
// exercises the directory permissions, the file permissions and the mount,
// and adds nothing to the journal. A file the probe itself created and left
// empty is removed again, so asking twice leaves no trace. Under an off
// switch the directory is never created: an absent one reads as not
// writable (§6.2).
func Probe() bool {
	if Enabled() {
		if err := os.MkdirAll(Dir(), dirMode); err != nil {
			return false
		}
	} else if _, err := os.Stat(Dir()); err != nil {
		return false
	}
	path := dayPath(now().UTC())
	_, statErr := os.Stat(path)
	created := statErr != nil
	f, err := openJournal(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, fileMode)
	if err != nil {
		return false
	}
	_, werr := f.Write(nil)
	// removeProbeFile closes the descriptor itself — it may have to unlink the
	// file on a platform that refuses that while the file is open — so on the
	// created path whether that Close succeeded comes back from there.
	var closed bool
	if created {
		closed = removeProbeFile(f, path)
	} else {
		closed = f.Close() == nil
	}

	return werr == nil && closed
}

// removeProbeFile unlinks the file the probe itself created — and only while
// the probe holds that file EXCLUSIVELY, on the descriptor it wrote through.
// That closes the window for an append taking the handshake: such an append
// fails it (appendHeld) or fails its re-check that the file is still the one
// at the day's name (stillAt), and opens a fresh day file instead of writing
// into an inode this call unlinked. The window is narrowed, not closed, for
// the append that ran out of retries: it writes without the lock and without
// stillAt, so one of its lines can still be lost if the probe unlinks the file
// in that instant — the residual this cleanup keeps. A lock another call
// holds means an append is writing right now: the probe then leaves the file
// alone, because an empty — or no longer empty — day file costs nothing and
// a lost record costs a record. Where advisory locks are unavailable the
// descriptor is closed first, because a platform without advisory locks may
// also refuse to unlink an open file, and the size is then read by name.
// Otherwise the size is read from the descriptor, never from the name, so a
// file that took a record after the probe opened it is never removed for
// another file's emptiness. The descriptor is closed in every path and
// whether that Close succeeded is returned, because it is the probe's
// verdict too.
func removeProbeFile(f *os.File, path string) bool {
	switch tryLockExclusive(f) {
	case lockBusy:
		return f.Close() == nil
	case lockUnavailable:
		closed := f.Close() == nil
		if st, err := os.Stat(path); err == nil && st.Size() == 0 {
			_ = os.Remove(path)
		}

		return closed
	case lockHeld:
		if st, err := f.Stat(); err == nil && st.Size() == 0 {
			_ = os.Remove(path)
		}
	}

	return f.Close() == nil
}

// Capped answers `telemetry status`'s capped field: today's day file has
// reached the per-file cap, so every record written now is dropped. One
// stat, and the same test the writer itself applies.
func Capped() bool { return oversize(dayPath(now().UTC())) }

// UnderCloseLock runs fn while the journal's close lock is held, so no close
// can run beside it. `telemetry clear` is what needs that: a close that
// renames a listed day file into a claim between the listing and the delete
// leaves that claim on disk, and the next close merges it into a fresh
// archive — records the owner deleted would reappear.
//
// Unlike a close, which leaves a held lock to a later call, this one waits:
// closeLockTries attempts closeLockPause apart, and then refuses rather than
// deleting beside a close. An absent journal directory has no lock to take
// and nothing can be running against it, so fn simply runs; so it does where
// advisory locks are unavailable — the same platform residual §6.1 accepts
// for the close.
//
// The lock file is unlinked once fn returns, never before: the descriptor
// stays valid after an unlink, but the lock excludes no one from that moment
// on, since a close starting afterwards creates a new file under the same
// name and takes its own lock. Unlinking it at all is right because the file
// is this call's own artefact when the directory held none, and a close
// recreates it at need — so fn must neither delete nor report it.
func UnderCloseLock(fn func() error) error {
	if _, err := os.Stat(Dir()); err != nil {
		return fn()
	}
	lockPath := filepath.Join(Dir(), closeLockName)
	lock, err := openJournal(lockPath, os.O_RDWR|os.O_CREATE, fileMode)
	if err != nil {
		return fn()
	}
	defer func() { _ = lock.Close() }()
	for try := range closeLockTries {
		if tryLockExclusive(lock) != lockBusy {
			err := fn()
			_ = os.Remove(lockPath)

			return err
		}
		if try < closeLockTries-1 {
			time.Sleep(closeLockPause)
		}
	}

	return ErrCloseInProgress
}

// DataFiles lists the journal's DATA — day files, their gzipped
// predecessors, the claims, temporaries and close lock a close leaves
// behind, the prune stamp and the drop file — as relative paths,
// name-ordered. The off marker is deliberately not among them: `telemetry
// clear` deletes what the journal recorded, never a switch a caller set (a clear
// that silently re-enabled the writer would be the worst kind of surprise).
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
		_, ok := anyDay(name)
		if !ok && name != pruneStampName && name != closeLockName && name != dropFileName &&
			!strings.HasPrefix(name, tmpPrefix) {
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
