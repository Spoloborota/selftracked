package load_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/load"
)

// FuzzLoadDoorMeta fuzzes §8.5's door over `meta` — the closed key set of
// the dump's OWN schema version and the configuration value domains (step 4
// parts (b) and (c)) — which §16's mandate covers along with the rest of the
// boundary:
// the key vocabulary is the half the grammar whitelist deliberately does
// not constrain, so it gets its own generative pressure.
//
// The seed corpus is the design's seed family TC-LOAD-35 (meta key/value
// mutations), and it carries entries from the neighbouring families
// TC-LOAD-33 (DDL-block mutations, step 1's byte-equality) and TC-LOAD-34
// (grammar-shape mutations, step 2's whitelist) as well: the same input
// walks all three steps, so seeding them here costs nothing and gives the
// mutator a broader base. The families' full enumerations belong to the
// phase-4 fuzzing campaign (the design §12, rule P9); what is seeded here
// is a subset, not the family.
//
// The invariant is totality plus soundness in one direction that can be
// re-derived independently of the door's own code: a dump whose `meta`
// carries a key outside its own version's closed set MUST be refused, and an
// accepted dump's configuration integers MUST be canonical decimals.
func FuzzLoadDoorMeta(f *testing.F) {
	for _, seed := range metaDoorSeeds(string(seedDump(f))) {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		metaDoorInvariant(t, input)
	})
}

// TestLoadDoorMetaSeedCorpus is the pinned deterministic instance of the
// three seed families (the acceptance wiring of
// docs/v0-refactoring-testing-spec.md section 5: a fuzz case collapses to
// one pass/fail through a named scenario, while the generative run stays
// outside). One subtest per family, each named by its case id.
func TestLoadDoorMetaSeedCorpus(t *testing.T) {
	t.Parallel()

	valid := string(goodDump(t))
	for name, seeds := range map[string][]string{
		"TC-LOAD-35": metaSeedFamily(valid),
		"TC-LOAD-33": ddlSeedFamily(valid),
		"TC-LOAD-34": grammarSeedFamily(valid),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			for i, seed := range seeds {
				metaDoorInvariant(t, seed)
				if t.Failed() {
					t.Fatalf("seed %d failed the door's invariant", i)
				}
			}
		})
	}
}

// TestLoadDoorMetaSeedsRefuseThroughTheWholeDoor drives the crafted-meta
// seeds through parse AND build, so step 4's three parts are exercised
// where they actually live: the required rows and the header agreement in
// the built database, the key set and the values on the parsed dump.
func TestLoadDoorMetaSeedsRefuseThroughTheWholeDoor(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ name, key, value string }{
		{"a sixth key", "active_verb", "epic-close"},
		{"an unknown key", "some_new_key", "1"},
		{"a negative integer", "idle_days", "-1"},
		{"a signed integer", "prime_cap", "+7"},
		{"a leading-zero integer", "idle_days", "007"},
		{"an unparseable glob", "production_globs", "cmd/["},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			wantRefused(t, withMetaRow(goodDump(t), tc.key, tc.value), "dump refused")
		})
	}
}

// keyEventsBoundary is the second required `meta` row, named once.
const keyEventsBoundary = "events_archived_through"

// canonicalDecimal is the independent re-derivation of §6.2's integer
// spelling: a regexp here against a hand-written scanner in the door, so
// the invariant is not the implementation restated.
var canonicalDecimal = regexp.MustCompile(`^[1-9][0-9]*$`)

// metaDoorInvariant is the property both the fuzz target and the pinned
// seed corpus assert.
func metaDoorInvariant(t *testing.T, input string) {
	t.Helper()

	d, err := load.Parse([]byte(input))
	if err != nil {
		return // a refusal at step 1 or 2 is always a legal outcome
	}
	verdict := load.ValidateMeta(d)
	for _, ins := range d.Inserts {
		if ins.Table != "meta" {
			continue
		}
		key, isText := ins.Values[0].(string)
		if !isText || !metaKeysFor(d.Version)[key] {
			if verdict == nil {
				t.Fatalf("the door admitted the meta key %q", ins.Values[0])
			}

			return
		}
		value, _ := ins.Values[1].(string)
		if verdict == nil && (key == "idle_days" || key == "prime_cap") &&
			!canonicalDecimal.MatchString(value) {
			t.Fatalf("the door admitted %s = %q, outside the canonical decimal domain", key, value)
		}
		// A branch name never carries whitespace or "..": the two plainest
		// of git's ref-format rules, restated here rather than imported.
		if verdict == nil && key == "tracker_branch" &&
			(strings.ContainsAny(value, " \t\n") || strings.Contains(value, "..")) {
			t.Fatalf("the door admitted tracker_branch = %q, which git refuses as a branch name", value)
		}
		// The boundary's own hygiene: whatever the door says about
		// dump-supplied text, it says bounded.
		if verdict != nil {
			assertBounded(t, verdict.Error(), key, value)
		}
	}
}

// assertBounded fails when a refusal message pastes a long dump-supplied
// token back in whole, or grows without bound.
func assertBounded(t *testing.T, msg string, tokens ...string) {
	t.Helper()

	const long = 64
	for _, tok := range tokens {
		if len(tok) > long && strings.Contains(msg, tok) {
			t.Fatalf("the refusal echoed %d bytes of dump-supplied text unbounded", len(tok))
		}
	}
	const bound = 512
	if len(msg) > bound {
		t.Fatalf("refusal message is %d bytes, past the %d-byte bound", len(msg), bound)
	}
}

// metaDoorSeeds is the whole corpus this target seeds with.
func metaDoorSeeds(valid string) []string {
	seeds := metaSeedFamily(valid)
	seeds = append(seeds, ddlSeedFamily(valid)...)

	return append(seeds, grammarSeedFamily(valid)...)
}

// metaSeedFamily is TC-LOAD-35: meta key/value mutations — keys outside the
// dump's own closed set (the schema-v4 twelve for a current dump), duplicated
// and missing required keys, a header/row version disagreement, and
// out-of-domain and pre-canonical values for the configuration keys,
// `tracker_branch` among them, and for the six adoption keys' closed
// vocabularies.
func metaSeedFamily(valid string) []string {
	text := []byte(valid)
	mutations := [][2]string{
		{"active_verb", "epic-close"},
		{"salt", "0123456789abcdef"},
		{"", ""},
		{strings.Repeat("k", 4096), "x"},
		{"schema_version", "1"},
		{"idle_days", "-1"},
		{"idle_days", "0"},
		{"idle_days", "+5"},
		{"idle_days", "007"},
		{"idle_days", ""},
		{"idle_days", " 5 "},
		{"idle_days", "5\t"},
		{"idle_days", "9223372036854775808"},
		// Arabic-Indic digits, written as escapes so the source stays ASCII:
		// digits to a reader, outside the decimal domain to the door.
		{"idle_days", "\u0661\u0664"},
		{"prime_cap", "-0"},
		{"prime_cap", "1_0"},
		{"prime_cap", "twenty"},
		{"production_globs", "cmd/["},
		{"production_globs", ""},
		{"production_globs", "   "},
		{"production_globs", "internal/** cmd/**"},
		// The adoption keys: an unknown one in the namespace, a value
		// outside a closed vocabulary, a lawful value, and the empty seed
		// the door must admit because `init` writes it.
		{"adopt.nonesuch", "x"},
		{"adopt.gitignore", "sideloaded"},
		{"adopt.gitignore", "merged"},
		{"adopt.gitignore", ""},
		// Schema v4's branch key: names git refuses, a lawful one, and the
		// empty seed.
		{"tracker_branch", "two words"},
		{"tracker_branch", "a..b"},
		{"tracker_branch", "HEAD"},
		{"tracker_branch", "main"},
		{"tracker_branch", ""},
	}
	seeds := make([]string, 0, len(mutations)+5)
	seeds = append(seeds, valid)
	for _, kv := range mutations {
		seeds = append(seeds, string(withMetaRow(text, kv[0], kv[1])))
	}
	// A duplicated required key, a missing one, and a header the meta row
	// disagrees with — step 4 (a)'s neighbours, which the same input walks.
	seeds = append(seeds,
		valid+metaLinePrefix+"'schema_version', '1');\n",
		removeMetaLine(valid, "schema_version"),
		removeMetaLine(valid, keyEventsBoundary),
		string(withMetaRow(text, "schema_version", "3")),
	)

	return seeds
}

// ddlSeedFamily is TC-LOAD-33 in part: DDL-block mutations against step
// 1's byte-equality — a byte flip, whitespace inserted and removed, a
// truncated block.
func ddlSeedFamily(valid string) []string {
	head, body, found := strings.Cut(valid, "INSERT INTO ")
	if !found {
		return []string{valid}
	}
	flip := strings.Replace(head, "STRICT", "strict", 1)
	spaced := strings.Replace(head, "CREATE TABLE", "CREATE  TABLE", 1)
	squeezed := strings.Replace(head, "CREATE TABLE", "CREATETABLE", 1)

	return []string{
		flip + "INSERT INTO " + body,
		spaced + "INSERT INTO " + body,
		squeezed + "INSERT INTO " + body,
		head[:len(head)/2] + "INSERT INTO " + body,
		"INSERT INTO " + body,
	}
}

// grammarSeedFamily is TC-LOAD-34 in part: grammar-shape mutations against
// step 2's whitelist — a substituted statement verb, an expression token,
// an unknown table, a permuted column list.
func grammarSeedFamily(valid string) []string {
	return []string{
		valid + "UPDATE meta SET value = '2' WHERE key = 'idle_days';\n",
		valid + metaLinePrefix + "'idle_days', 1+1);\n",
		valid + metaLinePrefix + "'idle_days', hex('a'));\n",
		valid + "INSERT INTO secrets (key, value) VALUES ('a', 'b');\n",
		valid + "INSERT INTO meta (value, key) VALUES ('1', 'idle_days');\n",
		valid + "PRAGMA writable_schema = ON;\n",
		strings.Replace(valid, metaLinePrefix, "INSERT OR REPLACE INTO meta (key, value) VALUES (", 1),
	}
}

// removeMetaLine drops the `meta` row for key, producing the missing-row
// input step 4 (a) exists for.
func removeMetaLine(valid, key string) string {
	head := metaLinePrefix + sqlQuote(key) + ", "
	lines := strings.Split(valid, "\n")
	kept := lines[:0]
	for _, l := range lines {
		if !strings.HasPrefix(l, head) {
			kept = append(kept, l)
		}
	}

	return strings.Join(kept, "\n")
}

// metaKeysFor is the invariant's OWN statement of which set a dump's
// declared version is judged by, re-derived here rather than imported from
// the door: a property that asked the door which keys it admits would be
// asserting the door against itself.
func metaKeysFor(version int) map[string]bool {
	if version >= 4 {
		return load.MetaKeysV4
	}
	if version >= 2 {
		return load.MetaKeysV2
	}

	return load.MetaKeysV1
}
