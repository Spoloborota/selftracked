package load

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/schema"
)

// v1DumpText derives a genuine schema-v1 dump from a fresh instance's
// current-version one: DDL(1) in place of DDL(2), the six `adopt.*` rows
// removed, the `schema_version` row and the header at 1, and NO body digest
// — v1's header grammar has none. Derived rather than hand-written because a
// hand-written dump would carry the whole byte-equal DDL block as a literal
// and would rot the day the schema moves.
func v1DumpText(t *testing.T) string {
	t.Helper()
	current := string(freshDumpText(t))
	header, body, found := strings.Cut(current, "\n")
	if !found {
		t.Fatal("the fresh dump has no header line")
	}
	ddl2 := dumpDDL(t, body)
	data := body[len(ddl2):]

	var kept []string
	for line := range strings.SplitSeq(data, "\n") {
		if strings.HasPrefix(line, metaLinePrefixV1+"'adopt.") {
			continue
		}
		kept = append(kept, line)
	}
	data = strings.Join(kept, "\n")
	data = strings.Replace(data,
		metaLinePrefixV1+"'schema_version', '2');",
		metaLinePrefixV1+"'schema_version', '1');", 1)
	if !strings.Contains(data, "'schema_version', '1'") {
		t.Fatal("the fixture did not downgrade the schema_version row")
	}
	// The v1 header carries schema_version, tasks and artifacts — and no
	// digest field, which is the whole reason the check could only arrive
	// with a version.
	fields := strings.Fields(header)
	var v1Fields []string
	for _, f := range fields {
		switch {
		case strings.HasPrefix(f, dump.BodyDigestField+"="):
			continue
		case f == "schema_version=2":
			v1Fields = append(v1Fields, "schema_version=1")
		default:
			v1Fields = append(v1Fields, f)
		}
	}

	return strings.Join(v1Fields, " ") + "\n" + ddlV1 + data
}

// metaLinePrefixV1 is the serializer's `meta` statement head, restated here
// because this file's surgery is line-oriented.
const metaLinePrefixV1 = "INSERT INTO meta (key, value) VALUES ("

// dumpDDL returns the compiled-in DDL prefix of a dump body, failing when
// the body does not carry it — the fixture's own drift guard.
func dumpDDL(t *testing.T, body string) string {
	t.Helper()
	ddl := schema.DDL()
	if !strings.HasPrefix(body, ddl) {
		t.Fatal("the fresh dump does not open with the compiled-in DDL")
	}

	return ddl
}

// TC-LOAD-36: a v2 dump whose body was mutated by ONE byte is refused at the
// door, in ErrRefused's family, with both digests named and the recompute
// recipe printed. `load --force` refuses it exactly as plain `load` does —
// `--force` governs the destination, never what this door accepts.
// It does not run parallel: its second leg drives the verb, which resolves
// `.selftracked` against the process working directory.
func TestBodyDigestRefusesAOneByteMutation(t *testing.T) {
	text := string(freshDumpText(t))
	// A DATA line, not the DDL comment that quotes the same seed: a DDL edit
	// is caught by the byte-equal gate one check earlier.
	mutated := strings.Replace(text,
		"'production_globs', 'internal/** cmd/**'",
		"'production_globs', 'internal/** cmd/**x'", 1)
	if mutated == text {
		t.Fatal("the fixture anchor is gone")
	}
	_, err := Parse([]byte(mutated))
	if err == nil {
		t.Fatal("a mutated body was accepted")
	}
	for _, want := range []string{
		"body_sha256=", "the dump body was modified after it was written",
		"tail -n +2 <dump> | shasum -a 256",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal does not carry %q: %v", want, err)
		}
	}
	// The same text through the VERB, --force included: the destructive path
	// is the one where an accidentally truncated dump costs everything, so it
	// is the last place to relax the check.
	dir := t.TempDir()
	inst := filepath.Join(dir, instanceDir)
	if err := os.MkdirAll(inst, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(inst, dumpFile), []byte(mutated), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	var stdout, stderr strings.Builder
	env := &cli.Env{Stdout: &stdout, Stderr: &stderr}
	runErr := run(env, true)
	var coded *cli.CodedError
	if !errors.As(runErr, &coded) || coded.Status != 2 || coded.Code != "refused" {
		t.Fatalf("load --force on a mutated dump: %v", runErr)
	}
}

// TC-LOAD-37: a v2 dump whose digest is correct loads, and the digest the
// serializer wrote is the digest of everything after the header line —
// re-derived here rather than read back from the header it is checking.
func TestBodyDigestAcceptsTheSerializersOwnOutput(t *testing.T) {
	t.Parallel()

	text := string(freshDumpText(t))
	header, body, found := strings.Cut(text, "\n")
	if !found {
		t.Fatal("no header line")
	}
	if !strings.Contains(header, dump.BodyDigestField+"="+dump.BodyDigest(body)) {
		t.Fatalf("the header's digest is not the body's: %q", header)
	}
	if _, err := Parse([]byte(text)); err != nil {
		t.Fatalf("the serializer's own output must load: %v", err)
	}
}

// TC-LOAD-38: a v1 dump carries no digest field and is never asked for one —
// which is what keeps §8.6's own old-dump hydration source loadable.
func TestV1DumpLoadsWithNoDigestField(t *testing.T) {
	t.Parallel()

	text := v1DumpText(t)
	if strings.Contains(strings.SplitN(text, "\n", 2)[0], dump.BodyDigestField) {
		t.Fatal("the v1 fixture carries a digest field; v1's header grammar has none")
	}
	d, err := Parse([]byte(text))
	if err != nil {
		t.Fatalf("a v1 dump must load under Steps[1]'s grammar: %v", err)
	}
	if d.Version != 1 {
		t.Fatalf("parsed version %d, want 1", d.Version)
	}
}

// TC-META-63: an `adopt.*` key inside a V1-header dump is refused exactly as
// it was before schema v2 existed. The key set is the DUMP'S OWN version's,
// so transit through the migration cannot launder a key its version never
// admitted.
func TestV1DumpCarryingAnAdoptKeyIsRefused(t *testing.T) {
	t.Parallel()

	text := v1DumpText(t)
	planted := strings.Replace(text,
		metaLinePrefixV1+"'events_archived_through', '0');",
		metaLinePrefixV1+"'adopt.gitignore', 'merged');\n"+
			metaLinePrefixV1+"'events_archived_through', '0');", 1)
	if planted == text {
		t.Fatal("the fixture anchor is gone")
	}
	d, err := Parse([]byte(planted))
	if err != nil {
		t.Fatalf("the planted dump must PARSE — the grammar is the serializer's: %v", err)
	}
	err = validateMeta(d)
	if err == nil {
		t.Fatal("a v1 dump carrying an adopt.* key was admitted")
	}
	if !strings.Contains(err.Error(), "outside the closed schema-v1 set") {
		t.Fatalf("the refusal must name the DUMP's own version's set: %v", err)
	}
}
