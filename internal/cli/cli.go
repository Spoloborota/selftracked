// Package cli is the dispatcher: the closed verb registry, the §3.2
// parsing obligations, the §6.1 exit contract and JSON error shape. Verbs
// register here; nothing here knows what any verb does. The registry is the
// "closed set" of §1: an agent gets exactly the verbs it declares, and a
// token that is not one of them is a usage refusal, never a guess.
package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/Spoloborota/selftracked/internal/telemetry"
)

// Env is where a verb's output goes and where it runs. Tests substitute
// buffers; main passes the process's own streams.
type Env struct {
	Stdout io.Writer
	Stderr io.Writer
	// JSON reports whether --json was set; the registry wires the flag on
	// every verb (§6.1: "--json on every verb") and dispatch fills this in
	// before the verb runs.
	JSON bool
	// The three carriers §6.1's journal reads at the close of an
	// invocation. They are the verb's to fill and nothing else's: no verb
	// reads them, no output depends on them, and a verb that fills none is
	// recorded as having reported none.
	//
	// Rows is the row count of the verb's primary output; RowsAbsent — the
	// value the dispatcher installs before every verb — means "not
	// reported", which is a different fact from zero rows.
	Rows int
	// Touched names the entities this invocation wrote: each id in §4
	// spelling, typed from §6.1's closed vocabulary.
	Touched []TouchedID
	// State is the frontier as the verb's own connection saw it. Nil on
	// every invocation that opened no database, and the group is then
	// omitted from the record rather than written as zeros.
	State *StateSnapshot

	// registry is the verb set the dispatcher runs, which it installs
	// before any verb does; PositionalsEnd resolves against it.
	registry *Registry
}

// StateSnapshot is §6.1's `state` group, spelled once in internal/telemetry
// and named here so a verb filling Env never imports the journal to do it.
type StateSnapshot = telemetry.StateSnapshot

// TouchedID is one `result.touched` entry, named here for the same reason.
type TouchedID = telemetry.TouchedID

// RowsAbsent is Env.Rows for an invocation that reported no count.
const RowsAbsent = telemetry.RowsAbsent

// Sub is one runnable (verb, subverb) pair. A verb without subverbs
// registers exactly one Sub with an empty Name.
type Sub struct {
	Name string
	// Arity is the statically known positional count (§6.2) — checked in
	// both directions before anything is popped.
	Arity int
	// Usage is the one-line signature printed for -h and usage errors.
	Usage string
	// Flags declares the sub's own flags; the registry adds --json itself.
	Flags func(fs *flag.FlagSet)
	// Run receives exactly Arity positionals and the parsed FlagSet.
	Run func(e *Env, pos []string, fs *flag.FlagSet) error

	// EpicSlug marks the FIRST positional as an epic-naming token, and
	// EpicFlags names the sub's flags whose values are one. The dispatcher
	// strips a leading `epic:` from every marked value at its one
	// normalization point (§6.2, amendment
	// `every-door-takes-the-form-the-tool-prints`), so Run and everything
	// below it see the bare slug. Declaring the shape here rather than
	// calling a helper per door is what makes the tolerance a property of
	// the registry: a door registered tomorrow with the marker inherits the
	// rule, and one registered without it cannot half-apply it.
	EpicSlug  bool
	EpicFlags []string

	// StoryPair marks a sub whose two leading positionals are a story's
	// SLUG and SID. Such a sub also takes the story's §4 reference
	// `epic:SLUG/SID` as one positional: the dispatcher splits it before the
	// arity check (amendment `the-tool-meets-the-agents-guesses`), so the
	// token `show` and the story verbs print is one the next command takes.
	StoryPair bool

	// Help is the sub's declared help text (§6.1, the help surface): its
	// summary, group, write marker, positional glosses and examples.
	Help Help
}

// Verb is a named entry in the closed set.
type Verb struct {
	Name string
	Subs []Sub
}

// Group is the root help page section a sub is listed under. The zero value
// is undeclared, so registration can refuse a sub that never chose one.
type Group uint8

const (
	groupUnset Group = iota
	// GroupSession lists the verbs a session starts with.
	GroupSession
	// GroupRead lists the verbs that write nothing.
	GroupRead
	// GroupWrite lists the verbs that record an event and refresh the dump
	// and STATE.md.
	GroupWrite
	// GroupJournal lists the invocation journal's verbs.
	GroupJournal
	// GroupRepo lists the verbs that act on the tracker itself.
	GroupRepo
)

// Writes is a sub's write marker. The zero value is undeclared, so
// registration can refuse a sub that never stated whether it writes.
type Writes uint8

const (
	writesUnset Writes = iota
	// WritesNo marks a sub that changes no tracker row and no tracked file.
	WritesNo
	// WritesYes marks a sub whose body can change a tracker row or a tracked
	// file.
	WritesYes
)

// Arg glosses one positional on a sub's help page.
type Arg struct{ Name, Gloss string }

// Example is one invocation shown on a sub's help page: Cmd begins with
// "strk ", and Out is what it prints.
type Example struct{ Cmd, Out string }

// Help is everything a sub declares for its help page and its root-page row.
type Help struct {
	// Summary is the one-line root-page description.
	Summary string
	Group   Group
	Writes  Writes
	// What names what is written, printed after the write marker; optional.
	What string
	// Args holds one gloss per positional.
	Args []Arg
	// Synopses replaces the single Usage line when a form is dispatched on a
	// keyword positional; nil prints Usage.
	Synopses []string
	// Notes is an optional pre-wrapped paragraph.
	Notes    string
	Examples []Example
}

// Registry is the closed verb set. The zero value is empty and usable;
// main installs the catalog, tests install fixtures.
type Registry struct {
	verbs map[string]*Verb
}

// ErrRegistration wraps every malformed registration: these are
// programmer errors caught at startup, not runtime conditions.
var ErrRegistration = errors.New("invalid verb registration")

// reservedVerbs and reservedSubs are the names the dispatcher answers itself
// (§6.1, the help surface), so no registration may take them: a verb named
// `help` or `version` would never be reached, and one named `refs` would
// shadow the glossary at `strk help refs`.
var (
	reservedVerbs = []string{helpWord, versionWord, refsTopic}
	reservedSubs  = []string{helpWord, versionWord}
)

// Register adds a verb. Registering is how a verb enters the closed set,
// and the registry — not the verb — owns the --json flag, so a registered
// verb CANNOT lack it: the §6.1 "--json on every verb" guarantee is
// structural, not reviewed.
func (r *Registry) Register(v Verb) error {
	if r.verbs == nil {
		r.verbs = map[string]*Verb{}
	}
	if v.Name == "" || strings.HasPrefix(v.Name, "-") {
		return fmt.Errorf("%w: %q needs a plain name", ErrRegistration, v.Name)
	}
	if slices.Contains(reservedVerbs, v.Name) {
		return fmt.Errorf("%w: %q is a dispatcher token, not a verb name", ErrRegistration, v.Name)
	}
	if _, dup := r.verbs[v.Name]; dup {
		return fmt.Errorf("%w: %q already registered", ErrRegistration, v.Name)
	}
	if len(v.Subs) == 0 {
		return fmt.Errorf("%w: %q needs at least one runnable form", ErrRegistration, v.Name)
	}
	if err := checkSubs(&v); err != nil {
		return err
	}
	r.verbs[v.Name] = &v
	return nil
}

// checkSubs validates the runnable forms of one verb: the named/unnamed
// consistency, the arity and Run every sub owes, and the §6.2 strip markers.
func checkSubs(v *Verb) error {
	named := v.Subs[0].Name != ""
	for i := range v.Subs {
		s := &v.Subs[i]
		if (s.Name != "") != named {
			return fmt.Errorf("%w: %q mixes named and unnamed forms", ErrRegistration, v.Name)
		}
		if s.Arity < 0 || s.Run == nil {
			return fmt.Errorf("%w: %q %q needs an arity and a Run", ErrRegistration, v.Name, s.Name)
		}
		if slices.Contains(reservedSubs, s.Name) {
			return fmt.Errorf("%w: %q %q is a dispatcher token, not a subverb name", ErrRegistration, v.Name, s.Name)
		}
		if err := checkEpicMarkers(v, s); err != nil {
			return err
		}
		if err := checkHelp(v, s); err != nil {
			return err
		}
	}

	return nil
}

// summaryMax bounds a Summary in runes: a root-page row is a two-column
// indent, the write marker, three spaces and the name column before it, and
// the whole row stays within 78 columns.
const summaryMax = 54

// commandPrefix opens every example: the binary's name and one space.
const commandPrefix = "strk "

// checkHelp refuses a sub whose help surface would be incomplete (§6.1, the
// help surface): a missing or unbounded summary, an undeclared group or write
// marker, a positional without a gloss, a flag without a description, or no
// example of its own. It runs after checkEpicMarkers, so a door refused for a
// half-declared marker is still refused for that reason.
func checkHelp(v *Verb, s *Sub) error {
	h := &s.Help
	label := name(v, s)
	if err := checkHelpSummary(label, h.Summary); err != nil {
		return err
	}
	if h.Group == groupUnset || h.Group > GroupRepo {
		return fmt.Errorf("%w: %q declares no help group", ErrRegistration, label)
	}
	if h.Writes == writesUnset || h.Writes > WritesYes {
		return fmt.Errorf("%w: %q declares no write marker", ErrRegistration, label)
	}
	if err := checkHelpArgs(label, s); err != nil {
		return err
	}
	if err := checkHelpExamples(label, h.Examples); err != nil {
		return err
	}

	return checkHelpFlags(v, s)
}

// checkHelpSummary refuses a summary the root page could not print as one
// bounded line.
func checkHelpSummary(label, summary string) error {
	if strings.TrimSpace(summary) == "" || strings.ContainsAny(summary, "\r\n") ||
		utf8.RuneCountInString(summary) > summaryMax {
		return fmt.Errorf("%w: %q needs a one-line summary of at most %d runes", ErrRegistration, label, summaryMax)
	}

	return nil
}

// checkHelpArgs refuses a positional the help page would print without a
// name or a gloss.
func checkHelpArgs(label string, s *Sub) error {
	if len(s.Help.Args) != s.Arity {
		return fmt.Errorf("%w: %q takes %d positional(s) but glosses %d",
			ErrRegistration, label, s.Arity, len(s.Help.Args))
	}
	for _, a := range s.Help.Args {
		if strings.TrimSpace(a.Name) == "" || strings.TrimSpace(a.Gloss) == "" {
			return fmt.Errorf("%w: %q has a positional without a name or a gloss", ErrRegistration, label)
		}
	}

	return nil
}

// checkHelpExamples refuses a sub with no example, or with one that does not
// invoke this very sub.
func checkHelpExamples(label string, examples []Example) error {
	if len(examples) == 0 {
		return fmt.Errorf("%w: %q needs at least one example", ErrRegistration, label)
	}
	prefix := commandPrefix + label
	for _, ex := range examples {
		if ex.Cmd != prefix && !strings.HasPrefix(ex.Cmd, prefix+" ") {
			return fmt.Errorf("%w: %q has an example that does not run it: %q", ErrRegistration, label, ex.Cmd)
		}
	}

	return nil
}

// checkHelpFlags refuses a declared flag the page would list without a
// description.
func checkHelpFlags(v *Verb, s *Sub) error {
	var bare []string
	flagSet(v.Name, s.Name, s, new(bool)).VisitAll(func(f *flag.Flag) {
		if strings.TrimSpace(f.Usage) == "" {
			bare = append(bare, f.Name)
		}
	})
	if len(bare) > 0 {
		return fmt.Errorf("%w: %q declares flag(s) without a description: %v", ErrRegistration, name(v, s), bare)
	}

	return nil
}

// checkEpicMarkers validates the §6.2 strip markers at registration time: a
// positional the dispatcher will rewrite has to exist, and a marked flag has
// to be one this sub declares. Both mistakes are silent otherwise — a marked
// flag nobody registered is simply never stripped — and a tolerance that is
// only sometimes applied is worse than one that is not applied at all.
func checkEpicMarkers(v *Verb, s *Sub) error {
	if s.EpicSlug && s.Arity == 0 {
		return fmt.Errorf("%w: %q %q marks an epic positional but takes none",
			ErrRegistration, v.Name, s.Name)
	}
	if len(s.EpicFlags) == 0 {
		return nil
	}
	fs := flagSet(v.Name, s.Name, s, new(bool))
	for _, flagName := range s.EpicFlags {
		if fs.Lookup(flagName) == nil {
			return fmt.Errorf("%w: %q %q marks flag %q, which it does not declare",
				ErrRegistration, v.Name, s.Name, flagName)
		}
	}

	return nil
}

// Names returns the registered verb names, sorted, for usage output.
func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.verbs))
	for n := range r.verbs {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// Verbs returns every registered verb, for structural tests: the
// registry's guarantees are only guarantees if a test can enumerate what
// carries them.
func (r *Registry) Verbs() []*Verb {
	verbs := make([]*Verb, 0, len(r.verbs))
	for _, n := range r.Names() {
		verbs = append(verbs, r.verbs[n])
	}
	return verbs
}

// boolFlags names every flag some registered sub declares as boolean, the
// shared --json included: the journal's argv reading needs to know which
// flags take no value (task #422). A name boolean in one sub and valued in
// another is read as boolean, which can only keep a positional as typed.
func (r *Registry) boolFlags() map[string]bool {
	out := map[string]bool{}
	var discard bool
	for _, v := range r.Verbs() {
		for i := range v.Subs {
			sub := &v.Subs[i]
			flagSet(v.Name, sub.Name, sub, &discard).VisitAll(func(f *flag.Flag) {
				if b, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && b.IsBoolFlag() {
					out[f.Name] = true
				}
			})
		}
	}

	return out
}

// flagSet builds the FlagSet for one sub exactly as §3.2 (b) requires:
// ContinueOnError so the JSON contract owns the exit, output discarded and
// Usage suppressed because the package's own prints bypass both the JSON
// shape and the discarded writer otherwise.
func flagSet(verb, sub string, s *Sub, jsonOut *bool) *flag.FlagSet {
	name := verb
	if sub != "" {
		name += " " + sub
	}
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	fs.BoolVar(jsonOut, "json", false, "machine-readable output")
	if s.Flags != nil {
		s.Flags(fs)
	}
	return fs
}

// jsonError is the §6.1 error shape: {"error":{"code","message","hint"}},
// with `hint` omitted when empty.
type jsonError struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Hint    string `json:"hint,omitempty"`
	} `json:"error"`
}

// hintMax is §6.1's hint bound in bytes (amendment
// `help-is-a-page-and-a-refusal-points-at-it`).
const hintMax = 120

// hintCommand and hintFilename are the two shapes a hint may take: a
// runnable `strk` command spelled only in registered-name characters, or a
// repository-relative filename. Neither admits a control byte, an absolute
// path or narration.
var (
	hintCommand  = regexp.MustCompile(`^strk [a-z0-9 -]+$`)
	hintFilename = regexp.MustCompile(`^[A-Za-z0-9._-]+(/[A-Za-z0-9._-]+)*$`)
)

// boundHint returns the hint when it meets §6.1's bound and "" otherwise: a
// hint that cannot meet the bound is omitted, never truncated, because half
// a command is not a runnable one.
func boundHint(h string) string {
	if len(h) > hintMax {
		return ""
	}
	if hintCommand.MatchString(h) {
		return h
	}
	if hintFilename.MatchString(h) && !strings.Contains(h, "..") {
		return h
	}

	return ""
}

// emitError writes the one error shape the contract allows. Dispatcher
// errors are always the JSON object: the callers that must parse a refusal
// are agents, and two formats would mean guessing which one came back. The
// hint bound is enforced here, at the single writer, so no refusal site can
// print a hint the contract forbids.
func emitError(w io.Writer, code, message, hint string) {
	var e jsonError
	e.Error.Code = code
	e.Error.Message = message
	e.Error.Hint = boundHint(hint)
	b, err := json.Marshal(e)
	if err != nil {
		// Unreachable for a two-string struct; the contract still holds.
		b = []byte(`{"error":{"code":"internal","message":"error encoding failed"}}`)
	}
	_, _ = fmt.Fprintf(w, "%s\n", b)
}

// EmitJSON writes one JSON document to a verb's stdout: the SUCCESS
// counterpart of emitError's shape rule (§6.1). The registry wires --json on
// every sub, so a sub that answered a successful run with prose gave a
// scripted caller a parseable document exactly when the call failed — the
// defect task #108 collected across the catalog. Every package's verbs share
// this one encoder so the two channels cannot drift in framing.
//
// The encode failure is returned rather than swallowed: a shape this
// function cannot marshal is a programmer error in the verb, and the §6.1
// mapper classes it as infrastructure rather than letting the run exit 0
// having printed nothing.
//
// `&`, `<` and `>` stand as themselves: the pre-commit hook cuts a ref name
// out of this text, and an escaped one names no ref.
func EmitJSON(e *Env, v any) error {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil { // Encode ends the document with the line feed
		return fmt.Errorf("encode: %w", err)
	}
	_, _ = e.Stdout.Write(b.Bytes())

	return nil
}

// CodedError carries its §6.1 classification. Verbs return it when they
// refuse; the mapper turns everything else into the right exit by
// inspecting driver codes.
type CodedError struct {
	Code    string
	Message string
	Status  int // 1 refusal, 2 environment/infrastructure
	// Hint is the §6.1 pointer to what to run next: one `strk` command or
	// one repository-relative filename. Empty means none; the single writer
	// (emitError) drops a hint that breaks the bound rather than printing it.
	Hint string
}

func (c *CodedError) Error() string { return c.Message }

// WithHint attaches a hint to the refusal and returns it, so a refusal site
// reads as one expression. The bound is not checked here: it is enforced
// once, where the error object is written.
func (c *CodedError) WithHint(h string) *CodedError {
	c.Hint = h
	return c
}

// Usage builds the exit-2 usage refusal the dispatcher emits for every
// shape violation: wrong arity, unknown verb, leftover tokens, a flag
// token where a positional belongs.
func Usage(format string, args ...any) *CodedError {
	return &CodedError{Code: "usage", Message: fmt.Sprintf(format, args...), Status: exitInfra}
}
