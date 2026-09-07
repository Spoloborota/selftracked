package cli

import (
	"errors"
	"flag"
	"fmt"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/Spoloborota/selftracked/internal/telemetry"
)

// tokenClip bounds an argv token a dispatcher refusal quotes back. It is the
// landed 40 of internal/verb's `bounded` and internal/ref's `clip`, on the
// same kind of value and for the same reason: §11.1 fixes the argv tier at
// 40, and a refusal that echoes an unbounded token pours the caller's own
// flood into the diagnostic another agent reads. The constant is declared
// here rather than imported because the dispatcher is the base of the
// package graph — internal/verb's bound is package-local to it, and inverting
// the dependency to share one number would put the catalog above the
// dispatcher that runs it.
const tokenClip = 40

// clip is that bound, cut by RUNE so a multi-byte character is never halved,
// with the trailing marker §5.9's `detail` convention uses.
func clip(s string) string {
	runes := []rune(s)
	if len(runes) <= tokenClip {
		return s
	}
	return string(runes[:tokenClip]) + "…"
}

// Run dispatches one invocation and returns the process exit code. It owns
// every §3.2 parsing obligation:
//
//	(a) arity checked in both directions before positionals are popped;
//	    leftover tokens after flag parsing refuse instead of dropping;
//	(b) flag parse errors become the JSON error object, exit 2;
//	(c) -h/--help prints the usage line to stdout and exits 0;
//	and the leading-dash rule: a -token is never accepted as a positional.
//
// It is also §6.1's journal frame: this is "the single dispatcher, at the
// process's own close" — the one place that sees the resolved verb, the
// flags as set, the exit and the refusal message together — so the record
// is built here and written by the deferred close below, whatever the
// invocation did.
//
// That same defer RECOVERS. A panic is an unclassified failure, so it takes
// the §6.1 environment/infrastructure exit and the mapper's own code, the
// message is the panic value behind a `panic:` marker, and it leaves
// through the ordinary error envelope FIRST: the caller that must parse a
// failure is an agent, and it parses the first line. The recovered stack
// follows on stderr AFTER that line, because a crash whose trace was
// swallowed costs the operator the only evidence of where it happened; a
// reader that parses the envelope has already stopped at the newline. The
// trace stays out of the record — `result.message` keeps the panic value
// alone, since a stack carries absolute paths §14 forbids in the journal.
// The record is written after the outcome is known, so a panicked
// invocation is journalled at ERROR like any other exit-2 run.
func Run(r *Registry, e *Env, args []string) (status int) { //nolint:nonamedreturns // the recover frame rewrites it
	telemetry.ResetPublished()
	rec := telemetry.Begin()
	rec.Argv = args
	// The dispatcher installs the absent sentinel before any verb runs, so
	// a verb that reports no row count is recorded as having reported none
	// rather than as having produced zero rows.
	e.Rows = RowsAbsent
	code, message := "", ""
	defer func() {
		if p := recover(); p != nil {
			status, code, message = exitInfra, codeUnclassified, fmt.Sprintf("panic: %v", p)
			emitError(e.Stderr, code, message)
			_, _ = e.Stderr.Write(debug.Stack())
		}
		closeRecord(e, rec, status, code, message)
	}()
	status, code, message = runOnce(r, e, args, rec)

	return status
}

// runOnce is Run's body: one dispatch, and the §6.1 outcome triple the
// envelope and the journal both read. It is split out so the recover frame
// above wraps a single call rather than the parsing itself.
func runOnce(r *Registry, e *Env, args []string, rec *telemetry.Record) (int, string, string) {
	err := dispatch(r, e, args, rec)
	if err == nil {
		return 0, "", ""
	}
	var coded *CodedError
	if errors.As(err, &coded) {
		emitError(e.Stderr, coded.Code, coded.Message)

		return coded.Status, coded.Code, coded.Message
	}
	// A verb error without classification goes through the §6.1 mapper:
	// constraint-family refusals exit 1, infrastructure exits 2.
	status, errCode := classify(err)
	emitError(e.Stderr, errCode, err.Error())

	return status, errCode, err.Error()
}

// closeRecord finishes the record with what the invocation reported. The
// verb layer publishes the `state` snapshot and the touched ids from the
// connection it held; a verb that filled Env directly overrides that, which
// is how a door with a natural row count or a naturally named entity
// reports one.
func closeRecord(e *Env, rec *telemetry.Record, status int, code, message string) {
	state, touched := telemetry.Published()
	if e.State != nil {
		state = e.State
	}
	if len(e.Touched) > 0 {
		touched = e.Touched
	}
	rec.State, rec.Touched, rec.Rows = state, touched, e.Rows
	rec.Close(status, code, message)
}

const (
	helpShort = "-h"
	helpLong  = "--help"
)

func isHelpToken(tok string) bool { return tok == helpShort || tok == helpLong }

// dispatch resolves the invocation and runs it, filling the journal record
// as each part of it becomes known: the verb once resolved, the subverb,
// the positionals, and the flags that were actually SET. A token that
// names no verb is recorded as `<unknown>` and never quoted into the
// record — the journal states that a wrong token was typed, never which,
// because a caller-authored token is unbounded text (§14).
func dispatch(r *Registry, e *Env, args []string, rec *telemetry.Record) error {
	verb, rest, done, err := resolveVerb(r, e, args)
	if done {
		rec.Verb = telemetry.HelpVerb

		return nil
	}
	if err != nil {
		rec.Verb = unresolved(args)

		return err
	}
	rec.Verb = verb.Name
	sub, rest, done, err := resolveSub(e, verb, rest)
	if done || err != nil {
		return err
	}
	rec.Sub = sub.Name
	pos, remainder, done, err := splitPositionals(e, verb, sub, rest)
	if done || err != nil {
		return err
	}
	rec.Positionals = pos

	fs, done, err := parseFlags(e, verb, sub, remainder)
	if done || err != nil {
		return err
	}
	rec.Flags = flagsAsSet(fs)

	// §6.1: every verb begins with the version gate — refusal, migration
	// escalation, or pass — before any verb code and before the §8.4
	// divergence check that write verbs run next (§8.6).
	if err := versionGate(e, verb.Name); err != nil {
		return err
	}

	return runSub(e, verb, sub, pos, fs)
}

// unresolved names the verb of an invocation that resolved none: an empty
// argv asked for nothing, anything else asked for a verb that does not
// exist.
func unresolved(args []string) string {
	if len(args) == 0 {
		return telemetry.NoVerb
	}

	return telemetry.UnknownVerb
}

// flagsAsSet is the `cmd.flags` group: the flags the caller EXPLICITLY set,
// with their values, which is what fs.Visit walks (fs.VisitAll would report
// every registered flag's default and say nothing about the invocation).
// The values are the owner's own words — `--gate 'make gates'` is the half
// of a record a prompt fix is written from (owner ruling J-1).
func flagsAsSet(fs *flag.FlagSet) map[string]string {
	set := map[string]string{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = f.Value.String() })

	return set
}

// runSub is the last two steps, kept together because they are one rule read
// in both directions: §6.2's strip normalizes every epic-naming token on the
// way in, and respell puts the caller's own spelling back into whatever
// refusal comes out.
func runSub(e *Env, verb *Verb, sub *Sub, pos []string, fs *flag.FlagSet) error {
	pos, typed, err := normalizeEpicTokens(verb, sub, pos, fs)
	if err != nil {
		return err
	}

	return respell(sub.Run(e, pos, fs), typed)
}

// epicPrefix is §4's epic reference head, the one spelling §6.2's strip
// removes: exact case, leading only.
const epicPrefix = "epic:"

// epicToken records one normalization: what the caller typed, and the value
// every door below saw instead. It exists so a refusal can quote the
// caller's own spelling — the strip moves the lookup, not the message.
type epicToken struct{ typed, normal string }

// normalizeEpicTokens is §6.2's ONE strip point: every marked value of this
// invocation, positional and flag alike, in one place above the verb bodies.
// No door can order its lookup before the strip, and a door that gains the
// marker tomorrow inherits the rule rather than a call it might forget.
func normalizeEpicTokens(v *Verb, s *Sub, pos []string, fs *flag.FlagSet) ([]string, []epicToken, error) {
	var typed []epicToken
	if s.EpicSlug {
		normal, stripped, err := stripEpicPrefix(v, s, pos[0])
		if err != nil {
			return nil, nil, err
		}
		if stripped {
			// The slice is rebuilt rather than written through: `pos` is a
			// window on the caller's argv, and a dispatcher that edited argv
			// in place would hand its next reader a value nobody typed.
			out := make([]string, len(pos))
			copy(out, pos)
			out[0] = normal
			typed = append(typed, epicToken{typed: pos[0], normal: normal})
			pos = out
		}
	}
	if err := normalizeEpicFlags(v, s, fs, &typed); err != nil {
		return nil, nil, err
	}

	return pos, typed, nil
}

// normalizeEpicFlags applies the same strip to a marked flag's PARSED value,
// which is why `--epic epic:SLUG` and `--epic=epic:SLUG` are one invocation:
// the stdlib parser has already reduced both spellings to the same value by
// the time this runs, so a rule written over the value cannot depend on which
// of two equivalent spellings the caller typed.
func normalizeEpicFlags(v *Verb, s *Sub, fs *flag.FlagSet, typed *[]epicToken) error {
	for _, flagName := range s.EpicFlags {
		f := fs.Lookup(flagName)
		if f == nil {
			continue // the registry refused this at startup; nothing to strip
		}
		normal, stripped, err := stripEpicPrefix(v, s, f.Value.String())
		if err != nil {
			return err
		}
		if !stripped {
			continue
		}
		*typed = append(*typed, epicToken{typed: f.Value.String(), normal: normal})
		if err := fs.Set(flagName, normal); err != nil {
			return Usage("%s: --%s: %v", name(v, s), flagName, err)
		}
	}

	return nil
}

// stripEpicPrefix removes ONE leading `epic:` and reports whether it did.
//
// The rules are the amendment's, and each has a reason the code cannot infer:
// once, so `epic:epic:demo` becomes `epic:demo` and is refused rather than
// quietly becoming a different epic's name; leading and exact-case, because
// §4 fixes the reference head as the literal `epic`; and a value that becomes
// EMPTY by stripping is refused here rather than handed on, because the empty
// string is §6.1's absent-flag sentinel and `list --epic epic:` would
// otherwise print the whole backlog at exit 0. A value that was empty BEFORE
// the strip carries no prefix, is untouched, and keeps that sentinel meaning.
func stripEpicPrefix(v *Verb, s *Sub, value string) (string, bool, error) {
	if !strings.HasPrefix(value, epicPrefix) {
		return value, false, nil
	}
	normal := value[len(epicPrefix):]
	if normal == "" {
		return "", false, &CodedError{
			Code: "usage",
			Message: fmt.Sprintf("%s: %q carries no slug; an epic is named SLUG or epic:SLUG",
				name(v, s), clip(value)),
			Status: exitRefusal,
		}
	}

	return normal, true, nil
}

// respell restores the caller's own spelling in a refusal the doors below
// composed from the stripped value. It is the strip's other half and sits at
// the same single point: `epic show epic:ghost` refuses `no epic
// "epic:ghost"` exactly as it did before the tolerance existed.
//
// The alternative — echoing the residue — mis-teaches: `epic:epic:demo`
// strips once to `epic:demo`, which this amendment makes a VALID spelling, so
// the refusal would print a working spelling as the one that failed. Only the
// %q-quoted form is substituted, and only after the same 40-rune clip every
// echoing door already applies, so a message that names the epic in the
// prefixed `epic:%s` shape is already correct and is left alone.
func respell(err error, typed []epicToken) error {
	if err == nil || len(typed) == 0 {
		return err
	}
	var coded *CodedError
	if !errors.As(err, &coded) {
		return err
	}
	message := coded.Message
	for _, t := range typed {
		message = strings.ReplaceAll(message, strconv.Quote(clip(t.normal)), strconv.Quote(clip(t.typed)))
	}
	if message == coded.Message {
		return err
	}

	return &CodedError{Code: coded.Code, Message: message, Status: coded.Status}
}

// parseFlags runs §3.2 (b) and (c) plus (a)'s back half: parse errors are
// the JSON object, ErrHelp is stdout usage, and leftover tokens refuse —
// stdlib parks them in Args() without complaint, so silence would drop
// them.
func parseFlags(e *Env, verb *Verb, sub *Sub, remainder []string) (*flag.FlagSet, bool, error) {
	fs := flagSet(verb.Name, sub.Name, sub, &e.JSON)
	if err := fs.Parse(remainder); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printSubUsage(e, sub)
			return nil, true, nil
		}
		return nil, false, Usage("%s: %v", name(verb, sub), err)
	}
	if extra := fs.Args(); len(extra) > 0 {
		return nil, false, Usage("%s: unexpected argument %q; usage: %s", name(verb, sub), clip(extra[0]), sub.Usage)
	}
	return fs, false, nil
}

// resolveVerb finds the verb, serving top-level help and refusing unknown
// or absent tokens. done=true means help was served.
func resolveVerb(r *Registry, e *Env, args []string) (*Verb, []string, bool, error) {
	if len(args) == 0 {
		return nil, nil, false, Usage("a verb is required; one of: %s", strings.Join(r.Names(), " "))
	}
	if isHelpToken(args[0]) {
		printTopUsage(e, r)
		return nil, nil, true, nil
	}
	verb, ok := r.verbs[args[0]]
	if !ok {
		return nil, nil, false, Usage("unknown verb %q; one of: %s", clip(args[0]), strings.Join(r.Names(), " "))
	}
	return verb, args[1:], false, nil
}

// resolveSub pops the subverb token BEFORE positionals (§6.2). done=true
// means help was served and dispatch is complete.
func resolveSub(e *Env, verb *Verb, rest []string) (*Sub, []string, bool, error) {
	sub := &verb.Subs[0]
	if sub.Name == "" {
		return sub, rest, false, nil
	}
	if len(rest) == 0 || strings.HasPrefix(rest[0], "-") {
		// -h on a two-level verb without a subverb still deserves the
		// usage lines, not a JSON refusal.
		if len(rest) > 0 && isHelpToken(rest[0]) {
			printVerbUsage(e, verb)
			return nil, nil, true, nil
		}
		return nil, nil, false, Usage("%s needs a subverb; one of: %s", verb.Name, subNames(verb))
	}
	for i := range verb.Subs {
		if verb.Subs[i].Name == rest[0] {
			return &verb.Subs[i], rest[1:], false, nil
		}
	}
	return nil, nil, false, Usage("unknown %s subverb %q; one of: %s", verb.Name, clip(rest[0]), subNames(verb))
}

// splitPositionals enforces §3.2 (a)'s front half and the leading-dash
// rule: count the leading tokens that can legally be positionals — no
// positional domain (ids, slugs, S-ids, statuses, refs, roots) admits a
// leading dash — and refuse in both short directions before popping.
func splitPositionals(e *Env, verb *Verb, sub *Sub, rest []string) ([]string, []string, bool, error) {
	available := 0
	for available < len(rest) && !strings.HasPrefix(rest[available], "-") {
		available++
	}
	if available >= sub.Arity {
		return rest[:sub.Arity], rest[sub.Arity:], false, nil
	}
	if len(rest) > available {
		if isHelpToken(rest[available]) {
			printSubUsage(e, sub)
			return nil, nil, true, nil
		}
		return nil, nil, false, Usage("%s: %q cannot be a positional (positionals never start with '-'); usage: %s",
			name(verb, sub), clip(rest[available]), sub.Usage)
	}
	return nil, nil, false, Usage("%s expects %d positional(s), got %d; usage: %s",
		name(verb, sub), sub.Arity, available, sub.Usage)
}

func name(v *Verb, s *Sub) string {
	if s.Name == "" {
		return v.Name
	}
	return v.Name + " " + s.Name
}

func subNames(v *Verb) string {
	names := make([]string, len(v.Subs))
	for i := range v.Subs {
		names[i] = v.Subs[i].Name
	}
	return strings.Join(names, " ")
}

func printTopUsage(e *Env, r *Registry) {
	_, _ = fmt.Fprintf(e.Stdout, "usage: selftracked <verb> [args]\nverbs: %s\n", strings.Join(r.Names(), " "))
}

func printVerbUsage(e *Env, v *Verb) {
	for i := range v.Subs {
		_, _ = fmt.Fprintf(e.Stdout, "usage: %s\n", v.Subs[i].Usage)
	}
}

func printSubUsage(e *Env, s *Sub) {
	_, _ = fmt.Fprintf(e.Stdout, "usage: %s\n", s.Usage)
}
