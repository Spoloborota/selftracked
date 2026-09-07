// Package cli is the dispatcher: the closed verb registry, the §3.2
// parsing obligations, the §6.1 exit contract and JSON error shape. Verbs
// register here; nothing here knows what any verb does. The registry is the
// "closed set" of §1: an agent gets exactly the verbs it declares, and a
// token that is not one of them is a usage refusal, never a guess.
package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"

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
	// Migrated carries the version gate's §8.6 outcome ("vK→vN") into the
	// one verb that reports it in JSON — prime (§11.1). Empty on every
	// invocation that did not migrate.
	Migrated string

	// The three carriers §6.1's journal reads at the close of an
	// invocation. They are the verb's to fill and nothing else's: no verb
	// reads them, no output depends on them, and a verb that fills none is
	// recorded as having reported none.
	//
	// Rows is the row count of the verb's primary output; RowsAbsent — the
	// value the dispatcher installs before every verb — means "not
	// reported", which is a different fact from zero rows.
	Rows int
	// Touched names the entity ids this invocation wrote, in §4 spelling.
	Touched []string
	// State is the frontier as the verb's own connection saw it. Nil on
	// every invocation that opened no database, and the group is then
	// omitted from the record rather than written as zeros.
	State *StateSnapshot
}

// StateSnapshot is §6.1's `state` group, spelled once in internal/telemetry
// and named here so a verb filling Env never imports the journal to do it.
type StateSnapshot = telemetry.StateSnapshot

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
}

// Verb is a named entry in the closed set.
type Verb struct {
	Name string
	Subs []Sub
}

// Registry is the closed verb set. The zero value is empty and usable;
// main installs the catalog, tests install fixtures.
type Registry struct {
	verbs map[string]*Verb
}

// ErrRegistration wraps every malformed registration: these are
// programmer errors caught at startup, not runtime conditions.
var ErrRegistration = errors.New("invalid verb registration")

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
		if err := checkEpicMarkers(v, s); err != nil {
			return err
		}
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

// jsonError is the §6.1 error shape: {"error":{"code","message"}}.
type jsonError struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// emitError writes the one error shape the contract allows. Dispatcher
// errors are always the JSON object: the callers that must parse a refusal
// are agents, and two formats would mean guessing which one came back.
func emitError(w io.Writer, code, message string) {
	var e jsonError
	e.Error.Code = code
	e.Error.Message = message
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
func EmitJSON(e *Env, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("encode: %w", err)
	}
	_, _ = fmt.Fprintf(e.Stdout, "%s\n", b)

	return nil
}

// CodedError carries its §6.1 classification. Verbs return it when they
// refuse; the mapper turns everything else into the right exit by
// inspecting driver codes.
type CodedError struct {
	Code    string
	Message string
	Status  int // 1 refusal, 2 environment/infrastructure
}

func (c *CodedError) Error() string { return c.Message }

// Usage builds the exit-2 usage refusal the dispatcher emits for every
// shape violation: wrong arity, unknown verb, leftover tokens, a flag
// token where a positional belongs.
func Usage(format string, args ...any) *CodedError {
	return &CodedError{Code: "usage", Message: fmt.Sprintf(format, args...), Status: exitInfra}
}
