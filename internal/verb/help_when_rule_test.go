package verb

import (
	"fmt"
	"strings"
	"testing"
)

// TC-HELP-13: the pages of the two doors a link is made through say WHEN to
// use them (amendment `the-contract-says-when-a-link-is-made`): `rel add`
// names `depends` as ordering and the prose it replaces, `set-status` names
// DUPLICATE as the answer to a restated task and the note it replaces; `rel
// add` reads depends as "blocked by" for a parent and its sub-tasks, and
// `park` names a wait on another task as a depends edge (amendment
// `a-parent-depends-on-its-sub-tasks`). The
// signature line stays the §6.2 signature — the rule is page prose — and no
// example on the `set-status` page writes the note the rule names.
func TestHelpPagesStateTheWhenRule(t *testing.T) {
	for _, c := range []struct {
		argv      []string
		signature string
		fragments []string
	}{
		{
			[]string{"help", "rel", "add"},
			"rel add <id> <depends|relates|supersedes> <id> [--note N] [--json]",
			[]string{
				"depends is ordering: the first id stays off ready until the second is finished",
				`never as "after #14" prose in a note`,
				`depends reads as "blocked by": a parent task depends on each of its sub-tasks`,
			},
		},
		{
			[]string{"help", "park"},
			"park <id> --why TEXT [--json]",
			[]string{
				"A wait on another task is a depends edge (strk rel add), not a park",
			},
		},
		{
			[]string{"help", setStatusVerb().Name},
			"set-status <id> <STATUS> [--note N] [--dup-of <id>] [--json]",
			[]string{
				"A task that restates an older open task is DUPLICATE --dup-of <older>",
				`never a note reading "same as #14"`,
			},
		},
	} {
		page := fmt.Sprint(runVerbEnv(t, c.argv...).Stdout)
		flat := strings.Join(strings.Fields(page), " ")
		for _, want := range c.fragments {
			if !strings.Contains(flat, want) {
				t.Errorf("%v: the page does not say %q:\n%s", c.argv, want, page)
			}
		}
		// The line right under `usage:` is the signature, compared whole: a
		// clause moved into the Usage string would lengthen it.
		lines := strings.Split(page, "\n")
		var examples []string
		signature := ""
		for i, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed == "usage:" && i+1 < len(lines) {
				signature = strings.TrimSpace(lines[i+1])
			}
			if strings.HasPrefix(trimmed, "$ strk ") {
				examples = append(examples, trimmed)
			}
		}
		if signature != "strk "+c.signature {
			t.Errorf("%v: the signature line must stay the §6.2 signature %q; got %q", c.argv, c.signature, signature)
		}
		if len(examples) == 0 {
			t.Errorf("%v: the page prints no example line", c.argv)
		}
		for _, ex := range examples {
			if strings.Contains(ex, "same as #") || strings.Contains(ex, "after #") {
				t.Errorf("%v: an example writes the prose the rule names: %s", c.argv, ex)
			}
		}
	}
}
