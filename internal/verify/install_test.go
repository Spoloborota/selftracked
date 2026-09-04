package verify_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/scaffold"
	"github.com/Spoloborota/selftracked/internal/verify"
)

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

// TC-OBS-156: the report prints one line per `adopt.*` key in §6.2's order,
// whatever the verdict, and carries the strongest verdict that applies.
func TestInstallReportsOneLinePerKeyInOrder(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	h.recordEverySane()
	// One key back to the empty seed (R19), one recorded and contradicted
	// (R18): the report must show all four verdict shapes at once.
	h.setAdopt("adopt.binary_channel", "")
	h.setAdopt("adopt.gitignore", "merged") // no .gitignore in this harness

	rep := h.verifyIn(verify.Install)
	wantKeys := []string{
		"adopt.binary_channel", "adopt.gitignore", "adopt.instruction_host",
		"adopt.sql_denial", "adopt.session_delivery", "adopt.hooks_mode",
	}
	gotKeys := make([]string, 0, len(rep.Install))
	gotVerdicts := make([]string, 0, len(rep.Install))
	for _, v := range rep.Install {
		gotKeys = append(gotKeys, v.Key)
		gotVerdicts = append(gotVerdicts, v.Verdict)
	}
	if strings.Join(gotKeys, ",") != strings.Join(wantKeys, ",") {
		t.Fatalf("per-key lines %v, want §6.2's order %v", gotKeys, wantKeys)
	}
	want := []string{"FAIL R19", "FAIL R18", "skip", "skip", "skip", "skip"}
	if strings.Join(gotVerdicts, ",") != strings.Join(want, ",") {
		t.Fatalf("verdicts %v, want %v", gotVerdicts, want)
	}
	// R19 takes precedence over R18 on the same key: an unrecorded choice is
	// reported as unrecorded, never as contradicted.
	if !hasRule(rep.Red, "R19") || !hasRule(rep.Red, "R18") {
		t.Fatalf("both rules must file findings; red = %v", rep.Red)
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
		// already the contradiction, and only the session-delivery case
		// needs a file that parses and still lacks the member.
		seedRed     func(h *harness)
		corroborate func(h *harness)
	}{
		{
			name: "gitignore", key: "adopt.gitignore", value: "merged",
			want:        ".gitignore",
			corroborate: writeGitignore,
		},
		{
			name: "instruction host", key: "adopt.instruction_host", value: "agents_md",
			want:        "AGENTS.md",
			corroborate: func(h *harness) { writeRepoFile(h, "AGENTS.md", "# selftracked\n") },
		},
		{
			name: "sql denial", key: "adopt.sql_denial", value: "settings",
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

// writeGitignore drops the template's anchored entries into the harness
// repository, which is the evidence `adopt.gitignore = merged` claims. The
// entries come from internal/scaffold, so the fixture cannot fall behind a
// template that grew a line.
func writeGitignore(h *harness) {
	h.t.Helper()
	writeRepoFile(h, ".gitignore", strings.Join(scaffold.GitignoreEntries(), "\n")+"\n")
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
