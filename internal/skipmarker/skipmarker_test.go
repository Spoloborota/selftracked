package skipmarker

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestWriteLeavesAnOwnerOnlyMarker pins the marker's mode. The marker is a
// per-machine note about this repository's gate; owner-only is the posture
// the rest of the tracker's files keep, and a widened fileMode would
// otherwise ship unobserved.
func TestWriteLeavesAnOwnerOnlyMarker(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix permission bits are not meaningful on Windows")
	}

	dir := t.TempDir()
	if err := Write(dir, "2020-01-02T03:04:05Z"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(Path(dir))
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("the marker's mode is %#o, want 0600", got)
	}
}

// TestWriteRefusesASymlinkAtTheMarkersPath is O_EXCL's whole point: a link
// planted at the marker's path must not be followed, so the moment never
// lands in a file outside the tracker and the link's target is left as it
// was.
func TestWriteRefusesASymlinkAtTheMarkersPath(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "elsewhere")
	const untouched = "untouched\n"
	if err := os.WriteFile(target, []byte(untouched), fileMode); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, Path(dir)); err != nil {
		t.Fatal(err)
	}

	err := Write(dir, "2020-01-02T03:04:05Z")
	if err == nil {
		t.Fatal("Write followed a symlink planted at the marker's path")
	}
	if !errors.Is(err, os.ErrExist) {
		t.Fatalf("want an already-exists refusal, got %v", err)
	}
	after, rerr := os.ReadFile(target)
	if rerr != nil {
		t.Fatal(rerr)
	}
	if string(after) != untouched {
		t.Fatalf("the symlink's target was written through: %q", string(after))
	}
}

// TestReadRefusesAnOversizedMarker: the marker holds one timestamp line, so a
// file past the bound is not one — and loading it whole would let whatever
// sits at that path decide what this read costs.
func TestReadRefusesAnOversizedMarker(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(Path(dir), []byte(strings.Repeat("x", maxBytes+1)), fileMode); err != nil {
		t.Fatal(err)
	}

	present, moment, err := Read(dir)
	if err == nil {
		t.Fatal("an oversized marker was read whole")
	}
	if present || moment != "" {
		t.Fatalf("a refused read reported present=%v moment=%q", present, moment)
	}
}

// TestReadReportsAbsenceAsAbsence: no marker is not an error. A repository
// whose gate never skipped is the ordinary case, and every caller branches on
// the bool rather than on an error.
func TestReadReportsAbsenceAsAbsence(t *testing.T) {
	present, moment, err := Read(t.TempDir())
	if err != nil {
		t.Fatalf("absence must not be an error: %v", err)
	}
	if present || moment != "" {
		t.Fatalf("no marker reported present=%v moment=%q", present, moment)
	}
}

// TestReadTrimsAWhitespaceOnlyMarker: presence is the fact that matters. A
// marker carrying only whitespace still converts — with an empty moment, the
// input of Detail's second form.
func TestReadTrimsAWhitespaceOnlyMarker(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(Path(dir), []byte("  \n\t\n"), fileMode); err != nil {
		t.Fatal(err)
	}

	present, moment, err := Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !present {
		t.Fatal("a whitespace-only marker is still a pending marker")
	}
	if moment != "" {
		t.Fatalf("moment = %q, want the empty string", moment)
	}
}

// TestClearIsIdempotent: the conversion clears the marker, and a retry — or a
// concurrent same-machine run that cleared it first — must not turn absence
// into a failure.
func TestClearIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	if err := Write(dir, "2020-01-02T03:04:05Z"); err != nil {
		t.Fatal(err)
	}
	if err := Clear(dir); err != nil {
		t.Fatalf("first clear: %v", err)
	}
	if err := Clear(dir); err != nil {
		t.Fatalf("second clear: %v", err)
	}
	if _, err := os.Stat(Path(dir)); !os.IsNotExist(err) {
		t.Fatalf("the marker survived Clear (stat err: %v)", err)
	}
}

// TestDetailNamesTheMomentWhenThereIsOne pins both documented forms: the
// detail text is what an operator reads in the events row months later, so a
// marker that recorded its instant names it and one that did not says only
// what happened.
func TestDetailNamesTheMomentWhenThereIsOne(t *testing.T) {
	const withMoment = "pre-commit gate skipped at 2020-01-02T03:04:05Z (STRK_SKIP=1)"
	if got := Detail("2020-01-02T03:04:05Z"); got != withMoment {
		t.Fatalf("Detail(moment) = %q, want %q", got, withMoment)
	}
	const noMoment = "pre-commit gate skipped (STRK_SKIP=1)"
	if got := Detail(""); got != noMoment {
		t.Fatalf("Detail(empty) = %q, want %q", got, noMoment)
	}
}

// TestPathJoinsTheDirectoryAndTheName: the three sites that touch the marker
// derive its location from the instance directory alone, so the name lives
// here and the join is this unit's to state.
func TestPathJoinsTheDirectoryAndTheName(t *testing.T) {
	dir := t.TempDir()
	if got, want := Path(dir), filepath.Join(dir, "skip-pending"); got != want {
		t.Fatalf("Path(dir) = %q, want %q", got, want)
	}
}
