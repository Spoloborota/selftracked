// Package jsonsweep_test is the §6.1 `--json` success sweep (TC-REG-14).
//
// The registry owns the `--json` flag, so every registered sub PARSES it
// (internal/cli's TestEveryRegisteredVerbHasJSON proves that much). This
// suite proves the other half: that a SUCCESSFUL run under `--json` writes
// one JSON document on stdout, rather than prose the flag was accepted for
// and then ignored.
//
// It is driven by the registry table itself, not by a hand-kept list of
// verbs: the script below tags each invocation with the (verb, subverb) pair
// it exercises, and the final assertion is that the tagged set equals the
// registered set minus the stated exceptions. A verb added tomorrow without
// a JSON success shape fails here without anyone remembering to add it.
//
// The whole script runs against ONE scratch instance in a temp directory,
// in order, because most subs need state a previous one wrote — an epic to
// close, a story to finish, a link to remove. Steps whose own output is not
// under test (they exist to build that state) carry no tag.
package jsonsweep_test

import (
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/test/scratch"
)

// step is one invocation of the script. `covers` names the registered pair
// this invocation is the JSON evidence for — "verb" for an unnamed sub,
// "verb subverb" otherwise — and is empty for a setup step, whose exit is
// still required to be 0 but whose stdout is not read.
type step struct {
	covers string
	args   []string
}

// undrivable lists registered pairs the harness deliberately does not drive,
// with the reason. Every other sub of the catalog is reachable from a
// scratch instance built by the script below. An entry added here must
// carry its reason in a comment, and it is a claim about the harness, never
// a licence for a verb to skip the contract.
var undrivable = map[string]string{
	// §11.4's handler, which §6.2 says is never typed: the harness calls it
	// with a hook payload on stdin, and its stdout is that protocol's own
	// JSON answer or nothing, never a verb's --json document.
	"telemetry hook": "a hook handler, never typed (§6.2, §11.4)",
}

// scriptSteps is the ordered sweep. The comments name what each group of
// steps builds, because the ORDER is load-bearing: `epic close` needs its
// stories terminal, `worklog add --corrects` needs the seq of an original
// row, `load --force` needs a tracked dump that matches the database.
func scriptSteps() []step {
	return []step{
		// The tracker itself.
		{covers: "init", args: []string{"init"}},

		// Dictionary. `scratch` is ephemeral so R3 never demands the file
		// behind the artifact link this script makes later.
		{covers: "paths set", args: []string{"paths", "set", "scratch", "work/scratch", "--ephemeral", "--note", "sweep"}},
		{covers: "paths move", args: []string{"paths", "move", "scratch", "work/scratch2"}},
		{covers: "paths ls", args: []string{"paths", "ls"}},
		{covers: "config set", args: []string{"config", "set", "idle_days", "5"}},
		{covers: "config ls", args: []string{"config", "ls"}},

		// Task lifecycle.
		{covers: "create", args: []string{"create", "--title", "first task"}},
		{args: []string{"create", "--title", "second task"}},
		{covers: "show", args: []string{"show", "#1"}},
		{covers: "list", args: []string{"list"}},
		{covers: "ready", args: []string{"ready"}},
		{covers: "edit", args: []string{"edit", "#1", "--title", "first task, renamed"}},
		{covers: "park", args: []string{"park", "#1", "--why", "waiting on the owner"}},
		{covers: "unpark", args: []string{"unpark", "#1"}},
		{covers: "rel add", args: []string{"rel", "add", "#1", "relates", "#2"}},
		{covers: "rel tree", args: []string{"rel", "tree", "#1"}},
		{covers: "rel cycles", args: []string{"rel", "cycles"}},
		{covers: "rel rm", args: []string{"rel", "rm", "#1", "relates", "#2"}},
		{covers: "set-status", args: []string{"set-status", "#1", "DONE", "--note", "closed by the sweep"}},
		{covers: "reopen", args: []string{"reopen", "#1", "--why", "the sweep reopens it"}},
		{covers: "log", args: []string{"log", "#1"}},

		// Artifacts.
		{covers: "link", args: []string{"link", "#1", "scratch:note.md", "--role", "evidence"}},
		{args: []string{"link", "archive", "scratch:note.md"}},
		{args: []string{"link", "unarchive", "scratch:note.md"}},
		{covers: "unlink", args: []string{"unlink", "#1", "scratch:note.md"}},

		// Epic and story lifecycle, ending in a close.
		{covers: "epic create", args: []string{"epic", "create", "demo", "--goal", "the sweep's epic"}},
		{covers: "epic list", args: []string{"epic", "list"}},
		{covers: "epic activate", args: []string{"epic", "activate", "demo"}},
		{covers: "epic show", args: []string{"epic", "show", "demo"}},
		{covers: "story add", args: []string{"story", "add", "demo", "--title", "story one"}},
		{args: []string{"story", "add", "demo", "--title", "story two"}},
		{covers: "story ready", args: []string{"story", "ready", "demo", "S1"}},
		{covers: "story start", args: []string{"story", "start", "demo", "S1"}},
		{covers: "story block", args: []string{"story", "block", "demo", "S1", "--reason", "the sweep blocks it"}},
		{covers: "story unblock", args: []string{"story", "unblock", "demo", "S1", "--resolution", "the sweep clears it"}},
		{args: []string{"story", "start", "demo", "S1"}},
		{covers: "story done", args: []string{
			"story", "done", "demo", "S1", "--commits", "legacy: the sweep", "--gate", "go test",
		}},
		// Episode seqs on epic `demo`: 1 IN-PROGRESS, 2 BLOCKED-ON-OWNER,
		// 3 IN-PROGRESS, 4 DONE. A correction mirrors its original's state.
		{covers: "worklog add", args: []string{
			"worklog", "add", "demo", "--story", "S1", "--state", "DONE", "--corrects", "4",
			"--note", "the sweep's correction",
		}},
		{covers: "story dissolve", args: []string{"story", "dissolve", "demo", "S2", "--why", "the sweep dissolves it"}},
		{covers: "criteria add", args: []string{"criteria", "add", "demo", "--text", "the owner accepted the sweep"}},
		{covers: "criteria met", args: []string{"criteria", "met", "demo", "1", "--evidence", "the sweep attests it"}},
		{covers: "criteria check", args: []string{"criteria", "check", "demo"}},
		// A runnable criterion is approved on this machine by the add that
		// stores it (the scratch instance is a git repository), so the
		// approving verb answers idempotently.
		{args: []string{"criteria", "add", "demo", "--text", "$ true"}},
		{covers: "criteria approve", args: []string{"criteria", "approve", "demo", "2", "--text", "$ true"}},
		// The correction door clears `met` on the row it rewrites, so the
		// attestation is re-made before the close: condition (3) still wants
		// every non-runnable criterion at `met = 1`.
		{covers: "criteria edit", args: []string{
			"criteria", "edit", "demo", "1", "--text", "the owner accepted the amended sweep",
		}},
		{args: []string{"criteria", "met", "demo", "1", "--evidence", "the sweep re-attests it"}},
		{covers: "epic close", args: []string{"epic", "close", "demo"}},

		// A second epic carries the two transitions a closed one cannot.
		{args: []string{"epic", "create", "spare", "--goal", "the sweep's spare epic"}},
		{args: []string{"epic", "activate", "spare"}},
		{covers: "epic pause", args: []string{"epic", "pause", "spare", "--why", "the sweep pauses it"}},
		{covers: "epic dissolve", args: []string{"epic", "dissolve", "spare", "--why", "the sweep dissolves it"}},

		// The read and derived-file surfaces.
		{covers: "stale", args: []string{"stale"}},
		{covers: "state", args: []string{"state"}},
		{covers: "prime", args: []string{"prime"}},
		// The verb of leaving, previewed: the scratch repository has no
		// core.hooksPath, so the report says "unset — nothing to do".
		{covers: "uninstall", args: []string{"uninstall", "--dry-run"}},
		{covers: "verify", args: []string{"verify"}},
		{covers: "dump", args: []string{"dump"}},

		// The batch and instance doors. `import` runs before `load` so the
		// tracked dump it regenerates is the one `load --force` reads back.
		{covers: "import", args: []string{"import", "--file", "corpus.json"}},
		{covers: "load", args: []string{"load", "--force"}},

		// The journal family. It writes no tracker row, so it sits after
		// the derived-file surfaces without disturbing them; `off` and
		// `on` are driven in that order so the sweep leaves the writer as
		// it found it, and `clear` runs before `tail`, which then reports
		// on whatever the sweep's own invocations have appended since.
		{covers: "telemetry status", args: []string{"telemetry", "status"}},
		{covers: "telemetry path", args: []string{"telemetry", "path"}},
		{covers: "telemetry off", args: []string{"telemetry", "off"}},
		{covers: "telemetry on", args: []string{"telemetry", "on"}},
		{covers: "telemetry clear", args: []string{"telemetry", "clear"}},
		{covers: "telemetry tail", args: []string{"telemetry", "tail", "--limit", "5"}},
		{covers: "telemetry correlation", args: []string{"telemetry", "correlation", "on"}},
		{covers: "telemetry correlation", args: []string{"telemetry", "correlation", "off"}},

		// The marker verb runs last: it leaves a pending skip for the next
		// write to convert, and there is no next write.
		{covers: "gate skip-mark", args: []string{"gate", "skip-mark"}},
	}
}

// corpus is the minimal JSON corpus `import` needs: one epic nothing else in
// the script names, so the import cannot collide with the sweep's own rows.
const corpus = `{"epics":[{"slug":"imported","goal":"an imported epic",` +
	`"status":"BACKLOG","created_at":"2026-01-01T00:00:00Z"}]}`

func TestEveryRegisteredSubEmitsJSONOnSuccess(t *testing.T) {
	inst := scratch.New(t)
	inst.WriteFile("corpus.json", corpus)
	// R2 asks every dictionary root to exist on disk, and `paths set`/`paths
	// move` register roots without creating them; `init` creates the ones it
	// seeds. The sweep's own roots are created here so `verify` is green for
	// the reason under test and not red for a housekeeping one.
	inst.Mkdir("work/scratch")
	inst.Mkdir("work/scratch2")

	covered := map[string]bool{}
	for i, s := range scriptSteps() {
		args := s.args
		if s.covers != "" {
			args = append(append([]string{}, s.args...), "--json")
		}
		r := inst.Run(args...)
		require.Equalf(t, 0, r.Code, "step %d %v: exit %d, stderr %s", i, args, r.Code, r.Stderr)
		if s.covers == "" {
			continue
		}
		covered[s.covers] = true
		assertOneJSONDocument(t, s.covers, args, r.Stdout)
	}

	assertEveryRegisteredPairCovered(t, inst.Registry(), covered)
}

// assertOneJSONDocument is the contract itself: stdout carries exactly one
// JSON value and nothing after it. `json.Valid` alone would accept a
// document followed by prose, which is the shape §6.1 refuses.
func assertOneJSONDocument(t *testing.T, covers string, args []string, out string) {
	t.Helper()

	dec := json.NewDecoder(strings.NewReader(out))
	var doc json.RawMessage
	if err := dec.Decode(&doc); err != nil {
		t.Errorf("%s (%v): stdout is not JSON: %v\n%s", covers, args, err, out)

		return
	}
	if _, err := dec.Token(); err != io.EOF {
		t.Errorf("%s (%v): stdout carries more than one document: %s", covers, args, out)
	}
}

// assertEveryRegisteredPairCovered walks the registry so the sweep cannot
// silently stop covering a sub — the point of driving the table rather than
// a list.
func assertEveryRegisteredPairCovered(t *testing.T, reg *cli.Registry, covered map[string]bool) {
	t.Helper()

	var missing []string
	for _, v := range reg.Verbs() {
		for i := range v.Subs {
			key := v.Name
			if v.Subs[i].Name != "" {
				key += " " + v.Subs[i].Name
			}
			if covered[key] {
				continue
			}
			if _, stated := undrivable[key]; stated {
				continue
			}
			missing = append(missing, key)
		}
	}
	assert.Empty(t, missing, "registered subs with no --json success evidence")

	for key := range covered {
		assert.NotContains(t, undrivable, key, "a covered sub is also listed as undrivable")
	}
}
