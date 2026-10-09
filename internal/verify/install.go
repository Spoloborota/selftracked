package verify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Spoloborota/selftracked/internal/configdomain"
	"github.com/Spoloborota/selftracked/internal/rules"
	"github.com/Spoloborota/selftracked/internal/scaffold"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/textrules"
)

// The two rule names this file files findings under, named once.
const (
	ruleR18 = "R18"
	ruleR19 = "R19"
)

// hooksModeKey and hooksModeNone are the one `adopt.*` value that changes
// another rule's behaviour: `adopt.hooks_mode = none` records a deliberate
// decision not to activate git hooks, and a warning about an absence the
// operator chose and recorded is noise, not a finding (§7, R11's row). Only
// the RECORDED value silences R11 — the empty seed leaves it saying exactly
// what it says today.
const (
	hooksModeKey  = "adopt.hooks_mode"
	hooksModeNone = "none"
)

// The verdict tokens the per-key report prints, strongest first (§7).
const (
	verdictUnrecorded  = "FAIL " + ruleR19
	verdictContradicts = "FAIL " + ruleR18
	verdictSkip        = "skip"
	verdictOK          = "ok"
)

// InstallVerdict is one `adopt.*` key's line in the `--install` report.
// The partition prints a line for what it FOUND and not only for what
// failed, because one run serves both uses — the detection before an
// adoption's stages and the gate after them — and a report that is silent
// on the keys that passed cannot answer the first question.
type InstallVerdict struct {
	Key     string // the `adopt.*` key
	Verdict string // FAIL R19 · FAIL R18 · skip · ok
	Rule    string // the rule that reached the verdict: R18 or R19
	Detail  string // what was found, and for a failure the repair
}

// Failed reports whether this verdict is a violation rather than a finding
// about a healthy key.
func (v InstallVerdict) Failed() bool {
	return v.Verdict == verdictUnrecorded || v.Verdict == verdictContradicts
}

// stage1Install is the `--install` partition's Stage 1: R11, R18 and R19 and
// NO data rule. A green run here is a claim about the installation and never
// about tracker integrity — which is why nothing else may join this list.
func stage1Install(ctx context.Context, db schema.Queryer, dir string, rep *Report) error {
	adopt, err := readAdoptKeys(ctx, db)
	if err != nil {
		return err
	}
	root := filepath.Dir(dir)
	for _, key := range configdomain.AdoptKeys {
		v := installVerdict(root, key, adopt[key])
		rep.Install = append(rep.Install, v)
		// The rule name is spelled out per branch rather than read off the
		// verdict: internal/verify's own declared-rules walker resolves a
		// finding's rule from a literal, a package-level const or a
		// parameter, and refuses to guess at a struct field — so a rule that
		// named itself only through data would drop out of the coverage gate.
		switch v.Verdict {
		case verdictUnrecorded:
			rep.route([]rules.Violation{{Rule: ruleR19, Message: v.Key + ": " + v.Detail}})
		case verdictContradicts:
			rep.route([]rules.Violation{{Rule: ruleR18, Message: v.Key + ": " + v.Detail}})
		}
	}
	hooks, err := r11Gated(ctx, db, dir)
	if err != nil {
		return err
	}
	rep.route(hooks)
	return nil
}

// installVerdict is one key's verdict, carrying the STRONGEST that applies:
// R19 when the key is unrecorded, else R18 when disk contradicts it, else
// `skip` when the recorded value has no repository-side predicate, else
// `ok`. R19 takes precedence over R18 on the same key by design — an
// unrecorded choice is reported as unrecorded, never as contradicted.
func installVerdict(root, key, value string) InstallVerdict {
	if value == "" {
		return InstallVerdict{
			Key: key, Verdict: verdictUnrecorded, Rule: ruleR19,
			Detail: "no choice recorded (the empty seed); repair: strk config set " +
				key + " <" + strings.Join(mustVocabulary(key), "|") + ">",
		}
	}
	ok, detail := adoptPredicate(root, key, value)
	switch {
	case detail == "":
		return InstallVerdict{
			Key: key, Verdict: verdictSkip, Rule: ruleR18,
			Detail: "recorded " + value + "; no repository-side predicate — nothing on disk can confirm or " +
				"contradict it here",
		}
	case ok:
		return InstallVerdict{Key: key, Verdict: verdictOK, Rule: ruleR18, Detail: "recorded " + value + "; " + detail}
	default:
		return InstallVerdict{
			Key: key, Verdict: verdictContradicts, Rule: ruleR18,
			Detail: "recorded " + value + " but " + detail +
				"; repair: re-run the adoption stage, or record the choice actually made (strk config set " +
				key + " …)",
		}
	}
}

// mustVocabulary is key's closed vocabulary; an empty slice for a key that
// is not an adoption key, which the callers above cannot produce.
func mustVocabulary(key string) []string {
	vals, _ := configdomain.AdoptVocabulary(key)
	return vals
}

// adoptPredicate is R18's per-key evidence test. It returns whether the
// working tree agrees with the recorded value, and a sentence describing
// what was looked at — EMPTY when this value has no repository-side
// predicate at all, which the caller renders as `skip`.
//
// Two keys carry no predicate under any value, stated here rather than left
// to be discovered. `adopt.binary_channel`: how a binary was obtained leaves
// no repository evidence, and a lookup from inside the running binary is
// tautological — the key exists so the record is complete and the report can
// print it. `adopt.hooks_mode`: its evidence is per-clone and belongs to
// R11, which is red in this very partition; duplicating it here would give
// one condition two descriptions.
func adoptPredicate(root, key, value string) (bool, string) {
	switch key {
	case "adopt.binary_channel", hooksModeKey:
		return true, ""
	case "adopt.gitignore":
		if value != "merged" {
			return true, ""
		}
		return gitignoreMerged(root)
	case "adopt.instruction_host":
		return instructionHost(root, value)
	case "adopt.sql_denial":
		if value != "settings" {
			return true, ""
		}
		return sqlDenied(root)
	case "adopt.session_delivery":
		if value != "settings_hook" {
			return true, ""
		}
		return sessionHook(root)
	}
	return true, ""
}

// settingsPath is the harness settings file two predicates read.
const settingsPath = ".claude/settings.json"

// errNotRegular is readRegular's refusal: something other than a regular
// file sits at the path.
var errNotRegular = errors.New("not a regular file")

// readRegular reads a file R18 names by a fixed path, and only when it is a
// regular file: the paths are tracked, so a contributor controls what sits
// there, and a FIFO or a device behind one would block the read or never
// end it. follow says whether a symbolic link is followed to a regular
// target — an adopter's instruction or settings file may be a link to
// another of theirs — or is itself refused (the instance's ignore file).
func readRegular(path string, follow bool) ([]byte, error) {
	stat := os.Stat
	if !follow {
		stat = os.Lstat
	}
	info, err := stat(path)
	if err != nil {
		return nil, fmt.Errorf("verify: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("verify: %s: %w", path, errNotRegular)
	}
	//nolint:gosec // a fixed relative path under the repository root, checked regular above
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("verify: %w", err)
	}
	return body, nil
}

// gitignoreMerged is `adopt.gitignore = merged`: the instance's ignore file
// must carry every anchored entry the template ships (amendment
// `the-ignore-file-lives-in-the-instance`; the repository-root .gitignore is
// the adopter's file and is not read). The path and the entry list come from
// internal/scaffold, the installer's own copy, so the rule cannot fall
// behind a template that grew a line. An entry counts only as a whole line
// exactly as the template writes it, and any negation line is a finding
// (amendment `r18-refuses-every-negation-line`). A tracker initialised
// before the file moved has none, and the detail names the route that
// writes it.
//
// The file is read only when os.Lstat finds a regular file there: a FIFO or
// a device behind a tracked symbolic link would block the read or never end
// it, and git (since 2.32) does not follow a symbolic link at an in-tree
// ignore file, so a link there protects nothing either way. Anything but a
// regular file is a finding on this key.
func gitignoreMerged(root string) (bool, string) {
	body, err := readRegular(filepath.Join(root, filepath.FromSlash(scaffold.IgnoreFile)), false)
	if errors.Is(err, errNotRegular) {
		return false, scaffold.IgnoreFile + " is not a regular file (a symbolic link or a special file); " +
			"remove it, and strk init --force writes it"
	}
	if err != nil {
		return false, "no readable " + scaffold.IgnoreFile + " (strk init --force writes it)"
	}
	// R18 compares each line raw, untrimmed, by the ruled design: an entry is
	// present only as a whole line exactly as the template writes it. For git
	// a leading space makes another pattern, which no longer ignores the file;
	// git itself still honours an entry followed by a trailing space or a
	// carriage return, which R18 reports as missing all the same. A negation
	// is read the other way, on the trimmed line, so that no spelling of one
	// slips past: init writes this file whole, a local edit does not survive
	// --force, and the template has no negation, so every line beginning with
	// `!` is one the file should not have. The file is tracked, so a negation
	// line is a contributor's text: the finding names it clipped to
	// negationShown runes and with its invisible runes escaped.
	present := map[string]bool{}
	var negations []string
	for line := range strings.SplitSeq(string(body), "\n") {
		present[line] = true
		if t := strings.TrimSpace(line); strings.HasPrefix(t, "!") {
			negations = append(negations, textrules.EscapeInvisible(textrules.Clip(t, negationShown)))
		}
	}
	var missing []string
	for _, want := range scaffold.GitignoreEntries() {
		if !present[want] {
			missing = append(missing, want)
		}
	}
	if len(missing) > 0 {
		return false, fmt.Sprintf("%s is missing %d of the template's anchored entries (%s)",
			scaffold.IgnoreFile, len(missing), clipList(missing))
	}
	if len(negations) > 0 {
		return false, fmt.Sprintf("%s carries %d negation line(s) (%s); "+
			"remove them, or strk init --force rewrites the file",
			scaffold.IgnoreFile, len(negations), clipList(negations))
	}
	return true, scaffold.IgnoreFile + " carries the template's anchored entries"
}

// instructionHostFiles maps each recorded host to the file it names first.
// `plugin_only` names no file — the instructions travel with a plugin, which
// is not repository evidence — and is absent by design.
var instructionHostFiles = map[string]string{
	"claude_md":   "CLAUDE.md",
	"agents_md":   "AGENTS.md",
	"claude_rule": ".claude/rules/selftracked.md",
}

// instructionHostAlternates are the further homes a host's file may live in.
// The harness reads a project's CLAUDE.md from the repository root or from
// .claude/, and the adoption skill's instructions stage offers both, so
// either home satisfies `claude_md`.
var instructionHostAlternates = map[string][]string{
	"claude_md": {".claude/CLAUDE.md"},
}

// instructionHost is `adopt.instruction_host`: a file the value names must
// exist and carry the selftracked section — a markdown heading whose text
// begins with the word (carriesSection). When the value names more than one
// home, the first that carries the section satisfies it, and a red finding
// names every home it looked at.
func instructionHost(root, value string) (bool, string) {
	rel, named := instructionHostFiles[value]
	if !named {
		return true, ""
	}
	homes := append([]string{rel}, instructionHostAlternates[value]...)
	found := make([]string, 0, len(homes))
	for _, home := range homes {
		body, err := readRegular(filepath.Join(root, filepath.FromSlash(home)), true)
		switch {
		case errors.Is(err, errNotRegular):
			found = append(found, home+" is not a regular file")
		case err != nil:
			found = append(found, home+" is missing or unreadable")
		case !carriesSection(body):
			found = append(found, home+" exists but carries no selftracked section (a heading such as `## selftracked`)")
		default:
			return true, home + " exists and carries the selftracked section"
		}
	}
	return false, strings.Join(found, ", and ")
}

// byteOrderMark is UTF-8's byte-order mark, which some editors write at a
// file's start.
const byteOrderMark = "\ufeff"

// sectionWord is the word the selftracked section's heading begins with.
const sectionWord = "selftracked"

// maxHeadingLevel is the deepest markdown ATX heading (`######`).
const maxHeadingLevel = 6

// carriesSection reports whether body holds the selftracked section: an ATX
// heading of any level whose text begins with the word selftracked — every
// form the adoption skill's instructions stage writes (`## selftracked`,
// `# selftracked`, `# selftracked: state changes only through verbs`). A
// mention of the word anywhere else, a `.selftracked/` path, or a heading
// inside a fenced code block is not the section. Setext headings are not
// read: the skill writes none.
//
// A UTF-8 byte-order mark at the file's start is read past, as a Markdown
// renderer reads past it, so a heading on the first line still counts
// (task #458).
func carriesSection(body []byte) bool {
	fenced := false
	for line := range strings.SplitSeq(strings.TrimPrefix(string(body), byteOrderMark), "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fenced = !fenced
			continue
		}
		if !fenced && headingBeginsWithWord(t) {
			return true
		}
	}
	return false
}

// headingBeginsWithWord reports whether one trimmed line is an ATX heading
// whose text begins with sectionWord as a whole word, in any letter case.
func headingBeginsWithWord(line string) bool {
	text, ok := atxHeadingText(line)
	if !ok {
		return false
	}
	if len(text) < len(sectionWord) || !strings.EqualFold(text[:len(sectionWord)], sectionWord) {
		return false
	}
	rest := text[len(sectionWord):]
	if rest == "" {
		return true // the word is the whole heading
	}
	next, _ := utf8.DecodeRuneInString(rest)
	return !isWordRune(next)
}

// atxHeadingText returns the text of one trimmed line when it is an ATX
// heading: one to six `#` and then a space, a tab or the end of the line.
// `#selftracked` is not a heading.
func atxHeadingText(line string) (string, bool) {
	text := strings.TrimLeft(line, "#")
	level := len(line) - len(text)
	if level == 0 || level > maxHeadingLevel {
		return "", false
	}
	if text == "" {
		return "", true
	}
	if text[0] != ' ' && text[0] != '\t' {
		return "", false
	}
	return strings.TrimSpace(text), true
}

// isWordRune reports whether r continues a word, so `selftracked-like` or
// `selftracked2` does not begin with the word selftracked.
func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-'
}

// sqlDenials are the two spellings of the raw-SQL deny entry R18 accepts,
// preferred form first: the path-scoped entry the adoption skill's settings
// stage writes (§9 stage 7, amendment `init-narrows-to-the-instance`), and
// the unscoped entry the pre-plugin scaffold's settings template carried,
// which a settings file written by that scaffold still holds.
var sqlDenials = []string{"Bash(sqlite3 *.selftracked/*)", "Bash(sqlite3:*)"}

// sqlDenied is `adopt.sql_denial = settings`: .claude/settings.json must
// parse and its permissions.deny array must hold one of the sqlite3
// denials. Either spelling satisfies; the finding names the preferred one.
func sqlDenied(root string) (bool, string) {
	settings, ok, detail := readSettings(root)
	if !ok {
		return false, detail
	}
	for _, want := range sqlDenials {
		if slices.Contains(settings.Permissions.Deny, want) {
			return true, settingsPath + " denies " + want
		}
	}
	return false, settingsPath + ` parses but its permissions.deny array holds neither ` +
		sqlDenials[0] + ` (preferred) nor ` + sqlDenials[1]
}

// sessionHook is `adopt.session_delivery = settings_hook`: the same file's
// hooks.SessionStart member must exist. What that member DOES is not this
// rule's subject — the key records which delivery was chosen, and changes
// no delivery.
func sessionHook(root string) (bool, string) {
	settings, ok, detail := readSettings(root)
	if !ok {
		return false, detail
	}
	if len(settings.Hooks.SessionStart) == 0 {
		return false, settingsPath + " parses but carries no hooks.SessionStart member"
	}
	return true, settingsPath + " carries a hooks.SessionStart member"
}

// claudeSettings is the narrow shape two R18 predicates read out of the
// harness settings file. Every other member is ignored: this rule asks two
// questions about a file it does not own, and a strict decode would turn an
// adopter's unrelated setting into a selftracked finding.
type claudeSettings struct {
	Permissions struct {
		Deny []string `json:"deny"`
	} `json:"permissions"`
	Hooks struct {
		//nolint:tagliatelle // the harness's own key spelling; this rule reads a file it does not own
		SessionStart []json.RawMessage `json:"SessionStart"`
	} `json:"hooks"`
}

// readSettings parses .claude/settings.json, reporting the finding text when
// it is missing, unreadable, not a regular file or unparseable.
func readSettings(root string) (claudeSettings, bool, string) {
	var out claudeSettings
	body, err := readRegular(filepath.Join(root, filepath.FromSlash(settingsPath)), true)
	if errors.Is(err, errNotRegular) {
		return out, false, settingsPath + " is not a regular file"
	}
	if err != nil {
		return out, false, settingsPath + " is missing or unreadable"
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return out, false, settingsPath + " does not parse as JSON"
	}
	return out, true, ""
}

// negationShown is how many runes of one negation line R18's finding names:
// the line is a contributor's text, and the finding stays bounded whatever
// the line holds.
const negationShown = 60

// clipList renders at most three names of a longer list, so a finding stays
// one terminal line whatever the template grows to.
func clipList(names []string) string {
	const show = 3
	if len(names) <= show {
		return strings.Join(names, ", ")
	}
	return strings.Join(names[:show], ", ") + ", …"
}

// r18 is §7's R18 outside the `--install` partition: a recorded
// per-repository `adopt.*` choice contradicted by the working tree, RED in
// full `verify`. The promotion is safe as a red because its premise is a row
// the repository itself wrote — `verify` never asserts that an installation
// SHOULD exist, only that a recorded claim is false — so a tracker that
// recorded no choice makes no claim and stays green.
//
// It reads the filesystem, which is the same reason R2, R3, R5, R11 and R13
// sit out of the fast set, so it is absent from `--fast` and no commit can
// newly fail on it.
func r18(ctx context.Context, db schema.Queryer, dir string) ([]rules.Violation, error) {
	adopt, err := readAdoptKeys(ctx, db)
	if err != nil {
		return nil, err
	}
	root := filepath.Dir(dir)
	var out []rules.Violation
	for _, key := range configdomain.AdoptKeys {
		value := adopt[key]
		if value == "" {
			continue // R19's subject, and R19 does not run outside --install
		}
		if v := installVerdict(root, key, value); v.Verdict == verdictContradicts {
			out = append(out, rules.Violation{Rule: ruleR18, Message: v.Key + ": " + v.Detail})
		}
	}
	return out, nil
}

// r11Gated is R11 with §7's one silencing clause applied: a RECORDED
// `adopt.hooks_mode = none` silences the rule in both partitions that run
// it, because the operator decided not to activate git hooks and said so.
// An unrecorded value — the empty seed — silences nothing.
func r11Gated(ctx context.Context, db schema.Queryer, dir string) ([]rules.Violation, error) {
	adopt, err := readAdoptKeys(ctx, db)
	if err != nil {
		return nil, err
	}
	if adopt[hooksModeKey] == hooksModeNone {
		return nil, nil
	}
	return r11(ctx, dir)
}

// readAdoptKeys reads the six `adopt.*` rows. A key with no row reads as the
// empty seed: a database whose `meta` is incomplete is R9's and §8.5's
// subject, and this partition reporting it as unrecorded is the honest
// answer rather than an infrastructure failure.
func readAdoptKeys(ctx context.Context, db schema.Queryer) (map[string]string, error) {
	out := make(map[string]string, len(configdomain.AdoptKeys))
	rows, err := db.QueryContext(ctx, `SELECT key, value FROM meta WHERE key LIKE 'adopt.%'`)
	if err != nil {
		return nil, fmt.Errorf("verify: read the adoption record: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, fmt.Errorf("verify: read the adoption record: %w", err)
		}
		out[key] = value
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("verify: read the adoption record: %w", err)
	}
	return out, nil
}
