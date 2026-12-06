package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"

	"github.com/Spoloborota/selftracked/internal/telemetry"
	"github.com/Spoloborota/selftracked/internal/version"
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
//	(c) -h/--help prints the sub's help page to stdout and exits 0;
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
//
// A call whose reader has gone (`strk list | head -1`) is ended by SIGPIPE at
// its next write, and no deferred close survives a signal: onBrokenPipe
// closes the record at that write, before the signal ends the process, and
// the deferred close then leaves a record already closed alone.
func Run(r *Registry, e *Env, args []string) (status int) { //nolint:nonamedreturns // the recover frame rewrites it
	telemetry.ResetPublished()
	rec := telemetry.Begin()
	recorded := journalArgv(args, r.boolFlags())
	if unresolved(args) == telemetry.HelpVerb {
		// The tokens after the help or version token are the page's topic
		// (§6.1): caller-typed on a path that runs nothing, so each takes
		// the bound an echoed token takes, and a flag's value typed there the
		// form it has in argv (§14). The help or version token itself is left
		// out of that reading, or `-h` would take the topic as its value.
		recorded = slices.Concat(args[:1], journalArgv(args[1:], r.boolFlags()))
		rec.Positionals = clipAll(recorded[1:])
	}
	rec.Argv = clipAll(recorded)
	// The dispatcher installs the absent sentinel before any verb runs, so
	// a verb that reports no row count is recorded as having reported none
	// rather than as having produced zero rows.
	e.Rows = RowsAbsent
	code, message := "", ""
	closed := false
	defer onBrokenPipe(e, func() {
		closed = true
		closeRecord(e, rec, exitSigpipe, "", "")
	})()
	defer func() {
		if p := recover(); p != nil {
			status, code, message = exitInfra, codeUnclassified, fmt.Sprintf("panic: %v", p)
			emitError(e.Stderr, code, message, "")
			_, _ = e.Stderr.Write(debug.Stack())
		}
		if !closed {
			closeRecord(e, rec, status, code, journalMessage(message, args, recorded))
		}
	}()
	status, code, message = runOnce(r, e, args, rec)

	return status
}

// runOnce is Run's body: one dispatch, and the §6.1 outcome triple the
// envelope and the journal both read. It is split out so the recover frame
// above wraps a single call rather than the parsing itself.
func runOnce(r *Registry, e *Env, args []string, rec *telemetry.Record) (int, string, string) {
	e.registry = r
	err := dispatch(r, e, args, rec)
	if err == nil {
		return 0, "", ""
	}
	if coded, ok := errors.AsType[*CodedError](err); ok {
		emitError(e.Stderr, coded.Code, coded.Message, coded.Hint)

		return coded.Status, coded.Code, coded.Message
	}
	// A verb error without classification goes through the §6.1 mapper:
	// constraint-family refusals exit 1, infrastructure exits 2.
	status, errCode := classify(err)
	emitError(e.Stderr, errCode, err.Error(), "")

	return status, errCode, err.Error()
}

// closeRecord finishes the record with what the invocation reported. The
// verb layer publishes the `state` snapshot and the touched ids from the
// connection it held; a verb that filled Env directly overrides that, which
// is how a door with a natural row count or a naturally named entity
// reports one. The two write markers come from the commit and the file
// writes that happened, never from a verb's declaration.
func closeRecord(e *Env, rec *telemetry.Record, status int, code, message string) {
	state, touched := telemetry.Published()
	if e.State != nil {
		state = e.State
	}
	if len(e.Touched) > 0 {
		touched = e.Touched
	}
	rec.State, rec.Touched, rec.Rows = state, touched, e.Rows
	rec.WroteRow, rec.WroteFile = telemetry.PublishedWrites()
	rec.Close(status, code, message)
}

// clipWords is clip over each space-separated word of a message the flag
// parser built around the caller's token (`flag provided but not defined:
// -TOKEN`), so the refusal never echoes a token past the bound the other
// refusals keep (task #488).
func clipWords(msg string) string {
	words := strings.Split(msg, " ")
	for i, w := range words {
		words[i] = clip(w)
	}

	return strings.Join(words, " ")
}

// journalArgv is the argv §6.1 records on a shape violation: a flag's value
// takes the form an accepted call's flags take (telemetry.StructuredOrDigest)
// — the part after `=` in `--note=…`, and the token after any flag that is
// not boolean, whatever that token starts with, since flag.Parse takes it as
// the value — so a refused call keeps no more of the text than an accepted
// one (task #422). A flag no sub registers is read as taking a value, which
// can only digest more. Tokens after `--` are positionals and stay as typed.
// It is a fresh slice; the caller's argv is never rewritten.
func journalArgv(args []string, boolFlags map[string]bool) []string {
	out := slices.Clone(args)
	for i := 0; i < len(out); i++ {
		tok := out[i]
		if tok == "--" {
			break
		}
		if len(tok) < 2 || tok[0] != '-' {
			continue
		}
		name, value, inline := strings.Cut(strings.TrimLeft(tok, "-"), "=")
		if inline {
			out[i] = tok[:len(tok)-len(value)] + telemetry.StructuredOrDigest(name, value)

			continue
		}
		if boolFlags[name] || i+1 >= len(out) {
			continue
		}
		i++
		out[i] = telemetry.StructuredOrDigest(name, out[i])
	}

	return out
}

// verbMeant names the command for the verbs agents type from other trackers'
// vocabulary (the invocation journal's unknown-verb refusals, #298).
var verbMeant = map[string]string{
	"task":     "strk show N, strk list or strk create --title T",
	"tasks":    "strk list",
	"ls":       "strk list",
	"add":      "strk create --title T",
	"note":     "strk edit N --append-note TEXT",
	"journal":  "strk telemetry tail",
	"artifact": "strk link or strk show CLASS:PATH",
}

// badFlagSyntax is the head of the one flag-parser error that carries a whole
// token unquoted (`bad flag syntax: ---note=…`).
const badFlagSyntax = "bad flag syntax: "

// journalMessage is the refusal message as §6.1 records it: each token
// journalArgv rewrote is replaced there by its recorded form, so the record's
// message keeps no more of a free-text value than its argv does (§14). A
// refusal quotes a token as %q of its clip, except the flag parser's
// badFlagSyntax, which ends the message with the token unquoted, cut by
// clipWords in parseFlags and by clip over the whole error in serveVersion.
// What is printed stays as typed. typed is the caller's argv, recorded is
// Run's unclipped reading of it, index for index.
func journalMessage(message string, typed, recorded []string) string {
	kept := message
	for i, tok := range typed {
		if tok == "" || recorded[i] == tok {
			continue
		}
		for _, echo := range []string{badFlagSyntax + clipWords(tok), clip(badFlagSyntax + tok)} {
			if head, ok := strings.CutSuffix(message, echo); ok {
				return head + badFlagSyntax + clip(recorded[i])
			}
		}
		kept = strings.ReplaceAll(kept, strconv.Quote(clip(tok)), strconv.Quote(clip(recorded[i])))
	}

	return kept
}

// clipAll is clip over a whole argv: the copy §6.1's `cmd.argv` records,
// each token held to the bound a refusal echo is (owner ruling J-2). It is a
// fresh slice, so the caller's argv is never rewritten.
func clipAll(args []string) []string {
	out := make([]string, len(args))
	for i, tok := range args {
		out[i] = clip(tok)
	}

	return out
}

// The dispatcher's own tokens (§6.1, the help surface): recognised only in
// the verb slot (`help` and the two help flags also in the subverb slot),
// never as a positional, and refused as a verb or subverb name at
// registration.
const (
	helpShort   = "-h"
	helpLong    = "--help"
	helpWord    = "help"
	versionLong = "--version"
	versionWord = "version"
)

func isHelpToken(tok string) bool { return tok == helpShort || tok == helpLong }

// dispatch resolves the invocation and runs it, filling the journal record
// as each part of it becomes known: the verb once resolved, the subverb,
// the positionals, and the flags that were actually SET. A token that
// names no verb is recorded as `<unknown>` in cmd.verb; the token itself
// reaches the record in cmd.argv and in the refusal's message, each clipped
// to 40 runes, and a free-text flag's value there only as its length and
// digest (§6.1). A help or
// version token in the verb slot (help, -h, --help, version, --version) is
// recorded as `<help>`, whether it was served or refused; a help token
// served after a verb or subverb is recorded under that verb. Every return
// that served a help page marks the record as help (§6.1) through
// answered, so a verb's help is never journalled as a bare successful call.
func dispatch(r *Registry, e *Env, args []string, rec *telemetry.Record) error {
	// Named before resolveVerb, which writes a page itself: a call cut short
	// at that write is recorded there (onBrokenPipe). Run has set a help
	// call's positionals by now, for the same reason.
	rec.Verb = unresolved(args)
	verb, rest, done, err := resolveVerb(r, e, args)
	if done {
		return answered(rec, isPageToken(args[0]), err)
	}
	if err != nil {
		return err
	}
	rec.Verb = verb.Name
	sub, rest, done, err := resolveSub(e, verb, rest)
	if done || err != nil {
		return answered(rec, done, err)
	}
	rec.Sub = sub.Name
	pos, remainder, done, err := splitPositionals(e, verb, sub, rest)
	if done || err != nil {
		return answered(rec, done, err)
	}
	rec.Positionals = pos

	fs, done, err := parseFlags(e, verb, sub, remainder)
	if done || err != nil {
		return answered(rec, done, err)
	}
	rec.Flags = telemetry.FlagValues(fs)

	// §6.1: every verb begins with the version gate — refusal, migration
	// escalation, or pass — before any verb code and before the §8.4
	// divergence check that write verbs run next (§8.6).
	if err := versionGate(e, verb.Name); err != nil {
		return err
	}

	return runSub(e, verb, sub, pos, fs)
}

// answered records §6.1's `cmd.help` for an early return and hands the
// outcome on unchanged. A help page answered the invocation only when one
// was served (page) and nothing was refused: `version` serves no page, and
// the index a two-level verb prints beside its missing-subverb refusal
// answers nothing — that call is the `usage` refusal it exits with.
func answered(rec *telemetry.Record, page bool, err error) error {
	rec.Help = page && err == nil

	return err
}

// isPageToken reports whether a verb-slot token asks for a help page rather
// than the version.
func isPageToken(tok string) bool { return isHelpToken(tok) || tok == helpWord }

// unresolved names the verb of an invocation that resolved none: an empty
// argv asked for nothing, a help or version token asked for help, anything
// else asked for a verb that does not exist.
func unresolved(args []string) string {
	if len(args) == 0 {
		return telemetry.NoVerb
	}
	if isPageToken(args[0]) || args[0] == versionLong || args[0] == versionWord {
		return telemetry.HelpVerb
	}

	return telemetry.UnknownVerb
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
			return Usage("%s: --%s: %v", name(v, s), flagName, err).WithHint(helpHint(v, s))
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
			Hint:   hintRefs,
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

	return &CodedError{Code: coded.Code, Message: message, Status: coded.Status, Hint: coded.Hint}
}

// parseFlags runs §3.2 (b) and (c) plus (a)'s back half: parse errors are
// the JSON object, ErrHelp is stdout usage, and leftover tokens refuse —
// stdlib parks them in Args() without complaint, so silence would drop
// them.
func parseFlags(e *Env, verb *Verb, sub *Sub, remainder []string) (*flag.FlagSet, bool, error) {
	fs := flagSet(verb.Name, sub.Name, sub, &e.JSON)
	if err := fs.Parse(remainder); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printSubPage(e, verb, sub)
			return nil, true, nil
		}
		msg := clipWords(err.Error())
		// The usage line is not appended after badFlagSyntax: journalMessage
		// scrubs that token's value only where it ends the message.
		if !strings.HasPrefix(msg, badFlagSyntax) {
			msg += "; usage: " + sub.Usage
		}
		return nil, false, Usage("%s: %s", name(verb, sub), msg).WithHint(helpHint(verb, sub))
	}
	if extra := fs.Args(); len(extra) > 0 {
		// A help token among the surplus tokens is served, not refused (owner
		// ruling 14): the caller asked for the page, whatever else it typed —
		// unless it follows a `--` end-of-options marker, where every token
		// is a literal positional by convention. flag.FlagSet.Parse consumes
		// a "--" that ends flag parsing, so extra is a suffix of remainder; a
		// "--" right before that suffix, or one inside it, closes the scan.
		if !endedByDoubleDash(remainder, extra) && slices.ContainsFunc(beforeDoubleDash(extra), isHelpToken) {
			printSubPage(e, verb, sub)
			return nil, true, nil
		}
		return nil, false, Usage("%s: unexpected argument %q; usage: %s",
			name(verb, sub), clip(extra[0]), sub.Usage).WithHint(helpHint(verb, sub))
	}
	return fs, false, nil
}

// endedByDoubleDash reports whether flag parsing stopped at a "--" marker,
// which flag.FlagSet.Parse consumes: the token before extra's suffix.
func endedByDoubleDash(remainder, extra []string) bool {
	i := len(remainder) - len(extra) - 1
	return i >= 0 && remainder[i] == "--"
}

// beforeDoubleDash returns the tokens of extra ahead of its first "--".
func beforeDoubleDash(extra []string) []string {
	if i := slices.Index(extra, "--"); i >= 0 {
		return extra[:i]
	}
	return extra
}

// resolveVerb finds the verb, serving the help and version tokens and
// refusing unknown or absent tokens. done=true means the invocation was a
// help or version request, served or refused; err then says which.
func resolveVerb(r *Registry, e *Env, args []string) (*Verb, []string, bool, error) {
	if len(args) == 0 {
		// A bare strk prints the root page AND refuses (owner ruling H-D2):
		// the caller asked for nothing, and still learns what there is.
		writePage(e, rootPage(r))
		return nil, nil, false, Usage("a verb is required; one of: %s",
			strings.Join(r.Names(), " ")).WithHint(helpHint(nil, nil))
	}
	switch args[0] {
	case helpShort, helpLong, helpWord:
		return nil, nil, true, serveHelp(r, e, args[1:])
	case versionLong, versionWord:
		return nil, nil, true, serveVersion(e, args[1:])
	}
	verb, ok := r.verbs[args[0]]
	if !ok {
		meant := ""
		if m, ok := verbMeant[args[0]]; ok {
			meant = "; did you mean " + m + "?"
		}
		return nil, nil, false, Usage("unknown verb %q%s; one of: %s",
			clip(args[0]), meant, strings.Join(r.Names(), " ")).WithHint(helpHint(nil, nil))
	}
	return verb, args[1:], false, nil
}

// serveHelp answers `strk help [<verb> [<sub>]]` and `strk help refs`. Any
// token past what names a page is a usage refusal pointing at the root page.
func serveHelp(r *Registry, e *Env, rest []string) error {
	if len(rest) == 0 {
		writePage(e, rootPage(r))
		return nil
	}
	if rest[0] == refsTopic {
		if len(rest) > 1 {
			return helpExtra(rest[1])
		}
		writePage(e, glossary)
		return nil
	}
	verb, ok := r.verbs[rest[0]]
	if !ok {
		return Usage("help: no verb or topic %q; one of: %s %s",
			clip(rest[0]), refsTopic, strings.Join(r.Names(), " ")).WithHint(helpHint(nil, nil))
	}

	return helpVerbPage(e, verb, rest[1:])
}

// helpVerbPage serves `strk help <verb> [<sub>]` once the verb resolved: the
// sub's page on a one-level verb, the index or a sub's page on a two-level
// one.
func helpVerbPage(e *Env, verb *Verb, rest []string) error {
	if verb.Subs[0].Name == "" {
		if len(rest) > 0 {
			return helpExtra(rest[0])
		}
		printSubPage(e, verb, &verb.Subs[0])
		return nil
	}
	if len(rest) == 0 {
		writePage(e, subIndex(verb))
		return nil
	}
	sub := findSub(verb, rest[0])
	if sub == nil {
		return Usage("help: unknown %s subverb %q; one of: %s",
			verb.Name, clip(rest[0]), subNames(verb)).WithHint(helpHint(verb, nil))
	}
	if len(rest) > 1 {
		return helpExtra(rest[1])
	}
	printSubPage(e, verb, sub)
	return nil
}

// helpExtra is the refusal for a token past a complete help or version
// request.
func helpExtra(tok string) error {
	return Usage("unexpected argument %q after a complete help or version request", clip(tok)).
		WithHint(helpHint(nil, nil))
}

// versionDoc is `strk version --json`'s one document.
type versionDoc struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// serveVersion answers `strk --version` and `strk version`: `strk <version>`
// as text, or with --json the one document {"name","version"}. It takes no
// other flag and no argument.
func serveVersion(e *Env, rest []string) error {
	jsonOut := false
	fs := flag.NewFlagSet(versionWord, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	fs.BoolVar(&jsonOut, "json", false, "machine-readable output")
	if err := fs.Parse(rest); err != nil {
		return Usage("version: %s", clip(err.Error())).WithHint(helpHint(nil, nil))
	}
	if extra := fs.Args(); len(extra) > 0 {
		return helpExtra(extra[0])
	}
	if jsonOut {
		return EmitJSON(e, versionDoc{Name: "strk", Version: version.Current()})
	}
	writePage(e, version.String()+"\n")
	return nil
}

// resolveSub pops the subverb token BEFORE positionals (§6.2). done=true
// means help was served and dispatch is complete.
func resolveSub(e *Env, verb *Verb, rest []string) (*Sub, []string, bool, error) {
	sub := &verb.Subs[0]
	if sub.Name == "" {
		return sub, rest, false, nil
	}
	if len(rest) > 0 && (isHelpToken(rest[0]) || rest[0] == helpWord) {
		writePage(e, subIndex(verb))
		return nil, nil, true, nil
	}
	if len(rest) == 0 || strings.HasPrefix(rest[0], "-") {
		// A two-level verb given no subverb prints its index AND refuses,
		// the rule a bare strk follows for a missing verb.
		writePage(e, subIndex(verb))
		return nil, nil, false, Usage("%s needs a subverb; one of: %s",
			verb.Name, subNames(verb)).WithHint(helpHint(verb, nil))
	}
	if found := findSub(verb, rest[0]); found != nil {
		return found, rest[1:], false, nil
	}
	return nil, nil, false, Usage("unknown %s subverb %q; one of: %s",
		verb.Name, clip(rest[0]), subNames(verb)).WithHint(helpHint(verb, nil))
}

// splitPositionals enforces §3.2 (a)'s front half and the leading-dash
// rule: count the leading tokens that can legally be positionals — no
// positional domain (ids, slugs, S-ids, statuses, refs, roots) admits a
// leading dash — and refuse in both short directions before popping.
func splitPositionals(e *Env, verb *Verb, sub *Sub, rest []string) ([]string, []string, bool, error) {
	available := availablePositionals(rest)
	if sub.StoryPair && available == 1 && sub.Arity == 2 {
		if slug, sid, ok := splitStoryRef(rest[0]); ok {
			// A new slice: rest is a window on the caller's argv.
			rest = append([]string{epicPrefix + slug, sid}, rest[1:]...)
			available = 2
		}
	}
	if available >= sub.Arity {
		return rest[:sub.Arity], rest[sub.Arity:], false, nil
	}
	if len(rest) > available {
		if isHelpToken(rest[available]) {
			printSubPage(e, verb, sub)
			return nil, nil, true, nil
		}
		return nil, nil, false, Usage("%s: %q cannot be a positional (positionals never start with '-'); usage: %s",
			name(verb, sub), clip(rest[available]), sub.Usage).WithHint(helpHint(verb, sub))
	}
	return nil, nil, false, Usage("%s expects %d positional(s), got %d; usage: %s",
		name(verb, sub), sub.Arity, available, sub.Usage).WithHint(helpHint(verb, sub))
}

// splitStoryRef splits a story's §4 reference `epic:SLUG/SID` into its two
// halves. It checks the shape of the reference only: the halves then pass the
// same screens a split pair passes, so a malformed slug or story id is refused
// by the door that would have refused it typed apart.
func splitStoryRef(token string) (string, string, bool) {
	body, ok := strings.CutPrefix(token, epicPrefix)
	if !ok {
		return "", "", false
	}
	slug, sid, ok := strings.Cut(body, "/")
	if !ok || slug == "" || sid == "" || strings.Contains(sid, "/") {
		return "", "", false
	}

	return slug, sid, true
}

// availablePositionals counts the leading tokens that could be positionals:
// no positional domain admits a leading dash.
func availablePositionals(rest []string) int {
	n := 0
	for n < len(rest) && !strings.HasPrefix(rest[n], "-") {
		n++
	}

	return n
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

// writePage writes one rendered help page to stdout in a single write.
func writePage(e *Env, page string) { _, _ = io.WriteString(e.Stdout, page) }

func printSubPage(e *Env, v *Verb, s *Sub) { writePage(e, subPage(v, s)) }

// helpHint is the §6.1 hint a dispatcher usage refusal carries: `strk help`
// with no verb, `strk help <verb>` with no sub, `strk help <verb> [<sub>]`
// otherwise. It is built only from registered names, so it never echoes a
// token the caller typed.
func helpHint(v *Verb, s *Sub) string {
	if v == nil {
		return hintRoot
	}
	if s == nil {
		return hintRoot + " " + v.Name
	}

	return hintRoot + " " + name(v, s)
}
