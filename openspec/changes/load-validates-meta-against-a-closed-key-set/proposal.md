# Change: the load door does not filter unexpected meta keys, letting a phantom active_verb row brick epic close permanently

Status: **accepted** · ratified 2026-08-09 by the owner (task #100) · applied rev 3.52 spec-side (stabilization S6; code routed as a task) · raised 2026-07-27 by the phase-2 second-pass
divergence audit (epic `stabilization`, story S5; the second-pass audit
document under docs/research/ carries the finding and its adjudication)
· review tier FULL (plan §5, D-EP7) · owner ratification pending.

## Proposal (adjudicated second-pass finding)

Target: docs/v0-spec.md §8.5 item 3 (loading untrusted dumps), with a consequential note in §5.1's meta commentary and a reconciling qualification in docs/v0-entity-state-reference.md §6.4 field 7 and the §6.4.1 row "active_verb present" x "epic close begins". Delta: §8.5 currently specifies meta validation as two required-row existence checks only, so the loader lawfully admits any further key a dump carries; the spec should state whether the load door constrains meta to a closed set of known keys and, in particular, whether the transaction-internal key active_verb is refused on the way in. Today §5.1 reasons only about the outbound direction ("the serializer excludes the key so it can never reach a dump"), leaving the inbound direction of an untrusted dump unaddressed, with the result that a state the entity reference declares unreachable ("n/a — the key exists only inside a running close") is reachable through a spec-permitted path and makes epic close refuse with a UNIQUE-constraint error for the row's lifetime. Whichever way the amendment rules — filter at the door, make the close INSERT idempotent, or accept the state and document the dump/reload escape — the entity reference's lifetime clause and state-table cell must be amended in the same change so the oracle stops asserting unreachability.

## Evidence anchor

internal/load/build.go:149-170 — `requireMetaRows` runs two existence checks and no key filter; re-opened at those lines this run: line 151 `SELECT value FROM meta WHERE key = 'schema_version'`, line 162 `SELECT 1 FROM meta WHERE key = 'events_archived_through'`. Corroborating, also opened: internal/dump/serialize.go:46 `where: "key <> 'active_verb'"`; internal/verb/epics.go:365-366 `INSERT INTO meta (key, value) VALUES ('active_verb', 'epic-close')`, no upsert; docs/v0-spec.md:1157-1161 (§8.5 item 3) names only those two required rows and no closed key set.
