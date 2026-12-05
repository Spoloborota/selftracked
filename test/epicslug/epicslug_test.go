// Package epicslug_test is the §6.2 epic-token sweep (TC-REG-31), the
// registry-driven half of the amendment
// `every-door-takes-the-form-the-tool-prints`.
//
// The tolerance it pins is a property of the DISPATCHER, not of twenty-two
// verb bodies: a leading `epic:` is stripped once, from the parsed value, at
// one normalization point above every door. So the suite is driven off the
// registry's own markers rather than off a hand-kept list — the same shape
// TC-REG-14 uses for `--json`, and for the same reason. A door registered
// tomorrow with the marker is covered without anyone remembering to cover it,
// and one registered without it is reported here as uncovered.
//
// The positive case runs ONE script twice against two scratch instances, once
// with every epic-naming token spelled bare and once with every one of them
// prefixed, and requires the two runs to agree step by step on stdout and exit
// code and to leave the same tracked dump. That is a stronger statement than
// twenty-two per-door assertions: it says the prefix reaches nothing — not the
// lookup, not the stored value, not the events entity.
//
// Timestamps are the one licensed difference. Two runs are two moments, so the
// dumps are compared with ISO-8601 stamps and calendar dates normalized away;
// everything else, including every id and every slug, must match byte for byte.
package epicslug_test

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/test/scratch"
)

// The two marks a step's argv carries where an epic-naming token belongs.
// They are rendered bare or prefixed per variant; `spare` exists because
// `epic close` and `epic dissolve` are terminal moves on DIFFERENT epics and
// a one-epic script could exercise only one of them.
const (
	markMain  = "%MAIN%"
	markSpare = "%SPARE%"

	slugMain  = "demo"
	slugSpare = "spare"

	epicPrefix = "epic:"
)

// step is one invocation. `covers` names the registered pair this step is the
// evidence for — "verb" for an unnamed sub, "verb subverb" otherwise — and
// `eqForm` marks the steps that type the combined `--epic=VALUE` syntax, whose
// coverage is asserted separately: the strip is defined over the PARSED value,
// so the two flag spellings must be one invocation, and only a step that types
// the `=` measures it. A step with neither builds state its successors need.
type step struct {
	covers string
	eqForm bool
	args   []string
}

// scriptSteps is the ordered sweep. The order is load-bearing: `epic close`
// wants its stories terminal and its criteria met, `worklog add --corrects`
// wants the seq of an original row, and the two epics end in the two terminal
// states so both closing doors are exercised.
//
// Episode seqs on the main epic: 1 IN-PROGRESS, 2 BLOCKED-ON-OWNER,
// 3 IN-PROGRESS, 4 DONE — which is the row the correction mirrors.
func scriptSteps() []step {
	return []step{
		{args: []string{"init"}},

		{covers: "epic create", args: []string{"epic", "create", markMain, "--goal", "the strip sweep's epic"}},
		{covers: "epic activate", args: []string{"epic", "activate", markMain}},
		{covers: "epic show", args: []string{"epic", "show", markMain}},
		{covers: "epic pause", args: []string{"epic", "pause", markMain, "--why", "the sweep pauses it"}},
		{args: []string{"epic", "activate", markMain}},

		{covers: "criteria add", args: []string{"criteria", "add", markMain, "--text", "the owner accepted the sweep"}},
		{covers: "criteria met", args: []string{"criteria", "met", markMain, "1", "--evidence", "the sweep attests it"}},
		{covers: "criteria check", args: []string{"criteria", "check", markMain}},
		{covers: "criteria edit", args: []string{
			"criteria", "edit", markMain, "1", "--text", "the owner accepted the amended sweep",
		}},
		{args: []string{"criteria", "met", markMain, "1", "--evidence", "the sweep re-attests it"}},
		// The scratch instance is a git repository, so the add approves the
		// runnable text on this machine and the approving door, driven under
		// both SLUG spellings by the sweep, answers idempotently.
		{args: []string{"criteria", "add", markMain, "--text", "$ true"}},
		{covers: "criteria approve", args: []string{"criteria", "approve", markMain, "2", "--text", "$ true"}},

		{covers: "story add", args: []string{"story", "add", markMain, "--title", "first story"}},
		{covers: "story ready", args: []string{"story", "ready", markMain, "S1"}},
		{covers: "story show", args: []string{"story", "show", markMain, "S1"}},
		{covers: "story start", args: []string{"story", "start", markMain, "S1"}},
		{covers: "story block", args: []string{"story", "block", markMain, "S1", "--reason", "the sweep blocks it"}},
		{covers: "story unblock", args: []string{
			"story", "unblock", markMain, "S1", "--resolution", "the sweep clears it",
		}},
		{args: []string{"story", "start", markMain, "S1"}},
		{covers: "story done", args: []string{
			"story", "done", markMain, "S1", "--commits", "legacy: the sweep", "--gate", "go test",
		}},
		{covers: "worklog add", args: []string{
			"worklog", "add", markMain, "--story", "S1", "--state", "DONE", "--corrects", "4",
			"--note", "the sweep's correction",
		}},
		{args: []string{"story", "add", markMain, "--title", "second story"}},
		{covers: "story dissolve", args: []string{
			"story", "dissolve", markMain, "S2", "--why", "the sweep dissolves it",
		}},

		// The spare epic homes every task, so the main epic can close.
		{args: []string{"epic", "create", markSpare, "--goal", "the sweep's spare epic"}},
		{args: []string{"epic", "activate", markSpare}},

		{covers: "create", args: []string{"create", "--title", "a homed task", "--epic", markSpare}},
		{args: []string{"create", "--title", "an unhomed task"}},
		{covers: "edit", args: []string{"edit", "#2", "--epic", markSpare}},
		{covers: "list", args: []string{"list", "--epic", markSpare}},
		{covers: "ready", args: []string{"ready", "--epic", markSpare}},

		// The same four doors under the combined flag syntax.
		{covers: "create", eqForm: true, args: []string{"create", "--title", "a second homed task", "--epic=" + markSpare}},
		{args: []string{"create", "--title", "a second unhomed task"}},
		{covers: "edit", eqForm: true, args: []string{"edit", "#4", "--epic=" + markSpare}},
		{covers: "list", eqForm: true, args: []string{"list", "--epic=" + markSpare}},
		{covers: "ready", eqForm: true, args: []string{"ready", "--epic=" + markSpare}},

		// Both epics reach a terminal state, which needs every homed task
		// closed first: an open task blocks `epic dissolve` by design.
		{args: []string{"set-status", "#1", "DONE", "--note", "closed by the sweep"}},
		{args: []string{"set-status", "#2", "DONE", "--note", "closed by the sweep"}},
		{args: []string{"set-status", "#3", "DONE", "--note", "closed by the sweep"}},
		{args: []string{"set-status", "#4", "DONE", "--note", "closed by the sweep"}},
		{covers: "epic close", args: []string{"epic", "close", markMain}},
		{covers: "epic dissolve", args: []string{"epic", "dissolve", markSpare, "--why", "the sweep dissolves it"}},
	}
}

// render substitutes the two marks. `prefixed` is the whole difference between
// the two runs of the script.
func render(args []string, prefixed bool) []string {
	main, spare := slugMain, slugSpare
	if prefixed {
		main, spare = epicPrefix+slugMain, epicPrefix+slugSpare
	}
	out := make([]string, len(args))
	for i, a := range args {
		out[i] = strings.ReplaceAll(strings.ReplaceAll(a, markMain, main), markSpare, spare)
	}

	return out
}

// runScript drives the whole script against a fresh instance and returns each
// step's stdout plus the tracked dump the run left behind.
func runScript(t *testing.T, prefixed bool) ([]string, string) {
	t.Helper()

	inst := scratch.New(t)
	steps := scriptSteps()
	out := make([]string, len(steps))
	for i, s := range steps {
		args := render(s.args, prefixed)
		r := inst.Run(args...)
		require.Equalf(t, 0, r.Code, "step %d %v: exit %d, stderr %s", i, args, r.Code, r.Stderr)
		out[i] = r.Stdout
	}
	dump, err := os.ReadFile(filepath.Join(inst.Dir, ".selftracked", "dump.sql"))
	require.NoError(t, err)

	return out, string(dump)
}

// stamp matches every value the two runs are licensed to differ on: the
// ISO-8601 instants verbs write and the calendar dates `epic close` and the
// worklog stamp. Nothing else in the dump — or, since amendment
// `the-idle-anchor-has-a-reader` put `epics.created_at` on `epic show`'s
// stdout, in a step's output — may move. The two runs are two separate
// scratch instances created at two wall-clock instants, so a rendered
// timestamp is a licensed difference on stdout for exactly the reason it is
// one in the dump; the spelling of the epic reference is what this test
// compares, and it reaches no timestamp.
var stamp = regexp.MustCompile(`\d{4}-\d{2}-\d{2}(T\d{2}:\d{2}:\d{2}Z)?`)

// bodyDigest matches the v2 header's body_sha256 field, which is a licensed
// difference for exactly the reason a timestamp is: the digest covers every
// byte after the header line, timestamps included, so two runs made at two
// instants digest differently even when they are otherwise identical.
// Masking it keeps this test comparing the thing it is about — the spelling
// of the epic reference — rather than re-asserting that SHA-256 is sensitive
// to its input. It applies to the DUMP only; no verb prints the digest.
var bodyDigest = regexp.MustCompile(`body_sha256=[0-9a-f]{64}`)

// normalizeDump masks both licensed differences in one place.
func normalizeDump(s string) string {
	return bodyDigest.ReplaceAllString(stamp.ReplaceAllString(s, "<stamp>"), "body_sha256=<digest>")
}

func TestBothSpellingsAreOneInvocation(t *testing.T) {
	bare, bareDump := runScript(t, false)
	prefixed, prefixedDump := runScript(t, true)

	steps := scriptSteps()
	for i := range steps {
		assert.Equalf(t, stamp.ReplaceAllString(bare[i], "<stamp>"), stamp.ReplaceAllString(prefixed[i], "<stamp>"),
			"step %d %v: stdout differs between the two spellings", i, steps[i].args)
	}
	assert.Equal(t, normalizeDump(bareDump), normalizeDump(prefixedDump),
		"the two spellings left different tracked dumps")

	// The prefix reaches no column. `epics.slug` and `stories.epic` hold the
	// bare slug; the events entity holds the combined form it always held, so
	// the assertion has to name the INSERT, not the token — `epic:demo` is a
	// legitimate `events.entity` value and always was.
	assert.Contains(t, prefixedDump, "INSERT INTO epics (slug, goal, status, status_note, close_sweep, created_at)"+
		" VALUES ('"+slugMain+"',")
	assert.NotContains(t, prefixedDump, "VALUES ('"+epicPrefix+slugMain+"',")
	assert.Contains(t, prefixedDump, "INSERT INTO stories (epic, id, title, status, dod, blocked)"+
		" VALUES ('"+slugMain+"', 'S1'")
	assert.Contains(t, prefixedDump, "'"+epicPrefix+slugMain+"/S1', 'story', 'add: first story'")

	assertRegistryCovered(t)
}

// assertRegistryCovered is the registry walk: every sub carrying a strip
// marker is exercised by the script above, and every flag door is exercised
// under the combined syntax too.
func assertRegistryCovered(t *testing.T) {
	t.Helper()

	covered, eqCovered := map[string]bool{}, map[string]bool{}
	for _, s := range scriptSteps() {
		if s.covers == "" {
			continue
		}
		covered[s.covers] = true
		if s.eqForm {
			eqCovered[s.covers] = true
		}
	}

	reg, err := scratch.Catalog()
	require.NoError(t, err)
	var missing, missingEq []string
	for _, v := range reg.Verbs() {
		for i := range v.Subs {
			s := &v.Subs[i]
			if !s.EpicSlug && len(s.EpicFlags) == 0 {
				continue
			}
			key := subKey(v.Name, s.Name)
			if !covered[key] {
				missing = append(missing, key)
			}
			if len(s.EpicFlags) > 0 && !eqCovered[key] {
				missingEq = append(missingEq, key)
			}
		}
	}
	assert.Empty(t, missing, "registered epic-slug doors with no both-spellings evidence")
	assert.Empty(t, missingEq, "registered --epic flag doors never typed in the combined syntax")
}

func subKey(verb, sub string) string {
	if sub == "" {
		return verb
	}

	return verb + " " + sub
}

// doorArgv returns one invocation per registered epic-slug door, taken from
// the script above so the two tables cannot drift: the refusal sweep asks the
// same doors the tolerance sweep asks.
func doorArgv() map[string][]string {
	argv := map[string][]string{}
	for _, s := range scriptSteps() {
		if s.covers == "" || s.eqForm || argv[s.covers] != nil {
			continue
		}
		argv[s.covers] = s.args
	}

	return argv
}

// seedForRefusals builds a tracker the refusal sweep can be run against: the
// doors below must refuse on the TOKEN, so every other precondition they have
// is satisfied first.
func seedForRefusals(t *testing.T) *scratch.Instance {
	t.Helper()

	inst := scratch.New(t)
	for _, s := range scriptSteps() {
		args := render(s.args, false)
		r := inst.Run(args...)
		require.Equalf(t, 0, r.Code, "seed %v: exit %d, stderr %s", args, r.Code, r.Stderr)
	}

	return inst
}

// badToken is one spelling the strip does not rescue, with the refusal class
// each door answers it with. The class is deliberately NOT uniform: `epic
// create` shape-checks before it writes and refuses `usage`, while the
// twenty-one resolving doors go to a lookup and refuse `not-found`. That
// divergence is shipped behaviour the strip does not change, and a case
// asserting one class across all twenty-two would fail on it.
type badToken struct {
	name     string
	token    string
	uniform  string // non-empty when every door answers with this code
	resolved string // the code the twenty-one resolving doors answer with
}

func badTokens() []badToken {
	return []badToken{
		// One strip, not a loop: the residue `epic:demo` is not a lawful slug.
		{name: "twice-prefixed", token: "epic:epic:" + slugMain, resolved: "not-found"},
		// Leading and exact case only: neither of these is a prefixed form.
		{name: "upper-case-head", token: "EPIC:" + slugMain, resolved: "not-found"},
		{name: "trailing-colon-word", token: slugMain + ":epic", resolved: "not-found"},
		// The literal token: it strips to the empty string, and a value that
		// becomes empty BY the strip is never read as the absent-flag sentinel
		// or as a missing argument.
		{name: "bare-prefix", token: epicPrefix, uniform: "usage"},
	}
}

func TestEveryDoorRefusesAnUnrescuableToken(t *testing.T) {
	inst := seedForRefusals(t)
	dumpPath := filepath.Join(inst.Dir, ".selftracked", "dump.sql")
	before, err := os.ReadFile(dumpPath)
	require.NoError(t, err)

	for _, bad := range badTokens() {
		for door, args := range doorArgv() {
			t.Run(bad.name+"/"+door, func(t *testing.T) {
				want := bad.uniform
				if want == "" {
					want = bad.resolved
					if door == "epic create" {
						want = "usage"
					}
				}
				invocation := substitute(args, bad.token)
				r := inst.Run(invocation...)
				require.Equalf(t, 1, r.Code, "%v: exit %d, stdout %s, stderr %s",
					invocation, r.Code, r.Stdout, r.Stderr)
				code, message := errorObject(t, r.Stderr)
				assert.Equal(t, want, code, invocation)
				// The refusal quotes the caller's own spelling. Echoing the
				// stripped residue would print `epic:demo` — a spelling this
				// amendment makes VALID — as the one that failed.
				assert.Containsf(t, message, bad.token, "%v: the refusal does not quote what was typed", invocation)
				if bad.name == "twice-prefixed" {
					assert.NotContainsf(t, message, strconv.Quote(epicPrefix+slugMain),
						"%v: the refusal quotes the stripped residue", invocation)
				}
				assert.Emptyf(t, r.Stdout, "%v: a refusal printed on stdout", invocation)
			})
		}
	}

	after, err := os.ReadFile(dumpPath)
	require.NoError(t, err)
	assert.Equal(t, string(before), string(after), "a refused invocation wrote to the tracker")
}

// substitute puts one token in both slug slots. Every door's argv carries
// exactly one of the two marks, so this is the token under test wherever the
// door names an epic.
func substitute(args []string, token string) []string {
	out := make([]string, len(args))
	for i, a := range args {
		out[i] = strings.ReplaceAll(strings.ReplaceAll(a, markMain, token), markSpare, token)
	}

	return out
}

// errorObject reads the §6.1 error object a refusal writes to stderr.
func errorObject(t *testing.T, stderr string) (string, string) {
	t.Helper()

	var doc struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	require.NoErrorf(t, json.Unmarshal([]byte(stderr), &doc), "stderr is not the error object: %s", stderr)

	return doc.Error.Code, doc.Error.Message
}

// TestTheRegistryRefusesAHalfDeclaredDoor pins the structural half: the marker
// is validated where it is declared, so a door that marks a positional it does
// not take, or a flag it does not declare, never reaches a caller silently
// un-stripped.
func TestTheRegistryRefusesAHalfDeclaredDoor(t *testing.T) {
	run := func(_ *cli.Env, _ []string, _ *flag.FlagSet) error { return nil }

	var reg cli.Registry
	err := reg.Register(cli.Verb{Name: "nopos", Subs: []cli.Sub{{Arity: 0, EpicSlug: true, Run: run}}})
	require.ErrorIs(t, err, cli.ErrRegistration)

	var reg2 cli.Registry
	err = reg2.Register(cli.Verb{Name: "noflag", Subs: []cli.Sub{{Arity: 0, EpicFlags: []string{"epic"}, Run: run}}})
	require.ErrorIs(t, err, cli.ErrRegistration)
}
