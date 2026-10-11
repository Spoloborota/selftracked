#!/usr/bin/env python3
"""Citation-and-size step of `make gates` (docs/v0-spec.md §16, amendment
citations-and-proposal-sizes-are-gated, task #309).

Fails when a `path:line` citation in a living tracked document or in a Go
`//` comment does not resolve, or when a proposal not yet applied exceeds
the ceiling of the size class it declares (openspec/README.md).

Scope - the enumerated living set: docs/v0-*.md, docs/decisions/*.md, the
repository-root README.md, PROMPT.md, STATE.md, AGENTS.md and
CONTRIBUTING.md, .claude/**, openspec/README.md, docs/migration-guide.md,
every unapplied openspec/changes/*/proposal.md, and the // comments of
every tracked *.go file. docs/research/ and applied proposals are exempt
snapshots.

A proposal is applied on positive evidence alone, in this order:
  1. an "## Application addendum" section holding more than a reserved
     placeholder;
  2. its directory name, in backticks, in the specification's
     "## Revision history" section;
  3. its status (the "## Status" section, else the first line opening
     "Status:" to the end of its paragraph) containing the word "applied" and none of the phrases
     "not applied", "not yet applied", "to be applied", "be applied",
     "unapplied", "not been applied".
A proposal none of these classifies is checked, never exempted.

A citation is a repository-relative path - one holding a slash, or a file
name with an extension, or Makefile - followed by :N, :N-M or a
comma-separated list of these. It resolves when the path is a tracked file
present in the work tree and every cited line lies within it, no range
ending before it starts. A basename alone is not a path. A line citation
of the specification itself (docs/v0-spec.md:N) fails even when it
resolves (amendment living-files-cite-the-spec-by-section): every revision
moves its lines, so a living file cites a section or pins the commit,
docs/v0-spec.md@<sha>:N, which the token pattern does not match. An
unapplied proposal is outside that rule: its Before text is re-found at
HEAD before it is applied (openspec/README.md).

Not checked (printed on every run): whether a resolving citation still says
what the citing text claims; a citation the token pattern does not match
(a bare ":N" continuing an earlier path, a path holding spaces, a path
inside a URL or after "@"); comments in scripts, the Makefile, workflow
files and Go block comments; and whether a light proposal's applying commit
touches code.

Usage: check-citations.py [ROOT]   (default: the current directory)
"""
import os
import re
import subprocess
import sys

CEILINGS = {"light": 4096, "full": 16384}
SPEC = "docs/v0-spec.md"
NOT_CHECKED = (
    "check-citations: not checked - whether a resolving citation still says what "
    "its text claims; citations the token pattern does not match (a bare :N, a path "
    "with spaces, a path in a URL or after @); comments in scripts, the Makefile, "
    "workflow files and Go block comments; whether a light proposal's applying "
    "commit touches code"
)

TOKEN = re.compile(
    r"(?<![\w./@:-])"
    r"(\.?[A-Za-z0-9_][\w.-]*(?:/[\w.-]+)*)"
    r":(\d+(?:-\d+)?(?:,\s?\d+(?:-\d+)?)*)"
    r"(?![\w-])"
)
EXT = re.compile(r"\.[A-Za-z][A-Za-z0-9]*$")
NEGATIONS = ("not applied", "not yet applied", "to be applied", "be applied",
             "unapplied", "not been applied")
PLACEHOLDER = re.compile(r"^(?:\(?reserved\)?|\(?placeholder\)?|_?none yet_?|tbd|\(?to be filled[^)]*\)?)\.?$",
                         re.IGNORECASE)
CLASS = re.compile(r"size class[:\s]*\**\s*(light|full)\b", re.IGNORECASE)


def fail(msg):
    print("check-citations: FAIL " + msg)


def git(root, *args):
    return subprocess.run(["git", "-C", root, *args], capture_output=True, text=True)


def is_path(tok):
    return "/" in tok or EXT.search(tok) is not None or tok == "Makefile"


def section(text, heading):
    """Body of the '## heading' section, or None; the count of such headings."""
    lines = text.split("\n")
    starts = [i for i, l in enumerate(lines) if l.rstrip() == "## " + heading]
    if not starts:
        return None, 0
    body = []
    for l in lines[starts[0] + 1:]:
        if l.startswith("## "):
            break
        body.append(l)
    return "\n".join(body), len(starts)


def sections_starting(text, prefix):
    out, cur = [], None
    for l in text.split("\n"):
        if l.startswith("## "):
            if cur is not None:
                out.append("\n".join(cur))
            cur = [] if l.startswith("## " + prefix) else None
            continue
        if cur is not None:
            cur.append(l)
    if cur is not None:
        out.append("\n".join(cur))
    return out


def status_text(text):
    body, _ = section(text, "Status")
    if body is not None:
        return body
    lines = text.split("\n")
    for i, l in enumerate(lines):
        if l.lstrip().startswith("Status:"):
            out = []
            for m in lines[i:]:
                if not m.strip():
                    break
                out.append(m)
            return "\n".join(out)
    return ""


def applied(name, text, history):
    for body in sections_starting(text, "Application addendum"):
        content = [l.strip() for l in body.split("\n") if l.strip()]
        if any(not PLACEHOLDER.match(c) for c in content):
            return True
    if "`" + name + "`" in history:
        return True
    s = " ".join(status_text(text).lower().split())
    if re.search(r"\bapplied\b", s) and not any(n in s for n in NEGATIONS):
        return True
    return False


def go_comments(text):
    """(line number, comment text) for each // comment of a Go file."""
    out = []
    for n, line in enumerate(text.split("\n"), 1):
        s = line.lstrip()
        if s.startswith("//"):
            out.append((n, s[2:]))
            continue
        i = line.find("//")
        while i >= 0:
            code = line[:i]
            if code.count('"') - code.count('\\"') & 1 == 0 and "`" not in code:
                out.append((n, line[i + 2:]))
                break
            i = line.find("//", i + 1)
    return out


def check_citations(root, tracked, where, text, line_of=None, counts=None, spec_lines=False):
    bad = 0
    for m in TOKEN.finditer(text):
        path, spans = m.group(1), m.group(2)
        if not is_path(path):
            continue
        line = line_of if line_of is not None else text.count("\n", 0, m.start()) + 1
        cite = path + ":" + spans
        if path == SPEC and not spec_lines:
            fail(f"{where}:{line}: citation {cite} cites {SPEC} by line; "
                 f"cite a section (\u00a7N) or pin the commit ({SPEC}@<sha>:N)")
            bad += 1
            continue
        if path not in tracked or not os.path.isfile(os.path.join(root, path)):
            nested = "/" not in path and any(t.endswith("/" + path) for t in tracked)
            reason = "a basename alone is not a path" if nested else "not a tracked file in the work tree"
            fail(f"{where}:{line}: citation {cite} does not resolve ({reason})")
            bad += 1
            continue
        if path not in counts:
            with open(os.path.join(root, path), "rb") as f:
                counts[path] = f.read().count(b"\n") or 1
        total = counts[path]
        for span in re.split(r",\s?", spans):
            a, _, b = span.partition("-")
            lo, hi = int(a), int(b) if b else int(a)
            if lo < 1 or hi > total or hi < lo:
                fail(f"{where}:{line}: citation {cite} is out of range ({path} has {total} lines)")
                bad += 1
                break
    return bad


def main():
    root = sys.argv[1] if len(sys.argv) > 1 else "."
    if git(root, "rev-parse", "--is-inside-work-tree").stdout.strip() != "true":
        fail(f"{root} is not a git work tree")
        return 1
    tracked = set(git(root, "ls-files", "-z").stdout.split("\0")) - {""}
    try:
        spec = open(os.path.join(root, SPEC), encoding="utf-8").read()
    except OSError:
        fail(f"{SPEC} is unreadable")
        return 1
    history, n = section(spec, "Revision history")
    if n != 1:
        fail(f"{SPEC} carries the '## Revision history' heading {n} times, not once")
        return 1

    bad, counts = 0, {}
    living = []
    for p in sorted(tracked):
        if (re.fullmatch(r"docs/v0-[^/]*\.md", p) or re.fullmatch(r"docs/decisions/[^/]*\.md", p)
                or p in ("README.md", "PROMPT.md", "STATE.md", "AGENTS.md", "CONTRIBUTING.md",
                         "openspec/README.md", "docs/migration-guide.md")
                or p.startswith(".claude/")):
            living.append(p)
    checked_proposals = 0
    for p in sorted(tracked):
        m = re.fullmatch(r"openspec/changes/([^/]+)/proposal\.md", p)
        if not m or not os.path.isfile(os.path.join(root, p)):
            continue
        raw = open(os.path.join(root, p), "rb").read()
        text = raw.decode("utf-8", errors="replace")
        if applied(m.group(1), text, history):
            continue
        checked_proposals += 1
        living.append(p)
        classes = {c.lower() for c in CLASS.findall(text)}
        if len(classes) != 1:
            fail(f"{p}: declares " + ("no size class" if not classes else "both size classes"))
            bad += 1
            continue
        cls = classes.pop()
        if len(raw) > CEILINGS[cls]:
            fail(f"{p}: {len(raw)} bytes exceed the {cls} ceiling of {CEILINGS[cls]}")
            bad += 1
    for p in living:
        full = os.path.join(root, p)
        if not os.path.isfile(full):
            continue
        text = open(full, encoding="utf-8", errors="replace").read()
        bad += check_citations(root, tracked, p, text, counts=counts,
                               spec_lines=p.startswith("openspec/changes/"))
    go_files = 0
    for p in sorted(tracked):
        if not p.endswith(".go") or not os.path.isfile(os.path.join(root, p)):
            continue
        go_files += 1
        text = open(os.path.join(root, p), encoding="utf-8", errors="replace").read()
        for n, comment in go_comments(text):
            bad += check_citations(root, tracked, p, comment, line_of=n, counts=counts)
    print(NOT_CHECKED)
    if bad:
        print(f"check-citations: {bad} failure(s)")
        return 1
    print(f"check-citations: ok - {len(living)} living file(s) incl. {checked_proposals} "
          f"unapplied proposal(s), {go_files} Go file(s)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
