package migrate

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/load"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/telemetry"
	"github.com/Spoloborota/selftracked/internal/verb"
)

// The tests in this file mutate the package's white-box seams
// (currentVersion, load.Steps, verb.GateVersion) and therefore never run
// parallel: Go finishes every sequential test — cleanups included —
// before the parallel batch starts, so the seams are always restored
// before anything else can observe them.

const primeVerbName = "prime"

// newInstance builds a real, current-version instance directory: a
// created database plus its serialized dump and matching sidecar — the
// state init leaves behind.
func newInstance(t *testing.T) string {
	t.Helper()
	inst := filepath.Join(t.TempDir(), ".selftracked")
	if err := os.MkdirAll(inst, 0o755); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	db, err := schema.Open(filepath.Join(inst, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	if err := schema.Create(ctx, db); err != nil {
		t.Fatal(err)
	}
	text, err := dump.Serialize(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := dump.WriteDumpFile(inst, text); err != nil {
		t.Fatal(err)
	}
	if err := dump.WriteSidecar(inst, text); err != nil {
		t.Fatal(err)
	}
	return inst
}

// cv and nv are the compiled-in schema version and the synthetic one above
// it, with their dump spellings: the tests below are written against the
// pair, never a literal, so a schema bump moves nothing in this file.
var (
	cv  = schema.Version
	nv  = schema.Version + 1
	cvs = strconv.Itoa(cv)
	nvs = strconv.Itoa(nv)
)

// syntheticBump exercises migration one version ABOVE the real registry:
// the binary's target becomes nv and version cv gains an identity step
// whose specs mirror the current serializer.
//
// The key is cv because every key below it is a REAL historical step. A
// synthetic entry installed over one would shadow production behaviour, and
// the Cleanup below would then DELETE the production entry rather than
// restore it — every later test in this binary would run against a broken
// chain and fail nowhere near the cause.
func syntheticBump(t *testing.T) {
	t.Helper()
	currentVersion = nv
	verb.GateVersion = nv
	load.Steps[cv] = currentStep()
	t.Cleanup(func() {
		currentVersion = schema.Version
		verb.GateVersion = schema.Version
		delete(load.Steps, cv)
	})
}

// currentStep derives its DDL from schema.DDL(), which IS DDL(cv) under the
// synthetic bump. The frozen historical DDLs live only in the production
// Steps entries, where §8.5 byte-compares an old dump against them. Its
// table specs restate the current serializer's column lists.
func currentStep() load.Step {
	return load.Step{
		DDL: schema.DDL(),
		Tables: []load.TableSpec{
			{Name: "meta", Columns: "key, value", OrderBy: "key", Where: "key <> 'active_verb'"},
			{Name: "path_dictionary", Columns: "class, scope, root, ephemeral, note", OrderBy: "class, scope"},
			{Name: "epics", Columns: "slug, goal, status, status_note, close_sweep, created_at", OrderBy: "slug"},
			{
				Name:    "epic_criteria",
				Columns: "epic, seq, criterion, met, evidence, commits", OrderBy: "epic, seq",
			},
			{
				Name:    "tasks",
				Columns: "id, title, status, status_note, parked, dup_of, epic, story, created_at, updated_at",
				OrderBy: "id",
			},
			{Name: "task_links", Columns: "from_task, to_task, type, note", OrderBy: "from_task, to_task, type"},
			{Name: "stories", Columns: "epic, id, title, status, dod, blocked", OrderBy: "epic, id"},
			{
				Name:    "worklog",
				Columns: "epic, seq, story, date, state, commits, gate, review, corrects, note",
				OrderBy: "epic, seq",
			},
			{Name: "artifacts", Columns: "id, class, scope, relpath, archived, note", OrderBy: "id"},
			{Name: "task_artifacts", Columns: "task, artifact, role, note", OrderBy: "task, artifact"},
			{Name: "epic_artifacts", Columns: "epic, artifact, role, note", OrderBy: "epic, artifact"},
			{
				Name:    "story_artifacts",
				Columns: "epic, story, artifact, role, note", OrderBy: "epic, story, artifact",
			},
			{Name: "events", Columns: "seq, at, entity, event, detail", OrderBy: "seq"},
		},
		Transform: func(*load.Corpus) error { return nil },
	}
}

func execOnDB(t *testing.T, inst, stmt string) {
	t.Helper()
	db, err := schema.Open(filepath.Join(inst, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, err := db.Exec(stmt); err != nil {
		t.Fatalf("exec %q: %v", stmt, err)
	}
}

func gateErrCode(t *testing.T, err error) (string, int) {
	t.Helper()
	var coded *cli.CodedError
	if !errors.As(err, &coded) {
		t.Fatalf("expected a CodedError, got %v", err)
	}
	return coded.Code, coded.Status
}

func firstLine(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	line, _, _ := strings.Cut(string(b), "\n")
	return line
}

func TestGatePassesACurrentInstance(t *testing.T) {
	inst := newInstance(t)
	res, err := Gate(context.Background(), inst, Mode{})
	if err != nil || res != (Result{}) {
		t.Fatalf("gate on a current instance: res=%+v err=%v, want zero/nil", res, err)
	}
}

func TestGateRefusesANewerDump(t *testing.T) {
	inst := newInstance(t)
	header := "-- selftracked dump schema_version=99 tasks=0 artifacts=0\n"
	if err := os.WriteFile(filepath.Join(inst, dumpFile), []byte(header), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := Gate(context.Background(), inst, Mode{})
	code, status := gateErrCode(t, err)
	if code != codeNeedsNewer || status != 2 {
		t.Fatalf("newer dump: code=%s status=%d, want %s/2", code, status, codeNeedsNewer)
	}

	// prime's mode surfaces the same condition non-fatally (§8.6/§11.1):
	// the gate passes and the verb's own report carries the flag.
	res, err := Gate(context.Background(), inst, Mode{SkipNewerRefusal: true})
	if err != nil || res != (Result{}) {
		t.Fatalf("prime mode on a newer dump: res=%+v err=%v, want zero/nil", res, err)
	}
}

func TestGateMigratesABehindDatabase(t *testing.T) {
	inst := newInstance(t)
	syntheticBump(t)

	res, err := Gate(context.Background(), inst, Mode{Migrate: true})
	if err != nil {
		t.Fatalf("gate: %v", err)
	}
	if !res.Migrated || res.From != cv || res.To != nv || res.Healed {
		t.Fatalf("result = %+v, want Migrated From=%d To=%d", res, cv, nv)
	}
	uv, err := readUserVersion(context.Background(), filepath.Join(inst, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	if uv != nv {
		t.Fatalf("user_version after migration = %d, want %d", uv, nv)
	}
	// The §8.6 tail ran (no external change): header and sidecar follow.
	if got := firstLine(t, filepath.Join(inst, dumpFile)); !strings.Contains(got, "schema_version="+nvs) {
		t.Fatalf("dump header after re-dump: %q, want schema_version=%d", got, nv)
	}
	if !sidecarMatchesTracked(inst) {
		t.Fatal("sidecar does not match the re-dumped tracked dump")
	}
	// The migrated database still carries its data (the seeded meta
	// config rows survive the identity transform).
	db, err := schema.OpenRead(filepath.Join(inst, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var v string
	if err := db.QueryRow(`SELECT value FROM meta WHERE key = 'prime_cap'`).Scan(&v); err != nil || v != "20" {
		t.Fatalf("prime_cap after migration = %q err=%v, want 20", v, err)
	}
	if err := db.QueryRow(`SELECT value FROM meta WHERE key = 'schema_version'`).Scan(&v); err != nil || v != nvs {
		t.Fatalf("meta schema_version after migration = %q err=%v, want %d", v, err, nv)
	}
}

// TestGateRefusesRowsTheCurrentSchemaRefuses: a live database holding a value
// the current schema's rules refuse is its own source instance, so the
// refusal is coded, says the database is unchanged and names the release that
// can still correct the row.
func TestGateRefusesRowsTheCurrentSchemaRefuses(t *testing.T) {
	inst := newInstance(t)
	execOnDB(t, inst, `UPDATE meta SET value = '007' WHERE key = 'idle_days'`)
	syntheticBump(t)

	_, err := Gate(context.Background(), inst, Mode{Migrate: true})
	if code, status := gateErrCode(t, err); code != "refused" || status != 2 {
		t.Fatalf("code %q status %d, want refused 2", code, status)
	}
	for _, want := range []string{"the database is unchanged", "a strk release that compiles schema v" + cvs} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("the refusal lacks %q: %v", want, err)
		}
	}
	if uv, err := readUserVersion(context.Background(), filepath.Join(inst, dbFile)); err != nil || uv != cv {
		t.Fatalf("a refused migration changed the database: user_version %d (%v), want %d", uv, err, cv)
	}
}

// TestGateRefusesAnOlderSchemaOutsideMigrate pins the refusal every verb
// but migrate meets (amendment a-schema-bump-is-an-explicit-act): a
// database behind the binary, and §8.4's branch-(5) state, are refused
// needs-migration at exit 2 with strk migrate as the hint, and nothing is
// rewritten.
func TestGateRefusesAnOlderSchemaOutsideMigrate(t *testing.T) {
	inst := newInstance(t)
	syntheticBump(t)
	_, err := Gate(context.Background(), inst, Mode{})
	if code, status := gateErrCode(t, err); code != codeNeedsMigration || status != 2 {
		t.Fatalf("behind database: code %q status %d, want %q 2", code, status, codeNeedsMigration)
	}
	var coded *cli.CodedError
	if !errors.As(err, &coded) || coded.Hint != "strk migrate" {
		t.Fatalf("the refusal must hint strk migrate: %+v", coded)
	}
	if uv, _ := readUserVersion(context.Background(), filepath.Join(inst, dbFile)); uv != cv {
		t.Fatalf("a refused gate migrated: user_version %d", uv)
	}

	execOnDB(t, inst, "UPDATE meta SET value = '"+nvs+"' WHERE key = 'schema_version'")
	execOnDB(t, inst, "PRAGMA user_version = "+nvs)
	before := firstLine(t, filepath.Join(inst, dumpFile))
	_, err = Gate(context.Background(), inst, Mode{})
	if code, _ := gateErrCode(t, err); code != codeNeedsMigration {
		t.Fatalf("branch (5): code %q, want %q", code, codeNeedsMigration)
	}
	if !errors.As(err, &coded) || coded.Hint != "strk migrate" {
		t.Fatalf("branch (5): the refusal must hint strk migrate: %+v", coded)
	}
	if got := firstLine(t, filepath.Join(inst, dumpFile)); got != before {
		t.Fatalf("a refused gate re-dumped: %q", got)
	}
}

func TestGateStaysDBSideWhenDiverged(t *testing.T) {
	inst := newInstance(t)
	syntheticBump(t)
	// An external change: the tracked dump moved under this DB (§8.4).
	tampered := []byte("-- selftracked dump schema_version=" + cvs + " tasks=0 artifacts=0\n-- pulled change\n")
	if err := os.WriteFile(filepath.Join(inst, dumpFile), tampered, 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := Gate(context.Background(), inst, Mode{Migrate: true})
	if err != nil {
		t.Fatalf("gate: %v", err)
	}
	if !res.Migrated || res.From != cv || res.To != nv {
		t.Fatalf("result = %+v, want a v%d→v%d migration", res, cv, nv)
	}
	// Branch (6): DB-side only — nothing may overwrite a pulled dump.
	b, err := os.ReadFile(filepath.Join(inst, dumpFile))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != string(tampered) {
		t.Fatal("the migration rewrote a tracked dump it saw as externally changed")
	}
	uv, err := readUserVersion(context.Background(), filepath.Join(inst, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	if uv != nv {
		t.Fatalf("user_version = %d, want %d (migration itself must land)", uv, nv)
	}
}

// TestGateStaysDBSideWhenTheDumpIsMissing: a missing tracked dump matches no
// sidecar, so the migration stays in the database and writes no dump (§8.4).
func TestGateStaysDBSideWhenTheDumpIsMissing(t *testing.T) {
	inst := newInstance(t)
	syntheticBump(t)
	dumpPath := filepath.Join(inst, dumpFile)
	if err := os.Remove(dumpPath); err != nil {
		t.Fatal(err)
	}

	res, err := Gate(context.Background(), inst, Mode{Migrate: true})
	if err != nil {
		t.Fatalf("gate: %v", err)
	}
	if !res.Migrated || res.Redumped {
		t.Fatalf("result = %+v, want a migration of the database only", res)
	}
	if _, err := os.Stat(dumpPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the migration wrote a dump where there was none (stat: %v)", err)
	}
	if uv, err := readUserVersion(context.Background(), filepath.Join(inst, dbFile)); err != nil || uv != nv {
		t.Fatalf("user_version = %d (%v), want %d", uv, err, nv)
	}
}

// TestTheSwapIsJournalledAsAFileWrite is §6.1's `wrote_file` for the one
// migration write no other writer reports: on branch (6) the tracked dump is
// left alone, so the only file the migration writes is the database it
// swaps in, and that swap alone must set the marker. No row is committed.
func TestTheSwapIsJournalledAsAFileWrite(t *testing.T) {
	inst := newInstance(t)
	syntheticBump(t)
	tampered := []byte("-- selftracked dump schema_version=" + cvs + " tasks=0 artifacts=0\n-- pulled change\n")
	if err := os.WriteFile(filepath.Join(inst, dumpFile), tampered, 0o644); err != nil {
		t.Fatal(err)
	}
	telemetry.ResetPublished()
	t.Cleanup(telemetry.ResetPublished)

	res, err := Gate(context.Background(), inst, Mode{Migrate: true})
	if err != nil || !res.Migrated {
		t.Fatalf("gate: res=%+v err=%v, want a migration", res, err)
	}
	b, err := os.ReadFile(filepath.Join(inst, dumpFile))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != string(tampered) {
		t.Fatal("the dump was rewritten, so this case no longer isolates the swap")
	}
	if row, file := telemetry.PublishedWrites(); row || !file {
		t.Fatalf("wrote_row %v, wrote_file %v; want false, true", row, file)
	}
}

func TestGateHealsBranchFiveResidue(t *testing.T) {
	inst := newInstance(t)
	syntheticBump(t)
	// A migration that crashed between the DB swap and its re-dump: the
	// database is current, the tracked dump and its sidecar still agree
	// on the old version (§8.4 branch (5)).
	execOnDB(t, inst, "UPDATE meta SET value = '"+nvs+"' WHERE key = 'schema_version'")
	execOnDB(t, inst, "PRAGMA user_version = "+nvs)

	res, err := Gate(context.Background(), inst, Mode{Migrate: true})
	if err != nil {
		t.Fatalf("gate: %v", err)
	}
	if !res.Healed || res.From != cv || res.To != nv || res.Migrated {
		t.Fatalf("result = %+v, want Healed From=%d To=%d", res, cv, nv)
	}
	if got := firstLine(t, filepath.Join(inst, dumpFile)); !strings.Contains(got, "schema_version="+nvs) {
		t.Fatalf("dump header after heal: %q, want schema_version=%d", got, nv)
	}
	if !sidecarMatchesTracked(inst) {
		t.Fatal("sidecar does not match the healed dump")
	}

	// Idempotence: the healed state passes the gate silently.
	res, err = Gate(context.Background(), inst, Mode{Migrate: true})
	if err != nil || res != (Result{}) {
		t.Fatalf("gate after heal: res=%+v err=%v, want zero/nil", res, err)
	}
}

func TestGateLeavesBranchFiveAloneWhenDiverged(t *testing.T) {
	inst := newInstance(t)
	syntheticBump(t)
	execOnDB(t, inst, "UPDATE meta SET value = '"+nvs+"' WHERE key = 'schema_version'")
	execOnDB(t, inst, "PRAGMA user_version = "+nvs)
	before := []byte("-- selftracked dump schema_version=" + cvs + " tasks=0 artifacts=0\n-- pulled change\n")
	if err := os.WriteFile(filepath.Join(inst, dumpFile), before, 0o644); err != nil {
		t.Fatal(err)
	}

	// Residue plus divergence: the heal must not touch a dump the sidecar
	// does not vouch for.
	res, err := Gate(context.Background(), inst, Mode{})
	if err != nil || res != (Result{}) {
		t.Fatalf("gate: res=%+v err=%v, want zero/nil (reconcile-first state)", res, err)
	}
	b, err := os.ReadFile(filepath.Join(inst, dumpFile))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != string(before) {
		t.Fatal("the gate rewrote a diverged tracked dump")
	}
}

func TestGateRefusesWithoutATransformChain(t *testing.T) {
	inst := newInstance(t)
	// user_version 0: a database this binary cannot have created — no
	// registered chain leaves it (the registry is empty at v0).
	execOnDB(t, inst, `PRAGMA user_version = 0`)

	_, err := Gate(context.Background(), inst, Mode{})
	code, status := gateErrCode(t, err)
	if code != "no-transform" || status != 2 {
		t.Fatalf("code=%s status=%d, want no-transform/2", code, status)
	}
}

// TestGateNamesTheRepairForAnEmptyDatabase: a database file of zero bytes
// is what an unfinished init leaves. The refusal keeps its code and
// names the repair — init when there is no dump to rebuild from, and the
// runnable load --force, as the hint too, when there is one. A file with
// content keeps the general message: it may be another application's.
func TestGateNamesTheRepairForAnEmptyDatabase(t *testing.T) {
	inst := newInstance(t)
	dbPath := filepath.Join(inst, dbFile)
	if err := os.Truncate(dbPath, 0); err != nil {
		t.Fatal(err)
	}

	_, err := Gate(context.Background(), inst, Mode{})
	var coded *cli.CodedError
	if !errors.As(err, &coded) {
		t.Fatalf("expected a CodedError, got %v", err)
	}
	if coded.Code != "no-transform" || coded.Status != 2 {
		t.Fatalf("code=%s status=%d, want no-transform/2", coded.Code, coded.Status)
	}
	if !strings.Contains(coded.Message, "is empty (zero bytes)") ||
		!strings.Contains(coded.Message, "strk load --force") || coded.Hint != "strk load --force" {
		t.Fatalf("with a dump beside it the refusal must name load --force, as the hint too; got %q, hint %q",
			coded.Message, coded.Hint)
	}

	if err := os.Remove(filepath.Join(inst, dumpFile)); err != nil {
		t.Fatal(err)
	}
	_, err = Gate(context.Background(), inst, Mode{})
	if !errors.As(err, &coded) {
		t.Fatalf("expected a CodedError, got %v", err)
	}
	if coded.Code != "no-transform" || !strings.Contains(coded.Message, "remove the file and run strk init") ||
		coded.Hint != "" {
		t.Fatalf("with no dump the refusal must name removing the file and init, with no hint; got %q, hint %q",
			coded.Message, coded.Hint)
	}

	// load's mode skips the comparison, so load --force stays reachable.
	if _, err := Gate(context.Background(), inst, Mode{SkipMigration: true}); err != nil {
		t.Fatalf("load's mode must pass the gate over an empty database: %v", err)
	}
}

// TestGateCallsOnlyARegularFileEmpty: the repair the empty-database refusal
// names is for a regular file of zero bytes. A database path that resolves
// to something else of size zero — here a link to the null device — keeps
// the general refusal and is never told it is an empty database.
func TestGateCallsOnlyARegularFileEmpty(t *testing.T) {
	inst := newInstance(t)
	dbPath := filepath.Join(inst, dbFile)
	if err := os.Remove(dbPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(os.DevNull, dbPath); err != nil {
		t.Skipf("symbolic links are unavailable here: %v", err)
	}
	info, err := os.Stat(dbPath)
	if err != nil || info.Mode().IsRegular() || info.Size() != 0 {
		t.Skipf("the null device is not a non-regular file of size zero here (info %v, err %v)", info, err)
	}

	_, err = Gate(context.Background(), inst, Mode{})
	var coded *cli.CodedError
	if !errors.As(err, &coded) {
		t.Fatalf("expected a CodedError, got %v", err)
	}
	if strings.Contains(coded.Message, "is empty (zero bytes)") {
		t.Fatalf("a link to the null device was called an empty database: %q", coded.Message)
	}
}

// TestGateKeepsTheDriverErrorForADamagedDatabase: a file that starts with
// SQLite's header is a database even where its version cannot be read, so the
// refusal is the driver's own error and never the one that calls the file no
// database and names load --force over it.
func TestGateKeepsTheDriverErrorForADamagedDatabase(t *testing.T) {
	inst := newInstance(t)
	const pageSize = 4096
	damaged := sqliteMagic + strings.Repeat("\xff", pageSize-len(sqliteMagic))
	if err := os.WriteFile(filepath.Join(inst, dbFile), []byte(damaged), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := Gate(context.Background(), inst, Mode{})
	if err == nil {
		t.Fatal("a damaged database passed the gate")
	}
	var coded *cli.CodedError
	if errors.As(err, &coded) || strings.Contains(err.Error(), "is not a SQLite database") {
		t.Fatalf("a file with SQLite's header was called no database: %v", err)
	}
	if !strings.HasPrefix(err.Error(), "migrate: user_version: ") {
		t.Fatalf("err = %v, want the driver's error from the version read", err)
	}
}

func TestGateRefusesAnInterruptedMigration(t *testing.T) {
	inst := newInstance(t)
	execOnDB(t, inst, `PRAGMA user_version = -1`)

	_, err := Gate(context.Background(), inst, Mode{})
	code, status := gateErrCode(t, err)
	if code != codeInterrupted || status != 2 {
		t.Fatalf("code=%s status=%d, want %s/2", code, status, codeInterrupted)
	}

	// load is the recovery that refusal names: its mode must pass the
	// gate so load --force can rebuild from the tracked dump.
	res, err := Gate(context.Background(), inst, Mode{SkipMigration: true})
	if err != nil || res != (Result{}) {
		t.Fatalf("load mode on a sentinel: res=%+v err=%v, want zero/nil", res, err)
	}
}

func TestGateRefusesBusy(t *testing.T) {
	inst := newInstance(t)
	syntheticBump(t)
	busyTimeoutMS = 100
	t.Cleanup(func() { busyTimeoutMS = 5000 })

	// Another process's lock, held across the gate's whole attempt.
	holder, err := schema.OpenWrite(filepath.Join(inst, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = holder.Close() }()
	ctx := context.Background()
	conn, err := holder.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}

	_, err = Gate(ctx, inst, Mode{Migrate: true})
	code, status := gateErrCode(t, err)
	if code != "busy" || status != 2 {
		t.Fatalf("code=%s status=%d, want busy/2", code, status)
	}
	if _, err := conn.ExecContext(ctx, "ROLLBACK"); err != nil {
		t.Fatal(err)
	}
}

// TestGateRaceOneWinner runs the §8.6 escalation race for real: two
// concurrent gates, one instance. Exactly one migrates; the other either
// proceeds silently (it saw the winner's outcome) or refuses with the
// retryable migration-interrupted message (it woke inside the winner's
// close→rename gap). Nothing else is legal.
func TestGateRaceOneWinner(t *testing.T) {
	inst := newInstance(t)
	syntheticBump(t)

	type outcome struct {
		res Result
		err error
	}
	results := make(chan outcome, 2)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range 2 {
		wg.Go(func() {
			<-start
			res, err := Gate(context.Background(), inst, Mode{Migrate: true})
			results <- outcome{res, err}
		})
	}
	close(start)
	wg.Wait()
	close(results)

	migrations := 0
	for o := range results {
		switch {
		case o.err == nil && o.res.Migrated && o.res.From == cv && o.res.To == nv:
			migrations++
		case o.err == nil && o.res == (Result{}):
			// the loser proceeded after the winner
		default:
			var coded *cli.CodedError
			if errors.As(o.err, &coded) && coded.Code == codeInterrupted {
				continue // woke inside the swap gap; the message says retry
			}
			t.Fatalf("illegal race outcome: res=%+v err=%v", o.res, o.err)
		}
	}
	if migrations != 1 {
		t.Fatalf("%d migrations ran, want exactly 1", migrations)
	}
	uv, err := readUserVersion(context.Background(), filepath.Join(inst, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	if uv != nv {
		t.Fatalf("final user_version = %d, want %d", uv, nv)
	}
	if got := firstLine(t, filepath.Join(inst, dumpFile)); !strings.Contains(got, "schema_version="+nvs) {
		t.Fatalf("final dump header: %q, want schema_version=%d", got, nv)
	}
}

func TestGatePassesWhereNoInstanceExists(t *testing.T) {
	res, err := Gate(context.Background(), filepath.Join(t.TempDir(), ".selftracked"), Mode{})
	if err != nil || res != (Result{}) {
		t.Fatalf("gate without an instance: res=%+v err=%v, want zero/nil", res, err)
	}
}

func TestLoserOutcomeInterpretsTheMark(t *testing.T) {
	inst := newInstance(t)
	syntheticBump(t)
	ctx := context.Background()
	dbPath := filepath.Join(inst, dbFile)

	// cur == currentVersion: the winner migrated while we waited.
	if err := loserOutcome(ctx, dbPath, nv); err != nil {
		t.Fatalf("cur=current: err=%v, want nil", err)
	}
	// cur is the sentinel and a fresh open still sees it: interrupted.
	execOnDB(t, inst, `PRAGMA user_version = -1`)
	err := loserOutcome(ctx, dbPath, -1)
	code, _ := gateErrCode(t, err)
	if code != codeInterrupted {
		t.Fatalf("sentinel persisting: code=%s, want %s", code, codeInterrupted)
	}
	// cur is the sentinel but the path now shows the winner's file.
	execOnDB(t, inst, "PRAGMA user_version = "+nvs)
	if err := loserOutcome(ctx, dbPath, -1); err != nil {
		t.Fatalf("sentinel then renamed: err=%v, want nil", err)
	}
}

// TestPrimeRefusesAndMigrateMigrates drives the full chain a session start
// would (amendment a-schema-bump-is-an-explicit-act): prime meets a
// database behind the binary and is refused needs-migration at exit 2,
// naming strk migrate and the team consequence, with the database left
// unmigrated; migrate then migrates and re-dumps with the §8.6 notice on
// stderr and its line on stdout, and the next prime passes with no
// migrated field.
func TestPrimeRefusesAndMigrateMigrates(t *testing.T) {
	inst := newInstance(t)
	syntheticBump(t)
	t.Chdir(filepath.Dir(inst))
	reg := chainRegistry(t)

	var stdout, stderr strings.Builder
	env := &cli.Env{Stdout: &stdout, Stderr: &stderr}
	if code := cli.Run(reg, env, []string{primeVerbName, "--json"}); code != 2 {
		t.Fatalf("prime over a behind database exited %d, want 2; stderr: %s", code, stderr.String())
	}
	wants := []string{`"needs-migration"`, `"hint":"strk migrate"`, "every teammate needs this strk or newer"}
	for _, want := range wants {
		if !strings.Contains(stderr.String(), want) {
			t.Fatalf("the refusal lacks %s: %s", want, stderr.String())
		}
	}
	if uv, err := readUserVersion(context.Background(), filepath.Join(inst, dbFile)); err != nil || uv != cv {
		t.Fatalf("a refused prime migrated: user_version %d (%v), want %d", uv, err, cv)
	}

	stdout.Reset()
	stderr.Reset()
	if code := cli.Run(reg, env, []string{"migrate"}); code != 0 {
		t.Fatalf("migrate exited %d, stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), fmt.Sprintf("schema migrated v%d→v%d", cv, nv)) {
		t.Fatalf("stderr lacks the §8.6 notice: %q", stderr.String())
	}
	want := fmt.Sprintf("migrated: schema v%d→v%d — %s", cv, nv, migratedConsequence)
	if !strings.Contains(stdout.String(), want) {
		t.Fatalf("migrate's line = %q, want %q", stdout.String(), want)
	}
	if got := firstLine(t, filepath.Join(inst, dumpFile)); !strings.Contains(got, "schema_version="+nvs) {
		t.Fatalf("dump header after migrate: %q, want schema_version=%d", got, nv)
	}

	stdout.Reset()
	stderr.Reset()
	if code := cli.Run(reg, env, []string{primeVerbName, "--json"}); code != 0 {
		t.Fatalf("prime after migrate exited %d, stderr: %s", code, stderr.String())
	}
	if strings.Contains(stdout.String(), `"migrated"`) {
		t.Fatalf("prime reports a migrated field: %s", stdout.String())
	}

	stdout.Reset()
	if code := cli.Run(reg, env, []string{"migrate", "--json"}); code != 0 {
		t.Fatalf("a second migrate exited %d", code)
	}
	if !strings.Contains(stdout.String(), fmt.Sprintf(`{"action":"none","from":%d,"to":%d}`, nv, nv)) {
		t.Fatalf("a second migrate must report nothing to migrate: %s", stdout.String())
	}
}

// chainRegistry registers prime and migrate behind the real CLI gate.
func chainRegistry(t *testing.T) *cli.Registry {
	t.Helper()
	reg := &cli.Registry{}
	for _, v := range []cli.Verb{verb.PrimeVerb(), Verb()} {
		if err := reg.Register(v); err != nil {
			t.Fatal(err)
		}
	}
	old := cli.VersionGate
	cli.VersionGate = CLIGate
	t.Cleanup(func() { cli.VersionGate = old })
	return reg
}

func TestGateModeSkipsMigrationForLoad(t *testing.T) {
	inst := newInstance(t)
	syntheticBump(t)

	res, err := Gate(context.Background(), inst, Mode{SkipMigration: true})
	if err != nil || res != (Result{}) {
		t.Fatalf("load mode: res=%+v err=%v, want zero/nil", res, err)
	}
	uv, err := readUserVersion(context.Background(), filepath.Join(inst, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	if uv != cv {
		t.Fatalf("load mode migrated anyway: user_version = %d, want %d", uv, cv)
	}
}

// TestEveryTelemetrySubLeavesTheDatabaseAlone is amendment
// the-telemetry-verb-never-migrates: every sub the telemetry verb registers,
// enumerated from the verb so a new one is covered, runs through the
// dispatcher and CLIGate against a database behind the binary that no
// process may read. The gate must neither migrate nor open it, and no sub
// may need it: a sub that opens the database and reports the failure exits
// 2 here. A sub that opened it and swallowed the error would still pass.
func TestEveryTelemetrySubLeavesTheDatabaseAlone(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a file's mode bits do not refuse reading it on Windows")
	}
	inst := newInstance(t)
	syntheticBump(t)
	t.Chdir(filepath.Dir(inst))

	telemetryVerb := verb.TelemetryVerb()
	reg := &cli.Registry{}
	if err := reg.Register(telemetryVerb); err != nil {
		t.Fatal(err)
	}
	old := cli.VersionGate
	cli.VersionGate = CLIGate
	t.Cleanup(func() { cli.VersionGate = old })

	dbPath := filepath.Join(inst, dbFile)
	if err := os.Chmod(dbPath, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dbPath, 0o600) })

	for _, sub := range telemetryVerb.Subs {
		if len(sub.Help.Examples) == 0 {
			t.Fatalf("telemetry %s declares no help example to run", sub.Name)
		}
		args := strings.Fields(sub.Help.Examples[0].Cmd)[1:]
		t.Run(sub.Name, func(t *testing.T) {
			var stdout, stderr strings.Builder
			if code := cli.Run(reg, &cli.Env{Stdout: &stdout, Stderr: &stderr}, args); code == 2 {
				t.Fatalf("%v exited 2 against an unreadable database: %s", args, stderr.String())
			}
			if strings.Contains(stderr.String(), "schema migrated") {
				t.Fatalf("%v migrated the database: %s", args, stderr.String())
			}
		})
	}

	if err := os.Chmod(dbPath, 0o600); err != nil {
		t.Fatal(err)
	}
	uv, err := readUserVersion(context.Background(), dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if uv != cv {
		t.Fatalf("user_version after the telemetry subs = %d, want %d", uv, cv)
	}
}

// TestTelemetryPassesOverAPersistingMark: the mark refuses every verb but
// load and telemetry (§8.6); telemetry never reads user_version, so the
// mark cannot stop it.
func TestTelemetryPassesOverAPersistingMark(t *testing.T) {
	inst := newInstance(t)
	execOnDB(t, inst, `PRAGMA user_version = -1`)
	t.Chdir(filepath.Dir(inst))

	env := &cli.Env{Stdout: &strings.Builder{}, Stderr: &strings.Builder{}}
	if err := CLIGate(env, "telemetry"); err != nil {
		t.Fatalf("telemetry's gate refused on a persisting mark: %v", err)
	}
	code, status := gateErrCode(t, CLIGate(env, primeVerbName))
	if status != 2 || code == "" {
		t.Fatalf("prime's gate on a persisting mark: code %q status %d, want a refusal at 2", code, status)
	}
}

// A second consecutive migration attempt after a completed one must be a
// no-op — the gate is idempotent by state, not by memory.
func TestGateIsIdempotentAfterAMigration(t *testing.T) {
	inst := newInstance(t)
	syntheticBump(t)
	if _, err := Gate(context.Background(), inst, Mode{Migrate: true}); err != nil {
		t.Fatal(err)
	}
	res, err := Gate(context.Background(), inst, Mode{Migrate: true})
	if err != nil || res != (Result{}) {
		t.Fatalf("second gate: res=%+v err=%v, want zero/nil", res, err)
	}
}

// The forward-only refusal must fire even when only the DB is ahead of
// the binary (fail closed on an unknown schema, §8.6's spirit).
func TestGateRefusesADatabaseAheadOfTheBinary(t *testing.T) {
	inst := newInstance(t)
	execOnDB(t, inst, `PRAGMA user_version = 9`)

	_, err := Gate(context.Background(), inst, Mode{})
	code, status := gateErrCode(t, err)
	if code != codeNeedsNewer || status != 2 {
		t.Fatalf("code=%s status=%d, want %s/2", code, status, codeNeedsNewer)
	}
}

// TestMigrationCommutesAcrossSources is §8.6's commutativity claim run
// against the synthetic chain: migrating via the live DB (the gate) and
// via the dump (the load door's engine) must produce byte-identical
// serializations, asserted at events_archived_through = 0 — the only v0
// state.
func TestMigrationCommutesAcrossSources(t *testing.T) {
	inst := newInstance(t)
	dumpText, err := os.ReadFile(filepath.Join(inst, dumpFile))
	if err != nil {
		t.Fatal(err)
	}
	syntheticBump(t)
	ctx := context.Background()

	// Source A: the live database, through the gate.
	if _, err := Gate(ctx, inst, Mode{Migrate: true}); err != nil {
		t.Fatal(err)
	}
	viaDB := serializeDB(t, filepath.Join(inst, dbFile))

	// Source B: the same state's dump, through the parse→chain→build
	// engine the load door runs.
	parsed, err := load.Parse(dumpText)
	if err != nil {
		t.Fatal(err)
	}
	d, err := load.MigrateCorpus(load.CorpusFromDump(parsed), cv, nv, dump.TableOrder())
	if err != nil {
		t.Fatal(err)
	}
	built, err := load.Build(ctx, t.TempDir(), d)
	if err != nil {
		t.Fatal(err)
	}
	viaDump := serializeDB(t, built)

	if viaDB != viaDump {
		t.Fatalf("migration does not commute:\nvia live DB:\n%s\nvia dump:\n%s", viaDB, viaDump)
	}
}

func serializeDB(t *testing.T, dbPath string) string {
	t.Helper()
	db, err := schema.OpenRead(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	text, err := dump.Serialize(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

// TestPrimeRefusesBranchFiveAndMigrateReDumps drives §8.4 branch (5)
// through the session-start chain (amendment
// a-schema-bump-is-an-explicit-act): prime is refused needs-migration with
// a message naming the state and both of its causes and no crash (#412),
// the dump untouched; migrate re-dumps with the notice on stderr and the
// sidecar follows.
func TestPrimeRefusesBranchFiveAndMigrateReDumps(t *testing.T) {
	inst := newInstance(t)
	syntheticBump(t)
	execOnDB(t, inst, "UPDATE meta SET value = '"+nvs+"' WHERE key = 'schema_version'")
	execOnDB(t, inst, "PRAGMA user_version = "+nvs)
	t.Chdir(filepath.Dir(inst))
	reg := chainRegistry(t)

	var stdout, stderr strings.Builder
	env := &cli.Env{Stdout: &stdout, Stderr: &stderr}
	if code := cli.Run(reg, env, []string{primeVerbName, "--json"}); code != 2 {
		t.Fatalf("prime over branch (5) exited %d, want 2; stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), `"needs-migration"`) ||
		!strings.Contains(stderr.String(), "a load of an older dump or a migration cut before its re-dump") ||
		strings.Contains(stderr.String(), "crash residue") {
		t.Fatalf("the refusal must be needs-migration naming both causes and no crash: %q", stderr.String())
	}
	if got := firstLine(t, filepath.Join(inst, dumpFile)); strings.Contains(got, "schema_version="+nvs) {
		t.Fatalf("a refused prime re-dumped: %q", got)
	}

	stdout.Reset()
	stderr.Reset()
	if code := cli.Run(reg, env, []string{"migrate"}); code != 0 {
		t.Fatalf("migrate exited %d, stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "re-dump completed") ||
		!strings.Contains(stdout.String(), "re-dumped: schema v"+nvs) {
		t.Fatalf("migrate must report the re-dump: stdout %q stderr %q", stdout.String(), stderr.String())
	}
	if got := firstLine(t, filepath.Join(inst, dumpFile)); !strings.Contains(got, "schema_version="+nvs) {
		t.Fatalf("dump header after the re-dump: %q, want schema_version=%d", got, nv)
	}
	if !sidecarMatchesTracked(inst) {
		t.Fatal("sidecar does not match the re-dumped dump")
	}
}

// TestSwapFailureRestoresTheMark proves the non-destructive recovery: if
// the rename cannot land, the old database — still intact at its path —
// is un-marked back to its pre-migration version, so the next verb
// simply re-migrates instead of refusing forever toward a
// data-discarding load --force (an S11 close-review finding).
func TestSwapFailureRestoresTheMark(t *testing.T) {
	inst := newInstance(t)
	syntheticBump(t)
	ctx := context.Background()
	dbPath := filepath.Join(inst, dbFile)

	db, err := schema.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := acquireExclusive(ctx, conn); err != nil {
		t.Fatal(err)
	}

	// A built file that vanished makes the rename fail while the old
	// database stays intact at dbPath — the exact recovery scenario.
	missingBuilt := filepath.Join(inst, "db.sqlite.load-gone")
	err = swapAndRelease(ctx, conn, db, missingBuilt, dbPath, cv)
	if err == nil {
		t.Fatal("swapAndRelease with a missing built file must fail")
	}
	if !strings.Contains(err.Error(), "left unchanged") {
		t.Fatalf("err = %v, want the state-restored message", err)
	}
	uv, err := readUserVersion(ctx, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if uv != cv {
		t.Fatalf("user_version = %d, want %d (the mark restored)", uv, cv)
	}
	// And the instance is fully operational again: the gate simply
	// migrates on the next invocation.
	res, err := Gate(ctx, inst, Mode{Migrate: true})
	if err != nil || !res.Migrated {
		t.Fatalf("gate after restore: res=%+v err=%v, want a clean migration", res, err)
	}
}

// TestGateRefusalNamesTheSinceRelease: the forward-only refusal names the
// release the header's `since` field carries, and the bare instruction when
// the header carries none (§8.1, §8.6; amendment
// schema-migration-is-honest-and-self-describing, #412).
func TestGateRefusalNamesTheSinceRelease(t *testing.T) {
	inst := newInstance(t)
	write := func(header string) {
		if err := os.WriteFile(filepath.Join(inst, dumpFile), []byte(header), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("-- selftracked dump schema_version=99 tasks=0 artifacts=0 since=9.9.9 body_sha256=x\n")
	_, err := Gate(context.Background(), inst, Mode{})
	const named = "upgrade strk to 9.9.9 or newer, the release that introduced this schema"
	if err == nil || !strings.Contains(err.Error(), named) {
		t.Fatalf("refusal does not name the release: %v", err)
	}
	write("-- selftracked dump schema_version=99 tasks=0 artifacts=0\n")
	_, err = Gate(context.Background(), inst, Mode{})
	if err == nil || !strings.Contains(err.Error(), "— upgrade strk (§8.6") || strings.Contains(err.Error(), "or newer") {
		t.Fatalf("without a since field the refusal must give the bare instruction: %v", err)
	}
}

// TestCLIGateLetsUninstallPassANewerDump (amendment
// exit-has-a-verb-and-the-trail-keeps-a-prefix, #419): the verb of leaving
// runs neither comparison — a tracked dump newer than this binary, the
// state an older binary meets after a teammate's upgrade, must not stop a
// clone from leaving, and no migration runs for it either.
func TestCLIGateLetsUninstallPassANewerDump(t *testing.T) {
	inst := newInstance(t)
	header := "-- selftracked dump schema_version=99 tasks=0 artifacts=0\n"
	if err := os.WriteFile(filepath.Join(inst, dumpFile), []byte(header), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Dir(inst))
	var stderr strings.Builder
	if err := CLIGate(&cli.Env{Stdout: &strings.Builder{}, Stderr: &stderr}, "uninstall"); err != nil {
		t.Fatalf("uninstall's gate refused a newer dump: %v", err)
	}
	if err := CLIGate(&cli.Env{Stdout: &strings.Builder{}, Stderr: &stderr}, "list"); err == nil {
		t.Fatal("a read verb's gate must still refuse the newer dump")
	}
}

// TestReportNamesEveryOutcome pins migrate's line per gate outcome
// (amendment a-schema-bump-is-an-explicit-act): a database-only migration
// and a later run over the still-older, diverged dump never claim the dump
// was rewritten or that nothing is left.
func TestReportNamesEveryOutcome(t *testing.T) {
	cases := []struct {
		res     Result
		headerV int
		action  string
		want    string
	}{
		{Result{Migrated: true, Redumped: true, From: 1, To: 2}, 2, "migrated", "migrated: schema v1→v2 — "},
		{Result{Migrated: true, From: 1, To: 2}, 1, "migrated-database-only", "the database only"},
		{Result{Healed: true, From: 1, To: 2}, 2, "re-dumped", "re-dumped: schema v2 — "},
		{Result{}, currentVersion - 1, "none", "this run did not rewrite it"},
		{Result{}, currentVersion, "none", "nothing to migrate: the database is at schema"},
	}
	for _, c := range cases {
		out, line := report(c.res, c.headerV)
		if out.Action != c.action || !strings.Contains(line, c.want) {
			t.Errorf("report(%+v, %d) = %q %q, want %q containing %q", c.res, c.headerV, out.Action, line, c.action, c.want)
		}
		if out.From == 0 {
			t.Errorf("report(%+v, %d) names no version it started from: %+v", c.res, c.headerV, out)
		}
	}
}
