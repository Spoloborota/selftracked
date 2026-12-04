package load_test

// This file covers §8.5 step 4's door over `meta`: the closed schema-v1
// key set and the three configuration value domains (amendments
// `load-validates-meta-against-a-closed-key-set` and
// `load-validates-the-configuration-values`, task #129). The cli half of
// the acceptance lives in test/e2e/testdata; these are the unit-level
// checks over the door itself.

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/load"
	"github.com/Spoloborota/selftracked/internal/schema"
)

// metaLinePrefix is the serializer's meta statement head; a dump carries
// one line per row, so a row is replaced or appended by line surgery.
const metaLinePrefix = "INSERT INTO meta (key, value) VALUES ("

// withMetaRow returns dump text whose `meta` carries key = value: the
// existing line for that key is replaced, or the row is appended to the
// data region when the key is new. The value is quoted the way the
// serializer quotes text.
func withMetaRow(text []byte, key, value string) []byte {
	line := metaLinePrefix + sqlQuote(key) + ", " + sqlQuote(value) + ");"
	lines := strings.Split(strings.TrimSuffix(string(text), "\n"), "\n")
	head := metaLinePrefix + sqlQuote(key) + ", "
	for i, l := range lines {
		if strings.HasPrefix(l, head) {
			lines[i] = line

			return []byte(restamped(strings.Join(lines, "\n") + "\n"))
		}
	}

	return []byte(restamped(strings.Join(append(lines, line), "\n") + "\n"))
}

func sqlQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// TC-META-62. TestMetaDoorClosedSetMatchesTheSeed pins the door's
// vocabulary to the keys a fresh instance is actually born with. The set is
// compiled in literally — a security boundary must not move because a seed
// list moved — and this is the check that says so out loud when either side
// changes.
func TestMetaDoorClosedSetMatchesTheSeed(t *testing.T) {
	t.Parallel()

	db, err := schema.Open(filepath.Join(t.TempDir(), "seed.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := schema.Create(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	rows, err := db.QueryContext(t.Context(), `SELECT key FROM meta`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	seeded := map[string]bool{}
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			t.Fatal(err)
		}
		seeded[k] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	// The set is schema v4's twelve: `init` compiles the current version, so
	// the door this seed must satisfy is the current version's.
	for k := range seeded {
		if !load.MetaKeysV4[k] {
			t.Errorf("init seeds %q, which the load door refuses", k)
		}
	}
	for k := range load.MetaKeysV4 {
		if !seeded[k] {
			t.Errorf("the load door admits %q, which init does not seed", k)
		}
	}
	// active_verb is the key the amendment exists for: transaction-internal,
	// never seeded, never admitted — in either version's set.
	if load.MetaKeysV4["active_verb"] || load.MetaKeysV2["active_verb"] || load.MetaKeysV1["active_verb"] {
		t.Error("the load door admits active_verb; the amendment refuses it by name")
	}
	// The v1 set stays five and stays closed: a v1 dump carrying an
	// `adopt.*` key is refused exactly as it was before schema v2 existed.
	if load.MetaKeysV1["adopt.gitignore"] {
		t.Error("the schema-v1 set admits an adopt.* key; v1 never had one")
	}
	// tracker_branch is schema v4's: a v2 or v3 dump carrying it is refused.
	if load.MetaKeysV2["tracker_branch"] {
		t.Error("the schema-v2 set admits tracker_branch; v4 added it")
	}
}

// TestMetaDoorRefusesKeysOutsideTheClosedSet drives the whole door — parse
// then build — because the refusal must happen before a database is built,
// not merely inside a helper.
func TestMetaDoorRefusesKeysOutsideTheClosedSet(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name, key, value, want string
	}{
		{
			"active_verb", "active_verb", "epic-close",
			`meta key "active_verb" is outside the closed schema-v` + extCur + ` set`,
		},
		{"unknown", "salt", "deadbeef", `meta key "salt" is outside the closed schema-v` + extCur + ` set`},
		{"empty", "", "x", `meta key "" is outside the closed schema-v` + extCur + ` set`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			wantRefused(t, withMetaRow(goodDump(t), tc.key, tc.value), tc.want)
		})
	}
}

// olderDump frames meta rows, each a key and a value, as a dump of an older
// schema version: that version's header, its frozen DDL, then the rows.
func olderDump(version int, rows ...[2]string) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "-- selftracked dump schema_version=%d tasks=0 artifacts=0", version)
	if version > 1 {
		b.WriteString(" body_sha256=") // restamped fills it; v1's header has none
	}
	b.WriteString("\n" + load.Steps[version].DDL)
	for _, row := range rows {
		b.WriteString(metaLinePrefix + sqlQuote(row[0]) + ", " + sqlQuote(row[1]) + ");\n")
	}

	return []byte(restamped(b.String()))
}

// TestMetaDoorJudgesAV3DumpByItsOwnKeySet drives the key-set selection at
// the v3/v4 boundary: tracker_branch arrived with v4, so a v3 dump carrying
// it is refused, by the set its own version admits.
func TestMetaDoorJudgesAV3DumpByItsOwnKeySet(t *testing.T) {
	t.Parallel()

	d, err := load.Parse(olderDump(3,
		[2]string{"events_archived_through", "0"},
		[2]string{"schema_version", "3"},
		[2]string{"tracker_branch", "main"}))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	err = load.ValidateMeta(d)
	if err == nil {
		t.Fatal("a v3 dump carrying tracker_branch was admitted")
	}
	if want := `meta key "tracker_branch" is outside the closed schema-v3 set`; !strings.Contains(err.Error(), want) {
		t.Fatalf("refused with %q; want substring %q", err, want)
	}
}

// TestAnOlderDumpMustCarryItsOwnRequiredRows is step 4 (a) for a dump older
// than the binary: the migration pins the schema_version row, so a missing
// or wrong one must be refused before it runs. It drives the door the verbs
// share, which resolves `.selftracked` in the working directory, so it does
// not run parallel.
func TestAnOlderDumpMustCarryItsOwnRequiredRows(t *testing.T) {
	boundary := [2]string{"events_archived_through", "0"}
	for _, tc := range []struct {
		name string
		rows [][2]string
		want string
	}{
		{"sound", [][2]string{boundary, {"schema_version", "1"}}, ""},
		{
			"schema_version disagrees with the header",
			[][2]string{boundary, {"schema_version", "7"}},
			`header schema_version=1 but meta row says "7"`,
		},
		{"no schema_version", [][2]string{boundary}, "meta lacks the schema_version row"},
		{
			"no events_archived_through",
			[][2]string{{"schema_version", "1"}},
			"meta lacks the events_archived_through row",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if err := os.Mkdir(".selftracked", 0o750); err != nil {
				t.Fatal(err)
			}
			rows := append([][2]string{
				{"idle_days", "14"}, {"prime_cap", "20"}, {"production_globs", ""},
			}, tc.rows...)
			if err := os.WriteFile(filepath.Join(".selftracked", "dump.sql"), olderDump(1, rows...), 0o600); err != nil {
				t.Fatal(err)
			}
			err := load.BuildFromTracked(&cli.Env{Stdout: io.Discard, Stderr: io.Discard})
			if tc.want == "" {
				if err != nil {
					t.Fatalf("the sound v1 dump was refused: %v", err)
				}

				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v; want a refusal containing %q", err, tc.want)
			}
		})
	}
}

// TestMetaDoorRefusesValuesOutsideTheirDomain covers step 4 (c): the four
// configuration values are held to the domain `config set` enforces, so a
// value that crossed the door is one a verb could have written.
func TestMetaDoorRefusesValuesOutsideTheirDomain(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name, key, value, want string
	}{
		{"negative", "idle_days", "-1", `meta idle_days value "-1" is outside the domain`},
		{"zero", "idle_days", "0", `meta idle_days value "0" is outside the domain`},
		{"signed", "idle_days", "+5", `meta idle_days value "+5" is outside the domain`},
		{"leading zero", "prime_cap", "007", `meta prime_cap value "007" is outside the domain`},
		{"not a number", "prime_cap", "twenty", `meta prime_cap value "twenty" is outside the domain`},
		{"past 64 bits", "prime_cap", "9223372036854775808", `is outside the domain`},
		{"unparseable glob", "production_globs", "internal/[", `production_globs value "internal/["`},
		// Schema v4's key (amendment `schema-version-4`): a name git refuses.
		{"branch with a space", "tracker_branch", "two words", `meta tracker_branch value "two words"`},
		{"branch HEAD", "tracker_branch", "HEAD", `meta tracker_branch value "HEAD"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			wantRefused(t, withMetaRow(goodDump(t), tc.key, tc.value), tc.want)
			wantRefused(t, withMetaRow(goodDump(t), tc.key, tc.value),
				"re-set the key canonically on the source instance and re-dump")
		})
	}
}

// TestMetaDoorAdmitsTheStatedDomains is the accepted side: the door refuses
// a vocabulary, not a population, and the values the specification names as
// legal — the empty opt-out included — still load.
func TestMetaDoorAdmitsTheStatedDomains(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ name, key, value string }{
		{"integer", "idle_days", "1"},
		{"large integer", "prime_cap", "9223372036854775807"},
		{"glob list", "production_globs", "internal/** cmd/**"},
		{"empty opt-out", "production_globs", ""},
		{"whitespace opt-out", "production_globs", "   "},
		{"branch name", "tracker_branch", "feature/x-1"},
		{"no branch enforced", "tracker_branch", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			db := buildFrom(t, withMetaRow(goodDump(t), tc.key, tc.value))
			defer func() { _ = db.Close() }()
			var got string
			if err := db.QueryRowContext(context.Background(),
				`SELECT value FROM meta WHERE key = ?`, tc.key).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != tc.value {
				t.Fatalf("meta %s = %q, want %q", tc.key, got, tc.value)
			}
		})
	}
}

// TestMetaDoorClipsTheEchoOnARuneBoundary is the second half of the bound:
// a bound that cuts by byte turns a multi-byte character astride the
// boundary into two invalid halves, and the refusal — the boundary's own
// report — is then malformed text. The key here is one ASCII byte followed
// by two-byte characters, so the 30th BYTE falls between the halves of a
// character while the 30th RUNE does not.
func TestMetaDoorClipsTheEchoOnARuneBoundary(t *testing.T) {
	t.Parallel()

	// Written as an escape: the repository's sources stay ASCII.
	const twoByte = "\u00e9"
	key := "k" + strings.Repeat(twoByte, 60)
	d, err := load.Parse(withMetaRow(goodDump(t), key, "x"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	err = load.ValidateMeta(d)
	if err == nil {
		t.Fatal("the multi-byte key was admitted")
	}
	msg := err.Error()
	if !utf8.ValidString(msg) {
		t.Fatalf("the refusal is not valid UTF-8: %q", msg)
	}
	if strings.ContainsRune(msg, utf8.RuneError) {
		t.Fatalf("the refusal carries a replacement character — a character was cut in half: %q", msg)
	}
	// The clip is 30 runes: the message carries exactly that prefix of the
	// key and not one rune more. Re-derived here from the key itself, not
	// from the door's constant.
	runes := []rune(key)
	const clip = 30
	if !strings.Contains(msg, string(runes[:clip])) {
		t.Fatalf("the refusal does not carry the key's %d-rune prefix: %q", clip, msg)
	}
	if strings.Contains(msg, string(runes[:clip+1])) {
		t.Fatalf("the refusal carries more than %d runes of the key: %q", clip, msg)
	}
}

// TestMetaDoorBoundsANonTextValue covers quoteClipped's remaining branches:
// the column is TEXT, so a non-text literal is outside every domain by
// construction, and the refusal that says so renders it through the same
// bound rather than through an unbounded Sprintf.
func TestMetaDoorBoundsANonTextValue(t *testing.T) {
	t.Parallel()

	dump := withMetaRow(goodDump(t), "idle_days", "5")
	numeric := strings.Replace(string(dump),
		metaLinePrefix+sqlQuote("idle_days")+", '5');",
		metaLinePrefix+sqlQuote("idle_days")+", 5);", 1)
	if numeric == string(dump) {
		t.Fatal("the fixture did not replace the idle_days line")
	}
	d, err := load.Parse([]byte(restamped(numeric)))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	err = load.ValidateMeta(d)
	if err == nil {
		t.Fatal("an integer literal was admitted for a TEXT column")
	}
	msg := err.Error()
	if !strings.Contains(msg, "5") {
		t.Fatalf("the refusal does not render the offending value: %q", msg)
	}
	if !utf8.ValidString(msg) || len(msg) > 512 {
		t.Fatalf("the refusal is unbounded or malformed: %d bytes, %q", len(msg), msg)
	}
}

// TestMetaDoorBoundsTheTextItEchoes is the boundary's own hygiene: the
// refusal names the offending key, but a door that pastes an attacker's
// bytes into a diagnostic unbounded has made its report the payload.
func TestMetaDoorBoundsTheTextItEchoes(t *testing.T) {
	t.Parallel()

	hostile := strings.Repeat("A", 4096) + "'; DROP TABLE tasks; --"
	d, err := load.Parse(withMetaRow(goodDump(t), hostile, "x"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	err = load.ValidateMeta(d)
	if err == nil {
		t.Fatal("the hostile key was admitted")
	}
	msg := err.Error()
	if strings.Contains(msg, hostile) {
		t.Fatal("the refusal echoed the dump-supplied key unbounded")
	}
	if len(msg) > 512 {
		t.Fatalf("refusal message is %d bytes; the echo is not bounded", len(msg))
	}
}
