package telemetry

import "sync"

// The §6.1 `state` and `result.touched` groups are built from a connection
// the VERB holds, and the record is written by the dispatcher, which holds
// none. The two are one process and one invocation, so the values travel
// through this package rather than through a new parameter on every write
// verb's pipeline call: threading a carrier through fifty call sites would
// change fifty signatures to move a value that is, by construction, unique
// per process.
//
// The mutex is not for the binary — one invocation publishes at most once —
// but for the test binary, where several invocations share one process.
var (
	publishedMu      sync.Mutex
	publishedState   *StateSnapshot
	publishedTouched []string
)

// PublishState records the frontier a verb's own connection saw. The last
// call wins: a write verb that also reads publishes the state it committed.
func PublishState(s *StateSnapshot) {
	publishedMu.Lock()
	defer publishedMu.Unlock()
	publishedState = s
}

// PublishTouched records the entity ids this invocation wrote — the ids of
// its own events rows, which is exactly "what did this invocation touch"
// without a second vocabulary for it.
func PublishTouched(ids []string) {
	publishedMu.Lock()
	defer publishedMu.Unlock()
	publishedTouched = ids
}

// Published hands the dispatcher what the verb layer left. Both halves are
// absent — nil — on every invocation that opened no database.
func Published() (*StateSnapshot, []string) {
	publishedMu.Lock()
	defer publishedMu.Unlock()

	return publishedState, publishedTouched
}

// ResetPublished clears the channel. The binary never needs it (a process
// serves one invocation); the test binary does, so one invocation's state
// cannot be attributed to the next.
func ResetPublished() {
	publishedMu.Lock()
	defer publishedMu.Unlock()
	publishedState, publishedTouched = nil, nil
}
