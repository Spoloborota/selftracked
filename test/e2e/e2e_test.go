// Package e2e drives the built strk binary through txtar scenarios.
//
// It is the outermost test vehicle, and deliberately not a second copy of
// internal/cli's script suite: that one installs the dispatcher in process
// with a fixture registry, so it proves the dispatcher's contract. This one
// builds cmd/strk and executes THAT file, so every scenario meets the
// binary's own wiring — the version gate, the catalog registration, the exit
// codes a caller actually observes — in a fresh work dir with real git
// objects, as §16 mandates.
//
// Coverage: when GOCOVERDIR names a directory the binary is built with
// `go build -cover`, so each scenario's runs drop counter files there and
// `make coverage` merges them with the unit tests' profile into one number.
package e2e

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rogpeppe/go-internal/testscript"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Spoloborota/selftracked/internal/dump"
)

// binaryName is the §6.1 command name the scenarios call: strk is the single
// executable, so there is no second name to exercise.
const binaryName = "strk"

// runeVars carries the §8.1 boundary runes into the scripts. A script line
// cannot hold a raw control byte — the parser splits unquoted arguments on
// tab, and a newline ends the line — so the bytes travel as environment
// values and a scenario writes `cls${CTRL_LF}x`. testscript expands an
// UNQUOTED argument and does not resplit the result, so the expansion lands
// inside one argv element, which is exactly the shape a hostile caller
// passes.
//
// The set is §8.1's boundary, not a sample: the two refused classes (a rune
// below 0x20 and DEL) on both sides of their limits, and the three runes a
// naive "is it printable" test would refuse with them — U+0080 is a C1
// control that §8.1 does not name, and U+2028 is a line separator that the
// one-line dump grammar tolerates because SQLite's parser does not treat it
// as one. U+202E sits outside that boundary on purpose: a bidi override every
// write door admits, carried here so a scenario can assert a render escape
// without the override itself sitting in a tracked fixture.
//
// Every byte is written as an ESCAPE rather than pasted in: a control
// character sitting in a tracked source file is invisible to the reader and
// to a review diff.
var runeVars = []string{
	"CTRL_TAB=\t",   // 0x09 \u2014 refused
	"CTRL_LF=\n",    // 0x0a \u2014 refused; the byte that splits a dump row
	"CTRL_US=\x1f",  // 0x1f \u2014 refused, the top of the low range
	"CTRL_DEL=\x7f", // 0x7f \u2014 refused
	"OK_SPACE= ",    // 0x20 \u2014 stored, the first rune above the low range
	"OK_TILDE=~",    // 0x7e \u2014 stored, the last rune below DEL
	"OK_C1=\u0080",  // U+0080 \u2014 stored: \u00a78.1 names 0x7f, not the C1 block
	"OK_LS=\u2028",  // U+2028 \u2014 stored: not a byte the dump grammar breaks on
	"OK_RLO=\u202e", // U+202E \u2014 stored: a bidi override, text to every write door
}

func TestMain(m *testing.M) {
	os.Exit(runSuite(m))
}

// runSuite builds the binary once, puts it on PATH, and runs the tests.
// os.Exit lives one frame up so the temp dir's cleanup is not skipped.
func runSuite(m *testing.M) int {
	dir, err := os.MkdirTemp("", "selftracked-e2e-bin")
	if err != nil {
		fmt.Fprintln(os.Stderr, "e2e: temp dir:", err)

		return 1
	}
	defer func() { _ = os.RemoveAll(dir) }()

	if err := buildBinary(dir); err != nil {
		fmt.Fprintln(os.Stderr, "e2e:", err)

		return 1
	}
	// Prepending is what testscript.Main does for its own commands: the
	// scripts resolve `strk` the way a shell would, off PATH.
	if err := os.Setenv("PATH", dir+string(filepath.ListSeparator)+os.Getenv("PATH")); err != nil {
		fmt.Fprintln(os.Stderr, "e2e: PATH:", err)

		return 1
	}

	return m.Run()
}

// buildBinary compiles cmd/strk into dir. It runs from the module
// root, which is two levels up from this package's own directory — computed
// from the source path rather than from the process's cwd, which `go test`
// sets to the package directory but nothing promises will stay that way.
func buildBinary(dir string) error {
	out := filepath.Join(dir, binaryName)
	if runtime.GOOS == "windows" {
		out += ".exe"
	}
	args := buildArgs(out, os.Getenv("GOCOVERDIR"))
	cmd := exec.Command("go", args...)
	cmd.Dir = moduleRoot()
	if combined, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("go %s: %w\n%s", strings.Join(args, " "), err, combined)
	}

	return nil
}

// buildArgs is the `go build` argv for the suite's binary. The -cover
// instrumentation is added only when GOCOVERDIR names a directory: an
// instrumented binary writes a counter file on every run, and a plain
// `make gates` run has nowhere to put them.
func buildArgs(out, coverDir string) []string {
	args := []string{"build", "-trimpath"}
	if coverDir != "" {
		args = append(args, "-cover")
	}

	return append(args, "-o", out, "./cmd/strk")
}

// moduleRoot is this file's directory, two levels up: test/e2e → repo root.
func moduleRoot() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return ".."
	}

	return filepath.Join(filepath.Dir(file), "..", "..")
}

func TestScripts(t *testing.T) {
	t.Parallel()
	testscript.Run(t, testscript.Params{
		Dir: "testdata",
		// The scenarios commit for real, so git needs an identity; and the
		// machine's own git configuration is cut off, because a global
		// core.hooksPath or includeIf would otherwise reach R5 and R11 and
		// make the suite's verdict depend on the developer's dotfiles.
		Setup: func(env *testscript.Env) error {
			env.Vars = append(env.Vars,
				"GIT_AUTHOR_NAME=e2e",
				"GIT_AUTHOR_EMAIL=e2e@example.invalid",
				"GIT_COMMITTER_NAME=e2e",
				"GIT_COMMITTER_EMAIL=e2e@example.invalid",
				"GIT_CONFIG_GLOBAL="+os.DevNull,
				"GIT_CONFIG_SYSTEM="+os.DevNull,
			)
			env.Vars = append(env.Vars, runeVars...)

			return nil
		},
		Cmds: map[string]func(ts *testscript.TestScript, neg bool, args []string){
			"expectexit":  expectExit,
			"gitsha":      gitSHA,
			"metaline":    metaLine,
			"pathrow":     pathRow,
			"repeat":      repeatVar,
			"restampdump": restampDumpCmd,
			"storyrow":    storyRow,
		},
	})
}

// expectExit runs a command and asserts its exit code LITERALLY: the §6.1
// contract distinguishes 1 (refused) from 2 (usage or infrastructure), and
// testscript's own `!` only distinguishes zero from nonzero.
func expectExit(ts *testscript.TestScript, neg bool, args []string) {
	if neg || len(args) < 2 {
		ts.Fatalf("usage: expectexit <code> <command> [args...]")
	}
	want, err := strconv.Atoi(args[0])
	if err != nil {
		ts.Fatalf("expectexit: %q is not a code", args[0])
	}
	got := 0
	if runErr := ts.Exec(args[1], args[2:]...); runErr != nil {
		var exitErr *exec.ExitError
		if !errors.As(runErr, &exitErr) {
			ts.Fatalf("expectexit: %v", runErr)
		}
		got = exitErr.ExitCode()
	}
	if got != want {
		ts.Fatalf("exit %d, want %d", got, want)
	}
}

// gitSHA resolves a revision in the script's work dir and binds it to a
// script environment variable. A worklog's commits cell must cite an object
// that resolves (R5), and a scenario cannot paste a hash it has not made
// yet — so it makes the commit, then asks git what it is called.
func gitSHA(ts *testscript.TestScript, neg bool, args []string) {
	if neg || len(args) < 1 || len(args) > 2 {
		ts.Fatalf("usage: gitsha <envvar> [rev]")
	}
	rev := "HEAD"
	if len(args) == 2 {
		rev = args[1]
	}
	cmd := exec.Command("git", "rev-parse", rev)
	cmd.Dir = ts.MkAbs(".")
	out, err := cmd.Output()
	ts.Check(err)
	sha := strings.TrimSpace(string(out))
	if sha == "" {
		ts.Fatalf("gitsha: %q resolved to nothing", rev)
	}
	ts.Setenv(args[0], sha)
}

// metaLine crafts a dump: it sets `meta` key = value in the tracked
// .selftracked/dump.sql, replacing that key's line or appending a new row
// to the data region. It is the scenario's way to play the attacker at
// §8.5's door — a hand-written dump would have to carry the whole
// byte-equal DDL block and would rot the day the schema moves, so the
// scenarios mutate the serializer's own output instead.
//
// `metaline -repeat N key value` prefixes the key with N copies of "A",
// so a scenario can craft a hostile key length without a 4 KiB script
// line. The value is quoted the way the serializer quotes text.
//
// `metaline -delete key` REMOVES the key's row instead of seating one. The
// load door requires only `schema_version` and `events_archived_through`,
// so a dump missing a CONFIGURATION key loads — which is the only route to
// an instance whose `meta` lacks a settable key, the state task #94's
// `config set` guard answers. The command refuses if the key is absent
// already, so a scenario cannot silently assert against a no-op.
func metaLine(ts *testscript.TestScript, neg bool, args []string) {
	if neg {
		ts.Fatalf("usage: metaline [-repeat N] <key> <value> | metaline -delete <key>")
	}
	if len(args) == 2 && args[0] == "-delete" {
		metaDelete(ts, args[1])

		return
	}
	pad := 0
	if len(args) >= 2 && args[0] == "-repeat" {
		n, err := strconv.Atoi(args[1])
		if err != nil || n < 0 {
			ts.Fatalf("metaline: -repeat wants a count, got %q", args[1])
		}
		pad, args = n, args[2:]
	}
	if len(args) != 2 {
		ts.Fatalf("usage: metaline [-repeat N] <key> <value> | metaline -delete <key>")
	}
	key, value := strings.Repeat("A", pad)+args[0], args[1]

	path := ts.MkAbs(filepath.Join(".selftracked", "dump.sql"))
	text, err := os.ReadFile(path)
	ts.Check(err)
	line := metaInsertHead + sqlQuote(key) + ", " + sqlQuote(value) + ");"
	head := metaInsertHead + sqlQuote(key) + ", "

	lines := strings.Split(strings.TrimSuffix(string(text), "\n"), "\n")
	replaced := false
	for i, l := range lines {
		if strings.HasPrefix(l, head) {
			lines[i], replaced = line, true

			break
		}
	}
	if !replaced {
		lines = append(lines, line)
	}
	writeCraftedDump(ts, path, strings.Join(lines, "\n")+"\n")
}

// writeCraftedDump writes a hand-crafted dump back, RE-STAMPING the v2
// header's body_sha256 over the body it is about to write (§8.1). From
// schema v2 the digest is the load door's outermost check, so a scenario
// that mutated the serializer's output without re-stamping would be refused
// at the digest and would never reach the door it is written about. That is
// the digest's stated ceiling in action: it stops accidents, not an author
// who recomputes it — and these scenarios ARE that author.
func writeCraftedDump(ts *testscript.TestScript, path, text string) {
	ts.Check(os.WriteFile(path, []byte(restampDump(text)), 0o600))
}

// restampDump recomputes the header's body_sha256 over everything after the
// header line. A header with no such field — a v1 dump, or one a scenario
// mangled on purpose — is returned unchanged: this repairs one field, it
// does not synthesize a header.
func restampDump(text string) string {
	header, body, found := strings.Cut(text, "\n")
	if !found {
		return text
	}
	fields := strings.Fields(header)
	stamped := false
	for i, f := range fields {
		if strings.HasPrefix(f, dump.BodyDigestField+"=") {
			fields[i] = dump.BodyDigestField + "=" + dump.BodyDigest(body)
			stamped = true
		}
	}
	if !stamped {
		return text
	}

	return strings.Join(fields, " ") + "\n" + body
}

// restampDumpCmd is the script command `restampdump [path]`, for a scenario
// that crafts its dump through the shell (sed, a here-doc) rather than
// through the commands above. It defaults to the tracked dump.
func restampDumpCmd(ts *testscript.TestScript, neg bool, args []string) {
	if neg || len(args) > 1 {
		ts.Fatalf("usage: restampdump [path]")
	}
	rel := filepath.Join(".selftracked", "dump.sql")
	if len(args) == 1 {
		rel = args[0]
	}
	path := ts.MkAbs(rel)
	text, err := os.ReadFile(path)
	ts.Check(err)
	stamped := restampDump(string(text))
	if stamped == string(text) {
		ts.Fatalf("restampdump: %s carries no %s field to re-stamp", rel, dump.BodyDigestField)
	}
	ts.Check(os.WriteFile(path, []byte(stamped), 0o600))
}

// metaDelete drops one `meta` row from the tracked dump.
func metaDelete(ts *testscript.TestScript, key string) {
	path := ts.MkAbs(filepath.Join(".selftracked", "dump.sql"))
	text, err := os.ReadFile(path)
	ts.Check(err)
	head := metaInsertHead + sqlQuote(key) + ", "

	lines := strings.Split(strings.TrimSuffix(string(text), "\n"), "\n")
	kept := make([]string, 0, len(lines))
	dropped := false
	for _, l := range lines {
		if strings.HasPrefix(l, head) {
			dropped = true

			continue
		}
		kept = append(kept, l)
	}
	if !dropped {
		ts.Fatalf("metaline -delete: the dump carries no %q row", key)
	}
	writeCraftedDump(ts, path, strings.Join(kept, "\n")+"\n")
}

// pathRow plants a `path_dictionary` row in the tracked dump, in the
// serializer's own sort position, so a following `load --force` seats it
// without turning R1 red for an ordering reason.
//
// It exists because since the amendment
// `path-roots-are-bounded-to-the-repository` the three writing verbs refuse
// an out-of-bound root, so a scenario that needs a legacy one — the row R2
// reports and the root `link` must resolve against the repository root —
// can only arrive by tampering outside every verb. That is the state the
// rule exists to report, and a dump is the reproducible way to reach it.
//
// Usage: `pathrow CLASS SCOPE ROOT`. The row is non-ephemeral with an empty
// note; an ephemeral variant would need a fourth argument no scenario asks
// for yet.
func pathRow(ts *testscript.TestScript, neg bool, args []string) {
	const pathRowArgs = 3
	if neg || len(args) != pathRowArgs {
		ts.Fatalf("usage: pathrow <class> <scope> <root>")
	}
	line := pathInsertHead + sqlQuote(args[0]) + ", " + sqlQuote(args[1]) + ", " +
		sqlQuote(args[2]) + ", 0, '');"

	path := ts.MkAbs(filepath.Join(".selftracked", "dump.sql"))
	text, err := os.ReadFile(path)
	ts.Check(err)
	lines := strings.Split(strings.TrimSuffix(string(text), "\n"), "\n")

	// The serializer emits this table's rows sorted, one per line; the new
	// row goes after the last existing row that sorts before it, which for
	// the seeded dictionary is a plain string comparison of whole lines.
	at := -1
	for i, l := range lines {
		if !strings.HasPrefix(l, pathInsertHead) {
			continue
		}
		if at < 0 {
			at = i
		}
		if l < line {
			at = i + 1
		}
	}
	if at < 0 {
		ts.Fatalf("pathrow: the dump holds no path_dictionary rows to sort against")
	}
	lines = slices.Insert(lines, at, line)
	writeCraftedDump(ts, path, strings.Join(lines, "\n")+"\n")
}

// storyRow crafts a dump: it REPLACES the `stories` row of (epic, id) in the
// tracked .selftracked/dump.sql with the given title and status, the other
// columns empty — the shape `story add` leaves.
//
// It exists because R12's story half (amendment
// `r12-story-half-names-its-discriminator`) reports a DISSOLVED story that
// carries neither its own DISSOLVED worklog row nor the epic's `import` row,
// and no verb can produce that: `story dissolve` appends the row in the same
// transaction, and the importer owes the epic its row. The state the rule
// exists to report is therefore reachable only by tampering outside every
// verb, and a dump is the reproducible way to reach it.
//
// Replacing an EXISTING row rather than seating a new one keeps the
// serializer's own sort position, and the command refuses when the row is
// absent so a scenario cannot silently assert against a no-op.
//
// Usage: `storyrow <epic> <id> <title> <status>`.
func storyRow(ts *testscript.TestScript, neg bool, args []string) {
	const storyRowArgs = 4
	if neg || len(args) != storyRowArgs {
		ts.Fatalf("usage: storyrow <epic> <id> <title> <status>")
	}
	head := storyInsertHead + sqlQuote(args[0]) + ", " + sqlQuote(args[1]) + ", "
	line := head + sqlQuote(args[2]) + ", " + sqlQuote(args[3]) + ", '', '');"

	path := ts.MkAbs(filepath.Join(".selftracked", "dump.sql"))
	text, err := os.ReadFile(path)
	ts.Check(err)
	lines := strings.Split(strings.TrimSuffix(string(text), "\n"), "\n")
	replaced := false
	for i, l := range lines {
		if strings.HasPrefix(l, head) {
			lines[i], replaced = line, true

			break
		}
	}
	if !replaced {
		ts.Fatalf("storyrow: the dump carries no %s/%s row", args[0], args[1])
	}
	writeCraftedDump(ts, path, strings.Join(lines, "\n")+"\n")
}

// repeatVar binds an environment variable to UNIT repeated COUNT times, so a
// scenario can pass an argv value past a render bound without a kilobyte-long
// script line — the same reason `metaline -repeat N` exists. The value goes
// through the environment because testscript expands an unquoted argument
// without resplitting it, so the whole repetition lands in one argv element.
//
// Usage: `repeat <envvar> <count> <unit>`.
func repeatVar(ts *testscript.TestScript, neg bool, args []string) {
	const repeatArgs = 3
	if neg || len(args) != repeatArgs {
		ts.Fatalf("usage: repeat <envvar> <count> <unit>")
	}
	n, err := strconv.Atoi(args[1])
	if err != nil || n <= 0 {
		ts.Fatalf("repeat: %q is not a positive count", args[1])
	}
	ts.Setenv(args[0], strings.Repeat(args[2], n))
}

// metaInsertHead is the serializer's `meta` statement head: one line per
// row, which is what makes line surgery on a dump well defined.
const metaInsertHead = "INSERT INTO meta (key, value) VALUES ("

// pathInsertHead is the same for `path_dictionary`.
const pathInsertHead = "INSERT INTO path_dictionary (class, scope, root, ephemeral, note) VALUES ("

// storyInsertHead is the same for `stories`.
const storyInsertHead = "INSERT INTO stories (epic, id, title, status, dod, blocked) VALUES ("

func sqlQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// TestBuildArgsInstrumentsOnlyWhenAskedTo pins the coverage switch: the
// gates run must get a plain binary, and only a GOCOVERDIR-carrying run may
// pay for instrumentation. Everything else about the argv stays identical,
// so the binary under test is the same one either way.
func TestBuildArgsInstrumentsOnlyWhenAskedTo(t *testing.T) {
	t.Parallel()

	plain := buildArgs("/out/strk", "")
	require.Equal(t, []string{"build", "-trimpath", "-o", "/out/strk", "./cmd/strk"}, plain)
	assert.NotContains(t, plain, "-cover")

	instrumented := buildArgs("/out/strk", "/cov")
	assert.Contains(t, instrumented, "-cover")
	require.Equal(t, []string{"build", "-trimpath", "-cover", "-o", "/out/strk", "./cmd/strk"}, instrumented)
}
