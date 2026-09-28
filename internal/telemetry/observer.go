package telemetry

import (
	"encoding/json"
	"os"
	"strings"
)

// CorrelationStatus is `telemetry status`'s §6.2 correlation line: which of
// the two switches §11.4 names is on, and its source, or "off" when neither
// is. The precedence matches CorrelationEnabled's own OR: the environment
// variable is checked first, because it is the one "seen only by the process
// it was set for" (§6.2's own wording) and therefore the more surprising of
// the two when it is the one in force.
func CorrelationStatus() string {
	if !Enabled() {
		return "off"
	}
	if correlationEnvSet() {
		return "on (env)"
	}
	if correlationMarkerPresent() {
		return "on (marker)"
	}

	return "off"
}

// correlationEnvSet is CorrelationEnabled's own environment half, named
// separately so CorrelationStatus can report WHICH source is on rather than
// only whether one is.
func correlationEnvSet() bool { return os.Getenv(envCorrelation) == "1" }

// IncrementObserverCount adds one to §11.4's PermissionRequest observer's
// counter, creating the journal directory if this tracker has never written
// a record. The counter is one byte appended per request, its size the
// count: an O_APPEND write of one byte lands whole, so two installed copies
// running at once each count, where a read-then-rewrite would lose one. It
// is best effort like every other write in this package (§6.1's fail-open
// rule): a failure here must never change the hook's exit
// code, which is why the caller (internal/verb) never inspects an error
// return here.
func IncrementObserverCount() {
	// No tracker here means no journal here (write's own rule, storage.go):
	// nothing is written, and no directory is created in a stranger's
	// working directory.
	if _, err := os.Stat(instanceDirName); err != nil {
		return
	}
	if err := os.MkdirAll(Dir(), dirMode); err != nil {
		return
	}
	f, err := openJournal(ObserverCounterPath(), os.O_WRONLY|os.O_CREATE|os.O_APPEND, fileMode)
	if err != nil {
		return
	}
	_, _ = f.Write([]byte{'.'})
	_ = f.Close()
}

// ObserverCount reads §11.4's PermissionRequest observer's counter for
// `telemetry status`. An absent or unreadable counter reads as zero: no
// PermissionRequest has been observed yet, which is exactly what an absent
// file means.
func ObserverCount() int {
	fi, err := os.Lstat(ObserverCounterPath())
	if err != nil || !fi.Mode().IsRegular() {
		return 0
	}

	return int(fi.Size())
}

// CorrelationSummary is `telemetry status`'s §6.2 read of TODAY's day file
// only — the journal is never read whole (§6.2) — for the correlation facts
// the row names: whether the file holds a record carrying §11.4's `corr`
// keys, how many of its `caller=claude` records carry none of them, and how
// many carry no trace context (§6.1's `corr.span`). The hook's keys and the
// trace context are counted apart, so one never passes for the other.
type CorrelationSummary struct {
	HasCorr            bool
	ClaudeTotal        int
	ClaudeWithoutCorr  int
	ClaudeWithoutTrace int
}

// dayRecord is the sliver of one journal line this package reads back for
// CorrelationSummary: never the full record shape, which belongs to `tail`'s
// raw pass-through, only the fields this summary needs.
type dayRecord struct {
	Caller struct {
		Kind string `json:"kind"`
	} `json:"caller"`
	Corr struct {
		Call    string `json:"call"`
		Turn    string `json:"turn"`
		Agent   string `json:"agent"`
		Role    string `json:"role"`
		RoleKey string `json:"role_key"`
		Span    string `json:"span"`
	} `json:"corr"`
}

// hookCorr reports whether the record carries any of §11.4's `--x-corr`
// keys — the trace context's own keys never count as the hook's.
func (r *dayRecord) hookCorr() bool {
	c := r.Corr

	return c.Call != "" || c.Turn != "" || c.Agent != "" || c.Role != "" || c.RoleKey != ""
}

// add counts one decoded record into the summary.
func (s *CorrelationSummary) add(r *dayRecord) {
	hasCorr := r.hookCorr()
	if hasCorr {
		s.HasCorr = true
	}
	if r.Caller.Kind != callerAgent {
		return
	}
	s.ClaudeTotal++
	if !hasCorr {
		s.ClaudeWithoutCorr++
	}
	if r.Corr.Span == "" {
		s.ClaudeWithoutTrace++
	}
}

// TodayCorrelationSummary reads today's day file, if any, for the summary
// above. A missing or unreadable file, or a line that does not decode, is
// simply not counted — the same posture `tail` takes toward damage, since
// `telemetry status` never reports a decode fault as a correlation fact.
func TodayCorrelationSummary() CorrelationSummary {
	var s CorrelationSummary
	b, err := readJournal(dayPath(now().UTC()))
	if err != nil {
		return s
	}
	for line := range strings.SplitSeq(string(b), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var r dayRecord
		if json.Unmarshal([]byte(line), &r) != nil {
			continue
		}
		s.add(&r)
	}

	return s
}
