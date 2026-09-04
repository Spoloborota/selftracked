// Package configdomain holds §6.2's value domains for the three
// configuration keys — `idle_days`, `prime_cap` and `production_globs` —
// as one predicate per domain, shared by every door that admits a value.
//
// It exists as a package for the reason pathroot does: the domains have two
// doors, `config set` (§6.2) and `load`'s §8.5 step 4 (c), and the load
// door's refusal names its bound as "the domain `config set` enforces".
// Two hand-written copies of that domain make the sentence a claim rather
// than a fact — and they had already diverged once, `config set` admitting
// `007` and `+5` that the load door then refused, which bricked a
// verb-written value on reload (amendment
// `config-validation-names-its-value-domain`, task #131).
//
// The predicates are purely lexical: whether a glob matches anything, or
// whether an integer is a sensible number of days, is not this package's
// question.
package configdomain

import (
	"path"
	"slices"
	"strconv"
	"strings"
)

// CanonicalDecimal and Globs name the two domains in a refusal message, so
// both doors describe the same domain in the same words.
const (
	// CanonicalDecimal is the `idle_days`/`prime_cap` domain in prose.
	CanonicalDecimal = "a canonical decimal positive integer — no sign, no leading zero"
	// Globs is the `production_globs` domain in prose.
	Globs = "whitespace-separated parseable globs, the empty value being the sanctioned opt-out"
)

// CanonicalPositiveInt reports whether v is §6.2's integer spelling: a bare
// decimal, no sign, no leading zero, at least 1, and representable as an
// int64. It is the domain BOTH doors hold the value to, so a value a
// database carries is one a verb could have written and R10's "no verb
// wrote this" tamper argument holds.
func CanonicalPositiveInt(v string) bool {
	if v == "" || v[0] < '1' || v[0] > '9' {
		return false
	}
	for i := range len(v) {
		if v[i] < '0' || v[i] > '9' {
			return false
		}
	}
	_, err := strconv.ParseInt(v, 10, 64)

	return err == nil
}

// FirstUnparseableGlob returns the first whitespace-separated element of v
// that `path.Match` refuses, and whether there was one. It is the reporting
// form of the glob domain: the door that has a message to write names the
// element that failed, and the door that only needs a verdict calls
// ParseableGlobs.
//
// An empty or whitespace-only value has no elements and is therefore
// parseable — §6.2's sanctioned opt-out, which disables the post-commit
// untraced-production warning.
func FirstUnparseableGlob(v string) (string, bool) {
	for g := range strings.FieldsSeq(v) {
		if _, err := path.Match(g, "probe"); err != nil {
			return g, true
		}
	}

	return "", false
}

// ParseableGlobs reports whether every element of v parses as a glob.
func ParseableGlobs(v string) bool {
	_, bad := FirstUnparseableGlob(v)

	return !bad
}

// AdoptKeys is §6.2's adoption-record key set — schema v2's second `meta`
// population — in the ONE order the specification fixes: the order
// `verify --install` prints its per-key report in and the order `config ls`
// prints the block in. It is a slice and not a map because the order is part
// of the contract; membership is asked through IsAdoptKey.
//
// The dot is a namespace separator, not decoration: adoption facts and
// tuning knobs have different writers, readers and domains, and a flat list
// would present them as one undifferentiated set.
var AdoptKeys = []string{
	"adopt.binary_channel",
	"adopt.gitignore",
	"adopt.instruction_host",
	"adopt.sql_denial",
	"adopt.session_delivery",
	"adopt.hooks_mode",
}

// adoptValues is each adoption key's CLOSED value vocabulary (§6.2). The
// empty string is deliberately absent from every one of them: `""` is the
// seed `init` writes to mean "no choice recorded", the one value the
// machinery writes and no verb can, and §7's R19 is its only reader.
var adoptValues = map[string][]string{
	"adopt.binary_channel":   {"go_install", "release_download", "plugin_carried", "path_incumbent"},
	"adopt.gitignore":        {"merged", "declined"},
	"adopt.instruction_host": {"claude_md", "agents_md", "claude_rule", "plugin_only"},
	"adopt.sql_denial":       {"settings", "declined"},
	"adopt.session_delivery": {"plugin", "settings_hook", "none"},
	"adopt.hooks_mode":       {"hooks_path", "chained", "none"},
}

// IsAdoptKey reports whether key is one of the six adoption-record keys.
func IsAdoptKey(key string) bool {
	_, ok := adoptValues[key]

	return ok
}

// AdoptVocabulary returns key's closed value vocabulary in its declared
// order, and whether key is an adoption key at all. The returned slice is a
// copy: a caller that sorted or truncated the package's own literal would
// change every other door's idea of the domain.
func AdoptVocabulary(key string) ([]string, bool) {
	vals, ok := adoptValues[key]
	if !ok {
		return nil, false
	}

	return append([]string(nil), vals...), true
}

// InAdoptVocabulary reports whether v is one of key's admitted values. The
// empty seed is NOT admitted here — every door that must additionally allow
// it says so in its own words, so no caller can mistake the seed for a
// recorded choice.
func InAdoptVocabulary(key, v string) bool {
	return slices.Contains(adoptValues[key], v)
}

// AdoptDomain renders key's vocabulary as the prose a refusal names, in the
// declared order. It is the adoption keys' analogue of CanonicalDecimal and
// Globs: one spelling of the domain, shared by `config set` and the load
// door, so the two cannot describe the same domain differently.
func AdoptDomain(key string) string {
	vals, ok := adoptValues[key]
	if !ok {
		return ""
	}

	return "one of " + strings.Join(vals, ", ")
}
