package configdomain_test

// The shared home's own unit checks. The two doors that import it —
// `config set` (§6.2) and §8.5 step 4 (c) — each have their own suites; what
// this file pins is the predicate itself, at the boundaries the two doors
// disagreed on before task #131 put them on one definition.

import (
	"strconv"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/configdomain"
)

// TestCanonicalPositiveInt pins §6.2's integer spelling. The expectation is
// re-derived per case from strconv's own round trip rather than restated as
// a boolean column: a table of hand-written verdicts would be the predicate
// copied a third time.
func TestCanonicalPositiveInt(t *testing.T) {
	t.Parallel()

	for _, value := range []string{
		"1", "5", "14", "9223372036854775807",
		"+5", "-1", "0", "007", "00", "01", "",
		" 5", "5 ", "1_0", "1e3", "0x10", "5.0", "twenty",
		"9223372036854775808", strings.Repeat("9", 40),
		// Non-ASCII digits, written as escapes: the sources stay ASCII.
		"\u0665", "\uff15",
	} {
		t.Run(strconv.Quote(value), func(t *testing.T) {
			t.Parallel()
			n, err := strconv.ParseInt(value, 10, 64)
			want := err == nil && n >= 1 && strconv.FormatInt(n, 10) == value
			if got := configdomain.CanonicalPositiveInt(value); got != want {
				t.Fatalf("CanonicalPositiveInt(%q) = %v, want %v", value, got, want)
			}
		})
	}
}

// TestParseableGlobs pins the glob domain, the sanctioned opt-out included:
// an empty or whitespace-only value has no elements and is therefore in
// domain — §6.2 states that emptiness as a choice, not as an accident.
func TestParseableGlobs(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		value string
		want  bool
	}{
		{"internal/** cmd/**", true},
		{"", true},
		{"   ", true},
		{"docs/*.md", true},
		{"cmd/[", false},
		{"internal/** cmd/[", false},
		{"[", false},
	} {
		t.Run(strconv.Quote(tc.value), func(t *testing.T) {
			t.Parallel()
			if got := configdomain.ParseableGlobs(tc.value); got != tc.want {
				t.Fatalf("ParseableGlobs(%q) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}

// TestFirstUnparseableGlobNamesTheElement is why the reporting form exists:
// a door with a message to write names the element that failed, not the
// whole list the operator typed.
func TestFirstUnparseableGlobNamesTheElement(t *testing.T) {
	t.Parallel()

	got, bad := configdomain.FirstUnparseableGlob("internal/** cmd/[ docs/[")
	if !bad {
		t.Fatal("the list was reported as parseable")
	}
	if got != "cmd/[" {
		t.Fatalf("FirstUnparseableGlob named %q; want the first failing element", got)
	}
	if _, bad := configdomain.FirstUnparseableGlob("internal/** cmd/**"); bad {
		t.Fatal("a parseable list reported an element")
	}
}

// TestValidBranchName pins the lexical branch-name rules `tracker_branch`
// is judged by (amendment `schema-version-4`), one case per rule.
func TestValidBranchName(t *testing.T) {
	t.Parallel()
	for v, want := range map[string]bool{
		"": true, "main": true, "feature/x-1": true, "release-0.1": true, "a.b": true,
		"two words": false, "tab\tname": false, "del\x7f": false,
		"a~1": false, "a^": false, "a:b": false, "a?": false, "a*": false, "a[b": false, `a\b`: false,
		"a..b": false, "a@{b": false, "a//b": false, "a/.b": false,
		"-lead": false, "/lead": false, ".lead": false,
		"trail/": false, "trail.": false, "x.lock": false, "@": false,
		"HEAD": false, "a.lock/b": false, "a/.b/c": false, "HEADS": true, "a/b.locks": true,
	} {
		if got := configdomain.ValidBranchName(v); got != want {
			t.Errorf("ValidBranchName(%q) = %v, want %v", v, got, want)
		}
	}
}
