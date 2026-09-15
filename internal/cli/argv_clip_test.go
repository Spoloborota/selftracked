package cli_test

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
)

// argvBound is the landed 40 §11.1 keeps as the argv tier, spelled here
// independently of the dispatcher's own constant: a test that read the bound
// from the code under test would pass against any bound at all, including
// none.
const argvBound = 40

// clipMark is the trailing marker a clipped value carries (§5.9's `detail`
// convention), likewise spelled rather than imported.
const clipMark = "…"

// longestFiller counts the longest run of the filler rune, computed without
// calling the clip under test.
func longestFiller(s string, filler rune) int {
	best, cur := 0, 0
	for _, r := range s {
		if r == filler {
			cur++
			if cur > best {
				best = cur
			}
			continue
		}
		cur = 0
	}
	return best
}

// TestDispatcherClipsEveryArgvEcho covers the four sites the dispatcher
// quotes a caller's token back from. They were the echo half's residue: a
// refusal that repeats an unbounded argument pours the caller's own flood
// into the diagnostic another agent reads, and the dispatcher runs before any
// verb, so no verb-level bound stands in front of it.
func TestDispatcherClipsEveryArgvEcho(t *testing.T) {
	flood := strings.Repeat("q", 200_000)
	for name, args := range map[string][]string{
		"an unknown verb":                {flood},
		"an unknown subverb":             {"duo", flood},
		"an unexpected trailing token":   {"duo", "list", flood},
		"a token that cannot be a first": {"probe", "-" + flood},
	} {
		t.Run(name, func(t *testing.T) {
			msg := wantUsage(t, args...)
			if run := longestFiller(msg, 'q'); run > argvBound {
				t.Fatalf("the refusal echoed %d filler runes, past the argv bound %d", run, argvBound)
			}
			if !utf8.ValidString(msg) {
				t.Fatal("the clip cut a rune in half")
			}
			// The hint is built from registered names only, so the flood
			// cannot reach it at all, clipped or not.
			_, _, errb := runCLI(t, args...)
			var doc errorDoc
			if err := json.Unmarshal([]byte(errb), &doc); err != nil {
				t.Fatalf("stderr %q is not the JSON error object: %v", errb, err)
			}
			if doc.Error.Hint == nil || *doc.Error.Hint == "" || strings.Contains(*doc.Error.Hint, "qq") {
				t.Fatalf("the refusal must carry a hint that echoes no argv token: %q", errb)
			}
		})
	}
}

// TestDispatcherMarksTheCutAndLeavesShortTokensWhole: a clipped token is
// visibly clipped, and a token inside the bound is echoed byte-identical —
// the argv tier has the same invariant §11.1 puts on the identifier one.
func TestDispatcherMarksTheCutAndLeavesShortTokensWhole(t *testing.T) {
	long := strings.Repeat("q", argvBound+1)
	if msg := wantUsage(t, long); !strings.Contains(msg, strings.Repeat("q", argvBound)+clipMark) {
		t.Fatalf("a cut token must carry the marker: %q", msg)
	}
	exact := strings.Repeat("q", argvBound)
	msg := wantUsage(t, exact)
	if !strings.Contains(msg, exact) || strings.Contains(msg, clipMark) {
		t.Fatalf("a token at exactly the bound must be echoed whole: %q", msg)
	}
}

// TestDispatcherClipsOnARuneBoundary: every filler rune here is THREE bytes,
// so a byte-wise slice at the bound would land inside one and put a lone lead
// byte into the error document (the defect rune_boundary_test.go records for
// the sibling bound).
func TestDispatcherClipsOnARuneBoundary(t *testing.T) {
	msg := wantUsage(t, strings.Repeat("★", argvBound+5))
	if !utf8.ValidString(msg) {
		t.Fatal("the clip cut a rune in half")
	}
	if run := longestFiller(msg, '★'); run != argvBound {
		t.Fatalf("the clip kept %d runes, want %d", run, argvBound)
	}
}
