# S8 — the form of the agent role in a journal record

Date: 2026-09-17. Epic `telemetry`, story S8. This document reopens one
fork left by `docs/research/2026-09-17-s8-correlation-options.md` §4
(cited below as "options"): how a record carries the `agent_type` a
PreToolUse hook supplies. The earlier recommendation was a named §14
exception that admits the role as charset-bounded text
(options `:450-470`, `:591-595`). This document weighs that option
against the alternatives. It proposes no amendment text. Repository
citations were read at HEAD `d9c7fa2`. Claude Code's contracts are
cited from `code.claude.com/docs/en/hooks` and
`code.claude.com/docs/en/sub-agents`, both read on 2026-09-17 and cited
by section, because those pages carry no stable line numbers.

---

## 1. What the value is

- **Where it comes from.** The hooks page, "Common input fields", says:
  > `agent_type` — Agent name (for example, `"Explore"` or
  > `"security-reviewer"`). Present when the session uses `--agent` or
  > the hook fires inside a subagent. For subagents, the subagent's type
  > takes precedence over the session's `--agent` value.
- **Its three families.** The same page's SubagentStart matcher row
  lists "`general-purpose`, `Explore`, `Plan`, custom agent names, or
  plugin-scoped names like `^my-plugin:reviewer$`".
- **The built-in set.** The sub-agents page names Explore, Plan and
  general-purpose. Under "other helper agents" it adds `claude`,
  `statusline-setup` and `claude-code-guide`. It also says:
  > Built-in subagents are registered by default in interactive
  > sessions.
- **Custom names.** The sub-agents page limits a custom `name` to
  "lowercase letters and hyphens". It adds:
  > Names can't contain `:`, which is reserved for plugin-scoped
  > identifiers.
- **Plugin names.** A plugin agent registers as
  `plugin-name:agent-name`, or as `plugin-name:subfolder:agent-name`.
- **What this implies.** A colon marks a plugin value. Letter case
  does not separate built-ins from custom names: `general-purpose`,
  `claude`, `statusline-setup` and `claude-code-guide` are lowercase
  built-ins, so only a closed list tells a built-in from a custom name.
- **The set is not stable.** The sub-agents page carries
  version-dependent notes on the built-ins: Explore's model changed in
  v2.1.198, and the rejection of `:` in names was fixed in v2.1.218.
  The "other helper agents" list is not the same as the matcher row's
  three names. The Claude Code changelog dates the field's arrival in hook
  events to its release of 2026-03-05, a documented fact that was not
  measured (`docs/research/2026-09-17-hook-corpus-evidence.md:237-240`).
  Any closed list of built-ins will therefore drift.
- **What the corpus shows.** The evidence records only where
  `agent_type` appears (`…hook-corpus-evidence.md:45`, `:49`, `:51`),
  never its values.

## 2. What the epic needs from it

- **The questions are about sequences.** The epic's central question is
  one of order within a session
  (`docs/research/2026-09-03-intended-use-signatures.md:713-716`).
- **No signature needs a role.** Across the signature catalogue
  (`…intended-use-signatures.md:836` onward), the "fields needed" column
  lists session, sequence, verb, flags and outcome, and never a role.
  S8's headline question, "which agent", is answered by `agent_id`
  (options `:372`). `agent_id` also separates interleaved subagents,
  which is what keeps a sequence signature honest.
- **What a role adds on top.** A role answers slice questions that no
  catalogue signature asks yet:
  - whether a read-only role such as Explore or Plan runs write verbs, a
    misuse slice of S-02;
  - whether work reaches the tracker through the main loop, built-in
    subagents or adopter-defined agents;
  - whether an agent the tracker ships itself is used.

  All three need built-in roles by name. None needs an adopter's custom
  agent by name: a stable, anonymous key per custom role is enough to
  count and group them.
- **The export has a design already.** The first design of the export
  tier was a record "shareable by default because every field is from a
  closed vocabulary", with "unknown verb tokens recorded as 'unknown',
  never the token" (`docs/research/2026-09-03-telemetry-two-tiers-and-rulings.md:11-14`).
  Story S4 keeps that plan: a "closed-vocabulary export with a redaction
  test" (`strk epic show telemetry`). §17 defers it
  (`docs/v0-spec.md:5177-5182`).

## 3. What the spec already says

- **§6.1** says every field is "bounded by the schema, never by the
  data" (`docs/v0-spec.md:2787`). The `caller` field is already a closed
  vocabulary, "hook · claude · tty · other" (`:2779`).
- **§14** says a record never carries "an environment variable's
  value". A value the caller typed is "recorded as typed, redacted only
  at export", and an export is "reviewed by hand"
  (`docs/v0-spec.md:4797-4802`).
- **`agent_type` fits neither clause cleanly.**
  - It is not caller-typed, because the hook injects it (options
    `:417-419`).
  - Under the argument carrier it is not an environment value either.
  - Recording it as free text therefore needs a new §14 clause.
- **`digest12` is not keyed.** It is an unkeyed truncated SHA-256,
  "not a secret-keeping construction"
  (`internal/telemetry/detect.go:118-124`). Anyone who holds a list of
  candidate names can reverse it.

## 4. Options

### (a) Plain text, charset- and length-bounded, under a named §14 exception

- **Analysis value.** Every question in §2 is answered directly and
  read at a glance.
- **Leak.** The record holds names the adopter chose. Those can name an
  unpublished repository, a client or a plugin. The file is local and untracked,
  but `telemetry tail` prints it, and the export (§17 and S4) ships the
  journal whole with a hand review. S4 would then need a mapping rule
  for this field.
- **Fit.** It needs a new §14 clause. It is the first injected free-text
  field, which departs from "bounded by the schema".
- **Cost.** A charset (`[A-Za-z0-9:-]`) and a length cap. Tests cover
  bad characters and oversized values.
- **Stability.** It has no dependence on the built-in set.

### (b) Digest only

- **Analysis value.**
  - Grouping and distinct counts work.
  - The built-in names are lost unless the analyst hashes the known
    list. `digest12("Explore")` is a public constant, so the hiding is
    nominal for built-ins.
  - An owner can map a custom name back by hashing their own agent
    list, which is a one-line step.
- **Leak.** A guessable name can be reversed from a candidate list
  (§3), so this protects only names nobody can guess. A salted digest
  would close that gap, but it needs a keyed construction that
  `detect.go` does not have, and the instance salt must never enter a
  record (`docs/v0-spec.md:4797`).
- **Fit.** It is the same rule as the three ids (options `:412-420`).
  §14 needs no change.
- **Cost.** It is the cheapest option: one call to the existing
  function.
- **Stability.** It has no dependence on the built-in set.

### (c) Hybrid: closed vocabulary for built-ins, a class and a digest for the rest

- **Rule.**
  - When the value is in a closed list, `role` holds that word. The
    list is the documented built-ins from §1, plus any agent the
    tracker ships itself.
  - Otherwise `role` holds `plugin` if the value contains `:`, else
    `custom`. A second key, for example `role_key`, holds
    `digest12(value)`.
  - A value outside the charset or over the cap records `role` =
    `invalid` with no key.
- **Analysis value.**
  - Every question in §2 is answered: built-ins by name, and custom and
    plugin roles by class plus a stable key.
  - Locally, the owner can still resolve their own names by hashing, as
    in (b).
- **Leak.** No adopter-chosen text reaches the record. The digest has
  the same guessability limit as (b), but the words beside it are
  schema constants, not data.
- **Fit.**
  - §14 needs no exception. The field is "bounded by the schema"
    (`:2787`), exactly as `caller` is (`:2779`).
  - It follows the export tier's "'unknown', never the token" pattern
    (two-tiers `:11`).
  - S4's export can keep `role` and drop `role_key` without any mapping
    logic.
- **Cost.**
  - One constant list and one classifier of about ten lines.
  - Table tests: each built-in, one custom name, one plugin name, a
    value with a nested subfolder, a lowercase look-alike, an invalid
    value, and an absent value.
  - The golden record gains two keys.
- **Stability.**
  - A built-in added by a future Claude Code version is recorded as
    `custom` plus a key. That is a visible degradation, never a leak.
  - Extending the list is a spec edit, the same way `caller` would
    change.
  - One ambiguity is not verified: whether a custom agent may reuse a
    built-in's name. If it may, it is recorded under the public word,
    which leaks nothing.

### (d) Text locally, redacted or mapped only at the §17 export

- This is (a) under §14's existing typed-value rule, with the mapping
  written into S4 later.
- **Analysis value.** The same as (a).
- **Leak.** The same as (a). It also has a gap: until S4 exists, the
  only export is "whole, reviewed by hand", and a role name is easy to
  miss in a hand review because it is not something anyone typed.
- **Fit.** It stretches "the caller typed" to cover an injected value,
  so it still needs a named clause. It postpones exactly the rule that
  (c) states now.
- **Cost.** Low now, and higher at S4, where the classifier of (c) gets
  written anyway.

### (e) Do not record the role

- **Analysis value.**
  - Main loop versus subagent is still known, because `agent_id` is
    absent in the main loop (hooks page, "Common input fields").
  - A session started with `--agent` and no subagent becomes
    indistinguishable from a plain one.
  - The questions in §2 are lost. They are slices, not catalogue
    signatures (§2).
- **Leak.** None.
- **Fit and cost.** No change to §14, and the least code.
- **Stability.** Not applicable.

### (f) Class only, with no key

- This is (c) without `role_key`.
- **Analysis value.** Custom roles cannot be told apart, so the
  question of which adopter-defined agent misuses a verb is lost.
- **Leak.** Minimal.
- **What it shows.** (c) degrades to (f) at export by dropping one key,
  so (f) is best treated as (c)'s export shape rather than as a
  separate choice.

## 5. Comparison

| Option | Analysis value | Leak risk | §14 / S4 fit | Cost | Verdict |
|---|---|---|---|---|---|
| (a) text + exception | full | adopter names in record and export | new exception; S4 must map | low | rejected: the leak buys no catalogue signature |
| (b) digest | grouping; built-ins only by hashing | guessable names reversible | fits | lowest | rejected: hides nothing for built-ins, costs readability |
| (c) hybrid | full for built-ins; class and key for the rest | none as text; key guessable | fits with no exception; S4 drops a key | low | **recommended** |
| (d) text, map at export | full | as (a), until S4 | stretched clause; rule postponed | low now, S4 later | rejected |
| (e) omit | main vs sub only | none | fits | none | fallback |
| (f) class only | built-ins; custom undifferentiated | minimal | fits | low | (c)'s export shape |

## 6. Recommendation

**(c), the hybrid.**

- **What it records.**
  - `role` is a closed-vocabulary word: the documented built-ins from
    §1, any agent the tracker ships, `custom`, `plugin` or `invalid`.
  - `role_key` holds `digest12` of the raw value, and only for
    `custom` and `plugin`.
  - Both keys are absent when the hook supplied no `agent_type`
    (options `:420-425`).
- **Why.**
  1. The epic's catalogue needs no role at all (§2). The role's value
     lies in slices that need built-in names and only anonymous keys
     for custom agents. (c) delivers exactly that, while (a) pays a
     leak for names no question needs.
  2. It keeps §6.1's "bounded by the schema" invariant, so §14 gains
     no exception. The amendment gets smaller, not larger.
  3. It is already in the shape S4's closed-vocabulary export wants.
     This follows the export tier's own "'unknown', never the token"
     precedent.
  4. Drift in the built-in set degrades visibly into `custom` and never
     into a leak.

This reverses the earlier recommendation (options `:463-469`). That
recommendation rested on "a digested role cannot answer the per-role
usage question", which is true of (b) but not of (c).

**Conditions that would flip it.**
- **To (a).** The owner rules that local analysis must read custom and
  plugin names as text, without the hashing step. Or S4's export is
  abandoned for good, which leaves only hand-reviewed whole exports.
- **To (e).** The owner rules that no role slice is wanted before S3's
  next analysis names one. §2 found no catalogue signature that needs
  the role.
- **To a keyed digest inside (c).** The guessability of `role_key`
  matters. That would be the case if the export were to keep the key,
  which would take a keyed construction and a §14 note on the salt.
- **To a smaller vocabulary.** Claude Code documents a machine-readable
  built-in marker, for example a source field. The list constant would
  then give way to that marker.
