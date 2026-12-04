package verify

import (
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/rules"
)

// escControl is a member of §8.1's gate set: refused at every write door, so
// a pulled dump is the only route that brings one into a finding's text.
const escControl = "\x1b"

// TestEmitTextEscapesTheFindings is §11.1's text-mode escape on the three line
// families `verify` prints: the per-key install line, the red line and the
// advisory line. Each carries stored text, a configuration value or the
// message of a rule that quotes a row, so each must show the control byte as
// its escape and never hand it to the terminal. The install key and the red
// rule are chosen so that neither line is skipped.
func TestEmitTextEscapesTheFindings(t *testing.T) {
	rep := Report{
		Install:  []InstallVerdict{{Key: "adopt.gitignore", Verdict: "ok", Detail: "found " + escControl + " here"}},
		Red:      []rules.Violation{{Rule: "R1", Message: "red " + escControl + " finding"}},
		Advisory: []rules.Violation{{Rule: "R10", Message: "advisory " + escControl + " finding"}},
	}
	var out strings.Builder
	emitText(&out, rep)
	got := out.String()

	for _, want := range []string{
		`ok adopt.gitignore: found \u{1B} here`,
		`FAIL R1: red \u{1B} finding`,
		`warn R10: advisory \u{1B} finding`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("want %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, escControl) {
		t.Errorf("the report still carries the control byte raw: %q", got)
	}
}
