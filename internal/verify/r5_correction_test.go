package verify_test

import (
	"strings"
	"testing"
)

// R5 honours a correction row (amendment `r5-honours-a-correction-row`):
// an original row and the correction rows naming it are one family, and
// only the family's latest row with a non-empty commits cell is read. The
// cases pin the repair a squash or rebase merge needs, and the edges that
// keep it from hiding anything else.

const r5CorrectionInsert = `INSERT INTO worklog (epic, seq, story, date, state, commits, corrects)
	VALUES ('e', ?, 'S1', 'd', 'DONE', ?, ?)`

// r5Orphaned seeds a tracker whose row 1 cites an orphaned commit and
// returns it with a reachable sha to repair it with.
func r5Orphaned(t *testing.T) (*harness, string, string) {
	t.Helper()
	h := newHarness(t)
	git(t, h.root, "commit", "--allow-empty", "-m", "seed")
	head := git(t, h.root, "rev-parse", "HEAD")
	orphan := orphanCommit(t, h.root)
	r5Fixture(h)
	h.exec(r5WorklogInsert, 1, orphan)

	return h, orphan, head
}

func TestR5ACorrectionRowSupersedesTheCitation(t *testing.T) {
	t.Parallel()
	h, _, head := r5Orphaned(t)
	h.exec(r5CorrectionInsert, 2, head, 1)
	h.regen()

	if rep := h.verify(false); hasRule(rep.Red, "R5") {
		t.Fatalf("a correction citing a reachable commit repairs the orphan; got %v", rulesNamed(rep.Red, "R5"))
	}
}

func TestR5ALegacyCorrectionRetiresTheCitation(t *testing.T) {
	t.Parallel()
	h, _, _ := r5Orphaned(t)
	h.exec(r5CorrectionInsert, 2, "legacy: squash-merged", 1)
	h.regen()

	if rep := h.verify(false); hasRule(rep.Red, "R5") {
		t.Fatalf("a legacy correction retires the citation; got %v", rulesNamed(rep.Red, "R5"))
	}
}

// TestR5ACorrectionWithoutCommitsSupersedesNothing: a correction that
// fixes another column leaves the citation it did not restate in force.
func TestR5ACorrectionWithoutCommitsSupersedesNothing(t *testing.T) {
	t.Parallel()
	h, orphan, _ := r5Orphaned(t)
	h.exec(r5CorrectionInsert, 2, "", 1)
	h.regen()

	rep := h.verify(false)
	mustRed(t, rep, "R5")
	messageFor(t, rep.Red, orphan)
}

// TestR5OnlyTheFamilysLatestCitationIsRead: of two corrections the later
// one decides, whichever way round the good and the bad citation come.
func TestR5OnlyTheFamilysLatestCitationIsRead(t *testing.T) {
	t.Parallel()
	const bad = "deadbeefdeadbeefdeadbeef"

	h, _, head := r5Orphaned(t)
	h.exec(r5CorrectionInsert, 2, bad, 1)
	h.exec(r5CorrectionInsert, 3, head, 1)
	h.regen()
	if rep := h.verify(false); hasRule(rep.Red, "R5") {
		t.Fatalf("the later correction is the one read; got %v", rulesNamed(rep.Red, "R5"))
	}

	h, orphan, head := r5Orphaned(t)
	h.exec(r5CorrectionInsert, 2, head, 1)
	h.exec(r5CorrectionInsert, 3, bad, 1)
	h.regen()
	rep := h.verify(false)
	if n := countRule(rep.Red, "R5"); n != 1 {
		t.Fatalf("only the latest citation is judged; got %d: %v", n, rulesNamed(rep.Red, "R5"))
	}
	messageFor(t, rep.Red, bad)
	for _, v := range rep.Red {
		if v.Rule == "R5" && strings.Contains(v.Message, orphan) {
			t.Fatalf("a superseded citation must not be judged: %q", v.Message)
		}
	}
}

// TestR5ACorrectionSupersedesOnlyItsOwnFamily: a correction of another
// row, a later original, or another epic's correction of its own row 1
// leaves the orphan's citation in force.
func TestR5ACorrectionSupersedesOnlyItsOwnFamily(t *testing.T) {
	t.Parallel()
	h, orphan, head := r5Orphaned(t)
	h.exec(r5WorklogInsert, 2, head)
	h.exec(r5CorrectionInsert, 3, head, 2)
	h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('f', 'g', 'ACTIVE', '2020-01-01T00:00:00Z')`)
	h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('f', 'S1', 't', 'DONE')`)
	const otherEpic = `INSERT INTO worklog (epic, seq, story, date, state, commits, corrects)
		VALUES ('f', ?, 'S1', 'd', 'DONE', ?, ?)`
	h.exec(otherEpic, 1, head, nil)
	h.exec(otherEpic, 2, head, 1)
	h.regen()

	rep := h.verify(false)
	mustRed(t, rep, "R5")
	messageFor(t, rep.Red, orphan)
}
