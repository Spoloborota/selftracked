package verify_test

import (
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/rules"
)

// R5 requires resolution AND reachability (amendment
// `r5-reachable-not-merely-resolvable`). The tests here pin the three
// distinctions the rule turns on: an object that resolves in the local
// store but is reached by no ref is red with its OWN message; a commit
// reachable only through a tag or only through a remote-tracking ref is
// green; and the two failure messages stay separate, because a typo in the
// cell and an orphaned commit are different repairs.

const r5WorklogInsert = `INSERT INTO worklog (epic, seq, story, date, state, commits)
	VALUES ('e', ?, 'S1', 'd', 'DONE', ?)`

// r5Fixture seeds the epic/story pair every case below cites from.
func r5Fixture(h *harness) {
	h.exec(`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e', 'g', 'ACTIVE', '2020-01-01T00:00:00Z')`)
	h.exec(`INSERT INTO stories (epic, id, title, status) VALUES ('e', 'S1', 't', 'DONE')`)
}

// orphanCommit builds a parentless commit object pointed at by no ref: the
// exact state `git cat-file -e` calls green and a negotiated fetch drops.
func orphanCommit(t *testing.T, root string) string {
	t.Helper()
	tree := git(t, root, "write-tree")
	return git(t, root, "commit-tree", tree, "-m", "orphan")
}

// messageFor returns the single R5 message mentioning tok, failing unless
// exactly one does — the citation, not the count, is what each case pins.
func messageFor(t *testing.T, vs []rules.Violation, tok string) string {
	t.Helper()
	var hits []string
	for _, v := range vs {
		if v.Rule == "R5" && strings.Contains(v.Message, tok) {
			hits = append(hits, v.Message)
		}
	}
	if len(hits) != 1 {
		t.Fatalf("expected exactly one R5 finding naming %q; got %v (all red: %v)", tok, hits, vs)
	}
	return hits[0]
}

// TestR5OrphanCitationIsReachableFromNoRef is the defect the amendment
// exists for: the object resolves, so the pre-amendment rule was green,
// while CI's full-history checkout and every negotiated fetch see nothing.
func TestR5OrphanCitationIsReachableFromNoRef(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	git(t, h.root, "commit", "--allow-empty", "-m", "seed")
	orphan := orphanCommit(t, h.root)

	r5Fixture(h)
	h.exec(r5WorklogInsert, 1, orphan)
	h.regen()

	rep := h.verify(false)
	mustRed(t, rep, "R5")
	msg := messageFor(t, rep.Red, orphan)
	if !strings.Contains(msg, "resolves but is reachable from no ref") {
		t.Fatalf("an orphan citation must carry the reachability message, got %q", msg)
	}
	if strings.Contains(msg, "does not resolve") {
		t.Fatalf("an orphan citation must NOT be reported as unresolvable: %q", msg)
	}
}

// TestR5TagOnlyCitationIsGreen pins "reachable from at least one ref"
// rather than "ancestor of HEAD": for such a sha
// `git merge-base --is-ancestor <sha> HEAD` exits 1, so a HEAD-ancestor
// implementation would report a false violation on legitimate history.
func TestR5TagOnlyCitationIsGreen(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	git(t, h.root, "commit", "--allow-empty", "-m", "seed")
	base := git(t, h.root, "rev-parse", "HEAD")
	git(t, h.root, "commit", "--allow-empty", "-m", "tagged")
	tagged := git(t, h.root, "rev-parse", "HEAD")
	git(t, h.root, "tag", "t1")
	git(t, h.root, "reset", "--hard", base) // no branch reaches `tagged` now

	r5Fixture(h)
	h.exec(r5WorklogInsert, 1, tagged)
	h.regen()

	rep := h.verify(false)
	if hasRule(rep.Red, "R5") {
		t.Fatalf("a tag-only commit is reachable and must be green; got %v", rulesNamed(rep.Red, "R5"))
	}
}

// TestR5RemoteTrackingOnlyCitationIsGreen is the commonest legitimate
// shape there is — work already on the remote. It forbids narrowing the
// walk to `--branches --tags`.
func TestR5RemoteTrackingOnlyCitationIsGreen(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	git(t, h.root, "commit", "--allow-empty", "-m", "seed")
	base := git(t, h.root, "rev-parse", "HEAD")
	git(t, h.root, "commit", "--allow-empty", "-m", "pushed")
	pushed := git(t, h.root, "rev-parse", "HEAD")
	git(t, h.root, "update-ref", "refs/remotes/origin/x", pushed)
	git(t, h.root, "reset", "--hard", base) // only the remote-tracking ref reaches it

	r5Fixture(h)
	h.exec(r5WorklogInsert, 1, pushed)
	h.regen()

	rep := h.verify(false)
	if hasRule(rep.Red, "R5") {
		t.Fatalf("a refs/remotes-only commit is reachable and must be green; got %v", rulesNamed(rep.Red, "R5"))
	}
}

// TestR5SeparatesItsTwoMessages is the separation itself: one tracker
// carrying an unresolvable token, an unreachable-but-resolvable object and
// a `legacy:` cell yields exactly two R5 findings, each with its own
// message, the `legacy:` cell exempt.
func TestR5SeparatesItsTwoMessages(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	git(t, h.root, "commit", "--allow-empty", "-m", "seed")
	head := git(t, h.root, "rev-parse", "HEAD")
	orphan := orphanCommit(t, h.root)

	r5Fixture(h)
	h.exec(r5WorklogInsert, 1, head)                       // reachable: green
	h.exec(r5WorklogInsert, 2, "deadbeefdeadbeefdeadbeef") // resolves to nothing
	h.exec(r5WorklogInsert, 3, orphan)                     // resolves, reached by nothing
	h.exec(r5WorklogInsert, 4, "legacy: no sha")           // exempt by name
	h.regen()

	rep := h.verify(false)
	mustRed(t, rep, "R5")
	if n := countRule(rep.Red, "R5"); n != 2 {
		t.Fatalf("exactly two R5 findings expected, one per bad token; got %d: %v",
			n, rulesNamed(rep.Red, "R5"))
	}
	if msg := messageFor(t, rep.Red, "deadbeefdeadbeefdeadbeef"); !strings.Contains(msg, "does not resolve") {
		t.Fatalf("an unresolvable token must keep the existing message, got %q", msg)
	}
	if msg := messageFor(t, rep.Red, orphan); !strings.Contains(msg, "resolves but is reachable from no ref") {
		t.Fatalf("an unreachable object must carry the new message, got %q", msg)
	}
}

// TestR5RepeatedTokenIsJudgedPerOccurrence guards the batch's own edge: the
// same citation appearing twice is asked about once and reported once per
// row, not once for the pair.
func TestR5RepeatedTokenIsJudgedPerOccurrence(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	git(t, h.root, "commit", "--allow-empty", "-m", "seed")
	orphan := orphanCommit(t, h.root)

	r5Fixture(h)
	h.exec(r5WorklogInsert, 1, orphan)
	h.exec(r5WorklogInsert, 2, orphan+" "+orphan)
	h.regen()

	rep := h.verify(false)
	if n := countRule(rep.Red, "R5"); n != 3 {
		t.Fatalf("three occurrences of one unreachable token must yield three findings; got %d: %v",
			n, rulesNamed(rep.Red, "R5"))
	}
}

// TestR5NulByteTokenIsRejectedLikeADash pins the NUL guard: `cat-file
// --batch-check -z` frames its input on NUL, so a NUL embedded in a token
// would split into two records and desynchronise the batch walk for every
// token after it. Such a token is excluded before it ever reaches git and
// reported with the SAME message as the leading-dash guard. The point of the
// fixture is the OTHER token sharing the cell: a well-formed, reachable
// citation must still be judged on its own, clean.
func TestR5NulByteTokenIsRejectedLikeADash(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	git(t, h.root, "commit", "--allow-empty", "-m", "seed")
	head := git(t, h.root, "rev-parse", "HEAD")
	bad := "abc\x00def"

	r5Fixture(h)
	h.exec(r5WorklogInsert, 1, head+" "+bad)
	h.regen()

	rep := h.verify(false)
	mustRed(t, rep, "R5")
	var hits []string
	for _, v := range rep.Red {
		if v.Rule == "R5" && strings.Contains(v.Message, "is not a revision") {
			hits = append(hits, v.Message)
		}
	}
	if len(hits) != 1 {
		t.Fatalf("expected exactly one R5 'is not a revision' finding for the NUL token; got %v (all red: %v)",
			hits, rep.Red)
	}
	if n := countRule(rep.Red, "R5"); n != 1 {
		t.Fatalf("the co-cited HEAD sha must judge clean, leaving the NUL token as the only R5 finding; got %d: %v",
			n, rulesNamed(rep.Red, "R5"))
	}
}

// TestR5RangeCellJudgesEachEndpoint pins commitRefs's range expansion against
// a mixed-verdict range: "A..B" where A (HEAD) is reachable and B is an
// orphan commit reached by no ref. Exactly one finding must fire, naming the
// orphan endpoint with the reachability message — the reachable endpoint
// must not also be reported, and the orphan must not be misreported as
// unresolvable (it resolves; it just is not reachable).
func TestR5RangeCellJudgesEachEndpoint(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	git(t, h.root, "commit", "--allow-empty", "-m", "seed")
	orphan := orphanCommit(t, h.root)

	r5Fixture(h)
	h.exec(r5WorklogInsert, 1, "HEAD.."+orphan)
	h.regen()

	rep := h.verify(false)
	mustRed(t, rep, "R5")
	if n := countRule(rep.Red, "R5"); n != 1 {
		t.Fatalf("a range cell's reachable endpoint (HEAD) must stay green; got %d R5 findings: %v",
			n, rulesNamed(rep.Red, "R5"))
	}
	msg := messageFor(t, rep.Red, orphan)
	if !strings.Contains(msg, "resolves but is reachable from no ref") {
		t.Fatalf("the orphan endpoint of a range must carry the reachability message, got %q", msg)
	}
}
