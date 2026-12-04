// Package mutation_test is the §16 / phase-4 §4 serializer mutation suite:
// the serializer (internal/dump) and the `load` door (internal/load) are a
// PAIR, and this suite asserts that byte-level mutations of a dump the
// serializer produced are refused by the door that reads it back.
//
// The shape is one table with a named class per mutation, because the value
// of a mutation suite is the enumeration: a class that is not listed is a
// mutation nobody thought about, and the table is where that shows.
//
// Every class carries an EXPECTATION, and the three the table admits are
// exactly the three honest outcomes:
//
//   - refused — the loader must reject the mutated text, and the assertion
//     names the door that speaks (the family error load.ErrRefused plus a
//     substring of its message). §8.5 states the refusal for these.
//   - accepted, semantics-preserving — the loader accepts, and the database
//     it builds RE-SERIALIZES byte-identically to the unmutated dump. The
//     mutation touched bytes the grammar does not carry meaning in, so
//     accepting it costs nothing; the byte-equal re-dump is the proof, not
//     the claim.
//   - accepted, semantics-CHANGING — the loader accepts and the re-dump
//     DIFFERS. There is exactly one such class (data-line-dropped) and it
//     is listed rather than omitted: §8.5's whitelist parser validates a
//     dump's GRAMMAR and §7's DB-only rules its INTERNAL consistency, and
//     neither can see a row that a hostile or careless edit removed while
//     leaving the rest consistent. The controls that DO see it are outside
//     this door — §8.4's sidecar comparison, R1 check 1's regeneration
//     against the live database, and the tracked dump's git diff — and the
//     class is pinned here so that a future change which starts refusing
//     it, or which widens the hole, is visible as a diff in this file.
//
// From schema v2 the header carries `body_sha256` over everything after the
// header line, so the door's OUTERMOST check now catches every body mutation
// before the specific door the class attacks can speak. A suite that let it
// do so would collapse into one assertion repeated thirty times, so the
// harness RE-STAMPS the header digest after each mutation and each class
// still meets the door it names. The digest itself keeps its own classes,
// marked probesDigest, which are the ones that skip the re-stamp — including
// the two that pin what the digest closed: a one-byte body edit and the
// dropped data line that used to be §8.5's accepted residue.
//
// The control case at the top of the table is the fixture itself,
// unmutated: a suite whose harness could never succeed would report every
// class as refused and look green.
package mutation_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/load"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/test/scratch"
)

// Fixture anchors. Every mutation edits the dump through one of these, so
// a serializer change that renames a column or reorders a table breaks the
// anchor loudly instead of turning a class into a no-op.
const (
	// The first data line of any dump: `meta` is the first table and the
	// serializer orders it by key, so from schema v2 the first row is
	// adopt.binary_channel and not events_archived_through — the ordering
	// fact T_1's re-sort exists for, visible here as an anchor that moved.
	firstInsertPrefix = "INSERT INTO meta (key, value) VALUES ('adopt.binary_channel'"
	linkPrefix        = "INSERT INTO task_links ("
	tasksPrefix       = "INSERT INTO tasks (id, title, status, status_note, parked, dup_of, epic, story, " +
		"created_at, updated_at) "
	worklogPrefix = "INSERT INTO worklog (epic, seq, story, date, state, commits, gate, review, " +
		"corrects, note) "
)

// headerVersion is the header's version field as the fixture dump spells it
// — the compiled-in version, so a schema bump moves no anchor here.
var headerVersion = fmt.Sprintf("schema_version=%d ", schema.Version)

// expectation is what a mutation class claims about the load door.
type expectation int

const (
	// refused: load.Parse or load.Build must reject, in the ErrRefused family.
	refused expectation = iota
	// acceptedIdentical: load accepts and the rebuilt database re-serializes
	// byte-identically to the unmutated dump.
	acceptedIdentical
	// acceptedDifferent: load accepts and the rebuilt database differs. See
	// the package comment for why exactly one class may claim this.
	acceptedDifferent
)

// class is one mutation.
type class struct {
	name string
	// why states the contract the expectation rests on — a spec section for
	// a refusal, the compensating control for an acceptance.
	why string
	// mutate rewrites the valid dump. It is given the fixture text and the
	// testing handle so it can fail loudly when the fixture stops carrying
	// the line it edits, rather than silently returning the text unchanged
	// and reporting a pass.
	mutate func(f fixture, valid string) string
	want   expectation
	// wantMsg is a substring the refusal must carry. It pins WHICH door
	// refused, which is the half a bare "some error" assertion loses.
	wantMsg string
	// probesDigest opts the class OUT of the harness's header re-stamp: its
	// subject IS the v2 header's body_sha256, so a mutation that re-stamped
	// the digest would be testing nothing. Every other class re-stamps —
	// see the harness note above mutationClasses.
	probesDigest bool
}

func TestSerializerMutationsRefuseAtTheLoadDoor(t *testing.T) {
	valid := fixtureDump(t)

	// The control: the unmutated fixture must load and round-trip. Every
	// refusal below is only evidence if this passes.
	t.Run("control-unmutated-round-trip", func(t *testing.T) {
		got, err := loadAndRedump(t, valid)
		require.NoError(t, err, "the unmutated fixture must load")
		require.Equal(t, valid, got, "the unmutated fixture must re-dump byte-identically")
	})

	for _, c := range mutationClasses() {
		t.Run(c.name, func(t *testing.T) {
			mutated := c.mutate(fixture{t: t}, valid)
			require.NotEqual(t, valid, mutated, "the mutation changed nothing; the class is not testing anything")
			if !c.probesDigest {
				mutated = restampDigest(mutated)
			}

			got, err := loadAndRedump(t, mutated)
			switch c.want {
			case refused:
				require.Error(t, err, "the load door accepted %s (%s)", c.name, c.why)
				require.ErrorIs(t, err, load.ErrRefused, "the refusal must ride the ErrRefused family")
				require.Contains(t, err.Error(), c.wantMsg, "the refusal must name its own check")
			case acceptedIdentical:
				require.NoError(t, err, "the load door refused %s, which %s", c.name, c.why)
				require.Equal(t, valid, got, "an accepted mutation must be semantics-preserving")
			case acceptedDifferent:
				require.NoError(t, err, "the load door refused %s, which %s", c.name, c.why)
				require.NotEqual(t, valid, got, "the class claims a semantic change; the re-dump shows none")
			}
		})
	}
}

// mutationClasses is the table. Order is by the §8.5 step the class
// attacks: the header and DDL fence (step 1), the statement grammar
// (step 2), the build and its rules (step 3), the meta contract (step 4),
// then the accepted classes.
func mutationClasses() []class {
	return []class{
		// ---- step 1: the header and the byte-equal DDL fence ----
		{
			name: "header-keyword-byte-flipped",
			why:  "§8.5 step 1 reads a fixed header prefix",
			mutate: func(f fixture, valid string) string {
				return f.replaceOnce(valid, "-- selftracked dump ", "-- selftrackeE dump ")
			},
			want: refused, wantMsg: "missing or malformed header line",
		},
		{
			// The refusal is the PREFIX one, not `headerVersion`'s "carries
			// no schema_version": internal/load's headerPrefix is the whole
			// string "-- selftracked dump schema_version=", so a header
			// without the field is malformed before the field scan runs.
			// Asserted as observed — the door refuses either way, and a test
			// that demanded the other message would be asserting a message
			// §8.5 does not contract.
			name: "header-schema-version-field-removed",
			why:  "§8.1: the header's version selects the parser before any data is read",
			mutate: func(f fixture, valid string) string {
				return f.replaceOnce(valid, headerVersion, "")
			},
			want: refused, wantMsg: "missing or malformed header line",
		},
		{
			name: "header-schema-version-newer-than-this-binary",
			why:  "§8.6 is forward-only: a newer dump is refused, never guessed at",
			mutate: func(f fixture, valid string) string {
				return f.replaceOnce(valid, headerVersion, "schema_version=99 ")
			},
			want: refused, wantMsg: "requires a newer binary",
		},
		{
			name: "header-schema-version-unparseable",
			why:  "§8.5: the version is an integer or the dump is refused",
			mutate: func(f fixture, valid string) string {
				return f.replaceOnce(valid, headerVersion, "schema_version=x ")
			},
			want: refused, wantMsg: "unparseable schema_version",
		},
		{
			name: "ddl-fence-byte-flipped",
			why:  "§8.5 step 1: the DDL block must BYTE-EQUAL the compiled-in canonical DDL",
			mutate: func(f fixture, valid string) string {
				return f.replaceOnce(valid, "CREATE TABLE meta", "CREATE TABLE metA")
			},
			want: refused, wantMsg: "does not byte-equal the canonical DDL",
		},
		{
			name: "ddl-fence-line-dropped",
			why:  "§8.5 step 1, the same byte-equality from the other direction",
			mutate: func(f fixture, valid string) string {
				lines := strings.Split(valid, "\n")
				i := f.indexOfPrefix(lines, "CREATE INDEX events_entity")

				return strings.Join(append(lines[:i:i], lines[i+1:]...), "\n")
			},
			want: refused, wantMsg: "does not byte-equal the canonical DDL",
		},
		{
			name: "ddl-fence-last-line-duplicated",
			why:  "the copy falls past the fence and meets the statement whitelist",
			mutate: func(f fixture, valid string) string {
				lines := strings.Split(valid, "\n")
				i := f.indexOfPrefix(lines, firstInsertPrefix) - 1
				out := append([]string{}, lines[:i+1]...)
				out = append(out, lines[i])

				return strings.Join(append(out, lines[i+1:]...), "\n")
			},
			want: refused, wantMsg: "statement outside the whitelist grammar",
		},

		// ---- step 2: the statement grammar ----
		{
			name: "blank-line-inserted-between-statements",
			why:  "§8.5 step 2: anything that is not the serializer's grammar is a hard refusal",
			mutate: func(f fixture, valid string) string {
				return f.replaceOnce(valid, "\n"+linkPrefix, "\n\n"+linkPrefix)
			},
			want: refused, wantMsg: "blank data line",
		},
		{
			name: "insert-keyword-byte-flipped",
			why:  "§8.5 step 2: the statement shape is a literal prefix, not a parse",
			mutate: func(f fixture, valid string) string {
				return f.replaceOnce(valid, "\nINSERT INTO task_links (", "\nINSERU INTO task_links (")
			},
			want: refused, wantMsg: "statement outside the whitelist grammar",
		},
		{
			name: "table-name-outside-the-whitelist",
			why:  "§8.5 step 2: the table set is closed",
			mutate: func(f fixture, valid string) string {
				return f.replaceOnce(valid, "\nINSERT INTO task_links (", "\nINSERT INTO sqlite_master (")
			},
			want: refused, wantMsg: `unknown table "sqlite_master"`,
		},
		{
			name: "column-list-reordered",
			why:  "§8.5 step 2: the column list must be the canonical one, in order",
			mutate: func(f fixture, valid string) string {
				return f.replaceOnce(valid,
					"INSERT INTO task_links (from_task, to_task, type, note)",
					"INSERT INTO task_links (to_task, from_task, type, note)")
			},
			want: refused, wantMsg: "is not the canonical",
		},
		{
			name: "statement-truncated-mid-values",
			why:  "§8.5 step 2: a half statement matches no shape the whitelist admits",
			mutate: func(_ fixture, valid string) string {
				lines := strings.Split(strings.TrimSuffix(valid, "\n"), "\n")
				last := lines[len(lines)-1]
				lines[len(lines)-1] = last[:len(last)/2]

				return strings.Join(lines, "\n") + "\n"
			},
			want: refused, wantMsg: "statement outside the whitelist grammar",
		},
		{
			name: "pragma-appended-outside-the-whitelist",
			why:  "§8.5: dump text is never piped into a general SQL interpreter",
			mutate: func(_ fixture, valid string) string {
				return valid + "PRAGMA journal_mode=WAL;\n"
			},
			want: refused, wantMsg: "statement outside the whitelist grammar",
		},
		{
			name: "drop-table-appended",
			why:  "§8.5: the same, for the statement an attacker would actually want",
			mutate: func(_ fixture, valid string) string {
				return valid + "DROP TABLE tasks;\n"
			},
			want: refused, wantMsg: "statement outside the whitelist grammar",
		},
		{
			name: "non-canonical-integer-literal",
			why:  "§8.5 step 2: the serializer emits %d, so 007 is a shape it cannot produce",
			mutate: func(f fixture, valid string) string {
				return f.replaceOnce(valid,
					"VALUES ('research', '', '.selftracked/docs/research', 0, '')",
					"VALUES ('research', '', '.selftracked/docs/research', 00, '')")
			},
			want: refused, wantMsg: "non-canonical integer literal",
		},
		{
			name: "string-literal-unterminated",
			why:  "§8.5 step 2: quote doubling is the ONLY escape and the token must close",
			mutate: func(f fixture, valid string) string {
				return f.replaceOnce(valid, "'production_globs', 'internal/** cmd/**'",
					"'production_globs', 'internal/** cmd/**")
			},
			want: refused, wantMsg: "unterminated string literal",
		},

		// ---- step 3: the build, its FKs, its triggers and the §7 rules ----
		{
			name: "insert-line-duplicated",
			why:  "the rebuild runs with every schema gate live; a repeat hits the PRIMARY KEY",
			mutate: func(f fixture, valid string) string {
				line := f.lineWithPrefix(valid, "INSERT INTO epics (")

				return f.replaceOnce(valid, line+"\n", line+"\n"+line+"\n")
			},
			want: refused, wantMsg: "epics row",
		},
		{
			name: "cross-table-rows-reordered",
			why:  "§8.1's table order is parents before children; the rebuild inserts with FKs on",
			mutate: func(f fixture, valid string) string {
				parent := f.lineWithPrefix(valid, "INSERT INTO epics (")
				child := f.lineWithPrefix(valid, "INSERT INTO epic_criteria (")
				out := f.replaceOnce(valid, child+"\n", "")

				return f.replaceOnce(out, parent+"\n", child+"\n"+parent+"\n")
			},
			want: refused, wantMsg: "epic_criteria row",
		},
		{
			name: "worklog-seq-made-non-contiguous",
			why:  "the `worklog_seq_contiguous` trigger fires on the rebuild's own INSERT",
			mutate: func(f fixture, valid string) string {
				line := f.lineWithPrefix(valid, worklogPrefix+"VALUES ('alpha', 1,")

				return f.replaceOnce(valid, line, strings.Replace(line, "VALUES ('alpha', 1,", "VALUES ('alpha', 3,", 1))
			},
			want: refused, wantMsg: "worklog row",
		},
		{
			name: "r6-witness-removed",
			why:  "§8.5 step 3 runs the DB-only §7 rules: a DONE story without its DONE row is R6-red",
			mutate: func(f fixture, valid string) string {
				line := f.lineWithPrefix(valid, worklogPrefix+"VALUES ('alpha', 2,")

				return f.replaceOnce(valid, line+"\n", "")
			},
			want: refused, wantMsg: "R6",
		},
		{
			name: "events-entity-forged",
			why:  "§8.5 step 3: R8 resolves every events entity, so a planted reference is red",
			mutate: func(f fixture, valid string) string {
				return f.replaceOnce(valid, "'#1', 'create', 'the first task'", "'#4242', 'create', 'the first task'")
			},
			want: refused, wantMsg: "R8",
		},

		// ---- step 4: the meta contract ----
		{
			name: "meta-key-outside-the-closed-set",
			why:  "§8.5 step 4b, amendment `load-validates-meta-against-a-closed-key-set`",
			mutate: func(f fixture, valid string) string {
				line := f.lineWithPrefix(valid, "INSERT INTO meta (key, value) VALUES ('idle_days'")
				planted := "INSERT INTO meta (key, value) VALUES ('active_verb', 'epic-close');"

				return f.replaceOnce(valid, line+"\n", planted+"\n"+line+"\n")
			},
			want: refused, wantMsg: "active_verb",
		},
		{
			name: "meta-schema-version-row-removed",
			why:  "§8.5 step 4a: a missing row passes the grammar, so the check is explicit",
			mutate: func(f fixture, valid string) string {
				line := f.lineWithPrefix(valid, "INSERT INTO meta (key, value) VALUES ('schema_version'")

				return f.replaceOnce(valid, line+"\n", "")
			},
			want: refused, wantMsg: "meta lacks the schema_version row",
		},
		{
			name: "meta-archive-boundary-row-removed",
			why:  "§8.5 step 4a, the other required row (§8.2's boundary)",
			mutate: func(f fixture, valid string) string {
				line := f.lineWithPrefix(valid, "INSERT INTO meta (key, value) VALUES ('events_archived_through'")

				return f.replaceOnce(valid, line+"\n", "")
			},
			want: refused, wantMsg: "events_archived_through",
		},
		{
			name: "meta-version-disagrees-with-the-header",
			why:  "§8.5 step 4a: the meta row must agree with the header that steered the parser",
			mutate: func(f fixture, valid string) string {
				return f.replaceOnce(valid,
					fmt.Sprintf("VALUES ('schema_version', '%d')", schema.Version),
					fmt.Sprintf("VALUES ('schema_version', '%d')", schema.Version+1))
			},
			want: refused, wantMsg: fmt.Sprintf(`meta row says "%d"`, schema.Version+1),
		},
		{
			name: "meta-config-value-outside-its-domain",
			why:  "§8.5 step 4c: the configuration values are validated, not merely present",
			mutate: func(f fixture, valid string) string {
				return f.replaceOnce(valid, "VALUES ('idle_days', '14')", "VALUES ('idle_days', '-3')")
			},
			want: refused, wantMsg: "idle_days",
		},

		// ---- accepted, and why ----
		{
			name: "trailing-newline-removed",
			why:  "carries no grammar: the parser's own trailing-empty-element rule covers it",
			mutate: func(_ fixture, valid string) string {
				return strings.TrimSuffix(valid, "\n")
			},
			want: acceptedIdentical,
		},
		{
			name: "intra-table-rows-reordered",
			why:  "row ORDER inside a table is the serializer's ORDER BY, re-derived on the way out",
			mutate: func(f fixture, valid string) string {
				a := f.lineWithPrefix(valid, tasksPrefix+"VALUES (1,")
				b := f.lineWithPrefix(valid, tasksPrefix+"VALUES (2,")

				return f.replaceOnce(valid, a+"\n"+b+"\n", b+"\n"+a+"\n")
			},
			want: acceptedIdentical,
		},
		{
			name: "header-version-with-a-leading-zero",
			why:  "the header's version is read with Atoi and re-emitted from the meta row",
			mutate: func(f fixture, valid string) string {
				return f.replaceOnce(valid, headerVersion, fmt.Sprintf("schema_version=0%d ", schema.Version))
			},
			want: acceptedIdentical,
		},
		{
			name: "header-high-water-fields-falsified",
			why:  "§8.1 makes tasks=/artifacts= human-readable only; they are re-derived from the rows",
			mutate: func(f fixture, valid string) string {
				return f.replaceOnce(valid, "tasks=2 artifacts=1", "tasks=999 artifacts=999")
			},
			want: acceptedIdentical,
		},
		{
			// The §8.5 residue as it now stands: the digest closes it against
			// ACCIDENT, not against an author who recomputes the digest
			// alongside the edit. This class IS that author — the re-stamp
			// the harness applies is exactly the forgery step — so the hole
			// stays measurable and its ceiling stays stated.
			name: "data-line-dropped",
			why:  "no rule reads a `relates` edge, and the door has no external truth to miss it against",
			mutate: func(f fixture, valid string) string {
				line := f.lineWithPrefix(valid, "INSERT INTO task_links (")

				return f.replaceOnce(valid, line+"\n", "")
			},
			want: acceptedDifferent,
		},

		// ---- the v2 header digest (§8.1, §8.5 step 1) ----
		{
			name: "data-line-dropped-without-restamping",
			why:  "§8.5 step 1: from v2 the header's body_sha256 closes the dropped-row residue against accident",
			mutate: func(f fixture, valid string) string {
				line := f.lineWithPrefix(valid, "INSERT INTO task_links (")

				return f.replaceOnce(valid, line+"\n", "")
			},
			want: refused, wantMsg: "the dump body was modified after it was written",
			probesDigest: true,
		},
		{
			name: "body-literal-rewritten-without-restamping",
			why:  "§8.5 step 1: the digest sees a rewritten literal, which no row count could",
			mutate: func(f fixture, valid string) string {
				return f.replaceOnce(valid, "'the fixture epic'", "'the FIXTURE epic'")
			},
			want: refused, wantMsg: "the dump body was modified after it was written",
			probesDigest: true,
		},
		{
			name: "header-body-digest-field-removed",
			why:  "§8.1: body_sha256 is part of the v2 header GRAMMAR, not an optional annotation",
			mutate: func(f fixture, valid string) string {
				return f.replaceOnce(valid, " "+dump.BodyDigestField+"="+digestOf(f, valid), "")
			},
			want: refused, wantMsg: "header carries no body_sha256",
			probesDigest: true,
		},
	}
}

// digestOf is the digest the fixture's own header carries, read back from
// the body rather than from the header, so the removal class above cannot
// silently delete a field that was not there.
func digestOf(f fixture, text string) string {
	f.t.Helper()
	_, body, found := strings.Cut(text, "\n")
	if !found {
		f.t.Fatalf("%v: the fixture has no header line", errFixtureDrift)
	}

	return dump.BodyDigest(body)
}

// restampDigest recomputes the header's body_sha256 over the text that
// follows it, leaving every other header field as the mutation left it. A
// header that carries no digest field — the classes that mangle the header
// itself — is returned unchanged: this helper repairs one field, it does not
// re-synthesize a header.
func restampDigest(text string) string {
	header, body, found := strings.Cut(text, "\n")
	if !found {
		return text
	}
	fields := strings.Fields(header)
	stamped := false
	for i, f := range fields {
		if strings.HasPrefix(f, dump.BodyDigestField+"=") {
			fields[i] = dump.BodyDigestField + "=" + dump.BodyDigest(body)
			stamped = true
		}
	}
	if !stamped {
		return text
	}

	return strings.Join(fields, " ") + "\n" + body
}

// ---- the harness ----

// fixtureDump builds one populated tracker through the SHIPPED verbs and
// returns the dump they produced. Building it with verbs rather than with
// hand-written SQL is the point: the suite mutates what the serializer
// actually emits, not what a test author thinks it emits.
func fixtureDump(t *testing.T) string {
	t.Helper()

	i := scratch.New(t)
	i.Init()

	head, err := headSHA(i.Dir)
	require.NoError(t, err)

	i.MustRun("epic", "create", "alpha", "--goal", "the fixture epic")
	i.MustRun("epic", "activate", "alpha")
	i.MustRun("story", "add", "alpha", "--title", "the first story")
	i.MustRun("story", "add", "alpha", "--title", "the second story")
	i.MustRun("criteria", "add", "alpha", "--text", "an owner-attested criterion")
	i.MustRun("create", "--title", "the first task", "--status", "OPEN")
	i.MustRun("create", "--title", "the second task")
	i.MustRun("rel", "add", "1", "relates", "2")
	i.WriteFile(".selftracked/docs/research/fixture.md", "# fixture\n")
	i.MustRun("link", "1", "research:fixture.md", "--role", "evidence")
	i.MustRun("story", "ready", "alpha", "S1")
	i.MustRun("story", "start", "alpha", "S1")
	i.MustRun("story", "done", "alpha", "S1", "--commits", head, "--gate", "make gates")

	b, err := os.ReadFile(filepath.Join(i.Dir, ".selftracked", "dump.sql"))
	require.NoError(t, err)

	return string(b)
}

// headSHA reads the scratch repository's only commit, the one revision a
// worklog `--commits` cell can cite.
func headSHA(dir string) (string, error) {
	// SeedGitRepo already ran inside scratch.New; re-running it here would
	// re-init the repository, so the sha is read back instead.
	b, err := os.ReadFile(filepath.Join(dir, ".git", "refs", "heads", headBranch(dir)))
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(b)), nil
}

// headBranch reads .git/HEAD's branch name, because a machine's
// init.defaultBranch decides whether it is `main` or `master`.
func headBranch(dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, ".git", "HEAD"))
	if err != nil {
		return "main"
	}
	ref := strings.TrimSpace(string(b))
	_, branch, found := strings.Cut(ref, "refs/heads/")
	if !found {
		return "main"
	}

	return branch
}

// loadAndRedump runs the mutated text through the REAL §8.5 door — the
// whitelist parser and the hardened build with every schema gate and the
// DB-only §7 rules live — and, when the door accepts, re-serializes the
// database it built. The returned text is what a fresh clone would commit.
func loadAndRedump(t *testing.T, text string) (string, error) {
	t.Helper()

	parsed, err := load.Parse([]byte(text))
	if err != nil {
		return "", err
	}
	dir := t.TempDir()
	path, err := load.Build(context.Background(), dir, parsed)
	if err != nil {
		return "", err
	}
	db, err := schema.OpenRead(path)
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	out, err := dump.Serialize(context.Background(), db)
	require.NoError(t, err)

	return string(out), nil
}

// ---- fixture surgery ----
//
// Every helper here FAILS when the fixture stops carrying the text it
// edits. A mutation helper that silently returned the input unchanged would
// turn its whole class into a test of the unmutated dump, and the class
// would keep reporting a pass while covering nothing.

// errFixtureDrift marks a fixture that no longer carries the text a
// mutation class edits.
var errFixtureDrift = errors.New("the fixture dump no longer carries the text this mutation edits")

// fixture carries the testing handle the surgery helpers need. It is a
// type rather than a bare *testing.T so that a mutation closure is not a
// test helper by signature: thelper would otherwise require a t.Helper()
// call in all thirty-odd of them, which would say nothing a reader needs.
type fixture struct{ t *testing.T }

func (f fixture) replaceOnce(text, old, replacement string) string {
	f.t.Helper()

	if n := strings.Count(text, old); n != 1 {
		f.t.Fatalf("%v: %q occurs %d times, want 1", errFixtureDrift, old, n)
	}

	return strings.Replace(text, old, replacement, 1)
}

// lineWithPrefix returns the one whole line starting with prefix.
func (f fixture) lineWithPrefix(text, prefix string) string {
	f.t.Helper()

	var found []string
	for line := range strings.SplitSeq(text, "\n") {
		if strings.HasPrefix(line, prefix) {
			found = append(found, line)
		}
	}
	if len(found) != 1 {
		f.t.Fatalf("%v: %d lines start with %q, want 1", errFixtureDrift, len(found), prefix)
	}

	return found[0]
}

// indexOfPrefix returns the index of the one line starting with prefix.
func (f fixture) indexOfPrefix(lines []string, prefix string) int {
	f.t.Helper()

	idx := -1
	for i, line := range lines {
		if strings.HasPrefix(line, prefix) {
			if idx >= 0 {
				f.t.Fatalf("%v: %q is not unique", errFixtureDrift, prefix)
			}
			idx = i
		}
	}
	if idx < 0 {
		f.t.Fatalf("%v: no line starts with %q", errFixtureDrift, prefix)
	}

	return idx
}
