#!/usr/bin/env python3
"""Report how far the Viper repositories have moved past the reviewed baseline.

Reads upstream/baseline.json, provenance/files.tsv and provenance/ahead.tsv. Fetches the default branches into a temporary directory and
only reads git objects from them: nothing from upstream is checked out, built or run. Nothing in this repository is
changed. The only file kept between runs is the optional --state file, which records candidates already reported.

A candidate is one of
  graph       the newest ViperServer commit with the Silicon, Carbon and Silver commits its submodules select;
  standalone  the newest default-branch commit of one component that this graph does not select.
Exit status: 0 the check completed (with or without drift), 1 it did not; the state file is then left as it was.
"""
import argparse
import csv
import json
import os
import re
import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SHA = re.compile(r"[0-9a-f]{40}")
MAIN = re.compile(r"([a-z]+/)?src/main/")
MAX_LISTED = 200


class WatchError(Exception):
    pass


def git(repo, *args):
    env = {"PATH": os.environ["PATH"], "HOME": str(repo), "GIT_CONFIG_NOSYSTEM": "1", "GIT_TERMINAL_PROMPT": "0", "LC_ALL": "C"}
    try:
        run = subprocess.run(["git", "-C", str(repo), "-c", "core.hooksPath=/dev/null", *args],
                             env=env, capture_output=True, text=True, timeout=900)
    except subprocess.TimeoutExpired as error:
        raise WatchError(f"git {args[0]} timed out") from error
    if run.returncode != 0:
        raise WatchError(f"git {args[0]} failed: {run.stderr.strip()[-400:]}")
    return run.stdout


def load_baseline(path):
    baseline = json.loads(Path(path).read_text())
    if baseline.get("format") != 1:
        raise WatchError("unknown baseline format")
    for name, component in baseline["components"].items():
        if not SHA.fullmatch(component["commit"]):
            raise WatchError(f"{name}: the baseline commit is not a full SHA")
    return baseline


def fetch(baseline, work):
    repos, heads = {}, {}
    for name, component in baseline["components"].items():
        repo = work / name
        repo.mkdir()
        git(repo, "init", "--quiet", "--bare")
        git(repo, "fetch", "--quiet", "--no-tags", "--no-recurse-submodules", component["url"], "HEAD:refs/watch/head")
        repos[name] = repo
        heads[name] = git(repo, "rev-parse", "refs/watch/head^{commit}").strip()
    return repos, heads


def require_commit(repos, name, commit):
    try:
        git(repos[name], "cat-file", "-e", commit + "^{commit}")
    except WatchError as error:
        raise WatchError(f"{name}: commit {commit} is not on the fetched default branch") from error


def gitlink(repo, commit, path):
    fields = git(repo, "ls-tree", commit, "--", path).split()
    if len(fields) != 4 or fields[1] != "commit" or not SHA.fullmatch(fields[2]):
        raise WatchError(f"{commit}: {path} is not a submodule")
    return fields[2]


def resolve_graph(baseline, repos, root_commit):
    """Follow the submodules from ViperServer. Two different commits for one component are a conflict."""
    selected, conflicts = {"viperserver": root_commit}, []
    for parent, path, child in baseline["submodules"]:
        commit = gitlink(repos[parent], selected[parent], path)
        require_commit(repos, child, commit)
        if selected.setdefault(child, commit) != commit:
            conflicts.append(f"{parent} selects {child} {commit}, another component selects {selected[child]}")
    return selected, conflicts


def load_provenance(path):
    ported = {}
    with open(path, newline="") as stream:
        for row in csv.DictReader(stream, delimiter="\t"):
            ported.setdefault((row["component"], row["origin"]), []).append(row["path"])
    return ported


def load_ahead(path):
    with open(path, newline="") as stream:
        return {(row["component"], row["origin"]): row["commit"] for row in csv.DictReader(stream, delimiter="\t")}


def already_ported(repo, ahead, name, path, head):
    """Whether the file at head is the version that was ported ahead of the baseline."""
    if (name, path) not in ahead:
        return False
    commit = ahead[name, path]
    require_commit({name: repo}, name, commit)
    entries = [git(repo, "ls-tree", version, "--", path) for version in (commit, head)]
    return bool(entries[0]) and entries[0] == entries[1]


def compare(name, repo, base, head, ported, ahead):
    """Describe base..head for one component and name the Go files that its source changes touch."""
    result = {"component": name, "base": base, "head": head, "changed": base != head}
    if base == head:
        return result
    try:
        git(repo, "merge-base", "--is-ancestor", base, head)
        result["fast_forward"] = True
    except WatchError:
        result["fast_forward"] = False
    result["commits"] = int(git(repo, "rev-list", "--count", f"{base}..{head}"))
    fields = git(repo, "diff", "--no-ext-diff", "--no-renames", "--name-status", "-z", base, head).split("\0")
    changes = list(zip(fields[0::2], fields[1::2]))
    result["files"] = len(changes)
    result["tests_changed"] = sum(1 for _, path in changes if path.startswith("src/test/"))
    review = [{"status": status, "upstream": path, "go": ported.get((name, path), []),
               "ported": already_ported(repo, ahead, name, path, head)}
              for status, path in changes if MAIN.match(path) or (name, path) in ported]
    result["source_files"] = len(review)
    result["review"] = review[:MAX_LISTED]
    return result


def key(kind, commits):
    return kind + ":" + ",".join(f"{name}={commits[name]}" for name in sorted(commits))


def watch(baseline, ported, ahead, repos, heads):
    pins = {name: component["commit"] for name, component in baseline["components"].items()}
    for name, commit in pins.items():
        require_commit(repos, name, commit)
    base_graph, conflicts = resolve_graph(baseline, repos, pins["viperserver"])
    if conflicts or base_graph != pins:
        raise WatchError(f"the reviewed baseline is not one compatible graph: {conflicts or base_graph}")

    def candidate(kind, commits, conflicts=()):
        return {"key": key(kind, commits), "kind": kind, "compatible": not conflicts and kind == "graph",
                "conflicts": list(conflicts), "commits": commits,
                "changes": [compare(name, repos[name], pins[name], commit, ported, ahead) for name, commit in sorted(commits.items())]}

    candidates = []
    graph, conflicts = resolve_graph(baseline, repos, heads["viperserver"])
    if graph != pins:
        candidates.append(candidate("graph", graph, conflicts))
    for name in sorted(heads):
        if name != "viperserver" and heads[name] not in (graph[name], pins[name]):
            candidates.append(candidate("standalone", {name: heads[name]}))
    return {"format": 1, "baseline": pins, "heads": heads, "candidates": candidates}


def load_state(path):
    if path is None or not path.exists():
        return []
    state = json.loads(path.read_text())
    if state.get("format") != 1 or not isinstance(state.get("reported"), list):
        raise WatchError("the state file is damaged; remove it to report every candidate again")
    return state["reported"]


def printable(text):
    """Upstream chooses file names. Keep them inert in Markdown and in workflow logs."""
    return re.sub(r"[^A-Za-z0-9_./+@ -]", "?", text)


def markdown(report):
    lines = ["# Upstream watch", "", "| Component | Reviewed baseline | Default branch now |", "|---|---|---|"]
    for name, commit in sorted(report["baseline"].items()):
        lines.append(f"| {name} | `{commit}` | `{report['heads'][name]}` |")
    lines.append("")
    if not report["candidates"]:
        lines.append("No drift: every default branch is at the reviewed baseline.")
    for item in report["candidates"]:
        state = "new" if item["new"] else "already reported"
        if item["kind"] == "graph":
            title = "Compatible graph" if item["compatible"] else "Conflicting graph, not a candidate for porting"
        else:
            title = "Standalone, not selected by the current ViperServer graph"
        lines += [f"## {title} ({state})", ""]
        lines += [f"* Conflict: {printable(text)}" for text in item["conflicts"]]
        for change in item["changes"]:
            if not change["changed"]:
                lines.append(f"* {change['component']}: unchanged")
                continue
            history = "" if change["fast_forward"] else ", **not a descendant of the baseline**"
            lines.append(f"* {change['component']} `{change['base'][:12]}` to `{change['head'][:12]}`: {change['commits']} commits, "
                         f"{change['source_files']} source files, {change['tests_changed']} test files{history}")
            for file in change["review"]:
                target = ", ".join(file["go"]) or "no Go counterpart"
                done = ", already ported" if file["ported"] else ""
                lines.append(f"  * {file['status']} `{printable(file['upstream'])}` ({printable(target)}{done})")
            if change["source_files"] > len(change["review"]):
                lines.append(f"  * and {change['source_files'] - len(change['review'])} more, see the git history")
        lines.append("")
    lines += ["", "A candidate is work to review. This check changes nothing: it ports no files and does not move the baseline.", ""]
    return "\n".join(lines)


def write_atomically(path, text):
    path.parent.mkdir(parents=True, exist_ok=True)
    temporary = path.with_name(path.name + ".new")
    temporary.write_text(text)
    os.replace(temporary, path)


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--baseline", type=Path, default=ROOT / "upstream/baseline.json")
    parser.add_argument("--provenance", type=Path, default=ROOT / "provenance/files.tsv")
    parser.add_argument("--ahead", type=Path, default=ROOT / "provenance/ahead.tsv")
    parser.add_argument("--state", type=Path, help="JSON file with the candidates already reported")
    parser.add_argument("--json", type=Path, help="write the full report here")
    parser.add_argument("--markdown", type=Path, help="write the readable report here")
    args = parser.parse_args(argv)
    try:
        reported = load_state(args.state)
        baseline = load_baseline(args.baseline)
        with tempfile.TemporaryDirectory(prefix="viper-upstream-") as work:
            repos, heads = fetch(baseline, Path(work))
            report = watch(baseline, load_provenance(args.provenance), load_ahead(args.ahead), repos, heads)
        for item in report["candidates"]:
            item["new"] = item["key"] not in reported
        text = markdown(report)
        if args.json:
            write_atomically(args.json, json.dumps(report, indent=2) + "\n")
        if args.markdown:
            write_atomically(args.markdown, text)
        if args.state:
            merged = reported + [item["key"] for item in report["candidates"] if item["new"]]
            write_atomically(args.state, json.dumps({"format": 1, "reported": merged}, indent=2) + "\n")
    except (WatchError, OSError, ValueError, KeyError) as error:
        print(f"upstream watch failed, baseline and state unchanged: {error}", file=sys.stderr)
        return 1
    print(text)
    print(f"new candidates: {sum(item['new'] for item in report['candidates'])}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
