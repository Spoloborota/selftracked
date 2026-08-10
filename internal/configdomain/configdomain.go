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
