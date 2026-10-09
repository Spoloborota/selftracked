package verify_test

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/scaffold"
	"github.com/Spoloborota/selftracked/internal/verify"
)

// wantAdoptOrder is §6.2's order for the six `adopt.*` keys — the order the
// `--install` report prints one line per key in, written out once here so a
// case asserting the order and a case asserting the count cannot drift apart.
var wantAdoptOrder = []string{
	"adopt.binary_channel", "adopt.gitignore", "adopt.instruction_host",
	"adopt.sql_denial", "adopt.session_delivery", "adopt.hooks_mode",
}

// setAdopt records one adoption choice through raw SQL and refreshes the
// derived files, the way every other seed in this suite does. The verb path
// is `config set`'s own suite's subject; what these cases are about is what
// §7 does with the recorded value.
func (h *harness) setAdopt(key, value string) {
	h.t.Helper()
	h.exec(`UPDATE meta SET value = ? WHERE key = ?`, value, key)
	h.regen()
}

// recordEverySane records a lawful choice for every key, with the two
// file-backed ones pointed at evidence this harness actually carries, so a
// case can start from a GREEN install and change one thing.
func (h *harness) recordEverySane() {
	h.t.Helper()
	h.setAdopt("adopt.binary_channel", "go_install")
	h.setAdopt("adopt.gitignore", "declined")
	h.setAdopt("adopt.instruction_host", "plugin_only")
	h.setAdopt("adopt.sql_denial", "declined")
	h.setAdopt("adopt.session_delivery", "plugin")
	h.setAdopt("adopt.hooks_mode", "none")
}

// TC-OBS-155: `--install` runs Stage 0's quick_check plus R11/R18/R19 and NO
// data rule. The discriminator is a state that is red under full `verify` and
// invisible to `--install`: a green `--install` is a claim about the
// installation and never about tracker integrity.
func TestInstallPartitionRunsNoDataRule(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	h.recordEverySane()
	// R9's red fixture: a forged archive boundary no verb can write.
	h.exec(`UPDATE meta SET value = '5' WHERE key = 'events_archived_through'`)
	h.regen()

	full := h.verify(false)
	if !hasRule(full.Red, "R9") {
		t.Fatalf("full verify must be red on the forged boundary; got %v", full.Red)
	}
	install := h.verifyIn(verify.Install)
	if len(install.Red) != 0 {
		t.Fatalf("--install must run no data rule; got %v", install.Red)
	}
	if len(install.Install) != 6 {
		t.Fatalf("--install reported %d per-key lines, want one per adopt.* key", len(install.Install))
	}
}

// TC-OBS-155 (the Stage 0 half): `--install` runs Stage 0's `quick_check`,
// not nothing. The partition's whole subject is six `meta` rows, so a corrupt
// container makes every one of its reads untrustworthy — a green `--install`
// over a damaged file would be the one report this partition must never
// print. The discriminator is a physically corrupted page: `--install` must
// report it under `quick_check`, which is also how the case tells the cheap
// pragma apart from full `verify`'s `integrity_check`.
func TestInstallRunsStage0QuickCheck(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	h.recordEverySane()
	// `events` is chosen deliberately: it is a table the `--install`
	// partition never reads — its Stage 1 touches `meta` and the filesystem
	// and nothing else — so the file is damaged where Stage 0 looks and
	// intact where this partition's own six rows live. A green report here
	// would mean Stage 0 was skipped, not that the file was fine.
	corruptTablePage(h, "events")

	rep := h.verifyIn(verify.Install)
	msgs := ruleMessages(rep.Red, "integrity")
	if len(msgs) == 0 {
		t.Fatalf("--install must report the corrupt container; red = %v", rep.Red)
	}
	for _, msg := range msgs {
		if !strings.HasPrefix(msg, "quick_check: ") {
			t.Fatalf("--install must report Stage 0 under quick_check, got %q", msg)
		}
	}
	// The partition's own work still ran on the same pass — Stage 0 files a
	// finding, it does not abort the run.
	if len(rep.Install) != len(wantAdoptOrder) {
		t.Fatalf("--install reported %d per-key lines beside the Stage 0 finding", len(rep.Install))
	}

	// The same file under full `verify` is red under the EXPENSIVE pragma:
	// the two partitions differ in WHICH check they run, not in whether
	// Stage 0 runs at all. verify.Run is called directly here because full
	// `verify`'s Stage 1 does read the damaged table, so the pass ends in
	// the infrastructure branch — the Stage 0 verdict is already in the
	// report by then, which is exactly what this half asserts.
	full, _ := verify.Run(t.Context(), h.dir, verify.Full)
	stage0 := ruleMessages(full.Red, "integrity")
	if len(stage0) == 0 {
		t.Fatal("full verify must report the corrupt container too")
	}
	for _, msg := range stage0 {
		if !strings.HasPrefix(msg, "integrity_check: ") {
			t.Fatalf("full verify must report Stage 0 under integrity_check, got %q", msg)
		}
	}
}

// corruptTablePage overwrites the b-tree root page of one table in the
// tracker's database file. Page 1 — the file header and `sqlite_schema` —
// is left intact so the file still OPENS and the failure lands where Stage 0
// looks rather than in verify's infrastructure branch.
func corruptTablePage(h *harness, table string) {
	h.t.Helper()
	var root int
	h.withDB(func(db *sql.DB) {
		if err := db.QueryRowContext(h.t.Context(),
			`SELECT rootpage FROM sqlite_schema WHERE type = 'table' AND name = ?`, table).Scan(&root); err != nil {
			h.t.Fatalf("read %s's root page: %v", table, err)
		}
	})
	if root < 2 {
		h.t.Fatalf("%s claims root page %d; page 1 is the file header and is off limits", table, root)
	}
	path := filepath.Join(h.dir, "db.sqlite")
	raw, err := os.ReadFile(path)
	if err != nil {
		h.t.Fatal(err)
	}
	// The page size is the header's big-endian bytes 16..17, where the
	// value 1 encodes 65536 (the SQLite file format, section 1.3).
	pageSize := int(raw[16])<<8 | int(raw[17])
	if pageSize == 1 {
		pageSize = 65536
	}
	start := (root - 1) * pageSize
	if start+pageSize > len(raw) {
		h.t.Fatalf("page %d is past the end of a %d-byte file", root, len(raw))
	}
	for i := start; i < start+pageSize; i++ {
		raw[i] = 0xFF
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		h.t.Fatal(err)
	}
}

// TC-OBS-156: the report prints one line per `adopt.*` key in §6.2's order,
// whatever the verdict, and carries the strongest verdict that applies. All
// four shapes appear in ONE run — `ok` included, which is the shape a report
// that only listed failures would never print, and the reason this partition
// answers the detection question as well as the gate one.
func TestInstallReportsOneLinePerKeyInOrder(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	writeGitignore(h) // the evidence `adopt.gitignore = merged` claims
	h.recordEverySane()
	// One key back to the empty seed (R19), one recorded and corroborated
	// (ok), one recorded and contradicted (R18); recordEverySane leaves the
	// remaining three on predicateless values (skip).
	h.setAdopt("adopt.binary_channel", "")
	h.setAdopt("adopt.gitignore", "merged")           // and the tree agrees
	h.setAdopt("adopt.instruction_host", "agents_md") // no AGENTS.md here

	rep := h.verifyIn(verify.Install)
	gotKeys := make([]string, 0, len(rep.Install))
	gotVerdicts := make([]string, 0, len(rep.Install))
	for _, v := range rep.Install {
		gotKeys = append(gotKeys, v.Key)
		gotVerdicts = append(gotVerdicts, v.Verdict)
	}
	if strings.Join(gotKeys, ",") != strings.Join(wantAdoptOrder, ",") {
		t.Fatalf("per-key lines %v, want §6.2's order %v", gotKeys, wantAdoptOrder)
	}
	want := []string{"FAIL R19", "ok", "FAIL R18", "skip", "skip", "skip"}
	if strings.Join(gotVerdicts, ",") != strings.Join(want, ",") {
		t.Fatalf("verdicts %v, want %v", gotVerdicts, want)
	}
	if !hasRule(rep.Red, "R19") || !hasRule(rep.Red, "R18") {
		t.Fatalf("both rules must file findings; red = %v", rep.Red)
	}
	// An empty value is R19's alone; R18 never evaluates it. The unrecorded
	// key must therefore appear in R19's findings and in NO R18 finding —
	// which is the reachable half of what the two rules divide between them.
	for _, msg := range ruleMessages(rep.Red, "R18") {
		if strings.Contains(msg, "adopt.binary_channel") {
			t.Fatalf("R18 evaluated the empty seed: %q", msg)
		}
	}
	unrecorded := ruleMessages(rep.Red, "R19")
	if len(unrecorded) != 1 || !strings.Contains(unrecorded[0], "adopt.binary_channel") {
		t.Fatalf("R19 must file exactly the unrecorded key; got %v", unrecorded)
	}
}

// TC-OBS-156 (the green half): a recorded choice the working tree agrees with
// reads `ok`, and the partition is green — including R11, which
// `adopt.hooks_mode = none` silences (TC-HOOKS-59's other half).
func TestInstallIsGreenOnACompleteRecord(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	writeGitignore(h)
	h.recordEverySane()
	h.setAdopt("adopt.gitignore", "merged")

	rep := h.verifyIn(verify.Install)
	if len(rep.Red) != 0 || len(rep.Advisory) != 0 {
		t.Fatalf("a complete, corroborated record must be green; red=%v advisory=%v", rep.Red, rep.Advisory)
	}
	for _, v := range rep.Install {
		if v.Failed() {
			t.Fatalf("%s reported %s: %s", v.Key, v.Verdict, v.Detail)
		}
	}
}

// TC-OBS-158: the `--json` document gains `"install"` beside `"fast"`, a
// three-valued mode between them, and an `"ok"` array that is `[]` and never
// null.
func TestInstallJSONShape(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	writeGitignore(h)
	h.recordEverySane()
	h.setAdopt("adopt.gitignore", "merged")

	var doc struct {
		Fast    bool `json:"fast"`
		Install bool `json:"install"`
		Red     []struct {
			Rule string `json:"rule"`
		} `json:"red"`
		Advisory []struct {
			Rule string `json:"rule"`
		} `json:"advisory"`
		OK []struct {
			Rule    string `json:"rule"`
			Element string `json:"element"`
			Detail  string `json:"detail"`
		} `json:"ok"`
	}
	raw := renderJSON(h, verify.Install)
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		t.Fatalf("verify --install --json is not valid JSON: %v (%s)", err, raw)
	}
	if doc.Fast || !doc.Install {
		t.Fatalf(`want fast=false install=true; got %+v`, doc)
	}
	if len(doc.OK) != 6 {
		t.Fatalf("the ok array carries %d entries, want one per adopt.* key: %s", len(doc.OK), raw)
	}
	if doc.OK[0].Element != "adopt.binary_channel" || doc.OK[0].Rule != "R18" {
		t.Fatalf("an ok entry does not carry {rule, element, detail}: %+v", doc.OK[0])
	}
	// Empty as [], never null: a caller indexes it without a nil check.
	if !strings.Contains(renderJSON(newHarness(t), verify.Full), `"ok":[]`) {
		t.Fatalf("the ok array must render as [] when empty: %s", renderJSON(newHarness(t), verify.Full))
	}
}

// TC-OBS-159: plain `verify` gains exactly one thing — R18, red — and does
// NOT run R19. A tracker that recorded no choice makes no claim and stays
// green, which is every tracker that installed the tool the plain way.
func TestFullVerifyGainsR18AndNotR19(t *testing.T) {
	t.Parallel()

	fresh := newHarness(t).verify(false)
	if hasRule(fresh.Red, "R18") || hasRule(fresh.Red, "R19") {
		t.Fatalf("an unrecorded tracker must stay green in full verify; red = %v", fresh.Red)
	}

	h := newHarness(t)
	h.setAdopt("adopt.gitignore", "merged") // recorded, and disk says otherwise
	rep := h.verify(false)
	if !hasRule(rep.Red, "R18") {
		t.Fatalf("a contradicted recorded choice must be RED in full verify; red = %v", rep.Red)
	}
	if hasRule(rep.Red, "R19") || hasRule(rep.Advisory, "R19") {
		t.Fatalf("R19 must not run outside --install; report = %+v", rep)
	}
	// And `--fast` gains nothing: the pre-commit path is untouched, so no
	// commit can newly fail.
	fast := h.verify(true)
	if hasRule(fast.Red, "R18") || hasRule(fast.Advisory, "R18") {
		t.Fatalf("R18 must stay out of --fast; report = %+v", fast)
	}
}

// TC-HOOKS-58: R11 is advisory in full `verify` and RED in `--install` on the
// same state — the one partition-dependent severity §7 carries.
func TestR11SeverityIsPartitionDependent(t *testing.T) {
	t.Parallel()

	h := newHarness(t) // a fresh git repo has no chained hooks
	if !hasRule(h.verify(false).Advisory, "R11") {
		t.Fatal("R11 must stay advisory in full verify")
	}
	if !hasRule(h.verifyIn(verify.Install).Red, "R11") {
		t.Fatal("R11 must be red in --install")
	}
	if hasRule(h.verify(true).Advisory, "R11") || hasRule(h.verify(true).Red, "R11") {
		t.Fatal("R11 must stay out of --fast")
	}
}

// TC-HOOKS-59: `adopt.hooks_mode = none` silences R11 in BOTH partitions that
// run it, and only the RECORDED value does — the empty seed leaves R11
// saying exactly what it says today.
func TestRecordedHooksModeNoneSilencesR11(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	h.setAdopt("adopt.hooks_mode", "none")
	if hasRule(h.verify(false).Advisory, "R11") {
		t.Fatal("a recorded hooks_mode=none must silence R11 in full verify")
	}
	if hasRule(h.verifyIn(verify.Install).Red, "R11") {
		t.Fatal("a recorded hooks_mode=none must silence R11 in --install")
	}
	h.setAdopt("adopt.hooks_mode", "chained")
	if !hasRule(h.verify(false).Advisory, "R11") {
		t.Fatal("R11 must speak again once a different mode is recorded")
	}
	h.setAdopt("adopt.hooks_mode", "")
	if !hasRule(h.verify(false).Advisory, "R11") {
		t.Fatal("the empty seed must silence nothing")
	}
}

// TestR18PredicatePerKey is §7's per-predicate fixture obligation: R18 takes
// one red fixture per `adopt.*` key that HAS a disk predicate — four of the
// six — because one fixture for the rule would leave three predicates
// unproven.
func TestR18PredicatePerKey(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name, key, value, want string
		// seedRed is the state that makes the recorded choice FALSE. It is
		// optional: for three of the four keys "the file is not there" is
		// already the contradiction. The session-delivery case needs a file
		// that parses and still lacks the member, and the cases that pin a
		// predicate's other red branch — a file that is there and still
		// contradicts the record — seed one too.
		seedRed     func(h *harness)
		corroborate func(h *harness)
	}{
		{
			name: "gitignore", key: "adopt.gitignore", value: "merged",
			want:        ".gitignore",
			corroborate: writeGitignore,
		},
		{
			// A partial ignore file is as red as a missing one: every
			// anchored entry the template ships is required.
			name: "gitignore, an entry missing", key: "adopt.gitignore", value: "merged",
			want: "is missing 1 of the template's anchored entries",
			seedRed: func(h *harness) {
				writeRepoFile(h, scaffold.IgnoreFile, strings.Join(scaffold.GitignoreEntries()[1:], "\n")+"\n")
			},
			corroborate: writeGitignore,
		},
		{
			name: "instruction host", key: "adopt.instruction_host", value: "agents_md",
			want:        "AGENTS.md",
			corroborate: func(h *harness) { writeRepoFile(h, "AGENTS.md", "# selftracked\n") },
		},
		{
			// The file is there and mentions the word, but carries no
			// section heading.
			name: "instruction host, a mention but no section", key: "adopt.instruction_host", value: "agents_md",
			want: "AGENTS.md exists but carries no selftracked section (a heading such as `## selftracked`)",
			seedRed: func(h *harness) {
				writeRepoFile(h, "AGENTS.md", "We do not use selftracked in this repository.\n")
			},
			corroborate: func(h *harness) {
				writeRepoFile(h, "AGENTS.md", "intro\n\n# selftracked: state changes only through verbs\n- x\n")
			},
		},
		{
			name: "instruction host, claude rule", key: "adopt.instruction_host", value: "claude_rule",
			want: ".claude/rules/selftracked.md",
			corroborate: func(h *harness) {
				writeRepoFile(h, ".claude/rules/selftracked.md", "## selftracked\n")
			},
		},
		{
			name: "instruction host, claude md", key: "adopt.instruction_host", value: "claude_md",
			want:        ".claude/CLAUDE.md",
			corroborate: func(h *harness) { writeRepoFile(h, "CLAUDE.md", "# selftracked\n") },
		},
		{
			// The settings file parses, and its deny array holds an entry
			// that is neither spelling of the raw-SQL denial.
			name: "sql denial, holds neither", key: "adopt.sql_denial", value: "settings",
			want: "holds neither",
			seedRed: func(h *harness) {
				writeRepoFile(h, ".claude/settings.json", `{"permissions":{"deny":["Bash(rm:*)"]}}`)
			},
			corroborate: func(h *harness) {
				writeRepoFile(h, ".claude/settings.json", `{"permissions":{"deny":["Bash(sqlite3 *.selftracked/*)"]}}`)
			},
		},
		{
			// The path-scoped entry the adoption skill's settings stage
			// writes (§9 stage 7) — the preferred spelling.
			name: "sql denial", key: "adopt.sql_denial", value: "settings",
			want: ".claude/settings.json",
			corroborate: func(h *harness) {
				writeRepoFile(h, ".claude/settings.json", `{"permissions":{"deny":["Bash(sqlite3 *.selftracked/*)"]}}`)
			},
		},
		{
			// The unscoped entry the pre-plugin scaffold's template carried:
			// a settings file written by that scaffold still satisfies the
			// record it made.
			name: "sql denial, scaffold-era spelling", key: "adopt.sql_denial", value: "settings",
			want: ".claude/settings.json",
			corroborate: func(h *harness) {
				writeRepoFile(h, ".claude/settings.json", `{"permissions":{"deny":["Bash(sqlite3:*)"]}}`)
			},
		},
		{
			name: "session delivery", key: "adopt.session_delivery", value: "settings_hook",
			want: "hooks.SessionStart",
			seedRed: func(h *harness) {
				writeRepoFile(h, ".claude/settings.json", `{"permissions":{"deny":[]}}`)
			},
			corroborate: func(h *harness) {
				writeRepoFile(h, ".claude/settings.json", `{"hooks":{"SessionStart":[{"hooks":[]}]}}`)
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Red: the choice is recorded and the working tree contradicts it.
			red := newHarness(t)
			if tc.seedRed != nil {
				tc.seedRed(red)
			}
			red.setAdopt(tc.key, tc.value)
			msgs := ruleMessages(red.verify(false).Red, "R18")
			if len(msgs) != 1 || !strings.Contains(msgs[0], tc.key) {
				t.Fatalf("R18 must fire once on %s; got %v", tc.key, msgs)
			}
			if !strings.Contains(msgs[0], tc.want) {
				t.Fatalf("the finding must name its evidence %q; got %q", tc.want, msgs[0])
			}
			// Green: the same record, corroborated.
			green := newHarness(t)
			tc.corroborate(green)
			green.setAdopt(tc.key, tc.value)
			if got := ruleMessages(green.verify(false).Red, "R18"); len(got) != 0 {
				t.Fatalf("a corroborated record must be silent; got %v", got)
			}
		})
	}
}

// TestR18NeverFiresOnThePredicatelessKeys states the two honest limits rather
// than leaving them to be discovered: `adopt.binary_channel` leaves no
// repository evidence, and `adopt.hooks_mode`'s evidence is per-clone and
// belongs to R11.
func TestR18NeverFiresOnThePredicatelessKeys(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ key, value string }{
		{"adopt.binary_channel", "go_install"},
		{"adopt.binary_channel", "path_incumbent"},
		{"adopt.hooks_mode", "hooks_path"},
		{"adopt.hooks_mode", "chained"},
	} {
		h := newHarness(t)
		h.setAdopt(tc.key, tc.value)
		if got := ruleMessages(h.verify(false).Red, "R18"); len(got) != 0 {
			t.Errorf("R18 fired on %s = %s, which carries no repository-side predicate: %v", tc.key, tc.value, got)
		}
	}
}

// renderJSON runs the partition and returns verify's own --json document.
func renderJSON(h *harness, p verify.Partition) string {
	h.t.Helper()
	var b strings.Builder
	verify.EmitJSONForTest(&b, h.verifyIn(p))

	return b.String()
}

// TestR18ReadsTheInstanceIgnoreFileNotTheRoot: a tracker initialised before
// the ignore file moved into the instance carries the lines in its root
// .gitignore and has no instance file (§9, amendment
// `the-ignore-file-lives-in-the-instance`). The root file is not evidence:
// a recorded `merged` is red, the finding names the route that writes the
// file, and the instance file alone turns it green.
func TestR18ReadsTheInstanceIgnoreFileNotTheRoot(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.setAdopt("adopt.gitignore", "merged")
	entries := scaffold.GitignoreEntries()
	rootLines := make([]string, 0, len(entries))
	for _, e := range entries {
		rootLines = append(rootLines, "/.selftracked"+e)
	}
	writeRepoFile(h, ".gitignore", strings.Join(rootLines, "\n")+"\n")
	rep := h.verify(false)
	if !hasRule(rep.Red, "R18") {
		t.Fatalf("root ignore lines must not satisfy R18; red = %v", rep.Red)
	}
	named := false
	for _, v := range rep.Red {
		if v.Rule == "R18" && strings.Contains(v.Message, scaffold.IgnoreFile) &&
			strings.Contains(v.Message, "strk init --force") {
			named = true
		}
	}
	if !named {
		t.Fatalf("the R18 finding must name %s and `strk init --force`; red = %v", scaffold.IgnoreFile, rep.Red)
	}
	writeGitignore(h)
	if rep := h.verify(false); hasRule(rep.Red, "R18") {
		t.Fatalf("the instance's ignore file must satisfy R18; red = %v", rep.Red)
	}
}

// TestR18RefusesEveryNegationLine: init writes the instance's ignore file
// whole and the template has no negation, so any line that, trimmed, begins
// with `!` is a finding that names the line and the repair — the exact
// negation of an entry, another spelling of it, one of a name the template
// does not list, and one git would read as a literal pattern alike. A line
// that only contains the character is not one.
func TestR18RefusesEveryNegationLine(t *testing.T) {
	t.Parallel()
	entries := scaffold.GitignoreEntries()
	body := strings.Join(entries, "\n") + "\n"
	h := newHarness(t)
	h.setAdopt("adopt.gitignore", "merged")

	for _, line := range []string{"\\!notes.txt", "#!notes.txt", "/notes!.txt"} {
		writeRepoFile(h, scaffold.IgnoreFile, body+line+"\n")
		if rep := h.verify(false); hasRule(rep.Red, "R18") {
			t.Errorf("the line %q is no negation and must not be a finding; red = %v", line, rep.Red)
		}
	}

	for _, line := range []string{"!" + entries[0], "!db.sqlite", "!*", "!/notes.txt", "  !" + entries[0] + "  ", "!*\r"} {
		writeRepoFile(h, scaffold.IgnoreFile, line+"\n"+body)
		msgs := ruleMessages(h.verify(false).Red, "R18")
		want := "carries 1 negation line(s) (" + strings.TrimSpace(line) + ")"
		found := false
		for _, m := range msgs {
			if strings.Contains(m, want) && strings.Contains(m, "strk init --force") {
				found = true
			}
		}
		if !found {
			t.Errorf("the negation line %q must be an R18 finding naming the line and the repair (%q); got %v",
				line, want, msgs)
		}
	}

	// The position that un-ignores an entry is after it, and every negation
	// line is counted and named, not only the first.
	for _, c := range []struct{ tail, want string }{
		{"!" + entries[0] + "\n", "carries 1 negation line(s) (!" + entries[0] + ")"},
		{"!" + entries[0] + "\n!db.sqlite\n", "carries 2 negation line(s) (!" + entries[0] + ", !db.sqlite)"},
	} {
		writeRepoFile(h, scaffold.IgnoreFile, body+c.tail)
		msgs := ruleMessages(h.verify(false).Red, "R18")
		if len(msgs) != 1 || !strings.Contains(msgs[0], c.want) {
			t.Errorf("the negation lines %q after the entries must be one R18 finding naming them (%q); got %v",
				c.tail, c.want, msgs)
		}
	}
}

// TestR18NamesANegationLineClippedAndEscaped: the instance's ignore file is
// tracked, so a negation line is a contributor's text. The finding names it
// clipped to 60 runes, the rest elided, and with every invisible rune
// escaped, so verify neither reproduces a flood nor writes a control byte to
// the operator's terminal.
func TestR18NamesANegationLineClippedAndEscaped(t *testing.T) {
	t.Parallel()
	body := strings.Join(scaffold.GitignoreEntries(), "\n") + "\n"
	h := newHarness(t)
	h.setAdopt("adopt.gitignore", "merged")

	for _, c := range []struct{ line, want string }{
		{"!/" + strings.Repeat("A", 5000) + "\x1b[31mRED\x1b[0m", "(!/" + strings.Repeat("A", 58) + "…)"},
		{"!/x\x1b[31mRED\x1b[0m", `(!/x\u{1B}[31mRED\u{1B}[0m)`},
	} {
		writeRepoFile(h, scaffold.IgnoreFile, body+c.line+"\n")
		msgs := ruleMessages(h.verify(false).Red, "R18")
		if len(msgs) != 1 || !strings.Contains(msgs[0], "carries 1 negation line(s) "+c.want) ||
			strings.Contains(msgs[0], "\x1b") {
			t.Errorf("the negation line must be named clipped and escaped as %q, with no ESC byte; got %q",
				c.want, msgs)
		}
	}
}

// TestR18ReadsAnEntryOnTheRawLine: R18 compares an entry on the raw line,
// untrimmed, by the ruled design, so a template entry with a space or a tab
// before it, or a space or a carriage return after it, counts as missing.
// For git a leading space makes another pattern, which no longer ignores the
// file; git itself still honours an entry followed by a trailing space or a
// carriage return, which R18 reports as missing all the same.
func TestR18ReadsAnEntryOnTheRawLine(t *testing.T) {
	t.Parallel()
	entries := scaffold.GitignoreEntries()
	h := newHarness(t)
	h.setAdopt("adopt.gitignore", "merged")

	for _, altered := range []string{" " + entries[0], "\t" + entries[0], entries[0] + " ", entries[0] + "\r"} {
		lines := append([]string{altered}, entries[1:]...)
		writeRepoFile(h, scaffold.IgnoreFile, strings.Join(lines, "\n")+"\n")
		msgs := ruleMessages(h.verify(false).Red, "R18")
		want := "is missing 1 of the template's anchored entries (" + entries[0] + ")"
		found := false
		for _, m := range msgs {
			if strings.Contains(m, want) {
				found = true
			}
		}
		if !found {
			t.Errorf("the entry written %q must count as missing (%q); got %v", altered, want, msgs)
		}
	}
}

// TestR18ClipsTheMissingEntries: a finding on a partial ignore file counts
// every missing entry and names the first three of them, eliding the rest,
// so it stays one terminal line whatever the template grows to.
func TestR18ClipsTheMissingEntries(t *testing.T) {
	t.Parallel()
	entries := scaffold.GitignoreEntries()
	if len(entries) <= 3 {
		t.Fatalf("the template ships %d entries; this case needs more than three", len(entries))
	}
	h := newHarness(t)
	writeRepoFile(h, scaffold.IgnoreFile, "# not one anchored entry\n")
	h.setAdopt("adopt.gitignore", "merged")
	msgs := ruleMessages(h.verify(false).Red, "R18")
	want := fmt.Sprintf("is missing %d of the template's anchored entries (%s, %s, %s, …)",
		len(entries), entries[0], entries[1], entries[2])
	if len(msgs) != 1 || !strings.Contains(msgs[0], want) {
		t.Fatalf("R18 must fire once with %q; got %v", want, msgs)
	}
}

// TestR18RefusesALinkedIgnoreFile: the instance's ignore file is read only
// when it is a regular file. A symbolic link there — even to a file that
// carries every entry — is a red finding on `adopt.gitignore`, never a read
// through the link: a FIFO behind one would block verify.
func TestR18RefusesALinkedIgnoreFile(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	target := filepath.Join(t.TempDir(), "ignore")
	body := strings.Join(scaffold.GitignoreEntries(), "\n") + "\n"
	if err := os.WriteFile(target, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(h.root, filepath.FromSlash(scaffold.IgnoreFile))); err != nil {
		t.Skipf("symbolic links are unavailable here: %v", err)
	}
	h.setAdopt("adopt.gitignore", "merged")
	msgs := ruleMessages(h.verify(false).Red, "R18")
	if len(msgs) != 1 || !strings.Contains(msgs[0], "adopt.gitignore") ||
		!strings.Contains(msgs[0], "not a regular file") {
		t.Fatalf("a linked ignore file must be one red R18 finding on adopt.gitignore; got %v", msgs)
	}
}

// TestR18ClaudeMdReadsEitherProjectHome: `adopt.instruction_host =
// claude_md` is satisfied by either home a project's CLAUDE.md lives in —
// the repository root or .claude/ — and is red when neither carries the
// section, with both paths named.
func TestR18ClaudeMdReadsEitherProjectHome(t *testing.T) {
	t.Parallel()
	red := newHarness(t)
	red.setAdopt("adopt.instruction_host", "claude_md")
	msgs := ruleMessages(red.verify(false).Red, "R18")
	if len(msgs) != 1 || !strings.Contains(msgs[0], "but CLAUDE.md ") ||
		!strings.Contains(msgs[0], ".claude/CLAUDE.md") {
		t.Fatalf("with neither home present R18 must fire once, naming both; got %v", msgs)
	}
	for _, home := range []string{"CLAUDE.md", ".claude/CLAUDE.md"} {
		h := newHarness(t)
		writeRepoFile(h, home, "## selftracked\n- read the state first\n")
		h.setAdopt("adopt.instruction_host", "claude_md")
		if got := ruleMessages(h.verify(false).Red, "R18"); len(got) != 0 {
			t.Errorf("the section in %s must satisfy claude_md; got %v", home, got)
		}
	}
}

// TestR18InstructionHostReadsTheSectionHeading: the selftracked section is a
// markdown heading whose text begins with the word. Each form the adoption
// skill's instructions stage writes is accepted; a mention of the word, a
// `.selftracked/` path, a heading inside a fenced block, a marker with no
// space and a heading that only begins with the letters are not the section.
func TestR18InstructionHostReadsTheSectionHeading(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.setAdopt("adopt.instruction_host", "agents_md")
	for _, tc := range []struct {
		body    string
		section bool
	}{
		{"intro\n\n## selftracked\n- x\n", true},
		{"intro\n\n# selftracked\n- x\n", true},
		{"intro\n\n# selftracked: state changes only through verbs\n- x\n", true},
		{"We do not use selftracked in this repository.\n", false},
		{"See .selftracked/ for nothing.\n", false},
		{"```\n# selftracked\n```\n", false},
		{"#selftracked\n", false},
		{"## selftracked-like tools\n", false},
		// A byte-order mark before the first line's heading is read past
		// (task #458); one anywhere else is text.
		{"\ufeff# selftracked\n", true},
		{"intro\n\ufeff# selftracked\n", false},
	} {
		writeRepoFile(h, "AGENTS.md", tc.body)
		if red := hasRule(h.verify(false).Red, "R18"); red == tc.section {
			t.Errorf("AGENTS.md %q: R18 red = %v, want %v", tc.body, red, !tc.section)
		}
	}
}

// writeGitignore drops the template's anchored entries into the harness
// repository's instance ignore file, which is the evidence
// `adopt.gitignore = merged` claims. The path and the entries come from
// internal/scaffold, so the fixture cannot fall behind a template that grew
// a line.
func writeGitignore(h *harness) {
	h.t.Helper()
	writeRepoFile(h, scaffold.IgnoreFile, strings.Join(scaffold.GitignoreEntries(), "\n")+"\n")
}

func writeRepoFile(h *harness, rel, content string) {
	h.t.Helper()
	path := filepath.Join(h.root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		h.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		h.t.Fatal(err)
	}
}
