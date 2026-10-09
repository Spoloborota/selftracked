// Package approval keeps the per-machine approval record of runnable
// criteria (spec §6.2, amendment `runnable-criteria-run-only-when-approved-here`).
//
// A `$ `-prefixed criterion travels in the committed dump, so a hostile
// commit can plant a command that every clone would run at its next
// `criteria check` or `epic close`. The record is this machine's answer: a
// runnable criterion executes here only after this machine approved its
// exact text. The record is the plain-text file `selftracked/approved-criteria`
// under the repository's GIT COMMON DIRECTORY — outside every checkout,
// shared by the worktrees of one clone, absent from every other clone, never
// tracked and never in the dump. One line per approval: the lowercase hex
// SHA-256 of the criterion's text bytes. Append-only; no verb revokes.
//
// The package resolves, reads and appends. It classifies its own failures
// into two typed errors the verbs map to §6.1's classes: git that could
// not run or refused (*GitError), and a record that cannot be used as the
// verb needs it (*RecordError). Policy — who approves what, when the record
// is consulted — is the verbs' and the specification's.
package approval

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// errNoDirectory is git answering with an empty line, which no repository does.
var errNoDirectory = errors.New("printed no directory")

const (
	// Dir is the record's directory under the git common directory.
	Dir = "selftracked"
	// File is the record's file name inside Dir.
	File = "approved-criteria"

	// role is how every message names the record: by its place under the
	// git common directory, never by the resolved path, which is absolute
	// in a linked worktree or a submodule and would reach the journal
	// through the refusal that carries it (§14).
	role = Dir + "/" + File + " under the git common directory"

	dirMode  fs.FileMode = 0o700
	fileMode fs.FileMode = 0o600
)

// Digest is the record's key for one criterion text: the lowercase hex
// SHA-256 of its bytes. Keyed by text, not by row — one approval covers the
// same text wherever it stands, and an edited text asks again.
func Digest(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// GitError is a `git rev-parse --git-common-dir` that did not answer. Err is
// an *exec.ExitError when git RAN and refused (not a repository); anything
// else means git never ran — absent from PATH or not executable.
type GitError struct {
	Args []string
	Err  error
}

func (e *GitError) Error() string {
	return fmt.Sprintf("git %s: %v", strings.Join(e.Args, " "), e.Err)
}

func (e *GitError) Unwrap() error { return e.Err }

// RecordError names why the record cannot be used: a link, a FIFO or
// anything not a regular file at the record or its directory, or an open
// that failed. Path is what was examined; Cause is the sentence a refusal
// carries, which names the record by its role and never carries Path.
type RecordError struct {
	Path  string
	Cause string
}

func (e *RecordError) Error() string { return e.Cause }

// Locate resolves the record's path for the repository that holds root
// (the repository root, normally the working directory): the git common
// directory, made absolute against root when git prints it relative, plus
// Dir and File.
func Locate(ctx context.Context, root string) (string, error) {
	args := []string{"-C", root, "rev-parse", "--git-common-dir"}
	out, err := exec.CommandContext(ctx, "git", args...).Output() //nolint:gosec // fixed argv, no shell
	if err != nil {
		return "", &GitError{Args: args, Err: err}
	}
	common := strings.TrimSpace(string(out))
	if common == "" {
		return "", &GitError{Args: args, Err: errNoDirectory}
	}
	if !filepath.IsAbs(common) {
		common = filepath.Join(root, common)
	}
	return filepath.Join(common, Dir, File), nil
}

// Read returns the set of approved digests. A directory or file not yet
// present reads as the empty set; a read never creates — that is the append
// side's act — but, like every open of the record, narrows the modes where
// the filesystem lets it.
func Read(path string) (map[string]bool, error) {
	dir := filepath.Dir(path)
	present, err := regularOrAbsent(dir, true)
	if err != nil || !present {
		return map[string]bool{}, err
	}
	_ = os.Chmod(dir, dirMode) // best effort: "where the filesystem can"
	present, err = regularOrAbsent(path, false)
	if err != nil || !present {
		return map[string]bool{}, err
	}
	f, err := openRecord(path, os.O_RDONLY)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	_ = f.Chmod(fileMode) // best effort, as above
	set := map[string]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if line := strings.TrimSpace(sc.Text()); line != "" {
			set[line] = true
		}
	}
	if err := sc.Err(); err != nil {
		return nil, recordErr(path, "the approval record %s cannot be read: %v", role, bare(err))
	}
	return set, nil
}

// Appender is the record opened for append — opened BEFORE the tracker
// write it belongs to, so a record that cannot be used refuses the write
// rather than leaving a stored row unapproved.
type Appender struct {
	path string
	f    *os.File
}

// OpenAppend opens the record for append — and for reading, so Append can
// see its last byte — creating the directory and the file on first use and
// narrowing their modes where the filesystem can.
func OpenAppend(path string) (*Appender, error) {
	dir := filepath.Dir(path)
	present, err := regularOrAbsent(dir, true)
	if err != nil {
		return nil, err
	}
	if !present {
		if err := os.Mkdir(dir, dirMode); err != nil {
			return nil, recordErr(dir, "the directory of the approval record %s cannot be created: %v", role, bare(err))
		}
	}
	_ = os.Chmod(dir, dirMode) // best effort: "where the filesystem can"
	if _, err := regularOrAbsent(path, false); err != nil {
		return nil, err
	}
	f, err := openRecord(path, os.O_RDWR|os.O_APPEND|os.O_CREATE)
	if err != nil {
		return nil, err
	}
	_ = f.Chmod(fileMode) // best effort, as above
	return &Appender{path: path, f: f}, nil
}

// Append writes one approval line. The write is one O_APPEND call, whole on
// a local filesystem and not guaranteed so on a network one (a residual
// §6.2 states). A record whose last byte is not a newline — a hand edit, the
// one way an approval is revoked, can drop the final one — gets that newline
// in the same write, so the digest before it and this one stay two lines a
// read matches.
func (a *Appender) Append(digest string) error {
	line := digest + "\n"
	midLine, err := a.endsMidLine()
	if err != nil {
		return err
	}
	if midLine {
		line = "\n" + line
	}
	if _, err := a.f.WriteString(line); err != nil {
		return recordErr(a.path, appendFailed, role, bare(err))
	}
	return nil
}

// Close releases the handle.
func (a *Appender) Close() error {
	if err := a.f.Close(); err != nil {
		return recordErr(a.path, "the approval record %s cannot be closed: %v", role, bare(err))
	}
	return nil
}

// appendFailed is the cause of every failure of an append, the read of the
// record's last byte included.
const appendFailed = "the approval record %s cannot be appended to: %v"

// endsMidLine reports whether the record's last byte is something other
// than a newline; an empty record ends no line.
func (a *Appender) endsMidLine() (bool, error) {
	st, err := a.f.Stat()
	if err != nil {
		return false, recordErr(a.path, appendFailed, role, bare(err))
	}
	if st.Size() == 0 {
		return false, nil
	}
	var last [1]byte
	if _, err := a.f.ReadAt(last[:], st.Size()-1); err != nil {
		return false, recordErr(a.path, appendFailed, role, bare(err))
	}
	return last[0] != '\n', nil
}

// recordErr builds a *RecordError whose Cause is the formatted sentence.
func recordErr(path, format string, args ...any) *RecordError {
	return &RecordError{Path: path, Cause: fmt.Sprintf(format, args...)}
}

// bare drops the path an *fs.PathError carries and keeps the operation's own
// cause, so a sentence built from it names the record by its role alone.
func bare(err error) error {
	if pe, ok := errors.AsType[*fs.PathError](err); ok {
		return pe.Err
	}
	return err
}

// regularOrAbsent reports whether path exists (present) as the kind the
// record needs — a directory when wantDir, a regular file otherwise —
// examined WITHOUT following a link, so a symlink at either place is a
// *RecordError, not a redirection.
func regularOrAbsent(path string, wantDir bool) (bool, error) {
	what := "the approval record " + role
	if wantDir {
		what = "the directory of the approval record " + role
	}
	st, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, recordErr(path, "%s cannot be examined: %v", what, bare(err))
	}
	if st.Mode()&fs.ModeSymlink != 0 {
		return false, recordErr(path,
			"%s is a symbolic link; the record is a regular file in a regular directory", what)
	}
	if wantDir && !st.IsDir() {
		return false, recordErr(path, "%s is not a directory", what)
	}
	if !wantDir && !st.Mode().IsRegular() {
		return false, &RecordError{Path: path, Cause: what + " is not a regular file"}
	}
	return true, nil
}

// openRecord opens the record with O_NOFOLLOW where the platform has it
// (noFollow) and re-checks the open handle is a regular file: the Lstat
// before it is advisory, the handle is what the verb uses.
func openRecord(path string, flag int) (*os.File, error) {
	f, err := os.OpenFile(path, flag|noFollow, fileMode) //nolint:gosec // the record's own path
	if err != nil {
		return nil, recordErr(path, "the approval record %s cannot be opened: %v", role, bare(err))
	}
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		_ = f.Close()
		return nil, &RecordError{Path: path, Cause: fmt.Sprintf("the approval record %s is not a regular file", role)}
	}
	return f, nil
}
