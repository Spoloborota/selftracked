// Package telemetry is §6.1's invocation journal: ONE wide log/slog JSON
// record per invocation, written at the single dispatcher at the process's
// own close, never a stream of lines inside a verb. The record carries the
// SHAPE of what happened — a count, a set of ids, a boolean — never a
// verb's output, never an absolute path, never an environment variable's
// value and never the instance salt (§14). Its level is derived from the
// exit and the refusal code, never authored (§6.1). Every failure anywhere
// in this package is swallowed: a journal that cannot be written changes no
// verb's exit code and no verb's output, and `telemetry status` is where
// that breakage is visible (§6.2).
package telemetry

import (
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/Spoloborota/selftracked/internal/instance"
	"github.com/Spoloborota/selftracked/internal/version"
)

const (
	// RowsAbsent is `result.rows` when the invocation reported no count.
	// The field is then OMITTED rather than written as zero: a verb that
	// reported nothing and a verb that returned an empty list are different
	// facts, and a journal that spells them the same way fabricates one.
	RowsAbsent = -1

	// UnknownVerb is `cmd.verb` when the caller named a verb that does not
	// exist. The tokens are recorded: `cmd.argv` rides exactly this case and
	// the `usage` code (owner ruling J-2; the Argv field's comment below),
	// because on a shape violation the tokens are the finding.
	UnknownVerb = "<unknown>"

	// NoVerb is `cmd.verb` when the caller named no verb at all.
	NoVerb = "<none>"

	// HelpVerb is `cmd.verb` when the invocation was served usage rather
	// than a verb.
	HelpVerb = "<help>"

	// CodeUsage is the refusal code that makes an invocation caller-authored:
	// it decides both the WARN half of exit 2 and whether argv is recorded.
	CodeUsage = "usage"

	// RecordShape is the top-level `record_shape` every record carries: the
	// shape §6.1 states, so a reader can tell it from an older one. A record
	// without the field is shape 1. The name is deliberately not `schema`:
	// the `state` group already carries `schema_version`, the DATABASE's
	// version, and two fields of different meaning under almost one name is
	// the misreading this avoids. Shape 4 is this shape with `start` in whole
	// seconds, no `rev`, `clipped` or `divergence`, a help topic unrecorded,
	// values and the message unbounded and `touched` open to `criterion` and
	// `link`; shape 3 is shape 4 with `corr` also open to the retired
	// `--x-corr` keys (`call`, `turn`, `agent`, `role`, `role_key`); shape 2
	// is shape 3 without `corr`'s `trace` and `span` and `env`'s TRACEPARENT.
	// Shape 6 records a free-text flag's value as its length and a salted
	// digest; shape 5 recorded every flag value as typed.
	RecordShape = 6

	// valueClip bounds each positional and flag value, messageClip the
	// refusal message (§6.1): every field is bounded by the schema, never by
	// the data. Both cut by rune and end in §5.9's marker.
	valueClip   = 200
	messageClip = 300
	clipMarker  = "…"

	// startLayout is `inv.start`: UTC to the millisecond, so an agent's
	// calls within one second still order.
	startLayout = "2006-01-02T15:04:05.000Z07:00"

	// revDigits is how much of the build's version-control revision `rev`
	// keeps.
	revDigits = 12

	// recordMessage is the slog message every record carries. slog's shape
	// requires one; the payload lives in the groups beside it.
	recordMessage = "invocation"

	// idBytes of crypto/rand, hex-encoded: the record id, unique per
	// invocation, so mid-run records could later join on it.
	idBytes = 8

	millisecond = int64(time.Millisecond)
)

// StateSnapshot is the §6.1 `state` group: the frontier as the verb's own
// connection saw it. It is ABSENT — the group omitted entirely — on every
// invocation that opened no database, and it never carries the divergence
// check or the git-shelling staleness scan, which `prime` alone records.
type StateSnapshot struct {
	Ready    int
	Triage   int
	InReview int
	// Stale is the count `prime` alone measures (§6.1: no other verb may run
	// the git-shelling staleness scan). Absent — nil, the key omitted rather
	// than written as a fabricated 0 — on every invocation that is not
	// `prime`, and on a `prime` whose scan git could not answer.
	Stale *int
	// Divergence is `prime`'s dump-divergence check (§8.4), which §6.1
	// gives `prime` alone to record; absent on every other invocation.
	Divergence    *bool
	Parked        int
	ActiveEpics   []string
	SchemaVersion int
	DBSize        int64
}

// The closed vocabulary of a touched entity's type, `result.touched[].t`
// (§6.1). A configuration key is a row of the tracker's own meta table and
// takes its own type; the pending gate-skip marker is a file flag, not an
// entity, and has none — it is never listed. A criterion or a link is
// listed by the entity its event row names (its epic, its target).
const (
	TouchTask     = "task"
	TouchStory    = "story"
	TouchEpic     = "epic"
	TouchPath     = "path"
	TouchArtifact = "artifact"
	TouchConfig   = "config"
)

// touchTypes is that vocabulary as the one list the record is filtered by.
var touchTypes = []string{
	TouchTask, TouchStory, TouchEpic, TouchPath, TouchArtifact, TouchConfig,
}

// TouchedID is one `result.touched` entry: the entity's type from the closed
// vocabulary above and its id in §4 spelling. The type is what lets a reader
// join on the entity without parsing the id — an epic slug and a
// configuration key can be the same string.
type TouchedID struct {
	T  string `json:"t"`
	ID string `json:"id"`
}

// Record is one invocation as the journal describes it. The dispatcher
// fills it as the invocation resolves; nothing here is authored by a verb.
type Record struct {
	ID          string
	Start       time.Time
	Duration    time.Duration
	Verb        string
	Sub         string
	Positionals []string
	Flags       map[string]string
	// Help is true only when the invocation was answered with a help page
	// (§6.1): a help token in the verb slot, or after a resolved verb or
	// subverb, whose name the record keeps. `version` is no help page, and a
	// page printed beside a usage refusal answers nothing.
	Help bool
	// Argv is the invocation's own argv, each token clipped to 40 runes. It
	// reaches the record only when the code is `usage` or the verb is
	// unknown (owner ruling J-2): on a shape violation the tokens ARE the
	// finding, and on every other invocation they are already covered by
	// verb, sub, positionals and flags.
	Argv    []string
	Exit    int
	Code    string
	Message string
	Rows    int
	// WroteRow and WroteFile are §6.1's two write axes: the invocation
	// committed a tracker row; it replaced the database file or regenerated
	// the tracked dump or STATE.md. `load` shows why they are two — it
	// rebuilds the database on every run and records a row only when it
	// converts a pending gate-skip marker.
	WroteRow  bool
	WroteFile bool
	Touched   []TouchedID
	State     *StateSnapshot
}

// Begin captures what only the START of an invocation knows and hands back
// the record the dispatcher fills in. It opens no file and reads no
// tracker; under an off switch the write that closes the record only
// prunes expired days, one directory read.
func Begin() *Record {
	return &Record{
		ID:          newID(),
		Start:       now().UTC(),
		Duration:    0,
		Verb:        "",
		Sub:         "",
		Positionals: nil,
		Flags:       nil,
		Help:        false,
		Argv:        nil,
		Exit:        0,
		Code:        "",
		Message:     "",
		Rows:        RowsAbsent,
		WroteRow:    false,
		WroteFile:   false,
		Touched:     nil,
		State:       nil,
	}
}

// Close stamps the outcome and appends the record. It returns nothing and
// cannot fail in any way the caller could observe — §6.1's fail-open rule
// is absolute, so the whole write sits behind this package's own recover.
func (r *Record) Close(exit int, code, message string) {
	r.Duration = time.Since(r.Start)
	r.Exit, r.Code, r.Message = exit, code, message
	write(r)
}

// newID is the record's join key: 16 hex characters of cryptographic
// randomness. A failure of the random source yields an empty id rather
// than a predictable one — the journal records that it had none.
func newID() string {
	raw := make([]byte, idBytes)
	if _, err := rand.Read(raw); err != nil {
		return ""
	}

	return hex.EncodeToString(raw)
}

// level derives the record's severity from the exit and the refusal code,
// which §6.1 makes the authority whenever a verb's own prose disagrees:
// exit 0 is INFO, exit 1 and the caller-authored half of exit 2 (`usage`)
// are WARN, and the environment/unclassified half is ERROR. Nothing below
// INFO is ever emitted — there is no debug tier (§17).
func (r *Record) level() slog.Level {
	switch {
	case r.Exit == 0:
		return slog.LevelInfo
	case r.Exit == exitRefusal:
		return slog.LevelWarn
	case r.Code == CodeUsage:
		return slog.LevelWarn
	default:
		return slog.LevelError
	}
}

// exitRefusal is §6.1's exit 1. The mapper that produces it lives in
// internal/cli, which imports THIS package, so the number is restated here
// rather than imported — inverting the arrow to share one constant would
// put the dispatcher below the journal that describes it.
const exitRefusal = 1

// attrs is the record's one top-level scalar, `record_shape`, then its eight
// §6.1 groups, `corr` present only when a trace context was inherited.
// The `state` group is omitted when the invocation opened no database; every
// other §6.1 group is always present, so a reader never has to distinguish
// "absent" from "empty" for the fixed ones.
func (r *Record) attrs() []slog.Attr {
	out := []slog.Attr{
		slog.Int("record_shape", RecordShape),
		r.invGroup(),
		sessionGroup(),
		slog.Group("caller", slog.String("kind", callerKind())),
	}
	if corr, ok := corrGroup(); ok {
		out = append(out, corr)
	}
	out = append(out, r.cmdGroup(), r.resultGroup())
	if r.State != nil {
		out = append(out, r.State.group())
	}

	return append(out, envGroup())
}

// corrGroup is §6.1's `corr`: present whenever a valid trace context was
// inherited, its `trace` and `span` each carrying a digest, never a raw id
// (§14). They are read here, under the journal's own switches alone,
// whatever the caller kind.
func corrGroup() (slog.Attr, bool) {
	trace, span, ok := traceContext()
	if !ok {
		return slog.Attr{}, false
	}

	return slog.Group("corr", slog.String("trace", trace), slog.String("span", span)), true
}

// invGroup is the invocation's own identity: who ran, where, on what build.
// `repo` is the working directory's BASENAME and never a path (§14), and
// `inst` comes from the read-without-create accessor, so a tracker whose
// first `prime` has not run yet is journalled with an empty identity rather
// than having its salt created by a write it never asked for.
func (r *Record) invGroup() slog.Attr {
	inst, _ := instance.DigestIfSalted(instanceDirName)

	parts := []any{
		slog.String("id", r.ID),
		slog.String("start", r.Start.UTC().Format(startLayout)),
		slog.Int64("duration_ms", r.Duration.Nanoseconds()/millisecond),
		slog.Int("pid", os.Getpid()),
		slog.Int("ppid", os.Getppid()),
		slog.String("inst", inst),
		slog.String("repo", repoBase()),
		slog.String("build", version.Current()),
	}
	if rev := buildRevision(); rev != "" {
		parts = append(parts, slog.String("rev", rev))
	}
	parts = append(parts, slog.String("os", runtime.GOOS), slog.String("arch", runtime.GOARCH))

	return slog.Group("inv", parts...)
}

// buildRevision is `inv.rev`, read from the settings the toolchain stamped
// into the binary, or "" when the build carries none.
func buildRevision() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}

	return revisionOf(info.Settings)
}

// revisionOf is the first revDigits hex digits of the version-control
// revision among a build's settings, with `+dirty` when the tree was
// modified, or "" when the settings name no revision.
func revisionOf(settings []debug.BuildSetting) string {
	var rev string
	var dirty bool
	for _, set := range settings {
		switch set.Key {
		case "vcs.revision":
			rev = set.Value
		case "vcs.modified":
			dirty = set.Value == "true"
		}
	}
	if rev == "" {
		return ""
	}
	if len(rev) > revDigits {
		rev = rev[:revDigits]
	}
	if dirty {
		rev += "+dirty"
	}

	return rev
}

// clipRunes cuts s to n runes, by rune so a multi-byte character is never
// halved, ending a cut value in §5.9's marker. It reports whether it cut.
func clipRunes(s string, n int) (string, bool) {
	if utf8.RuneCountInString(s) <= n {
		return s, false
	}

	return string([]rune(s)[:n]) + clipMarker, true
}

// repoBase is the one project-naming field the journal carries (owner
// ruling J-1): the last element of the working directory's path, never the
// path itself. An unresolvable working directory yields an empty string.
func repoBase() string {
	wd, err := os.Getwd()
	if err != nil {
		return ""
	}

	return filepath.Base(wd)
}

// cmdGroup is what was asked for: the resolved verb and subverb, the
// positionals, the flags that were actually SET with their values, whether
// a help page answered it, and — only on a shape violation — the argv that
// produced them.
func (r *Record) cmdGroup() slog.Attr {
	pos, posCut := clipValues(r.Positionals)
	flags, flagsCut := clipFlagValues(r.Flags)
	parts := []any{
		slog.String("verb", r.Verb),
		slog.String("sub", r.Sub),
		slog.Any("positionals", pos),
		slog.Any("flags", flags),
	}
	if posCut || flagsCut {
		parts = append(parts, slog.Bool("clipped", true))
	}
	parts = append(parts, slog.Bool("help", r.Help))
	if r.Code == CodeUsage || r.Verb == UnknownVerb {
		parts = append(parts, slog.Any("argv", nonNil(r.Argv)))
	}

	return slog.Group("cmd", parts...)
}

// structuredFlags names the flags whose value §6.1 records as typed: each
// takes a number, a reference, a path, a commit citation or a member of a
// closed set. Every other flag is free text — `--gate` and `--dod` among
// them, their values being often prose, and a retired flag, which takes
// nothing — so a flag added later is digested until it is named here.
var structuredFlags = map[string]bool{
	"commits": true, "corrects": true, "depends": true, "dup-of": true,
	"epic": true, "file": true, "format": true, "home": true,
	"limit": true, "relates": true, "role": true, "since": true,
	"state": true, "status": true, "story": true, "verb": true,
}

// legacyPrefix opens a commit citation's free-text form, `legacy: <why>`,
// whose reason is digested like any free text (§6.1).
const legacyPrefix = "legacy:"

// IsStructuredFlag reports whether §6.1 records the named flag's value as
// typed.
func IsStructuredFlag(name string) bool { return structuredFlags[name] }

// FlagValues is the `cmd.flags` group as §6.1 records it: the flags the
// caller EXPLICITLY set (fs.Visit, never the registered defaults), a
// boolean or structured flag's value as typed, and a free-text value as
// `len:N d:<digest>` — or `len:N` while the instance has no salt.
func FlagValues(fs *flag.FlagSet) map[string]string {
	set := map[string]string{}
	fs.Visit(func(f *flag.Flag) {
		v := f.Value.String()
		if b, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && b.IsBoolFlag() {
			set[f.Name] = v

			return
		}
		set[f.Name] = StructuredOrDigest(f.Name, v)
	})

	return set
}

// StructuredOrDigest is one flag value as §6.1 records it: as typed for a
// structured flag, a commit citation's `legacy:` reason excepted, and in the
// length-and-digest form otherwise.
func StructuredOrDigest(name, v string) string {
	if !structuredFlags[name] {
		return freeTextValue(v)
	}
	// The verbs read the prefix behind leading white space too.
	cited := strings.TrimLeftFunc(v, unicode.IsSpace)
	if name == "commits" && strings.HasPrefix(cited, legacyPrefix) {
		return legacyPrefix + " " + freeTextValue(strings.TrimPrefix(cited, legacyPrefix))
	}

	return v
}

// freeTextValue is a free-text flag's recorded form: its rune count, and
// the salted digest when the salt exists.
func freeTextValue(v string) string {
	out := fmt.Sprintf("len:%d", utf8.RuneCountInString(v))
	if d, ok := instance.ValueDigestIfSalted(instanceDirName, v); ok {
		out += " d:" + d
	}

	return out
}

// clipValues is the positionals as recorded: a fresh list, each value held
// to valueClip, and whether any was cut.
func clipValues(in []string) ([]string, bool) {
	out := make([]string, len(in))
	cut := false
	for i, v := range in {
		var c bool
		out[i], c = clipRunes(v, valueClip)
		cut = cut || c
	}

	return out, cut
}

// clipFlagValues is the same bound over the flags map's values.
func clipFlagValues(in map[string]string) (map[string]string, bool) {
	out := make(map[string]string, len(in))
	cut := false
	for k, v := range in {
		var c bool
		out[k], c = clipRunes(v, valueClip)
		cut = cut || c
	}

	return out, cut
}

// resultGroup is the outcome: the exit, the refusal code and the refusal
// message as the dispatcher hands it over (the printed one, a quoted flag
// value in its recorded form), held to messageClip, and the two write markers, always
// present. `rows` and `touched` are OMITTED when the invocation reported
// neither — an absent count is recorded as absent, never invented as zero.
func (r *Record) resultGroup() slog.Attr {
	parts := []any{
		slog.Int("exit", r.Exit),
		slog.String("code", r.Code),
		slog.String("message", clippedMessage(r.Message)),
	}
	if r.Rows >= 0 {
		parts = append(parts, slog.Int("rows", r.Rows))
	}
	parts = append(parts,
		slog.Bool("wrote_row", r.WroteRow),
		slog.Bool("wrote_file", r.WroteFile),
	)
	if touched := typedOnly(r.Touched); len(touched) > 0 {
		parts = append(parts, slog.Any("touched", touched))
	}

	return slog.Group("result", parts...)
}

// clippedMessage is `result.message` held to messageClip.
func clippedMessage(m string) string {
	out, _ := clipRunes(m, messageClip)

	return out
}

// typedOnly keeps the touched entries whose type is in the closed
// vocabulary. The schema bounds the field, never the data (§6.1): an entry
// a producer typed outside the set is dropped here rather than widening it.
func typedOnly(in []TouchedID) []TouchedID {
	out := make([]TouchedID, 0, len(in))
	for _, id := range in {
		if slices.Contains(touchTypes, id.T) {
			out = append(out, id)
		}
	}

	return out
}

// group renders the frontier the verb's connection reported. `stale` and
// `divergence` are OMITTED unless the invocation measured them — only
// `prime` ever does — so a reader never mistakes "not measured" for
// "measured zero".
func (s *StateSnapshot) group() slog.Attr {
	parts := []any{
		slog.Int("ready", s.Ready),
		slog.Int("triage", s.Triage),
		slog.Int("in_review", s.InReview),
	}
	if s.Stale != nil {
		parts = append(parts, slog.Int("stale", *s.Stale))
	}
	if s.Divergence != nil {
		parts = append(parts, slog.Bool("divergence", *s.Divergence))
	}
	parts = append(parts,
		slog.Int("parked", s.Parked),
		slog.Any("epics_active", nonNil(s.ActiveEpics)),
		slog.Int("schema_version", s.SchemaVersion),
		slog.Int64("db_bytes", s.DBSize),
	)

	return slog.Group("state", parts...)
}

// nonNil keeps an absent list rendering as [] rather than null, the same
// posture §6.1's JSON surfaces already take for their empty sections.
func nonNil(in []string) []string {
	if in == nil {
		return []string{}
	}

	return in
}
