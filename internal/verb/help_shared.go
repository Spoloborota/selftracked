package verb

// The positional names and glosses more than one sub's help page prints
// (§6.1, the help surface), each spelled once so the pages cannot drift apart
// and no gloss string is repeated across the catalog.
const (
	// argID and glossID are a positional that takes one task id.
	argID   = "<id>"
	glossID = "a task id: 14 or #14"

	// argRef is a positional that takes one reference, and refKinds lists
	// the four kinds a reference can name.
	argRef   = "<ref>"
	refKinds = "a task 14, an epic epic:SLUG, a story epic:SLUG/SID, " +
		"or an artifact class[@scope]:relpath"

	// glossRelFrom and glossRelTo are the two task positionals of rel add
	// and rel rm.
	glossRelFrom = "the task the relation starts from: 14 or #14"
	glossRelTo   = "the task the relation points at: 14 or #14"

	// argTarget and glossTarget are the link and unlink target positional.
	argTarget   = "<id|epic:SLUG|epic:SLUG/SID>"
	glossTarget = "the task (14 or #14), the epic (epic:SLUG) or the story (epic:SLUG/SID) the link belongs to"

	// argArtifact and glossArtifact are the artifact positional.
	argArtifact   = "<class[@scope]:relpath>"
	glossArtifact = "the artifact: a path-dictionary class, an optional @scope, " +
		"then a path relative to that class's root"

	// exampleArtifact is the artifact reference the examples use.
	exampleArtifact = "research:2026-09-03-help-surface.md"

	// argSlug and glossSlug are the epic positional of the epic, story,
	// worklog and criteria subs.
	argSlug   = "SLUG"
	glossSlug = "the epic's slug: my-epic, or epic:my-epic"

	// argSID and glossSID are the story positional that follows SLUG.
	argSID   = "SID"
	glossSID = "the story id inside that epic: S1, S2, ..."

	// argSeq and glossSeq are the criterion positional that follows SLUG.
	argSeq   = "SEQ"
	glossSeq = "the criterion's sequence number inside that epic: 1, 2, 3"

	// argClass and glossClass are the path-dictionary class positional of
	// paths set and paths move.
	argClass   = "CLASS[@SCOPE]"
	glossClass = "a path-dictionary class, optionally scoped: research or research@cli"
)
