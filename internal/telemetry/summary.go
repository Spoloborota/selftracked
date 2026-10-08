package telemetry

import (
	"encoding/json"
	"strings"
)

// CorrelationSummary is `telemetry status`'s §6.2 read of TODAY's day file
// only — the journal is never read whole (§6.2) — for the one correlation
// fact the row names: how many of its `caller=claude` records carry no
// trace context (§6.1's `corr.span`).
type CorrelationSummary struct {
	ClaudeTotal        int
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
		Span string `json:"span"`
	} `json:"corr"`
}

// add counts one decoded record into the summary.
func (s *CorrelationSummary) add(r *dayRecord) {
	if r.Caller.Kind != callerAgent {
		return
	}
	s.ClaudeTotal++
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
