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
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"time"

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
	// the misreading this avoids. Shape 2 is this shape without `corr`'s
	// `trace` and `span` and `env`'s TRACEPARENT.
	RecordShape = 3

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
	// `prime`.
	Stale         *int
	Parked        int
	ActiveEpics   []string
	SchemaVersion int
	DBSize        int64
}

// The closed vocabulary of a touched entity's type, `result.touched[].t`
// (§6.1). A configuration key is a row of the tracker's own meta table and
// takes its own type; the pending gate-skip marker is a file flag, not an
// entity, and has none — it is never listed.
const (
	TouchTask      = "task"
	TouchStory     = "story"
	TouchEpic      = "epic"
	TouchCriterion = "criterion"
	TouchPath      = "path"
	TouchLink      = "link"
	TouchArtifact  = "artifact"
	TouchConfig    = "config"
)

// touchTypes is that vocabulary as the one list the record is filtered by.
var touchTypes = []string{
	TouchTask, TouchStory, TouchEpic, TouchCriterion,
	TouchPath, TouchLink, TouchArtifact, TouchConfig,
}

// TouchedID is one `result.touched` entry: the entity's type from the closed
// vocabulary above and its id in §4 spelling. The type is what lets a reader
// join on the entity without parsing the id — an epic slug and a
// configuration key can be the same string.
type TouchedID struct {
	T  string `json:"t"`
	ID string `json:"id"`
}

// Corr is the `--x-corr` part of §6.1's `corr` group, already in the form
// the record writes it: the harness's own tool-use ("call"), prompt
// ("turn") and agent ids, each `digest12` of the raw id, and `role` /
// `role_key` (amendment the-journal-record-carries-correlation). `trace`
// and `span` join the group from the trace context in `corrGroup`, not
// from Corr. §11.4's `telemetry hook` digests
// the raw ids before it writes the `--x-corr` flag, and the dispatcher's
// parser (outside this package) accepts only values already in digest form,
// so no raw harness id passes through this package. An empty field means the hook did not inject that id — never
// a fabricated placeholder — so `corrGroup` omits the key rather than
// recording an empty value for it.
type Corr struct {
	Call    string
	Turn    string
	Agent   string
	Role    string
	RoleKey string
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
	// Corr is §11.4's hook-injected correlation: digested by `telemetry
	// hook`, validated by the dispatcher's `--x-corr` parser (outside this
	// package) — empty on every invocation no valid flag was given.
	Corr Corr
	// NoJournal is the dispatcher's own copy of the resolved Sub's
	// cli.Sub.NoJournal marker (§6.1's one named exception, §11.4): it never
	// reaches attrs() or the written line, it only tells the dispatcher's
	// close to skip write(r) entirely for `telemetry hook`'s own invocation.
	NoJournal bool
}

// Begin captures what only the START of an invocation knows and hands back
// the record the dispatcher fills in. It opens no file and reads no
// tracker: a disabled journal costs one time stamp and eight random bytes.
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
		Corr:        Corr{},
		NoJournal:   false,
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
// §6.1 groups, `corr` present only when a hook injected a correlation id or
// a trace context was inherited.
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
	if corr, ok := r.corrGroup(); ok {
		out = append(out, corr)
	}
	out = append(out, r.cmdGroup(), r.resultGroup())
	if r.State != nil {
		out = append(out, r.State.group())
	}

	return append(out, envGroup())
}

// corrGroup is §6.1's `corr`: present whenever a valid `--x-corr` was given
// — Role alone is enough — or a valid trace context was inherited, each
// present key carrying a digest, never a raw id (§14), and each key simply
// absent, never written empty, when its own source did not give it. The
// `--x-corr` keys carry the value `telemetry hook` digested and the
// dispatcher's parser validated; `trace` and `span` are read here, under
// the journal's own switches and never §11.4's, whatever the caller kind.
// `agent` is absent on a main-loop invocation without any code here
// deciding that: the parser outside this package never sets Corr.Agent for
// one.
func (r *Record) corrGroup() (slog.Attr, bool) {
	var parts []any
	if r.Corr.Call != "" {
		parts = append(parts, slog.String("call", r.Corr.Call))
	}
	if r.Corr.Turn != "" {
		parts = append(parts, slog.String("turn", r.Corr.Turn))
	}
	if r.Corr.Agent != "" {
		parts = append(parts, slog.String("agent", r.Corr.Agent))
	}
	if r.Corr.Role != "" {
		parts = append(parts, slog.String("role", r.Corr.Role))
	}
	if r.Corr.RoleKey != "" {
		parts = append(parts, slog.String("role_key", r.Corr.RoleKey))
	}
	if trace, span, ok := traceContext(); ok {
		parts = append(parts, slog.String("trace", trace), slog.String("span", span))
	}
	if len(parts) == 0 {
		return slog.Attr{}, false
	}

	return slog.Group("corr", parts...), true
}

// invGroup is the invocation's own identity: who ran, where, on what build.
// `repo` is the working directory's BASENAME and never a path (§14), and
// `inst` comes from the read-without-create accessor, so a tracker whose
// first `prime` has not run yet is journalled with an empty identity rather
// than having its salt created by a write it never asked for.
func (r *Record) invGroup() slog.Attr {
	inst, _ := instance.DigestIfSalted(instanceDirName)

	return slog.Group("inv",
		slog.String("id", r.ID),
		slog.String("start", r.Start.UTC().Format(time.RFC3339)),
		slog.Int64("duration_ms", r.Duration.Nanoseconds()/millisecond),
		slog.Int("pid", os.Getpid()),
		slog.Int("ppid", os.Getppid()),
		slog.String("inst", inst),
		slog.String("repo", repoBase()),
		slog.String("build", version.Version),
		slog.String("os", runtime.GOOS),
		slog.String("arch", runtime.GOARCH),
	)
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
	parts := []any{
		slog.String("verb", r.Verb),
		slog.String("sub", r.Sub),
		slog.Any("positionals", nonNil(r.Positionals)),
		slog.Any("flags", nonNilMap(r.Flags)),
		slog.Bool("help", r.Help),
	}
	if r.Code == CodeUsage || r.Verb == UnknownVerb {
		parts = append(parts, slog.Any("argv", nonNil(r.Argv)))
	}

	return slog.Group("cmd", parts...)
}

// resultGroup is the outcome: the exit, the refusal code and the refusal
// message exactly as it was printed, and the two write markers, always
// present. `rows` and `touched` are OMITTED when the invocation reported
// neither — an absent count is recorded as absent, never invented as zero.
func (r *Record) resultGroup() slog.Attr {
	parts := []any{
		slog.Int("exit", r.Exit),
		slog.String("code", r.Code),
		slog.String("message", r.Message),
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

// group renders the frontier the verb's connection reported. `stale` is
// OMITTED unless the invocation measured it — only `prime` ever does — so a
// reader never mistakes "not measured" for "measured zero".
func (s *StateSnapshot) group() slog.Attr {
	parts := []any{
		slog.Int("ready", s.Ready),
		slog.Int("triage", s.Triage),
		slog.Int("in_review", s.InReview),
	}
	if s.Stale != nil {
		parts = append(parts, slog.Int("stale", *s.Stale))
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

// nonNilMap is the same posture for the one object-valued field.
func nonNilMap(in map[string]string) map[string]string {
	if in == nil {
		return map[string]string{}
	}

	return in
}
