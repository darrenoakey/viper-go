# viper-go

An independent Go port of ETH Zurich's Viper verification infrastructure, built so [Gobra](https://github.com/viperproject/gobra) can verify Go programs without a JVM.

Gobra is the verifier for Go programs from the Viper project. Today it runs on the JVM, because Gobra and the Viper components below it are written in Scala. This repository translates those Viper components to Go: the Silver language and the Silicon verifier, with ViperServer in progress.

> **Work in progress.** Gobra does not run on this port yet, and nobody has checked Gobra end to end against it. The port passes the test programs described below, but it has had no independent use. Do not rely on its verdicts. There are no releases.

This is not an ETH Zurich or Viper project release, and it is not affiliated with or endorsed by them. Viper and Gobra are the work of the [Programming Methodology Group](https://www.pm.inf.ethz.ch/) at ETH Zurich and their contributors. The official project is at [viper.ethz.ch](https://viper.ethz.ch). Please report problems with this port here, not to them.

## What works

| Part | State |
|---|---|
| Silver: parser, type checker, AST, plugins | Translated, builds |
| Silicon: symbolic execution verifier | Translated, builds, passes the tests below |
| ViperServer: HTTP and LSP server | Translated, **does not build**: it needs Carbon and the Alloy Analyzer, which have no Go version |
| Carbon: verifier based on [Boogie](https://github.com/boogie-org/boogie) | Not ported and not included |
| Gobra | Not included |

`cmd/silicon` and `cmd/cfgtest` contain no JVM code and load no JVM library.

### Tests

`tools/run_upstream_suite.py` runs the test programs of Silicon's 13 `SiliconTests*` classes, unchanged from the pinned commits, with upstream's options and its rules for matching errors. Every program goes through both of Silicon's Z3 routes with stock Z3 4.16.0: the `z3` program (`--prover Z3`) and the Z3 library (`--prover Z3-API`).

| Result | `Z3` | `Z3-API` |
|---|---|---|
| Passed | 1,386 | 1,273 |
| Cancelled: the result is as annotated, but the annotation names an open upstream issue | 62 | 54 |
| Ignored: excluded from Silicon's tests by an annotation | 53 | 53 |
| Failed | 0 | 120 |
| Stopped after two minutes | 0 | 1 |
| **Total** | **1,501** | **1,501** |

Some programs belong to several classes, so there are fewer than 1,501 different ones. These results were recorded on the previous graph. The test programs did not change in the roll-in to the reviewed baseline; CI runs the same suites against the updated pins.

* With `Z3`, every program matched upstream's own CI run for the previous Silicon baseline (`f6a8ac73`). No separate upstream debugger-output comparison is claimed for the new graph.
* With `Z3-API`, the 121 programs that fail or do not finish are listed in `upstream/suite-known.tsv`. Silicon in Scala, built from the previous graph, fails on them as well. 107 of them use `--maskHeapMode`, which Silicon does not support with the library. Upstream does not test this route.

These tests compare reported errors and their lines, not the text sent to Z3. Silicon's and Silver's other test classes, such as counterexamples, error messages and plugins, have not been run.

## Build and run

You need:

* Go 1.27 or later and a C compiler
* Linux on x86-64 or ARM, or macOS on Apple silicon. On an Intel Mac, build the Z3 library from source: the official archive for it contains the ARM library. Other platforms are untested
* Z3 4.16.0 from the [Z3 project](https://github.com/Z3Prover/z3), as a native library and program. The port contains no solver.
* 16 GB of memory, because the `silicon` package is large; the first build takes several minutes

```sh
git clone https://github.com/darrenoakey/viper-go && cd viper-go
tools/get_z3.sh build/z3                # official release, checked by SHA-256
git clone https://github.com/viperproject/silver build/silver
git -C build/silver checkout 85bd3157864706c98dea91cb28e2d7aa566df47b
tools/build_and_test.sh build/z3/z3 build/silver build/out
build/out/silicon --z3Exe "$PWD/build/z3/z3/bin/z3" build/silver/src/test/resources/all/basic/assert.vpr
```

`go build ./...` fails, because `server` and `cmd/viperserver` do not build yet. Build `./cmd/silicon` and `./cmd/cfgtest`.

## Source

Each Go file names the Scala file it was translated from. The reviewed baseline follows the compatible graph selected by ViperServer through its submodules:

| Component | Commit |
|---|---|
| [ViperServer](https://github.com/viperproject/viperserver) | [`990151bd1680c855e7e4bd9b4bc380b595af54ed`](https://github.com/viperproject/viperserver/tree/990151bd1680c855e7e4bd9b4bc380b595af54ed) |
| [Silicon](https://github.com/viperproject/silicon) | [`0ca1f3f262b8501cd31179cf82f9a72108b75fc9`](https://github.com/viperproject/silicon/tree/0ca1f3f262b8501cd31179cf82f9a72108b75fc9) |
| [Silver](https://github.com/viperproject/silver) | [`85bd3157864706c98dea91cb28e2d7aa566df47b`](https://github.com/viperproject/silver/tree/85bd3157864706c98dea91cb28e2d7aa566df47b) |
| [Carbon](https://github.com/viperproject/carbon) (not ported) | [`65e9da5245f264a5900aedc1fa7fd5fbaf769e72`](https://github.com/viperproject/carbon/tree/65e9da5245f264a5900aedc1fa7fd5fbaf769e72) |

Gobra [`baa53cce`](https://github.com/viperproject/gobra/tree/baa53cceb32035d0edf36bad9f132a92a16d8d06) used the previous graph, starting at ViperServer [`2fb14816`](https://github.com/viperproject/viperserver/tree/2fb14816d60ad3328f146231e63c17e950bfbd4c). The changes from that graph are already merged in [#2](https://github.com/darrenoakey/viper-go/pull/2) and [#3](https://github.com/darrenoakey/viper-go/pull/3); this does not establish Gobra compatibility. See the [graph review](upstream/reviews/2026-12-29-viperserver-990151bd.md) for details.

Files ported ahead of the reviewed baseline are listed in `provenance/ahead.tsv`. A daily job reports future differences; [UPSTREAM.md](UPSTREAM.md) explains how changes get in.

* `silver`, `silicon`, `server`: the translated components, one package each
* `rt`: the Scala and Java standard library behaviour they need
* `deps`: Go versions of the JVM libraries they use, and the binding to Z3
* `provenance/files.tsv`: origin, licence and origin hash of every source file

## Licence

The port is under the Mozilla Public License 2.0, like the Viper sources it is translated from; see [LICENSE](LICENSE). Some files have other licences: Silicon's Dafny axioms (Ms-PL), two ViperServer files (Apache 2.0 and EPL 2.0) and several packages in `deps`. [THIRD_PARTY.md](THIRD_PARTY.md) lists them all.
