package telemetry

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// errMarkerIsDir marks the refusal of `telemetry on` over a directory at
// the off marker's name.
var errMarkerIsDir = errors.New("the off marker cannot be removed")

// The three off switches §6.1 names, in the precedence `telemetry status`
// reports them. They are OR'd and disable-only: nothing anywhere
// force-enables the writer over a switch that is set, because a journal a
// caller has switched off staying on is the one failure this whole surface
// cannot recover from.
const (
	// ReasonDoNotTrack is the cross-tool convention: any non-empty value.
	ReasonDoNotTrack = envDoNotTrack
	// ReasonNoJournal is this binary's own variable (§6.1, §6.2).
	ReasonNoJournal = envNoJournal
	// ReasonMarker is the persisted switch `telemetry off` writes.
	ReasonMarker = "off"
	// ReasonNone is what `telemetry status` prints when nothing disabled
	// the writer: a dash, so the field is never empty and never absent.
	ReasonNone = "-"
)

// Disabled names the FIRST switch that is set, or ReasonNone. The order is
// the report's order, and it is stable: a caller who exports DO_NOT_TRACK
// and also ran `telemetry off` is told about the variable, because that is
// the one an unset marker would not repair.
func Disabled() string {
	if os.Getenv(envDoNotTrack) != "" {
		return ReasonDoNotTrack
	}
	if os.Getenv(envNoJournal) != "" {
		return ReasonNoJournal
	}
	if markerPresent() {
		return ReasonMarker
	}

	return ReasonNone
}

// Enabled is Disabled's boolean half, for the writer's own guard.
func Enabled() bool { return Disabled() == ReasonNone }

// markerPath is the persisted switch: a marker file INSIDE the journal
// directory, so §9's anchored `/.selftracked/journal/` pattern covers it
// with no second gitignore line and no template change. Its presence is
// the whole signal — the content is never read.
func markerPath() string { return filepath.Join(Dir(), offMarkerName) }

// markerPresent counts any entry under the marker's name, read without
// following a link: an off switch fails toward silence, so a directory, a
// link or a link to nothing there turns the journal off — and so does a
// name that cannot be read at all, a journal directory without search
// permission, since that is no evidence the switch is unset (#368).
func markerPresent() bool {
	_, err := os.Lstat(markerPath())

	return err == nil || !errors.Is(err, fs.ErrNotExist)
}

// TurnOff writes the marker, creating the journal directory if this
// tracker has never written a record. Turning the journal off must work on
// a tracker where it has never been on.
func TurnOff() error {
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		return fmt.Errorf("journal directory: %w", err)
	}
	if err := writeJournal(markerPath(), nil); err != nil {
		return fmt.Errorf("write the off marker: %w", err)
	}

	return nil
}

// TurnOn removes the marker. An absent marker is not an error: `telemetry
// on` states the state it leaves behind, and that state is reached.
func TurnOn() error {
	// A directory under the marker's name turns the journal off as a file
	// does, but its contents are not this binary's to delete: the refusal
	// names it and the repair (#367).
	if info, err := os.Lstat(markerPath()); err == nil && info.IsDir() {
		return fmt.Errorf("%w: %s is a directory, not the off marker `telemetry off` writes; "+
			"remove it by hand, then run strk telemetry on", errMarkerIsDir, markerPath())
	}
	if err := os.Remove(markerPath()); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove the off marker: %w", err)
	}

	return nil
}
