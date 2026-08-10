package load

import (
	"fmt"
	"strconv"

	"github.com/Spoloborota/selftracked/internal/configdomain"
)

// The closed schema-v1 `meta` key vocabulary (§5.1, §8.5 item 3 —
// amendment `load-validates-meta-against-a-closed-key-set`). The grammar
// whitelist constrains statement *shape*, never key *vocabulary*, so
// without this set the door admits any key a dump carries — including
// `active_verb`, which is transaction-internal, serializer-excluded, and
// once seated makes `epic close` refuse on a UNIQUE constraint for the
// row's lifetime with no verb able to remove it.
//
// The set is written out here rather than derived from the seeder: it is
// the vocabulary of a security boundary, and a boundary that follows a
// seed list moves whenever the seed list does.
// TestMetaDoorClosedSetMatchesTheSeed pins the two together instead. New
// keys arrive only with schema versions, which is what makes the set closed
// per version; schema v1 is the only version this door knows.
var metaKeysV1 = map[string]bool{
	"schema_version":      true,
	metaEventsBoundaryKey: true,
	"production_globs":    true,
	"idle_days":           true,
	"prime_cap":           true,
}

// metaEventsBoundaryKey is the second required row, named once.
const metaEventsBoundaryKey = "events_archived_through"

// metaKeyList is the closed set as one sorted, human-readable clause for
// the refusal message. It is compiled-in text, never dump-supplied.
const metaKeyList = "events_archived_through, idle_days, prime_cap, production_globs, schema_version"

// configValueDomains holds §6.2's value domain per configuration key —
// the same domain `config set` enforces, applied inbound (amendment
// `load-validates-the-configuration-values`). The predicates and their
// prose come from internal/configdomain, the one home both doors import:
// this door's refusal names `config set`'s domain, and a second copy of it
// here would make that sentence a claim instead of a fact (task #131). The
// two system keys need no entry: `schema_version` is checked against the
// header by requireMetaRows and `events_archived_through` is bound by the
// load battery's R9.
var configValueDomains = map[string]struct {
	check  func(string) bool
	domain string
}{
	"idle_days":        {configdomain.CanonicalPositiveInt, configdomain.CanonicalDecimal},
	"prime_cap":        {configdomain.CanonicalPositiveInt, configdomain.CanonicalDecimal},
	"production_globs": {configdomain.ParseableGlobs, configdomain.Globs},
}

// validateMeta is §8.5 step 4's parts (b) and (c): the closed key set and
// the configuration values. It reads the PARSED dump rather than the built
// database, so an untrusted key never reaches a table, and it is total over
// the dump's `meta` rows — a key it does not know is refused, never
// ignored.
//
// Both refusals echo the dump-supplied text BOUNDED (clip): this door is
// §8.5's stated security boundary, and a boundary that pastes an attacker's
// bytes into a diagnostic unbounded has made the report the payload.
func validateMeta(d *Dump) error {
	for _, ins := range d.Inserts {
		if ins.Table != "meta" {
			continue
		}
		key, ok := ins.Values[0].(string)
		if !ok || !metaKeysV1[key] {
			return fmt.Errorf("%w: meta key %s is outside the closed schema-v1 set (%s)",
				ErrRefused, quoteClipped(ins.Values[0]), metaKeyList)
		}
		if err := validateMetaValue(key, ins.Values[1]); err != nil {
			return err
		}
	}
	return nil
}

// validateMetaValue applies part (c) to one row. A non-text literal is
// outside every domain by construction — the column is TEXT — and is
// refused with the same message rather than skipped.
func validateMetaValue(key string, raw Literal) error {
	domain, isConfig := configValueDomains[key]
	if !isConfig {
		return nil
	}
	value, ok := raw.(string)
	if !ok || !domain.check(value) {
		return fmt.Errorf(
			"%w: meta %s value %s is outside the domain config set enforces (%s); "+
				"re-set the key canonically on the source instance and re-dump",
			ErrRefused, key, quoteClipped(raw), domain.domain)
	}
	return nil
}

// quoteClipped renders a dump-supplied literal for a refusal message:
// quoted, and clipped to the same bound the parser's own diagnostics use.
// EVERY branch clips, the non-string one included: the bound is the
// function's stated invariant, and a branch that opts out of it is a bound
// that holds only while `Literal`'s definition stays narrow.
func quoteClipped(raw Literal) string {
	switch v := raw.(type) {
	case nil:
		return "NULL"
	case string:
		return strconv.Quote(clip(v))
	default:
		return clip(fmt.Sprintf("%v", v))
	}
}
