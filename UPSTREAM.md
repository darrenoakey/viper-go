# Following upstream

`upstream/baseline.json` holds the reviewed baseline: one commit each of ViperServer, Silicon, Silver and Carbon that belong together. ViperServer selects Silicon and Carbon through its submodules, and both select the same Silver.

## The daily check

The `upstream-watch` workflow compares the baseline with the default branches every day and reports two kinds of candidate:

* **Compatible graph**: the newest ViperServer commit with the Silicon, Carbon and Silver commits it selects. This is what to port next. If its submodules disagree about a commit, the report calls it a conflict.
* **Standalone**: a newer commit of one component that ViperServer does not select yet. This is advance notice only.

For each changed Scala file the report names the Go files translated from it. It is in the run's summary and in its `upstream-report` artifact. Each candidate is marked new once.

If a fetch or check fails, the run fails and the baseline and the list of reported candidates stay as they were. The workflow has read access only, uses no secrets, and never checks out, builds or runs upstream code. It never opens or merges anything.

GitHub turns off scheduled workflows after 60 days without activity in a repository. If that happens, turn it on again under Actions.

Run it yourself with `python3 tools/upstream_watch.py`.

## Bringing a change in

Changing a commit in the baseline does not port anything. A change goes in like this:

1. Start a branch from `main` and take one compatible graph from the report.
2. Read the upstream diff of each listed file and make the same change in its Go files. Keep the fixes this port already has.
3. For each file, update the origin hash in `provenance/files.tsv`. Add new files there, or to `provenance/unported.tsv` with the reason. Update the resource files that are copied unchanged.
4. Change all commits in `upstream/baseline.json` together, and the table in the README.
5. Run the upstream tests that the port supports. Never edit an upstream test program to make it pass.
6. Record what you reviewed, ported and left out in `upstream/reviews/`.
7. Open a pull request. Someone has to read it, and all checks have to pass, before it is merged.

A large graph can go in as several pull requests. Until the last one, the baseline stays where it is. Each file that is already ported from a newer commit gets a row in `provenance/ahead.tsv` with that commit, and the daily report marks it as already ported. The pull request that moves the baseline removes those rows.

`tools/check_provenance.py --upstream` enforces part of this: it fails while any upstream source file at the new commits differs from its recorded hash or is missing from both lists.

Checks on pull requests run with read access and without secrets. Never add a `pull_request_target` workflow, and never run code from an upstream diff that nobody has read.

## Test coverage to add

`tools/run_upstream_suite.py` runs the test programs of all 13 `SiliconTests*` classes, unchanged from the pinned commits and with upstream's rules for matching errors. CI runs them with both Z3 routes. `upstream/suite-known.tsv` lists the programs on which Silicon in Scala fails as well, each with the expected problem. A failure that is not listed there fails CI, and so does a listed program that no longer fails.

Still to add: Silicon's and Silver's other test classes, for example counterexamples, error messages and plugins, and finally Gobra's regression suite once Gobra can use this port.
