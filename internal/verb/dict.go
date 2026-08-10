package verb

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/configdomain"
	"github.com/Spoloborota/selftracked/internal/pathroot"
)

const (
	evPaths = "paths"
	// dirMode: group-traversable directories, matching the repo's temp
	// conventions.
	dirMode = 0o750
	// pairArity: two positionals (a token and its value).
	pairArity = 2
	// classScopeArg names the leading positional of `paths set`/`paths
	// move` in a refusal, the way the usage line spells it.
	classScopeArg = "CLASS[@SCOPE]"
)

// DictVerbs returns the S5b dictionary verbs: paths and config.
func DictVerbs() []cli.Verb {
	return []cli.Verb{pathsVerb(), configVerb()}
}

// classScope parses the CLASS[@SCOPE] token paths verbs take. This is not
// a §4 reference (no relpath); the token names a dictionary row.
//
// §8.1's control-character gate runs FIRST, ahead of the shape test and with
// its own code, for `boundRoot`'s reasons (task #105): a token carrying a
// control byte is named as that rather than as a malformed CLASS[@SCOPE],
// and the shape refusal never echoes the bytes. Both writing verbs store
// this token in `path_dictionary.class`/`.scope` and in the events entity,
// where a newline splits the dump row — `load --force` then refuses the
// tracked dump (exit 2) and R1 stays red, because that table carries a
// no-delete trigger and no verb rewrites a class or a scope. `import` gates
// the same two columns already (import_insert.go's `validateText`), so the
// gate here is what makes the producers of one column agree on one byte.
func classScope(tok string) (string, string, error) {
	if err := validateText(classScopeArg, tok); err != nil {
		return "", "", err
	}
	class, scope, _ := strings.Cut(tok, "@")
	if class == "" || strings.Contains(class, ":") {
		return "", "", refuse("usage", "%q is not CLASS[@SCOPE]", tok)
	}
	return class, scope, nil
}

// dictToken renders a dictionary row's own CLASS[@SCOPE] token, the
// spelling `classScope` parsed the caller's positional into. §5.9 exempts
// `paths` events from R8 because their entity is the affected token
// verbatim; appending the root made two mutations of one row two
// different entities — and `paths set docs@ …` a third — so no lookup by
// the row's own token retrieved its history (task #106).
func dictToken(class, scope string) string {
	if scope == "" {
		return class
	}
	return class + "@" + scope
}

func pathsVerb() cli.Verb {
	var ephemeral, withFiles bool
	var note string
	return cli.Verb{Name: "paths", Subs: []cli.Sub{
		{
			Name: "ls", Arity: 0, Usage: "paths ls [--json]",
			Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
				return pathsLS(e)
			},
		},
		{
			Name: "set", Arity: pairArity,
			Usage: "paths set CLASS[@SCOPE] ROOT [--ephemeral] [--note N] [--json]",
			Flags: func(fs *flag.FlagSet) {
				fs.BoolVar(&ephemeral, "ephemeral", false, "existence-exempt class")
				fs.StringVar(&note, "note", "", "what this root holds")
			},
			Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
				return pathsSet(e, pos, ephemeral, note)
			},
		},
		{
			Name: "move", Arity: pairArity,
			Usage: "paths move CLASS[@SCOPE] NEWROOT [--with-files] [--json]",
			Flags: func(fs *flag.FlagSet) {
				fs.BoolVar(&withFiles, "with-files", false, "move the directory too (git mv when possible)")
			},
			Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
				return pathsMove(e, pos, withFiles)
			},
		},
	}}
}

func pathsLS(e *cli.Env) error {
	return Read(context.Background(), func(ctx context.Context, db *sql.DB) error {
		rows, err := db.QueryContext(ctx,
			`SELECT class, scope, root, ephemeral, note FROM path_dictionary ORDER BY class, scope`)
		if err != nil {
			return fmt.Errorf("paths ls: %w", err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var class, scope, root, note string
			var eph int64
			if err := rows.Scan(&class, &scope, &root, &eph, &note); err != nil {
				return fmt.Errorf("paths ls: %w", err)
			}
			marker := ""
			if eph == 1 {
				marker = " (ephemeral)"
			}
			name := class
			if scope != "" {
				name = class + "@" + scope
			}
			_, _ = fmt.Fprintf(e.Stdout, "%s -> %s%s %s\n", name, root, marker, note)
		}
		return rows.Err()
	})
}

// boundRoot is the one validation every door that writes
// `path_dictionary.root` runs: §5.2's control-character gate plus the
// repo-relative bound the amendment `path-roots-are-bounded-to-the-repository`
// added — absolute, `..`-escaping and bare-`.` roots are refused (exit 1) —
// and it returns the cleaned, forward-slash form to store.
//
// The control-character gate runs FIRST and keeps its own code: a root
// carrying a control byte must be named as that, not as a bound violation,
// and the refusal must not echo the bytes. The bound refusals do echo the
// root — bounded, because `import` reaches this function with a
// corpus-supplied value.
//
// A leading-dash root never arrives here: the dispatcher refuses a `-token`
// as a positional before the verb runs (§3.2 (a)), so this function neither
// tests for it nor names it.
func boundRoot(raw string) (string, error) {
	if err := validateText("ROOT", raw); err != nil {
		return "", err
	}
	root, err := pathroot.Check(raw)
	if err != nil {
		return "", refuse("containment", "ROOT %s %s", pathroot.Quote(raw), err)
	}

	return root, nil
}

func pathsSet(e *cli.Env, pos []string, ephemeral bool, note string) error {
	class, scope, err := classScope(pos[0])
	if err != nil {
		return err
	}
	root, err := boundRoot(pos[1])
	if err != nil {
		return err
	}
	if err := validateText("--note", note); err != nil {
		return err
	}
	var warned string
	err = Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		ctx := context.Background()
		// Same-class overlapping roots are an ownership ambiguity — warned,
		// not refused (§5.2). Cross-class nesting is normal and silent.
		w, err := overlapWarning(ctx, tx, class, scope, root)
		if err != nil {
			return nil, err
		}
		warned = w
		eph := int64(0)
		if ephemeral {
			eph = 1
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO path_dictionary (class, scope, root, ephemeral, note) VALUES (?, ?, ?, ?, ?)
			ON CONFLICT (class, scope) DO UPDATE SET root = excluded.root,
				ephemeral = excluded.ephemeral, note = excluded.note`,
			class, scope, root, eph, note); err != nil {
			return nil, err //nolint:wrapcheck // constraint codes ride to the mapper
		}
		return []Event{{
			Entity: dictToken(class, scope), Event: evPaths,
			Detail: "set " + pos[0] + " -> " + root,
		}}, nil
	})
	if err != nil {
		return err
	}
	if warned != "" {
		_, _ = fmt.Fprintln(e.Stderr, warned)
	}
	_, _ = fmt.Fprintf(e.Stdout, "%s -> %s\n", pos[0], root)
	return nil
}

func overlapWarning(ctx context.Context, tx *sql.Tx, class, scope, root string) (string, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT scope, root FROM path_dictionary WHERE class = ? AND scope <> ?`, class, scope)
	if err != nil {
		return "", fmt.Errorf("overlap check: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var otherScope, otherRoot string
		if err := rows.Scan(&otherScope, &otherRoot); err != nil {
			return "", fmt.Errorf("overlap check: %w", err)
		}
		if root == otherRoot || strings.HasPrefix(root+"/", otherRoot+"/") ||
			strings.HasPrefix(otherRoot+"/", root+"/") {
			return fmt.Sprintf("warning: %s@%s root %q overlaps scope %q root %q (ownership ambiguity)",
				class, scope, root, otherScope, otherRoot), nil
		}
	}
	if err := rows.Err(); err != nil {
		return "", fmt.Errorf("overlap check: %w", err)
	}
	return "", nil
}

func pathsMove(e *cli.Env, pos []string, withFiles bool) error {
	class, scope, err := classScope(pos[0])
	if err != nil {
		return err
	}
	newRoot, err := boundRoot(pos[1])
	if err != nil {
		return err
	}
	var oldRoot string
	err = Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		ctx := context.Background()
		err := tx.QueryRowContext(ctx,
			`SELECT root FROM path_dictionary WHERE class = ? AND scope = ?`, class, scope).Scan(&oldRoot)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, refuse("not-found", "no registered root for %s", pos[0])
		}
		if err != nil {
			return nil, fmt.Errorf("paths move: %w", err)
		}
		// Moving a directory is a one-row update (§1 principle 7): every
		// class[@scope]:relpath reference resolves through this row.
		if _, err := tx.ExecContext(ctx,
			`UPDATE path_dictionary SET root = ? WHERE class = ? AND scope = ?`,
			newRoot, class, scope); err != nil {
			return nil, err //nolint:wrapcheck // constraint codes ride to the mapper
		}
		if withFiles {
			if err := moveFiles(ctx, oldRoot, newRoot); err != nil {
				return nil, err
			}
		}
		return []Event{{
			Entity: dictToken(class, scope), Event: evPaths,
			Detail: "move " + oldRoot + " -> " + newRoot,
		}}, nil
	})
	if err != nil {
		return err
	}
	if !withFiles {
		_, _ = fmt.Fprintf(e.Stderr,
			"note: files stayed at %s; re-run with --with-files or move them yourself\n", oldRoot)
	}
	_, _ = fmt.Fprintf(e.Stdout, "%s: %s -> %s\n", pos[0], oldRoot, newRoot)
	return nil
}

// moveFiles moves the root directory: `git mv` inside a git repo (rename
// AND stage — no red window), plain rename otherwise (§6.2).
func moveFiles(ctx context.Context, oldRoot, newRoot string) error {
	if _, err := os.Stat(oldRoot); err != nil {
		return refuse("not-found", "root directory %q does not exist to move", oldRoot)
	}
	// A root move is a rename, never a merge: git mv into an existing
	// directory NESTS the old root inside it while the dictionary points
	// at the parent — every artifact resolution dangles with exit 0
	// (found and reproduced by the S5b close review).
	if _, err := os.Stat(newRoot); err == nil {
		return refuse("exists", "%q already exists; a root move needs a fresh destination", newRoot)
	}
	if err := os.MkdirAll(filepath.Dir(newRoot), dirMode); err != nil {
		return fmt.Errorf("paths move: %w", err)
	}
	if inGitRepo(ctx) {
		// The roots come from the path dictionary, not user-typed shell text.
		// `--` ends option parsing: the roots come from the path dictionary,
		// which a loaded dump supplies, so a leading-dash root must reach git
		// as a path and never as a flag.
		out, err := exec.CommandContext(ctx, "git", "mv", "--", oldRoot, newRoot).CombinedOutput() //nolint:gosec
		if err != nil {
			return refuse("git", "git mv failed: %s", strings.TrimSpace(string(out)))
		}
		return nil
	}
	if err := os.Rename(oldRoot, newRoot); err != nil {
		return fmt.Errorf("paths move: %w", err)
	}
	return nil
}

func inGitRepo(ctx context.Context) bool {
	err := exec.CommandContext(ctx, "git", "rev-parse", "--is-inside-work-tree").Run()
	return err == nil
}

// configVerb: the sanctioned editor for the closed schema-v1 key list.
func configVerb() cli.Verb {
	return cli.Verb{Name: "config", Subs: []cli.Sub{
		{
			Name: "ls", Arity: 0, Usage: "config ls [--json]",
			Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
				return configLS(e)
			},
		},
		{
			Name: "set", Arity: pairArity,
			Usage: "config set <production_globs|idle_days|prime_cap> VALUE [--json]",
			Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
				return configSet(e, pos)
			},
		},
	}}
}

// configKeys is the closed schema-v1 list; new keys arrive only with
// schema versions (§6.2). System meta keys are NOT here by design.
var configKeys = map[string]func(string) error{
	"idle_days": canonicalPositiveInt,
	"prime_cap": canonicalPositiveInt,
	// production_globs is a WHITESPACE-SEPARATED glob list (the §5.1 seed
	// format); a glob containing a space is unrepresentable — a stated
	// limitation of the value grammar, not an escaping bug.
	"production_globs": parseableGlobs,
}

// canonicalPositiveInt is §6.2's stated spelling for `idle_days` and
// `prime_cap`: canonical decimal, so a sign or a leading zero is refused
// even though it would parse (task #131, amendment
// `config-validation-names-its-value-domain`). The predicate is
// internal/configdomain's — the same one §8.5's load door applies — so a
// value this verb writes is a value that door admits, and the stored
// spelling stays R10's "no verb wrote this" tamper signature.
func canonicalPositiveInt(v string) error {
	if !configdomain.CanonicalPositiveInt(v) {
		return refuse("invalid", "%q is not %s", bounded(v), configdomain.CanonicalDecimal)
	}
	return nil
}

// parseableGlobs names the element that failed, which the verdict alone
// could not.
func parseableGlobs(v string) error {
	if g, bad := configdomain.FirstUnparseableGlob(v); bad {
		return refuse("invalid", "unparseable glob %q", bounded(g))
	}
	return nil
}

func configLS(e *cli.Env) error {
	return Read(context.Background(), func(ctx context.Context, db *sql.DB) error {
		rows, err := db.QueryContext(ctx, `
			SELECT key, value FROM meta
			WHERE key IN ('production_globs', 'idle_days', 'prime_cap') ORDER BY key`)
		if err != nil {
			return fmt.Errorf("config ls: %w", err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var k, v string
			if err := rows.Scan(&k, &v); err != nil {
				return fmt.Errorf("config ls: %w", err)
			}
			_, _ = fmt.Fprintf(e.Stdout, "%s = %s\n", k, v)
		}
		return rows.Err()
	})
}

func configSet(e *cli.Env, pos []string) error {
	key, value := pos[0], pos[1]
	validate, known := configKeys[key]
	if !known {
		// The closed list is the contract: unknown keys and the system meta
		// keys (schema_version, events_archived_through, active_verb) are
		// equally unsettable here (§5.1, §6.2).
		return refuse("unknown-key",
			"%q is not a configuration key; the closed list: idle_days, prime_cap, production_globs", key)
	}
	if err := validateText("VALUE", value); err != nil {
		return err
	}
	if err := validate(value); err != nil {
		return err
	}
	err := Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		res, execErr := tx.ExecContext(context.Background(),
			`UPDATE meta SET value = ? WHERE key = ?`, value, key)
		if execErr != nil {
			return nil, execErr //nolint:wrapcheck // constraint codes ride to the mapper
		}
		// Task #94's rows-affected sweep. A blind UPDATE cannot CREATE the
		// row: on an instance whose `meta` is missing a configuration key
		// the verb used to print success and write a `config` event over a
		// key that still was not there, and the next reader of that key —
		// R10's `idle_days` lookup — died exit 2 on ErrNoRows.
		if n, _ := res.RowsAffected(); n == 0 {
			return nil, refuse("not-found",
				"the instance carries no %s row to set; its meta table is incomplete — reseat it from a dump (load)", key)
		}
		// The entity is the configuration KEY verbatim, never key=value:
		// §5.9's carve-out exempts `config` from R8 because its entity is
		// the affected token itself, and the value already rides in
		// `detail`. Appending it made two mutations of one key two
		// different entities, so no lookup by the key retrieved its
		// history (task #106).
		return []Event{{Entity: key, Event: "config", Detail: "set " + key + " = " + value}}, nil
	})
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(e.Stdout, "%s = %s\n", key, value)
	return nil
}
