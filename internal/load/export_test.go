package load

// ValidateMeta exposes §8.5 step 4's parts (b) and (c) to this package's
// external tests — the fuzz target over the door's `meta` vocabulary and
// value domains needs to reach the check without building a database per
// input. Production code keeps the check unexported: the door is the only
// caller.
var ValidateMeta = validateMeta

// MetaKeysV1 exposes the closed schema-v1 key set. It stays exported beside
// its v2 sibling because the door is keyed by the DUMP'S OWN version: a v1
// dump is still judged by the five, and a test that could only reach the
// current version's set could not say so.
var MetaKeysV1 = metaKeysV1

// MetaKeysV2 exposes the closed schema-v2 key set — v1's five plus the six
// `adopt.*` keys — which is the set a test that pins the door against what
// `init` seeds must now use.
var MetaKeysV2 = metaKeysV2

// MetaKeysV4 exposes the closed schema-v4 key set — v2's eleven plus
// `tracker_branch` — which is the set a test that pins the door against
// what `init` seeds must now use. Schema v3 kept v2's set.
var MetaKeysV4 = metaKeysV4
