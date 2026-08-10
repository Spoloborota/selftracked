package load

// ValidateMeta exposes §8.5 step 4's parts (b) and (c) to this package's
// external tests — the fuzz target over the door's `meta` vocabulary and
// value domains needs to reach the check without building a database per
// input. Production code keeps the check unexported: the door is the only
// caller.
var ValidateMeta = validateMeta

// MetaKeysV1 exposes the closed schema-v1 key set so a test can pin it
// against the keys `init` actually seeds.
var MetaKeysV1 = metaKeysV1
