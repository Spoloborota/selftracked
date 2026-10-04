package verb

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/textrules"
)

// criteriaAddFlagSet builds the FlagSet `criteria add` REALLY runs on: the
// declarations come from `CriteriaVerbs()`'s own `Flags` function, the way
// the dispatcher builds them (`flagSet`, internal/cli/cli.go — same
// ContinueOnError set, output discarded). A test that declared the two flags
// itself would stay green with `--criterion` undeclared in the catalog,
// which is exactly the registration regression worth catching here rather
// than only in the txtar fixture.
func criteriaAddFlagSet(t *testing.T) *flag.FlagSet {
	t.Helper()
	var sub *cli.Sub
	for _, v := range CriteriaVerbs() {
		if v.Name != evCriteria {
			continue
		}
		for i := range v.Subs {
			if v.Subs[i].Name == subAdd {
				sub = &v.Subs[i]
			}
		}
	}
	if sub == nil {
		t.Fatal("CriteriaVerbs() no longer declares a `criteria add` sub")
	}
	fs := flag.NewFlagSet("criteria add", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	if sub.Flags == nil {
		t.Fatal("`criteria add` declares no flags at all")
	}
	sub.Flags(fs)
	return fs
}

// criterionFlagValue reads a declared flag's current value off the FlagSet.
// It is how the test reaches the variables `CriteriaVerbs()` binds inside
// its own closure: an undeclared flag has no Lookup entry, and that is the
// regression, reported as a failure rather than as a nil dereference.
func criterionFlagValue(t *testing.T, fs *flag.FlagSet, name string) string {
	t.Helper()
	f := fs.Lookup(name)
	if f == nil {
		t.Fatalf("`criteria add` does not declare --%s; §6.2 makes both spellings one accepted flag", name)
	}
	return f.Value.String()
}

// TestCriterionFlagResolution pins `criteria add`'s two spellings of one flag
// (§6.2, amendment `one-name-for-the-criterion-field`) at the resolution
// itself, where the txtar fixture cannot see the flag NAME that comes back —
// and the name is load-bearing: it is what the §8.1 control-character
// refusal quotes, so an operator who typed `--criterion` is not told their
// `--text` is malformed.
//
// The parse is driven through the catalog's own FlagSet rather than by
// setting the two strings directly, for two reasons: what distinguishes an
// absent flag from one given an empty value is `fs.Visit`, which only a
// parse populates; and the declarations under test are the registered ones,
// so undeclaring either spelling fails here.
func TestCriterionFlagResolution(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		args      []string
		wantValue string
		wantFlag  string
		wantErr   string
	}{
		{"primary", []string{"--text", "a criterion"}, "a criterion", "--text", ""},
		{"alias", []string{"--criterion", "a criterion"}, "a criterion", "--criterion", ""},
		{"neither", nil, "", "--text", ""},
		{"both-same", []string{"--text", "same", "--criterion", "same"}, "same", "--text", ""},
		{"both-differ", []string{"--text", "one", "--criterion", "other"}, "", "", "different values"},
		// The empty-versus-absent pair, which is the whole reason the
		// resolution reads fs.Visit and not the strings: `--text ''` is a
		// value that contradicts the alias, while an omitted `--text` is not.
		{"empty-primary-contradicts", []string{"--text", "", "--criterion", "x"}, "", "", "different values"},
		{"empty-primary-alone", []string{"--text", ""}, "", "--text", ""},
		{"empty-alias-alone", []string{"--criterion", ""}, "", "--criterion", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fs := criteriaAddFlagSet(t)
			if err := fs.Parse(tc.args); err != nil {
				t.Fatalf("parse %v: %v", tc.args, err)
			}
			text := criterionFlagValue(t, fs, criterionName)
			criterion := criterionFlagValue(t, fs, criterionAlias)
			value, flagName, err := criterionFlag(fs, doorAdd, text, criterion)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("%v: want a refusal mentioning %q, got value=%q flag=%q err=%v",
						tc.args, tc.wantErr, value, flagName, err)
				}
				// A refusal must carry no usable value: a caller that ignored
				// the error would otherwise write one of the two claims.
				if value != "" {
					t.Fatalf("%v: a refused resolution must yield no value, got %q", tc.args, value)
				}
				// Both spellings are named, so the reader is not left guessing
				// which of the two the tool actually knows.
				for _, want := range []string{"--" + criterionName, "--" + criterionAlias} {
					if !strings.Contains(err.Error(), want) {
						t.Fatalf("%v: the refusal must name %s, got %q", tc.args, want, err.Error())
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("%v: unexpected refusal %v", tc.args, err)
			}
			if value != tc.wantValue || flagName != tc.wantFlag {
				t.Fatalf("%v: got (%q, %q), want (%q, %q)",
					tc.args, value, flagName, tc.wantValue, tc.wantFlag)
			}
		})
	}
}

// TestCriteriaAddUsageNamesBothSpellings pins the DoD clause directly: the
// surface that changed keeps a refusal naming the other spelling, so an
// adopter who learned `criterion` from the corpus is redirected rather than
// stopped. Asserted over the message a reader actually meets, and over both
// names, so a rewording that drops one fails here.
func TestCriteriaAddUsageNamesBothSpellings(t *testing.T) {
	t.Parallel()
	e := &cli.Env{Stdout: &strings.Builder{}, Stderr: &strings.Builder{}}
	err := criteriaAdd(e, "any-epic", "", "--"+criterionName)
	if err == nil {
		t.Fatal("criteria add with no criterion text must refuse")
	}
	msg := err.Error()
	for _, want := range []string{"--" + criterionName, "--" + criterionAlias} {
		if !strings.Contains(msg, want) {
			t.Fatalf("the empty-criterion refusal must name %s; got %q", want, msg)
		}
	}
}

// TestCriteriaMetScreensTheCommitsText pins §8.1's text screen on `criteria
// met --commits`: a `legacy: <why>` value passes the grammar-only shape gate
// whatever a non-blank why holds, so a control byte or an invalid UTF-8 byte
// is refused by the text screen every other text flag runs, under that
// screen's code and with the flag named — not stored, and not answered as a
// shape mismatch.
func TestCriteriaMetScreensTheCommitsText(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name, commits, code, wantIn string
	}{
		{
			name: "a control character", commits: "legacy: a\x1fb",
			code: codeControlChars, wantIn: "--commits contains a control character (0x1f)",
		},
		{
			name: "an invalid UTF-8 byte", commits: "legacy: a\xffb",
			code: codeInvalidUTF8, wantIn: "--commits is not valid UTF-8",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := screenMetFlags("read in review", tc.commits)
			if err == nil {
				t.Fatalf("screenMetFlags accepted --commits %q, want a refusal", tc.commits)
			}
			if got := refusalCode(err); got != tc.code {
				t.Errorf("refused with %q, want %q", got, tc.code)
			}
			if !strings.Contains(err.Error(), tc.wantIn) {
				t.Errorf("message is %q, want it to contain %q", err.Error(), tc.wantIn)
			}
		})
	}
}

// TC-REG-26 (#120): the criterion lookup tells a MISSING ROW from a driver
// failure. Both used to leave through the same `not-found` refusal, so a
// busy or corrupt database was reported at exit 1 — §6.1's "understood and
// correctly denied" — for a criterion nobody had established was absent, and
// the exit-2 environment class was unreachable from this path.
//
// The driver failure is induced by cancelling the query's context, which is
// the cheapest error that is not sql.ErrNoRows and reaches the same Scan.
func TestLookupCriterionClassesItsErrors(t *testing.T) {
	t.Parallel()
	db := criterionDB(t)

	// The absent row keeps its refusal: exit 1, code not-found.
	err := inTx(t, db, func(tx *sql.Tx) error {
		_, lookupErr := lookupCriterion(context.Background(), tx, "e", 99)

		return lookupErr
	})
	if got := refusalCode(err); got != "not-found" {
		t.Fatalf("absent criterion: code %q (%v), want %q", got, err, "not-found")
	}

	// The present row is read, not refused.
	err = inTx(t, db, func(tx *sql.Tx) error {
		row, lookupErr := lookupCriterion(context.Background(), tx, "e", 1)
		if lookupErr == nil && row.criterion != "the tests pass" {
			t.Fatalf("criterion text %q, want %q", row.criterion, "the tests pass")
		}

		return lookupErr
	})
	if err != nil {
		t.Fatalf("present criterion: unexpected error %v", err)
	}

	// A driver failure is NOT the not-found refusal: nothing was denied, and
	// the caller must meet the environment class instead.
	err = inTx(t, db, func(tx *sql.Tx) error {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, lookupErr := lookupCriterion(ctx, tx, "e", 1)

		return lookupErr
	})
	if err == nil {
		t.Fatal("a cancelled lookup must not succeed")
	}
	if got := refusalCode(err); got == "not-found" {
		t.Fatalf("a driver failure is reported as %q: %v", "not-found", err)
	}
	if got := refusalCode(err); got != "not-a-refusal" {
		t.Fatalf("a driver failure must reach the mapper unclassified, got code %q: %v", got, err)
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("the driver's own failure must ride in the wrapped error, got %v", err)
	}
}

// criterionDB is a fresh schema holding one epic with one attested criterion.
func criterionDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := schema.Open(filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := schema.Create(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e', 'g', 'ACTIVE', 'd')`,
		`INSERT INTO epic_criteria (epic, seq, criterion) VALUES ('e', 1, 'the tests pass')`,
	} {
		if _, err := db.ExecContext(t.Context(), stmt); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}

	return db
}

// approveEverything is the approvalCheck the engine's white-box tests pass
// where the gate is not what they test: every runnable text counts as
// approved, and neither git nor the record is consulted.
func approveEverything(context.Context) (func(string) bool, error) {
	return func(string) bool { return true }, nil
}

// criteriaEvidence seeds ONE runnable criterion on the close-conditions
// fixture epic, runs condition (3)'s engine over it exactly as `criteria
// check` does (persist=true), and returns the stored `epic_criteria.evidence`.
// It is the door these cases exercise: no test reached `runOne`,
// `executeCriterion` or `firstLine` before amendment
// `the-evidence-sink-normalizes-what-it-captures`.
func criteriaEvidence(t *testing.T, command string) string {
	t.Helper()
	db := freshEpicDB(t)
	if _, err := db.ExecContext(t.Context(),
		`INSERT INTO epic_criteria (epic, seq, criterion, met) VALUES (?, 1, ?, 0)`,
		fixtureEpic, "$ "+command); err != nil {
		t.Fatalf("seed criterion: %v", err)
	}
	tx, err := db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := runCriteria(t.Context(), tx, fixtureEpic, true, approveEverything); err != nil {
		t.Fatalf("runCriteria: %v", err)
	}
	var evidence string
	if err := tx.QueryRowContext(t.Context(),
		`SELECT evidence FROM epic_criteria WHERE epic = ? AND seq = 1`, fixtureEpic).Scan(&evidence); err != nil {
		t.Fatalf("read evidence: %v", err)
	}
	return evidence
}

// capturedLine cuts the command's captured output back out of the stored
// evidence line, whose shape is `FAIL <command>: <line> (exit status 1) @ <ts>`
// (runOne). It also holds the three assertions every case in this file shares:
// the stored value passes §8.1's write-time gate — which is what keeps R17's
// "no verb wrote this value" sentence TRUE of this column — and the verdict is
// still FAIL.
func capturedLine(t *testing.T, command, evidence string) string {
	t.Helper()
	if err := validateText("evidence", evidence); err != nil {
		t.Fatalf("stored evidence %q does not pass the write-time gate: %v", evidence, err)
	}
	if at, found := textrules.InvalidUTF8String(evidence); found {
		t.Fatalf("stored evidence %q is not valid UTF-8 at byte %d", evidence, at)
	}
	if r, at, found := textrules.ControlRune(evidence); found {
		t.Fatalf("stored evidence %q holds 0x%02x at rune %d", evidence, r, at)
	}
	head := "FAIL " + command + ": "
	tail := " (exit status 1) @ "
	if !strings.HasPrefix(evidence, head) {
		t.Fatalf("stored evidence %q does not open on the FAIL verdict and the command", evidence)
	}
	rest := strings.TrimPrefix(evidence, head)
	at := strings.LastIndex(rest, tail)
	if at < 0 {
		t.Fatalf("stored evidence %q does not carry the exit status and timestamp", evidence)
	}
	return rest[:at]
}

// TestCriteriaCheckNormalizesTheCapturedLine is the door half of amendment
// `the-evidence-sink-normalizes-what-it-captures`: what a failing criterion's
// command printed is NORMALIZED into the evidence, never refused, so a stray
// byte in a report cannot fail the criterion that produced it. The commands
// build their bytes from escaped octal, never from a pasted literal.
func TestCriteriaCheckNormalizesTheCapturedLine(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		command string
		want    string
	}{
		// A control byte becomes exactly ONE U+FFFD, where the byte was: the
		// command's trailing newline is consumed by firstLine's split and
		// never reaches the normalizer, so it does not become a second one.
		"a control byte becomes one U+FFFD": {
			command: `printf 'ok\001\n'; exit 1`,
			want:    "ok\ufffd",
		},
		// An invalid sequence becomes one U+FFFD too, and the dump keeps
		// decoding — the half that broke the artifact §8's whole contract is
		// about.
		"an invalid byte becomes one U+FFFD": {
			command: `printf 'bad\377\n'; exit 1`,
			want:    "bad\ufffd",
		},
		// §6.1's invisible set is a FLAG-DOOR rule that §8.1's gate has never
		// carried, and the sink mirrors the gate's set and not a wider one: a
		// zero-width space is stored VERBATIM. The row pins the deliberate
		// non-widening so a later reader does not read it as an oversight.
		"an invisible rune is stored verbatim": {
			command: `printf 'z\342\200\213y\n'; exit 1`,
			want:    "z\u200by",
		},
		// The regression half: plain ASCII output is stored exactly as it was
		// before the amendment. This is what keeps the normalizer from being a
		// rewrite of every evidence line.
		"plain ASCII is stored byte-identically": {
			command: `printf 'plain ok\n'; exit 1`,
			want:    "plain ok",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			evidence := criteriaEvidence(t, tc.command)
			if got := capturedLine(t, tc.command, evidence); got != tc.want {
				t.Fatalf("captured line = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestCriteriaCheckClipsTheCapturedLineOnARuneBoundary covers the clip half:
// firstLine's no-newline fallback cut at a raw BYTE index until this
// amendment, so a value carrying no control byte and no invalid sequence —
// input no gate would ever have refused — was stored cut mid-codepoint and
// took an R17 finding. This is task #107's class at the one clip site that did
// not go through textrules.Clip, and TC-REG-13's sibling.
func TestCriteriaCheckClipsTheCapturedLineOnARuneBoundary(t *testing.T) {
	t.Parallel()

	// The measured straddling shape: `a` plus 61 U+00E9 runes and no newline
	// is 123 bytes, whose byte-120 cut fell INSIDE the 61st rune. Sixty-two
	// runes is inside the 120-RUNE bound the site now counts in, so the value
	// is stored whole — the defect is gone rather than merely relocated.
	t.Run("the straddling shape is stored whole", func(t *testing.T) {
		t.Parallel()
		const command = `printf 'a'; i=0; while [ $i -lt 61 ]; do printf '\303\251'; i=$((i+1)); done; exit 1`
		want := "a" + strings.Repeat("\u00e9", 61)
		evidence := criteriaEvidence(t, command)
		if got := capturedLine(t, command, evidence); got != want {
			t.Fatalf("captured line = %q, want %q", got, want)
		}
	})

	// Past the bound the cut still happens, and now it falls on a rune
	// boundary and carries ClipMark, so a truncated line reads as truncated.
	t.Run("past the bound the cut is rune-safe and marked", func(t *testing.T) {
		t.Parallel()
		const command = `i=0; while [ $i -lt 130 ]; do printf '\303\251'; i=$((i+1)); done; exit 1`
		want := strings.Repeat("\u00e9", evidenceClip) + textrules.ClipMark
		evidence := criteriaEvidence(t, command)
		got := capturedLine(t, command, evidence)
		if got != want {
			t.Fatalf("captured line = %q (%d runes), want %d runes plus ClipMark",
				got, textrules.RuneLen(got), evidenceClip)
		}
	})
}
