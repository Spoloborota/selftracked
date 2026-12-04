package verify

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/instance"
	"github.com/Spoloborota/selftracked/internal/rules"
	"github.com/Spoloborota/selftracked/internal/textrules"
)

// Verb returns the §6.2 `verify [--quiet] [--fast] [--install]` catalog
// entry. Its contract is a stub cross-reference to §7 (INV-272); the rules
// live here.
func Verb() cli.Verb {
	var quiet, fast, install bool
	return cli.Verb{
		Name: "verify",
		Subs: []cli.Sub{{
			Arity: 0,
			Usage: "verify [--quiet] [--fast] [--install] [--json]",
			Flags: func(fs *flag.FlagSet) {
				fs.BoolVar(&quiet, "quiet", false, "suppress the report; exit code only")
				fs.BoolVar(&fast, "fast", false, "pre-commit partition: pure-SQL rules + R15 only")
				fs.BoolVar(&install, "install", false, "install partition: R11, R18 and R19 only, no data rule")
			},
			Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
				return run(e, quiet, fast, install)
			},
			Help: cli.Help{
				Summary: "run the integrity rule battery over the tracker",
				Group:   cli.GroupRead,
				Writes:  cli.WritesNo,
				Notes: "  A red rule exits 1; advisory findings never change the exit. --fast and\n" +
					"  --install each pick one partition and cannot be combined.\n",
				Examples: []cli.Example{{Cmd: "strk verify"}, {Cmd: "strk verify --fast --quiet"}},
			},
		}},
	}
}

// run executes verify and maps its outcome to the §6.1 exit contract: a
// non-empty red set is a refusal (exit 1); advisory findings never change
// the exit; a missing tracker is a refusal; anything else is infrastructure.
//
// `--fast` and `--install` together is a VERB-BODY refusal at exit 1 carrying
// `usage` (§6.1): both flags are registered BoolVars that parse cleanly, and
// only the verb body knows they name two rule subsets where the run has one
// — the dispatcher cannot see it, so this is not an argv guard's exit 2.
func run(e *cli.Env, quiet, fast, install bool) error {
	if fast && install {
		return &cli.CodedError{
			Code: "usage",
			Message: "--fast and --install are two partitions and cannot be combined; " +
				"--fast is the pre-commit partition, --install the install partition — run one",
			Status: 1,
		}
	}
	rep, err := Run(context.Background(), instanceDir, partitionOf(fast, install))
	if err != nil {
		if nf, ok := errors.AsType[*notFoundError](err); ok {
			// The CLI invocation is by construction rooted at the working
			// directory (it passed the relative instanceDir above), so HERE
			// the §6.1 resolution walk applies: name the root it found
			// instead of advising init into a nested tracker.
			return &cli.CodedError{Code: "not-found", Message: instance.NotFoundMessage(nf.path), Status: 1}
		}
		return err
	}
	switch {
	case quiet:
		emitQuietAdvisory(e.Stderr, rep)
	case e.JSON:
		emitJSON(e.Stdout, rep)
	default:
		emitText(e.Stdout, rep)
	}
	if len(rep.Red) > 0 {
		return &cli.CodedError{
			Code:    "verify",
			Message: fmt.Sprintf("%d integrity violation(s)", len(rep.Red)),
			Status:  1,
		}
	}
	return nil
}

// emitQuietAdvisory is `--quiet`'s ONE concession (§7; amendment
// `r10-sees-the-window-it-was-meant-to-watch`). The pre-commit hook runs
// `verify --fast --quiet`, and advisory findings never touch the exit code
// — so without this line every advisory computed at the commit boundary is
// discarded, which made moving R10 into `--fast` inert.
//
// It prints exactly one line, to STDERR (stdout stays byte-empty under
// `--quiet`, which callers parse), naming the RULES and not their
// instances: a repository with dozens of advisory findings pays one line
// per commit, not dozens. It stays silent in the two cases where it would
// be noise or a duplicate: no advisory findings at all, and a red run —
// the red path already speaks, through the report and the exit code. The
// report body stays suppressed and the exit contract is untouched.
func emitQuietAdvisory(w io.Writer, rep Report) {
	if w == nil || len(rep.Red) > 0 || len(rep.Advisory) == 0 {
		return
	}
	_, _ = fmt.Fprintf(w, "verify: advisory %s (run 'strk verify' for detail)\n",
		strings.Join(advisoryRuleNames(rep.Advisory), ", "))
}

// advisoryRuleNames is the distinct rule names of vs in RULE-NUMBER order,
// not in the order the engine happened to run them: the fast partition
// emits R15 before R10, so first-seen order would print "R15, R10" and vary
// with an unrelated reordering of stage1. Names that are not `R<n>` sort
// after the numbered ones, lexically — no advisory rule has that shape
// today, and a silent mis-sort is a worse answer than a defined one.
func advisoryRuleNames(vs []rules.Violation) []string {
	seen := make(map[string]bool, len(vs))
	names := make([]string, 0, len(vs))
	for _, v := range vs {
		if !seen[v.Rule] {
			seen[v.Rule] = true
			names = append(names, v.Rule)
		}
	}
	slices.SortFunc(names, func(a, b string) int {
		na, oka := ruleNumber(a)
		nb, okb := ruleNumber(b)
		switch {
		case oka && okb:
			if c := cmp.Compare(na, nb); c != 0 {
				return c
			}
		case oka != okb:
			if oka {
				return -1
			}
			return 1
		}
		return strings.Compare(a, b)
	})
	return names
}

// ruleNumber parses the `R<n>` rule-name shape, reporting whether it held.
func ruleNumber(name string) (int, bool) {
	rest, ok := strings.CutPrefix(name, "R")
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(rest)
	if err != nil {
		return 0, false
	}
	return n, true
}

// partitionOf maps the two selector flags to the partition. The impossible
// combination is refused above, so the three-valued result is total.
func partitionOf(fast, install bool) Partition {
	switch {
	case install:
		return Install
	case fast:
		return Fast
	}
	return Full
}

func emitText(w io.Writer, rep Report) {
	// The --install partition prints a line per `adopt.*` key first — what it
	// FOUND, not only what failed — then R11's own per-hook lines, R11 being
	// per-hook rather than per-key. The R18/R19 findings are already in these
	// lines, so the red/advisory walk below skips them rather than saying the
	// same thing twice.
	for _, v := range rep.Install {
		_, _ = fmt.Fprintf(w, "%s %s: %s\n", v.Verdict, v.Key, textrules.EscapeInvisible(v.Detail))
	}
	for _, v := range rep.Red {
		if perKeyRule(v.Rule) && len(rep.Install) > 0 {
			continue
		}
		_, _ = fmt.Fprintf(w, "FAIL %s: %s\n", v.Rule, textrules.EscapeInvisible(v.Message))
	}
	for _, v := range rep.Advisory {
		_, _ = fmt.Fprintf(w, "warn %s: %s\n", v.Rule, textrules.EscapeInvisible(v.Message))
	}
	_, _ = fmt.Fprintf(w, "verify %s: %d violation(s), %d advisory\n",
		rep.Partition, len(rep.Red), len(rep.Advisory))
}

// perKeyRule reports whether a finding is already carried by the per-key
// install report.
func perKeyRule(rule string) bool {
	return rule == ruleR18 || rule == ruleR19
}

// jsonFinding is verify's stable machine shape — rules.Violation has no
// json tags, and a severity field the caller can filter on is worth the
// small translation.
type jsonFinding struct {
	Rule     string `json:"rule"`
	Message  string `json:"message"`
	Severity string `json:"severity"`
}

// jsonOK is one non-failing install finding: the partition reports what it
// found, so a key that passed or has no predicate is data too. It carries an
// `element` rather than a message because its subject is always one key.
type jsonOK struct {
	Rule    string `json:"rule"`
	Element string `json:"element"`
	Detail  string `json:"detail"`
}

func emitJSON(w io.Writer, rep Report) {
	out := struct {
		Fast     bool          `json:"fast"`
		Install  bool          `json:"install"`
		Red      []jsonFinding `json:"red"`
		Advisory []jsonFinding `json:"advisory"`
		OK       []jsonOK      `json:"ok"`
	}{
		Fast:     rep.Partition == Fast,
		Install:  rep.Partition == Install,
		Red:      findings(rep.Red, "red"),
		Advisory: findings(rep.Advisory, "advisory"),
		OK:       okFindings(rep.Install),
	}
	b, err := json.Marshal(out)
	if err != nil {
		// Unreachable for this closed struct; the exit code still speaks.
		return
	}
	_, _ = fmt.Fprintf(w, "%s\n", b)
}

// okFindings is the install report's non-failing half, empty as [] rather
// than null so a caller can index it without a nil check.
func okFindings(vs []InstallVerdict) []jsonOK {
	out := make([]jsonOK, 0, len(vs))
	for _, v := range vs {
		if v.Failed() {
			continue
		}
		out = append(out, jsonOK{Rule: v.Rule, Element: v.Key, Detail: v.Verdict + ": " + v.Detail})
	}
	return out
}

func findings(vs []rules.Violation, severity string) []jsonFinding {
	out := make([]jsonFinding, 0, len(vs))
	for _, v := range vs {
		out = append(out, jsonFinding{Rule: v.Rule, Message: v.Message, Severity: severity})
	}
	return out
}
