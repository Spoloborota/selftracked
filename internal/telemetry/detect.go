package telemetry

import (
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

// The environment this package reads, spelled once. Every name here is also
// a member of the allowlist below: a variable the writer consults is a
// variable whose PRESENCE the record states, so a caller reading the
// journal can see the input that produced a field.
const (
	envDoNotTrack  = "DO_NOT_TRACK"
	envNoJournal   = "STRK_NO_JOURNAL"
	envCaller      = "STRK_CALLER"
	envSkip        = "STRK_SKIP"
	envClaudeCode  = "CLAUDECODE"
	envClaudeSess  = "CLAUDE_CODE_SESSION_ID"
	envCI          = "CI"
	envTraceparent = "TRACEPARENT"
)

// The four §6.1 caller kinds and the two session sources beside `none`.
const (
	callerHook  = "hook"
	callerAgent = "claude"
	callerTTY   = "tty"
	callerOther = "other"

	sessionEnv  = "env"
	sessionPPID = "ppid-date"
	sessionNone = "none"

	// sessionKeyChars is how much of the digest a session key keeps: the
	// same 12 hex characters §11.1 fixes for the instance identity, for the
	// same reason — enough to separate sessions, not a value to invert.
	sessionKeyChars = 12
)

// allowlist is the CLOSED set of variable NAMES the `env` group reports, as
// booleans. It is a constant slice and not a computed one: §6.1 admits a
// closed allowlist of names with a boolean presence and never a value, and
// a set assembled at run time from the environment would be exactly the
// unbounded leak that rule forbids.
var allowlist = []string{
	envDoNotTrack, envNoJournal, envCaller, envSkip, envClaudeCode, envClaudeSess, envCI, envTraceparent,
}

// envGroup states which of the allowed variables were set. A value never
// reaches the record — only the fact that the variable carried one (§14).
func envGroup() slog.Attr {
	parts := make([]any, 0, len(allowlist))
	for _, name := range allowlist {
		parts = append(parts, slog.Bool(name, os.Getenv(name) != ""))
	}

	return slog.Group("env", parts...)
}

// callerKind answers §6.1's single most useful slice — who ran the binary —
// in a fixed precedence, most explicit first:
//
//	hook   the scaffolded git hooks export STRK_CALLER=hook on their second
//	       line, without which the gate's five verbs per commit are
//	       indistinguishable from a session's;
//	claude Claude Code's own CLAUDECODE, undocumented and therefore never
//	       required — its disappearance degrades this field, nothing else;
//	tty    stdout is a character device other than the null device, so a
//	       human is watching;
//	other  everything else: CI, a pipe, a wrapper.
//
// The terminal test is os.Stdout's own mode rather than a dependency: the
// binary is stdlib-only by §3, and a character-device check is the whole of
// what golang.org/x/term would do here.
func callerKind() string {
	if os.Getenv(envCaller) == callerHook {
		return callerHook
	}
	if os.Getenv(envClaudeCode) != "" {
		return callerAgent
	}
	st, err := os.Stdout.Stat()
	if err == nil && st.Mode()&os.ModeCharDevice != 0 && !isDevNull(st) {
		return callerTTY
	}

	return callerOther
}

// isDevNull reports whether stdout is the null device, the one character
// device a caller routinely sends output to with nobody watching (task
// #489): `strk ... >/dev/null` is a script, not a human.
func isDevNull(st os.FileInfo) bool {
	null, err := os.Stat(os.DevNull)

	return err == nil && os.SameFile(st, null)
}

// sessionGroup is §6.1's session correlation without a server: Claude
// Code's undocumented session id when it is exported, else the parent pid
// paired with today's date, else nothing — with the SOURCE recorded beside
// the key, so the day the variable disappears is visible in the journal
// rather than inferred from a gap in it.
//
// The env-sourced key is DIGESTED before it is recorded: §14 forbids an
// environment variable's value in a record, and a session id is one. The
// digest is stable within a session, which is all correlation needs. The
// ppid form carries no variable's value and is recorded as it reads.
func sessionGroup() slog.Attr {
	key, source := sessionKey()

	return slog.Group("sess", slog.String("key", key), slog.String("source", source))
}

func sessionKey() (string, string) {
	if id := os.Getenv(envClaudeSess); id != "" {
		return digest12(id), sessionEnv
	}
	if ppid := os.Getppid(); ppid > 0 {
		return strconv.Itoa(ppid) + "-" + now().UTC().Format(dayLayout), sessionPPID
	}

	return "", sessionNone
}

// digest12 is the truncated SHA-256 both the session key and any later
// correlation field share. It is not a secret-keeping construction — it
// keeps a VALUE out of the record, which is what §14 asks for.
func digest12(in string) string {
	sum := sha256.Sum256([]byte(in))

	return hex.EncodeToString(sum[:])[:sessionKeyChars]
}

// traceparentCap is the most of TRACEPARENT §6.1 reads: a longer value is
// rejected unread, since an environment value has no bound of its own.
const traceparentCap = 256

// traceContext is §6.1's trace context: the trace id and the span id of a
// valid W3C `traceparent` in TRACEPARENT, each `digest12` of the raw id
// (§14: never an environment variable's value), or ok false when the
// variable is unset or fails the rule. The rule is the W3C grammar applied
// as written — nothing trimmed or case-folded: version two lowercase hex
// digits other than `ff`; version `00` exactly 55 characters in four
// `-`-separated fields, a higher version at least those four, whatever
// follows ignored; trace id 32 and span id 16 lowercase hex characters,
// neither all zeros; flags two lowercase hex digits, never recorded.
func traceContext() (string, string, bool) {
	traceID, spanID, ok := parseTraceparent(os.Getenv(envTraceparent))
	if !ok {
		return "", "", false
	}

	return digest12(traceID), digest12(spanID), true
}

// TraceContextPresent reports whether this process carries a valid trace
// context: `telemetry status`'s own evidence that the harness running it
// has tracing on (§6.2), the one signal a process gets, `OTEL_*` variables
// being withheld from tool calls.
func TraceContextPresent() bool {
	_, _, ok := parseTraceparent(os.Getenv(envTraceparent))

	return ok
}

// traceparentV00Len is a version-00 value's exact length and every
// version's minimum: `vv-` + 32 + `-` + 16 + `-` + `ff`.
const traceparentV00Len = 55

// parseTraceparent returns the raw trace id and span id of a valid value.
func parseTraceparent(v string) (string, string, bool) {
	if !traceparentFramed(v) {
		return "", "", false
	}
	traceID, spanID := v[3:35], v[36:52]
	if !lowerHex(v[0:2]) || !lowerHex(traceID) || !lowerHex(spanID) || !lowerHex(v[53:55]) {
		return "", "", false
	}
	if v[0:2] == "ff" || allZero(traceID) || allZero(spanID) {
		return "", "", false
	}

	return traceID, spanID, true
}

// traceparentFramed is the grammar's frame: the length bound, the three
// dashes of the first four fields, and after them nothing for version 00
// and a dash before whatever a higher version adds.
func traceparentFramed(v string) bool {
	if len(v) < traceparentV00Len || len(v) > traceparentCap {
		return false
	}
	if v[2] != '-' || v[35] != '-' || v[52] != '-' {
		return false
	}
	if len(v) == traceparentV00Len {
		return true
	}

	return v[0:2] != "00" && v[traceparentV00Len] == '-'
}

func lowerHex(s string) bool {
	for i := range len(s) {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}

	return s != ""
}

func allZero(s string) bool {
	return strings.Trim(s, "0") == ""
}
