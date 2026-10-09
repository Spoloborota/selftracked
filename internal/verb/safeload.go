package verb

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
)

// safeLoadRef answers §8.4's safe-load test (amendment
// `a-divergence-names-the-safe-load`): the first ref at which the tracked
// dump's path holds exactly regen, this database's own serialization — so
// the database holds nothing that exists nowhere else and `load --force`
// loses nothing. It is asked only once the tracker has diverged, and it is
// read-only: one `hash-object`, one `for-each-ref`, one `cat-file` batch.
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
	candidates := append([]string{"HEAD", "HEAD@{1}"}, refs...)
	path := prefix + instanceDir + "/" + dumpFile
	var query bytes.Buffer
	for _, c := range candidates {
		query.WriteString(c + ":" + path + "\n")
	}
	ids, ok := gitLines(ctx, query.Bytes(), "cat-file", "--batch-check=%(objectname)")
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
// run or a non-zero exit is not ok.
func gitLines(ctx context.Context, stdin []byte, args ...string) ([]string, bool) {
	cmd := exec.CommandContext(ctx, "git", args...) //nolint:gosec // fixed verbs; the refs are git's own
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
