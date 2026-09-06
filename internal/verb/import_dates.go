package verb

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// The date-source codes the per-epic source map speaks (§6.2): git-derived,
// explicit field, import-time synthesized. One code per worklog row.
const (
	srcGit      = "g"
	srcExplicit = "e"
	srcImport   = "i"

	// dayLen is the length of a canonical date prefix "2006-01-02" — the
	// calendar-day granularity INV-261's disagreement test compares at.
	dayLen = 10

	// canonTime is the one stored timestamp shape (matches now()): ISO-8601
	// UTC. Every derived date is normalised to it so R10's lexical compare
	// and the dump grammar see one format (the §5 write-time guarantee).
	canonTime = "2006-01-02T15:04:05Z"
	dateOnly  = "2006-01-02"

	legacyPrefix = "legacy: "

	// defaultLegacyReason is the why a `legacy:` value carries when the
	// corpus supplied none — one constant for both routes into the column
	// (the placeholder fall-through and a bare `legacy:` cell), so the
	// stored domain never degrades to the bare prefix (#117).
	defaultLegacyReason = "imported without commit range"
)

// shaShape matches a bare git object name: hex, 7–40 chars — the abbreviated
// and full forms both resolve. A token outside this shape is prose, never a
// commit. A range token is split first, so this only tests a single endpoint.
var shaShape = regexp.MustCompile(`^[0-9a-fA-F]{7,40}$`)

// commitClass is what a commits cell is, once classified (A4): the four
// mutually exclusive shapes that decide both git resolution and what is
// stored. The distinction defeats a `legacy:` value masquerading as a
// citation (its hex-shaped remainder would otherwise resolve) and keeps
// prose out of the commits column (so R5 never runs `git cat-file` on a
// stray word).
type commitClass int

const (
	ccEmpty       commitClass = iota // blank after trim
	ccLegacy                         // begins with `legacy:` — a relaxation, not a citation
	ccCitation                       // every token is a sha-shape or an a..b range of sha-shapes
	ccPlaceholder                    // ≥1 token but not a citation (prose, a stray number, mixed)
)

// classifyCommits sorts a commits cell into its shape (A4). A citation is
// the ONLY shape git resolution touches and the ONLY shape stored as tokens;
// everything else is legacy:, a dropped placeholder, or empty.
func classifyCommits(cell string) commitClass {
	trimmed := strings.TrimSpace(cell)
	if trimmed == "" {
		return ccEmpty
	}
	if strings.HasPrefix(trimmed, "legacy:") {
		return ccLegacy
	}
	toks := commitTokens(cell)
	if len(toks) == 0 {
		return ccEmpty
	}
	for _, tok := range toks {
		if !isCitationToken(tok) {
			return ccPlaceholder
		}
	}
	return ccCitation
}

// isCitationToken reports whether one token is a bare sha-shape or an `a..b`
// range whose BOTH endpoints are sha-shapes. A range with a non-sha endpoint
// is not a citation token (so the whole cell falls to placeholder).
func isCitationToken(tok string) bool {
	before, after, isRange := strings.Cut(tok, "..")
	if !isRange {
		return shaShape.MatchString(tok)
	}
	return shaShape.MatchString(strings.Trim(before, ".")) &&
		shaShape.MatchString(strings.Trim(after, "."))
}

// legacyReason is the `<why>` half of a `legacy: <why>` cell: whatever
// follows the prefix, trimmed. An empty result means the cell is a bare
// prefix and carries no reason at all.
func legacyReason(cell string) string {
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(cell), "legacy:"))
}

// commitsFormOK reports whether a commits cell is one of §5.7's three forms:
// a sha of 7-40 hex digits, `<sha>..<sha>`, or `legacy: <why>`. It answers
// from `classifyCommits` — the classifier `import` already resolves dates by
// — so the write-time gate and the import door cannot drift into two
// readings of one column's domain. The empty cell is not one of the forms
// and answers false here; what an empty `--commits` MEANS is the caller's
// question, not the grammar's.
func commitsFormOK(cell string) bool {
	switch classifyCommits(cell) {
	case ccCitation:
		return true
	case ccLegacy:
		// `legacy:` with nothing after it is not `legacy: <why>`. R5 skips
		// every `legacy:`-prefixed row BY NAME, so a bare prefix rides
		// through full verify as if it were evidence — the state #117 fixed
		// on the import side, where the corpus row's own `legacy_reason`
		// fills the why in. A verb has no such field to fill from, so it
		// refuses rather than inventing one.
		return legacyReason(cell) != ""
	case ccEmpty, ccPlaceholder:
		return false
	}

	return false // unreachable: the switch is exhaustive over commitClass
}

// checkCommitsShape is the write-time gate the amendment
// `worklog-commits-shape-is-gated` puts on every verb that writes a commits
// cell — `story done --commits` and `worklog add --commits` (spec §5.7,
// §6.2). It is GRAMMAR ONLY: nothing is resolved against the repository
// here, so the write verbs take on no git dependency and R5 keeps the
// resolution obligation post-hoc.
//
// An EMPTY value passes here, so each door keeps the behaviour it already
// had: `story done` refuses an empty `--commits` at its own door, above this
// call, and `worklog add` admits a row that cites nothing. The gate fires on
// non-empty values only. The refusal names all three
// forms because the reader is the agent that mistyped one of them, and the
// value is bounded and quoted — it is argv text echoed into a diagnostic.
//
// Why the gate is worth a verb-body refusal: an ungated prose cell exits 0
// and reddens the instance permanently — the worklog is append-only, R5 reads
// every non-`legacy:` cell and splits prose into one violation per word, and
// the only repair is an owner-authorised dump edit through the `load --force`
// door the security posture wants rare.
func checkCommitsShape(cell string) error {
	if cell == "" || commitsFormOK(cell) {
		return nil
	}

	return refuse("usage", "--commits %q matches none of the three forms: "+
		"a sha of 7-40 hex digits, <sha>..<sha>, or 'legacy: <why>'", bounded(cell))
}

// gitDate resolves a citation cell to its git author date (INV-260, INV-262):
// the newest author date of a commit that both resolves and is REACHABLE
// wins — a multi-commit or `a..b` citation dates the increment by its finish.
// author date, never committer, so a rebase does not rewrite worklog
// chronology. A legacy/placeholder/empty cell resolves no date.
// It also reports the sha-shaped endpoints git could not back, in TWO
// slices — the ones that resolve to no commit (a typo) and the ones that
// resolve to an object no ref reaches (an orphaned or rewritten-away commit).
// R5 splits its own two messages the same way, and after amendment
// import-dates-only-from-a-reachable-commit the import door's predicate is
// R5's, so the repairs must be told apart: a typo is retyped, an orphan is
// restored or relaxed to `legacy:`. Both are stored verbatim by design (§6.2:
// rewriting a typo to `legacy:` would mask it), and R5 flags them in full
// verify — but a corpus of a hundred rows makes "run verify afterwards" a
// weak promise, so the importer names them as it goes.
func (im *importer) gitDate(
	ctx context.Context, cell string, kind commitClass,
) (string, []string, []string) {
	if kind != ccCitation {
		return "", nil, nil
	}
	var date string
	var unresolved, unreachable []string
	for _, tok := range commitTokens(cell) {
		for _, endpoint := range citationEndpoints(tok) {
			d, outcome := im.authorDate(ctx, endpoint)
			switch {
			case outcome == dateAbsent:
				unresolved = append(unresolved, endpoint)
			case outcome == dateUnreachable:
				unreachable = append(unreachable, endpoint)
			case d > date:
				date = d
			}
		}
	}
	return date, unresolved, unreachable
}

// citationEndpoints is every sha-shaped object one citation token offers git:
// a bare token is its own endpoint, an `a..b` range offers BOTH. §6.2 dates a
// row by "the newest RESOLVABLE cited commit" (spec:§6.2, the `import` row of
// the verb catalog), and a range's left end is resolvable exactly as often as
// its right: resolving only `b` made a range whose right end is a typo, and a
// range written newest-to-oldest, lose their one resolvable date to the
// explicit field — silently, since the ladder's step 2 emits nothing and the
// day-disagreement warning never fires when git contributed no date. R5 reads
// both endpoints too (internal/verify/rules_fs.go: "A range A..B resolves both
// endpoints"), so the two doors now agree on what a range cites. Endpoints are
// trimmed of the dots a `a...b` spelling leaves behind, exactly as
// isCitationToken tests them; a range whose ends are equal is one endpoint, so
// `a..a` warns once rather than twice.
func citationEndpoints(tok string) []string {
	before, after, isRange := strings.Cut(tok, "..")
	if !isRange {
		return []string{tok}
	}
	left, right := strings.Trim(before, "."), strings.Trim(after, ".")
	if left == right {
		return []string{right}
	}
	return []string{left, right}
}

// commitTokens splits a commits cell on whitespace and commas; a `a..b`
// range stays one token (the `..` is not a separator).
func commitTokens(cell string) []string {
	fields := strings.FieldsFunc(cell, func(r rune) bool {
		return r == ' ' || r == '\t' || r == ',' || r == '\n'
	})
	return fields
}

// dateOutcome is what git had to say about ONE cited endpoint. §6.2's date
// ladder takes R5's own predicate after amendment
// import-dates-only-from-a-reachable-commit, so "it resolved" is not enough:
// an orphaned or rewritten-away object resolves in the store and is reachable
// from no ref, and dating a row by it manufactures a row `verify` reports red
// the moment it lands. The three outcomes are what the caller needs to pick
// between the two repairs (retype the typo, restore or relax the orphan).
type dateOutcome int

const (
	dateAbsent      dateOutcome = iota // resolves to no commit — a typo
	dateUnreachable                    // resolves, but no ref reaches it
	dateResolved                       // resolves and is reachable: a date
)

// authorDate runs `git show -s --format=%H%n%aI` for one object, read-only,
// from the working directory, and judges the result against the run's
// reachable set. The FULL objectname comes back beside the date in the same
// process — that is what makes the membership test work for an abbreviated
// citation, and it costs no extra subprocess per citation.
//
// An object that does not resolve (a typo) yields dateAbsent, one that
// resolves but no ref reaches yields dateUnreachable; neither contributes a
// date and the caller leaves the token verbatim, under its own warning.
func (im *importer) authorDate(ctx context.Context, sha string) (string, dateOutcome) {
	// sha is a matched hex token, never interpolated into a shell.
	out, err := exec.CommandContext(ctx, //nolint:gosec // fixed argv, hex token
		"git", "show", "-s", "--format=%H%n%aI", sha+"^{commit}").Output()
	if err != nil {
		return "", dateAbsent
	}
	name, date, ok := strings.Cut(strings.TrimSpace(string(out)), "\n")
	if !ok {
		return "", dateAbsent
	}
	norm, err := normalizeGit(strings.TrimSpace(date))
	if err != nil {
		return "", dateAbsent
	}
	if _, ok := im.reachableSet(ctx)[strings.TrimSpace(name)]; !ok {
		return "", dateUnreachable
	}
	return norm, dateResolved
}

// reachableSet is the commit objectnames `git rev-list --all` walks — R5's
// predicate verbatim (internal/verify/rules_fs.go, gitReachableCommits: git
// documents that walk as "all the refs in refs/, along with HEAD", so
// refs/remotes is in and reflogs are out). ONE process per import run, cached
// here; the walk is never per citation.
//
// It runs from the process working directory, WITHOUT `-C <base>`, exactly as
// authorDate and firstCommitDate do — under a `cd` the two would otherwise
// consult different repositories and disagree about the same token.
//
// It is computed LAZILY: a zero-valued `&importer{}` is a legitimate
// construction (internal/verb/git_argv_test.go builds one) and must stay
// usable, and a non-citation cell must reach no subprocess at all.
//
// A git failure — no repository, no git, no commits — yields an EMPTY set
// rather than an error. That is behaviour-preserving: outside a repository
// `git show` resolves nothing either, so the ladder falls through to the
// explicit date or the `legacy-required` refusal exactly as it did before.
func (im *importer) reachableSet(ctx context.Context) map[string]struct{} {
	if im.reachableDone {
		return im.reachable
	}
	im.reachableDone = true
	im.reachable = make(map[string]struct{})
	// Fixed argv: no data-derived argument reaches this command.
	out, err := exec.CommandContext(ctx, "git", "rev-list", "--all").Output()
	if err != nil {
		return im.reachable
	}
	for line := range strings.SplitSeq(string(out), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			im.reachable[line] = struct{}{}
		}
	}
	return im.reachable
}

// firstCommitDate is the earliest author date of a commit touching the
// source file — INV-549's lower bound. An untracked file yields ok=false and
// the bound is skipped (you cannot bound what git does not know). git-log is
// topological, not author-date sorted (a rebase/squash — the exact history
// this verb imports — reorders author dates against parentage), so the bound
// is the MIN over every line, never the last line (A3).
func firstCommitDate(ctx context.Context, file string) (string, bool) {
	// file is the operator's explicit --file argument, passed as one argv.
	out, err := exec.CommandContext(ctx, //nolint:gosec // fixed argv, operator path
		"git", "log", "--format=%aI", "--follow", "--", file).Output()
	if err != nil {
		return "", false
	}
	var earliest string
	for line := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		norm, err := normalizeGit(line)
		if err != nil {
			continue
		}
		if earliest == "" || norm < earliest {
			earliest = norm
		}
	}
	if earliest == "" {
		return "", false
	}
	return earliest, true
}

// normalizeGit parses a git %aI author date (RFC3339 with offset) and
// re-renders it in canonical UTC, so every stored date is one shape.
//
// Its error carries NO §6.1 classification, unlike normalizeExplicit's below
// (task #98). Both callers treat a value git handed back that does not parse
// as "this object resolved no date" and carry on — `authorDate` returns
// dateAbsent, `firstCommitDate` skips the line — which is the right reading:
// git's output is not the operator's input, and a shape this parser does not
// know is not a request to refuse. Building the error with `refuse` therefore
// declared a code and an exit-1 refusal that no path can produce, and the
// declaration was the defect; the message is unchanged, bound included, since
// the value is still text this process did not write and a future caller that
// DOES surface it must not be handed an unbounded echo.
//
// The UTC year is bounded by yearInStoredForm below, for the reason that
// predicate's comment gives: a valid RFC3339 author date can convert to a year
// canonTime cannot express in four digits, and worklog.date is one of the
// columns §7's R17 judges against that form (amendment
// the-timestamp-form-is-judged-in-every-column-that-holds-it). Out of range the
// leg is DISQUALIFIED, not refused — the same existing error, so authorDate
// returns dateAbsent and firstCommitDate skips the line exactly as they do for a
// garbled date, and the episode falls back to the explicit date or the import
// moment. No refusal class is added: this error still carries none.
func normalizeGit(s string) (string, error) {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil || !yearInStoredForm(t) {
		//nolint:err113 // no caller surfaces or matches this error; see the doc comment
		return "", fmt.Errorf("unparseable git author date %q", bounded(s))
	}
	return t.UTC().Format(canonTime), nil
}

// yearInStoredForm reports whether an instant's UTC year fits the FOUR-DIGIT
// year every §5 stored form carries — canonTime and dateOnly alike. Go's year
// element is not fixed-width outside 0000..9999 and a UTC conversion can cross
// the boundary: `9999-12-31T23:00:00-05:00` is valid RFC3339 and converts to
// year 10000, `0000-01-01T00:30:00+01:00` to year -1. Nothing downstream
// catches either — checkBounds's future clause is a lexical string compare and
// both `'1' < '2'` and `'-' < '2'` read as "not future" — so the bound is
// judged at the parse, which is also the precondition that compare was written
// under (amendment
// close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store).
//
// It is a named predicate rather than an inline compare because the corpus
// date helpers judge one and the same bound.
func yearInStoredForm(t time.Time) bool {
	y := t.UTC().Year()
	return y >= 0 && y <= 9999
}

// parseExplicit is the single parse behind a corpus explicit date — a plain
// calendar day, or a full RFC3339 stamp — and the one place the year bound is
// applied. It returns the INSTANT rather than a formatted string because a
// caller may need a different §5 form of it: the close_sweep resolver stores
// the UTC day of the same instant the derived anchor is a timestamp of, and
// two forms of one parse cannot disagree the way two parses can.
func parseExplicit(s string) (time.Time, error) {
	t, err := time.Parse(dateOnly, s)
	if err != nil {
		t, err = time.Parse(time.RFC3339, s)
	}
	if err != nil {
		return time.Time{}, refuse("date", "unparseable date %q (want YYYY-MM-DD)", bounded(s))
	}
	if !yearInStoredForm(t) {
		return time.Time{}, refuse("date",
			"date %q converts to UTC year %d, outside the four-digit range 0000..9999 §5's stored forms can express",
			bounded(s), t.UTC().Year())
	}
	return t, nil
}

// normalizeExplicit parses a corpus `date` field — a plain calendar day, or
// a full RFC3339 stamp — into canonical UTC. A day-only value dates to
// midnight UTC.
func normalizeExplicit(s string) (string, error) {
	t, err := parseExplicit(s)
	if err != nil {
		return "", err
	}
	return t.UTC().Format(canonTime), nil
}

// sameDay reports whether two canonical timestamps fall on the same UTC
// calendar day — INV-261 compares days, not instants, because the modal
// contamination is an adjacent-day midnight drift.
func sameDay(a, b string) bool {
	if len(a) < dayLen || len(b) < dayLen {
		return a == b
	}
	return a[:dayLen] == b[:dayLen]
}

// resolvedEpisode is one worklog row after date derivation and increment
// splitting: the values that get INSERTed, plus the source code the per-epic
// map records and the input order that breaks a same-date tie.
type resolvedEpisode struct {
	epic, story, state          string
	commits, gate, review, note string
	legacyReason                string
	date, source                string
	order                       int
}

// resolvedTask is one task after date derivation and note folding.
type resolvedTask struct {
	in     taskRowIn
	date   string
	source string
	note   string
}

// resolveWorklog refuses the mixed shape (§6.2, §10.1), splits bundled
// increments (INV-444) into one episode each, then derives each episode's
// date, commits and note (§6.2). A fatal error (the mixed shape, a future
// date, or a relaxation used without --legacy) aborts the whole import before
// any write.
func (im *importer) resolveWorklog(ctx context.Context, rows []worklogRow) ([]resolvedEpisode, error) {
	var out []resolvedEpisode
	order := 0
	for i, r := range rows {
		// Before the split, not after: splitIncrements reads a bundling
		// row's cells from its increments alone, so the row's own cells
		// would reach no episode and no column.
		if fields := mixedWorklogCells(r); len(fields) > 0 {
			return nil, refuse("usage",
				"epic %q story %q worklog row %d carries increments and its own top-level %s; "+
					"a row carries increments or its own commit cells, never both — "+
					"move the cells into an increment, or drop them",
				bounded(r.Epic), bounded(r.Story), i+1, strings.Join(fields, " and "))
		}
		for _, ep := range splitIncrements(r) {
			ep.order = order
			order++
			resolved, err := im.resolveEpisode(ctx, ep)
			if err != nil {
				return nil, err
			}
			out = append(out, resolved)
		}
	}
	return out, nil
}

// mixedWorklogCells names the top-level cells a bundling row carries beside
// its increments — the field combination §6.2 refuses (amendment
// `worklog-mixed-increments-shape-is-refused`). Only the cells actually
// present are named, so an author who set only `gate` is not sent looking for
// a `commits` cell. A row without increments carries none by definition, and
// the shape is reachable only from a JSON corpus: `increments` is a
// JSON-tagged field and the md-table reader has no increments column, so the
// rule sits at the verb, where both readers' rows arrive, rather than in a
// reader.
func mixedWorklogCells(r worklogRow) []string {
	if len(r.Increments) == 0 {
		return nil
	}
	var fields []string
	if r.Commits != "" {
		fields = append(fields, "commits")
	}
	if r.Gate != "" {
		fields = append(fields, "gate")
	}
	return fields
}

// splitIncrements turns one corpus worklog entry into its episodes: a row
// bundling increments becomes one episode per increment (each with its own
// commits/gate/note, the parent's state/story/review/date inherited); a row
// without increments is one episode.
func splitIncrements(r worklogRow) []resolvedEpisode {
	base := resolvedEpisode{
		epic: r.Epic, story: r.Story, state: r.State,
		review: r.Review, date: r.Date, note: r.Note, legacyReason: r.LegacyReason,
	}
	if len(r.Increments) == 0 {
		base.commits, base.gate = r.Commits, r.Gate
		return []resolvedEpisode{base}
	}
	out := make([]resolvedEpisode, 0, len(r.Increments))
	for _, inc := range r.Increments {
		ep := base
		ep.commits, ep.gate = inc.Commits, inc.Gate
		if inc.Note != "" {
			ep.note = inc.Note
		}
		out = append(out, ep)
	}
	return out
}

// warnUnbacked names, as the import goes, every cited endpoint git could not
// back for this episode — the two failures under their OWN messages. The
// second is not a variant of the first: an object that RESOLVES is not a
// typo, and telling the operator it "resolves to no commit" sends them to
// retype a sha that is spelled correctly, when the repair is to restore the
// orphaned or rewritten-away commit or to relax the cell to `legacy:`. R5
// draws the same line in its own two messages (§7 R5, §6.2).
//
// Every corpus-supplied identifier echoed here is BOUNDED (#112's discipline,
// applied to the date engine by #155): the epic slug and the story id carry
// no length rule at any door, and the operator rehearsing an import reads
// these lines. The endpoint token needs no bound — `isCitationToken` admitted
// it only as 7-40 hex digits.
func (im *importer) warnUnbacked(ep resolvedEpisode, unresolved, unreachable []string) {
	for _, tok := range unresolved {
		im.warnf("warning: worklog %s/%s cites %s, which resolves to no commit; stored verbatim (verify reports it as R5)",
			bounded(ep.epic), bounded(ep.story), tok)
	}
	for _, tok := range unreachable {
		im.warnf("warning: worklog %s/%s cites %s, which is reachable from no ref; stored verbatim (verify reports it as R5)",
			bounded(ep.epic), bounded(ep.story), tok)
	}
}

// resolveEpisode runs the git-first date priority (INV-260), records a
// calendar-day disagreement (INV-261), applies the two bounds (INV-548/549),
// and settles the stored commits value (verbatim sha / legacy: / dropped
// placeholder) under the legacy switch.
func (im *importer) resolveEpisode(ctx context.Context, ep resolvedEpisode) (resolvedEpisode, error) {
	kind := classifyCommits(ep.commits)
	gitDate, unresolved, unreachable := im.gitDate(ctx, ep.commits, kind)
	// The bounding discipline the two unbacked-citation messages follow is
	// stated on warnUnbacked; the dates this function echoes below are
	// canonical ten-character days and need no bound.
	im.warnUnbacked(ep, unresolved, unreachable)

	commits, err := im.storedCommits(ep, kind)
	if err != nil {
		return ep, err
	}
	ep.commits = commits

	explicit, err := normalizeMaybe(ep.date)
	if err != nil {
		return ep, err
	}
	ep.date, ep.source = im.pickDate(gitDate, explicit)
	// §6.2: only a SYNTHESIZED import-time date is a --legacy relaxation. A
	// git-derived or explicit date is admitted without --legacy (an explicit
	// date field is not one of the three relaxations).
	if ep.source == srcImport && !im.legacy {
		return ep, refuse("legacy-required",
			"worklog %s/%s has no git or explicit date; a synthesized import-time date needs --legacy",
			bounded(ep.epic), bounded(ep.story))
	}
	if gitDate != "" && explicit != "" && !sameDay(gitDate, explicit) {
		im.warnf("warning: worklog %s/%s explicit date %s disagrees with git %s (git used)",
			bounded(ep.epic), bounded(ep.story), explicit[:dayLen], gitDate[:dayLen])
		// The note rider is ROW CONTENT, not a message: it is stored in
		// `worklog.note` and carries only the two canonical day prefixes, no
		// corpus-supplied identifier. Bounding it would truncate data rather
		// than a diagnostic, so it stays as it is.
		ep.note = appendNote(ep.note,
			fmt.Sprintf("[explicit date %s disagreed; git %s used]", explicit[:dayLen], gitDate[:dayLen]))
	}
	if err := im.checkBounds(ep.source, ep.date, "worklog "+bounded(ep.epic)+"/"+bounded(ep.story)); err != nil {
		return ep, err
	}
	return ep, nil
}

// storedCommits decides what lands in the commits column, by the cell's
// class (A4):
//   - legacy → the canonical `legacy: <reason>` (one space after the colon,
//     fixing A10), admitted only under --legacy — see legacyCell.
//   - citation → its tokens re-joined with a single space (canonical
//     whitespace). A lone unresolvable sha-shaped token is a typo kept
//     verbatim so R5 flags it (§6.2, INV-262); prose never reaches here.
//   - placeholder/empty → not a citation — see nonCitationCell.
func (im *importer) storedCommits(ep resolvedEpisode, kind commitClass) (string, error) {
	switch kind {
	case ccLegacy:
		return im.legacyCell(ep)
	case ccCitation:
		return strings.Join(commitTokens(ep.commits), " "), nil
	case ccPlaceholder, ccEmpty:
		return im.nonCitationCell(ep, kind)
	}
	return "", nil // unreachable: the switch is exhaustive over commitClass
}

// legacyCell canonicalises a `legacy:` cell. A bare prefix is outside the
// domain the column's schema comment declares (internal/schema/ddl.sql:
// `'legacy: <why>'`), and R5 skips every `legacy:`-prefixed cell BY NAME, so
// an unexplained prefix used to ride through full verify as if it were
// evidence (#117). The row's own `legacy_reason` is the corpus's answer to
// "why", and the constant is the one the placeholder path already defaults to
// — both routes into the column speak one vocabulary.
func (im *importer) legacyCell(ep resolvedEpisode) (string, error) {
	if !im.legacy {
		return "", refuse("legacy-required", "a legacy: commits value needs --legacy")
	}
	rest := legacyReason(ep.commits)
	if rest == "" {
		rest = ep.legacyReason
	}
	if rest == "" {
		rest = defaultLegacyReason
	}
	return legacyPrefix + rest, nil
}

// nonCitationCell settles a cell that cites nothing: a DONE row becomes
// `legacy: <reason>` under --legacy (INV-441) and is refused without it, and a
// row in any other state records no range.
//
// Whether that DONE-only narrowing is the rule §6.2 states is #117's amendment
// half and is not decided here. What is decided: the drop is not silent. The
// importer already names an unresolvable sha-shaped token as it goes rather
// than leaving it to verify, and dropped cell text is the strictly less
// recoverable case — nothing downstream can report a value no column holds.
// The echo is bounded like every corpus-supplied value in a message (#112).
func (im *importer) nonCitationCell(ep resolvedEpisode, kind commitClass) (string, error) {
	if ep.state == wlDone {
		if !im.legacy {
			return "", refuse("legacy-required",
				"DONE worklog row cites no resolvable commit range; recording it as legacy: needs --legacy")
		}
		reason := ep.legacyReason
		if reason == "" {
			reason = defaultLegacyReason
		}
		return legacyPrefix + reason, nil
	}
	if kind == ccPlaceholder {
		im.warnf("warning: worklog %s/%s cites %q, which is not a commit range; "+
			"its %s row stores no commits value and the cell text is dropped",
			bounded(ep.epic), bounded(ep.story), bounded(ep.commits), ep.state)
	}
	return "", nil
}

// pickDate is the git-first priority: git, else explicit, else import-time.
func (im *importer) pickDate(gitDate, explicit string) (string, string) {
	switch {
	case gitDate != "":
		return gitDate, srcGit
	case explicit != "":
		return explicit, srcExplicit
	default:
		return im.moment, srcImport
	}
}

// checkBounds applies the two honest bounds to a date the engine did NOT
// derive from git (INV-548/549): a future date fails the import; a date
// before the source file's first commit is reported and the import proceeds.
func (im *importer) checkBounds(source, date, label string) error {
	if source == srcGit {
		return nil
	}
	if date > im.moment {
		return refuse("future-date", "%s dates %s, later than the import moment %s — a future date is not an event date",
			label, date[:dayLen], im.moment[:dayLen])
	}
	if im.haveBound && date < im.sourceFirst {
		im.warnf("report: %s dates %s, before the source file's first commit %s (INV-549 bound)",
			label, date[:dayLen], im.sourceFirst[:dayLen])
	}
	return nil
}

// resolveTasks derives each task's date (explicit or import-time only — a
// task has no commits cell, INV-267) and folds pointer/steer fields into the
// note (INV-451/452).
func (im *importer) resolveTasks(rows []taskRowIn) ([]resolvedTask, error) {
	out := make([]resolvedTask, 0, len(rows))
	for _, r := range rows {
		explicit, err := normalizeMaybe(r.Date)
		if err != nil {
			return nil, err
		}
		date, source := im.moment, srcImport
		if explicit != "" {
			date, source = explicit, srcExplicit
		}
		// §6.2: only a SYNTHESIZED import-time date is a --legacy relaxation.
		// A task WITH an explicit date is admitted by a plain import; a
		// dateless task falls to the import moment and needs --legacy.
		// The title is the corpus's own text and carries no length rule, so
		// both sites bound it (#155) — `%q` was already there, and the two
		// halves do different work: `%q` escapes what could re-render the
		// line, `bounded` stops the line from carrying an arbitrary payload.
		if source == srcImport && !im.legacy {
			return nil, refuse("legacy-required",
				"task %q has no explicit date; a synthesized import-time date needs --legacy", bounded(r.Title))
		}
		if err := im.checkBounds(source, date, fmt.Sprintf("task %q", bounded(r.Title))); err != nil {
			return nil, err
		}
		out = append(out, resolvedTask{in: r, date: date, source: source, note: foldTaskNote(r)})
	}
	return out, nil
}

// foldTaskNote lands a non-file pointer and an owner steer as note content,
// never as a typed link or a synthesized unblock event (INV-451/452).
func foldTaskNote(r taskRowIn) string {
	note := r.Note
	if r.PointerNote != "" {
		note = appendNote(note, "[pointer: "+r.PointerNote+"]")
	}
	if r.OwnerSteer != "" {
		note = appendNote(note, "[owner steer: "+r.OwnerSteer+"]")
	}
	return note
}

// normalizeMaybe normalises an optional date field: empty stays empty.
func normalizeMaybe(s string) (string, error) {
	if s == "" {
		return "", nil
	}
	return normalizeExplicit(s)
}

func appendNote(note, add string) string {
	if note == "" {
		return add
	}
	return note + " " + add
}

func (im *importer) warnf(format string, args ...any) {
	im.warnings = append(im.warnings, fmt.Sprintf(format, args...))
}
