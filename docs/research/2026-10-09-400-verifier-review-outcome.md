# #400: verifier review of the version-free wording

Date: 2026-10-09. Task #400, epic `schema-review`, story S3. Object:
`openspec/changes/schema-versions-are-not-enumerated/proposal.md` (spec
revision 3.208), R9's finding text in `internal/rules/rules.go`, and the
entity-state reference's revision 53. One independent verifier under the
main loop's adjudication, on the owner's word of 2026-10-09.

## 1. Answer

ACCEPTABLE, one minor finding, applied. The verifier confirmed the
behaviour the new words describe: R9 holds the boundary to "0" with no
version check, and the closed `meta` key set is chosen by `version >= 2`
(`internal/load/meta.go`, `metaKeysFor`), so versions 2 and 3 share the
eleven keys. It found no other stale enumeration: the remaining "v1 and
v2" texts (the golden corpus row `TC-MIG-12`, the v1 load steps, the
revision-3.132 changelog row) describe history and stay.

## 2. Findings

| Id | Finding | Disposition |
|---|---|---|
| M-1 | "from schema v2 on, eleven" promises the set to every later version, which the next key-adding bump would falsify | Applied: "in every version from v2 so far", in the specification and the reference |

## 3. Gates

`make gates` exit 0 after the fix; `go test -count=1 ./internal/rules/
./internal/verify/ ./internal/load/` exit 0 (the verifier's run).
