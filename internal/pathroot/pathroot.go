// Package pathroot holds the §5.2 bound on `path_dictionary.root` — the
// one predicate every door that writes the column and every consumer that
// resolves it share.
//
// It exists as a package, rather than as a helper beside `paths set`,
// because the amendment `path-roots-are-bounded-to-the-repository` was
// filed against exactly the drift a second copy produces: the column was
// documented as a "repo-relative root" while three writing doors applied
// three different amounts of validation and two consumers resolved it
// against two different bases. A leaf package with no dependencies of its
// own can be imported by the verbs and by the §7 rules alike, so the bound
// the doors enforce and the bound R2 reports are the same code.
//
// The bound is purely LEXICAL. Whether the directory exists is R2's
// question, and whether a lexically in-bound root points outside through a
// symlink is out of scope by ADR 0001 — §6.2 states that asymmetry rather
// than closing it.
package pathroot

import (
	"errors"
	"path/filepath"
	"strconv"
	"strings"
)

// The three shapes §5.2 refuses. They are sentinels so a caller can match
// the family without matching message text, and their texts are written to
// read as the tail of `ROOT "x" …`.
var (
	// ErrAbsolute is an absolute root: the column is repo-relative, and an
	// absolute value also escapes the repository by construction.
	ErrAbsolute = errors.New("is absolute; a path root is relative to the repository root")
	// ErrEscapes is a root that leaves the repository after cleaning.
	ErrEscapes = errors.New("escapes the repository; a path root is relative to the repository root")
	// ErrWholeRepo is the bare `.` (which the empty string also cleans to):
	// the whole-repository root would make the class's R3 check a duplicate
	// of R2 and let the root itself be filed as an artifact.
	ErrWholeRepo = errors.New("is the repository itself; a path root names a directory inside it")
	// ErrBackslash is a root carrying a backslash anywhere in it (amendment
	// `path-roots-refuse-backslash`, task #149). Portable-strict: `\` is a
	// separator on Windows and a legal name byte on unix, so one stored row
	// names one directory on one platform and a different one on another —
	// and the forward-slash normal form cannot tell the two readings apart.
	// A byte whose meaning flips with the platform cannot enter a portable
	// dictionary.
	ErrBackslash = errors.New(
		"contains a backslash; a path root is spelled with forward slashes on every platform")
)

// Clean is the stored form of a root: cleaned, forward-slash. Every door
// stores this form, so the dictionary never holds two spellings of one
// directory and the overlap warning can compare roots as strings.
func Clean(raw string) string {
	return filepath.ToSlash(filepath.Clean(raw))
}

// Check validates a root at a writing door and returns the form to store.
// A refused root yields the empty string and one of the three sentinels.
func Check(raw string) (string, error) {
	root := Clean(raw)
	if err := Bound(raw); err != nil {
		return "", err
	}

	return root, nil
}

// Bound reports which §5.2 shape a root violates, or nil when it is in
// bound. It cleans its argument first, so it answers the same question of a
// door's argument and of a row already in the dictionary — a legacy row can
// hold an uncleaned value, and R2 must judge what that value means, not how
// it is spelled.
func Bound(root string) error {
	// The backslash test reads the RAW argument, ahead of cleaning: on
	// Windows `Clean` turns a backslash into the separator and `ToSlash`
	// then erases it, so the cleaned form cannot answer the question this
	// shape asks. Testing the raw value is what makes the three doors refuse
	// the same root wherever they run.
	if strings.ContainsRune(root, '\\') {
		return ErrBackslash
	}
	clean := Clean(root)
	switch {
	case clean == "." || clean == "":
		return ErrWholeRepo
	// The explicit slash test covers the value a dump written on another
	// platform can carry: filepath.IsAbs answers for the running OS only.
	case filepath.IsAbs(clean) || strings.HasPrefix(clean, "/"):
		return ErrAbsolute
	case clean == ".." || strings.HasPrefix(clean, "../"):
		return ErrEscapes
	default:
		return nil
	}
}

// clipShow is the number of runes of a root that reach a refusal message.
// It matches the load parser's own diagnostic bound: a root can arrive from
// a dump or an import corpus, and a boundary that pastes its input into its
// own diagnostic unbounded has made the report the payload.
const clipShow = 30

// Quote renders a root for a refusal message: quoted, and clipped to
// clipShow runes. Clipping by rune, not by byte, so a multi-byte character
// at the boundary cannot be cut in half into invalid UTF-8.
func Quote(root string) string {
	runes := []rune(root)
	if len(runes) > clipShow {
		return strconv.Quote(string(runes[:clipShow])) + "…"
	}

	return strconv.Quote(root)
}
