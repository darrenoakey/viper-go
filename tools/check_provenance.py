#!/usr/bin/env python3
"""Check that provenance/files.tsv covers every published source file and matches the pinned upstream commits.

Without --upstream only the repository itself is checked. With it, DIR/<component> must be a git repository that holds
the commit in upstream/baseline.json; the SHA-256 of every recorded origin is then compared with that commit. Moving a
pin therefore fails until each changed upstream file has been reviewed, ported and recorded again.
"""
import argparse
import csv
import hashlib
import json
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SOURCE_DIRS = ("cmd", "deps", "rt", "server", "silicon", "silver")
FIELDS = ["path", "kind", "license", "component", "origin", "origin_sha256"]
LICENSES = {"MPL-2.0", "MS-PL", "Apache-2.0", "EPL-1.0", "EPL-2.0", "MIT", "MPL-2.0 AND EPL-1.0", "EPL-2.0 OR BSD-3-Clause",
            "(EPL-2.0 OR BSD-3-Clause) AND Apache-2.0"}
KINDS = {"translation", "fragment", "verbatim", "library", "own"}
MAIN = re.compile(r"([a-z]+/)?src/main/")


def read_rows(root):
    with open(root / "provenance/files.tsv", newline="") as stream:
        reader = csv.DictReader(stream, delimiter="\t")
        if reader.fieldnames != FIELDS:
            raise ValueError("provenance/files.tsv: unexpected columns")
        return list(reader)


def tracked(root):
    out = subprocess.run(["git", "-C", str(root), "ls-files", "-z"], check=True, capture_output=True, text=True).stdout
    return [path for path in out.split("\0") if path]


def check_repository(root, rows):
    problems = []
    listed = [row["path"] for row in rows]
    problems += [f"listed twice: {path}" for path in sorted({p for p in listed if listed.count(p) > 1})]
    files = tracked(root)
    sources = {path for path in files if path == "go.mod" or path.split("/")[0] in SOURCE_DIRS}
    problems += [f"no provenance: {path}" for path in sorted(sources - set(listed))]
    problems += [f"listed but not in the repository: {path}" for path in sorted(set(listed) - sources)]
    problems += [f"binary or archive: {path}" for path in files
                 if (root / path).is_file() and b"\0" in (root / path).read_bytes()]
    problems += [f"symbolic link: {path}" for path in files if (root / path).is_symlink()]
    for row in rows:
        if row["license"] not in LICENSES or row["kind"] not in KINDS:
            problems.append(f"unknown licence or kind: {row['path']}")
        if row["kind"] == "verbatim" and row["path"] in sources:
            if hashlib.sha256((root / row["path"]).read_bytes()).hexdigest() != row["origin_sha256"]:
                problems.append(f"differs from its upstream original: {row['path']}")
    return problems


def check_upstream(root, rows, upstream):
    problems = []
    components = json.loads((root / "upstream/baseline.json").read_text())["components"]
    unported = {tuple(line.split("\t")[:2]) for line in (root / "provenance/unported.tsv").read_text().splitlines()[1:]}
    recorded = {}
    for row in rows:
        if row["component"] in components:
            recorded.setdefault(row["component"], {})[row["origin"]] = row["origin_sha256"]
    for component, origins in sorted(recorded.items()):
        repo, commit = upstream / component, components[component]["commit"]
        listing = subprocess.run(["git", "-C", str(repo), "ls-tree", "-r", "-z", "--name-only", commit],
                                 check=True, capture_output=True, text=True).stdout.split("\0")
        for path in listing:
            if MAIN.match(path) and path not in origins and (component, path) not in unported:
                problems.append(f"{component}: neither ported nor listed as unported: {path}")
        for origin, expected in sorted(origins.items()):
            if origin not in listing:
                problems.append(f"{component}: not at the pinned commit: {origin}")
                continue
            blob = subprocess.run(["git", "-C", str(repo), "cat-file", "blob", f"{commit}:{origin}"],
                                  check=True, capture_output=True).stdout
            if hashlib.sha256(blob).hexdigest() != expected:
                problems.append(f"{component}: changed upstream since it was reviewed: {origin}")
    return problems


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--root", type=Path, default=ROOT)
    parser.add_argument("--upstream", type=Path, help="directory with one git repository per component")
    args = parser.parse_args(argv)
    rows = read_rows(args.root)
    problems = check_repository(args.root, rows)
    if args.upstream:
        problems += check_upstream(args.root, rows, args.upstream)
    for problem in problems:
        print(problem, file=sys.stderr)
    print(f"{len(rows)} files, {len(problems)} problems")
    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main())
