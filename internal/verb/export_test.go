package verb

import "github.com/Spoloborota/selftracked/internal/telemetry"

// TouchedOf exposes touchedOf to the external test package: the catalog walk
// in journal_writes_test.go types every events row an invocation added the
// way the journal does, and holds the record's `touched` to that.
func TouchedOf(entity, event string) (telemetry.TouchedID, bool) {
	return touchedOf(Event{Entity: entity, Event: event})
}
