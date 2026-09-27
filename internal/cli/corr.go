package cli

import (
	"flag"
	"regexp"
	"slices"
	"strings"

	"github.com/Spoloborota/selftracked/internal/telemetry"
)

// xCorrLong and xCorrShort are §11.4's hidden dispatcher flag, spelled
// either way: Go's flag package accepts one dash or two for every flag it
// parses, so a sub's own FlagSet would recognise both spellings had it ever
// seen this flag. extractXCorr recognises the same set it would, plus the
// `=` form, so nothing falls through to a sub's FlagSet and leaks into
// `cmd.argv` (§11.4, §6.1).
const (
	xCorrLong  = "--x-corr"
	xCorrShort = "-x-corr"
)

// xCorrValueFromEquals reports the value carried by an `=`-joined token,
// `--x-corr=VALUE` or `-x-corr=VALUE`.
func xCorrValueFromEquals(tok string) (string, bool) {
	for _, prefix := range []string{xCorrLong + "=", xCorrShort + "="} {
		if value, ok := strings.CutPrefix(tok, prefix); ok {
			return value, true
		}
	}

	return "", false
}

// isXCorrBare reports whether tok is the flag on its own, either spelling,
// whose value is the next token — the space-separated form Go's flag
// package accepts for a string-valued flag.
func isXCorrBare(tok string) bool {
	return tok == xCorrLong || tok == xCorrShort
}

// extractXCorr pulls every spelling of --x-corr that Go's flag package would
// accept out of args before anything else sees them: before Run captures
// `cmd.argv` (§6.1's pre-clip copy), before verb/subverb resolution, and
// before any sub's FlagSet. It returns the remaining tokens as a fresh slice
// — the caller's argv is never rewritten in place — the raw value last
// given ("" and false when the flag was absent), and whether the flag
// appeared more than once (each key is at most once, but the token itself
// is too — §11.4). Scanning stops at a bare `--`: a caller's end-of-options
// marker still behaves exactly as it does today, so nothing past it is ever
// treated as the flag. A token a preceding value-taking flag reads as its
// own value — that flag given without `=`, as in `--title VALUE` — is that
// flag's value and never the hidden flag, exactly as the sub's FlagSet would
// read it: a first pass sets the hidden flag aside only to resolve the sub
// args name against r, and the second pass, which knows that sub's flags, is
// the one returned. r is nil where no registry is at hand, and then no token
// is read as another flag's value.
func extractXCorr(r *Registry, args []string) ([]string, xCorrArg) {
	tentative, _ := scanXCorr(args, nil)

	return scanXCorr(args, subFlagSet(r, tentative))
}

// scanXCorr is one pass of extractXCorr over args; fs is the resolved sub's
// FlagSet, or nil when none resolved.
func scanXCorr(args []string, fs *flag.FlagSet) ([]string, xCorrArg) {
	var xc xCorrArg
	rest := make([]string, 0, len(args))
	ended := false
	for i := 0; i < len(args); i++ {
		tok := args[i]
		if ended {
			rest = append(rest, tok)
			continue
		}
		if takesNextAsValue(fs, args[i:]) {
			rest = append(rest, tok, args[i+1])
			i++
			continue
		}
		if tok == "--" {
			ended = true
			rest = append(rest, tok)
			continue
		}
		var (
			val     string
			matched bool
		)
		if v, ok := xCorrValueFromEquals(tok); ok {
			val, matched = v, true
		} else if isXCorrBare(tok) {
			matched = true
			if i+1 < len(args) {
				i++
				val = args[i]
			}
		}
		if matched {
			xc.dup = xc.dup || xc.given
			xc.raw, xc.given = val, true
			continue
		}
		rest = append(rest, tok)
	}

	return rest, xc
}

// boolFlag is the flag package's own test for a flag that takes no value,
// which it applies through an unexported interface of this same shape.
type boolFlag interface{ IsBoolFlag() bool }

// takesNextAsValue reports whether Go's flag package, parsing fs, would read
// args[1] as the value of the flag args[0] names: one dash or two, no `=`, a
// flag fs defines that is not a boolean one, and a next token to take. fs is
// nil when no sub resolved, and then it never would.
func takesNextAsValue(fs *flag.FlagSet, args []string) bool {
	if fs == nil || len(args) < 2 || !strings.HasPrefix(args[0], "-") || strings.Contains(args[0], "=") {
		return false
	}
	f := fs.Lookup(strings.TrimPrefix(args[0][1:], "-"))
	if f == nil {
		return false
	}
	b, isBool := f.Value.(boolFlag)

	return !isBool || !b.IsBoolFlag()
}

// subFlagSet builds the FlagSet of the sub args name in r — the verb, then
// the subverb on a two-level verb, resolved by subOf as PositionalsEnd
// resolves it — or nil when r is nil or args name no sub. It builds, never parses
// and never runs.
func subFlagSet(r *Registry, args []string) *flag.FlagSet {
	if r == nil || len(args) == 0 {
		return nil
	}
	verb, known := r.verbs[args[0]]
	if !known {
		return nil
	}
	sub, _ := subOf(verb, args[1:])
	if sub == nil {
		return nil
	}
	var jsonOut bool

	return flagSet(verb.Name, sub.Name, sub, &jsonOut)
}

// xCorrArg is what extractXCorr pulled out of argv: the raw value last
// given, whether the flag appeared at all, and whether it appeared more
// than once.
type xCorrArg struct {
	raw   string
	given bool
	dup   bool
}

// StripXCorr removes every spelling of --x-corr from args, exported for
// §11.4's `telemetry hook` (internal/verb), which must remove any
// caller-typed --x-corr from a command before inserting its own — the same
// recognition extractXCorr itself uses for the dispatcher, against the same
// registry, exported once for that one caller. An Env the dispatcher never
// ran has no registry, and then no token is read as another flag's value.
func (e *Env) StripXCorr(args []string) []string {
	rest, _ := extractXCorr(e.registry, args)

	return rest
}

// corrIDPattern is §11.4's shape for `call`, `turn`, `agent` and `role_key`:
// exactly 12 lowercase hex characters, the same tier telemetry's digest12
// produces, so the dispatcher accepts only a value already in digest form
// and no raw harness id ever reaches this package (§14).
var corrIDPattern = regexp.MustCompile(`^[0-9a-f]{12}$`)

// BuiltinRoles is §6.1's closed built-in `agent_type` vocabulary a raw
// harness value maps onto by exact name, exported so `telemetry hook`
// (internal/verb) — which classifies that very same raw value before this
// package ever validates it — reads the one list rather than keeping a
// second copy of it by hand.
var BuiltinRoles = []string{
	"Explore", "Plan", "general-purpose", "claude", "statusline-setup", "claude-code-guide",
}

// corrRoles is §6.1's closed `role` vocabulary a --x-corr value must match
// exactly: BuiltinRoles plus the three keyed-by-digest values `telemetry
// hook` produces for anything outside it.
var corrRoles = append(append([]string{}, BuiltinRoles...), "plugin", "custom", "invalid")

// corrKeys is the closed set of §11.4 keys --x-corr's value may carry, each
// at most once.
var corrKeys = []string{"call", "turn", "agent", "role", "role_key"}

// parseXCorr validates §11.4's --x-corr value and turns it into the record's
// `corr` group. ok is false for anything the dispatcher paragraph does not
// allow: the flag given more than once, an empty value, an unrecognised or
// duplicated key, a malformed id, an out-of-vocabulary role, or `role_key`
// beside any role but `plugin` or `custom`. The caller refuses without ever
// quoting raw back (§14, §6.1: a raw, non-digest id must not appear in
// cmd.flags, cmd.argv or anywhere else in the refusal line).
func parseXCorr(xc xCorrArg) (telemetry.Corr, bool) {
	if !xc.given {
		return telemetry.Corr{}, true
	}
	if xc.dup || xc.raw == "" {
		return telemetry.Corr{}, false
	}
	c, ok := parseCorrPairs(xc.raw)
	if !ok || (c.RoleKey != "" && c.Role != "plugin" && c.Role != "custom") {
		return telemetry.Corr{}, false
	}

	return c, true
}

// parseCorrPairs reads the comma-separated key=value pairs, each key from
// the closed set and at most once, each value passing its own shape rule.
func parseCorrPairs(raw string) (telemetry.Corr, bool) {
	var c telemetry.Corr
	seen := map[string]bool{}
	for pair := range strings.SplitSeq(raw, ",") {
		key, value, hasEq := strings.Cut(pair, "=")
		if !hasEq || !slices.Contains(corrKeys, key) || seen[key] || !setCorrField(&c, key, value) {
			return telemetry.Corr{}, false
		}
		seen[key] = true
	}

	return c, true
}

// setCorrField validates one key=value pair's own shape rule and stores it,
// reporting false for a value that fails it: `role` against §6.1's closed
// vocabulary, every other key against the digest shape.
func setCorrField(c *telemetry.Corr, key, value string) bool {
	if key == "role" {
		if !slices.Contains(corrRoles, value) {
			return false
		}
		c.Role = value

		return true
	}
	if !corrIDPattern.MatchString(value) {
		return false
	}
	switch key {
	case "role_key":
		c.RoleKey = value
	case "call":
		c.Call = value
	case "turn":
		c.Turn = value
	case "agent":
		c.Agent = value
	}

	return true
}

// judgeXCorr is §11.4's dispatcher rule, applied before dispatch can print
// any page. A valid value becomes the record's `corr` group on whatever
// route the call then takes, a refusal's included — §6.1 keys the group on
// the flag, not on the outcome. A malformed one is a `usage` refusal on
// every route, a help or version answer included, its hint pointing at the
// page the tokens name when they name one.
func judgeXCorr(r *Registry, args []string, rec *telemetry.Record, xc xCorrArg) error {
	corr, ok := parseXCorr(xc)
	if ok {
		rec.Corr = corr

		return nil
	}
	rec.Verb = unresolved(args)
	if len(args) == 0 {
		return xCorrRefusal(nil, nil)
	}
	if isPageToken(args[0]) || args[0] == versionLong || args[0] == versionWord {
		rec.Verb = telemetry.HelpVerb

		return xCorrRefusal(nil, nil)
	}
	verb, known := r.verbs[args[0]]
	if !known {
		return xCorrRefusal(nil, nil)
	}
	rec.Verb = verb.Name

	sub, _ := subOf(verb, args[1:])

	return xCorrRefusal(verb, sub)
}

// xCorrRefusal is §11.4's usage refusal for a malformed --x-corr value. It
// never echoes the value itself, so a raw harness id given through the flag
// reaches neither cmd.flags, cmd.argv nor this message. v is nil when no
// verb was named, s when the sub is not known without printing its index.
func xCorrRefusal(v *Verb, s *Sub) error {
	switch {
	case v == nil:
		return Usage("--x-corr carries a malformed correlation value").WithHint(helpHint(nil, nil))
	case s == nil:
		return Usage("%s: --x-corr carries a malformed correlation value", v.Name).WithHint(helpHint(v, nil))
	}

	return Usage("%s: --x-corr carries a malformed correlation value", name(v, s)).WithHint(helpHint(v, s))
}

// subOf resolves the sub of v that rest (argv past the verb) names, and how
// many of rest's tokens name it: v's only sub and 0 on a one-level verb, the
// subverb rest[0] names and 1 on a two-level verb, nil when rest names none.
// It is the one silent resolution subFlagSet, PositionalsEnd and a
// refusal's hint share, so the hidden flag's recognition and the hook's
// insertion point cannot drift apart; resolveSub is the dispatcher's own,
// which prints an index on some routes.
func subOf(v *Verb, rest []string) (*Sub, int) {
	if v.Subs[0].Name == "" {
		return &v.Subs[0], 0
	}
	if len(rest) == 0 {
		return nil, 0
	}

	return findSub(v, rest[0]), 1
}

// PositionalsEnd is where §11.4's hook inserts --x-corr into args — argv
// past `strk`, a caller's --x-corr already stripped — right after the
// positionals, resolved against the registry the dispatcher runs, so the
// whole shipped catalog. ok is false for what §11.4 leaves alone: an
// unknown verb or subverb, a help token anywhere, too few positionals, and
// a caller's `--`, past which the flag would land where extractXCorr takes
// it literally and a valid call would be refused. It resolves, never runs,
// and prints nothing.
func (e *Env) PositionalsEnd(args []string) (int, bool) {
	if e.registry == nil || len(args) == 0 || slices.Contains(args, "--") || slices.ContainsFunc(args, isHelpToken) {
		return 0, false
	}
	verb, known := e.registry.verbs[args[0]]
	if !known {
		return 0, false
	}
	sub, named := subOf(verb, args[1:])
	if sub == nil {
		return 0, false
	}
	head := 1 + named
	if availablePositionals(args[head:]) < sub.Arity {
		return 0, false
	}

	return head + sub.Arity, true
}
