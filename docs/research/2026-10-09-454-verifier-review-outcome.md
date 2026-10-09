# #454: verifier review of the repair matrix

Date: 2026-10-09. Task #454, epic `plugin-implementation`, story S5.
Object: `test/surface/repair_matrix_test.go` (test-design `TC-REG-54`,
revision 111) and the refusal texts the matrix found naming no repair.
No amendment: the specification fixes the codes and exits of these
refusals, not their text. The review was an independent verifier under
the main loop's adjudication, on the owner's word of 2026-10-09.

## 1. Answer

The first pass was NOT ACCEPTABLE on one major finding — the matrix
asserted no exit code, though the task asks each row to — and four
minor ones. All were addressed; the second pass was ACCEPTABLE.

## 2. What the matrix found

Walking every state to a green `verify` showed four refusals that named
no repair, each fixed in the message:

| State | Refusal before | Now |
|---|---|---|
| A database file that is no SQLite database | `corrupt`, "file is not a database" | names `strk load --force` (hint) when a dump exists, else removing the file and `strk init` |
| A tracked dump `load` refuses | the defect alone | adds the restore from git, `git checkout HEAD -- .selftracked/dump.sql`, except for a dump newer than the binary, whose repair is the upgrade it already names |
| No tracked dump beside a database | R1, "unreadable" | names `strk dump` |
| No `STATE.md` | R1, "unreadable" | names `strk state` |

No database beside a dump still gets "run strk init first": §6.1's
resolution clause keeps that message verbatim, and `init`'s `clone`
refusal then names `load`, so the walk ends green in two steps.

## 3. Findings

| Id | Finding | Disposition |
|---|---|---|
| V-1 | No exit code was asserted | Each row asserts the first command's code; every refusal met is held to exit 1 or 2 |
| V-2 | The newer-schema header and a divergence over an unloadable dump were missing | Added: the first asserts exit 2 naming the upgrade, the second walks from a write verb's refusal |
| V-3 | A walk could end green without the repair the state needs | Rows with no usable database beside a damaged dump must pass through the restore from git; overlapping phrases resolve to the longer one |
| V-4 | The restore clause was added to the newer-dump refusal too | Withdrawn there |
| V-5 | Naming a repair for a non-SQLite file widens the 2026-10-03 reading, which kept the general message for a file with content | Accepted as a deliberate widening: the file is the tracker's own `db.sqlite`, it holds no SQLite database, and the repair rebuilds it from the tracked dump |
| — | A committed write over an unloadable dump has no row of its own | Left: the uncommitted row walks the same refusals |

## 4. Gates

`make gates` exit 0 on the tree the second pass reviewed.
