package verify_test

import (
	"context"
	"database/sql"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite" // the raw, FK-off connection the Stage-0 fixture needs

	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/rules"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/state"
	"github.com/Spoloborota/selftracked/internal/verify"
)

// harness is a fresh tracker in a temp git repo: .selftracked/db.sqlite
// created, a matching dump written, ready to seed pathological state.
type harness struct {
	t    *testing.T
	root string
	dir  string
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	root := t.TempDir()
	git(t, root, "init")
	dir := filepath.Join(root, ".selftracked")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	h := &harness{t: t, root: root, dir: dir}
	h.withDB(func(db *sql.DB) {
		if err := schema.Create(context.Background(), db); err != nil {
			t.Fatal(err)
		}
	})
	h.regen()
	return h
}

// withDB opens the tracker with the production posture (FKs on), runs fn,
// and closes — so no handle is held open across a verify call.
func (h *harness) withDB(fn func(db *sql.DB)) {
	h.t.Helper()
	db, err := schema.Open(filepath.Join(h.dir, "db.sqlite"))
	if err != nil {
		h.t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	fn(db)
}

// exec runs one statement with FKs enforced (the normal write path).
func (h *harness) exec(query string, args ...any) {
	h.t.Helper()
	h.withDB(func(db *sql.DB) {
		if _, err := db.ExecContext(context.Background(), query, args...); err != nil {
			h.t.Fatalf("seed %q: %v", query, err)
		}
	})
}

// execNoFK runs a statement on a raw connection with foreign keys OFF —
// the "foreign process wrote with FKs off" case Stage 0's foreign_key_check
// exists to catch (INV-010).
func (h *harness) execNoFK(query string) {
	h.t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(h.dir, "db.sqlite"))
	if err != nil {
		h.t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	// A bare sql.Open (no schema DSN) leaves foreign_keys at SQLite's OFF
	// default; pinning one connection keeps every statement on that same
	// FK-off connection rather than a pooled one that might differ.
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(context.Background(), query); err != nil {
		h.t.Fatalf("raw seed %q: %v", query, err)
	}
}

// regen rewrites dump.sql AND STATE.md from the live DB, so R1 (checks 1 and
// 3) stays green after a seed — a real tracker carries both, and R1 check 3
// (the folded R14, S8c) now asserts STATE.md byte-equals its render.
func (h *harness) regen() {
	h.t.Helper()
	h.withDB(func(db *sql.DB) {
		text, err := dump.Serialize(context.Background(), db)
		if err != nil {
			h.t.Fatal(err)
		}
		if err := dump.WriteFiles(h.dir, text); err != nil {
			h.t.Fatal(err)
		}
		stateMD, err := state.Render(context.Background(), db)
		if err != nil {
			h.t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(h.dir, "STATE.md"), stateMD, 0o644); err != nil {
			h.t.Fatal(err)
		}
	})
}

// verify runs the full or the --fast partition — the two this suite's
// several dozen call sites ask for. The third takes verifyIn, so a partition
// argument is spelled out where it matters and nowhere else.
func (h *harness) verify(fast bool) verify.Report {
	h.t.Helper()
	p := verify.Full
	if fast {
		p = verify.Fast
	}
	return h.verifyIn(p)
}

func (h *harness) verifyIn(p verify.Partition) verify.Report {
	h.t.Helper()
	rep, err := verify.Run(context.Background(), h.dir, p)
	if err != nil {
		h.t.Fatalf("verify.Run: %v", err)
	}
	return rep
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir}, args...)...)
	// Isolate from the machine's global/system git config — a global
	// core.hooksPath or includeIf would otherwise leak into R5/R11 tests.
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t",
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func hasRule(vs []rules.Violation, rule string) bool {
	for _, v := range vs {
		if v.Rule == rule {
			return true
		}
	}
	return false
}

// rulesNamed is every message a given rule emitted, in report order — the
// shape a test needs when one rule name carries several distinguishable
// findings and presence alone would not say which fired.
func rulesNamed(vs []rules.Violation, rule string) []string {
	var out []string
	for _, v := range vs {
		if v.Rule == rule {
			out = append(out, v.Message)
		}
	}
	return out
}

func mustRed(t *testing.T, rep verify.Report, rule string) {
	t.Helper()
	if !hasRule(rep.Red, rule) {
		t.Fatalf("expected red %s; red=%v advisory=%v", rule, rep.Red, rep.Advisory)
	}
}

func mustAdvisory(t *testing.T, rep verify.Report, rule string) {
	t.Helper()
	if !hasRule(rep.Advisory, rule) {
		t.Fatalf("expected advisory %s; red=%v advisory=%v", rule, rep.Red, rep.Advisory)
	}
}

// --- the green baseline: a consistent tracker has no red findings ---

func TestGreenTrackerNoRed(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	rep := h.verify(false)
	if len(rep.Red) != 0 {
		t.Fatalf("a fresh tracker must have no red findings; got %v", rep.Red)
	}
}

// --- Stage 0: foreign_key_check red while integrity_check passes (INV-544/010) ---

func TestStage0ForeignKeyCheck(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	// A dangling FK, insertable only with enforcement off. No R-rule reads
	// epic_artifacts, so foreign_key_check is the only thing that can fire.
	h.execNoFK(`INSERT INTO epic_artifacts (epic, artifact, role) VALUES ('ghost', 999, 'home')`)
	h.regen()
	rep := h.verify(false)
	mustRed(t, rep, "fk")
}

// --- R1: a dirty dump (DB changed, dump stale) is red (INV-291/350) ---

func TestR1DirtyDump(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	// A raw write with NO regen: the DB moved, the tracked dump did not.
	h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e', 'g', 'ACTIVE', '2000-01-01T00:00:00Z')`)
	rep := h.verify(false)
	mustRed(t, rep, "R1")
}

func TestR1TamperedDumpDoesNotReload(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	if err := os.WriteFile(filepath.Join(h.dir, "dump.sql"), []byte("PRAGMA evil;\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	rep := h.verify(false)
	mustRed(t, rep, "R1") // both check 1 (mismatch) and check 2 (won't parse) fire
}

// --- R1 check 3 (the folded R14): STATE.md byte-equals its render (INV-275/293) ---

// TestR1StateMdTamperRed: a STATE.md that no longer matches its render is a
// red R1 finding — the former standalone R14, now check 3.
func TestR1StateMdTamperRed(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	// A consistent tracker is green (the render matches the committed file).
	if hasRule(h.verify(false).Red, "R1") {
		t.Fatal("a consistent tracker must not fire R1")
	}
	// Hand-edit STATE.md so it drifts from the DB-derived render.
	if err := os.WriteFile(filepath.Join(h.dir, "STATE.md"), []byte("# tampered\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustRed(t, h.verify(false), "R1")
}

// TestR1SecondCopyRed: a generated root STATE.md beside the instance's file
// is the copy the resolver does not read — a red R1 finding on its own,
// even when the instance's file is stale (§9 stage 5, amendment
// `the-state-file-records-its-own-location`); a marker-less root file is
// the adopter's and is never named.
func TestR1SecondCopyRed(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	instance, err := os.ReadFile(filepath.Join(h.dir, "STATE.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(h.root, "STATE.md"), instance, 0o644); err != nil {
		t.Fatal(err)
	}
	rep := h.verify(false)
	mustRed(t, rep, "R1")
	if !hasMessage(rep.Red, "STATE.md is a generated STATE.md beside") ||
		!hasMessage(rep.Red, "remove the root copy (git rm if tracked), or git mv -f it over the instance's") {
		t.Fatalf("the root copy must be named as the one not read, with the remedy; got %+v", rep.Red)
	}
	// Stale instance file beside it: both findings, in one run.
	if err := os.WriteFile(filepath.Join(h.dir, "STATE.md"), []byte("# tampered\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep = h.verify(false)
	if !hasMessage(rep.Red, "is a generated STATE.md beside") || !hasMessage(rep.Red, "stale projection") {
		t.Fatalf("a stale instance file beside a root copy is two findings; got %+v", rep.Red)
	}
	// The adopter's own root file: never named.
	if err := os.WriteFile(filepath.Join(h.dir, "STATE.md"), instance, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(h.root, "STATE.md"), []byte("# My notes\n\nhand-written\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if rep := h.verify(false); hasRule(rep.Red, "R1") {
		t.Fatalf("a marker-less root file is the adopter's; got %+v", rep.Red)
	}
}

// TestR1RootLayoutRead: a generated STATE.md at the root alone is the
// layout stage's alternative, read by the resolver: green when it matches,
// red when it drifts.
func TestR1RootLayoutRead(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	if err := os.Rename(filepath.Join(h.dir, "STATE.md"), filepath.Join(h.root, "STATE.md")); err != nil {
		t.Fatal(err)
	}
	if rep := h.verify(false); hasRule(rep.Red, "R1") {
		t.Fatalf("a root-layout tracker must verify green; got %+v", rep.Red)
	}
	drifted := []byte("# Project state\n\nGenerated by `strk state`; tampered\n")
	if err := os.WriteFile(filepath.Join(h.root, "STATE.md"), drifted, 0o644); err != nil {
		t.Fatal(err)
	}
	rep := h.verify(false)
	mustRed(t, rep, "R1")
	if !hasMessage(rep.Red, "STATE.md does not match the database") {
		t.Fatalf("the root file must be the one judged; got %+v", rep.Red)
	}
}

// hasMessage reports whether any violation's message carries sub.
func hasMessage(vs []rules.Violation, sub string) bool {
	for _, v := range vs {
		if strings.Contains(v.Message, sub) {
			return true
		}
	}
	return false
}

// TestR1StateMdMissingRed: an absent STATE.md is red — the tracked projection
// is gone, which R1 check 3 treats as a violation, not an infra failure.
func TestR1StateMdMissingRed(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	if err := os.Remove(filepath.Join(h.dir, "STATE.md")); err != nil {
		t.Fatal(err)
	}
	mustRed(t, h.verify(false), "R1")
}

// TestR1StateCheckIsNotFast is the partition assertion: R1 check 3 is a
// serialization-bound rule (§7), so --fast skips it — a tampered STATE.md is
// invisible to the pre-commit path, which regenerates it right after anyway.
func TestR1StateCheckIsNotFast(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	if err := os.WriteFile(filepath.Join(h.dir, "STATE.md"), []byte("# tampered\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if hasRule(h.verify(true).Red, "R1") {
		t.Fatal("--fast must skip R1 (STATE.md check included)")
	}
}

// --- R2: a missing path root is red (INV-294) ---

func TestR2MissingRoot(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.exec(`INSERT INTO path_dictionary (class, scope, root) VALUES ('research', '', 'docs/research')`)
	h.regen()
	rep := h.verify(false)
	mustRed(t, rep, "R2")

	// Creating the root clears it.
	if err := os.MkdirAll(filepath.Join(h.root, "docs/research"), 0o750); err != nil {
		t.Fatal(err)
	}
	if hasRule(h.verify(false).Red, "R2") {
		t.Fatal("R2 must clear once the root exists")
	}
}

// --- R3: an unresolved non-archived artifact is red; archived/ephemeral exempt (INV-295) ---

func TestR3UnresolvedArtifact(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	if err := os.MkdirAll(filepath.Join(h.root, "docs/research"), 0o750); err != nil {
		t.Fatal(err)
	}
	h.exec(`INSERT INTO path_dictionary (class, scope, root) VALUES ('research', '', 'docs/research')`)
	h.exec(`INSERT INTO path_dictionary (class, scope, root, ephemeral) VALUES ('workdir', '', 'work', 1)`)
	if err := os.MkdirAll(filepath.Join(h.root, "work"), 0o750); err != nil {
		t.Fatal(err)
	}
	// A non-archived, non-ephemeral artifact pointing at a missing file.
	h.exec(`INSERT INTO artifacts (class, scope, relpath) VALUES ('research', '', 'gone.md')`)
	// An archived one and an ephemeral one must NOT be flagged.
	h.exec(`INSERT INTO artifacts (class, scope, relpath, archived) VALUES ('research', '', 'old.md', 1)`)
	h.exec(`INSERT INTO artifacts (class, scope, relpath) VALUES ('workdir', '', 'scratch')`)
	h.regen()
	rep := h.verify(false)
	mustRed(t, rep, "R3")
	if n := countRule(rep.Red, "R3"); n != 1 {
		t.Fatalf("only the live non-ephemeral artifact should flag; got %d R3 violations", n)
	}
}

// TestR3OutOfBoundRootReported pins R3's half of the §5.2 bound: an artifact
// whose class carries an out-of-bound root is reported as out-of-bound, not
// resolved and not passed over in silence. The trap is that `filepath.Join`
// demotes an absolute root onto the repository root, so the artifact of a
// `/var/tmp/legacy` class resolves to an existing `var/tmp/legacy/note.md`
// inside the repo — before the guard, R3 stat'ed that file, found it, and
// said nothing about a row R2 was calling a violation.
func TestR3OutOfBoundRootReported(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	// The demoted location, populated: the file R3 would otherwise find.
	if err := os.MkdirAll(filepath.Join(h.root, "var/tmp/legacy"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(h.root, "var/tmp/legacy/note.md"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Raw SQL is the only door left: the three writing verbs refuse such a
	// root, so this is the legacy row §5.2 names.
	h.exec(`INSERT INTO path_dictionary (class, scope, root) VALUES ('legacy', '', '/var/tmp/legacy')`)
	h.exec(`INSERT INTO artifacts (class, scope, relpath) VALUES ('legacy', '', 'note.md')`)
	h.regen()

	rep := h.verify(false)
	mustRed(t, rep, "R3")
	if n := countRule(rep.Red, "R3"); n != 1 {
		t.Fatalf("one artifact, one R3 finding; got %d", n)
	}
	msg := ruleMessages(rep.Red, "R3")[0]
	if !strings.Contains(msg, "out-of-bound root") || !strings.Contains(msg, "is absolute") {
		t.Fatalf("R3 must name the shape, not resolve: %q", msg)
	}
	if strings.Contains(msg, "does not resolve") {
		t.Fatalf("R3 reported the generic resolve failure for an out-of-bound root: %q", msg)
	}
	// The row itself is still R2's finding: the two rules speak about the
	// same defect from their own side, neither swallowing the other.
	mustRed(t, rep, "R2")
}

// TestR3InBoundRootStillResolves is the partition assertion: the guard is
// shape-triggered only, so an in-bound root keeps R3's existence semantics —
// present file green, missing file the generic finding.
func TestR3InBoundRootStillResolves(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	if err := os.MkdirAll(filepath.Join(h.root, "docs/research"), 0o750); err != nil {
		t.Fatal(err)
	}
	h.exec(`INSERT INTO path_dictionary (class, scope, root) VALUES ('research', '', 'docs/research')`)
	h.exec(`INSERT INTO artifacts (class, scope, relpath) VALUES ('research', '', 'gone.md')`)
	h.regen()
	msgs := ruleMessages(h.verify(false).Red, "R3")
	if len(msgs) != 1 || !strings.Contains(msgs[0], "does not resolve") {
		t.Fatalf("an in-bound root keeps the resolve finding; got %v", msgs)
	}
}

func ruleMessages(vs []rules.Violation, rule string) []string {
	var out []string
	for _, v := range vs {
		if v.Rule == rule {
			out = append(out, v.Message)
		}
	}
	return out
}

func countRule(vs []rules.Violation, rule string) int {
	n := 0
	for _, v := range vs {
		if v.Rule == rule {
			n++
		}
	}
	return n
}

// --- R4: a correction targeting a correction is red (INV-297) ---

func TestR4CorrectionChain(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e', 'g', 'ACTIVE', '2020-01-01T00:00:00Z')`)
	h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e', 'S1', 't', 'DONE')`)
	h.exec(`INSERT INTO worklog (epic, seq, story, date, state, commits) VALUES ('e', 1, 'S1', 'd', 'DONE', 'abc')`)
	h.exec(`INSERT INTO worklog (epic, seq, story, date, state, corrects) VALUES ('e', 2, 'S1', 'd', 'DONE', 1)`)
	// seq 3 corrects seq 2 — a correction of a correction: the no-chain backstop.
	h.exec(`INSERT INTO worklog (epic, seq, story, date, state, corrects) VALUES ('e', 3, 'S1', 'd', 'DONE', 2)`)
	h.regen()
	mustRed(t, h.verify(false), "R4")
}

func TestR4StoryMembership(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e', 'g', 'ACTIVE', '2020-01-01T00:00:00Z')`)
	// worklog names story S9, which does not exist.
	h.exec(`INSERT INTO worklog (epic, seq, story, date, state) VALUES ('e', 1, 'S9', 'd', 'IN-PROGRESS')`)
	h.regen()
	mustRed(t, h.verify(false), "R4")
}

// --- R5: an unresolvable commit is red; a real one resolves (INV-299) ---

func TestR5CommitResolution(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	if err := os.WriteFile(filepath.Join(h.root, "f.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	git(t, h.root, "add", "-A")
	git(t, h.root, "commit", "-m", "seed")
	realSHA := git(t, h.root, "rev-parse", "HEAD")

	const wl = `INSERT INTO worklog (epic, seq, story, date, state, commits) VALUES ('e', ?, 'S1', 'd', 'DONE', ?)`
	h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e', 'g', 'ACTIVE', '2020-01-01T00:00:00Z')`)
	h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e', 'S1', 't', 'DONE')`)
	h.exec(wl, 1, realSHA)
	// A sha-shaped token that resolves to nothing (an import-preserved typo).
	h.exec(wl, 2, "deadbeefdeadbeefdeadbeef")
	// A legacy: cell is exempt.
	h.exec(wl, 3, "legacy: no sha")
	h.regen()
	rep := h.verify(false)
	mustRed(t, rep, "R5")
	if n := countRule(rep.Red, "R5"); n != 1 {
		t.Fatalf("only the deadbeef token should flag; got %d R5 violations", n)
	}
	// The message stays the existing one: a token that resolves nowhere is a
	// typo in the cell, not the reachability failure R5 also now reports
	// (amendment `r5-reachable-not-merely-resolvable`).
	if msg := rulesNamed(rep.Red, "R5")[0]; !strings.Contains(msg, "does not resolve") {
		t.Fatalf("an unresolvable token must keep the 'does not resolve' message, got %q", msg)
	}
}

// --- the DB-only red rules verify must surface, each branch (R4, R6-R9, R12) ---

func TestDBRulesRoutedToRed(t *testing.T) {
	t.Parallel()
	// Every case regens the dump after seeding, so R1 stays green and only
	// the target rule fires; a fresh harness has no events, so no boundary
	// tamper drops rows. mustRed asserts the target is among the red set.
	cases := []struct {
		name string
		rule string
		seed func(h *harness)
	}{
		{name: "R4-vrow-on-non-closed-epic", rule: "R4", seed: func(h *harness) {
			// Clause 1b: a V-row is legal only on a CLOSED epic.
			h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e','g','ACTIVE','2020-01-01T00:00:00Z')`)
			h.exec(`INSERT INTO worklog (epic, seq, story, date, state) VALUES ('e', 1, 'V-1', 'd', 'DONE')`)
		}},
		{name: "R6-done-story-no-worklog", rule: "R6", seed: func(h *harness) {
			h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e','g','ACTIVE','2020-01-01T00:00:00Z')`)
			h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e','S1','t','DONE')`)
		}},
		{name: "R6-worklog-done-no-done-story", rule: "R6", seed: func(h *harness) {
			// Second direction: a DONE worklog row whose story is not DONE.
			h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e','g','ACTIVE','2020-01-01T00:00:00Z')`)
			h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e','S1','t','PLANNED')`)
			h.exec(`INSERT INTO worklog (epic, seq, story, date, state, commits) VALUES ('e', 1, 'S1', 'd', 'DONE', 'abc')`)
		}},
		{name: "R7-duplicates-link-no-dup_of", rule: "R7", seed: func(h *harness) {
			h.exec(`INSERT INTO tasks (title, status, created_at, updated_at) VALUES ('a','OPEN','d','d')`)
			h.exec(`INSERT INTO tasks (title, status, created_at, updated_at) VALUES ('b','OPEN','d','d')`)
			// A duplicates link with no matching dup_of: the mapping is not one-to-one.
			h.exec(`INSERT INTO task_links (from_task, to_task, type) VALUES (1, 2, 'duplicates')`)
		}},
		{name: "R8-unresolved-event-entity", rule: "R8", seed: func(h *harness) {
			// Existence branch: parses, but names a task that does not exist.
			h.exec(`INSERT INTO events (at, entity, event) VALUES ('d', '#999', 'set-status')`)
		}},
		{name: "R8-malformed-event-entity", rule: "R8", seed: func(h *harness) {
			// Grammar branch: does not parse as a §4 reference at all.
			h.exec(`INSERT INTO events (at, entity, event) VALUES ('d', 'not a ref', 'set-status')`)
		}},
		{name: "R9-boundary-tamper", rule: "R9", seed: func(h *harness) {
			h.exec(`UPDATE meta SET value = '5' WHERE key = 'events_archived_through'`)
		}},
		{name: "R9-boundary-noncanonical-zero", rule: "R9", seed: func(h *harness) {
			// "00" is numerically zero but not the canonical byte-string — a
			// raw write no verb could have made (regression for the S7 fix).
			h.exec(`UPDATE meta SET value = '00' WHERE key = 'events_archived_through'`)
		}},
		{name: "R9-sqlite-sequence-floor", rule: "R9", seed: func(h *harness) {
			// The AUTOINCREMENT high-water dropped below MAX(id): a raw tamper.
			// sqlite_sequence is not serialized, so the dump is unaffected.
			h.exec(`INSERT INTO tasks (title, status, created_at, updated_at) VALUES ('t','OPEN','d','d')`)
			h.exec(`UPDATE sqlite_sequence SET seq = 0 WHERE name = 'tasks'`)
		}},
		{name: "R12-terminal-task-no-trail", rule: "R12", seed: func(h *harness) {
			h.exec(`INSERT INTO tasks (title, status, status_note, created_at, updated_at)
			        VALUES ('t','DONE','done','d','d')`)
		}},
		{name: "R12-terminal-epic-no-trail", rule: "R12", seed: func(h *harness) {
			// The epic branch: a CLOSED epic with no matching events row.
			h.exec(`INSERT INTO epics (slug, goal, status, close_sweep, created_at)
			        VALUES ('e','g','CLOSED','swept','2999-01-01T00:00:00Z')`)
		}},
		{name: "R12-forged-terminal-epic-create-only-trail", rule: "R12", seed: func(h *harness) {
			// TC-EPIC-165, the amendment's own fixture: `epic create`,
			// `epic close` and `epic dissolve` all ride the one event name
			// `epic`, so an epic forged CLOSED by raw SQL used to pass on
			// the strength of its create row alone. The row must record the
			// transition into the status the epic is IN (spec:§7 R12).
			h.exec(`INSERT INTO epics (slug, goal, status, close_sweep, created_at)
			        VALUES ('e','g','CLOSED','2026-01-02','2999-01-01T00:00:00Z')`)
			h.exec(`INSERT INTO events (at, entity, event, detail)
			        VALUES ('d','epic:e','epic','create: g')`)
		}},
		{name: "R12-forged-dissolved-epic-create-only-trail", rule: "R12", seed: func(h *harness) {
			// The DISSOLVED half of the same forgery.
			h.exec(`INSERT INTO epics (slug, goal, status, status_note, created_at)
			        VALUES ('e','g','DISSOLVED','why','2999-01-01T00:00:00Z')`)
			h.exec(`INSERT INTO events (at, entity, event, detail)
			        VALUES ('d','epic:e','epic','create: g')`)
		}},
		{name: "R12-terminal-epic-carries-the-other-stamp", rule: "R12", seed: func(h *harness) {
			// Correlation, not mere stamp presence: a DISSOLVED epic whose
			// only `epic` row records a close is red, and the reverse too.
			h.exec(`INSERT INTO epics (slug, goal, status, status_note, created_at)
			        VALUES ('e','g','DISSOLVED','why','2999-01-01T00:00:00Z')`)
			h.exec(`INSERT INTO events (at, entity, event, detail)
			        VALUES ('d','epic:e','epic','close: 2026-01-02')`)
		}},
		{name: "R12-dissolved-story-with-no-dissolution-trail", rule: "R12", seed: func(h *harness) {
			// TC-IMP-07, the story half's forgery signature (amendment
			// `r12-story-half-names-its-discriminator`): a raw write flipped
			// the story to DISSOLVED and left neither of the two rows a
			// lawful producer leaves — the story's own DISSOLVED worklog row
			// (`story dissolve`, and `epic dissolve`'s cascade) nor the
			// epic's `import` row (§10's obligation).
			h.exec(`INSERT INTO epics (slug, goal, status, created_at)
			        VALUES ('e','g','ACTIVE','2999-01-01T00:00:00Z')`)
			h.exec(`INSERT INTO stories (epic, id, title, status)
			        VALUES ('e','S1','t','DISSOLVED')`)
		}},
		{name: "R12-imported-terminal-task-with-only-a-create-row", rule: "R12", seed: func(h *harness) {
			// TC-IMP-06: a `create` row is the entity's creation, not its
			// transition, so a DONE task holding nothing else is red — the
			// task half's half of the create-only forgery.
			h.exec(`INSERT INTO tasks (title, status, status_note, created_at, updated_at)
			        VALUES ('t','DONE','closed','d','d')`)
			h.exec(`INSERT INTO events (at, entity, event, detail)
			        VALUES ('d','#1','create','t')`)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			c.seed(h)
			h.regen()
			mustRed(t, h.verify(false), c.rule)
		})
	}
}

// --- R12: what the widened matching-event predicate must NOT flag ---

// TestR12MatchingEventGreen is the red cases' other half: every lawful
// producer of a terminal state stays green, so the widening detects the
// forgery signature and not the verbs. Each fixture is the state a lawful
// producer leaves behind, seeded raw because the point is the stored shape,
// not the verb that wrote it.
func TestR12MatchingEventGreen(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		seed func(h *harness)
	}{
		{name: "verb-closed epic", seed: func(h *harness) {
			// `epic close` writes `close: <date>` (internal/verb/epics.go).
			h.exec(`INSERT INTO epics (slug, goal, status, close_sweep, created_at)
			        VALUES ('e','g','CLOSED','2026-01-02','2999-01-01T00:00:00Z')`)
			h.exec(`INSERT INTO events (at, entity, event, detail) VALUES
			        ('2999-01-01T00:00:00Z','epic:e','epic','create: g'),
			        ('2999-01-01T00:00:00Z','epic:e','epic','close: 2026-01-02')`)
		}},
		{name: "verb-dissolved epic", seed: func(h *harness) {
			// `epic dissolve --why` writes `dissolve: <why>`.
			h.exec(`INSERT INTO epics (slug, goal, status, status_note, created_at)
			        VALUES ('e','g','DISSOLVED','why','2999-01-01T00:00:00Z')`)
			h.exec(`INSERT INTO events (at, entity, event, detail) VALUES
			        ('2999-01-01T00:00:00Z','epic:e','epic','create: g'),
			        ('2999-01-01T00:00:00Z','epic:e','epic','dissolve: why')`)
		}},
		{name: "imported terminal epic", seed: func(h *harness) {
			// The importer's row matches on entity and event alone: its
			// detail carries the date-source map, never a transition (§10).
			h.exec(`INSERT INTO epics (slug, goal, status, close_sweep, created_at)
			        VALUES ('e','g','CLOSED','2026-01-02','2999-01-01T00:00:00Z')`)
			h.exec(`INSERT INTO events (at, entity, event, detail)
			        VALUES ('2999-01-01T00:00:00Z','epic:e','import','1:field 2:derived')`)
		}},
		{name: "imported terminal task", seed: func(h *harness) {
			h.exec(`INSERT INTO tasks (title, status, status_note, created_at, updated_at)
			        VALUES ('t','DONE','from the corpus','2999-01-01T00:00:00Z','2999-01-01T00:00:00Z')`)
			h.exec(`INSERT INTO events (at, entity, event, detail)
			        VALUES ('2999-01-01T00:00:00Z','#1','import','import DONE (date:field)')`)
		}},
		{name: "verb-closed task whose note was later edited", seed: func(h *harness) {
			// The task half stays the existence test, and this is why:
			// §5.9 fixes a `set-status` row's detail as the `--note` text
			// VERBATIM — the target status is nowhere in it — and `edit
			// --note` (internal/verb/tasks_edit.go:399, editTask) rewrites the stored note
			// afterwards under a different event, its own detail bounded.
			// So neither the status nor the current note can be correlated.
			h.exec(`INSERT INTO tasks (title, status, status_note, created_at, updated_at)
			        VALUES ('t','DONE','the rewritten note','2999-01-01T00:00:00Z','2999-01-01T00:00:00Z')`)
			h.exec(`INSERT INTO events (at, entity, event, detail) VALUES
			        ('2999-01-01T00:00:00Z','#1','create','t'),
			        ('2999-01-01T00:00:00Z','#1','set-status','the closing note'),
			        ('2999-01-01T00:00:00Z','#1','edit','note: the closing note→the rewritten note')`)
		}},
		{name: "verb-dissolved story", seed: func(h *harness) {
			// The story half's first discriminator (amendment
			// `r12-story-half-names-its-discriminator`): `story dissolve`
			// appends the story's own DISSOLVED worklog row, and `epic
			// dissolve`'s cascade appends one per auto-dissolved story.
			h.exec(`INSERT INTO epics (slug, goal, status, created_at)
			        VALUES ('e','g','ACTIVE','2999-01-01T00:00:00Z')`)
			h.exec(`INSERT INTO stories (epic, id, title, status)
			        VALUES ('e','S1','t','DISSOLVED')`)
			h.exec(`INSERT INTO worklog (epic, seq, story, date, state, note)
			        VALUES ('e',1,'S1','2999-01-01T00:00:00Z','DISSOLVED','why')`)
		}},
		{name: "legacy-imported DISSOLVED story", seed: func(h *harness) {
			// The second discriminator: `import`'s explicit `stories`
			// section is a lawful producer of a terminal story with no
			// worklog row at all (`--legacy` gates the status, not the
			// ledger), and the corpus carries the epic's `import` row by
			// §10's obligation — matched on entity and event alone, its
			// detail never read, exactly as the epic half matches it.
			h.exec(`INSERT INTO epics (slug, goal, status, created_at)
			        VALUES ('e','g','ACTIVE','2999-01-01T00:00:00Z')`)
			h.exec(`INSERT INTO stories (epic, id, title, status)
			        VALUES ('e','S1','t','DISSOLVED')`)
			h.exec(`INSERT INTO events (at, entity, event, detail)
			        VALUES ('2999-01-01T00:00:00Z','epic:e','import','')`)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			c.seed(h)
			h.regen()
			rep := h.verify(false)
			if hasRule(rep.Red, "R12") {
				t.Fatalf("R12 must not fire on a lawful terminal state; red=%v", rep.Red)
			}
			if len(rep.Red) != 0 {
				t.Fatalf("the fixture is lawful state; red=%v", rep.Red)
			}
		})
	}
}

// --- R12's story half: the discriminator and the boundary it does not cross
// (amendment `r12-story-half-names-its-discriminator`, spec:§7 R12) ---

// TestR12StoryHalfNamesTheTraillessStory asserts the message, not merely the
// rule name: R12 emits three distinguishable findings and presence alone
// would not say which fired. The DONE case is the boundary — a DONE story
// with no ledger is R6's finding, bidirectionally cross-checked there, and
// R12 must leave it alone or the two rules would double-report one defect.
func TestR12StoryHalfNamesTheTraillessStory(t *testing.T) {
	t.Parallel()
	t.Run("dissolved-with-neither-discriminator", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e','g','ACTIVE','2999-01-01T00:00:00Z')`)
		h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e','S1','t','DISSOLVED')`)
		h.regen()
		got := rulesNamed(h.verify(false).Red, "R12")
		want := []string{"DISSOLVED story e/S1 has no dissolution trail"}
		if !slices.Equal(got, want) {
			t.Fatalf("R12 messages = %v; want %v", got, want)
		}
	})
	t.Run("done-story-with-no-trail-belongs-to-R6", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e','g','ACTIVE','2999-01-01T00:00:00Z')`)
		h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e','S1','t','DONE')`)
		h.regen()
		rep := h.verify(false)
		mustRed(t, rep, "R6")
		if got := rulesNamed(rep.Red, "R12"); len(got) != 0 {
			t.Fatalf("the DONE half stays R6's; R12 said %v", got)
		}
	})
}

// TestR12TaskHalfIsTheExistenceTest is TC-TASK-153 as the owner ratified it
// (amendment `r12-scopes-detail-correlation-to-epics`): the detail
// correlation is scoped to EPICS, so the task half asks only whether a
// `set-status` or `import` row exists for the entity at all. Both arms are
// pinned because the contract is the pair — the shipped code already
// satisfies them, so this is a ratification pin against silent widening,
// not a red-to-green proof.
func TestR12TaskHalfIsTheExistenceTest(t *testing.T) {
	t.Parallel()
	t.Run("no-events-row-at-all-is-red", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		h.exec(`INSERT INTO tasks (title, status, status_note, created_at, updated_at)
		        VALUES ('t','DONE','closed','d','d')`)
		h.regen()
		got := rulesNamed(h.verify(false).Red, "R12")
		want := []string{"terminal task #1 has no events trail"}
		if !slices.Equal(got, want) {
			t.Fatalf("R12 messages = %v; want %v", got, want)
		}
	})
	t.Run("a-bare-set-status-row-passes-the-stated-residue", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		// §5.9 fixes a `set-status` row's detail as the `--note` text
		// verbatim, so no task events row records the status the task moved
		// into and there is nothing to correlate against. The residue the
		// spec accepts and states: a forger who also wrote this row passes.
		h.exec(`INSERT INTO tasks (title, status, status_note, created_at, updated_at)
		        VALUES ('t','DONE','the closing note','d','d')`)
		h.exec(`INSERT INTO events (at, entity, event, detail)
		        VALUES ('d','#1','set-status','the closing note')`)
		h.regen()
		if got := rulesNamed(h.verify(false).Red, "R12"); len(got) != 0 {
			t.Fatalf("the task half is the existence test; R12 said %v", got)
		}
	})
}

// --- R10 advisory: the homeless trigger, the idle report, and the
// correction-clock exclusion (INV-306/117; amendment
// `r10-sees-the-window-it-was-meant-to-watch`) ---

func TestR10IdleEpic(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	old := time.Now().UTC().AddDate(0, 0, -60).Format("2006-01-02T15:04:05Z")
	h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e', 'g', 'ACTIVE', ?)`, old)
	h.regen()
	mustAdvisory(t, h.verify(false), "R10")
}

// TestR10FreshEpicIsNotIdle is the discriminator of the amendment
// `the-idle-clock-starts-when-the-epic-does`: an epic created and activated
// NOW, with no worklog row at all, must NOT be reported idle — the clock is
// anchored at epics.created_at, so no time has elapsed yet. One PLANNED
// story keeps trigger (a) silent so the assertion isolates (b). Against the
// pre-amendment query the comparison value collapsed to the empty string,
// which sorts before every timestamp, so this case was reported and this
// test fails.
func TestR10FreshEpicIsNotIdle(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	now := time.Now().UTC().Format("2006-01-02T15:04:05Z")
	h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e', 'g', 'ACTIVE', ?)`, now)
	h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e', 'S1', 't', 'PLANNED')`)
	h.regen()
	if got := rulesNamed(h.verify(false).Advisory, "R10"); len(got) != 0 {
		t.Fatalf("R10 must stay silent on a just-created epic; got %v", got)
	}
}

// TestR10Messages pins trigger (a), trigger (b), their combination and
// their silences by MESSAGE, not by rule presence: the two triggers share
// one rule name, so a presence check cannot tell which fired — and the
// "one epic, one line" contract is only visible in the count.
//
// The dead-zone row (`all-terminal-recent-append`) is the seed the retired
// TestR10RecentAppendSuppresses asserted SILENCE on. It is the exact state
// #58 described — the last story's DONE row appended minutes ago, so the
// idle clause is false by construction while no work can be recorded
// anywhere — and it is now the trigger's headline case.
func TestR10Messages(t *testing.T) {
	t.Parallel()
	old := time.Now().UTC().AddDate(0, 0, -60).Format("2006-01-02T15:04:05Z")
	recent := time.Now().UTC().Format("2006-01-02T15:04:05Z")
	const (
		homeless = "epic e has no story that can receive work; new work has no home"
		idle     = "epic e is idle (no active story, no append in 14 days)"
		both     = "epic e has no story that can receive work; new work has no home; " +
			"and it is idle (no append in 14 days)"
	)
	for name, tc := range map[string]struct {
		seed func(h *harness)
		want string // "" = R10 must stay silent
	}{
		"no-stories-at-all": {
			// No story and no append: both facts hold, one line states both.
			seed: func(_ *harness) {},
			want: both,
		},
		"all-terminal-recent-append": {
			// Trigger (a) alone — the dead zone the idle clock cannot see.
			seed: func(h *harness) {
				h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e','S1','t','DONE')`)
				h.exec(`INSERT INTO worklog (epic, seq, story, date, state, commits)
				        VALUES ('e',1,'S1',?,'DONE','abc')`, recent)
			},
			want: homeless,
		},
		"all-terminal-old-append": {
			seed: func(h *harness) {
				h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e','S1','t','DONE')`)
				h.exec(`INSERT INTO worklog (epic, seq, story, date, state, commits)
				        VALUES ('e',1,'S1',?,'DONE','abc')`, old)
			},
			want: both,
		},
		"planned-story-old-append": {
			// Trigger (b) alone: PLANNED is a home, so (a) is silent, but it
			// is not READY/IN-PROGRESS, so the idle clause still watches it.
			seed: func(h *harness) {
				h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e','S1','t','PLANNED')`)
				// The row's STATE is immaterial to R10 — only its date and its
				// non-correction-ness are read.
				h.exec(`INSERT INTO worklog (epic, seq, story, date, state) VALUES ('e',1,'S1',?,'IN-PROGRESS')`, old)
			},
			want: idle,
		},
		"planned-story-recent-append": {
			// The property the retired fixture was really guarding: a recent
			// non-correction append still suppresses the IDLE half.
			seed: func(h *harness) {
				h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e','S1','t','PLANNED')`)
				h.exec(`INSERT INTO worklog (epic, seq, story, date, state) VALUES ('e',1,'S1',?,'IN-PROGRESS')`, recent)
			},
			want: "",
		},
		"ready-story-old-append": {
			// READY silences both clauses; (a) because it is non-terminal,
			// (b) because it is exactly what (b) looks for.
			seed: func(h *harness) {
				h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e','S1','t','READY')`)
			},
			want: "",
		},
		"blocked-story": {
			// BLOCKED is the sanctioned PO-absent state: a home for (a), not
			// an active story for (b) — so only the idle line may appear.
			seed: func(h *harness) {
				h.exec(`INSERT INTO stories (epic, id, title, status, blocked) VALUES ('e','S1','t','BLOCKED','why')`)
			},
			want: idle,
		},
		"paused-epic-is-silent": {
			seed: func(h *harness) {
				h.exec(`UPDATE epics SET status = 'PAUSED', status_note = 'parked' WHERE slug = 'e'`)
			},
			want: "",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e','g','ACTIVE',?)`, old)
			tc.seed(h)
			h.regen()
			got := rulesNamed(h.verify(false).Advisory, "R10")
			if tc.want == "" {
				if len(got) != 0 {
					t.Fatalf("R10 must stay silent; got %v", got)
				}
				return
			}
			if len(got) != 1 {
				t.Fatalf("one epic must yield exactly one R10 line; got %v", got)
			}
			if got[0] != tc.want {
				t.Fatalf("R10 message:\n got %q\nwant %q", got[0], tc.want)
			}
		})
	}
}

func TestR10CorrectionDoesNotResetClock(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	old := time.Now().UTC().AddDate(0, 0, -60).Format("2006-01-02T15:04:05Z")
	recent := time.Now().UTC().Format("2006-01-02T15:04:05Z")
	h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e', 'g', 'ACTIVE', ?)`, old)
	h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e', 'S1', 't', 'DONE')`)
	// S2 keeps the epic OUT of trigger (a) so this test still isolates the
	// idle clock: without it the homeless trigger would fire regardless of
	// the correction and the assertion would prove nothing.
	h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e', 'S2', 't', 'PLANNED')`)
	h.exec(`INSERT INTO worklog (epic, seq, story, date, state, commits) VALUES ('e', 1, 'S1', ?, 'DONE', 'abc')`, old)
	// A RECENT correction of the old row must NOT reset the idle clock (§5.7).
	h.exec(`INSERT INTO worklog (epic, seq, story, date, state, corrects) VALUES ('e', 2, 'S1', ?, 'DONE', 1)`, recent)
	h.regen()
	got := rulesNamed(h.verify(false).Advisory, "R10")
	want := "epic e is idle (no active story, no append in 14 days)"
	if len(got) != 1 || got[0] != want {
		t.Fatalf("R10 must report the IDLE half only; got %v, want [%q]", got, want)
	}
}

// --- R13 advisory: OPEN task with no home link (INV-311) ---

func TestR13OpenTaskNoHome(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.exec(`INSERT INTO tasks (title, status, created_at, updated_at) VALUES ('t', 'OPEN', 'd', 'd')`)
	h.regen()
	mustAdvisory(t, h.verify(false), "R13")
}

// TC-TASK-210: R13 asks only of the standalone task (amendment
// `r13-watches-the-standalone-task`). Two OPEN tasks, neither with a home:
// the one carrying an epic is silent — its narrative has the epic's trail —
// and the one with no epic is reported, in the message that says why it was
// picked. Clearing the epic of the first puts it in the rule's population.
func TestR13AsksOnlyOfTheStandaloneTask(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e', 'g', 'ACTIVE', '2020-01-01T00:00:00Z')`)
	h.exec(`INSERT INTO tasks (id, title, status, epic, created_at, updated_at) VALUES (1,'scoped','OPEN','e','d','d')`)
	h.exec(`INSERT INTO tasks (id, title, status, created_at, updated_at) VALUES (2,'standalone','OPEN','d','d')`)
	h.regen()
	got := rulesNamed(h.verify(false).Advisory, "R13")
	if want := []string{"standalone OPEN task #2 has no home link"}; !slices.Equal(got, want) {
		t.Fatalf("R13 must report the task with no epic alone; got %v, want %v", got, want)
	}

	h.exec(`UPDATE tasks SET epic = NULL WHERE id = 1`)
	h.regen()
	got = rulesNamed(h.verify(false).Advisory, "R13")
	want := []string{"standalone OPEN task #1 has no home link", "standalone OPEN task #2 has no home link"}
	if !slices.Equal(got, want) {
		t.Fatalf("a detached task joins R13's population; got %v, want %v", got, want)
	}
}

// --- R15 advisory: a pending skip marker (INV-278/312) ---

func TestR15SkipMarker(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	if err := os.WriteFile(filepath.Join(h.dir, "skip-pending"), []byte(""), 0o600); err != nil {
		t.Fatal(err)
	}
	mustAdvisory(t, h.verify(false), "R15")
}

// --- the --fast partition: pure-SQL + R15, skipping filesystem/git rules (INV-289) ---

func TestFastPartition(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	// One filesystem violation (R2) and one pure-SQL violation (R12).
	h.exec(`INSERT INTO path_dictionary (class, scope, root) VALUES ('research', '', 'docs/research')`)
	h.exec(`INSERT INTO tasks (title, status, status_note, created_at, updated_at) VALUES ('t','DONE','done','d','d')`)
	h.regen()

	full := h.verify(false)
	mustRed(t, full, "R2")  // filesystem rule runs in full
	mustRed(t, full, "R12") // pure-SQL rule runs in full

	fast := h.verify(true)
	mustRed(t, fast, "R12") // pure-SQL rule runs in --fast
	if hasRule(fast.Red, "R2") {
		t.Fatal("--fast must skip the filesystem rule R2")
	}
	if hasRule(fast.Red, "R1") {
		t.Fatal("--fast must skip the serialization rule R1")
	}
}

// TestFastRunsR15AndR10SkipsR11 pins the advisory half of the partition:
// R15 (a bare file check) and R10 (pure SQL, moved in by amendment
// `r10-sees-the-window-it-was-meant-to-watch`) run at the commit boundary;
// the git-bound R11 does not.
func TestFastRunsR15AndR10SkipsR11(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	if err := os.WriteFile(filepath.Join(h.dir, "skip-pending"), []byte(""), 0o600); err != nil {
		t.Fatal(err)
	}
	h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e','g','ACTIVE','2020-01-01T00:00:00Z')`)
	h.regen()
	fast := h.verify(true)
	mustAdvisory(t, fast, "R15")
	mustAdvisory(t, fast, "R10")
	if hasRule(fast.Advisory, "R11") {
		t.Fatal("--fast must skip the git-bound advisory rule R11")
	}
	if hasRule(fast.Advisory, "R16") {
		t.Fatal("--fast must skip the full-only advisory rule R16")
	}
}

// --- R16: every finding names a repair (amendment
// `r16-reports-only-what-a-verb-can-clear`) ---

// TestR16NamesItsRepair pins all three clause texts. The repair is the
// finding's whole point — an advisory a reader cannot act on is one they
// learn to scroll past — so it is asserted verbatim, not by substring of
// the condition half alone.
func TestR16NamesItsRepair(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.exec(`INSERT INTO epics (slug, goal, status, close_sweep, created_at)
	        VALUES ('e','g','CLOSED','2026-01-01','2999-01-01T00:00:00Z')`)
	h.exec(`INSERT INTO events (at, entity, event, detail) VALUES ('d','epic:e','epic','close: 2026-01-01')`)
	h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e','S1','t','PLANNED')`)
	h.exec(`INSERT INTO tasks (title, epic, status, created_at, updated_at) VALUES ('t','e','OPEN','d','d')`)
	h.exec(`INSERT INTO epic_criteria (epic, seq, criterion, met) VALUES ('e',1,'c',0)`)
	h.regen()
	got := rulesNamed(h.verify(false).Advisory, "R16")
	want := []string{
		"closed epic e: criterion 1 is not met; no verb writes this state here — it arrived by raw SQL",
		"closed epic e: story S1 is not terminal; repair: strk story dissolve e S1 --why TEXT",
		"closed epic e: task #1 (OPEN) is homed here; repair: strk edit 1 --detach, or set it terminal",
	}
	if len(got) != len(want) {
		t.Fatalf("R16 findings:\n got %v\nwant %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("R16 finding %d:\n got %q\nwant %q", i, got[i], want[i])
		}
	}
}

// --- a missing tracker is an error, not an empty green report ---

func TestNoTracker(t *testing.T) {
	t.Parallel()
	_, err := verify.Run(context.Background(), t.TempDir(), verify.Full)
	if err == nil {
		t.Fatal("verify on a directory with no tracker must error")
	}
}

// --- R1 check 2 must not re-surface a DB-only violation as a second finding ---

// TestR1CheckTwoNoDoubleCount guards the S7-close fix: an R6 violation must
// appear once (as R6), never a second time mislabelled R1 "does not
// rebuild" — load.Build re-runs the DB-only rules, and check 2 is skipped
// when the DB is already dirty.
func TestR1CheckTwoNoDoubleCount(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e','g','ACTIVE','2020-01-01T00:00:00Z')`)
	h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e','S1','t','DONE')`)
	h.regen()
	rep := h.verify(false)
	mustRed(t, rep, "R6")
	if hasRule(rep.Red, "R1") {
		t.Fatalf("R6 must not also surface as an R1 rebuild failure; red=%v", rep.Red)
	}
}

// --- R7's chain clause (INV-301's named clause): dup_of target is DUPLICATE ---

func TestR7ChainClause(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	// C(3) OPEN ← B(2) DUPLICATE ← A(1) DUPLICATE. A points at B, itself a
	// DUPLICATE: a chain. Links are added so only the chain clause fires.
	h.exec(`INSERT INTO tasks (id, title, status, created_at, updated_at) VALUES (3,'c','OPEN','d','d')`)
	h.exec(`INSERT INTO tasks (id, title, status, dup_of, created_at, updated_at) VALUES (2,'b','DUPLICATE',3,'d','d')`)
	h.exec(`INSERT INTO tasks (id, title, status, dup_of, created_at, updated_at) VALUES (1,'a','DUPLICATE',2,'d','d')`)
	h.exec(`INSERT INTO task_links (from_task, to_task, type) VALUES (1,2,'duplicates'),(2,3,'duplicates')`)
	// Terminal DUPLICATE tasks need an events trail or R12 also fires.
	h.exec(`INSERT INTO events (at, entity, event) VALUES ('d','#1','set-status'),('d','#2','set-status')`)
	h.regen()
	mustRed(t, h.verify(false), "R7")
}

// --- R11 driven in situ through verify.Run, not only the string matcher ---

func TestR11InSitu(t *testing.T) {
	// t.Setenv (no t.Parallel): isolate the in-process git calls verify makes
	// from the machine's global/system config, e.g. a global core.hooksPath.
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)

	// Subtests are NOT parallel: t.Setenv above forbids it, and each mutates
	// process-global git config state through its own repo anyway.
	t.Run("hooksPath-points-at-ours-clears", func(t *testing.T) {
		h := newHarness(t)
		// The generated pair must actually BE there and be executable: since
		// rev 3.48 the location satisfies the first clause by resolving to a
		// directory that holds them, never by name. An empty directory is
		// the TC-HOOKS-46 state, one directory below.
		writeGeneratedHooks(t, h.dir, 0o750)
		git(t, h.root, "config", "core.hooksPath", ".selftracked/hooks")
		if hasRule(h.verify(false).Advisory, "R11") {
			t.Fatal("R11 must clear when the effective hooks dir IS .selftracked/hooks and holds both hooks")
		}
	})

	t.Run("hooksPath-at-ours-without-the-hook-files-warns", func(t *testing.T) {
		h := newHarness(t)
		if err := os.MkdirAll(filepath.Join(h.dir, "hooks"), 0o750); err != nil {
			t.Fatal(err)
		}
		git(t, h.root, "config", "core.hooksPath", ".selftracked/hooks")
		msgs := rulesNamed(h.verify(false).Advisory, "R11")
		if len(msgs) != len(generatedHooks) {
			t.Fatalf("an empty generated hooks dir must warn once per hook; got %v", msgs)
		}
	})

	t.Run("dangling-hooksPath-warns", func(t *testing.T) {
		h := newHarness(t)
		git(t, h.root, "config", "core.hooksPath", ".selftracked/hooks")
		// The directory the value names was never created: git runs no hook
		// at all, which is the exact state the rule exists to warn about.
		msgs := rulesNamed(h.verify(false).Advisory, "R11")
		if len(msgs) != len(generatedHooks) {
			t.Fatalf("a dangling core.hooksPath must warn once per hook; got %v", msgs)
		}
	})

	t.Run("non-executable-generated-hook-warns", func(t *testing.T) {
		h := newHarness(t)
		writeGeneratedHooks(t, h.dir, 0o750)
		if err := os.Chmod(filepath.Join(h.dir, "hooks", "pre-commit"), 0o640); err != nil {
			t.Fatal(err)
		}
		git(t, h.root, "config", "core.hooksPath", ".selftracked/hooks")
		msgs := rulesNamed(h.verify(false).Advisory, "R11")
		if len(msgs) != 1 || !strings.Contains(msgs[0], "pre-commit") {
			t.Fatalf("only the non-executable hook must warn; got %v", msgs)
		}
	})

	t.Run("chained-hook-content-clears", func(t *testing.T) {
		h := newHarness(t)
		for _, name := range []string{"pre-commit", "post-commit"} {
			writeHook(t, h.root, name, "#!/bin/sh\nexec .selftracked/hooks/"+name+" \"$@\"\n")
		}
		if hasRule(h.verify(false).Advisory, "R11") {
			t.Fatal("R11 must clear when both hook files chain their counterpart")
		}
	})

	t.Run("hook-exists-but-unchained-warns", func(t *testing.T) {
		h := newHarness(t)
		writeHook(t, h.root, "pre-commit", "#!/bin/sh\nexec ./some-other-linter\n")
		if !hasRule(h.verify(false).Advisory, "R11") {
			t.Fatal("a hook that exists but does not chain the counterpart must warn")
		}
	})
}

// generatedHooks names the pair §9 generates. The rule's own list lives in
// package verify; this suite is external to it, so it states the two names
// it drives rather than reaching for an unexported variable.
var generatedHooks = []string{"pre-commit", "post-commit"}

// writeGeneratedHooks installs the pair `init` generates into the tracker's
// own hooks directory, executable, so a test can reach the state R11's first
// clause is satisfied by.
func writeGeneratedHooks(t *testing.T, dir string, dirMode os.FileMode) {
	t.Helper()
	hooks := filepath.Join(dir, "hooks")
	if err := os.MkdirAll(hooks, dirMode); err != nil {
		t.Fatal(err)
	}
	for _, name := range generatedHooks {
		path := filepath.Join(hooks, name)
		if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, 0o750); err != nil {
			t.Fatal(err)
		}
	}
}

// writeHook installs an incumbent hook at .git/hooks, EXECUTABLE. The mode
// is part of the fixture, not decoration: since rev 3.69 R11's chaining
// clause carries the same executable-bit condition as its first clause
// (amendment `chaining-clause-requires-executability`), so a wrapper written
// 0600 warns however well its content chains — which is a different case,
// covered by the variant table's fifth existence-and-mode row in r11_test.go
// and not by any caller here.
func writeHook(t *testing.T, root, name, body string) {
	t.Helper()
	dir := filepath.Join(root, ".git", "hooks")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o750); err != nil {
		t.Fatal(err)
	}
}

// --- a populated, valid tracker has no red findings (not a vacuous green) ---

func TestPopulatedTrackerNoRed(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	// A real commit so the DONE worklog row's R5 reference resolves.
	if err := os.WriteFile(filepath.Join(h.root, "f.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	git(t, h.root, "add", "-A")
	git(t, h.root, "commit", "-m", "seed")
	sha := git(t, h.root, "rev-parse", "HEAD")

	// A valid DONE story with its matching DONE worklog row (R4/R6 pass).
	const wl = `INSERT INTO worklog (epic, seq, story, date, state, commits)
	            VALUES ('e',1,'S1','2020-01-02T00:00:00Z','DONE',?)`
	h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e','g','ACTIVE','2020-01-01T00:00:00Z')`)
	h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e','S1','t','DONE')`)
	h.exec(wl, sha)
	// A valid duplicate pair with its link and an events trail (R7/R12 pass).
	h.exec(`INSERT INTO tasks (id, title, status, created_at, updated_at)
	        VALUES (1,'canon','OPEN','2020-01-03T00:00:00Z','2020-01-03T00:00:00Z')`)
	h.exec(`INSERT INTO tasks (id, title, status, dup_of, created_at, updated_at)
	        VALUES (2,'dupe','DUPLICATE',1,'2020-01-03T00:00:00Z','2020-01-03T00:00:00Z')`)
	h.exec(`INSERT INTO task_links (from_task, to_task, type) VALUES (2,1,'duplicates')`)
	h.exec(`INSERT INTO events (at, entity, event) VALUES ('2020-01-03T00:00:00Z','#2','set-status')`)
	h.regen()

	rep := h.verify(false)
	if len(rep.Red) != 0 {
		t.Fatalf("a populated, valid tracker must have no red findings; got %v", rep.Red)
	}
}

// --- R13 negative control: an OPEN task WITH a home link is not flagged ---

func TestR13OpenTaskWithHomeNotFlagged(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	if err := os.MkdirAll(filepath.Join(h.root, "docs/research"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(h.root, "docs/research/home.md"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	h.exec(`INSERT INTO path_dictionary (class, scope, root) VALUES ('research','','docs/research')`)
	h.exec(`INSERT INTO artifacts (class, scope, relpath) VALUES ('research','','home.md')`)
	h.exec(`INSERT INTO tasks (id, title, status, created_at, updated_at) VALUES (1,'t','OPEN','d','d')`)
	h.exec(`INSERT INTO task_artifacts (task, artifact, role) VALUES (1,1,'home')`)
	h.regen()
	if hasRule(h.verify(false).Advisory, "R13") {
		t.Fatal("an OPEN task with a home link must not be flagged by R13")
	}
}

// --- R13 counts LIVE homes only (amendment `r13-counts-live-homes`) ---

func TestR13ArchivedHomeDoesNotCount(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.exec(`INSERT INTO path_dictionary (class, scope, root) VALUES ('research','','docs/research')`)
	h.exec(`INSERT INTO artifacts (class, scope, relpath, archived) VALUES ('research','','gone.md',1)`)
	h.exec(`INSERT INTO tasks (id, title, status, created_at, updated_at) VALUES (1,'t','OPEN','d','d')`)
	h.exec(`INSERT INTO task_artifacts (task, artifact, role) VALUES (1,1,'home')`)
	h.regen()
	// The root is missing on disk on purpose: an archived artifact is
	// exempt from R3, which is exactly why counting it as a home lets an
	// OPEN task hold a pointer to nothing with no signal anywhere.
	mustAdvisory(t, h.verify(false), "R13")
}

func TestR13LiveHomeBesideAnArchivedOneCounts(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	if err := os.MkdirAll(filepath.Join(h.root, "docs/research"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(h.root, "docs/research/live.md"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	h.exec(`INSERT INTO path_dictionary (class, scope, root) VALUES ('research','','docs/research')`)
	h.exec(`INSERT INTO artifacts (id, class, scope, relpath, archived) VALUES (1,'research','','old.md',1)`)
	h.exec(`INSERT INTO artifacts (id, class, scope, relpath) VALUES (2,'research','','live.md')`)
	h.exec(`INSERT INTO tasks (id, title, status, created_at, updated_at) VALUES (1,'t','OPEN','d','d')`)
	h.exec(`INSERT INTO task_artifacts (task, artifact, role) VALUES (1,1,'home')`)
	h.exec(`INSERT INTO task_artifacts (task, artifact, role) VALUES (1,2,'home')`)
	h.regen()
	if hasRule(h.verify(false).Advisory, "R13") {
		t.Fatal("one live home is a home, whatever else was archived")
	}
}

// --- R16: a closed epic still satisfies what it was closed on ---

func TestR16ImportedClosedEpicIsExempt(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	// Same divergent shape as R16's fixture, but the epic arrived CLOSED
	// through import: it never passed the gate, so there is no claim to
	// re-check (amendment `terminal-epic-conditions-stay-true`).
	h.exec(`INSERT INTO epics (slug, goal, status, close_sweep, created_at)
	        VALUES ('e','g','CLOSED','2026-01-01','2999-01-01T00:00:00Z')`)
	h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e','S1','t','PLANNED')`)
	h.exec(`INSERT INTO events (at, entity, event, detail) VALUES ('d','epic:e','import','corpus')`)
	h.regen()
	if hasRule(h.verify(false).Advisory, "R16") {
		t.Fatal("an imported CLOSED epic never passed the close gate; R16 must not claim it did")
	}
}

func TestR16ClosedEpicWithHomedWorkableTask(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.exec(`INSERT INTO epics (slug, goal, status, close_sweep, created_at)
	        VALUES ('e','g','CLOSED','2026-01-01','2999-01-01T00:00:00Z')`)
	h.exec(`INSERT INTO events (at, entity, event, detail) VALUES ('d','epic:e','epic','close: 2026-01-01')`)
	h.exec(`INSERT INTO tasks (id, title, status, epic, created_at, updated_at)
	        VALUES (1,'t','OPEN','e','d','d')`)
	h.regen()
	mustAdvisory(t, h.verify(false), "R16")
}

func TestR16CleanClosedEpicIsSilent(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.exec(`INSERT INTO epics (slug, goal, status, close_sweep, created_at)
	        VALUES ('e','g','CLOSED','2026-01-01','2999-01-01T00:00:00Z')`)
	h.exec(`INSERT INTO events (at, entity, event, detail) VALUES ('d','epic:e','epic','close: 2026-01-01')`)
	h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e','S1','t','DISSOLVED')`)
	h.exec(`INSERT INTO epic_criteria (epic, seq, criterion, met, evidence) VALUES ('e',1,'c',1,'ev')`)
	h.regen()
	if hasRule(h.verify(false).Advisory, "R16") {
		t.Fatal("a closed epic that still satisfies its conditions must stay silent")
	}
}

// --- INV-495: a mechanized audit that every emittable rule has a red fixture ---

// ruleFixture is one entry of the INV-495 coverage gate: the pathological
// state to seed, and the message fragments the rule must then emit.
//
// `want` exists because rule-name presence is too weak a gate for a rule
// with several branches. R10 carries two independent triggers and R16
// three clauses; a fixture that trips ANY of them keeps the gate green
// while another branch is deleted outright — which is what happened, and
// what these fragments close. A rule with one branch may leave `want`
// empty; the seed then only has to make the rule speak.
type ruleFixture struct {
	seed func(h *harness)
	want []string
	// partition is the §7 partition the fixture must be run under. Zero is
	// verify.Full, which is every rule but R19: R19 is `--install`-only by
	// design ("no adoption stage has run here" is the ordinary state of a
	// repository that installed the tool the plain way), so a coverage gate
	// that could only run one partition could not hold it.
	partition verify.Partition
}

// TestRuleFixtureCoverage is the gate INV-495 asks for: a failing fixture
// per rule, enumerated so a rule added to the engine without one is caught
// here rather than by a manual second pass (the way R7/R8 were the first
// time). wantRules is the authoritative list of what the §7 engine can emit
// (Stage 0's fk plus every Stage-1 rule except R14, which S8c folded into
// R1 as check 3, so it emits no rule name of its own); adding
// a rule to the engine means adding it here AND a fixture below, or this
// test fails. integrity_check is excluded: its red state (a corrupt page)
// is not constructible hermetically without risking an unopenable DB.
//
// §7's "a gate that cannot fail is decoration" is the standard this test is
// held to itself, which is why the multi-branch rules assert their message
// text: reverting a branch must turn THIS gate red, not merely some ad-hoc
// test elsewhere in the file.
func TestRuleFixtureCoverage(t *testing.T) {
	t.Parallel()
	wantRules := []string{
		"fk", "R1", "R2", "R3", "R4", "R5", "R6", "R7", "R8", "R9", "R10", "R11", "R12", "R13", "R15",
		"R16", "R17", "R18", "R19",
	}
	// Per §7 the advisory claim is a rule AND the partitions it is advisory
	// in: R11 alone is advisory in full verify and --fast and RED in
	// --install, and a rule absent from a partition's list is red there.
	// Keyed by partition rather than by a bare bool because a bool cannot
	// state that (#267).
	advisory := map[string][]verify.Partition{
		"R10": {verify.Full, verify.Fast, verify.Install},
		"R11": {verify.Full, verify.Fast},
		"R13": {verify.Full, verify.Fast, verify.Install},
		"R15": {verify.Full, verify.Fast, verify.Install},
		"R16": {verify.Full, verify.Fast, verify.Install},
	}
	recent := time.Now().UTC().Format("2006-01-02T15:04:05Z")
	fixtures := map[string]ruleFixture{
		"fk": {seed: func(h *harness) {
			h.execNoFK(`INSERT INTO epic_artifacts (epic, artifact, role) VALUES ('ghost', 999, 'home')`)
			h.regen()
		}},
		// R1 carries THREE checks (§7), and one seed can fire all three:
		// unparseable tracked bytes fail check 1 (they do not equal the
		// regeneration) and check 2 (they do not reload), and a hand-edited
		// STATE.md fails check 3. Each is named, because a fixture that
		// tripped only check 1 would keep this gate green while the folded
		// R14 or the round trip was deleted outright.
		"R1": {seed: func(h *harness) {
			_ = os.WriteFile(filepath.Join(h.dir, "dump.sql"), []byte("garbage\n"), 0o600)
			_ = os.WriteFile(filepath.Join(h.dir, "STATE.md"), []byte("# tampered\n"), 0o600)
		}, want: []string{
			"dump.sql does not match the database (dirty dump)",
			"tracked dump does not reload",
			"STATE.md does not match the database (stale projection)",
		}},
		"R2": {seed: func(h *harness) {
			h.exec(`INSERT INTO path_dictionary (class, scope, root) VALUES ('research','','docs/research')`)
			h.regen()
		}},
		"R3": {seed: func(h *harness) {
			_ = os.MkdirAll(filepath.Join(h.root, "docs/research"), 0o750)
			h.exec(`INSERT INTO path_dictionary (class, scope, root) VALUES ('research','','docs/research')`)
			h.exec(`INSERT INTO artifacts (class, scope, relpath) VALUES ('research','','gone.md')`)
			h.regen()
		}},
		"R4": {seed: func(h *harness) {
			h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e','g','ACTIVE','2020-01-01T00:00:00Z')`)
			h.exec(`INSERT INTO worklog (epic, seq, story, date, state) VALUES ('e',1,'V-1','d','DONE')`)
			h.regen()
		}},
		"R5": {seed: func(h *harness) {
			h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e','g','ACTIVE','2020-01-01T00:00:00Z')`)
			h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e','S1','t','DONE')`)
			h.exec(`INSERT INTO worklog (epic, seq, story, date, state, commits)
			        VALUES ('e',1,'S1','d','DONE','deadbeefdeadbeefdeadbeef')`)
			h.regen()
		}},
		"R6": {seed: func(h *harness) {
			h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e','g','ACTIVE','2020-01-01T00:00:00Z')`)
			h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e','S1','t','DONE')`)
			h.regen()
		}},
		"R7": {seed: func(h *harness) {
			h.exec(`INSERT INTO tasks (title, status, created_at, updated_at) VALUES ('a','OPEN','d','d')`)
			h.exec(`INSERT INTO tasks (title, status, created_at, updated_at) VALUES ('b','OPEN','d','d')`)
			h.exec(`INSERT INTO task_links (from_task, to_task, type) VALUES (1,2,'duplicates')`)
			h.regen()
		}},
		"R8": {seed: func(h *harness) {
			h.exec(`INSERT INTO events (at, entity, event) VALUES ('d','#999','set-status')`)
			h.regen()
		}},
		"R9": {seed: func(h *harness) {
			h.exec(`UPDATE meta SET value = '5' WHERE key = 'events_archived_through'`)
			h.regen()
		}},
		// R10 has TWO independent triggers, so one epic cannot cover it: an
		// old-dated epic with no stories trips both at once, and the gate
		// would stay green with either predicate deleted. Two epics, each
		// tripping exactly one trigger, and both messages required.
		"R10": {seed: func(h *harness) {
			// (a) homeless but NOT idle: every story terminal, appended just now.
			h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('homeless','g','ACTIVE','2000-01-01T00:00:00Z')`)
			h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('homeless','S1','t','DONE')`)
			h.exec(`INSERT INTO worklog (epic, seq, story, date, state, commits)
			        VALUES ('homeless',1,'S1',?,'DONE','abc')`, recent)
			// (b) idle but NOT homeless: a PLANNED story is a home, and it is
			// not READY/IN-PROGRESS, so only the idle clause can speak.
			h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('idler','g','ACTIVE','2000-01-01T00:00:00Z')`)
			h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('idler','S1','t','PLANNED')`)
			h.regen()
		}, want: []string{
			"epic homeless has no story that can receive work; new work has no home",
			"epic idler is idle (no active story, no append in 14 days)",
		}},
		"R11": {seed: func(_ *harness) {}}, // a fresh git repo has no chained hooks
		// R12 has THREE halves with three different discriminators — the
		// task existence test, the epic detail correlation, and the
		// DISSOLVED-story trail — and the amendments that scoped them
		// (`r12-scopes-detail-correlation-to-epics`,
		// `r12-story-half-names-its-discriminator`) are exactly the kind of
		// distinction a single-fixture gate cannot hold: the task half alone
		// keeps the rule name in the report while either of the others is
		// removed.
		"R12": {seed: func(h *harness) {
			// Task half: a terminal task with no events row at all.
			h.exec(`INSERT INTO tasks (id, title, status, status_note, created_at, updated_at)
			        VALUES (1,'t','DONE','d','d','d')`)
			// Epic half: CLOSED, carrying only its create row — the forged
			// epic the detail correlation exists to catch.
			h.exec(`INSERT INTO epics (slug, goal, status, close_sweep, created_at)
			        VALUES ('forged','g','CLOSED','2026-01-01','2999-01-01T00:00:00Z')`)
			h.exec(`INSERT INTO events (at, entity, event, detail) VALUES ('d','epic:forged','epic','create')`)
			// Story half: DISSOLVED with neither discriminator — no
			// dissolution worklog row and no epic import row.
			h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('carrier','g','ACTIVE','2999-01-01T00:00:00Z')`)
			h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('carrier','S1','t','DISSOLVED')`)
			h.regen()
		}, want: []string{
			"terminal task #1 has no events trail",
			"terminal epic forged has no events row recording the transition into CLOSED",
			"DISSOLVED story carrier/S1 has no dissolution trail",
		}},
		"R13": {seed: func(h *harness) {
			h.exec(`INSERT INTO tasks (title, status, created_at, updated_at) VALUES ('t','OPEN','d','d')`)
			h.regen()
		}},
		"R15": {seed: func(h *harness) {
			_ = os.WriteFile(filepath.Join(h.dir, "skip-pending"), []byte(""), 0o600)
		}},
		// All three clauses, and each one's REPAIR text. The repair is the
		// clause's whole point (amendment
		// `r16-reports-only-what-a-verb-can-clear`), so a fixture that only
		// proved the condition half would leave the feature ungated.
		"R16": {seed: func(h *harness) {
			h.exec(`INSERT INTO epics (slug, goal, status, close_sweep, created_at)
			        VALUES ('e','g','CLOSED','2026-01-01','2999-01-01T00:00:00Z')`)
			h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e','S1','t','PLANNED')`)
			h.exec(`INSERT INTO tasks (id, title, status, epic, created_at, updated_at)
			        VALUES (1,'t','OPEN','e','d','d')`)
			h.exec(`INSERT INTO epic_criteria (epic, seq, criterion, met) VALUES ('e',1,'c',0)`)
			h.exec(`INSERT INTO events (at, entity, event, detail)
			        VALUES ('d','epic:e','epic','close: 2026-01-01')`)
			h.regen()
		}, want: []string{
			"story S1 is not terminal; repair: strk story dissolve e S1 --why TEXT",
			"task #1 (OPEN) is homed here; repair: strk edit 1 --detach, or set it terminal",
			"criterion 1 is not met; no verb writes this state here — it arrived by raw SQL",
		}},
		// R17's state is reachable only by LOADING a crafted dump (§7), so
		// this fixture takes r17_test.go's own crafting path rather than
		// inventing a second one. The leg reused is an already-green one —
		// per-clause coverage stays TestR17RedOnePerClause's job; what this
		// row adds is R17's membership in the §16 fixture battery.
		"R17": {seed: func(h *harness) {
			craftInto(h, r17Seed, `'a lawful goal'`, "'a lawful\x01goal'")
		}, want: []string{
			`epic "zz-epic": goal holds a control character (0x01) at rune 8`,
		}},
		// R18 ships a fixture PER PREDICATE elsewhere (§7: four of the six
		// keys carry one, and one fixture for the rule would leave three
		// unproven). What this row adds is R18's membership in the §16
		// battery, and it takes the predicate whose evidence is a tracked
		// file every clone reproduces: a recorded `merged` against a working
		// tree that carries none of the template's entries. Red in FULL
		// verify — the premise is a row the repository itself wrote.
		"R18": {seed: func(h *harness) {
			h.exec(`UPDATE meta SET value = 'merged' WHERE key = 'adopt.gitignore'`)
			h.regen()
		}, want: []string{"adopt.gitignore: recorded merged but"}},
		// R19 is the `--install` partition's primary verdict and does not run
		// outside it, so its fixture is a fresh tracker read under that
		// partition: six keys at the empty seed, six unrecorded choices.
		"R19": {seed: func(_ *harness) {}, partition: verify.Install, want: []string{
			"adopt.binary_channel: no choice recorded",
			"adopt.hooks_mode: no choice recorded",
		}},
	}

	// Completeness against the ENGINE: wantRules is hand-typed, so something
	// mechanical has to hold it to what internal/verify and internal/rules
	// actually declare. declaredRules parses those sources; the comparison
	// runs in both directions and on the count, because either direction
	// alone is a half-gate — an undeclared want guards nothing, and a
	// declared rule missing from wantRules is the hole R17 sat in.
	declared := declaredRules(t)
	if len(declared) != len(wantRules) {
		t.Errorf("the engine declares %d rules and wantRules carries %d; declared %v, wantRules %v",
			len(declared), len(wantRules), declared, wantRules)
	}
	for _, r := range declared {
		if !slices.Contains(wantRules, r) {
			t.Errorf("the engine declares rule %s but wantRules omits it — add it here with a red fixture", r)
		}
	}
	for _, r := range wantRules {
		if !slices.Contains(declared, r) {
			t.Errorf("wantRules carries rule %s but the engine no longer declares it", r)
		}
	}

	// The same mechanization one level down, for SEVERITY. The advisory map
	// above is hand-typed too, and it STAYS: it is this test's independent
	// statement of what §7's Stage-1 table marks Advisory, exactly as
	// wantRules is an independent statement of membership. What is
	// mechanized is its agreement with the engine's own advisoryRules
	// literal, read out of internal/verify's source. Without it, a severity
	// flipped in the engine alone surfaced only as this map disagreeing with
	// what verify had just done, whose signposted repair is to edit the map
	// to match — never as a claim to be checked against §7.
	// The comparison is PER PARTITION, not per rule id: R11's severity depends
	// on who asked, and an id-only comparison agreed with an engine that had
	// moved R11 into --install or out of --fast (#267).
	declaredAdvisory, declaredAdvisoryAt := declaredAdvisoryRules(t)
	declaredIDs := make([]string, 0, len(declaredAdvisory))
	for r := range declaredAdvisory {
		declaredIDs = append(declaredIDs, r)
	}
	slices.Sort(declaredIDs)
	testAdvisory := make([]string, 0, len(advisory))
	for r := range advisory {
		testAdvisory = append(testAdvisory, r)
	}
	slices.Sort(testAdvisory)
	if len(declaredAdvisory) != len(advisory) {
		t.Errorf("the engine marks %d rules advisory and this test's advisory map carries %d; "+
			"engine %v (%s, advisoryRules), test %v (the advisory map in TestRuleFixtureCoverage)",
			len(declaredAdvisory), len(advisory), declaredIDs, declaredAdvisoryAt, testAdvisory)
	}
	for _, r := range declaredIDs {
		want, ok := advisory[r]
		if !ok {
			t.Errorf("%s marks %s advisory, but this test's advisory map treats it as red — verify "+
				"files it into Report.Advisory while this test asserts Report.Red. One of the two "+
				"disagrees with §7's Stage-1 table, which names each advisory rule with the word "+
				"Advisory; fix the one that is wrong there, not merely the one that is easier to edit",
				declaredAdvisoryAt, r)
			continue
		}
		canon := declCanonicalPartitions(t, "the advisory map in TestRuleFixtureCoverage", r, want)
		if got := declaredAdvisory[r]; !slices.Equal(got, canon) {
			t.Errorf("%s marks %s advisory in %s and this test's advisory map in %s — §7 states one "+
				"severity per rule PER PARTITION (R11 alone differs between them), and a rule absent "+
				"from a partition's list is RED there. One of the two disagrees with §7's Stage-1 "+
				"table; fix the one that is wrong there, not merely the one that is easier to edit",
				declaredAdvisoryAt, r, declPartitionList(got), declPartitionList(canon))
		}
	}
	for _, r := range testAdvisory {
		if _, ok := declaredAdvisory[r]; !ok {
			t.Errorf("this test's advisory map marks %s advisory, but %s does not — verify files it "+
				"into Report.Red", r, declaredAdvisoryAt)
		}
	}

	// Completeness: the fixture set must match wantRules exactly.
	if len(fixtures) != len(wantRules) {
		t.Fatalf("fixture count %d != wantRules count %d", len(fixtures), len(wantRules))
	}
	for _, r := range wantRules {
		if _, ok := fixtures[r]; !ok {
			t.Fatalf("rule %s is in wantRules but has no red fixture", r)
		}
	}
	// Each fixture must actually make verify emit its rule — and, where the
	// rule has more than one branch, emit every branch's text.
	for _, rule := range wantRules {
		t.Run(rule, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			fx := fixtures[rule]
			fx.seed(h)
			rep := h.verifyIn(fx.partition)
			// Advisory-ness is read AT THE PARTITION the fixture runs
			// under: R11 is advisory in Full and red in Install, so a flat
			// lookup would assert the wrong channel for whichever fixture
			// moved partitions.
			if slices.Contains(advisory[rule], fx.partition) {
				mustAdvisory(t, rep, rule)
			} else {
				mustRed(t, rep, rule)
			}
			got := append(rulesNamed(rep.Red, rule), rulesNamed(rep.Advisory, rule)...)
			for _, want := range fx.want {
				if !slices.ContainsFunc(got, func(m string) bool { return strings.Contains(m, want) }) {
					t.Errorf("%s must emit a finding containing %q; got %v", rule, want, got)
				}
			}
		})
	}
}
