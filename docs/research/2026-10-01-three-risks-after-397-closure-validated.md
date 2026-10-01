# Three risks named after the #397 round closed: validation

**Question.** The session that signed and closed the critic round over
the schema-version-3 implementation (commit `082d6bc`) named three
architectural risks outside its scope. On the owner's word of 2026-10-01,
three fresh-context researchers validated them, one per risk, each given
the risk as a claim to test and free to answer "deliberate", "already
guarded" or "drop". The key quotes and figures below were re-checked in
the main session against the cited source at `082d6bc`, and the third
risk's finding was reproduced by running the binary on a throwaway
tracker. The owner then ruled on each; the rulings are recorded here by
meaning.

## Risk 1: nothing refuses a raw invisible rune in a tracked file

**Verdict: real and small. No tracked file carries one today, and no
gate would refuse one.**

- **The measure.** Of the 820 tracked files that read as UTF-8 text, none
  holds a C0 control other than tab, line feed and carriage return, a
  bidirectional control, or a zero-width or format rune (a scan of
  `git ls-files` on 2026-10-01).
- **No gate looks.** The targets `make gates` runs (`Makefile:193`) and
  the CI job that runs them hold no step that reads tracked files for
  such runes.
- **A refusal would break nothing.** Tests that need such a rune build
  it at run time: the schema-fence fixture with `printf`
  (`scripts/check-schema-fence-fixture.sh:274-277`), the Go tests with
  escapes in source.
- **The class has occurred.** Row S-1 of round #397 was a raw
  bidirectional override in a tracked fixture, cured for that instance
  (`docs/research/2026-10-01-397-critic-round-outcome.md`, "Security-class
  rows"). While case 17 of the same fixture was being written, an editing
  tool decoded the six characters of an escape into the rune itself; a
  failing assertion showed it before the commit.
- **Cost of each cure.** A step in `make gates` is a new gate: section
  16 of the specification enumerates the gates, so it takes an amendment
  as the schema-fence gate did
  (`openspec/changes/the-schema-section-is-gated/proposal.md`), a red
  fixture, and a FULL round for the script (`.claude/critic-lenses.md`,
  section 0).

**Ruling (owner, 2026-10-01): no gate is added to `make gates`** and no
task is filed for one.

## Risk 2: task notes cite files by line number, and the lines move

**Verdict: real and small. Seven of twenty-three citations had moved;
they are corrected.**

- **The measure.** 54 tasks were non-terminal on 2026-10-01. Ten of
  their notes carried a `file:line` citation that names its file, 23
  citations in all, none past the end of its file. Read one by one with
  a tolerance of two lines, 16 held and 7 did not: two in #319, one in
  #335, two in #360, two in #392.
- **How fast.** Nine of the 23 were written on the day of the measure.
  The two in #392 were written earlier the same day and moved by about
  forty lines when two amendments to the specification landed.
- **What a wrong line costs.** The reader is the agent that picks the
  task up; where the note quotes the words beside the line, one search
  recovers the place.
- **Nothing checks a note's content.** The link gate reads relative
  links in tracked Markdown; the `verify` rules judge a note's runes
  (R17), not what it says.
- **Cost of each cure.** A script over the notes of open tasks is a new
  gate script with a fixture; a bounds check would have caught none of
  the seven, and a phrase check works only where a phrase is quoted. A
  convention sentence changes the existing `file:line` convention of
  `.claude/CLAUDE.md` and corrects no existing note. Correcting the
  seven is four note edits.

**Ruling (owner, 2026-10-01): the seven are re-anchored now, and no rule
is added.** Done the same day: the notes of #319, #335, #360 and #392
carry the current line and the quoted words or the symbol's name beside
it.

## Risk 3: two escaping helpers with different coverage

**Verdict: the premise was partly wrong, and the real gap is inside task
#399's scope. The merge is dropped.**

- **The two helpers.** `Escape` covers C0 controls and DEL
  (`internal/textrules/textrules.go:236-239`); `EscapeInvisible`
  (`internal/textrules/textrules.go:346`) also covers the format,
  bidirectional and other invisible runes.
- **The split is recorded.** The amendment that introduced the wider one
  says the narrower "is called from exactly one place" and that changing
  its form "would rewrite R17's messages"
  (`openspec/changes/text-mode-shows-the-rune-instead-of-obeying-it/proposal.md:382-384`).
  That place is R17's finding, through `Quote` (`internal/rules/r17.go:216`, `:247`),
  whose value is then quoted, so a bidirectional rune does not leave it
  raw.
- **The gap is findings that call no helper.** R3 interpolates an
  artifact's class, scope and relpath with a bare `%s`
  (`internal/verify/rules_fs.go:244-245`, `:253`). Reproduced: `link`
  admits a relpath carrying U+202E; with the file removed, `verify`
  prints `artifact research:a<U+202E>b.md does not resolve` with the
  bytes `e2 80 ae` raw. The researcher saw the same bytes in
  `verify --json`.
- **Bounded or protected elsewhere.** By the researcher's reading the
  other findings that interpolate a stored value without a helper print
  slugs and story ids, which the grammar bounds, and the R2 and R8
  findings quote theirs; R2's was seen escaped in a run.
- **Why a merge cures nothing.** No leaking finding calls either helper,
  so one helper in place of two changes none of them, and it would
  rewrite R17's message form, which a test asserts.

**Ruling (owner, 2026-10-01): the R3 sites join task #399's note**; no
separate task. #399 already holds the `parked:` text of `show` and the
path root of `paths ls`, with the messages `verify` composes in its
scope.

## Outcome

Risk 1: no gate added, nothing filed. Risk 2: seven citations corrected
in four notes. Risk 3: the merge dropped, #399's note extended.
