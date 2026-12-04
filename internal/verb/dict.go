package verb

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/configdomain"
	"github.com/Spoloborota/selftracked/internal/pathroot"
	"github.com/Spoloborota/selftracked/internal/textrules"
)

const (
	evPaths = "paths"
	// evConfig is the event a `config set` row carries; §6.1's journal
	// types its entity — the key — by it.
	evConfig = "config"
	// dirMode: group-traversable directories, matching the repo's temp
	// conventions.
	dirMode = 0o750
	// pairArity: two positionals (a token and its value).
	pairArity = 2
	// classScopeArg names the leading positional of `paths set`/`paths
	// move` in a refusal, the way the usage line spells it.
	classScopeArg = "CLASS[@SCOPE]"
	// epicRefHead is the class spelling §4 takes for the epic reference
	// (the same word the JSON key carries, aliased rather than repeated);
	// taskIDPrefix is the rune its task reference claims. Neither can be a
	// dictionary class, so both are refused at the two writing doors.
	epicRefHead  = jsonEpicKey
	taskIDPrefix = "#"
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
//
// The shape test refuses exactly what the §4 artifact parser refuses of the
// same token (internal/ref's `parseArtifact`), and for the same reason: this
// door WRITES the rows that parser must later address (task #118).
//
//   - An empty class, or a `:` in it, was already refused.
//   - `CLASS@` — an empty-but-present scope — used to fall through as the
//     DEFAULT scope, so `paths set research@ X` re-rooted the seeded
//     `research` row while stdout and the event echoed a token no row
//     carries.
//   - A `:` inside the scope used to be accepted, and `class@scope:relpath`
//     cannot name the row it wrote: the first `:` ends the head, so the
//     scope reads short and the row is unaddressable — permanently, the
//     table carrying a no-delete trigger and no verb offering a delete, so
//     R2 checks it for the life of the instance.
//   - The class `epic`, scoped or not, is reserved: §4 cuts a reference at
//     the first `:` and reads `epic:SLUG` as the epic reference before any
//     artifact form is tried, and `epic@scope:relpath` is refused one level
//     down as "epic takes no scope", so neither spelling could name the row.
//   - A class beginning with `#` is reserved for the same kind of reason:
//     §4's task parser claims every token starting with `#` and refuses
//     whatever is not `#NN`, so `#class:relpath` never reaches the colon
//     grammar at all.
func classScope(tok string) (string, string, error) {
	if err := validateText(classScopeArg, tok); err != nil {
		return "", "", err
	}
	class, scope, scoped := strings.Cut(tok, "@")
	if class == "" || strings.Contains(class, ":") {
		return "", "", refuse("usage", "%q is not %s", bounded(tok), classScopeArg)
	}
	// Runs before the scope branches, so `epic@back` is refused as the
	// reserved class rather than as a scope defect.
	if err := refusedClassScope(class, scope, tok); err != nil {
		return "", "", err
	}
	if scoped && scope == "" {
		return "", "", refuse("usage",
			"%q has an empty scope; drop the @ to name the default scope", bounded(tok))
	}
	if strings.Contains(scope, ":") {
		return "", "", refuse("usage",
			"%q has a ':' in its scope; a reference reads the first ':' as the start of the relpath, "+
				"so no class@scope:relpath would name the row", bounded(tok))
	}
	// §4's bound on the same two token columns the artifact door bounds: this
	// table carries a no-delete trigger and no verb rewrites a class or a
	// scope, so an over-bound token here is permanent.
	if !textrules.InBounds(class, textrules.ClassMax) {
		return "", "", refuse("usage", "the class is %d runes; §4 bounds it to %d",
			textrules.RuneLen(class), textrules.ClassMax)
	}
	if !textrules.InBounds(scope, textrules.ScopeMax) {
		return "", "", refuse("usage", "the scope is %d runes; §4 bounds it to %d",
			textrules.RuneLen(scope), textrules.ScopeMax)
	}
	return class, scope, nil
}

// refusedClassScope applies the two shape gates this door owes a token whose
// halves it is about to store permanently: the class spellings §4's reference
// grammar reserves (task #36) and the two glyphs §11.1 escapes on their way
// into STATE.md (task #212, amendment
// the-dictionary-door-refuses-the-glyphs-the-projection-escapes). It is one
// function and not two calls in classScope deliberately — classScope stands at
// cyclop's ceiling of 10, and production code here carries every linter.
func refusedClassScope(class, scope, tok string) error {
	if err := reservedClass(class, tok); err != nil {
		return err
	}
	for _, f := range []struct {
		what  string
		value string
	}{
		{fieldClass, class},
		{fieldScope, scope},
	} {
		if i := strings.IndexAny(f.value, refusedGlyphs); i >= 0 {
			return refuse("usage",
				"%q has a %s containing %q; §4 refuses < and & in a dictionary class and scope, "+
					"the two glyphs §11.1 escapes on their way into STATE.md",
				bounded(tok), f.what, string(f.value[i]))
		}
	}

	return nil
}

// reservedClass refuses the two class spellings §4's reference grammar
// takes for itself, so that no row is written under a token nothing could
// name afterwards (amendment
// `the-dictionary-refuses-a-class-no-reference-can-address`, task #36).
func reservedClass(class, tok string) error {
	if class == epicRefHead {
		return refuse("usage",
			"%q names the reserved class %q; §4 reads epic:SLUG as the epic "+
				"reference, so no epic[@scope]:relpath would name the row",
			bounded(tok), epicRefHead)
	}
	if strings.HasPrefix(class, taskIDPrefix) {
		return refuse("usage",
			"%q has a class starting with %q; §4 reads a leading %q as a task id, "+
				"so no #class:relpath would name the row",
			bounded(tok), taskIDPrefix, taskIDPrefix)
	}

	return nil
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
			Help: helpPathsLs,
		},
		{
			Name: subSet, Arity: pairArity,
			Usage: "paths set CLASS[@SCOPE] ROOT [--ephemeral] [--note N] [--json]",
			Flags: func(fs *flag.FlagSet) {
				fs.BoolVar(&ephemeral, "ephemeral", false, "existence-exempt class")
				fs.StringVar(&note, "note", "", "what this root holds")
			},
			Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
				return pathsSet(e, pos, ephemeral, note)
			},
			Help: helpPathsSet,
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
			Help: helpPathsMove,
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
		// Drained before printing so --json answers with one document; the
		// dictionary is one row per (class, scope) and bounded by the
		// project's own vocabulary.
		out := []dictRow{}
		for rows.Next() {
			var r dictRow
			var eph int64
			if err := rows.Scan(&r.Class, &r.Scope, &r.Root, &eph, &r.Note); err != nil {
				return fmt.Errorf("paths ls: %w", err)
			}
			r.Ephemeral = eph == 1
			r.Token = dictToken(r.Class, r.Scope)
			out = append(out, r)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("paths ls: %w", err)
		}
		if e.JSON {
			return printJSON(e, out)
		}
		for _, r := range out {
			marker := ""
			if r.Ephemeral {
				marker = " (ephemeral)"
			}
			_, _ = fmt.Fprintf(e.Stdout, "%s -> %s%s %s\n", textrules.EscapeInvisible(r.Token),
				textrules.EscapeInvisible(r.Root), marker, textrules.EscapeInvisible(r.Note))
		}
		return nil
	})
}

// dictRow is one path-dictionary row as `paths ls` reports it. `token` is
// the row's own CLASS[@SCOPE] name — the spelling every writing verb echoes
// and the one a reference resolves through (task #106) — carried beside its
// two halves so a consumer needs neither to reassemble it nor to know the
// rule for the default scope.
type dictRow struct {
	Token     string `json:"token"`
	Class     string `json:"class"`
	Scope     string `json:"scope"`
	Root      string `json:"root"`
	Ephemeral bool   `json:"ephemeral"`
	Note      string `json:"note,omitempty"`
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
	// §4's bound applies to the value that gets STORED, so it is measured on
	// the cleaned form Check returned, not on the caller's spelling.
	if !textrules.InBounds(root, textrules.PathRootMax) {
		return "", refuse("usage", "ROOT is %d runes; §4 bounds a path-dictionary root to %d",
			textrules.RuneLen(root), textrules.PathRootMax)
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
	// `set` is the upsert (§6.2's `paths` row): it rewrites `note` from the
	// flag AS GIVEN, so an omitted flag already clears the value the row
	// held — which is exactly the repair this refusal names, and a blank
	// `--note` is the one spelling that neither sets nor clears (amendment
	// `a-given-flag-carries-text`).
	if err := refuseBlankGiven("paths set", flagNoteArg, note); err != nil {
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
		was, _, err := currentRoot(ctx, tx, class, scope)
		if err != nil {
			return nil, err
		}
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
			Detail: setDetail(dictToken(class, scope), was, root),
		}}, nil
	})
	if err != nil {
		return err
	}
	warnPathsSet(e, warned, dictToken(class, scope), root)

	return reportPathsSet(e, pos[0], root)
}

// warnPathsSet emits both of `paths set`'s warnings, on STDERR and only after
// the write committed, so neither can describe a row that was never written:
// a refused or failed call prints neither of them. The overlap line comes
// first and the missing-root line second, each `Fprintln`'d on its own line —
// the order is stated rather than incidental, and merging them would defeat
// the reader who greps for one of the two facts.
func warnPathsSet(e *cli.Env, overlap, token, root string) {
	if overlap != "" {
		_, _ = fmt.Fprintln(e.Stderr, overlap)
	}
	if missing := missingRootWarning(token, root); missing != "" {
		_, _ = fmt.Fprintln(e.Stderr, missing)
	}
}

// reportPathsSet writes the set's own account. The overlap warning stays on
// STDERR under --json as it is under text: stdout carries the one document
// (§6.1, task #108), and a caller that wants the warning reads the stream it
// was always written to.
func reportPathsSet(e *cli.Env, token, root string) error {
	if e.JSON {
		return printJSON(e, map[string]string{"token": token, "root": root, jsonActionKey: subSet})
	}
	_, _ = fmt.Fprintf(e.Stdout, "%s -> %s\n", token, root)

	return nil
}

// currentRoot is the root the (class, scope) row holds before a write, and
// whether the row exists at all — the two writing verbs share this one read
// rather than each keeping its own copy of the query. Both call it inside
// their own transaction: only there is the value it returns the value their
// statement overwrites. `found` is returned separately from the root because
// a tampered instance can hold an empty one, and "no row" and "an empty
// root" are different answers to `paths move`.
func currentRoot(ctx context.Context, tx *sql.Tx, class, scope string) (string, bool, error) {
	var root string
	err := tx.QueryRowContext(ctx,
		`SELECT root FROM path_dictionary WHERE class = ? AND scope = ?`, class, scope).Scan(&root)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("read path root: %w", err)
	}
	return root, true, nil
}

// setDetail words a `paths set` event. A re-set of an existing (class,
// scope) IS the upsert (amendment `paths-set-is-the-upsert`), so a plain
// exit-0 call moves the root R2 and R3 read — and the event used to name
// only the new value, leaving the superseded one recoverable from nowhere.
// The re-root therefore logs `old→new`, BOTH operands bounded: §5.9's
// `detail` contract, in the spelling `edit` uses for every other old→new
// (task #102). A first set has no old side and keeps the creating form.
func setDetail(token, was, root string) string {
	if was == "" || was == root {
		return "set " + token + " -> " + root
	}
	return fmt.Sprintf("set %s root: %s→%s", token, bounded(was), bounded(root))
}

// overlapWarning names EVERY same-class scope whose root overlaps the one
// being set, not the first (task #98's item 9, which task #118's ORDER BY
// deliberately left open). Same-class overlapping roots are an ownership
// ambiguity — warned, not refused (§5.2) — and an ambiguity between three
// scopes is three facts: reporting one of them told the operator to go
// looking for the rest, and a second `paths set` was the only way to find
// them. The ORDER BY stays: it is what makes the LIST a stated order rather
// than the storage engine's.
func overlapWarning(ctx context.Context, tx *sql.Tx, class, scope, root string) (string, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT scope, root FROM path_dictionary WHERE class = ? AND scope <> ? ORDER BY scope`,
		class, scope)
	if err != nil {
		return "", fmt.Errorf("overlap check: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var overlaps []string
	for rows.Next() {
		var otherScope, otherRoot string
		if err := rows.Scan(&otherScope, &otherRoot); err != nil {
			return "", fmt.Errorf("overlap check: %w", err)
		}
		if root == otherRoot || strings.HasPrefix(root+"/", otherRoot+"/") ||
			strings.HasPrefix(otherRoot+"/", root+"/") {
			overlaps = append(overlaps, fmt.Sprintf("scope %q root %q", otherScope, otherRoot))
		}
	}
	if err := rows.Err(); err != nil {
		return "", fmt.Errorf("overlap check: %w", err)
	}
	if len(overlaps) == 0 {
		return "", nil
	}

	return fmt.Sprintf("warning: %s root %q overlaps %s (ownership ambiguity)",
		dictToken(class, scope), root, strings.Join(overlaps, ", ")), nil
}

// missingRootWarning is `paths set`'s second warning: the row is lawful, and
// the directory it names is not there (amendment
// `paths-set-does-not-create-the-root`, §5.2, §6.2). `set` never creates it —
// a verb-made empty directory is tracked by nothing, so creating one would
// green the instance on the machine that ran the verb and leave every clone
// red at the same R2 line, while `init`'s seeded roots survive a clone
// because `init` writes an empty tracked `.gitkeep` into each.
//
// The stat runs AFTER the write commits, never inside its callback: there it
// would hold the SQLite write lock for as long as the stat takes, which a
// symlinked or unavailable target can stretch without bound, and the warning
// is owed only to a write that succeeded — a refused `paths set` prints
// neither warning.
//
// The predicate is R2's own — os.Stat through `rootedAtRepo`, the repository
// root being the base r2 resolves against — so the warning and the rule it
// sends the operator to cannot disagree about a base, which a warning
// computed against the process working directory would do on every
// invocation from a subdirectory. That copies R2's edges too: a regular file
// at the root path does not warn, because R2 does not report it either, and
// an ephemeral row warns like any other, R2 carrying no ephemeral exemption.
//
// The token is `dictToken`'s spelling, which the overlap warning above now
// shares: one default-scope row is named the same way by both warnings and by
// the R2 line the operator meets next. The root is echoed the way both
// neighbours echo it — `%q`, unclipped, as the overlap warning above and R2's
// own message do — the value having come from argv through `boundRoot`, which
// refuses anything past §4's 512-rune bound.
func missingRootWarning(token, root string) string {
	if _, err := os.Stat(rootedAtRepo(root)); err == nil {
		return ""
	}

	return fmt.Sprintf("warning: %s root %q does not exist (R2 reports it until it does)", token, root)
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
		was, err := moveSource(ctx, tx, class, scope, pos[0], newRoot)
		if err != nil {
			return nil, err
		}
		oldRoot = was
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
			"note: files stayed at %s; re-run with --with-files or move them yourself\n", textrules.EscapeInvisible(oldRoot))
	}
	if e.JSON {
		return printJSON(e, map[string]any{
			"token": pos[0], "from": oldRoot, "to": newRoot,
			"with_files": withFiles, jsonActionKey: "move",
		})
	}
	_, _ = fmt.Fprintf(e.Stdout, "%s: %s -> %s\n", pos[0], textrules.EscapeInvisible(oldRoot), newRoot)
	return nil
}

// moveSource is the row a move starts from: the root the (class, scope)
// currently holds, or a refusal if there is no row, or if the move would
// leave the row where it already is.
//
// A move to the CURRENT root is refused, and the refusal precedes the
// transport so both arms give it (task #118). Without `--with-files` the
// call used to exit 0 and append a self-referential `X -> X` row to a trail
// no verb can withdraw from; with the flag it refused, but on a FILESYSTEM
// reading — `exists` when the directory was there, `not-found` when it was
// not — so one door answered a question about the row two ways and neither
// answer was about the row. `exists` is kept as the code: the destination is
// not fresh, and it is the source.
func moveSource(ctx context.Context, tx *sql.Tx, class, scope, token, newRoot string) (string, error) {
	oldRoot, found, err := currentRoot(ctx, tx, class, scope)
	if err != nil {
		return "", err
	}
	if !found {
		return "", refuse("not-found", "no registered root for %s", bounded(token))
	}
	if newRoot == oldRoot {
		return "", refuse("exists", "%q already points at %s; a root move needs a destination "+
			"the row does not already hold", bounded(token), pathroot.Quote(newRoot))
	}
	return oldRoot, nil
}

// moveFiles moves the root directory: git mv inside a git repo whose index
// holds at least one path under the root (rename AND stage — no red window),
// plain rename otherwise (§6.2, amendment git-mv-needs-a-tracked-file).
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
	if inGitRepo(ctx) && hasTrackedFiles(ctx, oldRoot) {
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

// hasTrackedFiles reports whether the index holds at least one path under
// root — the second half of the --with-files transport condition (§6.2,
// amendment git-mv-needs-a-tracked-file). git mv reads the INDEX, so a root
// with nothing tracked under it is one git mv refuses as an empty source
// directory while the directory holds real files: every class before the
// first git add, and permanently every gitignored root. The predicate is
// non-empty OUTPUT, not the exit code — git ls-files over an untracked
// directory exits 0 and prints nothing. Any error answers false: a check
// that cannot run must not report success, and the plain rename is the
// transport that needs neither git nor an index. The terminator is there
// for the reason git mv carries one: the root comes from the dictionary,
// which a loaded dump supplies, and a repository-supplied value must reach
// git as data (adr:0001).
func hasTrackedFiles(ctx context.Context, root string) bool {
	out, err := exec.CommandContext(ctx, "git", "ls-files", "--", root).Output() //nolint:gosec
	return err == nil && len(bytes.TrimSpace(out)) > 0
}

// configVerb: the sanctioned editor for the closed schema-v1 key list.
func configVerb() cli.Verb {
	return cli.Verb{Name: "config", Subs: []cli.Sub{
		{
			Name: "ls", Arity: 0, Usage: "config ls [--json]",
			Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
				return configLS(e)
			},
			Help: helpConfigLs,
		},
		{
			Name: subSet, Arity: pairArity,
			Usage: "config set <production_globs|idle_days|prime_cap|adopt.binary_channel|" +
				"adopt.gitignore|adopt.instruction_host|adopt.sql_denial|adopt.session_delivery|" +
				"adopt.hooks_mode|tracker_branch> VALUE [--json]",
			Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
				return configSet(e, pos)
			},
			Help: helpConfigSet,
		},
	}}
}

// tuningKeys is the configuration population `config` was born with: the
// three tuning knobs, closed since schema v1. New keys arrive only with
// schema versions (§6.2). System meta keys are NOT here by design.
var tuningKeys = map[string]func(string) error{
	keyIdleDays: canonicalPositiveInt,
	keyPrimeCap: canonicalPositiveInt,
	// production_globs is a WHITESPACE-SEPARATED glob list (the §5.1 seed
	// format); a glob containing a space is unrepresentable — a stated
	// limitation of the value grammar, not an escaping bug.
	keyProductionGlobs: parseableGlobs,
}

// The three tuning keys, named once. The adoption keys' names live in
// internal/configdomain, which owns their vocabularies too.
const (
	keyIdleDays        = "idle_days"
	keyPrimeCap        = "prime_cap"
	keyProductionGlobs = "production_globs"
)

// configKeys is every key `config set` admits: the three tuning knobs plus,
// from schema v2, the six adoption-record keys, each held to its own closed
// vocabulary. It is BUILT from the two populations rather than typed out, so
// the verb's list and internal/configdomain's cannot diverge — the exact
// divergence class task #131 records.
var configKeys = func() map[string]func(string) error {
	m := make(map[string]func(string) error, len(tuningKeys)+len(configdomain.AdoptKeys))
	maps.Copy(m, tuningKeys)
	for _, key := range configdomain.AdoptKeys {
		m[key] = adoptValue(key)
	}
	m[configdomain.TrackerBranchKey] = trackerBranchValue
	return m
}()

// trackerBranchValue is `tracker_branch`'s validator (amendment
// `schema-version-4`, task #494). Unlike an adoption key, its empty value is
// settable: it turns the branch guard off, and a guard that could be set but
// never cleared would lock a tracker whose branch was renamed.
func trackerBranchValue(v string) error {
	if !configdomain.ValidBranchName(v) {
		return refuse("invalid", "%q is not a value of %s (%s)", bounded(v), configdomain.TrackerBranchKey,
			configdomain.BranchName)
	}
	return nil
}

// configKeyList is the closed list a refusal names, in §6.2's order — the
// order `config ls` prints: the configuration keys sorted, `tracker_branch`
// among them, then the adoption keys in their declared order.
var configKeyList = func() string {
	keys := slices.Sorted(maps.Keys(tuningKeys))
	keys = append(keys, configdomain.TrackerBranchKey)
	slices.Sort(keys)
	return strings.Join(append(keys, configdomain.AdoptKeys...), ", ")
}()

// adoptValue is one adoption key's validator: its §6.2 closed vocabulary,
// and NOT the empty string. `""` is the seed `init` writes to mean "no
// choice recorded" — the one value the machinery writes and no verb can —
// and §7's R19 is its only reader, so a verb that could write it back would
// let an operator un-record a choice and call it configuration.
func adoptValue(key string) func(string) error {
	return func(v string) error {
		if !configdomain.InAdoptVocabulary(key, v) {
			return refuse("invalid", "%q is not a value of %s (%s); the empty seed is not settable",
				bounded(v), key, configdomain.AdoptDomain(key))
		}
		return nil
	}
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
		// The two populations, configuration keys first — v4's
		// `tracker_branch` among them — and `adopt.*` second, each block
		// sorted by key (§6.2). They are ordered in SQL
		// rather than in Go so `config ls` and its --json shape cannot drift:
		// `adopt.` sorts BEFORE the tuning keys lexically, so a bare ORDER BY
		// key would interleave nothing but would present the adoption record
		// first, as if it were the primary configuration.
		rows, err := db.QueryContext(ctx, `
			SELECT key, value FROM meta
			WHERE key IN ('production_globs', 'idle_days', 'prime_cap', 'tracker_branch')
			   OR key LIKE 'adopt.%'
			ORDER BY key LIKE 'adopt.%', key`)
		if err != nil {
			return fmt.Errorf("config ls: %w", err)
		}
		defer func() { _ = rows.Close() }()
		out := []configRow{}
		for rows.Next() {
			var r configRow
			if err := rows.Scan(&r.Key, &r.Value); err != nil {
				return fmt.Errorf("config ls: %w", err)
			}
			out = append(out, r)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("config ls: %w", err)
		}
		if e.JSON {
			return printJSON(e, out)
		}
		for _, r := range out {
			_, _ = fmt.Fprintf(e.Stdout, "%s = %s\n", r.Key, textrules.EscapeInvisible(r.Value))
		}
		return nil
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
			"%q is not a configuration key; the closed list: %s",
			bounded(key), configKeyList)
	}
	if err := validateText("VALUE", value); err != nil {
		return err
	}
	if err := validate(value); err != nil {
		return err
	}
	// The branch key itself is settable on any branch (amendment
	// `schema-version-4`): a guard its own key could not move would lock a
	// tracker whose branch was renamed.
	write := Write
	if key == configdomain.TrackerBranchKey {
		write = writeOffBranch
	}
	err := write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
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
		return []Event{{Entity: key, Event: evConfig, Detail: "set " + key + " = " + value}}, nil
	})
	if err != nil {
		return err
	}
	if e.JSON {
		return printJSON(e, map[string]string{"key": key, "value": value, jsonActionKey: subSet})
	}
	_, _ = fmt.Fprintf(e.Stdout, "%s = %s\n", key, value)
	return nil
}

// configRow is one settable configuration key as `config ls` reports it.
// The value stays a STRING: §5.1 stores every meta value as text and the
// stored spelling is R10's tamper signature, so re-typing `idle_days` as a
// number here would report a value the database does not hold.
type configRow struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
