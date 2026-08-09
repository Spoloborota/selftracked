# Change: the load door validates the three configuration values, not only the key vocabulary

Target: `docs/v0-spec.md` §8.5 item 3 (the closed-key-set clause gains
its value half). Code change on acceptance rides task #129 (the same
`requireMetaRows` extension). Security-class per the critic protocol §8
(the load door is the stated security boundary).
Status: **accepted** · directed by the owner 2026-08-09 (task #136,
raised by the S6 critic round's security lens, finding SEC-3) · applied
rev 3.65 spec-side (stabilization, S6 follow-up; code rides #129).

## Why

Revision 3.52 closed the load door's `meta` key vocabulary and revision
3.55 gave `config set` a stated value domain (canonical decimal for the
two integer keys; parseable globs with emptiness as the sanctioned
opt-out). The S6 review's security lens observed the seam between the
two: the door filters key *names* only, so a crafted dump can plant an
out-of-domain *value* — `+5`, `007`, `-1`, non-numeric text — under a
legitimately-named key, and the "no verb could have written that"
tamper argument R10's reader relies on is silently void for values that
crossed the door. The owner ruled: validate the values.

## What changes

§8.5 item 3's closed-key-set clause gains the value half: `load` also
refuses a dump whose `production_globs`, `idle_days` or `prime_cap`
value falls outside the domain `config set` enforces (§6.2) — canonical
decimal positive integers for the two integer keys, parseable globs for
`production_globs` with the empty value admitted as the sanctioned
opt-out. The refusal is hard (exit 2), names the key and the domain,
and echoes any dump-supplied text bounded. The two system keys need no
new clause: `schema_version` is already checked against the header and
`events_archived_through` is bound by the load battery's R9.

## Consequences accepted

- A dump serialized from an instance whose value predates the §6.2
  canonical-decimal rule (an old binary's `config set` accepted `+5`)
  now refuses at the door; the refusal names the repair — re-set the
  key canonically on the source instance and re-dump. Fail-closed at a
  stated security boundary, the same trade the closed key set made.
- After both halves land in #129, a value R10 reads from a loaded
  database is once again one no verb could have refused to write.
