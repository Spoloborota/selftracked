package telemetry

import "sync"

// The §6.1 `state` group, `result.touched` and the two write markers are
// known where the VERB layer holds its connection and lands its files, and
// the record is written by the dispatcher, which holds neither. The two are
// one process and one invocation, so the values travel
// through this package rather than through a new parameter on every write
// verb's pipeline call: threading a carrier through fifty call sites would
// change fifty signatures to move a value that is, by construction, unique
// per process.
//
// The mutex is not for the binary — one invocation publishes at most once —
// but for the test binary, where several invocations share one process.
var (
	publishedMu        sync.Mutex
	publishedState     *StateSnapshot
	publishedTouched   []TouchedID
	publishedWroteRow  bool
	publishedWroteFile bool
)

// PublishState records the frontier a verb's own connection saw. The last
// call wins: a write verb that also reads publishes the state it committed.
func PublishState(s *StateSnapshot) {
	publishedMu.Lock()
	defer publishedMu.Unlock()
	publishedState = s
}

// PublishTouched records the entities this invocation wrote — the ids of
// its own events rows, each typed from the closed vocabulary, which is
// exactly "what did this invocation touch".
func PublishTouched(ids []TouchedID) {
	publishedMu.Lock()
	defer publishedMu.Unlock()
	publishedTouched = ids
}

// PublishWroteRow records that this invocation committed a tracker row. It
// is called at the commit that did it, never from a declaration: a verb that
// can write and this time did not — `criteria check` on a terminal epic —
// leaves it unset.
func PublishWroteRow() {
	publishedMu.Lock()
	defer publishedMu.Unlock()
	publishedWroteRow = true
}

// PublishWroteFile records that this invocation replaced the database file
// or regenerated the tracked dump or STATE.md. It is called where each of
// those files lands, so every path that writes one — a write verb's tail,
// `dump`, `state`, `load`'s rebuild — reports it without a flag of its own.
func PublishWroteFile() {
	publishedMu.Lock()
	defer publishedMu.Unlock()
	publishedWroteFile = true
}

// Published hands the dispatcher what the verb layer left. Both halves are
// absent — nil — on every invocation that opened no database.
func Published() (*StateSnapshot, []TouchedID) {
	publishedMu.Lock()
	defer publishedMu.Unlock()

	return publishedState, publishedTouched
}

// PublishedWrites hands the dispatcher the two write markers: whether a
// tracker row was committed, and whether a tracked file or the database file
// was written. Both are false on every invocation that wrote neither.
func PublishedWrites() (bool, bool) {
	publishedMu.Lock()
	defer publishedMu.Unlock()

	return publishedWroteRow, publishedWroteFile
}

// ResetPublished clears the channel. The binary never needs it (a process
// serves one invocation); the test binary does, so one invocation's state
// cannot be attributed to the next.
func ResetPublished() {
	publishedMu.Lock()
	defer publishedMu.Unlock()
	publishedState, publishedTouched = nil, nil
	publishedWroteRow, publishedWroteFile = false, false
}
