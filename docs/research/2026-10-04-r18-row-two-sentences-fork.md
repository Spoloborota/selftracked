# R18's row: two sentences the text owes

Date: 2026-10-04 (clock date of the session). The closing critic round of
story S3 of `plugin-implementation` (task #445) read the R18 row of
`docs/v0-spec.md` against the binary and against git. Two of its sentences
say something other than what is measured or built. Neither can be
corrected by restoring a ratified sentence, so the round may not write the
correction itself; this document works both questions out and records why
each is carried to the tracker. Every `path:line` below reads the tree at
c372c69.

## Question 1 — what git does with an entry that is not written exactly

**The text.** The row says the instance's ignore file carries every entry
of the template "each as a whole line exactly as the template writes it
(git reads an ignore line as written, so an entry behind a leading space is
another pattern and counts as missing)" (`docs/v0-spec.md:3475`). The
applied proposal's After holds the same sentence
(`openspec/changes/r18-refuses-every-negation-line/proposal.md:44`).

**The measurement.** git 2.54.0, a fresh repository, four directories each
holding a file `db.sqlite` and a `.gitignore` of one line; `git check-ignore
-q <dir>/db.sqlite` exits 0 when git ignores the file:

| The ignore line | Exit | git ignores the file |
|---|---|---|
| `db.sqlite` | 0 | yes |
| a space, then `db.sqlite` | 1 | no |
| `db.sqlite`, then a space | 0 | yes |
| `db.sqlite`, then a carriage return | 0 | yes |

So "git reads an ignore line as written" holds for the leading space, the
one case the parenthesis names, and not as the general statement it is
written as: git drops a trailing space and a carriage return before the
line feed, and still ignores the file.

**What is already ruled.** The comparison is: "the template's entries are
compared without trimming"
(`openspec/changes/r18-refuses-every-negation-line/proposal.md:88-89`).
The binary follows it: an entry is present only as a whole raw line, and a
template entry followed by a space or a carriage return is reported as
missing (`TestR18ReadsAnEntryOnTheRawLine`,
`internal/verify/install_test.go:622`). The code comment was corrected in
the round and now says what git does in each case
(`internal/verify/install.go:232-236`).

**Options.**

- (a) Keep the comparison, correct the reason. The row says the entry is
  compared on the raw line because `init` writes the file whole, names the
  leading space as the spelling git no longer honours, and says that an
  entry followed by a trailing space or a carriage return is still honoured
  by git and is reported as missing all the same — an over-report, cured by
  `init --force`.
- (b) Compare as git reads: trim a trailing space and a carriage return
  before the comparison. This changes the ruled comparison.
- (c) Leave the sentence.

**What dissolves.** (b) is contradicted by the ruling quoted above, which
chose the untrimmed comparison with the over-report in view. (c) leaves a
general statement about git in the specification that a four-line
measurement refutes; a file saved with CRLF line endings is red under R18
while git ignores every file it names, and the row's reason tells the
reader the opposite. (a) remains. It is a new sentence: no ratified text
says which spellings git still honours.

## Question 2 — where the word `selftracked` ends

**The text.** The section is "a Markdown ATX heading (`#` to `######`)
whose text begins with the whole word `selftracked`, in any letter case"
(`docs/v0-spec.md:3475`). The row does not say which characters continue a
word.

**The code.** After the word, the next character must not be a word rune
(`internal/verify/install.go:357`), and a word rune is a letter, a digit,
an underscore or a hyphen: "isWordRune reports whether r continues a word,
so `selftracked-like` or `selftracked2` does not begin with the word
selftracked" (`internal/verify/install.go:378-382`). A heading
`# selftracked-state` is therefore not the section, where a reader who
takes a hyphen as a word boundary would expect it to be.

**What is not affected.** The three forms the adoption skill writes, which
the row lists — `## selftracked`, `# selftracked` and `# selftracked: state
changes only through verbs` — are recognised under either reading: a colon
and the end of the line are not word runes.

**Options.**

- (a) State the code's reading in the row: a letter, a digit, an underscore
  or a hyphen after the word continues it, so `# selftracked-state` and
  `# selftracked2` are not the section.
- (b) Change the code so that only letters and digits continue the word.
  `# selftracked-state` becomes the section; so does a heading about
  another thing whose name starts with the hyphenated word.
- (c) Leave the row silent.

**What dissolves.** (c) leaves two implementers free to build different
recognisers from one sentence. Between (a) and (b) the code's choice is
deliberate — its comment names `selftracked-like` as the case it excludes —
and R18 judges a claim the repository itself made, where taking a
neighbouring name for the section turns a real absence green; (b) widens
that fail-open corner to cure a spelling no stage of the skill writes. (a)
remains. It is a new sentence.

## Where both go

Both questions dissolve in favour of a new sentence of the specification,
and a new sentence is an amendment, ratified by the owner, not a correction
a review round applies. Both sit in the R18 row, where task #455 already
keeps a light amendment owed by an earlier ruling (the settings-file clause
on a symbolic link, `docs/research/2026-10-03-444-446-owner-rulings.md`).
The recommendation is one light amendment carrying the three sentences
together, after the closing round, so the row is edited once.

Not checked here: a git older than 2.54.0, and git on Windows, where
`core.autocrlf` changes what reaches the working tree.
