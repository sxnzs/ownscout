"""Replay Go change titles against the parent tree. No future source in the index."""

import argparse
from itertools import islice
import json
from pathlib import Path
import re
import subprocess
import tempfile


ROOT = Path(__file__).resolve().parents[1]
ENGINE = ROOT / "bin" / "ownscout"


def git(*args, cwd=ROOT):
    return subprocess.check_output(
        ["git", "-c", "core.hooksPath=/dev/null", *args], cwd=cwd, text=True
    ).splitlines()


def baseline(tree, title, files):
    # Rank by lines matching any literal title word (case insensitive).
    words = sorted(set(re.findall(r"\w{3,}", title.lower())) - {
        "the", "for", "and", "with", "from", "into", "that", "this", "not",
    })
    if not words:
        return []
    patterns = [arg for word in words for arg in ("-e", word)]
    run = subprocess.run(
        ["bgrep", "--no-config", "-i", "-F", "-c", "-H", *patterns, "--", *files],
        cwd=tree, stdout=subprocess.PIPE, text=True,
    )
    if run.returncode not in (0, 1):
        run.check_returncode()
    counts = {}
    for line in run.stdout.splitlines():
        file, count = line.rsplit(":", 1)
        if int(count):
            counts[file] = int(count)
    return sorted(counts, key=lambda f: (-counts[f], f))[:3]


def cases(tree, revision):
    for row in git("log", "--no-merges", "--format=%H %s", revision, "--", "*.go", cwd=tree):
        commit, _, title = row.partition(" ")
        parent = commit + "^"
        if len(git("rev-list", "-1", "--parents", commit, cwd=tree)[0].split()) != 2:
            continue
        files = [f for f in git("ls-tree", "-r", "--name-only", parent, cwd=tree)
                 if f.endswith(".go") and not f.endswith("_test.go")]
        changed = sorted(set(files).intersection(git("diff", "--name-only", parent, commit, cwd=tree)))
        if not changed or len(files) < 10:
            continue
        git("checkout", "-q", "--detach", parent, cwd=tree)
        run = subprocess.run(
            [ENGINE, "context", "--repo", tree, "--query", title, "--json",
             "--limit", "3", "--budget-bytes", "8192"],
            stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True,
        )
        if run.returncode == 1:
            ranked = []
        elif run.returncode:
            raise RuntimeError(f"{commit}: {run.stderr or run.stdout}")
        else:
            result = json.loads(run.stdout)
            if result["index"]["files"] != len(files) or result["index"].get("skipped"):
                raise RuntimeError(f"{commit}: index scope differed from baseline")
            ranked = [hit["path"] for hit in result["results"]]
        yield dict(commit=commit, title=title, candidates=len(files), changed=changed,
                   context=ranked, bgrep=baseline(tree, title, files))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, default=ROOT, help="local Git repository")
    parser.add_argument("--max-cases", type=int, help="take the newest N eligible changes")
    parser.add_argument("--revision", default="862b76fd600b4afda0a9a745eff64a2e2fe2179e")
    parser.add_argument("--details", action="store_true", help="print each case as JSONL")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="ownscout-history-") as tree:
        git("clone", "-q", "--no-checkout", "--no-local", str(args.source.resolve()), tree)
        revision = git("rev-parse", "--verify", "--end-of-options", args.revision + "^{commit}", cwd=tree)[0]
        rows = list(islice(cases(tree, revision), args.max_cases))
    if not rows:
        raise SystemExit("No eligible changes; use a checkout with full history")
    if args.details:
        for row in rows:
            print(json.dumps(row))
    summary = {"cases": len(rows)}
    for tool in ("bgrep", "context"):
        for k in (1, 3):
            summary[f"{tool}_hits_at_{k}"] = sum(
                bool(set(r["changed"]).intersection(r[tool][:k])) for r in rows
            )
    print(json.dumps(summary))
    if summary["context_hits_at_3"] / len(rows) < 0.60:
        raise SystemExit("Context hit rate below 60%")


if __name__ == "__main__":
    main()
