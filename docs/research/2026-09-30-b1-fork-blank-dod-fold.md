# B1 fork: "a blank `dod` receives the line alone" (T_2, `carriedDod`)

Date: 2026-09-30. Read-only research; no code, spec or proposal touched.

## Question
Does "blank" in design point 2 of `stories-link-their-artifacts` mean exactly empty, or the repository's trimmed-blank notion? Today `carriedDod` (`internal/load/steps_v2.go:128-150`) tests `dod == ""` at line 146, so a whitespace-only dod would become `"   --- inputs: …"`.

## Evidence
- Proposal wording: `openspec/changes/stories-link-their-artifacts/proposal.md:50-52` says "a blank `dod` receives the line alone; the halves keep the order … an empty half is omitted". The same sentence uses "blank" for dod and "empty" for a half, so the two words are not used as synonyms there. The proposal defines neither word, and the spec fold text (`docs/v0-spec.md:1822`) says only "one `inputs: … outputs: …` line".
- The repository's blank is a flag-door rule. `blankText` (`internal/verb/pipeline.go:520-526`) trims whitespace and then tests that every rune is invisible. Spec §6.1 (`docs/v0-spec.md:2829-2850`) states it "is a **flag-door** rule and stands nowhere else". `import` reaches it only at `criteria[]` text.
- Can a whitespace-only dod exist?
  - `edit --dod` refuses it. `editFields.validate` (`internal/verb/tasks_edit.go:139-150`) runs `validateText` and `refuseBlankOverwrite`.
  - `story add` never writes dod (per the brief; not re-checked in code).
  - `import`: `validateAll("story", …, s.Dod)` (`internal/verb/import_insert.go:332`, `:375-382`) is `validateText` only, which is UTF-8 and control characters. A JSON corpus `"dod": "  "` therefore passes, since a space is not a control character. The md-table reader trims every cell (`internal/verb/import_mdtable.go:365`), so that route yields only `""`.
  - `load --force` of a hand-edited dump: could write one (not probed).
- This tracker: `.selftracked/dump.sql` has 98 `INSERT INTO stories` lines. A python scan of the dod column found 50 empty dods and 0 whitespace-only ones. The scan's own output was empty for the whitespace case, and I read the file, not the db.
- Frozen corpus: `test/migration/testdata/v2/old.sql:351-353` has dod `''`, `'$ make gates'` and `'a plain definition of done'`, with no whitespace-only case. The unit test `internal/load/steps_v2_test.go:17-30` has no whitespace-only case either.
- §8.6 (`docs/v0-spec.md:3758-3800`): T_k is a pure-Go row transform. I read the section's first 40 lines and found no "rows are not cleaned" sentence. The determinism requirement holds for either option.

## Options
- (A) Keep `dod == ""`, reading "blank" as empty.
  - A whitespace-only dod `"  "` becomes `"  " + " --- " + line`, which is `"   --- inputs: …"`.
  - It preserves the source bytes and adds nothing, and the code and its tests already match.
  - It leaves a dod whose text is invisible followed by a separator, though `blankText` would have called the stored value blank.
- (B) Treat a whitespace-only dod as blank.
  - B-replace: use `strings.TrimSpace(dod) == ""` and return `line` alone. The original whitespace is discarded, so the row is altered, but only where it carried no text.
  - B-trim (trim the dod and append to it) is ruled out. It is a no-op for blank values and alters non-blank ones, so it does not follow from "receives the line alone".
  - `blankText` itself cannot be called from `internal/load`, which does not import `internal/verb`. B would need the plain `TrimSpace` test, or a copied invisible-set. The §6.1 invisible set (Cf, C1, variation selectors, fillers) is a flag-door rule and is not a migration-transform rule.
- (C) Other: amend the proposal text to say "empty" or "blank" precisely. Neither reading needs it, because the proposal does not contradict the code under A.

## Materiality
- The reachable population is at most a JSON-import or `load --force` dod of spaces. This tracker holds none (0 of 98), and neither fixture nor unit test covers it.
- Both A and B are deterministic pure transforms. A changes no input bytes; B changes bytes only for whitespace-only values.
- The single decision-relevant trade-off is byte fidelity (A) against a tidier dod for a value that cannot be created through any live write door (B). No option is contradicted by code, an ADR or an earlier ruling.

## Verdict
Does not cleanly DISSOLVE on a forced fact, because the word is ambiguous. It is near-IMMATERIAL:
- no whitespace-only dod exists in this tracker's dump;
- the only reachable door is JSON `import`, and `load --force` is the other possible source;
- §6.1 scopes the trimmed-blank rule to flag doors, so nothing obliges a migration to apply it.

Precedent favours A on two points: the general contract is a transform that never inspects row text, and §6.1 confines trimmed-blank to flag doors. If the owner wants B, the exact text is `if strings.TrimSpace(dod) == "" { return line, nil }`, plus one test row.

Recommendation: A, leaving the code unchanged. Optionally add a test row asserting the whitespace-only behaviour, so the reading is pinned by a test rather than by silence.

## Not verified
- Whether `story add` writes dod (taken from the brief).
- Whether `load --force` screens dod, and whether the JSON import path really accepts a spaces-only dod end to end (read, not run).
- Whether the whole of §8.6 (beyond its first 40 lines) has an explicit "rows are not cleaned" clause.
- My scan was a regex over `INSERT INTO stories` lines. A dod containing `''` escapes or a multi-line statement could evade it, although the dump is one line per row.

## Noticed, out of scope
- The same `!= ""` test applies to `consumes` and `produces` halves (`steps_v2.go:136,139`). A spaces-only half would yield `inputs:   `, the same class of edge.
