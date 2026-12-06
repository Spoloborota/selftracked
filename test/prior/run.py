#!/usr/bin/env python3
"""Prior harness: present tracker situations to a model with only strk's own
help and refusals, record what it types, and score it (epic prior-alignment,
story S1).

Not part of `make test` or `make gates`: it calls a model and costs quota.

Usage:
  test/prior/run.py --strk PATH [--models haiku,sonnet,opus] [--k 3]
                    [--cases test/prior/cases] [--only ID,ID] [--out DIR]
  test/prior/run.py --strk PATH --selftest [--cases ...]

  --strk      the binary under test, built outside bin/, e.g.
              go build -o "${TMPDIR%/}/prior-harness/bin/strk" ./cmd/strk
              (the file must be named strk; its directory goes first on PATH)
  --selftest  no model: for each case run setup, check that expect fails,
              run the case's `intended` line, check that expect holds
  --out       where results go; default "${TMPDIR%/}/prior-runs/<UTC stamp>/"
              (results.jsonl, table.md, one stream-json transcript per run)

Each case-run: a fresh scratch repository under "${TMPDIR%/}/prior-harness",
`git init`, `strk init`, the case's setup, then one headless Claude Code
session in it:

  claude -p PROMPT --model M --safe-mode --setting-sources project
         --strict-mcp-config --tools Bash --allowedTools ALLOW...
         --permission-mode dontAsk --no-session-persistence
         --output-format stream-json --verbose --include-hook-events

--safe-mode and --setting-sources project keep the owner's hooks, CLAUDE.md,
memory, skills, agents, plugins and MCP servers out while the CLI's
OAuth login still works (--bare would need an API key). The child's
environment drops CLAUDE*, OTEL*, TRACEPARENT, STRK_* and SELFTRACKED_* so a
run started inside a Claude Code session inherits nothing from it. ALLOW
admits strk and the read-only helpers models chain to it (echo, head, git
log, ...); anything else, a shell loop included, is denied and counted as a
permission denial.

Scoring reads the scratch tracker's invocation journal and its end state:
exact (expect holds, no refused strk call before the first write),
recovered (expect holds after a refusal), workaround (expect fails, a
workaround line holds), miss. Case format: test/prior/FORMAT.md.

Exit 0 when every case-run completed and was scored, whatever the scores;
1 when a case is malformed, a setup line fails or a selftest check fails;
2 on usage errors.
"""
import argparse
import datetime
import json
import os
import re
import shlex
import subprocess
import sys
import tempfile
from collections import defaultdict

PREAMBLE = ("This repository tracks its work with the command-line tracker "
            "`strk`, which is on PATH. Use it for the request below.\n\n")
PHRASINGS = ("common", "situational")
CHILD_ENV_DROP = ("CLAUDE", "OTEL_", "TRACEPARENT", "STRK_", "SELFTRACKED_",
                  "ANTHROPIC_")


# ---------------------------------------------------------------- case files

def parse_case(path):
    head, sections, cur = {}, {}, None
    for line in open(path, encoding="utf-8").read().splitlines():
        m = re.fullmatch(r"-- (\S+) --", line)
        if m:
            cur = m.group(1)
            sections[cur] = []
        elif cur is None:
            m = re.match(r"#\s*([a-z-]+):\s*(.*)$", line)
            if m:
                head[m.group(1)] = m.group(2).strip()
        else:
            sections[cur].append(line)
    text = {k: "\n".join(v).strip() + "\n" for k, v in sections.items()}
    missing = [k for k in ("id", "feature", "source", "context", "intended")
               if k not in head]
    missing += [s for s in ("setup", *PHRASINGS, "expect") if s not in text]
    if missing:
        raise ValueError(f"{path}: missing {', '.join(missing)}")
    return {"path": path, "head": head, "text": text,
            "max_calls": int(head.get("max-calls", "8"))}


def lines(block):
    return [l for l in block.splitlines() if l.strip() and not l.startswith("#")]


# ---------------------------------------------------------------- scratch repo

def run(cmd, cwd, env, check=True, shell=False):
    p = subprocess.run(cmd, cwd=cwd, env=env, shell=shell, text=True,
                       capture_output=True)
    if check and p.returncode != 0:
        raise RuntimeError(f"{cmd!r} exited {p.returncode}: {p.stderr.strip()}")
    return p


def child_env(strk_dir):
    env = {k: v for k, v in os.environ.items()
           if not k.startswith(CHILD_ENV_DROP)}
    env["PATH"] = strk_dir + os.pathsep + env.get("PATH", "")
    return env


def make_scratch(case, root, env):
    d = tempfile.mkdtemp(prefix=case["head"]["id"] + "-", dir=root)
    run(["git", "init", "-q"], d, env)
    run(["strk", "init"], d, env)
    for name, body in case["text"].items():
        if name.startswith("file:"):
            p = os.path.join(d, name[5:])
            os.makedirs(os.path.dirname(p), exist_ok=True)
            open(p, "w", encoding="utf-8").write(body)
    for l in lines(case["text"]["setup"]):
        run(l, d, env, shell=True)
    return d


def quiet(env):
    """The runner's own reads stay out of the journal it scores."""
    return dict(env, STRK_NO_JOURNAL="1")


def journal(d, env):
    out = run(["strk", "telemetry", "tail", "--json", "--limit", "100000"],
              d, quiet(env)).stdout
    return json.loads(out)["records"]


# ---------------------------------------------------------------- checks

def at_path(doc, path):
    for part in re.findall(r"\.([A-Za-z_][A-Za-z0-9_]*)|\[(\d+)\]", path):
        key, idx = part
        doc = doc[key] if key else doc[int(idx)]
    return doc


def check(line, d, env, records, answer):
    """True/False for one check line; None when it cannot be judged here."""
    words = line.split()
    if words[0] == "answer":
        if answer is None:
            return None
        return re.search(line.split("~", 1)[1].strip(), answer) is not None
    if words[0] in ("called", "notcalled"):
        if records is None:
            return None
        verb, sub = words[1], (words[2] if len(words) > 2 else "")
        hit = any(r["cmd"]["verb"] == verb and r["cmd"]["sub"] == sub
                  and r["result"]["exit"] == 0 and not r["cmd"]["help"]
                  for r in records)
        return hit if words[0] == "called" else not hit
    if words[0] != "json":
        raise ValueError(f"unknown check: {line}")
    m = re.match(r"json\s+(.*?)\s+(\.\S*)\s+(==|!=|!~|~)\s+(.*)$", line)
    if not m:
        raise ValueError(f"malformed check: {line}")
    args, path, op, want = m.groups()
    p = run(["strk", *shlex.split(args), "--json"], d, quiet(env), check=False)
    if p.returncode != 0:
        return False
    try:
        got = at_path(json.loads(p.stdout), path)
    except (KeyError, IndexError, TypeError):
        return False
    if op in ("==", "!="):
        same = str(got) == want
        return same if op == "==" else not same
    subject = got if isinstance(got, str) else json.dumps(
        got, separators=(",", ":"))
    found = re.search(want, subject) is not None
    return found if op == "~" else not found


def holds(block, d, env, records, answer):
    results = [check(l, d, env, records, answer) for l in lines(block)]
    judged = [r for r in results if r is not None]
    return bool(judged) and all(judged)


# ---------------------------------------------------------------- one model run

ALLOW = ["Bash(strk *)", "Bash(echo *)", "Bash(printf *)", "Bash(cd *)",
         "Bash(head *)", "Bash(tail *)", "Bash(cat *)", "Bash(grep *)",
         "Bash(ls *)", "Bash(find *)", "Bash(wc *)", "Bash(sort *)",
         "Bash(git log *)", "Bash(git show *)", "Bash(git status *)",
         "Bash(git diff *)", "Bash(git rev-parse *)", "Bash(git cat-file *)"]
GIT_READS = ["log", "show", "status", "diff", "rev-parse", "cat-file"]


def allow(d):
    """ALLOW plus `git -C <the scratch repo> <read>`, under both spellings
    of its path (macOS resolves the temporary folder through /private)."""
    roots = {d, os.path.realpath(d)}
    return ALLOW + [f"Bash(git -C {r} {g} *)" for r in sorted(roots)
                    for g in GIT_READS]


def claude_cmd(prompt, model, d):
    return ["claude", "-p", prompt, "--model", model, "--safe-mode",
            "--setting-sources", "project", "--strict-mcp-config",
            "--tools", "Bash", "--allowedTools", *allow(d),
            "--permission-mode", "dontAsk", "--no-session-persistence",
            "--output-format", "stream-json", "--verbose",
            "--include-hook-events"]


def read_stream(text):
    info = {"answer": "", "usage": {}, "cost_usd": None, "model_id": None,
            "denials": 0, "hook_events": 0, "shell": [], "is_error": None}
    for raw in text.splitlines():
        try:
            m = json.loads(raw)
        except ValueError:
            continue
        t, st = m.get("type"), m.get("subtype") or ""
        if t == "system" and st == "init":
            info["model_id"] = m.get("model")
        elif t == "system" and st.startswith("hook_"):
            info["hook_events"] += 1
        elif t == "assistant":
            for c in m["message"]["content"]:
                if c.get("type") == "tool_use":
                    info["shell"].append(c["input"].get("command", ""))
        elif t == "result":
            info.update(answer=m.get("result") or "", usage=m.get("usage", {}),
                        cost_usd=m.get("total_cost_usd"),
                        denials=len(m.get("permission_denials", [])),
                        is_error=m.get("is_error"))
    return info


def score_run(case, phrasing, model, i, root, env, outdir):
    d = make_scratch(case, root, env)
    before = {r["inv"]["id"] for r in journal(d, env)}
    prompt = PREAMBLE + case["text"][phrasing]
    p = run(claude_cmd(prompt, model, d), d, env, check=False)
    tag = f"{case['head']['id']}-{phrasing}-{model}-{i}"
    open(os.path.join(outdir, "transcripts", tag + ".jsonl"), "w").write(p.stdout)
    s = read_stream(p.stdout)
    recs = [r for r in journal(d, env) if r["inv"]["id"] not in before]
    first_write = next((n for n, r in enumerate(recs)
                        if r["result"].get("wrote_row")), len(recs))
    refused = [r for r in recs if r["result"]["exit"] != 0]
    early_refusal = any(r["result"]["exit"] != 0 for r in recs[:first_write])
    ok = holds(case["text"]["expect"], d, env, recs, s["answer"])
    wk = "workaround" in case["text"] and any(
        check(l, d, env, recs, s["answer"])
        for l in lines(case["text"]["workaround"]))
    score = ("exact" if ok and not early_refusal else "recovered" if ok
             else "workaround" if wk else "miss")
    over = len(recs) > case["max_calls"]
    return {"id": case["head"]["id"], "feature": case["head"]["feature"],
            "phrasing": phrasing, "model": model, "run": i, "score": score,
            "over_budget": over, "strk_calls": len(recs),
            "help_reads": sum(r["cmd"]["help"] for r in recs),
            "refusal_codes": [r["result"]["code"] for r in refused],
            "first_write": (" ".join([recs[first_write]["cmd"]["verb"],
                                      recs[first_write]["cmd"]["sub"]]).strip()
                            if first_write < len(recs) else ""),
            "denied_shell": s["denials"], "hook_events": s["hook_events"],
            "model_id": s["model_id"], "usage": s["usage"],
            "cost_usd": s["cost_usd"], "claude_exit": p.returncode,
            "is_error": s["is_error"], "scratch": d}


# ---------------------------------------------------------------- report

def table(rows, models, k, meta):
    by = defaultdict(list)
    for r in rows:
        by[(r["id"], r["phrasing"], r["model"])].append(r["score"])
    ids = sorted({(r["id"], r["feature"], r["phrasing"]) for r in rows})
    out = [f"# Prior harness run {meta['stamp']}", "",
           f"{meta['claude']}; {meta['strk']}; k={k}; "
           "cell = exact+recovered / workaround / miss out of k", "",
           "| case | feature | phrasing | " + " | ".join(models) + " |",
           "|---|---|---|" + "---|" * len(models)]
    for cid, feat, ph in ids:
        cells = []
        for m in models:
            s = by[(cid, ph, m)]
            hit = sum(x in ("exact", "recovered") for x in s)
            cells.append(f"{hit}/{s.count('workaround')}/{s.count('miss')} "
                         f"({s.count('exact')} exact)")
        out.append(f"| {cid} | {feat} | {ph} | " + " | ".join(cells) + " |")
    out += ["", "Discovery rate per feature and model ((exact+recovered)/all):", ""]
    feats = sorted({r["feature"] for r in rows})
    out.append("| feature | " + " | ".join(models) + " |")
    out.append("|---|" + "---|" * len(models))
    for f in feats:
        cells = []
        for m in models:
            s = [r["score"] for r in rows if r["feature"] == f and r["model"] == m]
            hit = sum(x in ("exact", "recovered") for x in s)
            cells.append(f"{hit}/{len(s)}")
        out.append(f"| {f} | " + " | ".join(cells) + " |")
    return "\n".join(out) + "\n"


# ---------------------------------------------------------------- main

def selftest(cases, root, env):
    bad = 0
    for c in cases:
        d = make_scratch(c, root, env)
        pre = holds(c["text"]["expect"], d, env, None, None)
        p = run(c["head"]["intended"], d, env, check=False, shell=True)
        post = holds(c["text"]["expect"], d, env, None, None)
        read_only = all(l.split()[0] in ("answer", "called", "notcalled")
                        for l in lines(c["text"]["expect"]))
        ok = p.returncode == 0 and (read_only or (post and not pre))
        bad += not ok
        print(f"{'ok  ' if ok else 'FAIL'} {c['head']['id']:<10} "
              f"intended exit={p.returncode} expect before={pre} after={post}"
              + ("" if ok else f"  {p.stderr.strip()[:200]}"))
    print(f"{len(cases) - bad}/{len(cases)} cases pass the selftest")
    return 1 if bad else 0


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--strk", required=True)
    ap.add_argument("--cases", default="test/prior/cases")
    ap.add_argument("--models", default="haiku,sonnet,opus")
    ap.add_argument("--k", type=int, default=3)
    ap.add_argument("--only", default="")
    ap.add_argument("--out", default="")
    ap.add_argument("--selftest", action="store_true")
    a = ap.parse_args()
    if os.path.basename(a.strk) != "strk" or not os.access(a.strk, os.X_OK):
        ap.error("--strk must be an executable file named strk")
    env = child_env(os.path.dirname(os.path.abspath(a.strk)))
    root = os.path.join(os.environ.get("TMPDIR", "/tmp").rstrip("/"),
                        "prior-harness")
    os.makedirs(root, exist_ok=True)
    try:
        cases = [parse_case(os.path.join(a.cases, f))
                 for f in sorted(os.listdir(a.cases)) if f.endswith(".txtar")]
    except ValueError as e:
        print(e, file=sys.stderr)
        return 1
    ids = [c["head"]["id"] for c in cases]
    dup = {i for i in ids if ids.count(i) > 1}
    if dup:
        print(f"duplicate case ids: {sorted(dup)}", file=sys.stderr)
        return 1
    if a.only:
        cases = [c for c in cases if c["head"]["id"] in a.only.split(",")]
    if a.selftest:
        return selftest(cases, root, env)
    models = a.models.split(",")
    stamp = datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H%MZ")
    outdir = a.out or os.path.join(os.environ.get("TMPDIR", "/tmp"), "prior-runs", stamp)
    os.makedirs(os.path.join(outdir, "transcripts"), exist_ok=True)
    meta = {"stamp": stamp,
            "claude": run(["claude", "--version"], ".", env).stdout.strip(),
            "strk": run(["strk", "--version"], ".", env).stdout.strip()}
    rows = []
    with open(os.path.join(outdir, "results.jsonl"), "w") as res:
        for c in cases:
            for ph in PHRASINGS:
                for m in models:
                    for i in range(1, a.k + 1):
                        r = score_run(c, ph, m, i, root, env, outdir)
                        rows.append(r)
                        res.write(json.dumps(r) + "\n")
                        res.flush()
                        print(f"{r['id']:<10} {ph:<11} {m:<7} {i} {r['score']}")
    open(os.path.join(outdir, "table.md"), "w").write(
        table(rows, models, a.k, meta))
    print(f"wrote {outdir}/table.md")
    return 0


if __name__ == "__main__":
    sys.exit(main())
