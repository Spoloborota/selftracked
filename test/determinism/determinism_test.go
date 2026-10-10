// Package determinism_test is the §16 dump byte-determinism matrix: the
// serializer must emit the same bytes for the same database on every
// operating system a runner offers.
//
// The claim has three halves and each is asserted separately, because a
// suite that proved only the first would report "deterministic" of a
// serializer that reads a process-global map, and one that proved only the
// first two would report it of a serializer that spells a path with the
// host's separator.
//
//  1. Two serializations inside ONE process are byte-equal. This catches
//     iteration order that varies per call.
//  2. Two FRESH PROCESSES, each building the corpus into its own database,
//     produce the same bytes. This catches per-process randomness — Go's
//     map seed among it — that one process cannot see.
//  3. The bytes carry nothing the host chose: LF line endings, byte-order
//     row sorting rather than a locale's or a case-folding collation's,
//     forward-slash paths, and stored timestamps copied rather than
//     re-rendered.
//
// Halves 1–3 run on every runner. The CROSS-OS half is not expressible
// inside one `go test` invocation: it is the CI matrix's job, which runs
// TestFixtureDumpDigest on each operating system with
// SELFTRACKED_DUMP_DIGEST_FILE set, uploads each runner's digest, and
// compares them in a job that needs them all. The digest is recomputed from
// the committed corpus on every runner and never stored in the repository —
// a committed golden would go stale on the next schema or serializer change
// and would be updated by whoever broke it, which is not a gate.
package determinism_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/schema"
)

// digestFileEnv names the file TestFixtureDumpDigest writes its digest to.
// The CI matrix sets it per runner; a developer's run leaves it unset and
// the test asserts the digest without publishing it.
const digestFileEnv = "SELFTRACKED_DUMP_DIGEST_FILE"

// childEnv marks the re-executed test binary as the cross-process child.
const childEnv = "SELFTRACKED_DETERMINISM_CHILD"

// corpusFile is the fixed corpus every process in this suite builds from.
const corpusFile = "testdata/corpus.sql"

// fileMode is owner-only, the permission a throwaway fixture file wants.
const fileMode = 0o600

// TestMain runs the child body when the parent re-executes this binary, so
// the cross-process case compares two genuinely separate processes rather
// than two goroutines. A child prints the digest and exits; it runs no test.
func TestMain(m *testing.M) {
	if os.Getenv(childEnv) == "1" {
		childMain()

		return
	}
	os.Exit(m.Run())
}

// childMain builds the corpus into a fresh database of its own and prints
// the dump's digest. Its working directory is the parent's, so the relative
// corpus path resolves to the same committed file. It exits non-zero on any
// failure; the parent reports "the determinism child failed" and the digest
// comparison never sees a half-written value.
func childMain() {
	os.Exit(childDigestToStdout())
}

// childDigestToStdout is childMain's body, split out so its cleanup runs:
// os.Exit skips deferred functions, and the temp database has to go.
func childDigestToStdout() int {
	dir, err := os.MkdirTemp("", "determinism-child-*")
	if err != nil {
		return 1
	}
	defer func() { _ = os.RemoveAll(dir) }()
	text, err := buildAndSerialize(dir)
	if err != nil {
		return 1
	}
	if _, err := os.Stdout.WriteString(digest(text) + "\n"); err != nil {
		return 1
	}

	return 0
}

func TestDumpIsIdenticalAcrossTwoSerializationsInOneProcess(t *testing.T) {
	t.Parallel()

	db := corpusDB(t)
	first, err := dump.Serialize(t.Context(), db)
	require.NoError(t, err)
	second, err := dump.Serialize(t.Context(), db)
	require.NoError(t, err)

	require.Equal(t, string(first), string(second),
		"two serializations of one unchanged database differ")
}

// TestDumpIsIdenticalAcrossTwoFreshProcesses re-executes this test binary
// twice. Each child creates its own database, replays the same corpus into
// it and prints the dump's digest; the two digests and the parent's must
// agree. Two children rather than one, so a difference between the parent
// and a child cannot be mistaken for a difference between processes.
func TestDumpIsIdenticalAcrossTwoFreshProcesses(t *testing.T) {
	// No t.Parallel: this re-executes the test binary, and the children
	// inherit the working directory the corpus path is relative to.
	parent := digest(corpusDump(t))

	first := childDigest(t)
	second := childDigest(t)

	require.Equal(t, first, second, "two fresh processes serialized the same corpus differently")
	require.Equal(t, parent, first, "a fresh process disagreed with the process that spawned it")
}

// TestDumpCarriesNothingTheHostChose is the per-seam half: each assertion
// names an operating-system difference that could reach the bytes, and
// fails on the byte rather than on a claim about the code.
func TestDumpCarriesNothingTheHostChose(t *testing.T) {
	t.Parallel()

	text := corpusDump(t)

	t.Run("line-endings-are-LF", func(t *testing.T) {
		t.Parallel()
		requireAbsent(t, text, "\r", "the dump carries a carriage return; §8.1 fixes LF")
		require.True(t, strings.HasSuffix(text, "\n"), "the dump does not end with a newline")
	})

	t.Run("row-order-is-byte-order-not-a-collation", func(t *testing.T) {
		t.Parallel()
		// 'B' is byte 66 and 'a' is byte 97, so BINARY ordering puts every
		// uppercase slug first. A locale-aware or case-folding collation
		// would interleave them, and 'Alpha'/'alpha' would collide.
		requireOrder(t, text,
			"INSERT INTO epics (slug, goal, status, status_note, close_sweep, created_at) VALUES ('Alpha'",
			"INSERT INTO epics (slug, goal, status, status_note, close_sweep, created_at) VALUES ('Beta'",
			"INSERT INTO epics (slug, goal, status, status_note, close_sweep, created_at) VALUES ('alpha'",
			"INSERT INTO epics (slug, goal, status, status_note, close_sweep, created_at) VALUES ('zeta'",
		)
		// The dictionary's case twins are two rows, not one merged by a
		// filesystem that folds case.
		requireOrder(t, text,
			"VALUES ('Research', '', 'docs/Research'",
			"VALUES ('research', '', 'docs/research'",
		)
	})

	t.Run("insertion-order-does-not-decide-emission-order", func(t *testing.T) {
		t.Parallel()
		// tasks are inserted 2, 1, 3 and emitted by id; the criteria are
		// inserted seq 2 then seq 1.
		requireOrder(t, text,
			"INSERT INTO tasks (id, title, status, status_note, parked, dup_of, epic, story, "+
				"created_at, updated_at) VALUES (1,",
			"INSERT INTO tasks (id, title, status, status_note, parked, dup_of, epic, story, "+
				"created_at, updated_at) VALUES (2,",
			"INSERT INTO tasks (id, title, status, status_note, parked, dup_of, epic, story, "+
				"created_at, updated_at) VALUES (3,",
		)
		requireOrder(t, text,
			"INSERT INTO epic_criteria (epic, seq, criterion, met, evidence, commits) VALUES ('alpha', 1,",
			"INSERT INTO epic_criteria (epic, seq, criterion, met, evidence, commits) VALUES ('alpha', 2,",
		)
	})

	t.Run("paths-keep-their-forward-slashes", func(t *testing.T) {
		t.Parallel()
		// The rows only: the DDL block is the schema's own text, whose
		// comments may name the backslash (the path-roots-refuse-backslash
		// rule quotes it); what the host could choose lives in the rows.
		var rows []string
		for line := range strings.SplitSeq(text, "\n") {
			if strings.HasPrefix(line, "INSERT INTO ") {
				rows = append(rows, line)
			}
		}
		requireAbsent(t, strings.Join(rows, "\n"), `\`,
			"a dump row carries a backslash; roots and relpaths are emitted forward-slashed")
		requirePresent(t, text, "'work/a/b/c'", "a nested root lost its separators")
		requirePresent(t, text, "'docs/research/a-document.md'", "a relpath lost its separators")
	})

	t.Run("stored-timestamps-are-copied-not-re-rendered", func(t *testing.T) {
		t.Parallel()
		// A serializer that parsed and re-formatted a date would localise
		// it, shift its zone, or drop the 'Z'. The stored strings ride
		// through verbatim.
		requirePresent(t, text, "'2026-01-04T05:06:07Z'", "an events timestamp was re-rendered")
		requirePresent(t, text, "'2026-01-05'", "a close sweep was re-rendered")
		requirePresent(t, text, "'2026-01-02'", "a worklog date was re-rendered")
	})

	t.Run("the-one-escape-and-the-bare-NULL", func(t *testing.T) {
		t.Parallel()
		requirePresent(t, text, "'a title with an '' escaped quote'",
			"the doubled quote is §8.1's only escape")
		// Two adjacent NULL columns are the fixture, not a typo.
		requirePresent(t, text, ", NULL, NULL, ", //nolint:dupword // see above
			"tasks.dup_of and tasks.epic must emit a bare NULL")
		requirePresent(t, text, ", NULL, '');", "worklog.corrects must emit a bare NULL")
	})

	t.Run("non-ascii-values-are-UTF-8-bytes", func(t *testing.T) {
		t.Parallel()
		// Spelled as escapes rather than as literal bytes: both code
		// points are invisible in an editor, so a source line carrying
		// them would read as if nothing were there.
		requirePresent(t, text, "\u0080", "U+0080 did not survive the serializer")
		requirePresent(t, text, "\u2028", "U+2028 did not survive the serializer")
	})
}

// TestFixtureDumpDigest is the CI matrix's per-runner step: it recomputes
// the corpus's digest and, when SELFTRACKED_DUMP_DIGEST_FILE is set, writes
// it there for the cross-OS comparison job. With the variable unset it is
// still a test — the digest must be computable and the dump non-empty.
func TestFixtureDumpDigest(t *testing.T) {
	t.Parallel()

	text := corpusDump(t)
	require.NotEmpty(t, text)
	sum := digest(text)
	t.Logf("dump digest sha256=%s bytes=%d", sum, len(text))

	out := os.Getenv(digestFileEnv)
	if out == "" {
		return
	}
	require.NoError(t, os.WriteFile(out, []byte(sum+"\n"), fileMode))
}

// corpusDump builds the corpus into a fresh database and returns the dump.
func corpusDump(t *testing.T) string {
	t.Helper()

	text, err := buildAndSerialize(t.TempDir())
	require.NoError(t, err)

	return text
}

// corpusDB builds the corpus into a fresh database in the test's temp
// directory and hands back the open handle.
func corpusDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := newCorpusDB(filepath.Join(t.TempDir(), "db.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	return db
}

// buildAndSerialize creates the database under dir, replays the corpus and
// returns the dump text. It is the one path both the parent and the child
// take, so a difference between them is a difference between processes.
func buildAndSerialize(dir string) (string, error) {
	db, err := newCorpusDB(filepath.Join(dir, "db.sqlite"))
	if err != nil {
		return "", err
	}
	defer func() { _ = db.Close() }()
	text, err := dump.Serialize(context.Background(), db)
	if err != nil {
		return "", err
	}

	return string(text), nil
}

// newCorpusDB creates a fresh database at path and replays the corpus into
// it, statement by statement.
func newCorpusDB(path string) (*sql.DB, error) {
	ctx := context.Background()
	db, err := schema.OpenWrite(path)
	if err != nil {
		return nil, err
	}
	if err := schema.Create(ctx, db); err != nil {
		_ = db.Close()

		return nil, err
	}
	for _, stmt := range corpusStatements() {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			_ = db.Close()

			return nil, err
		}
	}

	return db, nil
}

// corpusStatements reads the committed corpus: one statement per line,
// '--' comments and blank lines dropped. A line that is not a complete
// statement is a corpus defect and fails at Exec, named by its own text.
func corpusStatements() []string {
	data, err := os.ReadFile(corpusFile)
	if err != nil {
		panic("determinism: read " + corpusFile + ": " + err.Error())
	}
	var out []string
	for line := range strings.SplitSeq(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "--") {
			continue
		}
		out = append(out, line)
	}
	if len(out) == 0 {
		panic("determinism: " + corpusFile + " carries no statement")
	}

	return out
}

// childDigest re-executes this test binary as a child and returns the
// digest it printed.
func childDigest(t *testing.T) string {
	t.Helper()

	// os.Args[0] is this test binary, not input; the child takes no
	// arguments and reads the same committed corpus from the same cwd.
	cmd := exec.CommandContext(t.Context(), os.Args[0])
	cmd.Env = append(os.Environ(), childEnv+"=1")
	out, err := cmd.Output()
	require.NoError(t, err, "the determinism child failed")

	return strings.TrimSpace(string(out))
}

// digest is the dump's sha256, hex — the value the CI matrix compares
// across runners.
func digest(text string) string {
	sum := sha256.Sum256([]byte(text))

	return hex.EncodeToString(sum[:])
}

// requirePresent asserts the fragment is in the text. It reports the
// fragment rather than the dump: a failed require.Contains over a
// hundred-kilobyte artifact prints the artifact, and the one line that
// matters is lost in it. requireAbsent is its negation, and it reports the
// offset and a short window so the offending byte is locatable.
func requirePresent(t *testing.T, text, fragment, msg string) {
	t.Helper()

	if !strings.Contains(text, fragment) {
		t.Fatalf("%s: the dump does not carry %q", msg, fragment)
	}
}

func requireAbsent(t *testing.T, text, fragment, msg string) {
	t.Helper()

	at := strings.Index(text, fragment)
	if at < 0 {
		return
	}
	t.Fatalf("%s: %q at byte %d, in %q", msg, fragment, at, window(text, at))
}

// window is a short excerpt of text around at, for a failure message.
func window(text string, at int) string {
	const span = 40
	return text[max(at-span, 0):min(at+span, len(text))]
}

// requireOrder asserts that each fragment appears in the text and that they
// appear in the given order. It reports the first pair out of order, so a
// failure names the two rows rather than the whole dump.
func requireOrder(t *testing.T, text string, fragments ...string) {
	t.Helper()

	prev := -1
	prevFrag := ""
	for _, frag := range fragments {
		at := strings.Index(text, frag)
		if at < 0 {
			t.Fatalf("the dump does not carry %q", frag)
		}
		if at < prev {
			t.Fatalf("%q (byte %d) must follow %q (byte %d)", frag, at, prevFrag, prev)
		}
		prev, prevFrag = at, frag
	}
}
