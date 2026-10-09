# #418: verifier review of the narrowed working loop

Date: 2026-10-09. Task #418, part 2, epic `plugin-implementation`,
story S6. Object: `openspec/changes/the-working-loop-narrows-to-the-tracker/proposal.md`
(spec revision 3.207), the working-loop skill's steps 3 and 6 and the
agent contract's "Where new work goes" and bookkeeping sentence. One
independent verifier under the main loop's adjudication, on the owner's
word of 2026-10-09.

## 1. Answer

ACCEPTABLE, three minor findings: two applied, one left with its reason
stated in the proposal. The verifier found the three edits are option C
and no more: an agent still never opens a story on its own initiative;
"a session that wrote nothing owes none" agrees with §8.3 and R1's
dirty-dump check, since such a session leaves the dump clean.

## 2. Findings

| Id | Finding | Disposition |
|---|---|---|
| V-1 | §8.3 and §11.2 still said every session ends with a bookkeeping commit | §8.3 applied (Edit 3 of the proposal); §11.2 left with V-2 |
| V-2 | The rule text the hook prints (`plugin/hooks/rule.txt`, quoted in §11.2) and the adoption skill's instruction snippets keep the unconditional sentence | Left: the rule text is pinned with §11.2's quote by `internal/scaffold/rule_section_test.go`, and its own clause ("so the dump refreshed by your last write reaches git") already ties the commit to a write; named as a residue for the owner |
| V-3 | Three lines ran past the files' wrap | Applied: re-wrapped |

The verifier also noted that in an active epic's dead zone the owner's
request authorizes a story, while unmatched work in general becomes a
`create`; the two do not conflict.

## 3. Gates

`make gates` exit 0 after the fixes.
