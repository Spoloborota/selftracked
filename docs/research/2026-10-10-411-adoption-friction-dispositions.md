# Adoption-friction findings: the disposition of each (#411)

Date: 2026-10-10. Object: the thirteen findings of
`docs/research/2026-10-02-adoption-friction-review.md`, "Findings". Task
#411 closes when each finding is named fixed or accepted in a dated
document (its note, the 2026-10-03 owner ruling). This is that document.
It records where each finding went; it re-judges none.

## Answer

Every finding has a disposition. Twelve are fixed by an applied
amendment. One, finding 13c, is accepted by an earlier owner ruling.
Findings 1 and 2 are fixed in the part their ruling chose, and each
leaves a queued remainder the owner placed on 2026-10-09: #494 rides the
next schema version, and #493 is deferred until the journal shows a
signal.

## Dispositions

| # | Finding (short) | Task | Disposition | Evidence |
|---|---|---|---|---|
| 1 | Concurrent writes conflict on the dump and STATE.md | #416, #494 | Fixed in part, as a stated limit: `init` states the single-writer thesis, and §17 names hash-style ids and a merge driver as deferred. The enforcement (one tracker branch, refused elsewhere) is #494, which rides the next schema version (owner 2026-10-09, #416 option B). | `7120c8d` (spec 3.200) |
| 2 | A pull or checkout blocks commits until a lossy choice | #414, #493 | Fixed in part: the recovery says what it reverts, and a divergence names the safe load. The loading hooks are #493, deferred until the journal shows recurring refusals (owner 2026-10-09, #414 option A). | `6a86c97` (spec 3.201), `d826c31` (spec 3.202) |
| 3 | A per-machine binary silently migrates every repository | #412, #413 | Fixed: the migration is honest and self-describing, and a schema bump is an explicit `strk migrate`. | `a8fef7c`, `df60e59` (spec 3.209) |
| 4 | The contract governs the whole session | #418 | Fixed: the working loop narrows to the tracker. | `97d61ed` (spec 3.207) |
| 5 | Tracker churn in every commit and PR diff | #417 | Fixed: the layout stage offers `linguist-generated=true eol=lf` for the tracked files. | `c60e06e` (spec 3.206) |
| 6 | Squash merges orphan cited commits (R5) | #415 | Fixed: R5 honours a correction row. | `409a8f9` (spec 3.199) |
| 7 | Release day: the exact-pin gate stops all Bash | #409 | Fixed in the direction the review named: the update order is stated ahead of time, and the refusal itself names the repair and the plugin-side alternative. | `README.md:127`; `plugin/README.md:37`; `plugin/scripts/version-gate.sh:52` |
| 8 | The raw-SQL deny blocks the adopter's own SQLite work | #424 | Fixed: the deny is path-scoped, offered at stage 6. | `docs/research/2026-10-09-457-424-verifier-review-outcome.md` |
| 9 | No allow rule for `strk` | #424 | Fixed: the adoption stages offer the allow choice. | same |
| 10 | Exit and permanence overstated | #419 | Fixed: `strk uninstall`, and the README states permanence before Quick start. | `134fd9b` (spec 3.186) |
| 11 | Code-execution paths listed nowhere together | #420, #421 | Fixed: one "What runs on your machine" section, and runnable criteria run only when approved here. | `d9aaae5`, `11f32e7` |
| 12 | The journal is undisclosed and keeps flag values | #422 | Fixed: the README discloses the journal and its opt-outs, and free-text flags are journalled as length and digest. | `README.md:89-99`; `1402963` (spec 3.198) |
| 13a | The post-commit `#NN` convention imposed on the team | #424 | Fixed: option A of group C, landed with the stage choices. | `docs/research/2026-10-09-457-424-verifier-review-outcome.md` |
| 13b | STATE.md defaults to the repository root | #423 | Fixed: STATE.md lives under `.selftracked/` by default. | `babe934` |
| 13c | The hook payload grows with the active epics | — | Accepted: an ACTIVE epic is the owner's deliberate choice, so the payload is not capped (owner ruling on #191). | `docs/v0-spec.md:1155-1160` (rev 3.116) |

## Not checked

- No finding was re-reproduced against the current binary. The
  dispositions rest on the applied amendments and their verifier
  outcome documents.
- Whether the remainders #493 and #494 are enough for team use is for
  their own tasks and for the plugin's live verifications (#257).
