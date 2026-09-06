package verb

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/rules"
	"github.com/Spoloborota/selftracked/internal/schema"
)

// farFuture is a moment past every fixture date, so the future bound
// (INV-548) never trips on a resolution-only test that is not about it.
const farFuture = "2030-01-01T00:00:00Z"

// pastMoment and futureDay are the pair the future bound (INV-548) trips on:
// an import moment, and a corpus date after it.
const (
	pastMoment = "2026-01-01T00:00:00Z"
	futureDay  = "2027-01-01"
)

// ---- git + instance scaffolding ----

func gitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.email", "importer@test.invalid")
	runGit(t, dir, "config", "user.name", "importer")
	return dir
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// commitAt makes an empty commit with a forged author date (and a different
// committer date, so author-over-committer is provable) and returns its sha.
func commitAt(t *testing.T, dir, authorDate, committerDate string) string {
	t.Helper()
	cmd := exec.Command("git", "commit", "-q", "--allow-empty", "-m", "c")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_DATE="+authorDate, "GIT_COMMITTER_DATE="+committerDate)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("commit: %v\n%s", err, out)
	}
	return runGit(t, dir, "rev-parse", "HEAD")
}

// orphanCommitAt builds a parentless commit with a forged author date and
// points no ref at it: `git commit-tree` writes the object and returns its
// name, and nothing updates a ref, so the object is in the store and absent
// from `git rev-list --all` — the exact state R5 was blind to before #237
// (amendment `r5-reachable-not-merely-resolvable`) and the one import's date
// derivation was blind to until #247. The absence is ASSERTED, not assumed:
// a fixture that quietly became reachable would make every leg below pass
// for the wrong reason.
func orphanCommitAt(t *testing.T, dir, authorDate string) string {
	t.Helper()
	tree := runGit(t, dir, "write-tree")
	cmd := exec.Command("git", "commit-tree", tree, "-m", "orphan")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_DATE="+authorDate, "GIT_COMMITTER_DATE="+authorDate)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("commit-tree: %v\n%s", err, out)
	}
	sha := strings.TrimSpace(string(out))
	for line := range strings.SplitSeq(runGit(t, dir, "rev-list", "--all"), "\n") {
		if strings.TrimSpace(line) == sha {
			t.Fatalf("fixture is not an orphan: %s is reachable", sha)
		}
	}
	return sha
}

func newImporter(t *testing.T) *importer {
	t.Helper()
	return &importer{moment: farFuture, legacy: true}
}

// importFile seeds a fresh instance, writes the corpus JSON, and runs the verb.
func importFile(t *testing.T, dir, body string, legacy bool) error {
	t.Helper()
	seedInstance(t, dir)
	return importOnce(t, dir, body, legacy)
}

// importOnce writes the corpus JSON and runs the verb against an
// already-seeded instance — for multi-import tests that build DB state across
// successive imports.
func importOnce(t *testing.T, dir, body string, legacy bool) error {
	t.Helper()
	path := filepath.Join(dir, "corpus.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	e := &cli.Env{Stdout: &strings.Builder{}, Stderr: &strings.Builder{}}
	return runImport(e, path, "", legacy)
}

// writeAndCommit writes a tracked file and commits it with a forged author +
// committer date — for exercising firstCommitDate over real file history.
func writeAndCommit(t *testing.T, dir, name, content, authorDate string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", name)
	cmd := exec.Command("git", "commit", "-q", "-m", "c")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+authorDate, "GIT_COMMITTER_DATE="+authorDate)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("commit: %v\n%s", err, out)
	}
}

func openInstance(t *testing.T, dir string) *sql.DB {
	t.Helper()
	db, err := schema.Open(filepath.Join(dir, instanceDir, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func queryString(t *testing.T, db *sql.DB, q string, args ...any) string {
	t.Helper()
	var s string
	if err := db.QueryRowContext(context.Background(), q, args...).Scan(&s); err != nil {
		t.Fatalf("query %q: %v", q, err)
	}
	return s
}

// assertDBGreen runs ONLY the DB-only rules (R4 + DBOnly's R6–R9/R12) — not
// the full battery. The round-trip fixture would fail R2 (its path roots are
// not on disk) and R5 (its legacy rows cite no live objects), which are
// filesystem/git rules verify's own runner exercises. The full-verify-green
// evidence for import is internal/cli/testdata/import.txtar, which `mkdir`s
// the roots and cites a real in-script sha before running `selftracked verify`.
func assertDBGreen(t *testing.T, db *sql.DB) {
	t.Helper()
	ctx := context.Background()
	vs, err := rules.DBOnly(ctx, db)
	if err != nil {
		t.Fatalf("DBOnly: %v", err)
	}
	r4, err := rules.R4(ctx, db)
	if err != nil {
		t.Fatalf("R4: %v", err)
	}
	vs = append(vs, r4...)
	if len(vs) > 0 {
		t.Fatalf("expected green, got violations: %v", vs)
	}
}

// ---- date-priority matrix ----

func TestImportGitFirstPriority(t *testing.T) {
	dir := gitRepo(t)
	early := commitAt(t, dir, "2026-01-01T00:00:00+00:00", "2026-06-01T00:00:00+00:00")
	late := commitAt(t, dir, "2026-01-03T00:00:00+00:00", "2026-06-02T00:00:00+00:00")
	im := newImporter(t)

	t.Run("newest-in-set-wins-author-not-committer", func(t *testing.T) {
		ep := resolvedEpisode{epic: "e", story: "S1", state: statusDone, commits: early + " " + late}
		got, err := im.resolveEpisode(context.Background(), ep)
		if err != nil {
			t.Fatal(err)
		}
		if got.source != srcGit || got.date[:dayLen] != "2026-01-03" {
			t.Fatalf("want git 2026-01-03, got source=%s date=%s", got.source, got.date)
		}
	})

	t.Run("range-dates-by-finish", func(t *testing.T) {
		ep := resolvedEpisode{epic: "e", story: "S1", state: statusDone, commits: early + ".." + late}
		got, err := im.resolveEpisode(context.Background(), ep)
		if err != nil {
			t.Fatal(err)
		}
		if got.date[:dayLen] != "2026-01-03" {
			t.Fatalf("range should date by finish 2026-01-03, got %s", got.date)
		}
	})

	t.Run("author-not-committer-for-single", func(t *testing.T) {
		ep := resolvedEpisode{epic: "e", story: "S1", state: statusDone, commits: early}
		got, err := im.resolveEpisode(context.Background(), ep)
		if err != nil {
			t.Fatal(err)
		}
		if got.date[:dayLen] != "2026-01-01" {
			t.Fatalf("want author 2026-01-01, got %s (committer must not win)", got.date)
		}
	})
}

// TestImportDatesOnlyFromAReachableCommit pins #247: the date ladder's step 1
// takes R5's predicate — resolution AND reachability — so an orphaned or
// rewritten-away commit contributes no date even though `git show` resolves
// it. Before the fix every leg below took the orphan's date at source "g",
// which `verify` reports red as R5 the moment the row lands.
func TestImportDatesOnlyFromAReachableCommit(t *testing.T) {
	dir := gitRepo(t)
	reachable := commitAt(t, dir, "2026-01-01T00:00:00+00:00", "2026-01-01T00:00:00+00:00")
	orphan := orphanCommitAt(t, dir, "2026-05-05T00:00:00+00:00")

	t.Run("orphan-alone-does-not-date-the-row", func(t *testing.T) {
		im := newImporter(t)
		ep := resolvedEpisode{
			epic: "e", story: "S1", state: statusDone,
			commits: orphan, date: "2026-03-03",
		}
		got, err := im.resolveEpisode(context.Background(), ep)
		if err != nil {
			t.Fatal(err)
		}
		if got.source != srcExplicit || got.date[:dayLen] != "2026-03-03" {
			t.Fatalf("an unreachable commit must not date the row: source=%s date=%s",
				got.source, got.date)
		}
		if got.commits != orphan {
			t.Fatalf("the token stays verbatim, got %q", got.commits)
		}
	})

	t.Run("orphan-does-not-outrank-a-reachable-commit", func(t *testing.T) {
		im := newImporter(t)
		ep := resolvedEpisode{
			epic: "e", story: "S1", state: statusDone,
			commits: reachable + " " + orphan,
		}
		got, err := im.resolveEpisode(context.Background(), ep)
		if err != nil {
			t.Fatal(err)
		}
		if got.source != srcGit || got.date[:dayLen] != "2026-01-01" {
			t.Fatalf("the newest REACHABLE commit dates the row: source=%s date=%s",
				got.source, got.date)
		}
	})

	t.Run("range-endpoint-is-judged-too", func(t *testing.T) {
		im := newImporter(t)
		ep := resolvedEpisode{
			epic: "e", story: "S1", state: statusDone,
			commits: reachable + ".." + orphan,
		}
		got, err := im.resolveEpisode(context.Background(), ep)
		if err != nil {
			t.Fatal(err)
		}
		if got.date[:dayLen] != "2026-01-01" {
			t.Fatalf("a range's unreachable end must not date it, got %s", got.date)
		}
	})

	t.Run("the-warning-is-the-reachability-one", func(t *testing.T) {
		im := newImporter(t)
		ep := resolvedEpisode{
			epic: "e", story: "S1", state: statusDone,
			commits: orphan, date: "2026-03-03",
		}
		if _, err := im.resolveEpisode(context.Background(), ep); err != nil {
			t.Fatal(err)
		}
		joined := strings.Join(im.warnings, "\n")
		if !strings.Contains(joined, "reachable from no ref") {
			t.Fatalf("want the reachability message, got %q", joined)
		}
		if strings.Contains(joined, "resolves to no commit") {
			t.Fatalf("an object that resolves must not be reported as a typo: %q", joined)
		}
	})

	t.Run("no-other-source-refuses-without-legacy", func(t *testing.T) {
		im := &importer{moment: farFuture}
		ep := resolvedEpisode{epic: "e", story: "S1", state: statusDone, commits: orphan}
		_, err := im.resolveEpisode(context.Background(), ep)
		if err == nil {
			t.Fatal("want legacy-required, got nil")
		}
		if !strings.Contains(err.Error(), "legacy-required") &&
			!strings.Contains(err.Error(), "synthesized import-time date") {
			t.Fatalf("want the legacy-required refusal, got %v", err)
		}
	})
}

func TestImportCalendarDayDisagreement(t *testing.T) {
	dir := gitRepo(t)
	sha := commitAt(t, dir, "2026-01-02T09:00:00+00:00", "2026-01-02T09:00:00+00:00")

	t.Run("disagree-warns-git-wins-both-recorded", func(t *testing.T) {
		im := newImporter(t)
		ep := resolvedEpisode{epic: "e", story: "S1", state: statusDone, commits: sha, date: "2026-01-03"}
		got, err := im.resolveEpisode(context.Background(), ep)
		if err != nil {
			t.Fatal(err)
		}
		if got.source != srcGit || got.date[:dayLen] != "2026-01-02" {
			t.Fatalf("git must win: source=%s date=%s", got.source, got.date)
		}
		if len(im.warnings) != 1 {
			t.Fatalf("want one warning, got %v", im.warnings)
		}
		if !strings.Contains(got.note, "explicit date 2026-01-03 disagreed") ||
			!strings.Contains(got.note, "git 2026-01-02 used") {
			t.Fatalf("both dates must be recorded in note, got %q", got.note)
		}
	})

	t.Run("same-day-silent", func(t *testing.T) {
		im := newImporter(t)
		ep := resolvedEpisode{epic: "e", story: "S1", state: statusDone, commits: sha, date: "2026-01-02"}
		got, err := im.resolveEpisode(context.Background(), ep)
		if err != nil {
			t.Fatal(err)
		}
		if len(im.warnings) != 0 || got.note != "" {
			t.Fatalf("same calendar day must be silent, warnings=%v note=%q", im.warnings, got.note)
		}
	})
}

// TestImportGitDateOutsideTheStoredYearRange is the call-site half of the
// amendment the-timestamp-form-is-judged-in-every-column-that-holds-it. §7's
// R17 now judges `worklog.date` against §5's stored timestamp form, and the git
// leg was the one live writer that could violate it: `normalizeGit` re-renders
// `t.UTC()`, and `9999-12-31T23:00:00-05:00` — a valid RFC3339 author date —
// converts to year 10000, which canonTime cannot express in four digits.
//
// The bound DISQUALIFIES the leg, it does not refuse the import: `authorDate`
// maps the error to ok=false exactly as it does for a garbled author date, so
// `pickDate` falls through and the EXPLICIT date wins. The forged date is
// written through git's raw `@<epoch> <tz>` form because `git commit` refuses
// the ISO spelling of a year that large outright.
func TestImportGitDateOutsideTheStoredYearRange(t *testing.T) {
	dir := gitRepo(t)
	// 253402315200 is 9999-12-31T23:00:00-05:00; `git show -s --format=%aI`
	// prints it back in exactly that spelling.
	sha := commitAt(t, dir, "@253402315200 -0500", "2026-01-02T09:00:00+00:00")
	im := newImporter(t)

	ep := resolvedEpisode{epic: "e", story: "S1", state: statusDone, commits: sha, date: "2026-01-03"}
	got, err := im.resolveEpisode(context.Background(), ep)
	if err != nil {
		t.Fatalf("a disqualified git leg is not a refusal: %v", err)
	}
	if got.source != srcExplicit || got.date != "2026-01-03T00:00:00Z" {
		t.Fatalf("the explicit date must win: source=%s date=%s", got.source, got.date)
	}
	// The leg contributed no date, so the day-disagreement rider never fires:
	// there is nothing for the explicit date to disagree with.
	if strings.Contains(got.note, "disagreed") {
		t.Fatalf("a disqualified leg cannot disagree with anything, got note %q", got.note)
	}
	if _, err := time.Parse("2006-01-02T15:04:05Z", got.date); err != nil {
		t.Fatalf("the stored date must be §5's timestamp form, the one R17 judges: %v", err)
	}
}

func TestImportPlaceholderFallthrough(t *testing.T) {
	gitRepo(t)
	im := newImporter(t)
	// "see commit" is prose: no sha-shaped token, resolves nothing (INV-262),
	// and a DONE row without a range becomes legacy: under --legacy.
	ep := resolvedEpisode{epic: "e", story: "S1", state: statusDone, commits: "see commit", legacyReason: "no range"}
	got, err := im.resolveEpisode(context.Background(), ep)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got.commits, legacyPrefix) {
		t.Fatalf("placeholder DONE row should fall through to legacy:, got %q", got.commits)
	}
	if got.source == srcGit {
		t.Fatalf("a placeholder contributes no git date, got source %s", got.source)
	}
}

// INV-266: the importer records the author date git SHOWS, which after a
// rebase/squash is the rewritten author date, not the original. This commit's
// author date (2026-02-02) and committer date (2026-09-09) differ, standing in
// for a rewrite; the importer takes the author date — proving both that
// committer time never leaks in AND that a rewritten author time is what gets
// recorded (the honest limitation: we cannot recover a pre-rewrite date git no
// longer holds).
func TestImportBestEffortAuthorDate(t *testing.T) {
	dir := gitRepo(t)
	rewritten := commitAt(t, dir, "2026-02-02T00:00:00+00:00", "2026-09-09T00:00:00+00:00")
	im := newImporter(t)
	ep := resolvedEpisode{epic: "e", story: "S1", state: statusDone, commits: rewritten}
	got, err := im.resolveEpisode(context.Background(), ep)
	if err != nil {
		t.Fatal(err)
	}
	if got.date[:dayLen] != "2026-02-02" {
		t.Fatalf("importer must record the (rewritten) author date git shows, 2026-02-02, got %s", got.date)
	}
	if got.date[:dayLen] == "2026-09-09" {
		t.Fatal("committer date must never be recorded as the worklog date")
	}
}

// ---- task dates (INV-267/268) ----

func TestImportTaskDateRegime(t *testing.T) {
	gitRepo(t)
	im := newImporter(t)

	got, err := im.resolveTasks([]taskRowIn{
		{Title: "explicit", Status: statusDone, Note: "closed: x", Date: "2026-03-03"},
		{Title: "synthesized", Status: statusOpen},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got[0].source != srcExplicit || got[0].date[:dayLen] != "2026-03-03" {
		t.Fatalf("explicit task date: source=%s date=%s", got[0].source, got[0].date)
	}
	if got[1].source != srcImport || got[1].date != farFuture {
		t.Fatalf("dateless task takes the import moment: source=%s date=%s", got[1].source, got[1].date)
	}
}

// ---- structural obligations, driven through the full verb ----

func TestImportStructuralAndLegacy(t *testing.T) {
	roundTrip := `{
      "paths": [
        {"class":"src","scope":"web","root":"web/src"},
        {"class":"src","scope":"api","root":"api/src"}
      ],
      "epics": [
        {"slug":"done-epic","goal":"g","status":"CLOSED","close_sweep":"2026-01-05",
         "criteria":[{"criterion":"owner attests","met":true,"evidence":"noted"}]},
        {"slug":"live-epic","goal":"g2"},
        {"slug":"gone-epic","goal":"g3","status":"DISSOLVED","status_note":"abandoned"}
      ],
      "stories": [
        {"epic":"done-epic","id":"S1","title":"t","status":"DONE"},
        {"epic":"done-epic","id":"S2","title":"t","status":"DONE"}
      ],
      "tasks": [
        {"title":"a done task","status":"DONE","note":"closed: shipped","epic":"done-epic"},
        {"title":"a wontdo task","status":"WONT-DO","note":"declined","date":"2026-02-02"},
        {"title":"future inc","status":"OPEN","epic":"live-epic","future_increment":true},
        {"title":"pointered","status":"OPEN","pointer_note":"a worklog row","owner_steer":"PO said go"}
      ],
      "worklog": [
        {"epic":"done-epic","story":"S1","state":"DONE","date":"2026-01-03",
         "increments":[{"commits":"legacy: part 1","note":"p1"},{"commits":"legacy: part 2","note":"p2"}]},
        {"epic":"done-epic","story":"S2","state":"DONE","commits":"legacy: whole"},
        {"epic":"done-epic","story":"V-1","state":"IN-PROGRESS","date":"2026-01-06"},
        {"epic":"live-epic","story":"S9","state":"IN-PROGRESS","date":"2026-01-02"}
      ]
    }`

	t.Run("legacy-round-trips-green", func(t *testing.T) {
		dir := gitRepo(t)
		if err := importFile(t, dir, roundTrip, true); err != nil {
			t.Fatalf("import: %v", err)
		}
		db := openInstance(t, dir)
		assertDBGreen(t, db)
		assertStructural(t, db)
	})

	t.Run("without-legacy-refused", func(t *testing.T) {
		dir := gitRepo(t)
		err := importFile(t, dir, roundTrip, false)
		if err == nil {
			t.Fatal("a corpus of terminal + synthesized rows must be refused without --legacy")
		}
	})
}

func assertStructural(t *testing.T, db *sql.DB) {
	t.Helper()
	// INV-438: two scopes of one class → two path rows.
	if n := queryString(t, db, `SELECT COUNT(*) FROM path_dictionary WHERE class='src'`); n != "2" {
		t.Fatalf("INV-438: want 2 src path rows, got %s", n)
	}
	// INV-444: the bundled increments split into two DONE rows for S1.
	if n := queryString(t, db,
		`SELECT COUNT(*) FROM worklog WHERE epic='done-epic' AND story='S1' AND state='DONE'`); n != "2" {
		t.Fatalf("INV-444: want 2 split increment rows, got %s", n)
	}
	// INV-269/443: done-epic seq is contiguous ascending by derived date —
	// the two 2026-01-03 increments, then V-1 (2026-01-06), then S2 (dateless
	// → import-time, newest).
	order := queryString(t, db,
		`SELECT group_concat(story,',') FROM (SELECT story FROM worklog WHERE epic='done-epic' ORDER BY seq)`)
	if order != "S1,S1,V-1,S2" {
		t.Fatalf("INV-269/443: want S1,S1,V-1,S2 by date, got %s", order)
	}
	// INV-270/445: S9 materialized, V-1 exempt (no story row). The status is
	// the one its only episode implies — an IN-PROGRESS worklog row is what
	// `story start` writes, so the story it materializes is IN-PROGRESS, not
	// the constant PLANNED this assertion pinned before #109. The pairing
	// matters: with the constant, the same fixture's DONE episodes would
	// materialize PLANNED stories and assertDBGreen above would go red on R6.
	if got := queryString(t, db, `SELECT status FROM stories WHERE epic='live-epic' AND id='S9'`); got != storyInProgress {
		t.Fatalf("INV-270/#109: S9 should be materialized IN-PROGRESS (its episode's state), got %s", got)
	}
	if n := queryString(t, db, `SELECT COUNT(*) FROM stories WHERE epic='done-epic' AND id='V-1'`); n != "0" {
		t.Fatalf("INV-445: a V-row must not materialize a story, got %s", n)
	}
	// INV-448: future increment homed AND not parked — asserted distinctly.
	if got := queryString(t, db, `SELECT epic FROM tasks WHERE title='future inc'`); got != "live-epic" {
		t.Fatalf("INV-448: future increment must be homed to its epic, got %q", got)
	}
	if got := queryString(t, db, `SELECT parked FROM tasks WHERE title='future inc'`); got != "" {
		t.Fatalf("INV-448: future increment must not be parked, got %q", got)
	}
	// INV-441/A10: legacy commits are stored in the canonical `legacy: <why>`
	// form (one space after the colon), which R5 skips and R6 accepts.
	if got := queryString(t, db,
		`SELECT commits FROM worklog WHERE epic='done-epic' AND story='S2' AND state='DONE'`); got != "legacy: whole" {
		t.Fatalf("INV-441: legacy commits must round-trip verbatim canonical, got %q", got)
	}
	if got := queryString(t, db,
		`SELECT group_concat(commits, '|') FROM (SELECT commits FROM worklog
		 WHERE epic='done-epic' AND story='S1' AND state='DONE' ORDER BY seq)`); got != "legacy: part 1|legacy: part 2" {
		t.Fatalf("INV-441: split legacy increments must store canonical legacy:, got %q", got)
	}
	// INV-451/452: pointer + owner steer folded into the note.
	note := queryString(t, db, `SELECT status_note FROM tasks WHERE title='pointered'`)
	if !strings.Contains(note, "[pointer:") || !strings.Contains(note, "[owner steer:") {
		t.Fatalf("INV-451/452: pointer and steer must land as note, got %q", note)
	}
	// INV-452: no synthesized unblock/story event.
	if n := queryString(t, db, `SELECT COUNT(*) FROM events WHERE event='story'`); n != "0" {
		t.Fatalf("INV-452: import must synthesize no story events, got %s", n)
	}
	assertEventsPerTerminal(t, db)
}

// TestImportMaterializedWIPIsNamed covers the refusal #109's derivation made
// reachable, and the two neighbouring cases that must NOT be refused. It is
// unit support for the TC-REG-15 landing rather than a case of its own: the
// design row asserts the derivation, this pins the one state the derivation
// can ask the schema for and not get.
//
// `wip_one_per_epic` admits a single IN-PROGRESS story per epic, so a corpus
// whose worklog leaves two of an epic's stories mid-flight describes an
// instance that cannot exist. It is refused by name — the same `wip` code
// `story start` uses, both ids in the message — never by the partial index's
// raw driver string; §10 puts source inconsistencies on the corpus author.
func TestImportMaterializedWIPIsNamed(t *testing.T) {
	t.Run("two-mid-flight-stories-in-one-epic-refused", func(t *testing.T) {
		dir := gitRepo(t)
		err := importFile(t, dir, `{
			"epics":[{"slug":"e","goal":"g"}],
			"worklog":[
				{"epic":"e","story":"S1","state":"IN-PROGRESS","date":"2026-01-02"},
				{"epic":"e","story":"S2","state":"IN-PROGRESS","date":"2026-01-03"}
			]}`, true)
		if err == nil {
			t.Fatal("two IN-PROGRESS stories in one epic must be refused, not written")
		}
		var coded *cli.CodedError
		if !errors.As(err, &coded) || coded.Code != "wip" {
			t.Fatalf("want the named `wip` refusal, got %v", err)
		}
		for _, want := range []string{"S1", "S2", `"e"`} {
			if !strings.Contains(err.Error(), want) {
				t.Fatalf("the refusal must name %s, got %q", want, err.Error())
			}
		}
		if strings.Contains(err.Error(), "UNIQUE constraint") {
			t.Fatalf("the partial index must not speak the message, got %q", err.Error())
		}
	})

	t.Run("one-per-epic-across-two-epics-is-fine", func(t *testing.T) {
		dir := gitRepo(t)
		if err := importFile(t, dir, `{
			"epics":[{"slug":"a","goal":"g"},{"slug":"b","goal":"g"}],
			"worklog":[
				{"epic":"a","story":"S1","state":"IN-PROGRESS","date":"2026-01-02"},
				{"epic":"b","story":"S1","state":"IN-PROGRESS","date":"2026-01-03"}
			]}`, true); err != nil {
			t.Fatalf("the WIP limit is per epic, not per import: %v", err)
		}
	})

	t.Run("a-finished-story-frees-the-slot", func(t *testing.T) {
		dir := gitRepo(t)
		// S1's trailing row is DONE, so it materializes DONE and holds no WIP
		// slot — the derivation reads the LAST row, not any row.
		if err := importFile(t, dir, `{
			"epics":[{"slug":"e","goal":"g"}],
			"worklog":[
				{"epic":"e","story":"S1","state":"IN-PROGRESS","date":"2026-01-02"},
				{"epic":"e","story":"S1","state":"DONE","commits":"legacy: before git","date":"2026-01-03"},
				{"epic":"e","story":"S2","state":"IN-PROGRESS","date":"2026-01-04"}
			]}`, true); err != nil {
			t.Fatalf("a story whose last row is DONE holds no WIP slot: %v", err)
		}
		db := openInstance(t, dir)
		if got := queryString(t, db, `SELECT status FROM stories WHERE epic='e' AND id='S1'`); got != storyDone {
			t.Fatalf("S1's last row is DONE, so the story is DONE, got %s", got)
		}
		if got := queryString(t, db, `SELECT status FROM stories WHERE epic='e' AND id='S2'`); got != storyInProgress {
			t.Fatalf("S2's only row is IN-PROGRESS, got %s", got)
		}
		assertDBGreen(t, db)
	})

	t.Run("last-is-by-resolved-date-not-corpus-order", func(t *testing.T) {
		dir := gitRepo(t)
		// The DONE row is listed FIRST and dated LAST. seq is assigned by
		// resolved date (amendment `import-worklog-ordering-is-an-operation`),
		// so the story is DONE — reading corpus order would leave it
		// IN-PROGRESS and put R6 red on a row this door wrote.
		if err := importFile(t, dir, `{
			"epics":[{"slug":"e","goal":"g"}],
			"worklog":[
				{"epic":"e","story":"S1","state":"DONE","commits":"legacy: before git","date":"2026-01-09"},
				{"epic":"e","story":"S1","state":"IN-PROGRESS","date":"2026-01-02"}
			]}`, true); err != nil {
			t.Fatalf("import: %v", err)
		}
		db := openInstance(t, dir)
		if got := queryString(t, db, `SELECT status FROM stories WHERE epic='e' AND id='S1'`); got != storyDone {
			t.Fatalf("the last row by resolved date is DONE, got %s", got)
		}
		assertDBGreen(t, db)
	})

	t.Run("a-trailing-block-row-claims-nothing", func(t *testing.T) {
		dir := gitRepo(t)
		// BLOCKED-ON-OWNER does not settle the status: `story unblock` moves
		// BLOCKED -> READY without appending a row, so the trailing row is
		// equally the signature of a blocked story and an unblocked one.
		if err := importFile(t, dir, `{
			"epics":[{"slug":"e","goal":"g"}],
			"worklog":[
				{"epic":"e","story":"S1","state":"IN-PROGRESS","date":"2026-01-02"},
				{"epic":"e","story":"S1","state":"BLOCKED-ON-OWNER","date":"2026-01-03","note":"waiting"}
			]}`, true); err != nil {
			t.Fatalf("import: %v", err)
		}
		db := openInstance(t, dir)
		if got := queryString(t, db, `SELECT status FROM stories WHERE epic='e' AND id='S1'`); got != storyPlanned {
			t.Fatalf("an ambiguous trailing state must fall to the PLANNED floor, got %s", got)
		}
		if got := queryString(t, db, `SELECT blocked FROM stories WHERE epic='e' AND id='S1'`); got != "" {
			t.Fatalf("materialization must invent no block reason, got %q", got)
		}
	})
}

// TestImportExplicitWIPIsNamed is the same obligation on the OTHER story
// door (task #156). `stories[]` states a status outright, so a corpus can
// declare two mid-flight stories for one epic without a worklog row in
// sight; that path reached `wip_one_per_epic` unguarded and the caller saw
// `UNIQUE constraint failed: stories.epic`. The refusal is the same named
// one — `wip`, both ids and the epic in the message — with the clause naming
// the section that declared it rather than a worklog it never read.
func TestImportExplicitWIPIsNamed(t *testing.T) {
	t.Run("two-declared-mid-flight-stories-in-one-epic-refused", func(t *testing.T) {
		dir := gitRepo(t)
		err := importFile(t, dir, `{
			"epics":[{"slug":"e","goal":"g"}],
			"stories":[
				{"epic":"e","id":"S1","title":"first","status":"IN-PROGRESS"},
				{"epic":"e","id":"S2","title":"second","status":"IN-PROGRESS"}
			]}`, true)
		if err == nil {
			t.Fatal("two declared IN-PROGRESS stories in one epic must be refused, not written")
		}
		var coded *cli.CodedError
		if !errors.As(err, &coded) || coded.Code != "wip" {
			t.Fatalf("want the named `wip` refusal, got %v", err)
		}
		for _, want := range []string{"S1", "S2", `"e"`, "stories section"} {
			if !strings.Contains(err.Error(), want) {
				t.Fatalf("the refusal must name %s, got %q", want, err.Error())
			}
		}
		if strings.Contains(err.Error(), "UNIQUE constraint") {
			t.Fatalf("the partial index must not speak the message, got %q", err.Error())
		}
	})

	t.Run("a-declared-story-holds-the-slot-against-the-worklog", func(t *testing.T) {
		dir := gitRepo(t)
		// The two doors share one slot: the explicit section writes first, so
		// the materializing door meets it and refuses with its own clause.
		err := importFile(t, dir, `{
			"epics":[{"slug":"e","goal":"g"}],
			"stories":[{"epic":"e","id":"S1","title":"first","status":"IN-PROGRESS"}],
			"worklog":[{"epic":"e","story":"S2","state":"IN-PROGRESS","date":"2026-01-02"}]
			}`, true)
		var coded *cli.CodedError
		if err == nil || !errors.As(err, &coded) || coded.Code != "wip" {
			t.Fatalf("want the named `wip` refusal across the two doors, got %v", err)
		}
		if !strings.Contains(err.Error(), "its worklog leaves") {
			t.Fatalf("the clause must name the worklog, which is what declared S2, got %q", err.Error())
		}
	})

	t.Run("one-declared-per-epic-across-two-epics-is-fine", func(t *testing.T) {
		dir := gitRepo(t)
		if err := importFile(t, dir, `{
			"epics":[{"slug":"a","goal":"g"},{"slug":"b","goal":"g"}],
			"stories":[
				{"epic":"a","id":"S1","title":"first","status":"IN-PROGRESS"},
				{"epic":"b","id":"S1","title":"first","status":"IN-PROGRESS"}
			]}`, true); err != nil {
			t.Fatalf("the WIP limit is per epic, not per import: %v", err)
		}
		assertDBGreen(t, openInstance(t, dir))
	})
}

// INV-442/446/447/265/440: every imported task gets an import events row (the
// terminal ones R12 requires, plus the INV-056/440 backfill marks), and each
// worklog-bearing epic's row carries the per-row date-source map (never a flat
// batch stamp).
func assertEventsPerTerminal(t *testing.T, db *sql.DB) {
	t.Helper()
	// A5/INV-440: all four imported tasks (2 terminal, 2 backfilled OPEN) get
	// an import events row so a backdated OPEN task is distinguishable from a
	// genuine old one.
	if n := queryString(t, db,
		`SELECT COUNT(*) FROM events WHERE event='import' AND entity LIKE '#%'`); n != "4" {
		t.Fatalf("A5: want 4 imported-task import events, got %s", n)
	}
	// INV-446: the two terminal tasks (DONE, WONT-DO) are among them — the
	// R12 trail. R12 (run under assertDBGreen) enforces the terminal coverage.
	if n := queryString(t, db,
		`SELECT COUNT(DISTINCT e.entity) FROM events e JOIN tasks t ON e.entity = '#' || t.id
		 WHERE e.event='import' AND t.status IN ('DONE','WONT-DO','DUPLICATE')`); n != "2" {
		t.Fatalf("INV-446: want 2 terminal tasks carrying an import trail, got %s", n)
	}
	// INV-446: one epic import row each for done-epic (terminal + worklog),
	// gone-epic (terminal, no worklog) and live-epic (non-terminal + worklog).
	// The `/` exclusion keeps this an EPIC count: since the amendment
	// `import-events-cover-stories-and-paths` a story's own row is an
	// `epic:SLUG/SID` entity and would otherwise be counted here. The story
	// rows have their own case (TC-IMP-121).
	if n := queryString(t, db,
		`SELECT COUNT(*) FROM events
		 WHERE event='import' AND entity LIKE 'epic:%' AND entity NOT LIKE '%/%'`); n != "3" {
		t.Fatalf("INV-446: want 3 epic import events, got %s", n)
	}
	// INV-447/265/440: the source map is the per-row seq:source enumeration,
	// mixing explicit (e) and synthesized (i) — proving it is not one flat
	// stamp and that synthesized timestamps are events-marked.
	if got := queryString(t, db,
		`SELECT detail FROM events WHERE event='import' AND entity='epic:done-epic'`); got != "1:e 2:e 3:e 4:i" {
		t.Fatalf("INV-447/265: done-epic source map mismatch, got %q", got)
	}
	if got := queryString(t, db,
		`SELECT detail FROM events WHERE event='import' AND entity='epic:live-epic'`); got != "1:e" {
		t.Fatalf("INV-447: live-epic source map mismatch, got %q", got)
	}
}

// ---- one field, one name (amendment `one-name-for-the-criterion-field`) ----

// TestImportCriterionSpellingsAgree drives both accepted corpus spellings to
// the column and compares the STORED values against each other and against
// the input. Two independent "it imported" checks would pass against a
// decoder that accepted the alias and wrote something else — the failure
// mode this test exists for is a spelling that decodes and then drifts.
func TestImportCriterionSpellingsAgree(t *testing.T) {
	const want = "owner attests the migration"
	stored := func(slug, criteria string) string {
		t.Helper()
		dir := gitRepo(t)
		body := `{"epics":[{"slug":"` + slug + `","goal":"g","criteria":[` + criteria + `]}]}`
		if err := importFile(t, dir, body, true); err != nil {
			t.Fatalf("import %s: %v", body, err)
		}
		return queryString(t, openInstance(t, dir),
			`SELECT criterion FROM epic_criteria WHERE epic='`+slug+`'`)
	}
	byName := stored("a", `{"text":"`+want+`"}`)
	byAlias := stored("b", `{"criterion":"`+want+`"}`)
	byBoth := stored("c", `{"text":"`+want+`","criterion":"`+want+`"}`)
	if byName != want {
		t.Fatalf("the tool-wide name must reach the column intact: got %q, want %q", byName, want)
	}
	if byAlias != byName {
		t.Fatalf("the alias must store what the name stores: alias %q vs name %q", byAlias, byName)
	}
	if byBoth != byName {
		t.Fatalf("both keys with one value must store that value once: got %q vs %q", byBoth, byName)
	}
}

// TestImportCriterionBothSpellingsRefused pins §6.2's `usage` refusal AND the
// distinction that forces the decoded fields to be pointers: `"text": ""` is
// a value that contradicts a non-empty `criterion`, while an omitted `text`
// is not. A pair of plain strings renders those two corpora identically, so
// this test is what fails if the representation is flattened back.
func TestImportCriterionBothSpellingsRefused(t *testing.T) {
	cases := []struct {
		name, criteria string
		wantRefusal    bool
	}{
		{"different-values", `{"text":"one claim","criterion":"another claim"}`, true},
		{"present-empty-contradicts", `{"text":"","criterion":"a value"}`, true},
		{"absent-does-not-contradict", `{"criterion":"a value"}`, false},
		{"same-value-is-redundant-not-contradictory", `{"text":"v","criterion":"v"}`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := gitRepo(t)
			err := importFile(t, dir,
				`{"epics":[{"slug":"e","goal":"g","criteria":[`+tc.criteria+`]}]}`, true)
			if !tc.wantRefusal {
				if err != nil {
					t.Fatalf("%s must import, got %v", tc.criteria, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("%s must be refused", tc.criteria)
			}
			var coded *cli.CodedError
			if !errors.As(err, &coded) || coded.Code != "usage" {
				t.Fatalf("§6.2 makes this a `usage` refusal, got %v", err)
			}
			// Both spellings are named, and looked for QUOTED: the refusal's
			// own prose carries the word "criterion" (it numbers the row),
			// so a bare substring check passes against a message that names
			// only one of the two keys.
			for _, name := range []string{criterionName, criterionAlias} {
				if !strings.Contains(err.Error(), `"`+name+`"`) {
					t.Fatalf("the refusal must name %q, got %q", name, err.Error())
				}
			}
		})
	}
}

// TestImportCriterionUnknownSpelling pins the redirect and its scope: an
// unknown key inside a criteria row names BOTH accepted spellings, and an
// unknown key anywhere else does not — the criterion's two names have
// nothing to say about a mistyped task column, and a hint pasted onto every
// unknown-field refusal would be noise that a reader learns to skip.
func TestImportCriterionUnknownSpelling(t *testing.T) {
	t.Parallel()
	inCriteria := `{"epics":[{"slug":"e","goal":"g","criteria":[{"criterion_text":"x"}]}]}`
	_, err := parseJSON([]byte(inCriteria))
	if err == nil {
		t.Fatal("an unknown criteria key must be refused")
	}
	// The two accepted names are looked for QUOTED, and the redirect's own
	// framing separately. Bare `text` and `criterion` are both substrings of
	// the rejected key `criterion_text`, so the plain stdlib message contains
	// them and an unquoted check passes against a redirect that was never
	// emitted — measured, not supposed: dropping the redirect leaves this
	// test green when the names are matched bare.
	msg := err.Error()
	for _, want := range []string{
		"unknown criteria field", `"criterion_text"`,
		`"` + criterionName + `"`, `"` + criterionAlias + `"`,
	} {
		if !strings.Contains(msg, want) {
			t.Fatalf("the criteria redirect must carry %s; got %q", want, msg)
		}
	}

	elsewhere := `{"tasks":[{"titel":"x"}]}`
	_, err = parseJSON([]byte(elsewhere))
	if err == nil {
		t.Fatal("an unknown task key must be refused")
	}
	// Scope, asserted on the redirect's substance rather than on one literal:
	// neither the criteria framing nor either accepted spelling appears.
	other := err.Error()
	if strings.Contains(other, "criteria") || strings.Contains(other, criterionAlias) ||
		strings.Contains(other, "accepted") {
		t.Fatalf("an unknown key outside criteria must get the plain refusal, got %q", other)
	}
	if !strings.Contains(other, `"titel"`) {
		t.Fatalf("the plain refusal must still name the rejected key, got %q", other)
	}
}

// redirectFraming are the phrases only the criteria redirect emits. A scope
// assertion looks for these rather than for `text` or `criterion`, which are
// substrings of plenty of legitimately rejected keys.
var redirectFraming = []string{"unknown criteria field", "historical spelling", "still accepted"}

// TestImportCriterionRedirectScopeIsProvable pins what the redirect may NOT
// claim. `encoding/json` reports the rejected key's name and not its path, so
// the name is the only evidence the scope decision has; wherever that name
// could have come from somewhere other than a criteria row, the redirect
// would be asserting something unproven and the plain refusal is what an
// author gets.
func TestImportCriterionRedirectScopeIsProvable(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, corpus string
		wantKey      string
		wantRedirect bool
	}{{
		// An ACCEPTED spelling, rejected because it sits on a task. The
		// redirect's sentence would call the same key unknown and still
		// accepted at once, and would point at a row that is not the
		// defective one.
		name: "accepted-spelling-rejected-elsewhere",
		corpus: `{"tasks":[{"title":"x","status":"OPEN","criterion":"stray"}],` +
			`"epics":[{"slug":"e","goal":"g","criteria":[{"criterion":"valid"}]}]}`,
		wantKey: criterionAlias,
	}, {
		// A typo on a task whose name a criteria row happens to carry too.
		// Nothing about it concerns the criterion's two spellings.
		name: "ambiguous-name-also-outside-criteria",
		corpus: `{"tasks":[{"titel":"a mistyped task column","status":"OPEN"}],` +
			`"epics":[{"slug":"e","goal":"g","criteria":[{"text":"t","titel":"coincidence"}]}]}`,
		wantKey: "titel",
	}, {
		// Item 3's converse: a genuine criteria typo keeps its redirect even
		// though a LATER epic is malformed in an unrelated way. A scope check
		// that decoded into a criteria-shaped value would fail on the string
		// entry below and silently drop the redirect.
		name: "unrelated-malformation-elsewhere-keeps-the-redirect",
		corpus: `{"epics":[{"slug":"a","goal":"g","criteria":[{"criterion_text":"x"}]},` +
			`{"slug":"b","goal":"g","criteria":["not an object at all"]}]}`,
		wantKey:      "criterion_text",
		wantRedirect: true,
	}, {
		name:         "unique-to-criteria",
		corpus:       `{"epics":[{"slug":"e","goal":"g","criteria":[{"criterion_text":"x"}]}]}`,
		wantKey:      "criterion_text",
		wantRedirect: true,
	}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := parseJSON([]byte(tc.corpus))
			if err == nil {
				t.Fatal("an unknown key must be refused")
			}
			msg := err.Error()
			if !strings.Contains(msg, `"`+tc.wantKey+`"`) {
				t.Fatalf("the refusal must name the rejected key %q; got %q", tc.wantKey, msg)
			}
			for _, framing := range redirectFraming {
				got := strings.Contains(msg, framing)
				if got != tc.wantRedirect {
					t.Fatalf("redirect framing %q present=%v, want %v; message %q",
						framing, got, tc.wantRedirect, msg)
				}
			}
		})
	}
}

// TestImportCriterionRedirectBoundsTheRejectedKey pins the echo's bound. A
// JSON key has no character-class restriction and no length limit, and this
// refusal reaches an agent's context, so a corpus must not be able to paste
// an arbitrary payload through it. The key is attacker-controlled input on a
// message-shaped sink — the same defect class as the identifier refusals,
// closed by the same helper.
func TestImportCriterionRedirectBoundsTheRejectedKey(t *testing.T) {
	t.Parallel()
	const keyLen = 300_000
	huge := strings.Repeat("k", keyLen)
	_, err := parseJSON([]byte(
		`{"epics":[{"slug":"e","goal":"g","criteria":[{"` + huge + `":"x"}]}]}`))
	if err == nil {
		t.Fatal("an unknown criteria key must be refused")
	}
	msg := err.Error()
	if !strings.Contains(msg, redirectFraming[0]) {
		t.Fatalf("this corpus must still take the redirect, or the bound is untested; got %q", msg)
	}
	if strings.Contains(msg, huge) {
		t.Fatal("the refusal reproduced the whole key verbatim")
	}
	// A generous ceiling: the point is that the message's size is a property
	// of the message and not of the corpus.
	const ceiling = 512
	if len(msg) > ceiling {
		t.Fatalf("the refusal is %d bytes for a %d-byte key; it must stay under %d",
			len(msg), keyLen, ceiling)
	}
}

// TestImportUnknownFieldBoundsTheRejectedKeyEverywhere pins the same bound on
// the path the redirect does NOT take. Scoping the redirect to keys unique to
// criteria objects closed a misattribution, and in doing so it routed every
// other unknown key back to the generic branch — which echoed the stdlib's
// message, and that message embeds the rejected key whole. Measured at 300086
// bytes for a 300000-byte key on a `tasks[]` row, i.e. the flood door was not
// closed but moved. Only the unknown-field shape is rebuilt here: the third
// case below is the reason, since a decode error that names an offset is
// short and useful and truncating it would buy nothing.
func TestImportUnknownFieldBoundsTheRejectedKeyEverywhere(t *testing.T) {
	t.Parallel()
	const keyLen = 300_000
	huge := strings.Repeat("k", keyLen)

	_, err := parseJSON([]byte(
		`{"tasks":[{"title":"t","status":"OPEN","` + huge + `":"x"}]}`))
	if err == nil {
		t.Fatal("an unknown task key must be refused")
	}
	msg := err.Error()
	if strings.Contains(msg, huge) {
		t.Fatal("the refusal reproduced the whole key verbatim")
	}
	const ceiling = 512
	if len(msg) > ceiling {
		t.Fatalf("the refusal is %d bytes for a %d-byte key; it must stay under %d",
			len(msg), keyLen, ceiling)
	}

	// An ordinary key is still named in full: the bound is a ceiling, not a
	// blanket truncation, and a refusal that hid the key would be worse than
	// the one it replaced.
	_, err = parseJSON([]byte(`{"tasks":[{"title":"t","status":"OPEN","titel":"x"}]}`))
	if err == nil || !strings.Contains(err.Error(), `"titel"`) {
		t.Fatalf("an ordinary unknown key must still be named: %v", err)
	}

	// A decode error that is not the unknown-field shape keeps its own text.
	_, err = parseJSON([]byte(`{"tasks":[{"title":"t",,}]}`))
	if err == nil || !strings.Contains(err.Error(), "invalid character") {
		t.Fatalf("a malformed document must keep the stdlib's diagnostic: %v", err)
	}
}

// TestImportCriterionMissingTextRefused pins the corpus door's half of one
// field's rules: a criteria row with no text is refused BEFORE the INSERT,
// in the same class the verb door refuses it (`usage`), naming both accepted
// spellings and where in the corpus the row sits. Left to the schema it
// would arrive as SQLite's `constraint` refusal quoting the non-empty CHECK
// on `epic_criteria.criterion`, which names neither.
func TestImportCriterionMissingTextRefused(t *testing.T) {
	t.Parallel()
	for _, criteria := range []string{`{}`, `{"text":null,"criterion":null}`, `{"met":false}`} {
		t.Run(criteria, func(t *testing.T) {
			t.Parallel()
			c, err := parseJSON([]byte(
				`{"epics":[{"slug":"e","goal":"g","criteria":[{"text":"first"},` + criteria + `]}]}`))
			if err != nil {
				t.Fatalf("the corpus must decode; the defect is semantic: %v", err)
			}
			err = c.validate(true)
			if err == nil {
				t.Fatalf("a criteria row carrying no text must be refused: %s", criteria)
			}
			var coded *cli.CodedError
			if !errors.As(err, &coded) || coded.Code != "usage" {
				t.Fatalf("the verb door refuses this as `usage`; the corpus door gave %v", err)
			}
			msg := err.Error()
			for _, want := range []string{
				"epics[] row 1", `epic "e"`, "criteria[] row 2",
				`"` + criterionName + `"`, `"` + criterionAlias + `"`,
			} {
				if !strings.Contains(msg, want) {
					t.Fatalf("the refusal must carry %s; got %q", want, msg)
				}
			}
		})
	}
}

// TestImportCriterionWhitespaceOnlyRefused is the corpus half of TC-REG-34
// (task #172, amendment `a-given-flag-carries-text`). The door's predicate
// widened from a bare `cr.text() != ""` to `!blankText(cr.text())`: a
// criterion of nothing but spaces is non-empty by `len()`, so it satisfied
// the `epic_criteria.criterion` CHECK and landed as an open acceptance
// criterion that says nothing — countable by `epic close`, attestable by
// `criteria met`. `criteria add` has refused exactly that since #163, and
// §10 makes the corpus field and the flag ONE field, so the two doors cannot
// hold it to two emptiness tests.
//
// Nothing about the refusal moves: the class stays `usage`, the message
// stays the one sentence (`carries no criterion text` is true of every shape
// of nothing), the two-spelling tail stays, and the locator stays the
// corpus's own. The row numbers are asserted on a corpus whose SECOND epic's
// SECOND criterion is the blank one, so `epics[] row 2 … criteria[] row 2`
// proves the indices are 1-based corpus positions and not the loop's.
func TestImportCriterionWhitespaceOnlyRefused(t *testing.T) {
	t.Parallel()
	for name, criteria := range map[string]string{
		"text spaces":     `{"text":"   "}`,
		"text tab":        `{"text":"\t"}`,
		"alias spelling":  `{"criterion":"   "}`,
		"newline padding": `{"text":" \n "}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c, err := parseJSON([]byte(
				`{"epics":[{"slug":"first","goal":"g","criteria":[{"text":"a real one"}]},` +
					`{"slug":"second","goal":"g","criteria":[{"text":"a real one"},` + criteria + `]}]}`))
			if err != nil {
				t.Fatalf("the corpus must decode; the defect is semantic: %v", err)
			}
			err = c.validate(true)
			if err == nil {
				t.Fatalf("a criteria row carrying only whitespace must be refused: %s", criteria)
			}
			var coded *cli.CodedError
			if !errors.As(err, &coded) || coded.Code != "usage" {
				t.Fatalf("the verb door refuses this as `usage`; the corpus door gave %v", err)
			}
			msg := err.Error()
			for _, want := range []string{
				"epics[] row 2", `epic "second"`, "criteria[] row 2",
				"carries no criterion text",
				`"` + criterionName + `"`, `"` + criterionAlias + `"`,
			} {
				if !strings.Contains(msg, want) {
					t.Fatalf("the refusal must carry %s; got %q", want, msg)
				}
			}
		})
	}

	// The negative control: a criterion that carries text still imports, so
	// this widened a predicate rather than closing the door.
	t.Run("real text is admitted", func(t *testing.T) {
		t.Parallel()
		c, err := parseJSON([]byte(
			`{"epics":[{"slug":"e","goal":"g","criteria":[{"text":"  a padded but real criterion  "}]}]}`))
		if err != nil {
			t.Fatalf("the corpus must decode: %v", err)
		}
		if err := c.validate(true); err != nil {
			t.Fatalf("a criterion carrying text must be admitted, padding included: %v", err)
		}
	})
}

// TestUnknownJSONFieldMatchesStdlib pins the one thing the criteria redirect
// borrows from outside this repository: encoding/json returns a bare
// error string for `DisallowUnknownFields`, with no typed error and no field
// path, so `unknownJSONField` matches its wording. A toolchain that reworded
// it must fail a test rather than silently drop every redirect back to the
// generic message, which is a regression nothing else would notice.
func TestUnknownJSONFieldMatchesStdlib(t *testing.T) {
	t.Parallel()
	var v struct {
		Known string `json:"known"`
	}
	dec := json.NewDecoder(strings.NewReader(`{"stranger":1}`))
	dec.DisallowUnknownFields()
	err := dec.Decode(&v)
	if err == nil {
		t.Fatal("DisallowUnknownFields must reject an undeclared key")
	}
	got, ok := unknownJSONField(err)
	if !ok || got != "stranger" {
		t.Fatalf("encoding/json's unknown-field wording changed (%v): unknownJSONField gave (%q, %v). "+
			"parseJSON's criteria redirect reads that wording — re-derive it there.", err, got, ok)
	}
	// A different decode failure must NOT be mistaken for an unknown field:
	// the redirect would then fire on a corpus that never named a bad key.
	// The counter-example is a real stdlib error, not a hand-built one, so
	// it stays a decode failure the importer can actually meet.
	other := json.NewDecoder(strings.NewReader(`{"known":1}`)).Decode(&v)
	if other == nil {
		t.Fatal("a type mismatch must fail the decode")
	}
	if name, ok := unknownJSONField(other); ok {
		t.Fatalf("a non-unknown-field error must not yield a field name, got %q (from %v)", name, other)
	}
}

// ---- md-table parser ----

func TestImportMdTableParser(t *testing.T) {
	doc := "## paths\n" +
		"| class | scope | root | ephemeral |\n" +
		"| --- | --- | --- | --- |\n" +
		"| src | web | web/src | false |\n" +
		"\n## tasks\n" +
		"| title | status | note |\n" +
		"| --- | --- | --- |\n" +
		"| a task | OPEN | hello |\n"
	c, err := parseMdTable([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Paths) != 1 || c.Paths[0].Class != "src" || c.Paths[0].Scope != "web" {
		t.Fatalf("md-table paths: %+v", c.Paths)
	}
	if len(c.Tasks) != 1 || c.Tasks[0].Title != "a task" || c.Tasks[0].Status != statusOpen {
		t.Fatalf("md-table tasks: %+v", c.Tasks)
	}

	bad := "## tasks\n| title | bogus |\n| --- | --- |\n| t | x |\n"
	if _, err := parseMdTable([]byte(bad)); err == nil {
		t.Fatal("an unknown column must be refused")
	}
}

// A9: every md-table malformation is a loud refuse, never a silent drop.
func TestImportMdTableRefusals(t *testing.T) {
	cases := []struct{ name, doc, want string }{
		{"missing-separator", "## tasks\n| title | status |\n", "separator"},
		{"bad-separator", "## tasks\n| title | status |\n| xxx | yyy |\n| a | OPEN |\n", "separator"},
		{"duplicate-section", "## tasks\n| title |\n| --- |\n| a |\n\n## tasks\n| title |\n| --- |\n| b |\n", "duplicate"},
		{"cell-count", "## tasks\n| title | status |\n| --- | --- |\n| only-one |\n", "cells"},
		{"unknown-section", "## bogus\n| a |\n| --- |\n| x |\n", "unknown section"},
		{"unknown-section-empty", "## bogus\n", "unknown section"},
		{
			"bad-dup-of",
			"## tasks\n| title | status | dup_of |\n| --- | --- | --- |\n| a | DUPLICATE | notanumber |\n", "dup_of",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseMdTable([]byte(tc.doc))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("%s: want a refuse mentioning %q, got %v", tc.name, tc.want, err)
			}
		})
	}
}

// The empty-corpus refusal quotes `corpusSections` back at the author, so a
// section the readers accept and that list omits would be a message telling
// someone their correct heading is not a heading. The list is ordered (the
// message needs a stable order) and `knownColumns` is not, so the two are
// compared as sets here rather than the message deriving one from the other.
func TestCorpusSectionsMatchColumns(t *testing.T) {
	t.Parallel()
	if len(corpusSections) != len(knownColumns) {
		t.Fatalf("corpusSections has %d entries, knownColumns has %d", len(corpusSections), len(knownColumns))
	}
	for _, s := range corpusSections {
		if _, ok := knownColumns[s]; !ok {
			t.Errorf("corpusSections names %q, which no reader accepts", s)
		}
	}
}

// The two empty-corpus reasons are indistinguishable from the parsed rows —
// both corpora are zero-valued — so this pins the discriminator itself over
// both readers, at the unit level the txtar fixture cannot reach.
func TestRecognizedSections(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, reader, doc string
		want              int
	}{
		{"md-bare-table", formatMdTable, "| a | b |\n| --- | --- |\n| 1 | 2 |\n", 0},
		{"md-prose-only", formatMdTable, "just prose, no heading and no table\n", 0},
		{"md-empty-section", formatMdTable, "## tasks\n| title |\n| --- |\n", 1},
		{"md-two-sections", formatMdTable, "## tasks\n\n## paths\n", 2},
		{"json-empty-object", formatJSON, "{}", 0},
		{"json-empty-array", formatJSON, `{"tasks":[]}`, 1},
		{"json-two-keys", formatJSON, `{"tasks":[],"paths":[]}`, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := recognizedSections([]byte(tc.doc), tc.reader); got != tc.want {
				t.Fatalf("recognizedSections(%s) = %d, want %d", tc.name, got, tc.want)
			}
		})
	}
}

// ---- determinism (INV-264) ----

func TestImportSourceMapDeterministic(t *testing.T) {
	dir := gitRepo(t)
	sha := commitAt(t, dir, "2026-01-02T00:00:00+00:00", "2026-01-02T00:00:00+00:00")
	body := `{
      "epics":[{"slug":"e","goal":"g","status":"CLOSED","close_sweep":"2026-01-09"}],
      "stories":[{"epic":"e","id":"S1","title":"t","status":"DONE"}],
      "worklog":[
        {"epic":"e","story":"S1","state":"IN-PROGRESS","date":"2026-01-01"},
        {"epic":"e","story":"S1","state":"DONE","commits":"` + sha + `"}
      ]
    }`
	detail1 := importForDetail(t, dir, body)

	// A second repo with the identical forged commit yields the identical git
	// object id (empty commit, same identity/date/message), so the cited sha
	// resolves there too and the second import derives the same map.
	dir2 := gitRepo(t)
	sha2 := commitAt(t, dir2, "2026-01-02T00:00:00+00:00", "2026-01-02T00:00:00+00:00")
	if sha2 != sha {
		t.Fatalf("forged empty commit should be reproducible: %s vs %s", sha, sha2)
	}
	detail2 := importForDetail(t, dir2, body)
	if detail1 != detail2 {
		t.Fatalf("source map must be deterministic: %q vs %q", detail1, detail2)
	}
	if detail1 != "1:e 2:g" {
		t.Fatalf("INV-265: want the per-row map 1:e 2:g, got %q", detail1)
	}
}

func importForDetail(t *testing.T, dir, body string) string {
	t.Helper()
	if err := importFile(t, dir, body, true); err != nil {
		t.Fatalf("import: %v", err)
	}
	db := openInstance(t, dir)
	return queryString(t, db, `SELECT detail FROM events WHERE event='import' AND entity='epic:e'`)
}

// ---- future bound (INV-548) at the Go level ----

func TestImportFutureDateRefused(t *testing.T) {
	dir := gitRepo(t)
	body := `{"tasks":[{"title":"tomorrow","status":"OPEN","date":"2999-01-01"}]}`
	err := importFile(t, dir, body, true)
	if err == nil || !strings.Contains(err.Error(), "future") {
		t.Fatalf("a future-dated row must be refused naming the future bound, got %v", err)
	}
}

// ---- the epic anchor is bounded at the door too (amendment
// epics-created-at-is-bounded-and-shaped) ----

// TestImportFutureEpicCreatedAtRefused is the door assertion: an explicit
// corpus created_at later than the import moment is refused, and the refusal
// locates the epic. Before the amendment this corpus imported at exit 0 and
// stored the future anchor, which switches R10 trigger (b) off for the epic's
// whole life.
func TestImportFutureEpicCreatedAtRefused(t *testing.T) {
	dir := gitRepo(t)
	body := `{"epics":[{"slug":"future-epic","goal":"g","created_at":"2999-01-01"}]}`
	err := importFile(t, dir, body, true)
	if err == nil {
		t.Fatal("a future explicit created_at must be refused")
	}
	for _, want := range []string{
		`epics[] row 1 (epic "future-epic") created_at dates 2999-01-01`,
		"a future date is not an event date",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("the refusal must read %q, got %q", want, err.Error())
		}
	}
}

// TestImportFutureEpicCloseSweepRefused covers the derived branch's own
// corpus-supplied input: a CLOSED epic with no worklog rows anchors on its
// close_sweep, which reached the anchor unbounded before the amendment.
func TestImportFutureEpicCloseSweepRefused(t *testing.T) {
	dir := gitRepo(t)
	body := `{"epics":[{"slug":"swept-epic","goal":"g","status":"CLOSED",` +
		`"close_sweep":"2999-01-01","status_note":"done"}]}`
	err := importFile(t, dir, body, true)
	if err == nil {
		t.Fatal("a future close_sweep must be refused before it anchors created_at")
	}
	if want := `epics[] row 1 (epic "swept-epic") close_sweep dates 2999-01-01`; !strings.Contains(err.Error(), want) {
		t.Fatalf("the refusal must read %q, got %q", want, err.Error())
	}
}

// TestEpicCreatedAtDerivation asserts the accepting half — the boundary the
// bound must not swallow, and the three derivation paths, none of which the
// new call may move.
func TestEpicCreatedAtDerivation(t *testing.T) {
	t.Parallel()
	const worklogDay = "2025-06-01T00:00:00Z"
	im := &importer{moment: pastMoment, legacy: true}
	for name, tc := range map[string]struct {
		row      epicRow
		earliest map[string]string
		want     string
	}{
		"an explicit created_at exactly equal to the import moment is accepted": {
			row:  epicRow{Slug: "e", CreatedAt: pastMoment},
			want: pastMoment,
		},
		"an explicit past created_at is normalised and kept": {
			row:  epicRow{Slug: "e", CreatedAt: "2025-06-01"},
			want: worklogDay,
		},
		"the earliest worklog date anchors an epic with no explicit field": {
			row:      epicRow{Slug: "e"},
			earliest: map[string]string{"e": worklogDay},
			want:     worklogDay,
		},
		"a past close_sweep anchors a CLOSED epic with no worklog": {
			row:  epicRow{Slug: "e", Status: epicClosed, CloseSweep: "2025-06-01"},
			want: worklogDay,
		},
		"an epic with neither falls to the import moment": {
			row:  epicRow{Slug: "e"},
			want: pastMoment,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// The close_sweep candidate is resolved at the door now
			// (amendment
			// close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store),
			// so the derivation is driven through the same two calls
			// insertEpics makes rather than through a hand-built candidate.
			sweep, err := im.resolveCloseSweep(tc.row, epicLocator(0, tc.row.Slug))
			if err != nil {
				t.Fatalf("the row's close_sweep must be accepted: %v", err)
			}
			got, err := im.epicCreatedAt(0, tc.row, sweep, tc.earliest)
			if err != nil {
				t.Fatalf("the row must be accepted: %v", err)
			}
			if got != tc.want {
				t.Fatalf("created_at = %q, want %q", got, tc.want)
			}
		})
	}
}

// ---- the corpus close_sweep is canonicalized at the door (amendment
// close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store) ----

// sweptEpicSlug is the one epic every close_sweep corpus below declares; the
// refusals quote it back, so it is spelled once.
const sweptEpicSlug = "swept-epic"

// closedEpicCorpus is one CLOSED epic carrying the given close_sweep, and
// optionally an explicit created_at — the two-field row that pins WHERE the
// resolver lives.
func closedEpicCorpus(sweep, createdAt string) string {
	created := ""
	if createdAt != "" {
		created = `,"created_at":` + strconv.Quote(createdAt)
	}
	return `{"epics":[{"slug":` + strconv.Quote(sweptEpicSlug) + `,"goal":"g","status":"CLOSED",` +
		`"status_note":"done","close_sweep":` + strconv.Quote(sweep) + created + `}]}`
}

// storedSweep imports the corpus and returns the (close_sweep, created_at)
// pair the epics row actually holds — read from the database, never inferred
// from the corpus.
func storedSweep(t *testing.T, body string) (string, string) {
	t.Helper()
	dir := gitRepo(t)
	if err := importFile(t, dir, body, true); err != nil {
		t.Fatalf("the corpus must import: %v", err)
	}
	db := openInstance(t, dir)

	return queryString(t, db, `SELECT close_sweep FROM epics`),
		queryString(t, db, `SELECT created_at FROM epics`)
}

// TestImportCanonicalizesCloseSweep is the door's accepting half: a corpus
// close_sweep is stored as the UTC DAY of the parsed instant — `epic close`'s
// own form and the one §7's R17 judges the column against — while the derived
// created_at keeps the TIMESTAMP form it has always had. Before the amendment
// the RFC3339 leg stored its string verbatim, a shape no verb can write.
//
// The verbatim leg is not redundant with it: a canonicalizer tested only on
// the values it rewrites is indistinguishable from one that rewrites
// everything.
func TestImportCanonicalizesCloseSweep(t *testing.T) {
	for name, tc := range map[string]struct {
		corpus            string
		wantSweep, wantAt string
	}{
		// The anchor is UNMOVED by the amendment: it stays normalizeExplicit's
		// result, the instant itself, which for an RFC3339 corpus value is not
		// midnight. Only the COLUMN changes form.
		"an RFC3339 close_sweep is stored as its UTC day": {
			corpus:    closedEpicCorpus("2026-01-05T10:20:30Z", ""),
			wantSweep: "2026-01-05",
			wantAt:    "2026-01-05T10:20:30Z",
		},
		"a day-only close_sweep is stored unchanged": {
			corpus:    closedEpicCorpus("2026-01-05", ""),
			wantSweep: "2026-01-05",
			wantAt:    "2026-01-05T00:00:00Z",
		},
		// The both-fields row: the resolver runs at the top of insertEpics's
		// loop body, so the column is canonicalized even though the explicit
		// created_at makes epicCreatedAt return before sweepAnchor's branch.
		// Against a resolver placed there this leg stores the raw string.
		"an explicit created_at does not exempt the close_sweep": {
			corpus:    closedEpicCorpus("2026-01-05T10:20:30Z", "2025-06-01"),
			wantSweep: "2026-01-05",
			wantAt:    "2025-06-01T00:00:00Z",
		},
	} {
		t.Run(name, func(t *testing.T) {
			gotSweep, gotAt := storedSweep(t, tc.corpus)
			if gotSweep != tc.wantSweep {
				t.Errorf("close_sweep = %q, want %q", gotSweep, tc.wantSweep)
			}
			if gotAt != tc.wantAt {
				t.Errorf("created_at = %q, want %q", gotAt, tc.wantAt)
			}
		})
	}
}

// TestImportRefusesUnshapedCloseSweep is the refusing half. Each leg names the
// corpus row, the bounded slug and `close_sweep` — the FIELD, not created_at,
// because the value the operator must fix is the one the corpus supplied — and
// each rides the existing `date` code, no new refusal class.
//
// The both-fields leg is the discriminator: against a resolver hanging off
// sweepAnchor it imports at exit 0, that branch never running for a row that
// carries an explicit created_at.
func TestImportRefusesUnshapedCloseSweep(t *testing.T) {
	for name, tc := range map[string]struct{ corpus, want string }{
		"a non-date close_sweep is refused": {
			corpus: closedEpicCorpus("swept", ""),
			want:   `epics[] row 1 (epic "swept-epic") close_sweep: unparseable date "swept" (want YYYY-MM-DD)`,
		},
		"an explicit created_at does not exempt an unparseable close_sweep": {
			corpus: closedEpicCorpus("swept", "2025-06-01"),
			want:   `epics[] row 1 (epic "swept-epic") close_sweep: unparseable date "swept" (want YYYY-MM-DD)`,
		},
		// The year guard: both values are valid RFC3339 and both leave the
		// four-digit range on the UTC conversion. checkBounds cannot catch
		// either — its future clause is a lexical compare, and '1' < '2' and
		// '-' < '2' both read as "not future".
		"a close_sweep whose UTC year rolls past 9999 is refused": {
			corpus: closedEpicCorpus("9999-12-31T23:00:00-05:00", ""),
			want: `epics[] row 1 (epic "swept-epic") close_sweep: date "9999-12-31T23:00:00-05:00" ` +
				`converts to UTC year 10000, outside the four-digit range 0000..9999`,
		},
		"a close_sweep whose UTC year rolls below 0000 is refused": {
			corpus: closedEpicCorpus("0000-01-01T00:30:00+01:00", ""),
			want: `epics[] row 1 (epic "swept-epic") close_sweep: date "0000-01-01T00:30:00+01:00" ` +
				`converts to UTC year -1, outside the four-digit range 0000..9999`,
		},
		// The guard's SECOND consumer: it sits in the shared explicit-date
		// helper, so an epic's explicit created_at is held to it too — the gap
		// epics-created-at-is-bounded-and-shaped left latent when it bounded
		// the range but not the year's width.
		"a created_at whose UTC year rolls past 9999 is refused": {
			corpus: `{"epics":[{"slug":"rolled-epic","goal":"g",` +
				`"created_at":"9999-12-31T23:00:00-05:00"}]}`,
			want: `epics[] row 1 (epic "rolled-epic") created_at: date "9999-12-31T23:00:00-05:00" ` +
				`converts to UTC year 10000, outside the four-digit range 0000..9999`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := gitRepo(t)
			err := importFile(t, dir, tc.corpus, true)
			if err == nil {
				t.Fatal("the corpus must be refused")
			}
			var coded *cli.CodedError
			if !errors.As(err, &coded) || coded.Code != "date" {
				t.Fatalf("the refusal must carry the existing `date` code, got %v", err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("the refusal must read %q, got %q", tc.want, err.Error())
			}
		})
	}
}

// ---- A4/T1: a sha-shaped typo is stored verbatim (R5 flags it end-to-end
// in internal/cli/testdata/import-typo.txtar — a cross-package verify call
// here would cycle verify→load→verb) ----

func TestImportShaTypoStoredVerbatim(t *testing.T) {
	dir := gitRepo(t)
	commitAt(t, dir, "2026-01-01T00:00:00+00:00", "2026-01-01T00:00:00+00:00")
	body := `{
      "epics":[{"slug":"e","goal":"g"}],
      "stories":[{"epic":"e","id":"S1","title":"t"}],
      "worklog":[{"epic":"e","story":"S1","state":"IN-PROGRESS","commits":"abcdef1","date":"2026-01-02"}]
    }`
	if err := importFile(t, dir, body, true); err != nil {
		t.Fatalf("import: %v", err)
	}
	db := openInstance(t, dir)
	// A lone unresolvable sha-shaped token is a typo kept verbatim (not
	// dropped, not rewritten) so the commit rule R5 can flag it (§6.2, INV-262).
	if got := queryString(t, db, `SELECT commits FROM worklog WHERE epic='e'`); got != "abcdef1" {
		t.Fatalf("T1: a sha-shaped typo must be stored verbatim, got %q", got)
	}
}

// ---- A10/T4: legacy: is stored in one canonical space-normalized form ----

func TestImportLegacyCommitsNormalized(t *testing.T) {
	gitRepo(t)
	im := newImporter(t)
	// No space after the colon → normalized to the canonical "legacy: ".
	ep := resolvedEpisode{epic: "e", story: "S1", state: statusDone, commits: "legacy:no-space"}
	got, err := im.resolveEpisode(context.Background(), ep)
	if err != nil {
		t.Fatal(err)
	}
	if got.commits != "legacy: no-space" {
		t.Fatalf("A10: legacy: prefix must normalize to one space, got %q", got.commits)
	}
}

// ---- T3: each without-legacy relaxation is refused on its own ----

func TestImportWithoutLegacyPerRelaxation(t *testing.T) {
	cases := []struct{ name, body, want string }{
		{
			"terminal-task",
			`{"tasks":[{"title":"t","status":"DONE","note":"closed: x"}]}`, "terminal",
		},
		{
			"terminal-epic",
			`{"epics":[{"slug":"e","goal":"g","status":"DISSOLVED","status_note":"x"}]}`, "terminal",
		},
		{
			"terminal-story",
			`{"epics":[{"slug":"e","goal":"g"}],"stories":[{"epic":"e","id":"S1","title":"t","status":"DONE"}]}`, "terminal",
		},
		{
			"legacy-commits",
			`{"epics":[{"slug":"e","goal":"g"}],"stories":[{"epic":"e","id":"S1","title":"t"}],` +
				`"worklog":[{"epic":"e","story":"S1","state":"IN-PROGRESS","commits":"legacy: foo"}]}`, "legacy: commits",
		},
		{
			"synthesized-date",
			`{"epics":[{"slug":"e","goal":"g"}],"stories":[{"epic":"e","id":"S1","title":"t"}],` +
				`"worklog":[{"epic":"e","story":"S1","state":"IN-PROGRESS"}]}`, "synthesized import-time date",
		},
		// An EXPLICIT date is NOT a --legacy relaxation (§6.2/RC-1); its
		// admission is proven by TestImportExplicitDateWithoutLegacy below.
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := gitRepo(t)
			err := importFile(t, dir, tc.body, false)
			if err == nil {
				t.Fatalf("%s: must be refused without --legacy", tc.name)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("%s: refusal should mention %q, got %v", tc.name, tc.want, err)
			}
		})
	}
}

// ---- RC-1: an explicit date is admitted without --legacy (only a
// synthesized import-time date is a relaxation), and it is still
// events-marked so it cannot be a hidden forgery ----

func TestImportExplicitDateWithoutLegacy(t *testing.T) {
	dir := gitRepo(t)
	if err := importFile(t, dir,
		`{"tasks":[{"title":"explicit","status":"OPEN","date":"2026-01-02"}]}`, false); err != nil {
		t.Fatalf("an explicit-dated task must import without --legacy, got %v", err)
	}
	db := openInstance(t, dir)
	if got := queryString(t, db, `SELECT created_at FROM tasks WHERE title='explicit'`); got[:dayLen] != "2026-01-02" {
		t.Fatalf("RC-1: the explicit date must be recorded, got %s", got)
	}
	// The backfill mark (A5) survives: an explicit-dated task still carries an
	// import events row, which is what keeps it from being a hidden forgery.
	if n := queryString(t, db,
		`SELECT COUNT(*) FROM events e JOIN tasks t ON e.entity='#'||t.id
		 WHERE e.event='import' AND t.title='explicit'`); n != "1" {
		t.Fatalf("RC-1: an explicit-dated task must still be events-marked, got %s", n)
	}
}

func TestImportDatelessTaskNeedsLegacy(t *testing.T) {
	dir := gitRepo(t)
	// A dateless task falls to the synthesized import moment, which needs --legacy.
	err := importFile(t, dir, `{"tasks":[{"title":"dateless","status":"OPEN"}]}`, false)
	if err == nil || !strings.Contains(err.Error(), "synthesized import-time date") {
		t.Fatalf("RC-1: a dateless task must be refused without --legacy, got %v", err)
	}
}

// ---- RC-3: a re-imported epic slug or (class,scope) path refuses cleanly ----

func TestImportExistingEpicAndPathRefuse(t *testing.T) {
	dir := gitRepo(t)
	seedInstance(t, dir)
	if err := importOnce(t, dir,
		`{"paths":[{"class":"src","scope":"web","root":"web/src"}],"epics":[{"slug":"e","goal":"g"}]}`,
		false); err != nil {
		t.Fatalf("first import: %v", err)
	}
	if err := importOnce(t, dir, `{"epics":[{"slug":"e","goal":"g2"}]}`, false); err == nil ||
		!strings.Contains(err.Error(), "already exists") {
		t.Fatalf("RC-3: re-importing an epic slug must refuse cleanly, got %v", err)
	}
	if err := importOnce(t, dir,
		`{"paths":[{"class":"src","scope":"web","root":"web/src"}]}`, false); err == nil ||
		!strings.Contains(err.Error(), "already exists") {
		t.Fatalf("RC-3: re-importing a (class,scope) path must refuse cleanly, got %v", err)
	}
}

// ---- #142: an epic that received terminal story rows takes an import row ----

// TestImportEventsPerTerminalStory pins §10's third obligation arm (rev 3.70,
// amendment `r12-story-half-names-its-discriminator`). R12's story half
// matches a DISSOLVED story through its own DISSOLVED worklog row or through
// the epic's `import` events row, and the explicit `stories` section is the
// one lawful producer of a terminal story with NO worklog row at all — so
// without this row the corpus the ruling declares lawful imports green and
// leaves the instance R12-red, which assertDBGreen is here to catch.
//
// Both shapes are driven in their own instance, because the epic reaches the
// writer by two routes: declared in the same corpus, and already present with
// the corpus carrying stories alone. In neither is the epic terminal and in
// neither does it receive a worklog row, so the other two arms cannot account
// for the row. The "never two" clause is per batch and is asserted as such:
// one corpus, one row for the epic it names.
func TestImportEventsPerTerminalStory(t *testing.T) {
	cases := []struct {
		name   string
		before string // an earlier corpus, or empty
		corpus string
	}{
		{
			name: "declared-in-the-same-corpus",
			corpus: `{"epics":[{"slug":"e","goal":"g"}],
			          "stories":[{"epic":"e","id":"S1","title":"t","status":"DISSOLVED"}]}`,
		},
		{
			name:   "stories-only-into-an-epic-already-in-the-instance",
			before: `{"epics":[{"slug":"e","goal":"g"}]}`,
			corpus: `{"stories":[{"epic":"e","id":"S1","title":"t","status":"DISSOLVED"}]}`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := gitRepo(t)
			seedInstance(t, dir)
			if c.before != "" {
				if err := importOnce(t, dir, c.before, true); err != nil {
					t.Fatalf("seeding corpus: %v", err)
				}
				// The epic alone owes no row: not terminal, no worklog
				// rows, no terminal story yet.
				db := openInstance(t, dir)
				if n := queryString(t, db,
					`SELECT COUNT(*) FROM events WHERE event='import' AND entity LIKE 'epic:%'`); n != "0" {
					t.Fatalf("a bare non-terminal epic owes no import row, got %s", n)
				}
			}
			if err := importOnce(t, dir, c.corpus, true); err != nil {
				t.Fatalf("import: %v", err)
			}
			db := openInstance(t, dir)
			if n := queryString(t, db,
				`SELECT COUNT(*) FROM events WHERE event='import' AND entity='epic:e'`); n != "1" {
				t.Fatalf("want exactly one epic import events row, got %s", n)
			}
			// Empty detail: the epic received no worklog rows, so there is
			// no date-source map to carry.
			if got := queryString(t, db,
				`SELECT detail FROM events WHERE event='import' AND entity='epic:e'`); got != "" {
				t.Fatalf("a worklog-free epic's row carries no source map, got %q", got)
			}
			assertDBGreen(t, db)
		})
	}
}

// ---- T2: a single summary events row leaves other terminal tasks R12-red ----

func TestImportEventsPerTerminalNegative(t *testing.T) {
	dir := gitRepo(t)
	seedInstance(t, dir)
	db := openInstance(t, dir)
	ctx := context.Background()
	for _, ins := range []string{
		`INSERT INTO tasks (title,status,status_note,created_at,updated_at)
		   VALUES ('a','DONE','done x','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`,
		`INSERT INTO tasks (title,status,status_note,created_at,updated_at)
		   VALUES ('b','DONE','done y','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`,
		`INSERT INTO events (at,entity,event,detail)
		   VALUES ('2026-01-01T00:00:00Z','#1','import','import DONE (date:i)')`,
	} {
		if _, err := db.ExecContext(ctx, ins); err != nil {
			t.Fatal(err)
		}
	}
	vs, err := rules.DBOnly(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	var r12 []string
	for _, v := range vs {
		if v.Rule == "R12" {
			r12 = append(r12, v.Message)
		}
	}
	// INV-446 negative: the lone summary row covers #1; #2 stays red — a
	// single aggregated events row is NOT sufficient for a batch of terminals.
	if len(r12) != 1 || !strings.Contains(r12[0], "#2") {
		t.Fatalf("R12 must report the uncovered terminal task #2 and only it, got %v", r12)
	}
}

// ---- A1/T7: a DUPLICATE import writes the duplicates link (R7 green) ----

func TestImportDuplicateRoundTrip(t *testing.T) {
	dir := gitRepo(t)
	seedInstance(t, dir)
	// The canonical task first (id 1); its backfilled import date needs --legacy.
	if err := importOnce(t, dir, `{"tasks":[{"title":"canonical","status":"OPEN"}]}`, true); err != nil {
		t.Fatalf("seed canonical: %v", err)
	}
	// A DUPLICATE pointing at it (id 2).
	if err := importOnce(t, dir,
		`{"tasks":[{"title":"dupe","status":"DUPLICATE","note":"dup of 1","dup_of":1}]}`, true); err != nil {
		t.Fatalf("import duplicate: %v", err)
	}
	db := openInstance(t, dir)
	assertDBGreen(t, db) // R7 green only because the duplicates link was written
	if n := queryString(t, db,
		`SELECT COUNT(*) FROM task_links WHERE type='duplicates' AND from_task=2 AND to_task=1`); n != "1" {
		t.Fatalf("A1: DUPLICATE import must write the paired duplicates link, got %s", n)
	}
	// A dup_of at a nonexistent task, and at a DUPLICATE (a chain), are clean refusals.
	if err := importOnce(t, dir,
		`{"tasks":[{"title":"x","status":"DUPLICATE","note":"n","dup_of":99}]}`, true); err == nil ||
		!strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("A1: dup_of at a missing task must refuse cleanly, got %v", err)
	}
	if err := importOnce(t, dir,
		`{"tasks":[{"title":"y","status":"DUPLICATE","note":"n","dup_of":2}]}`, true); err == nil ||
		!strings.Contains(err.Error(), "DUPLICATE") {
		t.Fatalf("A1: dup_of at a DUPLICATE (chain) must refuse cleanly, got %v", err)
	}
}

// ---- A6/T8: epics.created_at is deterministic and never postdates close_sweep ----

func TestImportEpicCreatedAtDeterministic(t *testing.T) {
	body := `{
      "epics":[{"slug":"e","goal":"g","status":"CLOSED","close_sweep":"2026-01-05"}],
      "stories":[{"epic":"e","id":"S1","title":"t","status":"DONE"}],
      "worklog":[
        {"epic":"e","story":"S1","state":"IN-PROGRESS","date":"2026-01-02"},
        {"epic":"e","story":"S1","state":"DONE","commits":"legacy: whole","date":"2026-01-03"}
      ]
    }`
	dir1 := gitRepo(t)
	if err := importFile(t, dir1, body, true); err != nil {
		t.Fatalf("import: %v", err)
	}
	db1 := openInstance(t, dir1)
	created1 := queryString(t, db1, `SELECT created_at FROM epics WHERE slug='e'`)
	sweep := queryString(t, db1, `SELECT close_sweep FROM epics WHERE slug='e'`)
	if created1[:dayLen] > sweep {
		t.Fatalf("A6: created_at %s must not postdate close_sweep %s", created1, sweep)
	}
	if created1[:dayLen] != "2026-01-02" {
		t.Fatalf("A6: created_at should be the earliest worklog date 2026-01-02, got %s", created1)
	}
	dir2 := gitRepo(t)
	if err := importFile(t, dir2, body, true); err != nil {
		t.Fatalf("import: %v", err)
	}
	db2 := openInstance(t, dir2)
	if created2 := queryString(t, db2, `SELECT created_at FROM epics WHERE slug='e'`); created1 != created2 {
		t.Fatalf("A6: created_at must be deterministic across imports, got %q vs %q", created1, created2)
	}
}

// RC-2: a CLOSED epic with NO worklog anchors created_at to close_sweep (not
// the import moment), so it never postdates its own close — deterministically.
func TestImportClosedEpicNoWorklogCreatedAt(t *testing.T) {
	body := `{"epics":[{"slug":"e","goal":"g","status":"CLOSED","close_sweep":"2026-01-05"}]}`
	dir1 := gitRepo(t)
	if err := importFile(t, dir1, body, true); err != nil {
		t.Fatalf("import: %v", err)
	}
	db1 := openInstance(t, dir1)
	created1 := queryString(t, db1, `SELECT created_at FROM epics WHERE slug='e'`)
	sweep := queryString(t, db1, `SELECT close_sweep FROM epics WHERE slug='e'`)
	if created1[:dayLen] != sweep {
		t.Fatalf("RC-2: created_at must come from close_sweep %s, got %s", sweep, created1)
	}
	dir2 := gitRepo(t)
	if err := importFile(t, dir2, body, true); err != nil {
		t.Fatalf("import: %v", err)
	}
	db2 := openInstance(t, dir2)
	if created2 := queryString(t, db2, `SELECT created_at FROM epics WHERE slug='e'`); created1 != created2 {
		t.Fatalf("RC-2: created_at must be deterministic, got %q vs %q", created1, created2)
	}
}

// ---- A3/T9: firstCommitDate takes the MIN over non-monotonic history ----

func TestImportFirstCommitNonMonotonic(t *testing.T) {
	dir := gitRepo(t)
	// A later (HEAD) commit carries an EARLIER forged author date than its
	// parent — git log lists it first, so a last-line reading is wrong.
	writeAndCommit(t, dir, "f", "one", "2026-03-03T00:00:00+00:00")
	writeAndCommit(t, dir, "f", "two", "2026-01-01T00:00:00+00:00")
	got, ok := firstCommitDate(context.Background(), "f")
	if !ok {
		t.Fatal("expected a bound for a tracked file")
	}
	if got[:dayLen] != "2026-01-01" {
		t.Fatalf("A3: the bound must be the MIN author date 2026-01-01, got %s", got)
	}
}

// ---- A7/T10: re-import of a worklog row onto an already-live story ----

func TestImportReimportOntoExistingStory(t *testing.T) {
	dir := gitRepo(t)
	seedInstance(t, dir)
	// Seed a live epic + story through a first (non-legacy) import.
	if err := importOnce(t, dir,
		`{"epics":[{"slug":"e","goal":"g"}],"stories":[{"epic":"e","id":"S1","title":"t","status":"READY"}]}`,
		false); err != nil {
		t.Fatalf("seed epic+story: %v", err)
	}
	// Backfilling a worklog episode onto the existing story must not crash.
	if err := importOnce(t, dir,
		`{"worklog":[{"epic":"e","story":"S1","state":"IN-PROGRESS","date":"2026-01-02"}]}`, true); err != nil {
		t.Fatalf("A7: re-import onto an existing story must succeed, got %v", err)
	}
	db := openInstance(t, dir)
	if n := queryString(t, db, `SELECT COUNT(*) FROM worklog WHERE epic='e' AND story='S1'`); n != "1" {
		t.Fatalf("A7: the backfilled episode must land, got %s row(s)", n)
	}
	if n := queryString(t, db, `SELECT COUNT(*) FROM stories WHERE epic='e' AND id='S1'`); n != "1" {
		t.Fatalf("A7: the existing story must not be duplicated, got %s", n)
	}
	// An EXPLICIT stories[] row that collides with the live story refuses cleanly.
	if err := importOnce(t, dir,
		`{"stories":[{"epic":"e","id":"S1","title":"again"}]}`, false); err == nil ||
		!strings.Contains(err.Error(), "already exists") {
		t.Fatalf("A7: an explicit story collision must refuse cleanly, got %v", err)
	}
}

// ---- refusal messages bound what they echo ----

// TestImportRefusalsBoundTheValuesTheyEcho pins the bound at every refusal of
// the import verb that echoes a corpus-chosen value — the validation and
// insertion doors of import.go/import_insert.go, the md-table reader's own
// structural refusals, and the two date parsers. `refuseIdentifier` states the
// convention — the value rides `%q` AND goes through `bounded`, because the
// reader of a refusal is the agent (or the rehearsing operator) that ran the
// import, and a door echoing an arbitrary corpus payload into that context
// has made the report the payload. A comment on one function is not a
// convention; this table is what keeps the sibling sites from drifting back.
//
// It is unit support for the TC-REG-18 fixture (the design row's vehicle is
// `cli`, and the fixture is the row's evidence): the fixture walks the door
// end to end, this table reaches the sites the door cannot cheaply pose —
// the four that need a live transaction — and pins each message shape.
func TestImportRefusalsBoundTheValuesTheyEcho(t *testing.T) {
	const tail = "-payload"
	long := strings.Repeat("z", 200) + tail
	slug := strings.Repeat("a", 200) + tail
	storyID := "S" + strings.Repeat("1", 200)
	// bounded keeps editPrefix runes and appends the ellipsis.
	cut := func(s string) string { return string([]rune(s)[:editPrefix]) + "…" }

	ctx := context.Background()
	im := newImporter(t)
	both := func(s string) *string { return &s }
	// The four DB-side refusals each need the colliding row already present,
	// so each gets its own seeded transaction (rolled back at cleanup).
	pathTx := refusalTx(t, `INSERT INTO path_dictionary (class, scope, root)
	                        VALUES ('`+slug+`', '`+long+`', 'x')`)
	epicTx := refusalTx(t, `INSERT INTO epics (slug, goal, status, created_at)
	                        VALUES ('`+slug+`', 'g', 'BACKLOG', 'd')`)
	storyTx := refusalTx(t,
		`INSERT INTO epics (slug, goal, status, created_at) VALUES ('`+slug+`', 'g', 'BACKLOG', 'd')`,
		`INSERT INTO stories (epic, id, title, status) VALUES ('`+slug+`', '`+storyID+`', 't', 'PLANNED')`)
	dupTx := refusalTx(t,
		`INSERT INTO tasks (id, title, status, created_at, updated_at) VALUES (1, 'a', 'OPEN', 'd', 'd')`,
		`INSERT INTO tasks (id, title, status, dup_of, created_at, updated_at)
		 VALUES (2, 'b', 'DUPLICATE', 1, 'd', 'd')`)

	cases := []struct {
		name string
		body func() error
		want []string
	}{{
		name: "future_increment names the task",
		body: (&corpus{Tasks: []taskRowIn{
			{Title: long, Status: statusOpen, FutureIncrement: true},
		}}).validateFutureIncrement,
		want: []string{`task "` + cut(long) + `" is a future_increment`},
	}, {
		name: "terminal epic names the slug",
		body: (&corpus{Epics: []epicRow{
			{Slug: slug, Goal: "g", Status: epicClosed},
		}}).validateTerminal,
		want: []string{`epic "` + cut(slug) + `" is terminal (CLOSED)`},
	}, {
		name: "terminal task names the title",
		body: (&corpus{Tasks: []taskRowIn{
			{Title: long, Status: statusDone},
		}}).validateTerminal,
		want: []string{`task "` + cut(long) + `" is terminal (DONE)`},
	}, {
		name: "terminal story names the epic and the id",
		body: (&corpus{Stories: []storyRow{
			{Epic: slug, ID: storyID, Title: "t", Status: storyDone},
		}}).validateTerminal,
		want: []string{`story "` + cut(slug) + `"/"` + cut(storyID) + `" is terminal (DONE)`},
	}, {
		// The widest-open of the sites: `validate` runs this check FIRST, so
		// the slug has not yet met §8.1's control-char gate or §4's shape.
		name: "both criterion spellings name the epic",
		body: (&corpus{Epics: []epicRow{
			{Slug: slug, Goal: "g", Criteria: []criterionRow{
				{Text: both("one"), Criterion: both("other")},
			}},
		}}).validateCriteriaSpelling,
		want: []string{`epic "` + cut(slug) + `" criterion 1 carries both`},
	}, {
		name: "path-exists names the class and the scope",
		body: func() error {
			_, err := im.insertPaths(ctx, pathTx, []pathRow{{Class: slug, Scope: long, Root: "x"}})
			return err
		},
		want: []string{`path ("` + cut(slug) + `", "` + cut(long) + `") already exists`},
	}, {
		name: "epic-exists names the slug",
		body: func() error {
			return im.insertEpics(ctx, epicTx, []epicRow{{Slug: slug, Goal: "g"}}, nil)
		},
		want: []string{`epic "` + cut(slug) + `" already exists`},
	}, {
		name: "story-exists names the epic and the id",
		body: func() error {
			_, err := im.insertExplicitStories(ctx, storyTx,
				[]storyRow{{Epic: slug, ID: storyID, Title: "t"}}, map[string]bool{})
			return err
		},
		want: []string{`story "` + cut(slug) + `"/"` + cut(storyID) + `" already exists`},
	}, {
		name: "dup_of a missing task names the title",
		body: func() error {
			return validateDupTarget(ctx, dupTx, taskRowIn{Title: long, DupOf: 999})
		},
		want: []string{`task "` + cut(long) + `" is dup_of #999, which does not exist`},
	}, {
		name: "dup_of a DUPLICATE names the title",
		body: func() error {
			return validateDupTarget(ctx, dupTx, taskRowIn{Title: long, DupOf: 2})
		},
		want: []string{`task "` + cut(long) + `" is dup_of #2, itself DUPLICATE`},
	}, {
		// The md-table reader's own doors (#150). The unknown-section pair is
		// the one the amendment `unknown-section-refusals-name-the-vocabulary`
		// governs: bounded stranger, format, closed heading vocabulary.
		name: "an unknown section names it bounded, with the format and the vocabulary",
		body: func() error {
			_, err := parseMdTable([]byte("## " + long + "\n"))

			return err
		},
		want: []string{
			`unknown section "` + cut(long) + `"`,
			`md-table reads the lowercase headings`,
			`"## worklog"`,
		},
	}, {
		// The absorb switch's default arm is unreachable behind the reader's
		// own check; it is pinned anyway, because two doors wording one rule
		// differently is how the rule stops being one rule.
		name: "the absorb arm words the unknown section identically",
		body: func() error { return (&corpus{}).appendRow(long, map[string]string{}) },
		want: []string{
			`unknown section "` + cut(long) + `"`,
			`md-table reads the lowercase headings`,
			`"## worklog"`,
		},
	}, {
		name: "a malformed section names the kind bounded",
		body: func() error {
			_, err := parseTable(long, []string{"| title | status |"})

			return err
		},
		want: []string{`section "` + cut(long) + `" has a header row but no separator row`},
	}, {
		name: "a cell-count mismatch echoes the data row bounded",
		body: func() error {
			_, err := parseTable(secTasks,
				[]string{"| title | status |", "| --- | --- |", "| " + long + " |"})

			return err
		},
		want: []string{
			`data row "` + cut("| "+long+" |") + `" has 1 cells but the header has 2`,
		},
	}, {
		name: "an unknown column names it bounded",
		body: func() error {
			_, err := zip(secTasks, []string{long}, []string{"x"})

			return err
		},
		want: []string{`tasks table has unknown column "` + cut(long) + `"`},
	}, {
		name: "an unparseable dup_of bounds both the title and the value",
		body: func() error {
			return (&corpus{}).appendTask(map[string]string{"title": long, "dup_of": long})
		},
		want: []string{`task "` + cut(long) + `" has an unparseable dup_of "` + cut(long) + `"`},
	}, {
		// The date parsers read corpus cells and git's own output; both are
		// text this process did not write.
		name: "an unparseable explicit date is bounded",
		body: func() error {
			_, err := normalizeExplicit(long)

			return err
		},
		want: []string{`unparseable date "` + cut(long) + `" (want YYYY-MM-DD)`},
	}, {
		name: "an unparseable git author date is bounded",
		body: func() error {
			_, err := normalizeGit(long)

			return err
		},
		want: []string{`unparseable git author date "` + cut(long) + `"`},
	}, {
		// The date engine's own refusals (#155). Each echoes an identifier
		// the corpus chose and no door length-limits: an epic slug is only
		// kebab-shaped, a story id only S<number>, a task title free text.
		// Two of the four reach their message through the `label` string
		// `checkBounds` is handed, which is composed from the same halves —
		// so the bound has to sit at the composition, not at the format.
		name: "the worklog legacy-required refusal names the epic and the story",
		body: func() error {
			_, err := (&importer{moment: farFuture}).resolveEpisode(ctx, resolvedEpisode{
				epic: slug, story: storyID, state: storyInProgress,
			})

			return err
		},
		want: []string{"worklog " + cut(slug) + "/" + cut(storyID) + " has no git or explicit date"},
	}, {
		name: "the worklog future-date bound names the epic and the story",
		body: func() error {
			_, err := (&importer{moment: pastMoment, legacy: true}).resolveEpisode(ctx, resolvedEpisode{
				epic: slug, story: storyID, state: storyInProgress, date: futureDay,
			})

			return err
		},
		want: []string{"worklog " + cut(slug) + "/" + cut(storyID) + " dates " + futureDay},
	}, {
		name: "the task legacy-required refusal names the title",
		body: func() error {
			_, err := (&importer{moment: farFuture}).resolveTasks([]taskRowIn{{Title: long}})

			return err
		},
		want: []string{`task "` + cut(long) + `" has no explicit date`},
	}, {
		name: "the task future-date bound names the title",
		body: func() error {
			_, err := (&importer{moment: pastMoment, legacy: true}).
				resolveTasks([]taskRowIn{{Title: long, Date: futureDay}})

			return err
		},
		want: []string{`task "` + cut(long) + `" dates ` + futureDay},
	}, {
		// The epic anchor's two bounded labels (amendment
		// epics-created-at-is-bounded-and-shaped). Both are composed from the
		// importer's own `epics[] row N` locator and a bounded slug, so the
		// clip sits at the composition like the worklog and task labels above.
		name: "the epic created_at future bound names the row and the epic",
		body: func() error {
			_, err := (&importer{moment: pastMoment, legacy: true}).
				epicCreatedAt(0, epicRow{Slug: slug, CreatedAt: futureDay}, closeSweepForms{}, nil)

			return err
		},
		want: []string{`epics[] row 1 (epic "` + cut(slug) + `") created_at dates ` + futureDay},
	}, {
		name: "the epic close_sweep future bound names the row and the epic",
		body: func() error {
			row := epicRow{Slug: slug, Status: epicClosed, CloseSweep: futureDay}
			_, err := (&importer{moment: pastMoment, legacy: true}).
				resolveCloseSweep(row, epicLocator(0, slug))

			return err
		},
		want: []string{`epics[] row 1 (epic "` + cut(slug) + `") close_sweep dates ` + futureDay},
	}, {
		// The resolver's OWN refusal — the unparseable and out-of-range
		// close_sweep the door now refuses (amendment
		// close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store).
		// Both the locator's slug and the parser's echo of the value are
		// clipped, the value twice over: it is corpus text this process did
		// not write.
		name: "the epic close_sweep parse refusal bounds the row and the value",
		body: func() error {
			row := epicRow{Slug: slug, Status: epicClosed, CloseSweep: long}
			_, err := (&importer{moment: pastMoment, legacy: true}).
				resolveCloseSweep(row, epicLocator(0, slug))

			return err
		},
		want: []string{
			`epics[] row 1 (epic "` + cut(slug) + `") close_sweep: unparseable date "` + cut(long) + `"`,
		},
	}}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.body()
			if err == nil {
				t.Fatal("the corpus must be refused")
			}
			msg := err.Error()
			for _, want := range tc.want {
				if !strings.Contains(msg, want) {
					t.Fatalf("message must read %q, got %q", want, msg)
				}
			}
			if strings.Contains(msg, tail) {
				t.Fatalf("the bound must drop the payload tail, got %q", msg)
			}
			if strings.Contains(msg, strings.Repeat("z", editPrefix+1)) ||
				strings.Contains(msg, strings.Repeat("a", editPrefix+1)) ||
				strings.Contains(msg, strings.Repeat("1", editPrefix)) {
				t.Fatalf("the echo exceeds the %d-rune bound: %q", editPrefix, msg)
			}
		})
	}
}

// TestImportWarningsBoundTheIdentifiersTheyEcho is the warning half of the
// same discipline (#155). A warning is written for the operator rehearsing
// an import, exactly as a refusal is, and it echoes the same corpus-chosen
// identifiers — but it does NOT abort, so at corpus scale it is the line more
// likely to be read, a hundred rows at a time. All three sites live in the
// date engine, which the refusal table above cannot pose: two of them fire
// only when git answers.
func TestImportWarningsBoundTheIdentifiersTheyEcho(t *testing.T) {
	const tail = "-payload"
	slug := strings.Repeat("a", 200) + tail
	storyID := "S" + strings.Repeat("1", 200)
	cut := func(s string) string { return string([]rune(s)[:editPrefix]) + "…" }
	where := "worklog " + cut(slug) + "/" + cut(storyID)

	dir := gitRepo(t)
	sha := commitAt(t, dir, "2026-03-01T10:00:00Z", "2026-03-01T11:00:00Z")
	ctx := context.Background()

	for _, tc := range []struct {
		name string
		run  func(im *importer)
		want string
	}{{
		// A sha-shaped token git cannot resolve is stored verbatim by
		// design, so the importer names it as it goes rather than leaving it
		// to R5. The token itself needs no bound: `isCitationToken` admitted
		// it only as 7-40 hex digits.
		name: "an unresolvable citation token",
		run: func(im *importer) {
			_, _ = im.resolveEpisode(ctx, resolvedEpisode{
				epic: slug, story: storyID, state: storyInProgress, commits: "abcdef1234567",
			})
		},
		want: where + " cites abcdef1234567",
	}, {
		name: "a dropped placeholder cell",
		run: func(im *importer) {
			_, _ = im.nonCitationCell(resolvedEpisode{
				epic: slug, story: storyID, state: storyInProgress, commits: "see prior work",
			}, ccPlaceholder)
		},
		want: where + ` cites "see prior work"`,
	}, {
		name: "an explicit date disagreeing with git",
		run: func(im *importer) {
			_, _ = im.resolveEpisode(ctx, resolvedEpisode{
				epic: slug, story: storyID, state: storyInProgress, commits: sha, date: "2026-05-05",
			})
		},
		want: where + " explicit date 2026-05-05 disagrees with git 2026-03-01",
	}} {
		t.Run(tc.name, func(t *testing.T) {
			im := &importer{moment: farFuture, legacy: true}
			tc.run(im)
			if len(im.warnings) != 1 {
				t.Fatalf("want exactly one warning, got %v", im.warnings)
			}
			got := im.warnings[0]
			if !strings.Contains(got, tc.want) {
				t.Fatalf("warning must read %q, got %q", tc.want, got)
			}
			if strings.Contains(got, tail) {
				t.Fatalf("the bound must drop the payload tail, got %q", got)
			}
			if strings.Contains(got, strings.Repeat("a", editPrefix+1)) ||
				strings.Contains(got, strings.Repeat("1", editPrefix)) {
				t.Fatalf("the echo exceeds the %d-rune bound: %q", editPrefix, got)
			}
		})
	}
}

// TestTheDisagreementNoteRiderStaysUnbounded pins the one site of the same
// family that is deliberately NOT bounded (#155's adjudication): the rider
// appended to `worklog.note` is row CONTENT, not a diagnostic. Bounding it
// would truncate stored data, and it carries no corpus-supplied identifier
// in the first place — only the two canonical day prefixes the engine
// computed. The assertion is that it stays that way: a rider that started
// naming the epic or the story would be a leak into a durable column, which
// is a different and worse defect than an unbounded stderr line.
func TestTheDisagreementNoteRiderStaysUnbounded(t *testing.T) {
	slug := strings.Repeat("a", 200)
	dir := gitRepo(t)
	sha := commitAt(t, dir, "2026-03-01T10:00:00Z", "2026-03-01T11:00:00Z")

	im := &importer{moment: farFuture, legacy: true}
	ep, err := im.resolveEpisode(context.Background(), resolvedEpisode{
		epic: slug, story: "S1", state: storyInProgress, commits: sha, date: "2026-05-05",
	})
	if err != nil {
		t.Fatal(err)
	}
	const want = "[explicit date 2026-05-05 disagreed; git 2026-03-01 used]"
	if ep.note != want {
		t.Fatalf("the stored rider is %q; want %q", ep.note, want)
	}
}

// refusalTx opens a fresh schema DB, applies the seed rows the collision
// refusals need, and hands back an open transaction rolled back at cleanup —
// the refusals under test read the DB and never commit, so nothing is
// written and each case's seeds stay its own.
func refusalTx(t *testing.T, seed ...string) *sql.Tx {
	t.Helper()
	db, err := schema.Open(filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := schema.Create(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	for _, s := range seed {
		execSeed(t, db, s)
	}
	tx, err := db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback() })
	return tx
}
