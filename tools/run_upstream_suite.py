#!/usr/bin/env python3
"""Run unchanged upstream test programs through silicon.test (TestUpstreamSuite) and count the results.

The programs are the tracked files of the test directories at the commits in upstream/baseline.json. The checkouts must
be at those commits and unmodified, before and after the run. If the test process dies or a program exceeds the limit,
that program counts as "crashed" or "timeout" and a new process continues with the next one.

A result other than passed, cancelled or ignored is only accepted if --known lists that program with that status, and if
the reported problems contain the text given there. A program listed as a timeout gets a shorter limit.

SUITES are all SiliconTests* classes of Silicon. Its other test classes (counterexamples, error messages, plugins and so
on) are not run. Differences from upstream's runner: a program that makes no progress for --limit seconds is stopped,
several processes share the programs, and a failure without any error counts as failed.
"""
import argparse
import collections
import concurrent.futures
import json
import re
import subprocess
import sys
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SILVER = ["all", "quantifiedpermissions", "quantifiedpredicates", "quantifiedcombinations", "wands", "termination",
          "refute", "examples"]
# Suite classes in Silicon's src/test/scala: directories in Silicon and in Silver, options, excluded programs.
SUITES = {
    "SiliconTests": (["consistency"], SILVER, "--timeout 600", []),
    "SiliconTestsMoreCompleteExhale": (["moreCompleteExhale", "issue387"], [], "--timeout 300 --exhaleMode=1", []),
    "SiliconTestsMoreJoins": ([], ["examples"], "--timeout 300 --moreJoins=2",
                              ["examples/vmcai2016/linked-list-predicates.vpr"]),
    "SiliconTestsOldAxiomatization": (["oldaxiomatization"], [], "--timeout 300 --useOldAxiomatization", []),
    "SiliconTestsConditionalizePermissions": (["conditionalizePermissions"], [],
                                              "--timeout 300 --conditionalizePermissions", []),
    "SiliconTestsGreedyQP": (["greedyQP"], [], "--timeout 600 --exhaleModeQP=0", []),
    "SiliconTestsMaskHeapMode": ([], ["all/basic", "all/functions", "all/inhale_exhale", "all/old", "all/permissions",
                                      "examples", "quantifiedpredicates/basic", "quantifiedcombinations", "wands/mwsf",
                                      "wands/examples"], "--timeout 300 --maskHeapMode", []),
    "SiliconTestsOldPermSemantics": ([], ["oldpermsemantics"], "--timeout 300 --respectFunctionPrePermAmounts", []),
    "SiliconTestsParallelBranches": ([], ["examples"], "--timeout 300 --parallelizeBranches", []),
    "SiliconTestsQuasihavoc": ([], ["quasihavoc"], "--timeout 300 --enableMoreCompleteExhale", []),
    "SiliconTestsSIFPlugin": ([], ["sif"], "--timeout 300 --plugin=viper.silver.plugin.sif.SIFPlugin", []),
    "SiliconTestsSimplifiedUnfold": ([], ["all/predicates"], "--timeout 300 --enableSimplifiedUnfolds", []),
    "SiliconTestsSmokeDetection": ([], ["smoke"], "--enableSmokeDetection", []),
}
ACCEPTED = ("passed", "cancelled", "ignored")
KNOWN_TIMEOUT_LIMIT = 120
STATUSES = ACCEPTED + ("failed", "crashed", "timeout", "unsupported")


def git(repo, *args):
    return subprocess.run(["git", "-C", str(repo), *args], check=True, capture_output=True, text=True).stdout


def check_checkout(repo, component):
    pin = json.loads((ROOT / "upstream/baseline.json").read_text())["components"][component]["commit"]
    if git(repo, "rev-parse", "HEAD").strip() != pin:
        sys.exit(f"{repo} is not at the pinned {component} commit {pin}")
    changes = git(repo, "status", "--porcelain", "--untracked-files=all", "--", "src/test/resources")
    if changes:
        sys.exit(f"{repo}: test programs are modified:\n{changes}")


def programs(suite, checkouts):
    silicon, silver, _, excluded = SUITES[suite]
    found = []
    for component, directories in (("silicon", silicon), ("silver", silver)):
        resources = checkouts[component] / "src/test/resources"
        for directory in directories:
            names = git(checkouts[component], "ls-files", "-z", "--", f"src/test/resources/{directory}").split("\0")
            names = sorted(n.removeprefix("src/test/resources/") for n in names if re.search(r"\.(sil|vpr)$", n))
            if not names:
                sys.exit(f"no test programs in {resources / directory}")
            found += [(name, resources / name) for name in names if name not in excluded]
    return found


def run_shard(number, tests, options, args, known):
    """Run tests in order, restarting the process after a program that ends it. Returns {name: event}."""
    results = {}
    attempt = 0
    while len(results) < len(tests):
        attempt += 1
        base = args.out / f"shard-{number}-{attempt}"
        report = base.with_suffix(".jsonl")
        listing = base.with_suffix(".list")
        listing.write_text("".join(f"{name}\t{path}\n" for name, path in tests if name not in results))
        report.write_text("")
        command = [str(args.binary), "-test.run=^TestUpstreamSuite$", "-test.count=1", "-test.timeout=0",
                   f"-viper.suite-list={listing}", f"-viper.suite-report={report}", f"-viper.suite-args={options}",
                   f"-viper.suite-resources={args.silver / 'src/test/resources'}",
                   f"-viper.z3-exe={args.z3}", f"-viper.prover={args.prover}"]
        with base.with_suffix(".log").open("w") as log:
            process = subprocess.Popen(command, cwd=args.out, stdout=log, stderr=subprocess.STDOUT)
            size, changed, timeout = -1, time.monotonic(), False
            while process.poll() is None:
                time.sleep(0.2)
                if report.stat().st_size != size:
                    size, changed = report.stat().st_size, time.monotonic()
                    started = report.read_text().rsplit('{"name":"', 1)[-1].split('"', 1)[0]
                    limit = args.limit
                    if known.get(started, ("",))[0] == "timeout":
                        limit = min(limit, KNOWN_TIMEOUT_LIMIT)
                elif time.monotonic() - changed > limit:
                    timeout = True
                    process.kill()
        running = None
        for line in report.read_text().splitlines():
            event = json.loads(line)
            running = None if "status" in event else event["name"]
            if "status" in event:
                results[event["name"]] = event
        if running is not None:
            tail = base.with_suffix(".log").read_text(errors="replace")
            start = max(tail.find("panic: "), tail.find("fatal error: "), 0)
            results[running] = {"name": running, "status": "timeout" if timeout else "crashed",
                                "problems": [tail[start:start + 6000]]}
        elif len(results) < len(tests):
            sys.exit(f"shard {number}: the test process ended with {process.returncode} between two programs, "
                     f"see {base.with_suffix('.log')}")
        elif timeout or process.returncode != 0:
            sys.exit(f"shard {number}: the test process {'hung' if timeout else f'ended with {process.returncode}'} "
                     f"after its last program, see {base.with_suffix('.log')}")
    return results


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--binary", type=lambda p: Path(p).resolve(), required=True, help="silicon.test")
    parser.add_argument("--z3", type=lambda p: Path(p).resolve(), required=True, help="stock z3 4.16.0 executable")
    parser.add_argument("--silver", type=lambda p: Path(p).resolve(), required=True, help="checkout at the pinned commit")
    parser.add_argument("--silicon", type=lambda p: Path(p).resolve(), required=True, help="checkout at the pinned commit")
    parser.add_argument("--out", type=lambda p: Path(p).resolve(), required=True, help="new directory for the results")
    parser.add_argument("--prover", choices=("Z3", "Z3-API"), default="Z3")
    parser.add_argument("--suite", choices=sorted(SUITES), default="SiliconTests")
    parser.add_argument("--part", default="1/1", help="K/N: run only every N-th program, beginning with the K-th")
    parser.add_argument("--processes", type=int, default=2)
    parser.add_argument("--limit", type=int, default=900, help="seconds without progress before a program is stopped")
    parser.add_argument("--known", type=Path, help="tab-separated file: suite, prover, program, status, text in the problems, reason")
    args = parser.parse_args()
    args.out.mkdir(parents=True)
    checkouts = {"silver": args.silver, "silicon": args.silicon}
    for component, repo in checkouts.items():
        check_checkout(repo, component)
    total = programs(args.suite, checkouts)
    part, parts = map(int, args.part.split("/"))
    tests = total[part - 1::parts]

    known = {}
    if args.known:
        for line in args.known.read_text().splitlines()[1:]:
            suite, prover, name, status, text, _ = line.split("\t")
            if (suite, prover) == (args.suite, args.prover):
                known[name] = (status, text)
    options = SUITES[args.suite][2]
    with concurrent.futures.ThreadPoolExecutor(args.processes) as pool:
        shards = pool.map(lambda i: run_shard(i, tests[i::args.processes], options, args, known), range(args.processes))
        results = {name: event for shard in shards for name, event in shard.items()}
    for component, repo in checkouts.items():
        check_checkout(repo, component)

    assert set(results) == {name for name, _ in tests}
    counts = collections.Counter(event["status"] for event in results.values())
    bad = []
    for name, _ in tests:
        event = results[name]
        if event["status"] not in ACCEPTED:
            status, text = known.get(name, ("", ""))
            accepted = status == event["status"] and text in "\n".join(event.get("problems", []))
            print(f"{event['status'].upper()}{' (known)' if accepted else ''} {name}")
            for problem in event.get("problems", [])[:4]:
                print("    " + problem[:1500].replace("\n", "\n    "))
            if not accepted:
                bad.append(name)
        elif name in known:
            print(f"listed as known, but {event['status']}: {name}")
            bad.append(name)
    summary = {"suite": args.suite, "prover": args.prover, "part": args.part, "suite_programs": len(total),
               "run": len(tests), **{status: counts[status] for status in STATUSES}}
    (args.out / "results.json").write_text(json.dumps({"summary": summary, "results": sorted(
        results.values(), key=lambda e: e["name"])}, indent=1) + "\n")
    print(json.dumps(summary))
    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main())
