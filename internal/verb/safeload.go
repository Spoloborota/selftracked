package verb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// safeLoadRef answers §8.4's safe-load test (amendment
// `a-divergence-names-the-safe-load`): the first ref at which the tracked
// dump's path holds exactly regen, this database's own serialization — so
// the database holds nothing that exists nowhere else and `load --force`
// loses nothing. It is asked only once the tracker has diverged, and it is
// read-only: two `rev-parse`, one `hash-object`, one `for-each-ref`, one
// `cat-file` batch.
// Any git failure is "no ref", which leaves the operator's choice where
// §8.4 already puts it. `refs/stash` is never a candidate: a stash holds a
// working tree, not a decision to keep it.
func safeLoadRef(ctx context.Context, regen []byte) string {
	prefix, ok := gitLine(ctx, nil, "rev-parse", "--show-prefix")
	if !ok {
		return ""
	}
	blob, ok := gitLine(ctx, regen, "hash-object", "--stdin")
	if !ok || blob == "" {
		return ""
	}
	refs, ok := gitLines(ctx, nil, "for-each-ref", "--format=%(refname)", "refs/heads", "refs/remotes", "refs/tags")
	if !ok {
		return ""
	}
	candidates := []string{"HEAD"}
	// git ends the whole batch on a reflog entry that does not exist, as in a
	// repository with one commit, so HEAD@{1} is asked for only where it does.
	if _, ok := gitLine(ctx, nil, "rev-parse", "--verify", "--quiet", "HEAD@{1}"); ok {
		candidates = append(candidates, "HEAD@{1}")
	}
	candidates = append(candidates, refs...)
	path := prefix + instanceDir + "/" + dumpFile
	query := strings.Join(candidates, ":"+path+"\n") + ":" + path + "\n"
	ids, ok := gitLines(ctx, []byte(query), "cat-file", "--batch-check=%(objectname)")
	if !ok || len(ids) != len(candidates) {
		return ""
	}
	for i, id := range ids {
		if id == blob {
			return candidates[i]
		}
	}
	return ""
}

// asciiRef is a ref name whose JSON text is ASCII alone: a pre-commit hook
// installed from a template older than spec revision 3.223 cuts that text out
// of prime's document and prints it, and whoever pushed the ref chose its
// name.
type asciiRef string

// MarshalJSON writes every character outside ASCII as a \u escape, the same
// value to any JSON reader. `&`, `<` and `>` stand as themselves, as in
// cli.EmitJSON: an escaped one names no ref to the hook.
func (r asciiRef) MarshalJSON() ([]byte, error) {
	var text bytes.Buffer
	enc := json.NewEncoder(&text)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(string(r)); err != nil {
		return nil, fmt.Errorf("encode the ref: %w", err)
	}
	out := make([]byte, 0, text.Len())
	for _, c := range strings.TrimSuffix(text.String(), "\n") {
		if c < utf8.RuneSelf {
			out = utf8.AppendRune(out, c)
			continue
		}
		for _, unit := range utf16.AppendRune(nil, c) {
			out = fmt.Appendf(out, `\u%04x`, unit)
		}
	}
	return out, nil
}

// gitLine runs git with stdin and returns its output's first line.
func gitLine(ctx context.Context, stdin []byte, args ...string) (string, bool) {
	lines, ok := gitLines(ctx, stdin, args...)
	if !ok {
		return "", false
	}
	if len(lines) == 0 {
		return "", true
	}
	return lines[0], true
}

// gitLines runs git with stdin and returns its output's lines; a failure to
// run or a non-zero exit is not ok. git may neither fetch nor prompt here: in
// a partial clone an object that is not local then counts as no match, and a
// read such as prime's never waits on a remote.
func gitLines(ctx context.Context, stdin []byte, args ...string) ([]string, bool) {
	cmd := exec.CommandContext(ctx, "git", args...) //nolint:gosec // fixed verbs; the refs are git's own
	cmd.Env = append(os.Environ(), "GIT_NO_LAZY_FETCH=1", "GIT_TERMINAL_PROMPT=0")
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	out, err := cmd.Output()
	if err != nil {
		return nil, false
	}
	text := strings.TrimRight(string(out), "\n")
	if text == "" {
		return nil, true
	}
	return strings.Split(text, "\n"), true
}
