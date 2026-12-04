package verb

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/pathroot"
	"github.com/Spoloborota/selftracked/internal/textrules"
)

// staleName is the verb and its refusal code — one token, so `prime`'s
// `json:"stale"` tags do not tip goconst over its threshold on a coincidence.
const staleName = "stale"

// StaleVerb returns §6.2's `stale`: git-changed files intersected with
// resolved non-ephemeral artifact links of non-terminal work, ordered
// path ASC — deterministic, so hooks and humans see one list.
func StaleVerb() cli.Verb {
	var since string
	var quiet bool
	return cli.Verb{Name: staleName, Subs: []cli.Sub{{
		Arity: 0,
		Usage: "stale [--since REF] [--quiet] [--json]",
		Flags: func(fs *flag.FlagSet) {
			fs.StringVar(&since, "since", "", "diff against this git ref (default: uncommitted changes)")
			fs.BoolVar(&quiet, "quiet", false, "print nothing; exit 1 when anything is stale")
		},
		Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
			return staleRun(e, since, quiet)
		},
		Help: helpStale,
	}}}
}

func staleRun(e *cli.Env, since string, quiet bool) error {
	ctx := context.Background()
	changed, err := gitChanged(ctx, since)
	if err != nil {
		return err
	}
	var stale []string
	err = Read(ctx, func(ctx context.Context, db *sql.DB) error {
		linked, err := activeArtifactPaths(ctx, db)
		if err != nil {
			return err
		}
		for p := range changed {
			if linked[p] {
				stale = append(stale, p)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	sort.Strings(stale) // path ASC, deterministically (§6.2)
	if quiet {
		// `--quiet` beats `--json`, as it already does on `verify`: the flag
		// exists so a hook can read the EXIT CODE off a byte-empty stdout,
		// and a document there would break the callers that parse the
		// emptiness (§6.2's `--quiet` row).
		if len(stale) > 0 {
			return &cli.CodedError{Code: staleName, Message: fmt.Sprintf("%d stale artifact(s)", len(stale)), Status: refusal}
		}
		return nil
	}
	return reportStale(e, stale)
}

// reportStale writes the list: one path per line, or the one document with
// the list and its size (§6.1, task #108). The empty slice is never nil, so
// a caller filtering on length needs no null case.
func reportStale(e *cli.Env, stale []string) error {
	e.Rows = len(stale)
	if e.JSON {
		if stale == nil {
			stale = []string{}
		}

		return printJSON(e, map[string]any{staleName: stale, "count": len(stale)})
	}
	for _, p := range stale {
		_, _ = fmt.Fprintln(e.Stdout, textrules.EscapeInvisible(p))
	}

	return nil
}

// gitChanged is the set of repo-relative paths git reports changed. The names
// are read NUL-delimited (`-z`): in its line output git quotes and
// octal-escapes a name that is not plain ASCII or holds a double quote, and
// the quoted form never equals the stored path it is compared with.
func gitChanged(ctx context.Context, since string) (map[string]bool, error) {
	args := []string{"diff", "--name-only", "-z"}
	if strings.HasPrefix(since, "-") {
		// A leading-dash --since would reach git diff as an option rather
		// than a revision (`--output=PATH` writes a file). No revision has
		// this shape: git refuses a branch or tag starting with '-'.
		return nil, cli.Usage("--since %q is not a revision", bounded(since)).WithHint("strk help stale")
	}
	if since != "" {
		args = append(args, since)
	} else {
		args = append(args, "HEAD")
	}
	out, err := exec.CommandContext(ctx, "git", args...).Output()
	if err != nil {
		return nil, gitFailure(args, err)
	}
	changed := map[string]bool{}
	for name := range strings.SplitSeq(string(out), "\x00") {
		if name != "" {
			changed[filepath.ToSlash(name)] = true
		}
	}
	return changed, nil
}

// gitFailure classes a failed git subprocess by §6.1 (amendment
// `external-tool-failure-names-its-class`, task #111).
//
// An *exec.ExitError means git RAN and rejected what it was handed — an
// unborn HEAD, a revision the caller named that does not exist. That is a
// request understood and correctly denied, so it is a refusal at exit 1 and
// git's own stderr rides in the message.
//
// Anything else means the subprocess never ran at all: git is absent from
// PATH, or is not executable. Nothing was denied and the verb produced no
// answer, so it is the environment/infrastructure class at exit 2 — the
// exit mapper's own rule that an unexplained failure must not masquerade as
// a clean refusal (internal/cli/exitmap.go). Every error here used to leave
// through the refusal constructor, which made the exit-2 tier unreachable
// from this path even though the leading-dash guard above already uses it.
func gitFailure(args []string, err error) error {
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return &cli.CodedError{
			Code:    codeGit,
			Message: fmt.Sprintf("git %s could not be run: %v", strings.Join(args, " "), err),
			Status:  infra,
		}
	}
	detail := strings.TrimSpace(string(exitErr.Stderr))
	if detail != "" {
		detail = ": " + detail
	}

	return refuse(codeGit, "git %s failed%s", strings.Join(args, " "), detail)
}

// activeArtifactPaths resolves every non-ephemeral, non-archived artifact
// linked to non-terminal work to its repo-relative path — a task not DONE,
// WONT-DO or DUPLICATE, an epic not CLOSED or DISSOLVED, a story not DONE or
// DISSOLVED (§6.2's `stale` row; amendment
// `a-story-link-is-read-where-its-siblings-are`).
//
// The join happens in Go, through `rootedAtRepo` — the one base every
// consumer of `path_dictionary.root` shares (§5.2, §7 R2) — rather than as
// `pd.root || '/' || a.relpath` in SQL, which gave the column a resolution
// semantics of its own (task #145). And a root outside §5.2's bound is
// SKIPPED rather than resolved, which is R2's and R3's stance on such a row
// (amendment `path-roots-are-bounded-to-the-repository`): the three writing
// doors refuse one, so a row that holds it arrived by raw SQL or as a legacy
// artifact, and `verify` is its single account — `stale` has no report
// channel and must not turn an integrity finding into a silent answer. The
// concatenation made both halves of that wrong: an absolute root produced a
// path git's repo-relative output can never match, and the bare `.` root
// produced one matching every changed file under the repository.
func activeArtifactPaths(ctx context.Context, db *sql.DB) (map[string]bool, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT DISTINCT pd.root, a.relpath
		FROM artifacts a
		JOIN path_dictionary pd ON pd.class = a.class AND pd.scope = a.scope
		WHERE pd.ephemeral = 0 AND a.archived = 0 AND (
			EXISTS (SELECT 1 FROM task_artifacts ta JOIN tasks t ON t.id = ta.task
			        WHERE ta.artifact = a.id AND t.status NOT IN ('DONE','WONT-DO','DUPLICATE'))
			OR EXISTS (SELECT 1 FROM epic_artifacts ea JOIN epics ep ON ep.slug = ea.epic
			        WHERE ea.artifact = a.id AND ep.status NOT IN ('CLOSED','DISSOLVED'))
			OR EXISTS (SELECT 1 FROM story_artifacts sa JOIN stories s ON s.epic = sa.epic AND s.id = sa.story
			        WHERE sa.artifact = a.id AND s.status NOT IN ('DONE','DISSOLVED')))`)
	if err != nil {
		return nil, fmt.Errorf("stale: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]bool{}
	for rows.Next() {
		var root, relpath string
		if err := rows.Scan(&root, &relpath); err != nil {
			return nil, fmt.Errorf("stale: %w", err)
		}
		if pathroot.Bound(root) != nil {
			continue
		}
		out[filepath.ToSlash(filepath.Join(rootedAtRepo(root), relpath))] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("stale: %w", err)
	}
	return out, nil
}
