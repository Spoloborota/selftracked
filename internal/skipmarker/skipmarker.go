// Package skipmarker owns the gate-skip marker file: the gitignored,
// per-machine note the pre-commit hook's STRK_SKIP=1 path leaves behind
// (§6.2, §9), and the entity token and detail prose the events row built
// from it carries. It is a leaf package — it knows the marker's name, its
// mode and its three operations, and nothing about verbs, the database or
// the write pipeline — so the packages that write the marker, read it and
// convert it need not depend on one another to agree on what it is.
package skipmarker

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Name is the marker's file name inside the instance directory.
const Name = "skip-pending"

// Entity is the fixed instance token a gate-skip event carries in its
// entity column. A gate skip names no §4 subject — it is a machine-level
// fact, not tracked work — so, like `paths`/`config` events, it is
// instance-scoped and skipped by R8 (amendment
// gate-skip-joins-the-r8-carve-out). The skip's moment lives in detail.
const Entity = "skip-pending"

// fileMode: the marker is a gitignored, per-machine scratch file.
const fileMode = 0o600

// maxBytes bounds what Read loads: the marker holds one timestamp line, so
// anything past this bound is not a marker.
const maxBytes = 4096

// Path is the marker's location inside the given instance directory.
func Path(dir string) string { return filepath.Join(dir, Name) }

// Write records a skip at moment in the instance directory dir. The caller
// owns the prose its own refusal wraps this error in. It REFUSES a path that
// already exists: O_EXCL is what stops a symlink planted at the marker's path
// from being written through, and it costs the write nothing, because the
// only caller writes when no marker is pending (a pending one keeps its own
// moment).
func Write(dir, moment string) error {
	f, err := os.OpenFile(Path(dir), os.O_WRONLY|os.O_CREATE|os.O_EXCL, fileMode)
	if err != nil {
		return fmt.Errorf("write marker: %w", err)
	}
	if _, err := f.WriteString(moment + "\n"); err != nil {
		_ = f.Close()

		return fmt.Errorf("write marker: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("write marker: %w", err)
	}

	return nil
}

// errTooLarge opens the refusal a marker past maxBytes gets; the bound itself
// rides in the wrapping message, which is where the reader needs it.
var errTooLarge = errors.New("marker is larger than")

// Read reports whether a pending marker exists in dir and returns the skip
// moment it recorded (empty if the marker carries none). A read error other
// than absence is surfaced: a marker that exists but cannot be read must not
// be silently ignored, or the skip trail is lost.
func Read(dir string) (bool, string, error) {
	f, err := os.Open(Path(dir))
	if err != nil {
		if os.IsNotExist(err) {
			return false, "", nil
		}

		return false, "", fmt.Errorf("read skip marker: %w", err)
	}
	defer func() { _ = f.Close() }()

	// One byte past the bound is what tells an oversized marker from one that
	// exactly fills it: what sits at this path is not the unit's to size.
	b, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return false, "", fmt.Errorf("read skip marker: %w", err)
	}
	if len(b) > maxBytes {
		return false, "", fmt.Errorf("read skip marker: %w %d bytes", errTooLarge, maxBytes)
	}

	return true, strings.TrimSpace(string(b)), nil
}

// Clear removes the marker after its conversion. Absence is not an error (a
// concurrent same-machine write may have cleared it already).
func Clear(dir string) error {
	if err := os.Remove(Path(dir)); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("clear skip marker: %w", err)
	}

	return nil
}

// Detail is the detail text the events row built from a marker carries.
func Detail(moment string) string {
	if moment != "" {
		return "pre-commit gate skipped at " + moment + " (STRK_SKIP=1)"
	}

	return "pre-commit gate skipped (STRK_SKIP=1)"
}
