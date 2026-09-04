package verb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// FuzzConfigSetIntegerDomain fuzzes §6.2's canonical-decimal domain at
// `config set`, the door that writes `idle_days` and `prime_cap` — the
// domain task #131 was routed to enforce, and the one §8.5's load door
// already applies inbound while naming it "the domain `config set`
// enforces". Generative pressure is worth spending here because the
// property is not "the validator is right" but "the stored spelling is the
// one a verb could have written": `strconv.Atoi` accepts `007` and `+5`,
// so a door that merely parses admits values whose presence in a database
// R10 is entitled to read as tampering, and whose dump the load door then
// refuses.
//
// The invariant is re-derived from the standard library's own round trip —
// parse, then re-render — never from the predicate under test: a check that
// asked configdomain whether configdomain was right would pass by
// construction.
func FuzzConfigSetIntegerDomain(f *testing.F) {
	for _, seed := range canonicalDecimalSeeds() {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, value string) {
		configIntegerDomainInvariant(t, value)
	})
}

// TestConfigSetIntegerDomainSeedCorpus is the pinned deterministic instance
// of the seed family (the acceptance wiring of
// docs/v0-refactoring-testing-spec.md §5: a `fuzz` case collapses to one
// pass/fail through a named scenario, while the generative run around it
// stays outside the manifest's inversion logic). The subtest carries the
// case id.
func TestConfigSetIntegerDomainSeedCorpus(t *testing.T) {
	t.Run("TC-META-15", func(t *testing.T) {
		for i, seed := range canonicalDecimalSeeds() {
			configIntegerDomainInvariant(t, seed)
			if t.Failed() {
				t.Fatalf("seed %d (%q) failed the integer domain's invariant", i, seed)
			}
		}
	})
}

// canonicalDecimalSeeds is the TC-META-15 family: the value domain of the
// two integer configuration keys. Every group the design names is present —
// signs, leading zeros, surrounding whitespace, `_` separators, non-ASCII
// digits, values past the 64-bit range — and the accepted side rides along
// so the invariant can fail in both directions.
//
// The non-ASCII digits are written as escapes: the repository's sources
// stay ASCII.
func canonicalDecimalSeeds() []string {
	return []string{
		// The canonical side.
		"1", "5", "7", "14", "20", "365", "9223372036854775807",
		// Signs.
		"+5", "+0", "-1", "-0", "+", "-", "++5", "+-5",
		// Leading zeros.
		"007", "0", "00", "0000000005", "01",
		// Surrounding and interior whitespace.
		" 5", "5 ", " 5 ", "\t5", "5\n", "1 2", "",
		// Separators the language accepts in literals but a value does not.
		"1_0", "1_000", "5_", "_5",
		// Non-ASCII digits (Arabic-Indic five, fullwidth five) and a
		// superscript: parsing must not go by "digit-ness" in Unicode.
		// Written as escapes — the repository's sources stay ASCII.
		"\u0665", "\uff15", "5\u00b2",
		// Past the 64-bit range, both directions, and absurdly long.
		"9223372036854775808", "18446744073709551616",
		"-9223372036854775809", "99999999999999999999999999",
		// Other bases and formats a permissive parser might take.
		"0x10", "0b101", "0o17", "1e3", "5.0", "5,0",
		// Not numbers at all, including a control byte and a long hostile
		// value the refusal must not echo whole.
		"twenty", "NaN", "Inf", "five\x00", "5\x1b[0m",
		strings.Repeat("9", 200),
	}
}

// configIntegerDomainInvariant drives one value through `config set` for
// both integer keys on a fresh instance and re-derives §6.2's domain from
// what the door left behind.
func configIntegerDomainInvariant(t *testing.T, value string) {
	t.Helper()

	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	env := &cli.Env{Stdout: &nopWriter{}, Stderr: &nopWriter{}}

	for _, key := range []string{"idle_days", "prime_cap"} {
		before, beforePresent := storedMeta(t, key)
		err := configSet(env, []string{key, value})
		stored, storedPresent := storedMeta(t, key)
		if !beforePresent || !storedPresent {
			t.Fatalf("the %s row must exist before and after config set; before=%v after=%v",
				key, beforePresent, storedPresent)
		}

		// The domain, re-derived: a value is canonical decimal exactly when
		// it survives a parse-and-re-render round trip and is at least 1.
		// strconv.FormatInt is the canonical spelling by definition, so the
		// comparison rejects every sign, every leading zero and every
		// separator without a second opinion about which those are.
		n, parseErr := strconv.ParseInt(value, 10, 64)
		canonical := parseErr == nil && n >= 1 && strconv.FormatInt(n, 10) == value

		switch {
		case canonical && err != nil:
			t.Fatalf("config set %s refused the canonical value %q: %v", key, value, err)
		case !canonical && err == nil:
			t.Fatalf("config set %s accepted the non-canonical value %q", key, value)
		}
		if err == nil {
			if stored != value {
				t.Fatalf("config set %s stored %q for %q; the value is stored verbatim",
					key, stored, value)
			}

			continue
		}
		if stored != before {
			t.Fatalf("config set %s refused %q yet left %q in the row; want %q unchanged",
				key, value, stored, before)
		}
		checkConfigRefusal(t, key, value, err)
	}
}

// checkConfigRefusal asserts the shape of the door's refusal: exit 1 with a
// code from the closed pair the value can trip, and a message that is
// bounded, valid UTF-8, and free of raw control bytes — a value reaches
// this door from an argv a script may have composed, so the diagnostic is a
// boundary of its own.
func checkConfigRefusal(t *testing.T, key, value string, err error) {
	t.Helper()

	var coded *cli.CodedError
	if !errors.As(err, &coded) {
		t.Fatalf("config set %s refused %q with a non-coded error: %v", key, value, err)
	}
	if coded.Status != refusal {
		t.Fatalf("config set %s refused %q with status %d; want %d",
			key, value, coded.Status, refusal)
	}
	// `invalid-utf8` joined the pair with the amendment
	// `invalid-utf8-is-refused-at-every-text-door`: validateText stands ahead
	// of the domain validator, so a value that is not valid UTF-8 never
	// reaches the question of whether it spells a canonical decimal.
	if coded.Code != "invalid" && coded.Code != codeControlChars && coded.Code != codeInvalidUTF8 {
		t.Fatalf("config set %s refused %q with code %q", key, value, coded.Code)
	}
	// The echo is bounded by `bounded`; the rest of the message is fixed
	// prose naming the domain.
	const maxMessage = 220
	if utf8.RuneCountInString(coded.Message) > maxMessage {
		t.Fatalf("config set %s echoed %d runes for %q; the message must be bounded",
			key, utf8.RuneCountInString(coded.Message), value)
	}
	for _, r := range coded.Message {
		if r < 0x20 || r == 0x7f {
			t.Fatalf("config set %s echoed a raw control character for %q: %q",
				key, value, coded.Message)
		}
	}
	if !utf8.ValidString(coded.Message) {
		t.Fatalf("config set %s produced an invalid-UTF-8 message for %q", key, value)
	}
}

// storedMeta reads back what the `meta` row holds for a key, and whether the
// ROW IS THERE AT ALL. The two are reported separately on purpose: the empty
// string is a value with a meaning of its own — `init`'s "no choice recorded"
// seed — so folding a missing row into "" would make a refusal that DELETED
// the row indistinguishable from one that left the seed alone, which is
// exactly what the `config set` refusal cases assert did not happen.
func storedMeta(t *testing.T, key string) (string, bool) {
	t.Helper()

	var value string
	var present bool
	err := Read(context.Background(), func(ctx context.Context, db *sql.DB) error {
		row := db.QueryRowContext(ctx, `SELECT value FROM meta WHERE key = ?`, key)
		switch scanErr := row.Scan(&value); {
		case errors.Is(scanErr, sql.ErrNoRows):
			return nil
		case scanErr != nil:
			return fmt.Errorf("read back %s: %w", key, scanErr)
		}
		present = true

		return nil
	})
	if err != nil {
		t.Fatalf("reading back the %s row: %v", key, err)
	}

	return value, present
}
