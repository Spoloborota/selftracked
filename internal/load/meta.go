package load

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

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
// per version.
//
// The set is keyed by the DUMP'S OWN declared version, not by the binary's:
// this door reads old dumps too (§8.6's hydration source), so a v1 dump
// carrying an `adopt.*` key is refused exactly as it was before schema v2
// existed, and a v1 refusal names the five keys v1 admits rather than the
// eleven v2 does.
var metaKeysV1 = map[string]bool{
	"schema_version":      true,
	metaEventsBoundaryKey: true,
	"production_globs":    true,
	"idle_days":           true,
	"prime_cap":           true,
}

// metaKeysV2 is the closed schema-v2 set: v1's five plus the six
// adoption-record keys §6.2 admits from this version on. It is built from
// configdomain.AdoptKeys rather than re-typed, so the door's vocabulary and
// `config set`'s cannot diverge — the divergence class task #131 records.
var metaKeysV2 = func() map[string]bool {
	m := make(map[string]bool, len(metaKeysV1)+len(configdomain.AdoptKeys))
	maps.Copy(m, metaKeysV1)
	for _, k := range configdomain.AdoptKeys {
		m[k] = true
	}
	return m
}()

// metaKeysV4 is the closed schema-v4 set: v2's eleven plus
// `tracker_branch` (amendment `schema-version-4`, task #494).
var metaKeysV4 = func() map[string]bool {
	m := maps.Clone(metaKeysV2)
	m[configdomain.TrackerBranchKey] = true
	return m
}()

// metaKeyListV4 is the refusal clause for the twelve-key v4 set, derived
// and sorted for metaKeyListV2's reason.
var metaKeyListV4 = func() string {
	keys := slices.Sorted(maps.Keys(metaKeysV4))
	return strings.Join(keys, ", ")
}()

// metaKeySetV4From is the first schema version whose closed set is v4's.
const metaKeySetV4From = 4

// metaEventsBoundaryKey is the second required row, named once.
const metaEventsBoundaryKey = "events_archived_through"

// metaKeyList is the closed v1 set as one sorted, human-readable clause for
// the refusal message. It is compiled-in text, never dump-supplied.
const metaKeyList = "events_archived_through, idle_days, prime_cap, production_globs, schema_version"

// metaKeyListV2 is the same clause for the eleven-key v2 set. It is DERIVED
// and sorted at init rather than written out, because a hand-sorted eleven
// -key literal is a literal that goes wrong silently: the message would name
// a set the door does not enforce.
var metaKeyListV2 = func() string {
	keys := slices.Sorted(maps.Keys(metaKeysV2))
	return strings.Join(keys, ", ")
}()

// metaKeySetV2From is the first schema version whose closed `meta` key set is
// the eleven-key v2 one. Named rather than inlined because it is a contract
// boundary: below it the door admits five keys, at and above it eleven.
const metaKeySetV2From = 2

// metaKeysFor resolves the closed key set and its refusal clause for the
// version a dump DECLARES. An unknown version cannot reach here: the parser
// refuses one before any data is read (§8.5 step 1).
func metaKeysFor(version int) (map[string]bool, string) {
	if version >= metaKeySetV4From {
		return metaKeysV4, metaKeyListV4
	}
	if version >= metaKeySetV2From {
		return metaKeysV2, metaKeyListV2
	}
	return metaKeysV1, metaKeyList
}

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
	// Present only in a v4 dump: the closed key set refuses it below v4
	// before this domain is consulted.
	configdomain.TrackerBranchKey: {configdomain.ValidBranchName, configdomain.BranchName},
}

// requireOwnMetaRows is §8.5 step 4's part (a) for a dump older than this
// binary, read from the parsed rows: both required rows are present and
// schema_version equals the header. requireMetaRows makes the same check on
// the built database, where the migration has already pinned that row.
func requireOwnMetaRows(d *Dump) error {
	var version Literal
	var hasVersion, hasBoundary bool
	for _, ins := range d.Inserts {
		if ins.Table != metaTable {
			continue
		}
		switch ins.Values[0] {
		case metaSchemaVersionKey:
			version, hasVersion = ins.Values[1], true
		case metaEventsBoundaryKey:
			hasBoundary = true
		}
	}
	if !hasVersion {
		return fmt.Errorf("%w: meta lacks the schema_version row", ErrRefused)
	}
	if version != strconv.Itoa(d.Version) {
		return fmt.Errorf("%w: header schema_version=%d but meta row says %s",
			ErrRefused, d.Version, quoteClipped(version))
	}
	if !hasBoundary {
		return fmt.Errorf("%w: meta lacks the events_archived_through row", ErrRefused)
	}
	return nil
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
	allowed, clause := metaKeysFor(d.Version)
	for _, ins := range d.Inserts {
		if ins.Table != metaTable {
			continue
		}
		key, ok := ins.Values[0].(string)
		if !ok || !allowed[key] {
			return fmt.Errorf("%w: meta key %s is outside the closed schema-v%d set (%s)",
				ErrRefused, quoteClipped(ins.Values[0]), d.Version, clause)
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
	if configdomain.IsAdoptKey(key) {
		return validateAdoptValue(key, raw)
	}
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

// validateAdoptValue applies part (c) to one adoption-record row. The door
// admits the key's §6.2 closed vocabulary AND the empty seed — the one value
// `config set` cannot write — because `init` writes it and every dump taken
// before an adoption stage ran carries six of them. Excluding it here would
// make a freshly initialised tracker's own dump unloadable.
func validateAdoptValue(key string, raw Literal) error {
	value, ok := raw.(string)
	if !ok || (value != "" && !configdomain.InAdoptVocabulary(key, value)) {
		return fmt.Errorf(
			"%w: meta %s value %s is outside the closed vocabulary config set enforces (%s) "+
				"and is not the empty seed; re-set the key on the source instance and re-dump",
			ErrRefused, key, quoteClipped(raw), configdomain.AdoptDomain(key))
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
